package model

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

func contextPipe(t *testing.T, ctx context.Context) (*io.PipeReader, *io.PipeWriter) {
	t.Helper()
	reader, writer := io.Pipe()
	closed := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		defer close(closed)
		if err := reader.CloseWithError(context.Cause(ctx)); err != nil {
			t.Error(err)
		}
	})
	t.Cleanup(func() {
		if !stop() {
			<-closed
		}
		if err := reader.Close(); err != nil {
			t.Error(err)
		}
		if err := writer.Close(); err != nil {
			t.Error(err)
		}
	})
	return reader, writer
}

func TestIdleReaderCancelsBlockedRead(t *testing.T) {
	ctx, cancel := context.WithCancelCause(t.Context())
	defer cancel(nil)
	reader, _ := contextPipe(t, ctx)
	idle := &idleReader{reader: reader, timeout: 30 * time.Millisecond, cancel: cancel}
	count, err := idle.Read(make([]byte, 1))
	if count != 0 || err == nil || !errors.Is(context.Cause(ctx), errStreamIdle) {
		t.Fatalf("空闲超时未结束阻塞读取：count=%d，err=%v，cause=%v", count, err, context.Cause(ctx))
	}
}

func TestIdleReaderSuccessfulReadStopsTimeoutCallback(t *testing.T) {
	ctx, cancel := context.WithCancelCause(t.Context())
	defer cancel(nil)
	reader, writer := contextPipe(t, ctx)
	written := make(chan error, 1)
	go func() {
		_, err := writer.Write([]byte("数据"))
		written <- err
	}()
	idle := &idleReader{reader: reader, timeout: 250 * time.Millisecond, cancel: cancel}
	data := make([]byte, len("数据"))
	count, err := idle.Read(data)
	if err != nil || string(data[:count]) != "数据" {
		t.Fatalf("读取数据失败：count=%d，err=%v", count, err)
	}
	if err := <-written; err != nil {
		t.Fatal(err)
	}
	select {
	case <-ctx.Done():
		t.Fatalf("读取完成后超时回调仍被执行：%v", context.Cause(ctx))
	case <-time.After(300 * time.Millisecond):
	}
}

func TestIdleReaderPreservesUserCancellation(t *testing.T) {
	ctx, cancel := context.WithCancelCause(t.Context())
	reader, _ := contextPipe(t, ctx)
	cancel(nil)
	idle := &idleReader{reader: reader, timeout: time.Second, cancel: cancel}
	if _, err := idle.Read(make([]byte, 1)); err == nil || !errors.Is(context.Cause(ctx), context.Canceled) {
		t.Fatalf("用户取消未保持原有原因：err=%v，cause=%v", err, context.Cause(ctx))
	}
}
