package storage

import (
	"fmt"
	"path/filepath"
	"testing"
	"uuid"

	"insightlens/internal/domain"
)

func TestReadingNotesPaginationAndLiteralSearch(t *testing.T) {
	store, err := Open(t.Context(), filepath.Join("..", "..", ".work", "note-page-tests", uuid.New().String()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	article := notebookArticle(t, store, "go.mod")
	for index := range 41 {
		_, err := store.SaveReadingNote(t.Context(), domain.ReadingNote{ArticleID: article.ID, ContentHash: article.ContentHash, Title: fmt.Sprintf("go.mod 记录 %02d", index), Markdown: article.Markdown, Kind: "note", Tags: []string{"Go"}, Pinned: index == 0})
		if err != nil {
			t.Fatal(err)
		}
	}
	first, err := store.ReadingNotes(t.Context(), domain.NoteQuery{Tag: "Go"})
	if err != nil || first.Total != 41 || len(first.Items) != 40 || !first.HasMore || !first.Items[0].Pinned {
		t.Fatalf("笔记第一页数量或置顶次序无效：%v", err)
	}
	last, err := store.ReadingNotes(t.Context(), domain.NoteQuery{Tag: "Go", Offset: 40})
	if err != nil || len(last.Items) != 1 || last.HasMore || last.Total != 41 {
		t.Fatalf("笔记继续加载范围无效：%v", err)
	}
	for _, item := range first.Items {
		if item.ID == last.Items[0].ID {
			t.Fatal("继续加载出现重复笔记")
		}
	}
	empty, err := store.ReadingNotes(t.Context(), domain.NoteQuery{Query: "%_' OR 1=1"})
	if err != nil || empty.Total != 0 {
		t.Fatalf("查询需要按输入文字匹配：%v", err)
	}
}
