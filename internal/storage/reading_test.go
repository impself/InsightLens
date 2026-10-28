package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
	"uuid"

	"insightlens/internal/domain"
)

func TestReadingPreferencesFeedbackAndSourcesPersist(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(content)
	document := domain.Article{
		ID: uuid.New().String(), Title: "InsightLens README", Author: "InsightLens", SourceURL: "file:README.md",
		ContentHash: hex.EncodeToString(hash[:]), Markdown: string(content), CreatedAt: time.Now().UTC().Format(time.RFC3339Nano),
		Blocks: []domain.Block{{ID: "readme", Kind: "document", Text: string(content)}}, Images: []domain.Image{},
	}
	directory := filepath.Join("..", "..", ".work", "reading-tests", uuid.New().String())
	store, err := Open(t.Context(), directory)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if store != nil {
			if err := store.Close(); err != nil {
				t.Error(err)
			}
		}
	})
	id, err := store.SaveArticle(t.Context(), document)
	if err != nil {
		t.Fatal(err)
	}
	preferences := domain.ReadingPreferences{Project: "InsightLens", Goal: "理解 Go 后台任务的取消", Focus: "运行条件和原文依据"}
	if err := store.SaveReadingPreferences(t.Context(), preferences); err != nil {
		t.Fatal(err)
	}
	feedback := domain.ReadingFeedback{Value: "useful", Note: "README 说明了应用的取消操作与配置条件"}
	if err := store.SaveFeedback(t.Context(), id, feedback); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveFeedback(t.Context(), "missing-article", feedback); err == nil {
		t.Fatal("需要拒绝不存在文章的阅读反馈")
	}
	found, err := store.SearchPassages(t.Context(), []string{"MAX_CONCURRENT_ANALYSES"})
	if err != nil || found.Total != 1 || len(found.Passages) != 1 || found.Passages[0].Text != string(content) {
		t.Fatalf("正文检索未返回真实项目文档：%v，%v", found, err)
	}
	passages, err := store.ArticlePassages(t.Context(), []string{id})
	if err != nil || !reflect.DeepEqual(found.Passages, passages) {
		t.Fatalf("比较文章没有读取完整原文片段：%v", err)
	}
	if _, err := store.ArticlePassages(t.Context(), []string{id, "missing-article"}); err == nil {
		t.Fatal("比较资料缺失时需要返回错误")
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store = nil
	reopened, err := Open(t.Context(), directory)
	if err != nil {
		t.Fatal(err)
	}
	store = reopened
	context, err := store.ReadingContext(t.Context())
	if err != nil || !reflect.DeepEqual(context.Preferences, preferences) || len(context.Feedback) != 1 || context.Feedback[0].Feedback != feedback {
		t.Fatalf("阅读目标与反馈没有保留：%v，%v", context, err)
	}
	entry, err := store.Get(t.Context(), id)
	if err != nil || entry.Feedback != feedback || entry.Article.ContentHash != document.ContentHash {
		t.Fatalf("反馈或原文版本无效：%v", err)
	}
	if err := store.SaveReadingPreferences(t.Context(), domain.ReadingPreferences{Goal: strings.Repeat("中", 1501)}); err == nil {
		t.Fatal("无效目标不能写入数据库")
	}
	if err := store.Delete(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	found, err = store.SearchPassages(t.Context(), []string{"MAX_CONCURRENT_ANALYSES"})
	if err != nil || found.Total != 0 || len(found.Passages) != 0 {
		t.Fatalf("删除文章后正文不应继续返回：%v", err)
	}
	context, err = store.ReadingContext(t.Context())
	if err != nil || len(context.Feedback) != 0 {
		t.Fatalf("删除文章后反馈需要同时清除：%v", err)
	}
}
