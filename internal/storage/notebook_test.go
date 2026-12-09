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

func notebookArticle(t *testing.T, store *Store, filename string) domain.Article {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("..", "..", filename))
	if err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(content)
	article := domain.Article{ID: uuid.New().String(), Title: filename, SourceURL: "file:" + filename, ContentHash: hex.EncodeToString(hash[:]), Markdown: string(content), Blocks: []domain.Block{{ID: "document", Text: string(content)}}, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
	if _, err := store.SaveArticle(t.Context(), article); err != nil {
		t.Fatal(err)
	}
	return article
}

func TestNotebookPersistsSourcesAndRejectsStaleEdits(t *testing.T) {
	directory := filepath.Join("..", "..", ".work", "notebook-tests", uuid.New().String())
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
	article := notebookArticle(t, store, "go.mod")
	other := notebookArticle(t, store, "README.md")
	if err := store.SaveClassification(t.Context(), article.ID, article.ContentHash, domain.Classification{Category: "development", Tags: []string{"Go", "module"}}); err != nil {
		t.Fatal(err)
	}
	turn := domain.ChatTurn{ID: uuid.New().String(), ArticleID: article.ID, ContentHash: article.ContentHash, Question: article.Title, Markdown: article.Markdown, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
	if err := store.SaveChatTurn(t.Context(), turn); err != nil {
		t.Fatal(err)
	}
	input := domain.ReadingNote{ArticleID: article.ID, ContentHash: article.ContentHash, Title: "项目依赖", Markdown: article.Markdown, Kind: "question", Tags: []string{"Go", "依赖"}, Source: domain.NoteSource{Selection: domain.ChatSelection{BlockID: "document", Quote: "module insightlens"}, TurnID: turn.ID}}
	note, err := store.SaveReadingNote(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}
	if note.Revision != 1 || note.Source.Question != turn.Question || note.Source.Answer != turn.Markdown {
		t.Fatal("笔记来源需要由服务器读取并保存")
	}
	previous := note
	note.Completed, note.Pinned = true, true
	note, err = store.SaveReadingNote(t.Context(), note)
	if err != nil || note.Revision != 2 || note.CreatedAt != previous.CreatedAt {
		t.Fatalf("笔记更新失败：%v", err)
	}
	if _, err := store.SaveReadingNote(t.Context(), previous); err == nil {
		t.Fatal("需要拒绝过期编辑")
	}
	if err := store.DeleteReadingNote(t.Context(), note.ID, previous.Revision); err == nil {
		t.Fatal("需要拒绝使用过期版本删除")
	}
	for _, field := range []string{"article", "version", "quote", "turn"} {
		invalid := input
		switch field {
		case "article":
			invalid.ArticleID = other.ID
		case "version":
			invalid.ContentHash = other.ContentHash
		case "quote":
			invalid.Source.Selection.Quote = "不存在于 go.mod 的原文摘录"
		case "turn":
			invalid.Source.TurnID = "missing-turn"
		}
		if _, err := store.SaveReadingNote(t.Context(), invalid); err == nil {
			t.Fatalf("需要拒绝无效来源：%s", field)
		}
	}
	if err := store.ClearChat(t.Context(), article.ID); err != nil {
		t.Fatal(err)
	}
	retained, err := store.ReadingNote(t.Context(), note.ID)
	if err != nil || !reflect.DeepEqual(retained, note) {
		t.Fatalf("清空问答影响了笔记及来源快照：%v", err)
	}
	if _, err := store.SaveReadingState(t.Context(), article.ID, "revisit"); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveReadingPreferences(t.Context(), domain.ReadingPreferences{DisplayName: "阅读者", Interests: []string{"Go", "SQLite"}, Depth: "practical", Goal: "理解项目运行条件"}); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store = nil
	store, err = Open(t.Context(), directory)
	if err != nil {
		t.Fatal(err)
	}
	retained, err = store.ReadingNote(t.Context(), note.ID)
	if err != nil || !reflect.DeepEqual(retained, note) {
		t.Fatalf("重启后笔记内容无效：%v", err)
	}
	page, err := store.ReadingNotes(t.Context(), domain.NoteQuery{Query: "module insightlens", Tag: "Go", Status: "done", PinnedOnly: true})
	if err != nil || page.Total != 1 || page.Items[0].ID != note.ID {
		t.Fatalf("笔记组合查询无效：%v", err)
	}
	page, err = store.ReadingNotes(t.Context(), domain.NoteQuery{ArticleID: other.ID})
	if err != nil || page.Total != 0 {
		t.Fatalf("笔记影响了其他文章：%v", err)
	}
	profile, err := store.ReaderProfile(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if profile.Statistics.Articles != 2 || profile.Statistics.Notes != 1 || profile.Statistics.Revisit != 1 || profile.Statistics.Read != 0 || profile.Statistics.OpenQuestions != 0 || profile.Preferences.DisplayName != "阅读者" {
		t.Fatalf("画像统计与明确记录不一致：%+v", profile.Statistics)
	}
	if len(profile.RecentNotes) != 1 || len(profile.Review) != 1 || !strings.Contains(profile.RecentNotes[0].Title, "依赖") {
		t.Fatal("画像缺少来源记录")
	}
	for _, tag := range profile.Tags {
		if tag.Name != "Go" {
			continue
		}
		if len(tag.Sources) != 2 || tag.Articles != 1 || tag.Notes != 1 {
			t.Fatal("标签需要分别保留真实文章分类和笔记来源")
		}
		for _, source := range tag.Sources {
			if source.ArticleID != article.ID || source.ArticleTitle != article.Title || (source.NoteID != "" && source.NoteID != note.ID) {
				t.Fatal("标签关联了其他来源")
			}
		}
	}
	if err := store.Delete(t.Context(), article.ID); err != nil {
		t.Fatal(err)
	}
	profile, err = store.ReaderProfile(t.Context())
	if err != nil || profile.Statistics.Notes != 0 || profile.Statistics.Revisit != 0 {
		t.Fatalf("删除文章后关联笔记和状态需要同时删除：%v", err)
	}
}
