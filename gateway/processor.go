package gateway

import (
	"net/http"
	"runtime"
	"sync"
	"sync/atomic"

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
	connCh   chan ClientConnection
	pool     *ants.Pool
	stopCh   chan struct{}
	wg       sync.WaitGroup
	inFlight sync.WaitGroup
	stopped  atomic.Bool
	mu       sync.Mutex
	stopOnce sync.Once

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

	pool, err := ants.NewPool(poolSize, ants.WithPreAlloc(false), ants.WithNonblocking(true))
	if err != nil {
		// Should only fail on invalid options; fall back to a smaller pool.
		zap.L().Error("gateway: ants pool creation failed, retrying with defaults", zap.Error(err))
		pool, _ = ants.NewPool(runtime.NumCPU(), ants.WithNonblocking(true))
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
			p.inFlight.Add(1)
			if err := p.pool.Submit(func() {
				defer p.inFlight.Done()
				p.handle(cc)
			}); err != nil {
				p.inFlight.Done()
				zap.L().Error("gateway: processor pool submit failed", zap.Error(err))
				if cc.Conn != nil {
					_ = cc.Conn.Close()
				}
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
	if cc.Conn != nil {
		_ = cc.Conn.Close()
	}
}

// Connection returns the channel used to feed ClientConnection values into the processor.
func (p *ConnectionProcessor) Connection() chan<- ClientConnection { return p.connCh }

// NewWebSocketHandler returns an http.Handler that upgrades WebSocket
// connections and feeds them into the processor. This should be preferred over
// the standalone NewWebSocketHandler function because it respects the
// processor's lifecycle and will reject new connections after Stop is called.
func (p *ConnectionProcessor) NewWebSocketHandler(opts *UpgraderOptions) http.Handler {
	return newWebSocketHandler(opts, p.connCh, p.stopCh, p.isStopped)
}

func (p *ConnectionProcessor) isStopped() bool {
	return p.stopped.Load()
}

// Stop signals the processor to stop and waits for the listener goroutine to finish.
// It waits for any in-flight handlers to complete before returning.
// It is safe to call Stop multiple times.
func (p *ConnectionProcessor) Stop() {
	p.stopOnce.Do(func() {
		p.mu.Lock()
		p.stopped.Store(true)
		close(p.stopCh)
		p.mu.Unlock()

		p.wg.Wait()

		// Drain any connections that were submitted to the channel but not yet
		// picked up by the run loop, so pending clients are not abandoned.
		drain:
		for {
			select {
			case cc, ok := <-p.connCh:
				if !ok {
					break drain
				}
				p.inFlight.Add(1)
				p.handle(cc)
				p.inFlight.Done()
			default:
				break drain
			}
		}

		p.inFlight.Wait()
		close(p.connCh)
		p.pool.Release()
	})
}
