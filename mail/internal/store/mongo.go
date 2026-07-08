package store

import (
	"context"
	"fmt"
	"time"

	"github.com/jekymicro/jekymicro/mail/config"
	"github.com/jekymicro/jekymicro/mail/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// MailStore defines persistence operations for mail documents.
type MailStore interface {
	FetchByID(ctx context.Context, mailID string) (*model.Mail, error)
	FetchByOwner(ctx context.Context, owner string) ([]model.Mail, error)
	FetchUnreadByOwner(ctx context.Context, owner string) ([]model.Mail, error)
	Insert(ctx context.Context, mail model.Mail) (string, error)
	BatchInsert(ctx context.Context, mails []model.Mail) ([]string, error)
	// Delete removes a mail by ID and returns its owner so caches can be
	// invalidated without an extra round trip.
	Delete(ctx context.Context, mailID string) (owner string, err error)
	// BatchDelete removes multiple mails. It returns the successfully deleted IDs
	// and the owners of those mails (may contain duplicates).
	BatchDelete(ctx context.Context, mailIDs []string) (successIDs []string, owners []string, err error)
	// MarkRead sets read_flag to true and returns the mail owner.
	MarkRead(ctx context.Context, mailID string) (owner string, err error)
	// ClaimReward marks the reward as claimed and returns the reward bytes
	// and the mail owner.
	ClaimReward(ctx context.Context, mailID string) (reward []byte, owner string, err error)
	Close(ctx context.Context) error
}

// MongoStore implements MailStore with MongoDB.
type MongoStore struct {
	client     *mongo.Client
	collection *mongo.Collection
	timeout    time.Duration
}

// NewMongoStore creates a MongoDB-backed mail store.
func NewMongoStore(cfg config.MongoConfig) (*MongoStore, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(cfg.URI))
	if err != nil {
		return nil, fmt.Errorf("mail: connect mongo failed: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), dialTimeout(cfg.TimeoutSec))
	defer cancel()
	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(ctx)
		return nil, fmt.Errorf("mail: ping mongo failed: %w", err)
	}

	db := client.Database(cfg.Database)
	coll := db.Collection(cfg.Collection)
	s := &MongoStore{
		client:     client,
		collection: coll,
		timeout:    queryTimeout(cfg.TimeoutSec),
	}
	if err := s.ensureIndexes(ctx); err != nil {
		_ = client.Disconnect(ctx)
		return nil, fmt.Errorf("mail: ensure indexes failed: %w", err)
	}
	return s, nil
}

// FetchByID returns a single mail by ID.
func (s *MongoStore) FetchByID(ctx context.Context, mailID string) (*model.Mail, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	var mail model.Mail
	err := s.collection.FindOne(ctx, bson.D{{Key: "_id", Value: mailID}}).Decode(&mail)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("mail: mail %s not found", mailID)
		}
		return nil, fmt.Errorf("mail: fetch by id failed: %w", err)
	}
	return &mail, nil
}

// FetchByOwner returns all mails for the given owner.
func (s *MongoStore) FetchByOwner(ctx context.Context, owner string) ([]model.Mail, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	cursor, err := s.collection.Find(ctx, bson.D{{Key: "owner", Value: owner}})
	if err != nil {
		return nil, fmt.Errorf("mail: fetch by owner failed: %w", err)
	}
	defer cursor.Close(ctx)

	return decodeMails(ctx, cursor)
}

// FetchUnreadByOwner returns unread mails for the given owner.
func (s *MongoStore) FetchUnreadByOwner(ctx context.Context, owner string) ([]model.Mail, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	cursor, err := s.collection.Find(ctx, bson.D{
		{Key: "owner", Value: owner},
		{Key: "read_flag", Value: false},
	})
	if err != nil {
		return nil, fmt.Errorf("mail: fetch unread failed: %w", err)
	}
	defer cursor.Close(ctx)

	return decodeMails(ctx, cursor)
}

// Insert inserts a single mail document. If mail.ID is empty, a new ObjectID is generated.
func (s *MongoStore) Insert(ctx context.Context, mail model.Mail) (string, error) {
	if mail.ID == "" {
		mail.ID = bson.NewObjectID().Hex()
	}

	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	_, err := s.collection.InsertOne(ctx, mail)
	if err != nil {
		return "", fmt.Errorf("mail: insert failed: %w", err)
	}
	return mail.ID, nil
}

// BatchInsert inserts multiple mails in one operation. Empty IDs are filled with ObjectIDs.
func (s *MongoStore) BatchInsert(ctx context.Context, mails []model.Mail) ([]string, error) {
	if len(mails) == 0 {
		return nil, nil
	}

	docs := make([]interface{}, len(mails))
	for i := range mails {
		if mails[i].ID == "" {
			mails[i].ID = bson.NewObjectID().Hex()
		}
		docs[i] = mails[i]
	}

	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	res, err := s.collection.InsertMany(ctx, docs)
	if err != nil {
		return nil, fmt.Errorf("mail: batch insert failed: %w", err)
	}

	ids := make([]string, len(res.InsertedIDs))
	for i, rawID := range res.InsertedIDs {
		idStr, ok := rawID.(string)
		if !ok {
			return nil, fmt.Errorf("mail: unexpected inserted id type %T", rawID)
		}
		ids[i] = idStr
	}
	return ids, nil
}

// Delete removes a mail by ID and returns its owner.
func (s *MongoStore) Delete(ctx context.Context, mailID string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	var doc model.Mail
	err := s.collection.FindOneAndDelete(ctx, bson.D{{Key: "_id", Value: mailID}}).Decode(&doc)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return "", fmt.Errorf("mail: mail %s not found", mailID)
		}
		return "", fmt.Errorf("mail: delete failed: %w", err)
	}
	return doc.Owner, nil
}

// BatchDelete removes multiple mails and returns the successfully deleted IDs
// and their owners.
func (s *MongoStore) BatchDelete(ctx context.Context, mailIDs []string) ([]string, []string, error) {
	if len(mailIDs) == 0 {
		return nil, nil, nil
	}

	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	filter := bson.M{"_id": bson.M{"$in": mailIDs}}
	cursor, err := s.collection.Find(ctx, filter)
	if err != nil {
		return nil, nil, fmt.Errorf("mail: batch delete pre-check failed: %w", err)
	}
	existing, err := decodeMails(ctx, cursor)
	if err != nil {
		return nil, nil, err
	}
	if len(existing) == 0 {
		return nil, nil, nil
	}

	if _, err := s.collection.DeleteMany(ctx, filter); err != nil {
		return nil, nil, fmt.Errorf("mail: batch delete failed: %w", err)
	}

	ids := make([]string, len(existing))
	owners := make([]string, len(existing))
	for i, m := range existing {
		ids[i] = m.ID
		owners[i] = m.Owner
	}
	return ids, owners, nil
}

// MarkRead sets read_flag to true and returns the mail owner.
func (s *MongoStore) MarkRead(ctx context.Context, mailID string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	var doc model.Mail
	err := s.collection.FindOneAndUpdate(ctx,
		bson.D{{Key: "_id", Value: mailID}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "read_flag", Value: true}}}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&doc)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return "", fmt.Errorf("mail: mail %s not found", mailID)
		}
		return "", fmt.Errorf("mail: mark read failed: %w", err)
	}
	return doc.Owner, nil
}

// ClaimReward marks the reward as claimed and returns the reward bytes
// and the mail owner.
func (s *MongoStore) ClaimReward(ctx context.Context, mailID string) ([]byte, string, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	var doc model.Mail
	err := s.collection.FindOneAndUpdate(ctx,
		bson.D{{Key: "_id", Value: mailID}, {Key: "reward_flag", Value: false}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "reward_flag", Value: true}}}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&doc)
	if err != nil {
		return nil, "", fmt.Errorf("mail: claim reward failed: %w", err)
	}
	return doc.Reward, doc.Owner, nil
}

// Close disconnects the MongoDB client.
func (s *MongoStore) Close(ctx context.Context) error {
	return s.client.Disconnect(ctx)
}

func decodeMails(ctx context.Context, cursor *mongo.Cursor) ([]model.Mail, error) {
	var mails []model.Mail
	if err := cursor.All(ctx, &mails); err != nil {
		return nil, fmt.Errorf("mail: decode mails failed: %w", err)
	}
	return mails, nil
}

func dialTimeout(sec int) time.Duration {
	if sec <= 0 {
		return 5 * time.Second
	}
	return time.Duration(sec) * time.Second
}

func queryTimeout(sec int) time.Duration {
	if sec <= 0 {
		return 3 * time.Second
	}
	return time.Duration(sec) * time.Second
}

func (s *MongoStore) ensureIndexes(ctx context.Context) error {
	_, err := s.collection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "owner", Value: 1}},
			Options: options.Index().SetName("idx_owner"),
		},
		{
			Keys:    bson.D{{Key: "owner", Value: 1}, {Key: "read_flag", Value: 1}},
			Options: options.Index().SetName("idx_owner_read_flag"),
		},
	})
	return err
}
