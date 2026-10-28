package model

import (
	"encoding/json/v2"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"insightlens/internal/config"
	"insightlens/internal/domain"
	"insightlens/internal/storage"
)

// 此检查只在明确提供独立真实数据库目录时调用已有模型服务。
func TestResearchWithRealLibrary(t *testing.T) {
	directory := os.Getenv("INSIGHTLENS_RESEARCH_DATA_DIR")
	if directory == "" {
		t.Skip("需要独立真实数据库目录")
	}
	settings, err := config.Load(filepath.Join("..", "..", ".env"))
	if err != nil {
		t.Fatal(err)
	}
	store, err := storage.Open(t.Context(), directory)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	client, err := New(&http.Client{Timeout: settings.RequestTimeout}, settings.BaseURL, settings.APIKey, settings.ModelName)
	if err != nil {
		t.Fatal(err)
	}
	found, err := store.SearchPassages(t.Context(), []string{"Agent", "验证", "多智能体", "任务分工"})
	if err != nil || len(found.Passages) == 0 {
		t.Fatalf("需要真实正文检索结果：%v", err)
	}
	readingContext, err := store.ReadingContext(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	payload := struct {
		Mode           string                 `json:"mode"`
		Question       string                 `json:"question"`
		Passages       []domain.SourcePassage `json:"passages"`
		ReadingContext domain.ReadingContext  `json:"readingContext"`
	}{"research", "有哪些文章介绍了多个 Agent 的任务分工和验证方法？", found.Passages, readingContext}
	content, err := client.completeJSON(t.Context(), researchInstruction, payload, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "..", "research-response.json"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(found)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "..", "research-sources.json"), encoded, 0o600); err != nil {
		t.Fatal(err)
	}
	result, err := parseResearch(content, "research", found.Passages, readingContext)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.References) == 0 {
		t.Fatal("真实资料分析缺少引用")
	}
	t.Logf("真实资料回答包含 %d 项经过匹配的原文依据", len(result.References))
}
