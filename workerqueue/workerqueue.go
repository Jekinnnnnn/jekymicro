package workerqueue

import (
	"container/list"
	"fmt"
	"sync"
)

// Task is a unit of work that can be submitted to the pool.
type Task func()

// WorkerPool is a fixed-size worker pool backed by a linked-list queue.
// It uses sync.Cond for efficient blocking when the queue is empty.
type WorkerPool struct {
	workers int
	queue   *list.List
	mu      sync.Mutex
	cond    *sync.Cond
	wg      sync.WaitGroup
	stopped bool
}

// NewWorkerPool creates a pool with the given number of workers.
// If workers <= 0, it defaults to 20.
func NewWorkerPool(workers int) *WorkerPool {
	if workers <= 0 {
		workers = 20
	}
	p := &WorkerPool{
		workers: workers,
		queue:   list.New(),
	}
	p.cond = sync.NewCond(&p.mu)
	return p
}

// Start spawns the worker goroutines. Call before AddTask.
func (p *WorkerPool) Start() {
	p.wg.Add(p.workers)
	for i := 0; i < p.workers; i++ {
		go p.worker()
	}
}

// AddTask enqueues a task. If the pool is stopped, the task is silently dropped.
func (p *WorkerPool) AddTask(task Task) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.stopped {
		return
	}

	p.queue.PushBack(task)
	p.cond.Signal()
}

// Stop signals all workers to finish remaining tasks and exit.
// It blocks until all workers have stopped.
func (p *WorkerPool) Stop() {
	p.mu.Lock()
	p.stopped = true
	p.mu.Unlock()

	p.cond.Broadcast()
	p.wg.Wait()
}

func (p *WorkerPool) worker() {
	defer p.wg.Done()
	for {
		p.mu.Lock()
		for p.queue.Len() == 0 && !p.stopped {
			p.cond.Wait()
		}

		if p.queue.Len() == 0 && p.stopped {
			p.mu.Unlock()
			return
		}

		elem := p.queue.Front()
		task := p.queue.Remove(elem).(Task)
		p.mu.Unlock()
		task()
	}
}

// String returns a snapshot of the pool state for debugging.
func (p *WorkerPool) String() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return fmt.Sprintf("WorkerPool(workers=%d, queue=%d, stopped=%v)", p.workers, p.queue.Len(), p.stopped)
}
