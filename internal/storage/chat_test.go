package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
	"uuid"

	"insightlens/internal/domain"
)

func TestArticleChatsPersistIndependently(t *testing.T) {
	directory := filepath.Join("..", "..", ".work", "chat-storage-tests", uuid.New().String())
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
	articles := []domain.Article{}
	turns := []domain.ChatTurn{}
	for _, filename := range []string{"go.mod", "README.md"} {
		content, err := os.ReadFile(filepath.Join("..", "..", filename))
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(content)
		document := domain.Article{ID: uuid.New().String(), Title: filename, SourceURL: "file:" + filename, ContentHash: hex.EncodeToString(hash[:]), Markdown: string(content), CreatedAt: time.Now().UTC().Format(time.RFC3339Nano), Blocks: []domain.Block{{ID: "document", Kind: "document", Text: string(content)}}}
		if _, err := store.SaveArticle(t.Context(), document); err != nil {
			t.Fatal(err)
		}
		turn := domain.ChatTurn{ID: uuid.New().String(), ArticleID: document.ID, ContentHash: document.ContentHash, Question: "当前文件的完整内容是什么？", Markdown: string(content), CreatedAt: time.Now().UTC().Format(time.RFC3339Nano), References: []domain.SourceReference{}, ContextTurnIDs: []string{}, ReadingContext: domain.ReadingContext{Feedback: []domain.FeedbackExample{}}}
		if err := store.SaveChatTurn(t.Context(), turn); err != nil {
			t.Fatal(err)
		}
		articles, turns = append(articles, document), append(turns, turn)
	}
	invalid := turns[0]
	invalid.ID, invalid.ContentHash = uuid.New().String(), "different-version"
	if err := store.SaveChatTurn(t.Context(), invalid); err == nil {
		t.Fatal("需要拒绝与当前文章版本不同的对话")
	}
	invalid = turns[0]
	invalid.ID = uuid.New().String()
	invalid.References = []domain.SourceReference{{SourcePassage: domain.SourcePassage{ArticleID: articles[1].ID, ContentHash: articles[1].ContentHash}}}
	if err := store.SaveChatTurn(t.Context(), invalid); err == nil {
		t.Fatal("需要拒绝引用其他文章的对话")
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store = nil
	store, err = Open(t.Context(), directory)
	if err != nil {
		t.Fatal(err)
	}
	for index, article := range articles {
		history, err := store.ChatHistory(t.Context(), article.ID)
		if err != nil || !reflect.DeepEqual(history, []domain.ChatTurn{turns[index]}) {
			t.Fatalf("文章对话没有独立保存：%v，%v", history, err)
		}
	}
	memory := domain.ChatMemory{ArticleID: articles[0].ID, ContentHash: articles[0].ContentHash, SourceTurnID: turns[0].ID, Kind: "note", Text: "module insightlens"}
	saved, err := store.SaveChatMemory(t.Context(), memory)
	if err != nil {
		t.Fatal(err)
	}
	saved.Kind, saved.Text = "correction", "请按 go.mod 中的版本解释依赖。"
	updated, err := store.SaveChatMemory(t.Context(), saved)
	if err != nil || updated.ID != saved.ID || updated.CreatedAt != saved.CreatedAt {
		t.Fatalf("编辑记忆没有保留来源与创建时间：%v", err)
	}
	invalidMemory := memory
	invalidMemory.SourceTurnID = turns[1].ID
	if _, err := store.SaveChatMemory(t.Context(), invalidMemory); err == nil {
		t.Fatal("需要拒绝其他文章的记忆来源")
	}
	invalidMemory = memory
	invalidMemory.ContentHash = "another-version"
	if _, err := store.SaveChatMemory(t.Context(), invalidMemory); err == nil {
		t.Fatal("需要拒绝其他文章版本的记忆")
	}
	if err := store.DeleteChatMemory(t.Context(), articles[1].ID, saved.ID); err == nil {
		t.Fatal("需要拒绝通过其他文章删除记忆")
	}
	memories, err := store.ChatMemories(t.Context(), articles[1].ID)
	if err != nil || len(memories) != 0 {
		t.Fatalf("记忆影响了其他文章：%v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store = nil
	store, err = Open(t.Context(), directory)
	if err != nil {
		t.Fatal(err)
	}
	memories, err = store.ChatMemories(t.Context(), articles[0].ID)
	if err != nil || len(memories) != 1 || memories[0] != updated {
		t.Fatalf("记忆没有在重新打开后保留：%v", err)
	}
	if err := store.DeleteChatMemory(t.Context(), articles[0].ID, saved.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SaveChatMemory(t.Context(), memory); err != nil {
		t.Fatal(err)
	}
	otherMemory := domain.ChatMemory{ArticleID: articles[1].ID, ContentHash: articles[1].ContentHash, SourceTurnID: turns[1].ID, Kind: "note", Text: articles[1].Title}
	if _, err := store.SaveChatMemory(t.Context(), otherMemory); err != nil {
		t.Fatal(err)
	}
	if err := store.ClearChat(t.Context(), articles[0].ID); err != nil {
		t.Fatal(err)
	}
	history, err := store.ChatHistory(t.Context(), articles[0].ID)
	if err != nil || len(history) != 0 {
		t.Fatalf("对话没有清空：%v", err)
	}
	memories, err = store.ChatMemories(t.Context(), articles[0].ID)
	if err != nil || len(memories) != 0 {
		t.Fatalf("清空对话后关联记忆没有同时清除：%v", err)
	}
	memories, err = store.ChatMemories(t.Context(), articles[1].ID)
	if err != nil || len(memories) != 1 {
		t.Fatalf("清空对话影响了其他文章的记忆：%v", err)
	}
	history, err = store.ChatHistory(t.Context(), articles[1].ID)
	if err != nil || len(history) != 1 {
		t.Fatalf("清空对话影响了其他文章：%v", err)
	}
	if err := store.Delete(t.Context(), articles[1].ID); err != nil {
		t.Fatal(err)
	}
	var remaining int
	if err := store.db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM article_chat_turns").Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("删除文章后对话需要同时清除：%d，%v", remaining, err)
	}
	if err := store.db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM article_chat_memories").Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("删除文章后记忆需要同时清除：%d，%v", remaining, err)
	}
}
