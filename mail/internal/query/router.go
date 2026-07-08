package query

import (
	"context"
	"fmt"

	"github.com/jekymicro/jekymicro/db"
	"github.com/jekymicro/jekymicro/mail/internal/cache"
	"github.com/jekymicro/jekymicro/mail/internal/codec"
	"github.com/jekymicro/jekymicro/mail/internal/model"
	"github.com/jekymicro/jekymicro/mail/internal/store"
	"github.com/jekymicro/jekymicro/mail/mailconst"
	"github.com/jekymicro/jekymicro/pool"
	"go.uber.org/zap"
)

// MailRouter implements db.QueryRouter for mail operations.
type MailRouter struct {
	store    store.MailStore
	cache    *cache.MailCache
	handlers map[uint32]func([]byte) ([]byte, error)
}

// NewRouter creates a MailRouter backed by the given store and cache.
func NewRouter(st store.MailStore, ca *cache.MailCache) *MailRouter {
	r := &MailRouter{
		store:    st,
		cache:    ca,
		handlers: make(map[uint32]func([]byte) ([]byte, error)),
	}
	r.initHandlers()
	return r
}

func (r *MailRouter) initHandlers() {
	r.handlers[mailconst.QueryTypeFetch] = r.handleFetch
	r.handlers[mailconst.QueryTypeFetchUnread] = r.handleFetchUnread
	r.handlers[mailconst.QueryTypeInsert] = r.handleInsert
	r.handlers[mailconst.QueryTypeBatchInsert] = r.handleBatchInsert
	r.handlers[mailconst.QueryTypeDelete] = r.handleDelete
	r.handlers[mailconst.QueryTypeBatchDelete] = r.handleBatchDelete
	r.handlers[mailconst.QueryTypeMarkRead] = r.handleMarkRead
	r.handlers[mailconst.QueryTypeClaimReward] = r.handleClaimReward
}

// Register adds or overrides a query handler. It satisfies db.QueryRouter.
func (r *MailRouter) Register(queryType uint32, handler db.QueryHandler) {
	r.handlers[queryType] = handler
}

// BlockQuery executes a synchronous mail query.
func (r *MailRouter) BlockQuery(queryType uint32, args []byte) ([]byte, error) {
	h, ok := r.handlers[queryType]
	if !ok {
		return nil, fmt.Errorf("mail: unknown query type %d", queryType)
	}
	return h(args)
}

// AsyncQuery executes an asynchronous mail query (fire-and-forget).
func (r *MailRouter) AsyncQuery(queryType uint32, args []byte) error {
	h, ok := r.handlers[queryType]
	if !ok {
		return fmt.Errorf("mail: unknown query type %d", queryType)
	}
	return pool.Submit(func() {
		if _, err := h(args); err != nil {
			zap.L().Error("mail: async query handler error",
				zap.Uint32("type", queryType),
				zap.Error(err),
			)
		}
	})
}

// Close closes the underlying store and cache.
func (r *MailRouter) Close() error {
	if err := r.cache.Close(); err != nil {
		return err
	}
	return r.store.Close(context.Background())
}

func (r *MailRouter) handleFetch(args []byte) ([]byte, error) {
	var owner string
	if err := codec.Unmarshal(args, &owner); err != nil {
		return nil, err
	}
	mails, err := r.cache.FetchByOwner(owner)
	if err != nil {
		return nil, err
	}
	return codec.Marshal(mails)
}

func (r *MailRouter) handleFetchUnread(args []byte) ([]byte, error) {
	var owner string
	if err := codec.Unmarshal(args, &owner); err != nil {
		return nil, err
	}
	mails, err := r.cache.FetchUnreadByOwner(owner)
	if err != nil {
		return nil, err
	}
	return codec.Marshal(mails)
}

func (r *MailRouter) handleInsert(args []byte) ([]byte, error) {
	var mail model.Mail
	if err := codec.Unmarshal(args, &mail); err != nil {
		return nil, err
	}
	id, err := r.store.Insert(context.Background(), mail)
	if err != nil {
		return nil, err
	}
	r.cache.Invalidate(mail.Owner)
	return codec.Marshal(id)
}

func (r *MailRouter) handleBatchInsert(args []byte) ([]byte, error) {
	var mails []model.Mail
	if err := codec.Unmarshal(args, &mails); err != nil {
		return nil, err
	}
	ids, err := r.store.BatchInsert(context.Background(), mails)
	if err != nil {
		return nil, err
	}
	owners := make(map[string]struct{})
	for _, m := range mails {
		owners[m.Owner] = struct{}{}
	}
	for owner := range owners {
		r.cache.Invalidate(owner)
	}
	return codec.Marshal(ids)
}

func (r *MailRouter) handleDelete(args []byte) ([]byte, error) {
	var mailID string
	if err := codec.Unmarshal(args, &mailID); err != nil {
		return nil, err
	}
	owner, err := r.store.Delete(context.Background(), mailID)
	if err != nil {
		return nil, err
	}
	r.cache.Invalidate(owner)
	return nil, nil
}

func (r *MailRouter) handleBatchDelete(args []byte) ([]byte, error) {
	var mailIDs []string
	if err := codec.Unmarshal(args, &mailIDs); err != nil {
		return nil, err
	}
	successIDs, owners, err := r.store.BatchDelete(context.Background(), mailIDs)
	if err != nil {
		return nil, err
	}
	ownerSet := make(map[string]struct{})
	for _, owner := range owners {
		ownerSet[owner] = struct{}{}
	}
	for owner := range ownerSet {
		r.cache.Invalidate(owner)
	}
	return codec.Marshal(successIDs)
}

func (r *MailRouter) handleMarkRead(args []byte) ([]byte, error) {
	var mailID string
	if err := codec.Unmarshal(args, &mailID); err != nil {
		return nil, err
	}
	owner, err := r.store.MarkRead(context.Background(), mailID)
	if err != nil {
		return nil, err
	}
	r.cache.Invalidate(owner)
	return nil, nil
}

func (r *MailRouter) handleClaimReward(args []byte) ([]byte, error) {
	var mailID string
	if err := codec.Unmarshal(args, &mailID); err != nil {
		return nil, err
	}
	reward, owner, err := r.store.ClaimReward(context.Background(), mailID)
	if err != nil {
		return nil, err
	}
	r.cache.Invalidate(owner)
	return codec.Marshal(reward)
}

// Compile-time check that MailRouter implements db.QueryRouter.
var _ db.QueryRouter = (*MailRouter)(nil)
