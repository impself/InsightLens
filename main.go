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
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"

	"insightlens/internal/config"
	"insightlens/internal/domain"
	"insightlens/internal/library"
	"insightlens/internal/storage"
)

// 前端构建产物（frontend/dist）整体内嵌，程序不依赖外部静态文件
//
//go:embed all:frontend/dist
var frontendFiles embed.FS

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run 完成启动序列：读取配置 → 打开存储与日志 → 装配 Library → 创建主窗口。
func run() error {
	envPath := flag.String("env", ".env", "环境配置文件路径")
	flag.Parse()
	settings, err := config.Load(*envPath)
	if err != nil {
		return err
	}
	store, err := storage.Open(context.Background(), settings.DataDir)
	if err != nil {
		return err
	}
	defer store.Close()
	logFile, err := os.OpenFile(filepath.Join(settings.DataDir, "application.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("打开应用日志失败：%w", err)
	}
	defer logFile.Close()
	log.SetOutput(logFile)
	frontend, err := fs.Sub(frontendFiles, "frontend/dist")
	if err != nil {
		return fmt.Errorf("读取应用界面失败：%w", err)
	}
	mygo.SetFrontend(frontend)
	mygo.App.SetName("InsightLens")
	mygo.App.SetVersion("0.1.0")
	mygo.App.SetPath(mygo.PathUserData, settings.DataDir)
	mygo.App.SetLocale("zh-Hans")
	progress := mygo.NewEvent[domain.Progress]("analysis:progress")
	var window *mygo.Window
	service := library.New(store, *envPath, settings.DataDir, func(update domain.Progress) {
		// 窗口尚未创建时丢弃进度事件；发送失败只记日志，不拖垮任务
		if window == nil {
			return
		}
		if err := progress.Emit(window, update); err != nil && !errors.Is(err, context.Canceled) {
			log.Print("发送任务进度失败")
		}
	}, mygo.Shell.OpenExternal, func(text string) error {
		// 写入后回读校验：系统剪贴板偶发丢写时给出明确提示
		mygo.Clipboard.WriteText(text)
		if mygo.Clipboard.ReadText() != text {
			return fmt.Errorf("复制 Markdown 失败，请重试")
		}
		return nil
	})
	mygo.Bind(service)
	mygo.App.WhenReady(func() {
		window = mygo.NewWindow(mygo.WindowOptions{
			Title: "InsightLens · 个人智能阅读馆", URL: "/",
			Width: 1280, Height: 860, MinWidth: 900, MinHeight: 640,
			BackgroundColor: "#f4f6fa", StateKey: "main",
		})
		// 关窗即取消任务，别让后台导入/分析变成孤儿
		window.OnClosed(service.Cancel)
	})
	mygo.App.OnWindowAllClosed(mygo.App.Quit)
	return mygo.App.Run()
}
