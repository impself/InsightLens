package logging

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"uuid"
)

func loggingDirectory(t *testing.T) string {
	t.Helper()
	directory := filepath.Join("..", "..", ".work", "logging-tests", uuid.New().String())
	if err := os.MkdirAll(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	return directory
}

func TestConcurrentLogsReachFileAndTerminalAndAppend(t *testing.T) {
	directory := filepath.Join(loggingDirectory(t), "data")
	reader, writer := io.Pipe()
	var terminal bytes.Buffer
	var copyErr error
	copied := make(chan struct{})
	go func() {
		_, copyErr = io.Copy(&terminal, reader)
		close(copied)
	}()
	t.Cleanup(func() {
		if err := writer.Close(); err != nil {
			t.Error(err)
		}
		<-copied
		if copyErr != nil {
			t.Error(copyErr)
		}
		if err := reader.Close(); err != nil {
			t.Error(err)
		}
	})
	logger, file, err := Open(directory, writer)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := file.Close(); err != nil {
			t.Error(err)
		}
	})
	var workers sync.WaitGroup
	for index := range 100 {
		workers.Go(func() {
			logger.Info("任务已完成", "task_id", index, "stage", "completed")
		})
	}
	workers.Wait()

	// 重新打开同一个真实文件，检查后续记录追加保存。
	secondLogger, secondFile, err := Open(directory, writer)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := secondFile.Close(); err != nil {
			t.Error(err)
		}
	})
	secondLogger.Error("任务失败", "task_id", "failed-task", "error", "正文为空")
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	<-copied
	data, err := os.ReadFile(filepath.Join(directory, "application.log"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, terminal.Bytes()) {
		t.Fatal("文件日志与终端输出不一致")
	}
	if bytes.Count(data, []byte("\n")) != 101 {
		t.Fatal("并发记录或追加记录数量不完整")
	}
	for _, token := range []string{"time=", "level=INFO", "level=ERROR", "任务已完成", "task_id=failed-task", "stage=completed", "error=正文为空"} {
		if !strings.Contains(string(data), token) {
			t.Fatalf("日志缺少 %q", token)
		}
	}
}

func TestOpenRejectsUnwritableLogLocation(t *testing.T) {
	t.Run("数据目录是文件", func(t *testing.T) {
		directory := filepath.Join(loggingDirectory(t), "data")
		if err := os.WriteFile(directory, []byte("InsightLens"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, _, err := Open(directory, os.Stderr); err == nil {
			t.Fatal("无法创建日志目录时应当返回错误")
		}
	})
	t.Run("日志路径是目录", func(t *testing.T) {
		directory := loggingDirectory(t)
		if err := os.Mkdir(filepath.Join(directory, "application.log"), 0o700); err != nil {
			t.Fatal(err)
		}
		if _, _, err := Open(directory, os.Stderr); err == nil {
			t.Fatal("无法打开日志文件时应当返回错误")
		}
	})
}
