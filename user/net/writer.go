package net

import (
	"context"
	"errors"
	"net"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/user/internal/hashutil"
	"go.uber.org/zap"
)

// SendMode controls the behavior of WriteWorker.Send when the queue is full.
type SendMode int

const (
	// SendModeBlock blocks until the task is enqueued or the context is cancelled.
	SendModeBlock SendMode = iota
	// SendModeTimeout waits up to Config.Timeout for the task to be enqueued.
	SendModeTimeout
	// SendModeDrop returns immediately with an error if the queue is full.
	SendModeDrop
)

// Config configures a pool of write workers.
type Config struct {
	Workers   int
	QueueSize int
	Mode      SendMode
	Timeout   time.Duration
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		Workers:   runtime.NumCPU(),
		QueueSize: 256,
		Mode:      SendModeBlock,
		Timeout:   time.Second,
	}
}

// writeTask carries a protocol message and the destination connection.
type writeTask struct {
	ctx  context.Context
	conn net.Conn
	base *protocol.Base
	done chan<- error
}

// WriteWorker is a single goroutine that serialises outbound messages for a
// subset of agents. Agents are hashed to a fixed worker so that all messages
// for the same user are written to the connection in order.
type WriteWorker struct {
	cfg       Config
	ch        chan writeTask
	closed    atomic.Bool
	closeOnce sync.Once
	wg        sync.WaitGroup
}

// WriteWorkerList holds all write workers.
type WriteWorkerList struct {
	cfg     Config
	workers []*WriteWorker
}

// NewWriteWorkerList creates and starts the write-worker pool.
func NewWriteWorkerList(cfg Config) *WriteWorkerList {
	if cfg.Workers <= 0 {
		cfg.Workers = runtime.NumCPU()
	}
	if cfg.Workers < 1 {
		cfg.Workers = 1
	}
	if cfg.QueueSize <= 0 {
		cfg.QueueSize = 256
	}
	if cfg.Mode == SendModeTimeout && cfg.Timeout <= 0 {
		cfg.Timeout = time.Second
	}
	list := &WriteWorkerList{
		cfg:     cfg,
		workers: make([]*WriteWorker, cfg.Workers),
	}
	for i := 0; i < cfg.Workers; i++ {
		w := &WriteWorker{cfg: cfg, ch: make(chan writeTask, cfg.QueueSize)}
		list.workers[i] = w
		w.wg.Add(1)
		go w.run()
	}
	return list
}

// InitAllWriteWorker is the legacy constructor that creates a blocking pool.
func InitAllWriteWorker() *WriteWorkerList {
	return NewWriteWorkerList(DefaultConfig())
}

// StopAll signals every worker to stop and waits for them to exit.
func (w *WriteWorkerList) StopAll() {
	for _, worker := range w.workers {
		worker.closed.Store(true)
		worker.closeOnce.Do(func() { close(worker.ch) })
	}
	for _, worker := range w.workers {
		worker.wg.Wait()
	}
}

// GetWorker selects a WriteWorker for the given userID using FNV-1a hashing.
// The same userID always maps to the same worker, guaranteeing ordered writes.
func (w *WriteWorkerList) GetWorker(userID string) *WriteWorker {
	idx := hashutil.Sum64(userID) % uint64(len(w.workers))
	return w.workers[idx]
}

// Send enqueues a message for the worker to marshal and write.
// Its behavior when the queue is full depends on Config.Mode.
func (w *WriteWorker) Send(ctx context.Context, conn net.Conn, base *protocol.Base) error {
	if w.closed.Load() {
		return errors.New("write worker closed")
	}
	done := make(chan error, 1)
	task := writeTask{ctx: ctx, conn: conn, base: base, done: done}

	switch w.cfg.Mode {
	case SendModeDrop:
		select {
		case w.ch <- task:
		default:
			return errors.New("write queue full")
		}
	case SendModeTimeout:
		ctx2, cancel := context.WithTimeout(ctx, w.cfg.Timeout)
		defer cancel()
		select {
		case w.ch <- task:
		case <-ctx2.Done():
			return ctx2.Err()
		}
	default:
		select {
		case w.ch <- task:
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (w *WriteWorker) run() {
	defer w.wg.Done()
	for task := range w.ch {
		data, err := protocol.Marshal(task.base)
		if err != nil {
			zap.L().Error("writeWorker: marshal failed", zap.Error(err))
			task.done <- err
			continue
		}
		if _, err := task.conn.Write(data); err != nil {
			// Write errors are logged but we do not close the connection here;
			// the read side or the agent lifecycle will handle cleanup.
			zap.L().Error("writeWorker: conn write failed", zap.Error(err))
		}
		task.done <- nil
	}
}
