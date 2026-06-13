package manager

import (
	"net"

	"github.com/jekymicro/jekymicro/user/interfaces"
)

// shardMsg is the sum-type message processed by a shard goroutine.
type shardMsg interface {
	shardTag()
}

type registerResult struct {
	agent interfaces.Session
	err   error
}

type msgRegister struct {
	args interfaces.InitArgs
	resp chan<- registerResult
}

func (msgRegister) shardTag() {}

type msgUnregister struct{ userID string }

func (msgUnregister) shardTag() {}

type msgKickout struct {
	userID string
	code   uint32
}

func (msgKickout) shardTag() {}

type msgRelogin struct {
	userID string
	conn   net.Conn
	resp   chan<- error
}

func (msgRelogin) shardTag() {}

type msgStop struct {
	userID string
	resp   chan<- error
}

func (msgStop) shardTag() {}

type msgFetchOnline struct{ resp chan<- []string }

func (msgFetchOnline) shardTag() {}

type msgGetAgent struct {
	userID string
	resp   chan<- interfaces.Session
}

func (msgGetAgent) shardTag() {}
