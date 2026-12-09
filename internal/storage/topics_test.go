package storage

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"uuid"

	"insightlens/internal/domain"
)

func TestTopicsKeepSharedSourcesAndScopeNotes(t *testing.T) {
	store, err := Open(t.Context(), filepath.Join("..", "..", ".work", "topic-tests", uuid.New().String()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	article := notebookArticle(t, store, "go.mod")
	other := notebookArticle(t, store, "README.md")
	topic, err := store.SaveTopic(t.Context(), domain.Topic{Title: "Go 项目依赖", Goal: "理解本项目使用的依赖及其作用"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.SaveTopic(t.Context(), domain.Topic{Title: "项目说明", Goal: "核对项目说明与配置"})
	if err != nil {
		t.Fatal(err)
	}
	topic, err = store.SetTopicArticles(t.Context(), topic.ID, topic.Revision, []string{article.ID})
	if err != nil {
		t.Fatal(err)
	}
	second, err = store.SetTopicArticles(t.Context(), second.ID, second.Revision, []string{article.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.SetTopicArticles(t.Context(), topic.ID, topic.Revision-1, []string{}); err == nil {
		t.Fatal("应拒绝过期的资料选择")
	}
	if _, err := store.SetTopicArticles(t.Context(), topic.ID, topic.Revision, []string{other.ID, "missing"}); err == nil {
		t.Fatal("应拒绝包含不存在文章的选择")
	}
	workspace, err := store.TopicWorkspace(t.Context(), topic.ID)
	if err != nil || !slices.Equal(workspace.ArticleIDs, []string{article.ID}) {
		t.Fatalf("失败的关联更改应保留原资料：%v", err)
	}
	input := domain.ReadingNote{ArticleID: article.ID, ContentHash: article.ContentHash, Title: "依赖声明", Markdown: article.Markdown, Kind: "question", Tags: []string{"Go"}}
	note, err := store.SaveTopicNote(t.Context(), topic.ID, input)
	if err != nil {
		t.Fatal(err)
	}
	input.Title = "其他阅读记录"
	if _, err := store.SaveReadingNote(t.Context(), input); err != nil {
		t.Fatal(err)
	}
	page, err := store.ReadingNotes(t.Context(), domain.NoteQuery{TopicID: topic.ID})
	if err != nil || page.Total != 1 || page.Items[0].ID != note.ID {
		t.Fatalf("专题只应显示主动关联的笔记：%v", err)
	}
	if _, err := store.SaveTopicNote(t.Context(), topic.ID, domain.ReadingNote{ArticleID: other.ID, ContentHash: other.ContentHash, Title: "项目说明", Markdown: other.Markdown, Kind: "note"}); err == nil {
		t.Fatal("应拒绝专题范围外的来源")
	}
	second, err = store.SetTopicNotes(t.Context(), second.ID, second.Revision, []string{note.ID})
	if err != nil {
		t.Fatal(err)
	}
	workspace, err = store.TopicWorkspace(t.Context(), topic.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.SetTopicArticles(t.Context(), topic.ID, workspace.Revision, []string{}); err != nil {
		t.Fatal(err)
	}
	page, err = store.ReadingNotes(t.Context(), domain.NoteQuery{TopicID: topic.ID})
	if err != nil || page.Total != 0 {
		t.Fatalf("取消文章关联后，专题笔记范围应同步更改：%v", err)
	}
	if _, err := store.ReadingNote(t.Context(), note.ID); err != nil {
		t.Fatal("取消专题关联不能删除全局笔记", err)
	}
	if err := store.DeleteTopic(t.Context(), second.ID, second.Revision); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(t.Context(), article.ID); err != nil {
		t.Fatal("删除专题不能删除文章", err)
	}
	if _, err := store.ReadingNote(t.Context(), note.ID); err != nil {
		t.Fatal("删除专题不能删除笔记", err)
	}
}

func TestNoveltyCandidatesRequireExplicitReadingRecords(t *testing.T) {
	store, err := Open(t.Context(), filepath.Join("..", "..", ".work", "topic-tests", uuid.New().String()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	target := notebookArticle(t, store, "go.mod")
	prior := notebookArticle(t, store, "README.md")
	outside := notebookArticle(t, store, "AGENTS.md")
	topic, err := store.SaveTopic(t.Context(), domain.Topic{Title: "项目阅读", Goal: "核对项目依赖与说明"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.SetTopicArticles(t.Context(), topic.ID, topic.Revision, []string{target.ID, prior.ID}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetFavorite(t.Context(), prior.ID, true); err != nil {
		t.Fatal(err)
	}
	items, err := store.NoveltyCandidates(t.Context(), topic.ID, target.ID)
	if err != nil || len(items) != 0 {
		t.Fatalf("收藏不能作为明确已读的记录：%v", err)
	}
	for _, article := range []domain.Article{target, prior, outside} {
		if _, err := store.SaveReadingState(t.Context(), article.ID, "read"); err != nil {
			t.Fatal(err)
		}
	}
	items, err = store.NoveltyCandidates(t.Context(), topic.ID, target.ID)
	if err != nil || len(items) != 1 || items[0].ArticleID != prior.ID || !strings.Contains(items[0].Basis, "已读完") {
		t.Fatalf("对照范围应排除目标与其他专题的文章：%v", err)
	}
}

func TestPracticeRunsRequireEvidenceAndPreserveAttempts(t *testing.T) {
	directory := filepath.Join("..", "..", ".work", "practice-tests", uuid.New().String())
	store, err := Open(t.Context(), directory)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if store != nil {
			if err := store.Close(); err != nil {
				t.Error(err)
			}
		}
	}()
	article := notebookArticle(t, store, "go.mod")
	note, err := store.SaveReadingNote(t.Context(), domain.ReadingNote{ArticleID: article.ID, ContentHash: article.ContentHash, Title: "核对 module 声明", Markdown: "读取 go.mod 并检查 module insightlens", Kind: "action"})
	if err != nil {
		t.Fatal(err)
	}
	run, err := store.SavePracticeRun(t.Context(), domain.PracticeRun{NoteID: note.ID, Title: "读取依赖配置", Status: "draft"})
	if err != nil {
		t.Fatal(err)
	}
	incomplete := run
	incomplete.Status, incomplete.Confirmed = "verified", true
	if _, err := store.SavePracticeRun(t.Context(), incomplete); err == nil {
		t.Fatal("没有验证记录的任务不能确认通过")
	}
	content, err := os.ReadFile(filepath.Join("..", "..", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "module insightlens") {
		t.Fatal("当前配置没有预期的 module 声明")
	}
	run.Status, run.Environment = "verified", runtime.GOOS+" / "+runtime.Version()
	run.Steps, run.Expected = "使用 os.ReadFile 读取当前项目 go.mod 并检查 module 声明", "包含 module insightlens"
	run.Actual, run.Evidence, run.Conclusion = "当前文件包含 module insightlens", string(content), "当前项目 module 声明核对通过"
	if _, err := store.SavePracticeRun(t.Context(), run); err == nil {
		t.Fatal("需要明确确认验证通过")
	}
	run.Confirmed = true
	run, err = store.SavePracticeRun(t.Context(), run)
	if err != nil || run.VerifiedAt == "" || run.Revision != 2 {
		t.Fatalf("确认验证保存失败：%v", err)
	}
	stale := run
	run.Title = "当前 module 声明核对"
	run, err = store.SavePracticeRun(t.Context(), run)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.SavePracticeRun(t.Context(), stale); err == nil {
		t.Fatal("应拒绝过期的验证修改")
	}
	if err := store.DeletePracticeRun(t.Context(), run.ID, stale.Revision); err == nil {
		t.Fatal("应拒绝过期的验证删除")
	}
	if _, err := store.SavePracticeRun(t.Context(), domain.PracticeRun{NoteID: note.ID, Title: "继续检查依赖用途", Status: "running"}); err != nil {
		t.Fatal(err)
	}
	note.Kind = "note"
	if _, err := store.SaveReadingNote(t.Context(), note); err == nil {
		t.Fatal("有验证记录时不能改变实践任务类型")
	}
	profile, err := store.ReaderProfile(t.Context())
	if err != nil || profile.Statistics.VerifiedPractices != 1 || profile.Statistics.OpenActions != 1 {
		t.Fatalf("验证通过与任务完成应分别统计：%v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = Open(t.Context(), directory)
	if err != nil {
		t.Fatal(err)
	}
	runs, err := store.PracticeRuns(t.Context(), note.ID)
	if err != nil || len(runs) != 2 || !slices.ContainsFunc(runs, func(item domain.PracticeRun) bool { return item.ID == run.ID && item.VerifiedAt == run.VerifiedAt }) {
		t.Fatalf("重启后应保留两次尝试及确认记录：%v", err)
	}
	if err := store.DeleteReadingNote(t.Context(), note.ID, note.Revision); err != nil {
		t.Fatal(err)
	}
	runs, err = store.PracticeRuns(t.Context(), note.ID)
	if err != nil || len(runs) != 0 {
		t.Fatalf("删除实践任务应同时删除所属验证记录：%v", err)
	}
}
