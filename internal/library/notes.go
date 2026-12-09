package library

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"insightlens/internal/domain"
)

func (l *Library) ReadingNotes(ctx context.Context, query domain.NoteQuery) (domain.NotePage, error) {
	return l.store.ReadingNotes(ctx, query)
}

func (l *Library) ReadingNote(ctx context.Context, id string) (domain.ReadingNote, error) {
	return l.store.ReadingNote(ctx, id)
}

func (l *Library) NoteTags(ctx context.Context, articleID string) ([]domain.NoteTag, error) {
	return l.store.NoteTags(ctx, articleID)
}

func (l *Library) SaveReadingNote(ctx context.Context, note domain.ReadingNote) (domain.ReadingNote, error) {
	saved, err := l.store.SaveReadingNote(ctx, note)
	if err != nil {
		return domain.ReadingNote{}, err
	}
	slog.Info("阅读笔记已保存", "note_id", saved.ID, "article_id", saved.ArticleID, "kind", saved.Kind, "revision", saved.Revision)
	return saved, nil
}

func (l *Library) DeleteReadingNote(ctx context.Context, id string, revision int) error {
	if err := l.store.DeleteReadingNote(ctx, id, revision); err != nil {
		return err
	}
	slog.Info("阅读笔记已删除", "note_id", id)
	return nil
}

func (l *Library) ReadingState(ctx context.Context, articleID string) (domain.ReadingState, error) {
	return l.store.ReadingState(ctx, articleID)
}

func (l *Library) SetReadingState(ctx context.Context, articleID, status string) (domain.ReadingState, error) {
	state, err := l.store.SaveReadingState(ctx, articleID, status)
	if err != nil {
		return state, err
	}
	slog.Info("阅读状态已保存", "article_id", articleID, "status", status)
	return state, nil
}

func noteMarkdown(note domain.ReadingNote) string {
	var document strings.Builder
	fmt.Fprintf(&document, "# %s\n\n来源文章：[%s](%s)\n\n类型：%s\n\n", note.Title, note.ArticleTitle, note.SourceURL, map[string]string{"note": "心得", "question": "疑问", "action": "实践任务"}[note.Kind])
	if len(note.Tags) > 0 {
		fmt.Fprintf(&document, "标签：%s\n\n", strings.Join(note.Tags, "、"))
	}
	if note.Kind != "note" {
		status := "待处理"
		if note.Completed {
			status = "已完成"
		}
		fmt.Fprintf(&document, "状态：%s\n\n", status)
	}
	if note.Source.Selection.Quote != "" {
		fmt.Fprintf(&document, "## 原文摘录\n\n> %s\n\n", strings.ReplaceAll(note.Source.Selection.Quote, "\n", "\n> "))
	}
	fmt.Fprintf(&document, "%s\n\n---\n\n创建时间：%s\n\n更新时间：%s\n", note.Markdown, note.CreatedAt, note.UpdatedAt)
	if note.Source.TurnID != "" {
		fmt.Fprintf(&document, "\n## 问答来源\n\n问题：%s\n\n%s\n", note.Source.Question, note.Source.Answer)
		if note.Source.AnswerExcerpt {
			document.WriteString("\n来源回答使用连续摘录。\n")
		}
	}
	return document.String()
}

func (l *Library) CopyReadingNote(ctx context.Context, id string) error {
	note, err := l.store.ReadingNote(ctx, id)
	if err != nil {
		return err
	}
	return l.copyText(noteMarkdown(note))
}

func (l *Library) ExportReadingNote(ctx context.Context, id string) (string, error) {
	note, err := l.store.ReadingNote(ctx, id)
	if err != nil {
		return "", err
	}
	directory := filepath.Join(l.dataDir, "exports", "notes")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return "", fmt.Errorf("创建笔记导出目录失败：%w", err)
	}
	// 文件名使用数据库生成的编号，标题仅写入文件正文。
	path := filepath.Join(directory, note.ID+".md")
	if err := os.WriteFile(path, []byte(noteMarkdown(note)), 0o600); err != nil {
		return "", fmt.Errorf("导出笔记失败：%w", err)
	}
	slog.Info("阅读笔记已导出", "note_id", note.ID)
	return path, nil
}
