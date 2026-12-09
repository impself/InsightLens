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
	initial, err := store.Get(t.Context(), id)
	if err != nil || initial.Favorited {
		t.Fatalf("新导入文章的收藏状态无效：%v，%v", initial.Favorited, err)
	}
	for range 2 {
		if err := store.SetFavorite(t.Context(), id, true); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.SaveArticle(t.Context(), duplicate); err != nil {
		t.Fatal(err)
	}
	classification := domain.Classification{Category: "development", Tags: []string{"Go", "SQLite"}}
	if err := store.SaveClassification(t.Context(), id, document.ContentHash, classification); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveClassification(t.Context(), id, "different-version", classification); err == nil {
		t.Fatal("文章版本不一致时必须拒绝保存分类")
	}
	if err := store.SetCategory(t.Context(), id, "data"); err != nil {
		t.Fatal(err)
	}
	analysis := domain.Analysis{
		ID: uuid.New().String(), ArticleID: id, ContentHash: document.ContentHash,
		Markdown: string(content), Reason: "记录项目模块配置", ReadingVerdict: "skim",
		Classification: classification, CreatedAt: document.CreatedAt,
	}
	if err := store.SaveAnalysis(t.Context(), analysis); err != nil {
		t.Fatal(err)
	}
	invalidClassification := analysis
	invalidClassification.ID = uuid.New().String()
	invalidClassification.Classification.Category = "unknown"
	if err := store.SaveAnalysis(t.Context(), invalidClassification); err == nil {
		t.Fatal("无效分类的分析必须整体拒绝保存")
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
	if entry.Article.Markdown != string(content) || entry.Article.ContentHash != document.ContentHash || len(entry.Analyses) != 1 {
		t.Fatal("重新打开数据库后，原文或内容版本发生变化")
	}
	if entry.Classification.Category != "data" || len(entry.Classification.Tags) != 2 || entry.Classification.Tags[1] != "SQLite" {
		t.Fatal("手动主题或标签未在重新分析及关闭重启后保留")
	}
	var version int
	if err := reopened.db.QueryRowContext(t.Context(), "PRAGMA user_version").Scan(&version); err != nil || version != 8 {
		t.Fatalf("数据库版本无效：%d，%v", version, err)
	}
	tagItems, err := reopened.List(t.Context(), "sqlite")
	if err != nil || len(tagItems) != 1 || tagItems[0].Classification.Category != "data" {
		t.Fatalf("标签查询结果无效：%v，%v", tagItems, err)
	}
	if err := reopened.SaveClassification(t.Context(), id, document.ContentHash, classification); err != nil {
		t.Fatal(err)
	}
	entry, err = reopened.Get(t.Context(), id)
	if err != nil || entry.Classification.Category != "development" || len(entry.Analyses) != 1 {
		t.Fatalf("重新智能分类后，主题或原有报告无效：%v，%v", entry.Classification, err)
	}
	if !entry.Favorited {
		t.Fatal("重新打开数据库后没有保留收藏状态")
	}
	items, err := reopened.List(t.Context(), "模块配置")
	if err != nil || len(items) != 1 || items[0].ID != id {
		t.Fatalf("中文标题查询结果无效：%v，%v", items, err)
	}
	if !items[0].Favorited || items[0].FavoritedAt == "" {
		t.Fatal("历史列表没有返回收藏状态和收藏时间")
	}
	for range 2 {
		if err := reopened.SetFavorite(t.Context(), id, false); err != nil {
			t.Fatal(err)
		}
	}
	entry, err = reopened.Get(t.Context(), id)
	if err != nil || entry.Favorited || entry.Article.ContentHash != document.ContentHash {
		t.Fatalf("取消收藏后文章数据无效：%v，%v", entry.Favorited, err)
	}
	items, err = reopened.List(t.Context(), "")
	if err != nil || len(items) != 1 || items[0].Favorited || items[0].FavoritedAt != "" {
		t.Fatalf("取消收藏后历史列表无效：%v，%v", items, err)
	}
	invalid := domain.Analysis{
		ID: uuid.New().String(), ArticleID: id, ContentHash: "", Markdown: "版本校验", Reason: "检查版本字段", ReadingVerdict: "read",
	}
	if err := reopened.SaveAnalysis(t.Context(), invalid); err == nil || !strings.Contains(err.Error(), "版本") {
		t.Fatalf("未拒绝内容版本不一致的分析：%v", err)
	}
	if err := reopened.SetFavorite(t.Context(), id, true); err != nil {
		t.Fatal(err)
	}
	if err := reopened.Delete(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	items, err = reopened.List(t.Context(), "")
	if err != nil || len(items) != 0 {
		t.Fatalf("删除文章后仍返回记录：%v，%v", items, err)
	}
	var favoriteCount int
	if err := reopened.db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM favorites").Scan(&favoriteCount); err != nil {
		t.Fatal(err)
	}
	if favoriteCount != 0 {
		t.Fatal("删除文章后仍然保留收藏关联")
	}
	var classificationCount int
	if err := reopened.db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM article_classifications").Scan(&classificationCount); err != nil || classificationCount != 0 {
		t.Fatalf("删除文章后仍然保留分类关联：%d，%v", classificationCount, err)
	}
	if err := reopened.SetCategory(t.Context(), id, "development"); err == nil {
		t.Fatal("不存在的文章必须拒绝修改分类")
	}
	for _, favorited := range []bool{true, false} {
		if err := reopened.SetFavorite(t.Context(), id, favorited); err == nil {
			t.Fatal("不存在的文章应当拒绝收藏操作")
		}
	}
}
