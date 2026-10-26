// Command verify 是无界面的命令行验证工具，复用与桌面应用完全相同的链路。
// -url 导入真实文章并输出摘要；-analyze 分析已保存文章并输出最新报告；
// -images 配合 -analyze，包含图片分析（默认仅正文）；
// 不带参数输出当前配置状态。用法记录在 docs/verification.md。
package main

import (
	"context"
	"encoding/json/v2"
	"flag"
	"fmt"
	"os"

	"insightlens/internal/config"
	"insightlens/internal/domain"
	"insightlens/internal/library"
	"insightlens/internal/storage"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run 加载与桌面应用相同的配置和存储：进度打到 stderr，结果以 JSON 打到 stdout。
func run() error {
	envPath := flag.String("env", ".env", "环境配置文件路径")
	sourceURL := flag.String("url", "", "导入的真实公众号文章 URL")
	articleID := flag.String("analyze", "", "分析已经保存的文章 ID")
	images := flag.Bool("images", false, "分析时包含图片")
	flag.Parse()
	settings, err := config.Load(*envPath)
	if err != nil {
		return err
	}
	ctx := context.Background()
	store, err := storage.Open(ctx, settings.DataDir)
	if err != nil {
		return err
	}
	defer store.Close()
	service := library.New(store, *envPath, settings.DataDir, func(p domain.Progress) {
		if p.Message != "" {
			fmt.Fprintln(os.Stderr, p.Message)
		}
	}, func(string) error { return fmt.Errorf("验证程序不提供桌面打开操作") }, func(string) error { return fmt.Errorf("验证程序不提供剪贴板操作") })
	var result any
	if *sourceURL != "" {
		entry, err := service.Import(ctx, *sourceURL)
		if err != nil {
			return err
		}
		result = struct {
			ID        string `json:"id"`
			Title     string `json:"title"`
			Blocks    int    `json:"blocks"`
			Images    int    `json:"images"`
			Character int    `json:"characters"`
		}{entry.Article.ID, entry.Article.Title, len(entry.Article.Blocks), len(entry.Article.Images), len([]rune(entry.Article.Markdown))}
	} else if *articleID != "" {
		entry, err := service.Analyze(ctx, *articleID, *images)
		if err != nil {
			return err
		}
		result = entry.Analyses[0]
	} else {
		result, err = service.Configuration()
		if err != nil {
			return err
		}
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(os.Stdout, string(encoded))
	return err
}
