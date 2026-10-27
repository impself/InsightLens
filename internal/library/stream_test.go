package library

import (
	"strings"
	"sync"
	"testing"
	"time"

	"insightlens/internal/domain"
)

func receiveStreamEvent(t *testing.T, events <-chan domain.StreamEvent) domain.StreamEvent {
	t.Helper()
	select {
	case event := <-events:
		return event
	case <-time.After(2 * time.Second):
		t.Fatal("等待思考增量发送超时")
		return domain.StreamEvent{}
	}
}

func TestStreamBatcherSendsShortDeltaWithoutAnotherAdd(t *testing.T) {
	events := make(chan domain.StreamEvent, 4)
	batcher := newStreamBatcher("task_1", "article_1", func(event domain.StreamEvent) {
		events <- event
	})
	t.Cleanup(batcher.Close)

	batcher.Add("短思考片段")
	first := receiveStreamEvent(t, events)
	if first.Delta != "短思考片段" || first.Seq != 1 || first.Kind != "reasoning" || first.ArticleID != "article_1" || first.TaskID != "task_1" {
		t.Fatalf("定时发送内容异常：%+v", first)
	}
}

func TestStreamBatcherPreservesOrderAndStopsOnClose(t *testing.T) {
	events := make(chan domain.StreamEvent, 4)
	batcher := newStreamBatcher("task_1", "article_1", func(event domain.StreamEvent) {
		events <- event
	})
	t.Cleanup(batcher.Close)

	largeDelta := strings.Repeat("长", streamFlushBytes)
	batcher.Add(largeDelta)
	first := receiveStreamEvent(t, events)
	if first.Seq != 1 || first.Delta != largeDelta {
		t.Fatalf("达到体积阈值后发送异常：%+v", first)
	}
	batcher.Add("尾部")
	batcher.Flush()
	second := receiveStreamEvent(t, events)
	if second.Seq != 2 || second.Delta != "尾部" {
		t.Fatalf("剩余内容发送异常：%+v", second)
	}
	batcher.Flush()
	batcher.Close()
	batcher.Close()
	select {
	case <-batcher.done:
	default:
		t.Fatal("Close 返回前必须等待发送流程结束")
	}
	select {
	case event := <-events:
		t.Fatalf("关闭后收到额外事件：%+v", event)
	case <-time.After(2 * streamFlushInterval):
	}
}

func TestStreamBatcherConcurrentAddsAndFlushes(t *testing.T) {
	var combined strings.Builder
	sequence := 0
	batcher := newStreamBatcher("task_1", "article_1", func(event domain.StreamEvent) {
		sequence++
		if event.Seq != sequence {
			t.Errorf("事件序号异常：%d，期望 %d", event.Seq, sequence)
		}
		combined.WriteString(event.Delta)
	})
	t.Cleanup(batcher.Close)

	var workers sync.WaitGroup
	for range 4 {
		workers.Go(func() {
			for range 100 {
				batcher.Add("增量")
				batcher.Flush()
			}
		})
	}
	workers.Wait()
	batcher.Flush()
	batcher.Close()
	if combined.Len() != len("增量")*400 {
		t.Fatalf("并发发送后内容长度异常：%d", combined.Len())
	}
}
