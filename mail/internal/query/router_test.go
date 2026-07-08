package query

import (
	"testing"
	"time"

	"github.com/jekymicro/jekymicro/mail/config"
	"github.com/jekymicro/jekymicro/mail/internal/cache"
	mailcodec "github.com/jekymicro/jekymicro/mail/internal/codec"
	"github.com/jekymicro/jekymicro/mail/internal/model"
	"github.com/jekymicro/jekymicro/mail/internal/store"
	"github.com/jekymicro/jekymicro/mail/mailconst"
	"github.com/jekymicro/jekymicro/pool"
)

func newTestRouter(t *testing.T) *MailRouter {
	t.Helper()
	if err := pool.Init(10); err != nil {
		t.Fatalf("init pool failed: %v", err)
	}
	st := store.NewMemoryStore()
	ca, err := cache.NewMailCache(st, config.CacheConfig{UserCount: 100, MailNum: 10})
	if err != nil {
		t.Fatalf("init cache failed: %v", err)
	}
	return NewRouter(st, ca)
}

func TestRouterInsertAndFetch(t *testing.T) {
	r := newTestRouter(t)
	defer r.Close()

	owner := "player1"
	mail := model.Mail{Owner: owner, Title: "hello"}
	args, err := mailcodec.Marshal(mail)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	res, err := r.BlockQuery(mailconst.QueryTypeInsert, args)
	if err != nil {
		t.Fatalf("insert failed: %v", err)
	}

	var id string
	if err := mailcodec.Unmarshal(res, &id); err != nil {
		t.Fatalf("unmarshal id failed: %v", err)
	}
	if id == "" {
		t.Fatal("expected non-empty id")
	}

	ownerArgs, _ := mailcodec.Marshal(owner)
	res, err = r.BlockQuery(mailconst.QueryTypeFetch, ownerArgs)
	if err != nil {
		t.Fatalf("fetch failed: %v", err)
	}

	var mails []model.Mail
	if err := mailcodec.Unmarshal(res, &mails); err != nil {
		t.Fatalf("unmarshal mails failed: %v", err)
	}
	if len(mails) != 1 {
		t.Fatalf("expected 1 mail, got %d", len(mails))
	}
	if mails[0].Title != "hello" {
		t.Fatalf("expected title hello, got %s", mails[0].Title)
	}
}

func TestRouterMarkReadAndFetchUnread(t *testing.T) {
	r := newTestRouter(t)
	defer r.Close()

	owner := "player2"
	mail := model.Mail{Owner: owner, Title: "unread"}
	args, _ := mailcodec.Marshal(mail)
	res, err := r.BlockQuery(mailconst.QueryTypeInsert, args)
	if err != nil {
		t.Fatalf("insert failed: %v", err)
	}
	var id string
	mailcodec.Unmarshal(res, &id)

	ownerArgs, _ := mailcodec.Marshal(owner)
	res, _ = r.BlockQuery(mailconst.QueryTypeFetchUnread, ownerArgs)
	var unread []model.Mail
	mailcodec.Unmarshal(res, &unread)
	if len(unread) != 1 {
		t.Fatalf("expected 1 unread, got %d", len(unread))
	}

	idArgs, _ := mailcodec.Marshal(id)
	if _, err := r.BlockQuery(mailconst.QueryTypeMarkRead, idArgs); err != nil {
		t.Fatalf("mark read failed: %v", err)
	}

	res, _ = r.BlockQuery(mailconst.QueryTypeFetchUnread, ownerArgs)
	unread = nil
	mailcodec.Unmarshal(res, &unread)
	if len(unread) != 0 {
		t.Fatalf("expected 0 unread after mark, got %d", len(unread))
	}
}

func TestRouterBatchInsert(t *testing.T) {
	r := newTestRouter(t)
	defer r.Close()

	owner := "player3"
	mails := []model.Mail{
		{Owner: owner, Title: "one"},
		{Owner: owner, Title: "two"},
	}
	args, _ := mailcodec.Marshal(mails)
	res, err := r.BlockQuery(mailconst.QueryTypeBatchInsert, args)
	if err != nil {
		t.Fatalf("batch insert failed: %v", err)
	}
	var ids []string
	if err := mailcodec.Unmarshal(res, &ids); err != nil {
		t.Fatalf("unmarshal ids failed: %v", err)
	}
	if len(ids) != 2 {
		t.Fatalf("expected 2 ids, got %d", len(ids))
	}

	ownerArgs, _ := mailcodec.Marshal(owner)
	res, err = r.BlockQuery(mailconst.QueryTypeFetch, ownerArgs)
	if err != nil {
		t.Fatalf("fetch failed: %v", err)
	}
	var fetched []model.Mail
	mailcodec.Unmarshal(res, &fetched)
	if len(fetched) != 2 {
		t.Fatalf("expected 2 mails, got %d", len(fetched))
	}
}

func TestRouterDelete(t *testing.T) {
	r := newTestRouter(t)
	defer r.Close()

	owner := "player4"
	mail := model.Mail{Owner: owner, Title: "to delete"}
	args, _ := mailcodec.Marshal(mail)
	res, _ := r.BlockQuery(mailconst.QueryTypeInsert, args)
	var id string
	mailcodec.Unmarshal(res, &id)

	idArgs, _ := mailcodec.Marshal(id)
	if _, err := r.BlockQuery(mailconst.QueryTypeDelete, idArgs); err != nil {
		t.Fatalf("delete failed: %v", err)
	}

	ownerArgs, _ := mailcodec.Marshal(owner)
	res, _ = r.BlockQuery(mailconst.QueryTypeFetch, ownerArgs)
	var fetched []model.Mail
	mailcodec.Unmarshal(res, &fetched)
	if len(fetched) != 0 {
		t.Fatalf("expected 0 mails after delete, got %d", len(fetched))
	}
}

func TestRouterBatchDelete(t *testing.T) {
	r := newTestRouter(t)
	defer r.Close()

	owner := "player5"
	mails := []model.Mail{
		{Owner: owner, Title: "a"},
		{Owner: owner, Title: "b"},
	}
	args, _ := mailcodec.Marshal(mails)
	res, _ := r.BlockQuery(mailconst.QueryTypeBatchInsert, args)
	var ids []string
	mailcodec.Unmarshal(res, &ids)

	idArgs, _ := mailcodec.Marshal(ids)
	res, err := r.BlockQuery(mailconst.QueryTypeBatchDelete, idArgs)
	if err != nil {
		t.Fatalf("batch delete failed: %v", err)
	}
	var success []string
	mailcodec.Unmarshal(res, &success)
	if len(success) != 2 {
		t.Fatalf("expected 2 deleted, got %d", len(success))
	}

	ownerArgs, _ := mailcodec.Marshal(owner)
	res, _ = r.BlockQuery(mailconst.QueryTypeFetch, ownerArgs)
	var fetched []model.Mail
	mailcodec.Unmarshal(res, &fetched)
	if len(fetched) != 0 {
		t.Fatalf("expected 0 mails after batch delete, got %d", len(fetched))
	}
}

func TestRouterBatchDeleteMultiOwner(t *testing.T) {
	r := newTestRouter(t)
	defer r.Close()

	id1 := insertMail(t, r, model.Mail{Owner: "o1", Title: "m1"})
	id2 := insertMail(t, r, model.Mail{Owner: "o2", Title: "m2"})

	idArgs, _ := mailcodec.Marshal([]string{id1, id2})
	if _, err := r.BlockQuery(mailconst.QueryTypeBatchDelete, idArgs); err != nil {
		t.Fatalf("batch delete failed: %v", err)
	}

	for _, owner := range []string{"o1", "o2"} {
		ownerArgs, _ := mailcodec.Marshal(owner)
		res, _ := r.BlockQuery(mailconst.QueryTypeFetch, ownerArgs)
		var fetched []model.Mail
		mailcodec.Unmarshal(res, &fetched)
		if len(fetched) != 0 {
			t.Fatalf("expected 0 mails for %s, got %d", owner, len(fetched))
		}
	}
}

func TestRouterClaimReward(t *testing.T) {
	r := newTestRouter(t)
	defer r.Close()

	owner := "player6"
	mail := model.Mail{Owner: owner, Title: "reward", Reward: []byte("gold")}
	args, _ := mailcodec.Marshal(mail)
	res, _ := r.BlockQuery(mailconst.QueryTypeInsert, args)
	var id string
	mailcodec.Unmarshal(res, &id)

	idArgs, _ := mailcodec.Marshal(id)
	res, err := r.BlockQuery(mailconst.QueryTypeClaimReward, idArgs)
	if err != nil {
		t.Fatalf("claim reward failed: %v", err)
	}
	var reward []byte
	mailcodec.Unmarshal(res, &reward)
	if string(reward) != "gold" {
		t.Fatalf("unexpected reward: %s", reward)
	}

	ownerArgs, _ := mailcodec.Marshal(owner)
	res, _ = r.BlockQuery(mailconst.QueryTypeFetch, ownerArgs)
	var fetched []model.Mail
	mailcodec.Unmarshal(res, &fetched)
	if len(fetched) != 1 || !fetched[0].RewardFlag {
		t.Fatalf("expected reward_flag true, got %+v", fetched)
	}

	if _, err := r.BlockQuery(mailconst.QueryTypeClaimReward, idArgs); err == nil {
		t.Fatal("expected second claim to fail")
	}
}

func TestRouterAsyncQuery(t *testing.T) {
	r := newTestRouter(t)
	defer r.Close()

	owner := "player7"
	mail := model.Mail{Owner: owner, Title: "async"}
	args, _ := mailcodec.Marshal(mail)
	if err := r.AsyncQuery(mailconst.QueryTypeInsert, args); err != nil {
		t.Fatalf("async insert failed: %v", err)
	}

	// Wait for the goroutine pool to execute the handler.
	time.Sleep(100 * time.Millisecond)

	ownerArgs, _ := mailcodec.Marshal(owner)
	res, err := r.BlockQuery(mailconst.QueryTypeFetch, ownerArgs)
	if err != nil {
		t.Fatalf("fetch failed: %v", err)
	}
	var fetched []model.Mail
	mailcodec.Unmarshal(res, &fetched)
	if len(fetched) != 1 {
		t.Fatalf("expected 1 mail after async insert, got %d", len(fetched))
	}
}

func TestRouterUnknownQueryType(t *testing.T) {
	r := newTestRouter(t)
	defer r.Close()

	args, _ := mailcodec.Marshal("x")
	if _, err := r.BlockQuery(9999, args); err == nil {
		t.Fatal("expected error for unknown query type")
	}
}

func insertMail(t *testing.T, r *MailRouter, mail model.Mail) string {
	t.Helper()
	args, _ := mailcodec.Marshal(mail)
	res, err := r.BlockQuery(mailconst.QueryTypeInsert, args)
	if err != nil {
		t.Fatalf("insert failed: %v", err)
	}
	var id string
	if err := mailcodec.Unmarshal(res, &id); err != nil {
		t.Fatalf("unmarshal id failed: %v", err)
	}
	return id
}
