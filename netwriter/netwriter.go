package netwriter

import (
	"container/list"
	"math/rand"

	"github.com/jekymicro/jekymicro/pool"
)

const (
	msgStop         = "WMS"
	msgSubmit       = "WMSM"
	msgWriteFinish  = "WMWF"
)

// Msg is a message passed between workers and writers.
type Msg struct {
	Type string
	Args any
}

// WriteArgs represents a single write job.
type WriteArgs struct {
	WriteID string
	Type    int
	Send    func()
}

// WriteFinishArgs is sent when a write job completes.
type WriteFinishArgs struct {
	WriteID string
	Type    int
}

// Writer abstracts a concurrent network writer with token-based backpressure.
type Writer interface {
	Init(ch chan Msg) Writer
	GetWriterType() int
	GetWriterTokenCnt() int
	AddMessage(WriteArgs)
	WriteFinish(string)
	Stop()
}

// Selector picks a worker channel from a list.
type Selector func(list []Worker) chan Msg

// Worker manages a set of writers and processes messages.
type Worker interface {
	Init(maxMessageCnt int) Worker
	Start()
	SetWriter(int, Writer)
	GetMessageChannel() chan Msg
}

// defaultWriter is the built-in Writer implementation.
type defaultWriter struct {
	msg         *list.List
	writingList map[string]struct{}
	workerMsgCh chan Msg
	stop        chan struct{}
	tokenCnt    int
	writerType  int
}

// NewDefaultWriter creates a new default writer.
func NewDefaultWriter(writerType int, tokenCnt int) *defaultWriter {
	return &defaultWriter{
		writerType: writerType,
		tokenCnt:   tokenCnt,
	}
}

func (w *defaultWriter) Init(ch chan Msg) Writer {
	nw := &defaultWriter{
		msg:         list.New(),
		writingList: make(map[string]struct{}),
		workerMsgCh: ch,
		stop:        make(chan struct{}),
		tokenCnt:    w.tokenCnt,
		writerType:  w.writerType,
	}
	return nw
}

func (w *defaultWriter) GetWriterType() int  { return w.writerType }
func (w *defaultWriter) GetWriterTokenCnt() int { return w.tokenCnt }

func (w *defaultWriter) AddMessage(msg WriteArgs) {
	w.msg.PushBack(msg)
	w.write()
}

func (w *defaultWriter) WriteFinish(writeID string) {
	delete(w.writingList, writeID)
	w.write()
}

func (w *defaultWriter) Stop() {
	close(w.stop)
}

func (w *defaultWriter) write() {
	sendingCnt := len(w.writingList)
	tokenLeft := w.tokenCnt - sendingCnt
	if tokenLeft <= 0 {
		return
	}
	msgCnt := w.msg.Len()
	if msgCnt < tokenLeft {
		tokenLeft = msgCnt
	}
	if tokenLeft <= 0 {
		return
	}

	written := 0
	var next *list.Element
	for ele := w.msg.Front(); ele != nil; ele = next {
		if written >= tokenLeft {
			break
		}
		next = ele.Next()
		args := ele.Value.(WriteArgs)
		if _, ok := w.writingList[args.WriteID]; ok {
			continue
		}
		if err := pool.Submit(func(id string, arg WriteArgs) func() {
			return func() {
				arg.Send()
				select {
				case <-w.stop:
					return
				case w.workerMsgCh <- Msg{Type: msgWriteFinish, Args: WriteFinishArgs{Type: w.writerType, WriteID: id}}:
					return
				}
			}
		}(args.WriteID, args)); err != nil {
			break
		}
		w.writingList[args.WriteID] = struct{}{}
		w.msg.Remove(ele)
		written++
	}
}

// defaultWorker is the built-in Worker implementation.
type defaultWorker struct {
	message chan Msg
	writers map[int]Writer
}

// NewDefaultWorker creates a new default worker.
func NewDefaultWorker() *defaultWorker {
	return &defaultWorker{}
}

func (dw *defaultWorker) Init(maxMessageCnt int) Worker {
	return &defaultWorker{
		message: make(chan Msg, maxMessageCnt),
		writers: make(map[int]Writer),
	}
}

func (dw *defaultWorker) Start() {
	for msg := range dw.message {
		switch msg.Type {
		case msgStop:
			for _, w := range dw.writers {
				w.Stop()
			}
			return
		case msgSubmit:
			args := msg.Args.(WriteArgs)
			if w, ok := dw.writers[args.Type]; ok {
				w.AddMessage(args)
			}
		case msgWriteFinish:
			args := msg.Args.(WriteFinishArgs)
			if w, ok := dw.writers[args.Type]; ok {
				w.WriteFinish(args.WriteID)
			}
		}
	}
}

func (dw *defaultWorker) SetWriter(writerType int, w Writer) {
	dw.writers[writerType] = w
}

func (dw *defaultWorker) GetMessageChannel() chan Msg {
	return dw.message
}

// SelectWorker picks a worker channel using the provided selector.
// If selector is nil, a random worker is chosen.
func SelectWorker(workerList []Worker, selector Selector) chan Msg {
	if selector != nil {
		return selector(workerList)
	}
	idx := rand.Int31n(int32(len(workerList)))
	return workerList[idx].GetMessageChannel()
}

// NewWorkerList creates and starts a list of workers with the given writers.
// If workerPrototype is nil, defaultWorker is used.
func NewWorkerList(workerPrototype Worker, workerCnt int, writerList []Writer) []Worker {
	if len(writerList) == 0 {
		return nil
	}
	maxMsgCnt := 0
	for _, w := range writerList {
		maxMsgCnt += w.GetWriterTokenCnt()
	}
	if workerPrototype == nil {
		workerPrototype = NewDefaultWorker()
	}
	list := make([]Worker, workerCnt)
	for i := 0; i < workerCnt; i++ {
		w := workerPrototype.Init(maxMsgCnt)
		ch := w.GetMessageChannel()
		for _, writer := range writerList {
			rw := writer.Init(ch)
			if rw == nil {
				return nil
			}
			w.SetWriter(rw.GetWriterType(), rw)
		}
		list[i] = w
	}
	for _, w := range list {
		go w.Start()
	}
	return list
}

// StopAll stops every worker in the list and waits for graceful shutdown.
func StopAll(workerList []Worker) {
	for _, w := range workerList {
		w.GetMessageChannel() <- Msg{Type: msgStop}
	}
}
