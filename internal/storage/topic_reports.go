package storage

import (
	"context"
	"encoding/json/v2"
	"fmt"

	"insightlens/internal/domain"
)

func (s *Store) TopicContextNotes(ctx context.Context, topicID string) ([]domain.TopicNoteContext, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT n.id, n.article_id, n.title, substr(json_extract(n.document_json, '$.markdown'), 1, 1200), n.kind, n.completed, n.revision
FROM topic_notes t JOIN reading_notes n ON n.id = t.note_id JOIN articles a ON a.id = n.article_id AND a.content_hash = n.content_hash
WHERE t.topic_id = ? ORDER BY n.pinned DESC, n.updated_at DESC, n.id LIMIT 12`, topicID)
	if err != nil {
		return nil, fmt.Errorf("查询专题笔记上下文失败：%w", err)
	}
	defer rows.Close()
	notes := []domain.TopicNoteContext{}
	for rows.Next() {
		var note domain.TopicNoteContext
		if err := rows.Scan(&note.ID, &note.ArticleID, &note.Title, &note.Markdown, &note.Kind, &note.Completed, &note.Revision); err != nil {
			return nil, fmt.Errorf("读取专题笔记上下文失败：%w", err)
		}
		notes = append(notes, note)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取专题笔记上下文列表失败：%w", err)
	}
	return notes, nil
}

func (s *Store) NoveltyCandidates(ctx context.Context, topicID, targetID string) ([]domain.NoveltyPrior, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT a.id, a.content_hash, a.title,
CASE WHEN json_extract(f.document_json, '$.value') = 'mastered' THEN '你明确反馈已掌握这篇文章'
WHEN EXISTS (SELECT 1 FROM article_chat_memories m WHERE m.article_id = a.id AND m.content_hash = a.content_hash AND m.kind = 'mastered') THEN '你保存过部分内容的掌握记录'
ELSE '你明确标记已读完' END
FROM topic_articles t JOIN articles a ON a.id = t.article_id
LEFT JOIN article_reading_states r ON r.article_id = a.id LEFT JOIN reading_feedback f ON f.article_id = a.id
WHERE t.topic_id = ? AND a.id <> ? AND (r.status = 'read' OR json_extract(f.document_json, '$.value') = 'mastered'
OR EXISTS (SELECT 1 FROM article_chat_memories m WHERE m.article_id = a.id AND m.content_hash = a.content_hash AND m.kind = 'mastered'))
ORDER BY a.created_at DESC, a.id`, topicID, targetID)
	if err != nil {
		return nil, fmt.Errorf("查询新增价值对照资料失败：%w", err)
	}
	defer rows.Close()
	items := []domain.NoveltyPrior{}
	for rows.Next() {
		var item domain.NoveltyPrior
		if err := rows.Scan(&item.ArticleID, &item.ContentHash, &item.Title, &item.Basis); err != nil {
			return nil, fmt.Errorf("读取对照资料失败：%w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取对照资料列表失败：%w", err)
	}
	return items, nil
}

func (s *Store) SaveTopicReport(ctx context.Context, report domain.TopicReport) error {
	if report.ID == "" || report.TopicID == "" || report.Topic.ID != report.TopicID || report.Markdown == "" || (report.Kind != "qa" && report.Kind != "novelty") {
		return fmt.Errorf("专题分析缺少必要信息")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("开始保存专题分析失败：%w", err)
	}
	defer tx.Rollback()
	topic, err := readTopic(ctx, tx, report.TopicID)
	if err != nil {
		return err
	}
	if topic.Revision != report.Topic.Revision {
		return fmt.Errorf("专题资料范围已经更改，请重新分析")
	}
	for _, material := range report.Materials {
		var hash string
		if err := tx.QueryRowContext(ctx, `SELECT a.content_hash FROM topic_articles t JOIN articles a ON a.id = t.article_id
WHERE t.topic_id = ? AND a.id = ?`, report.TopicID, material.ArticleID).Scan(&hash); err != nil {
			return fmt.Errorf("检查专题资料范围失败：%w", err)
		}
		if hash != material.ContentHash {
			return fmt.Errorf("专题分析使用的文章版本已经变化")
		}
	}
	for _, note := range report.Notes {
		var revision int
		if err := tx.QueryRowContext(ctx, `SELECT n.revision FROM topic_notes t JOIN reading_notes n ON n.id = t.note_id
WHERE t.topic_id = ? AND n.id = ?`, report.TopicID, note.ID).Scan(&revision); err != nil {
			return fmt.Errorf("检查专题笔记版本失败：%w", err)
		}
		if revision != note.Revision {
			return fmt.Errorf("专题分析使用的笔记已经更改，请重新分析")
		}
	}
	encoded, err := json.Marshal(report)
	if err != nil {
		return fmt.Errorf("编码专题分析失败：%w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO topic_reports(id, topic_id, kind, article_id, created_at, document_json)
VALUES (?, ?, ?, ?, ?, ?)`, report.ID, report.TopicID, report.Kind, report.ArticleID, report.CreatedAt, string(encoded)); err != nil {
		return fmt.Errorf("保存专题分析失败：%w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("确认保存专题分析失败：%w", err)
	}
	return nil
}

func (s *Store) TopicReport(ctx context.Context, id string) (domain.TopicReport, error) {
	var report domain.TopicReport
	var encoded string
	if err := s.db.QueryRowContext(ctx, "SELECT document_json FROM topic_reports WHERE id = ?", id).Scan(&encoded); err != nil {
		return report, fmt.Errorf("读取专题分析失败：%w", err)
	}
	if err := json.Unmarshal([]byte(encoded), &report); err != nil {
		return report, fmt.Errorf("读取专题分析内容失败：%w", err)
	}
	return report, nil
}

func (s *Store) TopicReports(ctx context.Context, topicID string) ([]domain.TopicReportItem, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, topic_id, kind, article_id, json_extract(document_json, '$.question'), created_at
FROM topic_reports WHERE topic_id = ? ORDER BY created_at DESC, rowid DESC`, topicID)
	if err != nil {
		return nil, fmt.Errorf("查询专题分析历史失败：%w", err)
	}
	defer rows.Close()
	items := []domain.TopicReportItem{}
	for rows.Next() {
		var item domain.TopicReportItem
		if err := rows.Scan(&item.ID, &item.TopicID, &item.Kind, &item.ArticleID, &item.Question, &item.CreatedAt); err != nil {
			return nil, fmt.Errorf("读取专题分析历史失败：%w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取专题分析历史列表失败：%w", err)
	}
	return items, nil
}

func (s *Store) RecentTopicQuestions(ctx context.Context, topicID string, revision int) ([]domain.TopicReport, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT document_json FROM topic_reports
WHERE topic_id = ? AND kind = 'qa' AND json_extract(document_json, '$.topic.revision') = ?
ORDER BY created_at DESC, rowid DESC LIMIT 2`, topicID, revision)
	if err != nil {
		return nil, fmt.Errorf("查询专题近期问答失败：%w", err)
	}
	defer rows.Close()
	reports := []domain.TopicReport{}
	for rows.Next() {
		var encoded string
		var report domain.TopicReport
		if err := rows.Scan(&encoded); err != nil {
			return nil, fmt.Errorf("读取专题近期问答失败：%w", err)
		}
		if err := json.Unmarshal([]byte(encoded), &report); err != nil {
			return nil, fmt.Errorf("读取专题近期问答内容失败：%w", err)
		}
		reports = append(reports, report)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取专题近期问答列表失败：%w", err)
	}
	return reports, nil
}
