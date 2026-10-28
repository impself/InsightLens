// InsightLens 桌面应用入口：装配配置、存储与 mygo 窗口。
// Go 负责业务与数据，前端构建产物内嵌进二进制，发布只需一个 exe。
package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net/url"
	"os"
	"strings"

	"github.com/egoist/mygo"

	"insightlens/internal/config"
	"insightlens/internal/domain"
	"insightlens/internal/library"
	"insightlens/internal/logging"
	"insightlens/internal/storage"
)

// 前端构建产物（frontend/dist）整体内嵌，程序不依赖外部静态文件
//
//go:embed all:frontend/dist
var frontendFiles embed.FS

// Desktop 提供需要用户点击才能读取的系统剪贴板操作。
type Desktop struct{}

func (*Desktop) ClipboardURL() (string, error) {
	text := strings.TrimSpace(mygo.Clipboard.ReadText())
	parsed, err := url.Parse(text)
	if err != nil || parsed.Scheme != "https" || !strings.EqualFold(parsed.Hostname(), "mp.weixin.qq.com") || parsed.User != nil {
		return "", fmt.Errorf("剪贴板中需要包含一个完整的 HTTPS 微信公众号文章链接")
	}
	return text, nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run 完成启动序列：读取配置 → 打开存储与日志 → 装配 Library → 创建主窗口。
func run() (resultErr error) {
	envPath := flag.String("env", ".env", "环境配置文件路径")
	flag.Parse()
	settings, err := config.Load(*envPath)
	if err != nil {
		return err
	}
	logger, logFile, err := logging.Open(settings.DataDir, os.Stderr)
	if err != nil {
		return err
	}
	slog.SetDefault(logger)
	defer func() {
		if resultErr != nil {
			slog.Error("应用运行失败", "error", resultErr)
		} else {
			slog.Info("应用已退出")
		}
		if err := logFile.Close(); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("关闭应用日志失败：%w", err))
		}
	}()
	slog.Info("应用启动", "log_file", logFile.Name(), "max_concurrent_imports", settings.MaxConcurrentImports, "max_concurrent_analyses", settings.MaxConcurrentAnalyses)
	store, err := storage.Open(context.Background(), settings.DataDir)
	if err != nil {
		return err
	}
	defer func() {
		if err := store.Close(); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("关闭文章存储失败：%w", err))
		}
	}()
	frontend, err := fs.Sub(frontendFiles, "frontend/dist")
	if err != nil {
		return fmt.Errorf("读取应用界面失败：%w", err)
	}
	mygo.SetFrontend(frontend)
	mygo.App.SetName("InsightLens")
	mygo.App.SetVersion("0.1.0")
	mygo.App.SetPath(mygo.PathUserData, settings.DataDir)
	mygo.App.SetLocale("zh-Hans")
	progress := mygo.NewEvent[domain.Task]("analysis:progress")
	stream := mygo.NewEvent[domain.StreamEvent]("analysis:stream")
	var window *mygo.Window
	service := library.New(store, *envPath, settings.DataDir, func(update domain.Task) {
		// 窗口尚未创建时丢弃进度事件；发送失败只记日志，不拖垮任务
		if window == nil {
			return
		}
		if err := progress.Emit(window, update); err != nil && !errors.Is(err, context.Canceled) {
			slog.Warn("发送任务进度失败", "task_id", update.ID)
		}
	}, func(event domain.StreamEvent) {
		// 思考流事件与进度事件同一待遇：无窗口丢弃，失败只记日志
		if window == nil {
			return
		}
		if err := stream.Emit(window, event); err != nil && !errors.Is(err, context.Canceled) {
			slog.Warn("发送思考流事件失败", "task_id", event.TaskID)
		}
	}, mygo.Shell.OpenExternal, func(text string) error {
		// 写入后回读校验：系统剪贴板偶发丢写时给出明确提示
		mygo.Clipboard.WriteText(text)
		if mygo.Clipboard.ReadText() != text {
			return fmt.Errorf("复制 Markdown 失败，请重试")
		}
		return nil
	}, settings.MaxConcurrentImports, settings.MaxConcurrentAnalyses)
	defer service.Close()
	mygo.Bind(service)
	mygo.Bind(&Desktop{})
	mygo.App.WhenReady(func() {
		window = mygo.NewWindow(mygo.WindowOptions{
			Title: "InsightLens · 个人智能阅读馆", URL: "/",
			Width: 1280, Height: 860, MinWidth: 900, MinHeight: 640,
			BackgroundColor: "#f4f6fa", StateKey: "main",
		})
		// 关窗即取消任务，别让后台导入/分析变成孤儿
		window.OnClosed(service.CancelAll)
	})
	mygo.App.OnWindowAllClosed(mygo.App.Quit)
	return mygo.App.Run()
}
