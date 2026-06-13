package interfaces

import (
	"context"
	"net"

	"github.com/asim/go-micro/v3/client"
	"github.com/jekymicro/jekymicro/protocol"
)

type Session interface {
	UID() uint64
	UserID() string
	Conn() net.Conn
	Send(ctx context.Context, base *protocol.Base) error
	CallDB(ctx context.Context, queryType uint32, args []byte, opts ...client.CallOption) ([]byte, error)
	GetData(key string) interface{}
	SetData(key string, val interface{})
	Close() error
}

type DBClient interface {
	Query(ctx context.Context, serviceName string, queryType uint32, args []byte, opts ...client.CallOption) ([]byte, error)
}

type LoginTracker interface {
	FinishLogin(agent Session)
	FinishLogout(agent Session)
	RenewLoginService(agent Session) error
}

type AuthSender func(ctx context.Context, agent Session, reconnect bool, sequence uint64) error
type KickoutSender func(ctx context.Context, agent Session, code uint32) error
type AgentLoader func(ctx context.Context, agent Session, args InitArgs) (isNew bool, err error)
type AgentSaver func(ctx context.Context, agent Session) error
type CyclicTrigger func(ctx context.Context, agent Session)

type InitArgs struct {
	UID    uint64
	UserID string
	Conn   net.Conn
	Agent  Session
}
