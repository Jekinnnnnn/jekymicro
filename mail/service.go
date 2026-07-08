package mail

import (
	"context"
	"fmt"

	"github.com/asim/go-micro/v3/server"
	"github.com/jekymicro/jekymicro/db"
	"github.com/jekymicro/jekymicro/mail/config"
	"github.com/jekymicro/jekymicro/mail/internal/cache"
	"github.com/jekymicro/jekymicro/mail/internal/query"
	"github.com/jekymicro/jekymicro/mail/internal/store"
)

// Router extends db.QueryRouter with lifecycle cleanup.
type Router interface {
	db.QueryRouter
	Close() error
}

// NewMailRouter creates a fully wired mail QueryRouter backed by MongoDB and Ristretto.
func NewMailRouter(cfg *config.MailConfig) (Router, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	st, err := store.NewMongoStore(cfg.Mongo)
	if err != nil {
		return nil, fmt.Errorf("mail: init store failed: %w", err)
	}

	ca, err := cache.NewMailCache(st, cfg.Cache)
	if err != nil {
		_ = st.Close(context.Background())
		return nil, fmt.Errorf("mail: init cache failed: %w", err)
	}

	return query.NewRouter(st, ca), nil
}

// RegisterMailDBService registers the mail QueryRouter as a DBService on the go-micro server.
func RegisterMailDBService(srv interface{}, router db.QueryRouter) error {
	msrv, ok := srv.(server.Server)
	if !ok {
		return fmt.Errorf("mail: expected server.Server, got %T", srv)
	}
	return db.RegisterDBService(msrv, router)
}
