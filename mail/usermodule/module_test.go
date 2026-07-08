package usermodule

import (
	"context"
	"encoding/json"
	"net"
	"testing"

	gmcodec "github.com/asim/go-micro/v3/codec"
	"github.com/asim/go-micro/v3/client"
	"github.com/jekymicro/jekymicro/db"
	"github.com/jekymicro/jekymicro/mail/internal/codec"
	"github.com/jekymicro/jekymicro/mail/internal/model"
	"github.com/jekymicro/jekymicro/mail/mailconst"
	mailpayload "github.com/jekymicro/jekymicro/mail/payload"
	"github.com/jekymicro/jekymicro/protocol"
)

type fakeSession struct {
	uid     uint64
	userID  string
	sent    []*protocol.Base
	sendErr error
}

func (f *fakeSession) UID() uint64                                { return f.uid }
func (f *fakeSession) UserID() string                             { return f.userID }
func (f *fakeSession) Conn() net.Conn                             { return nil }
func (f *fakeSession) GetData(string) interface{}                 { return nil }
func (f *fakeSession) SetData(string, interface{})                {}
func (f *fakeSession) Close() error                               { return nil }
func (f *fakeSession) CallDB(context.Context, uint32, []byte, ...client.CallOption) ([]byte, error) {
	return nil, nil
}
func (f *fakeSession) Send(ctx context.Context, base *protocol.Base) error {
	if f.sendErr != nil {
		return f.sendErr
	}
	f.sent = append(f.sent, base)
	return nil
}

type fakeClient struct {
	marked map[string]bool
}

func newFakeClient() *fakeClient {
	return &fakeClient{marked: make(map[string]bool)}
}

func (c *fakeClient) Init(...client.Option) error { return nil }
func (c *fakeClient) Options() client.Options     { return client.Options{} }
func (c *fakeClient) NewMessage(service string, msg interface{}, opts ...client.MessageOption) client.Message {
	return nil
}
func (c *fakeClient) NewRequest(service, endpoint string, req interface{}, opts ...client.RequestOption) client.Request {
	return &fakeRequest{body: req}
}
func (c *fakeClient) Call(ctx context.Context, req client.Request, rsp interface{}, opts ...client.CallOption) error {
	queryReq := req.Body().(*db.QueryRequest)
	switch queryReq.Type {
	case mailconst.QueryTypeFetchUnread:
		mails := []model.Mail{
			{ID: "m1", Owner: "u1", Title: "test mail"},
		}
		data, _ := codec.Marshal(mails)
		*(rsp.(*db.QueryResponse)) = db.QueryResponse{Result: data}
	case mailconst.QueryTypeMarkRead:
		var mailID string
		_ = codec.Unmarshal(queryReq.Args, &mailID)
		c.marked[mailID] = true
		*(rsp.(*db.QueryResponse)) = db.QueryResponse{}
	}
	return nil
}
func (c *fakeClient) Stream(ctx context.Context, req client.Request, opts ...client.CallOption) (client.Stream, error) {
	return nil, nil
}
func (c *fakeClient) Publish(ctx context.Context, msg client.Message, opts ...client.PublishOption) error {
	return nil
}
func (c *fakeClient) String() string { return "fake" }

type fakeRequest struct {
	body interface{}
}

func (r *fakeRequest) Service() string       { return "" }
func (r *fakeRequest) Method() string        { return "" }
func (r *fakeRequest) Endpoint() string      { return "" }
func (r *fakeRequest) ContentType() string   { return "" }
func (r *fakeRequest) Body() interface{}     { return r.body }
func (r *fakeRequest) Codec() gmcodec.Writer { return nil }
func (r *fakeRequest) Stream() bool          { return false }

func TestPullUnreadOnLogin(t *testing.T) {
	sess := &fakeSession{uid: 1001, userID: "u1"}
	mod := New()
	mod.SetClient(newFakeClient())

	if err := mod.PullUnread(sess); err != nil {
		t.Fatalf("pull unread failed: %v", err)
	}

	if len(sess.sent) != 1 {
		t.Fatalf("expected 1 packet sent, got %d", len(sess.sent))
	}
	base := sess.sent[0]
	if base.MsgId != mailconst.MsgIDMailUnreadList {
		t.Fatalf("expected msg id %d, got %d", mailconst.MsgIDMailUnreadList, base.MsgId)
	}

	var list mailpayload.UnreadMailList
	if err := json.Unmarshal(base.Buffer, &list); err != nil {
		t.Fatalf("unmarshal payload failed: %v", err)
	}
	if len(list.Mails) != 1 || list.Mails[0].Title != "test mail" {
		t.Fatalf("unexpected payload: %+v", list)
	}
}

func TestHandleMarkRead(t *testing.T) {
	sess := &fakeSession{uid: 1001, userID: "u1"}
	fc := newFakeClient()
	mod := New()
	mod.SetClient(fc)

	req := mailpayload.MarkReadRequest{MailID: "m1"}
	buf, _ := json.Marshal(req)
	if err := mod.handleMarkRead(sess, &protocol.Base{MsgId: mailconst.MsgIDMailMarkRead, Buffer: buf}); err != nil {
		t.Fatalf("handle mark read failed: %v", err)
	}

	if !fc.marked["m1"] {
		t.Fatal("expected mail m1 to be marked as read")
	}

	if len(sess.sent) != 2 {
		t.Fatalf("expected 2 packets sent (unread list + ack), got %d", len(sess.sent))
	}
	if sess.sent[0].MsgId != mailconst.MsgIDMailUnreadList {
		t.Fatalf("expected first packet to be unread list, got %d", sess.sent[0].MsgId)
	}
	if sess.sent[1].MsgId != mailconst.MsgIDMailMarkRead {
		t.Fatalf("expected second packet to be mark-read ack, got %d", sess.sent[1].MsgId)
	}
}
