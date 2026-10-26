package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"uuid"

	"insightlens/internal/domain"
)

func TestRealDatabasePersistsLocalSourceAcrossReopen(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(content)
	document := domain.Article{
		ID: uuid.New().String(), Title: "InsightLens 模块配置", Author: "InsightLens",
		SourceURL: "file:go.mod", Markdown: string(content), ContentHash: hex.EncodeToString(hash[:]),
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
		Blocks:    []domain.Block{{ID: "module", Kind: "code", Text: string(content)}}, Images: []domain.Image{},
	}
	directory := filepath.Join("..", "..", ".work", "storage-tests", uuid.New().String())
	store, err := Open(t.Context(), directory)
	if err != nil {
		t.Fatal(err)
	}
	id, err := store.SaveArticle(t.Context(), document)
	if err != nil {
		t.Fatal(err)
	}
	duplicate := document
	duplicate.ID = uuid.New().String()
	duplicateID, err := store.SaveArticle(t.Context(), duplicate)
	if err != nil || duplicateID != id {
		t.Fatalf("重复导入未返回已有文章：%q，%v", duplicateID, err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(t.Context(), directory)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := reopened.Close(); err != nil {
			t.Error(err)
		}
	})
	entry, err := reopened.Get(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if entry.Article.Markdown != string(content) || entry.Article.ContentHash != document.ContentHash || len(entry.Analyses) != 0 {
		t.Fatal("重新打开数据库后，原文或内容版本发生变化")
	}
	items, err := reopened.List(t.Context(), "模块配置")
	if err != nil || len(items) != 1 || items[0].ID != id {
		t.Fatalf("中文标题查询结果无效：%v，%v", items, err)
	}
	invalid := domain.Analysis{
		ID: uuid.New().String(), ArticleID: id, ContentHash: "", Markdown: "版本校验", Reason: "检查版本字段", ReadingVerdict: "read",
	}
	if err := reopened.SaveAnalysis(t.Context(), invalid); err == nil || !strings.Contains(err.Error(), "版本") {
		t.Fatalf("未拒绝内容版本不一致的分析：%v", err)
	}
	if err := reopened.Delete(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	items, err = reopened.List(t.Context(), "")
	if err != nil || len(items) != 0 {
		t.Fatalf("删除文章后仍返回记录：%v，%v", items, err)
	}
}
