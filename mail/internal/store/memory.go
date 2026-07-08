package store

import (
	"context"
	"fmt"
	"sync"

	"github.com/jekymicro/jekymicro/mail/internal/model"
)

// MemoryStore is an in-memory MailStore implementation for tests.
type MemoryStore struct {
	mu     sync.RWMutex
	mails  map[string]*model.Mail
	idSeq  int
	closed bool
}

// NewMemoryStore creates a new empty in-memory store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		mails: make(map[string]*model.Mail),
	}
}

func (s *MemoryStore) FetchByID(ctx context.Context, mailID string) (*model.Mail, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	m, ok := s.mails[mailID]
	if !ok {
		return nil, fmt.Errorf("mail %s not found", mailID)
	}
	cp := *m
	return &cp, nil
}

func (s *MemoryStore) FetchByOwner(ctx context.Context, owner string) ([]model.Mail, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var res []model.Mail
	for _, m := range s.mails {
		if m.Owner == owner {
			cp := *m
			res = append(res, cp)
		}
	}
	return res, nil
}

func (s *MemoryStore) FetchUnreadByOwner(ctx context.Context, owner string) ([]model.Mail, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var res []model.Mail
	for _, m := range s.mails {
		if m.Owner == owner && !m.ReadFlag {
			cp := *m
			res = append(res, cp)
		}
	}
	return res, nil
}

func (s *MemoryStore) Insert(ctx context.Context, mail model.Mail) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if mail.ID == "" {
		s.idSeq++
		mail.ID = fmt.Sprintf("id-%d", s.idSeq)
	}
	cp := mail
	s.mails[cp.ID] = &cp
	return cp.ID, nil
}

func (s *MemoryStore) BatchInsert(ctx context.Context, mails []model.Mail) ([]string, error) {
	var ids []string
	for _, m := range mails {
		id, err := s.Insert(ctx, m)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func (s *MemoryStore) Delete(ctx context.Context, mailID string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.mails[mailID]
	if !ok {
		return "", fmt.Errorf("mail %s not found", mailID)
	}
	delete(s.mails, mailID)
	return m.Owner, nil
}

func (s *MemoryStore) BatchDelete(ctx context.Context, mailIDs []string) ([]string, []string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var success []string
	var owners []string
	for _, id := range mailIDs {
		if m, ok := s.mails[id]; ok {
			delete(s.mails, id)
			success = append(success, id)
			owners = append(owners, m.Owner)
		}
	}
	return success, owners, nil
}

func (s *MemoryStore) MarkRead(ctx context.Context, mailID string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.mails[mailID]
	if !ok {
		return "", fmt.Errorf("mail %s not found", mailID)
	}
	m.ReadFlag = true
	return m.Owner, nil
}

func (s *MemoryStore) ClaimReward(ctx context.Context, mailID string) ([]byte, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.mails[mailID]
	if !ok {
		return nil, "", fmt.Errorf("mail %s not found", mailID)
	}
	if m.RewardFlag {
		return nil, "", fmt.Errorf("reward already claimed")
	}
	m.RewardFlag = true
	return m.Reward, m.Owner, nil
}

func (s *MemoryStore) Close(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	return nil
}
