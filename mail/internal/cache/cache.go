package cache

import (
	"context"
	"fmt"

	"github.com/dgraph-io/ristretto"
	"github.com/jekymicro/jekymicro/mail/config"
	"github.com/jekymicro/jekymicro/mail/internal/model"
	"github.com/jekymicro/jekymicro/mail/internal/store"
)

// MailCache caches player mail lists backed by a store.
type MailCache struct {
	cache *ristretto.Cache
	store store.MailStore
}

// NewMailCache creates a Ristretto-backed cache over the given store.
func NewMailCache(st store.MailStore, cfg config.CacheConfig) (*MailCache, error) {
	cache, err := ristretto.NewCache(&ristretto.Config{
		NumCounters: int64(cfg.UserCount * 10),
		MaxCost:     int64(cfg.UserCount * cfg.MailNum),
		BufferItems: 64,
	})
	if err != nil {
		return nil, fmt.Errorf("mail: init cache failed: %w", err)
	}
	return &MailCache{
		cache: cache,
		store: st,
	}, nil
}

// FetchByOwner returns all mails for the owner, using cache when available.
func (c *MailCache) FetchByOwner(owner string) ([]model.Mail, error) {
	if val, ok := c.cache.Get(owner); ok {
		return val.([]model.Mail), nil
	}

	mails, err := c.store.FetchByOwner(context.Background(), owner)
	if err != nil {
		return nil, err
	}
	c.cache.SetWithTTL(owner, mails, int64(len(mails)), 0)
	return mails, nil
}

// FetchUnreadByOwner returns unread mails for the owner, using cache when available.
func (c *MailCache) FetchUnreadByOwner(owner string) ([]model.Mail, error) {
	key := unreadKey(owner)
	if val, ok := c.cache.Get(key); ok {
		return val.([]model.Mail), nil
	}

	mails, err := c.store.FetchUnreadByOwner(context.Background(), owner)
	if err != nil {
		return nil, err
	}
	c.cache.SetWithTTL(key, mails, int64(len(mails)), 0)
	return mails, nil
}

// Invalidate removes the owner's cached mail lists (both all and unread).
func (c *MailCache) Invalidate(owner string) {
	c.cache.Del(owner)
	c.cache.Del(unreadKey(owner))
}

func unreadKey(owner string) string {
	return owner + ":unread"
}

// Close closes the underlying cache.
func (c *MailCache) Close() error {
	c.cache.Close()
	return nil
}
