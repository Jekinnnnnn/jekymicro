package gateway

import (
	"runtime"
	"sync"

	"github.com/panjf2000/ants/v2"
	"go.uber.org/zap"
)

// ProcessorOptions configures a ConnectionProcessor.
type ProcessorOptions struct {
	// ConnBuf is the capacity of the internal ClientConnection channel.
	// Zero defaults to 1024.
	ConnBuf int
	// PoolSize is the maximum number of goroutines in the dispatch pool.
	// Zero defaults to 1024.
	PoolSize int
}

// ConnectionProcessor serially accepts ClientConnection values and dispatches
// each one to a goroutine pool for proxy setup.
type ConnectionProcessor struct {
	connCh chan ClientConnection
	pool   *ants.Pool
	stopCh chan struct{}
	wg     sync.WaitGroup

	// Handler is called by the pool for each accepted connection.
	// If nil, the connection is closed immediately.
	Handler func(ClientConnection)
}

// StartConnectionProcessor creates and starts a processor.
func StartConnectionProcessor(opts *ProcessorOptions) *ConnectionProcessor {
	if opts == nil {
		opts = &ProcessorOptions{}
	}
	connBuf := opts.ConnBuf
	if connBuf == 0 {
		connBuf = 1024
	}
	poolSize := opts.PoolSize
	if poolSize == 0 {
		poolSize = 1024
	}
	if poolSize < runtime.NumCPU() {
		poolSize = runtime.NumCPU()
	}

	pool, err := ants.NewPool(poolSize, ants.WithPreAlloc(false))
	if err != nil {
		// Should only fail on invalid options; fall back to a smaller pool.
		zap.L().Error("gateway: ants pool creation failed, retrying with defaults", zap.Error(err))
		pool, _ = ants.NewPool(runtime.NumCPU())
	}

	p := &ConnectionProcessor{
		connCh: make(chan ClientConnection, connBuf),
		pool:   pool,
		stopCh: make(chan struct{}),
	}

	p.wg.Add(1)
	go p.run()
	return p
}

func (p *ConnectionProcessor) run() {
	defer p.wg.Done()
	for {
		select {
		case <-p.stopCh:
			return
		case cc, ok := <-p.connCh:
			if !ok {
				return
			}
			if err := p.pool.Submit(func() { p.handle(cc) }); err != nil {
				zap.L().Error("gateway: processor pool submit failed", zap.Error(err))
				_ = cc.Conn.Close()
			}
		}
	}
}

// handle is invoked by the pool for each accepted connection.
func (p *ConnectionProcessor) handle(cc ClientConnection) {
	if p.Handler != nil {
		p.Handler(cc)
		return
	}
	_ = cc.Conn.Close()
}

// Connection returns the channel used to feed ClientConnection values into the processor.
func (p *ConnectionProcessor) Connection() chan<- ClientConnection { return p.connCh }

// Stop signals the processor to stop and waits for the listener goroutine to finish.
func (p *ConnectionProcessor) Stop() {
	close(p.stopCh)
	p.wg.Wait()
	p.pool.Release()
}
