package storage

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"slices"
	"strings"
	"time"
	"uuid"

	"insightlens/internal/domain"
)

func (s *Store) ReadingNote(ctx context.Context, id string) (domain.ReadingNote, error) {
	var encoded, title, sourceURL string
	if err := s.db.QueryRowContext(ctx, `SELECT n.document_json, a.title, a.source_url
FROM reading_notes n JOIN articles a ON a.id = n.article_id WHERE n.id = ?`, id).Scan(&encoded, &title, &sourceURL); err != nil {
		return domain.ReadingNote{}, fmt.Errorf("读取笔记失败：%w", err)
	}
	return decodeReadingNote(encoded, title, sourceURL)
}

func decodeReadingNote(encoded, title, sourceURL string) (domain.ReadingNote, error) {
	var note domain.ReadingNote
	if err := json.Unmarshal([]byte(encoded), &note); err != nil {
		return note, fmt.Errorf("读取笔记内容失败：%w", err)
	}
	note.ArticleTitle, note.SourceURL = title, sourceURL
	return note, nil
}

func (s *Store) SaveReadingNote(ctx context.Context, note domain.ReadingNote) (domain.ReadingNote, error) {
	return s.saveReadingNote(ctx, note, "")
}

func (s *Store) SaveTopicNote(ctx context.Context, topicID string, note domain.ReadingNote) (domain.ReadingNote, error) {
	if topicID == "" {
		return domain.ReadingNote{}, fmt.Errorf("请选择笔记所属专题")
	}
	return s.saveReadingNote(ctx, note, topicID)
}

func (s *Store) saveReadingNote(ctx context.Context, note domain.ReadingNote, topicID string) (domain.ReadingNote, error) {
	note.Title = strings.TrimSpace(note.Title)
	if err := note.Validate(); err != nil {
		return domain.ReadingNote{}, err
	}
	transaction, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.ReadingNote{}, fmt.Errorf("开始保存笔记失败：%w", err)
	}
	defer transaction.Rollback()
	if topicID != "" {
		var count int
		if err := transaction.QueryRowContext(ctx, "SELECT COUNT(*) FROM topic_articles WHERE topic_id = ? AND article_id = ?", topicID, note.ArticleID).Scan(&count); err != nil {
			return domain.ReadingNote{}, fmt.Errorf("检查专题笔记范围失败：%w", err)
		}
		if count != 1 {
			return domain.ReadingNote{}, fmt.Errorf("请将笔记来源文章加入当前专题")
		}
	}
	var hash, blocksJSON string
	if err := transaction.QueryRowContext(ctx, `SELECT content_hash, title, source_url, COALESCE(json_extract(document_json, '$.blocks'), '[]')
FROM articles WHERE id = ?`, note.ArticleID).Scan(&hash, &note.ArticleTitle, &note.SourceURL, &blocksJSON); err != nil {
		return domain.ReadingNote{}, fmt.Errorf("检查笔记所属文章失败：%w", err)
	}
	if hash != note.ContentHash {
		return domain.ReadingNote{}, fmt.Errorf("笔记与当前文章版本不一致，请重新打开文章")
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if note.ID != "" {
		var encoded string
		if err := transaction.QueryRowContext(ctx, "SELECT document_json FROM reading_notes WHERE id = ? AND article_id = ? AND content_hash = ?", note.ID, note.ArticleID, hash).Scan(&encoded); err != nil {
			return domain.ReadingNote{}, fmt.Errorf("读取待更新笔记失败：%w", err)
		}
		previous, err := decodeReadingNote(encoded, note.ArticleTitle, note.SourceURL)
		if err != nil {
			return domain.ReadingNote{}, err
		}
		if note.Revision != previous.Revision {
			return domain.ReadingNote{}, fmt.Errorf("笔记已经被更新，请重新读取后继续编辑")
		}
		if note.Source != previous.Source {
			return domain.ReadingNote{}, fmt.Errorf("已保存笔记的来源不能更改")
		}
		if previous.Kind == "action" && note.Kind != "action" {
			var runs int
			if err := transaction.QueryRowContext(ctx, "SELECT COUNT(*) FROM practice_runs WHERE note_id = ?", note.ID).Scan(&runs); err != nil {
				return domain.ReadingNote{}, fmt.Errorf("检查实践任务的验证记录失败：%w", err)
			}
			if runs > 0 {
				return domain.ReadingNote{}, fmt.Errorf("此实践任务包含验证记录，请保留实践任务类型")
			}
		}
		note.CreatedAt = previous.CreatedAt
	} else {
		note.ID, note.CreatedAt = uuid.New().String(), now
		note.Revision = 0
		selection := note.Source.Selection
		if selection.BlockID != "" || selection.Quote != "" {
			var blocks []domain.Block
			if err := json.Unmarshal([]byte(blocksJSON), &blocks); err != nil {
				return domain.ReadingNote{}, fmt.Errorf("读取笔记引文原文失败：%w", err)
			}
			index := slices.IndexFunc(blocks, func(block domain.Block) bool { return block.ID == selection.BlockID })
			if index < 0 || len([]rune(selection.Quote)) > 2000 || strings.TrimSpace(selection.Quote) == "" || !strings.Contains(blocks[index].Text, selection.Quote) {
				return domain.ReadingNote{}, fmt.Errorf("笔记引文需要来自当前文章中的连续原文，最多 2000 个字符")
			}
		}
		turnID := note.Source.TurnID
		note.Source = domain.NoteSource{Selection: selection, TurnID: turnID}
		if turnID != "" {
			var encoded string
			if err := transaction.QueryRowContext(ctx, "SELECT document_json FROM article_chat_turns WHERE id = ? AND article_id = ? AND content_hash = ?", turnID, note.ArticleID, hash).Scan(&encoded); err != nil {
				return domain.ReadingNote{}, fmt.Errorf("检查笔记的问答来源失败：%w", err)
			}
			var turn domain.ChatTurn
			if err := json.Unmarshal([]byte(encoded), &turn); err != nil {
				return domain.ReadingNote{}, fmt.Errorf("读取来源问答内容失败：%w", err)
			}
			runes := []rune(turn.Markdown)
			note.Source.Question, note.Source.Answer = turn.Question, string(runes[:min(len(runes), 4000)])
			note.Source.AnswerExcerpt = len(runes) > 4000
		}
	}
	previousRevision := note.Revision
	note.Revision++
	note.UpdatedAt = now
	encoded, err := json.Marshal(note)
	if err != nil {
		return domain.ReadingNote{}, fmt.Errorf("编码笔记失败：%w", err)
	}
	tagsJSON, err := json.Marshal(note.Tags)
	if err != nil {
		return domain.ReadingNote{}, fmt.Errorf("编码笔记标签失败：%w", err)
	}
	result, err := transaction.ExecContext(ctx, `INSERT INTO reading_notes
(id, article_id, content_hash, title, kind, completed, pinned, tags_json, revision, created_at, updated_at, document_json)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET title = excluded.title, kind = excluded.kind, completed = excluded.completed,
pinned = excluded.pinned, tags_json = excluded.tags_json, revision = excluded.revision, updated_at = excluded.updated_at,
document_json = excluded.document_json WHERE reading_notes.revision = ?`,
		note.ID, note.ArticleID, note.ContentHash, note.Title, note.Kind, note.Completed, note.Pinned, string(tagsJSON), note.Revision, note.CreatedAt, note.UpdatedAt, string(encoded), previousRevision)
	if err != nil {
		return domain.ReadingNote{}, fmt.Errorf("保存笔记失败：%w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return domain.ReadingNote{}, fmt.Errorf("检查笔记保存结果失败：%w", err)
	}
	if count != 1 {
		return domain.ReadingNote{}, fmt.Errorf("笔记已经被更新，请重新读取后继续编辑")
	}
	if topicID != "" {
		result, err := transaction.ExecContext(ctx, "INSERT OR IGNORE INTO topic_notes(topic_id, note_id) VALUES (?, ?)", topicID, note.ID)
		if err != nil {
			return domain.ReadingNote{}, fmt.Errorf("关联专题笔记失败：%w", err)
		}
		added, err := result.RowsAffected()
		if err != nil {
			return domain.ReadingNote{}, fmt.Errorf("检查专题笔记关联失败：%w", err)
		}
		if added > 0 {
			topic, err := readTopic(ctx, transaction, topicID)
			if err != nil {
				return domain.ReadingNote{}, err
			}
			if _, err := writeTopic(ctx, transaction, topic); err != nil {
				return domain.ReadingNote{}, err
			}
		}
	}
	if err := transaction.Commit(); err != nil {
		return domain.ReadingNote{}, fmt.Errorf("确认保存笔记失败：%w", err)
	}
	return note, nil
}

func (s *Store) DeleteReadingNote(ctx context.Context, id string, revision int) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM reading_notes WHERE id = ? AND revision = ?", id, revision)
	if err != nil {
		return fmt.Errorf("删除笔记失败：%w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("检查笔记删除结果失败：%w", err)
	}
	if count != 1 {
		return fmt.Errorf("笔记已被更新或删除，请重新读取")
	}
	return nil
}
