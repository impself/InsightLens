// Package logging 配置终端和文件共用的应用日志。
package logging

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

// Open 创建追加日志；调用方应在全部后台任务退出后关闭返回的文件。
func Open(directory string, terminal io.Writer) (*slog.Logger, *os.File, error) {
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return nil, nil, fmt.Errorf("创建日志目录失败：%w", err)
	}
	file, err := os.OpenFile(filepath.Join(directory, "application.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, nil, fmt.Errorf("打开应用日志失败：%w", err)
	}
	// 优先保存文件，终端关闭后仍然能够保存后续记录。
	handler := slog.NewTextHandler(io.MultiWriter(file, terminal), nil)
	return slog.New(handler), file, nil
}
