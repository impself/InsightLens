package library

import (
	"strings"
	"sync"
	"time"

	"insightlens/internal/domain"
)

const (
	// streamFlushInterval 限制思考片段等待发送的时间。
	streamFlushInterval = 120 * time.Millisecond
	// streamFlushBytes 是缓冲体积阈值，防止大块增量也要等间隔。
	streamFlushBytes = 4096
)

// streamBatcher 定时合并思考增量，Close 负责停止并等待发送流程结束。
type streamBatcher struct {
	taskID    string
	articleID string
	emit      func(domain.StreamEvent)
	mutex     sync.Mutex
	seq       int
	buffer    strings.Builder
	closed    bool
	ticker    *time.Ticker
	stop      chan struct{}
	done      chan struct{}
}

func newStreamBatcher(taskID, articleID string, emit func(domain.StreamEvent)) *streamBatcher {
	batcher := &streamBatcher{
		taskID: taskID, articleID: articleID, emit: emit, ticker: time.NewTicker(streamFlushInterval),
		stop: make(chan struct{}), done: make(chan struct{}),
	}
	go batcher.run()
	return batcher
}

func (b *streamBatcher) run() {
	defer close(b.done)
	for {
		select {
		case <-b.ticker.C:
			b.Flush()
		case <-b.stop:
			return
		}
	}
}

// Add 追加思考增量，达到体积阈值时立即发送。
func (b *streamBatcher) Add(delta string) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	if b.closed {
		panic("思考流已结束，无法继续追加内容")
	}
	b.buffer.WriteString(delta)
	if b.buffer.Len() >= streamFlushBytes {
		b.flushLocked()
	}
}

// Flush 与定时发送共用互斥锁，事件序号和发送顺序保持一致。
func (b *streamBatcher) Flush() {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	if !b.closed {
		b.flushLocked()
	}
}

func (b *streamBatcher) flushLocked() {
	if b.buffer.Len() == 0 {
		return
	}
	b.seq++
	b.emit(domain.StreamEvent{TaskID: b.taskID, Seq: b.seq, ArticleID: b.articleID, Kind: "reasoning", Delta: b.buffer.String()})
	b.buffer.Reset()
}

// Close 可重复调用；返回后不会再发送事件。
func (b *streamBatcher) Close() {
	b.mutex.Lock()
	if !b.closed {
		b.closed = true
		b.ticker.Stop()
		close(b.stop)
	}
	b.mutex.Unlock()
	<-b.done
}
