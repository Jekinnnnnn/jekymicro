package usermodule

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/asim/go-micro/v3/client"
	"github.com/jekymicro/jekymicro/db"
	"github.com/jekymicro/jekymicro/mail/internal/codec"
	"github.com/jekymicro/jekymicro/mail/internal/model"
	"github.com/jekymicro/jekymicro/mail/mailconst"
	"github.com/jekymicro/jekymicro/mail/payload"
	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/user"
	"github.com/jekymicro/jekymicro/user/interfaces"
	"go.uber.org/zap"
)

// ModuleOptions configures the mail user module.
type ModuleOptions struct {
	ServiceName string
	Timeout     time.Duration
}

// ModuleOption configures ModuleOptions.
type ModuleOption func(*ModuleOptions)

// WithServiceName sets the target mail DB service name.
func WithServiceName(name string) ModuleOption {
	return func(o *ModuleOptions) {
		o.ServiceName = name
	}
}

// WithTimeout sets the RPC timeout for mail DB calls.
func WithTimeout(d time.Duration) ModuleOption {
	return func(o *ModuleOptions) {
		o.Timeout = d
	}
}

// Module integrates mail pull logic into a jekymicro User service.
type Module struct {
	opts   ModuleOptions
	client client.Client
}

// New creates a mail user module. The go-micro client can be set later via
// SetClient if it is not available at module construction time.
func New(opts ...ModuleOption) *Module {
	m := &Module{
		opts: ModuleOptions{
			ServiceName: mailconst.ServiceName,
			Timeout:     3 * time.Second,
		},
	}
	for _, opt := range opts {
		opt(&m.opts)
	}
	return m
}

// SetClient updates the go-micro client used to call the mail service.
// This is typically called inside jekymicro.WithAfterStart once the
// Application (and thus its client) is available.
func (m *Module) SetClient(c client.Client) {
	m.client = c
}

// Name returns the module name.
func (m *Module) Name() string { return "mail" }

// Register installs lifecycle hooks and client handlers onto the User service.
func (m *Module) Register(svc *user.Service) {
	svc.Lifecycle().RegisterBeforeStartRealAgent(func(agent interfaces.Session) error {
		return m.onLogin(agent)
	})

	reg := svc.Registry()
	reg.RegisterCS(mailconst.MsgIDMailMarkRead, m.handleMarkRead)
}

// PullUnread fetches unread mail for the given session and pushes it to the client.
// This can be called by other modules on event triggers.
func (m *Module) PullUnread(agent interfaces.Session) error {
	return m.pullAndSend(agent, mailconst.QueryTypeFetchUnread)
}

// PullAll fetches all mail for the given session and pushes it to the client.
func (m *Module) PullAll(agent interfaces.Session) error {
	return m.pullAndSend(agent, mailconst.QueryTypeFetch)
}

func (m *Module) onLogin(agent interfaces.Session) error {
	if m.client == nil {
		zap.L().Warn("mail user module: client not set, skip login pull")
		return nil
	}
	return m.PullUnread(agent)
}

func (m *Module) handleMarkRead(agent interfaces.Session, base *protocol.Base) error {
	if m.client == nil {
		zap.L().Warn("mail user module: client not set, skip mark read")
		return nil
	}

	var req payload.MarkReadRequest
	if err := json.Unmarshal(base.Buffer, &req); err != nil {
		return fmt.Errorf("mail: unmarshal mark read request failed: %w", err)
	}
	if req.MailID == "" {
		return fmt.Errorf("mail: mark read request missing mail_id")
	}

	if err := m.markRead(agent, req.MailID); err != nil {
		return err
	}

	// Push the latest unread list before acknowledging, so the client always
	// sees the updated state together with the ack.
	if err := m.PullUnread(agent); err != nil {
		return fmt.Errorf("mail: pull unread after mark read failed: %w", err)
	}

	resp := payload.MarkReadResponse{MailID: req.MailID}
	ackBuf, err := json.Marshal(resp)
	if err != nil {
		return fmt.Errorf("mail: marshal mark read response failed: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), m.opts.Timeout)
	defer cancel()

	return agent.Send(ctx, &protocol.Base{
		MsgId:  mailconst.MsgIDMailMarkRead,
		Buffer: ackBuf,
	})
}

func (m *Module) markRead(agent interfaces.Session, mailID string) error {
	args, err := codec.Marshal(mailID)
	if err != nil {
		return fmt.Errorf("mail: marshal mail id failed: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), m.opts.Timeout)
	defer cancel()

	mailDB := db.NewDBClient(m.client)
	if _, err := mailDB.BlockQuery(ctx, m.opts.ServiceName, mailconst.QueryTypeMarkRead, args); err != nil {
		return fmt.Errorf("mail: mark read failed: %w", err)
	}
	return nil
}

func (m *Module) pullAndSend(agent interfaces.Session, queryType uint32) error {
	args, err := codec.Marshal(agent.UserID())
	if err != nil {
		return fmt.Errorf("mail: marshal user id failed: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), m.opts.Timeout)
	defer cancel()

	mailDB := db.NewDBClient(m.client)
	result, err := mailDB.BlockQuery(ctx, m.opts.ServiceName, queryType, args)
	if err != nil {
		return fmt.Errorf("mail: query unread failed: %w", err)
	}

	var mails []model.Mail
	if err := codec.Unmarshal(result, &mails); err != nil {
		return fmt.Errorf("mail: unmarshal unread failed: %w", err)
	}

	list := payload.UnreadMailList{
		Mails: make([]payload.MailClient, len(mails)),
	}
	for i, m := range mails {
		list.Mails[i] = payload.ModelToClient(m)
	}

	buf, err := json.Marshal(list)
	if err != nil {
		return fmt.Errorf("mail: marshal client payload failed: %w", err)
	}

	return agent.Send(ctx, &protocol.Base{
		MsgId:  mailconst.MsgIDMailUnreadList,
		Buffer: buf,
	})
}
