package storage

import (
	"context"
	"fmt"
	"strings"

	"insightlens/internal/domain"
)

func (s *Store) ReadingNotes(ctx context.Context, query domain.NoteQuery) (domain.NotePage, error) {
	page := domain.NotePage{Items: []domain.ReadingNote{}}
	query.Query = strings.TrimSpace(query.Query)
	if err := query.Validate(); err != nil {
		return page, err
	}
	condition := ` FROM reading_notes n JOIN articles a ON a.id = n.article_id
WHERE (? = '' OR n.article_id = ?) AND (? = '' OR n.kind = ?)
AND (? = '' OR EXISTS (SELECT 1 FROM topic_notes t WHERE t.topic_id = ? AND t.note_id = n.id))
AND (? = '' OR (? = 'open' AND n.kind <> 'note' AND n.completed = 0) OR (? = 'done' AND n.completed = 1))
AND (? = 0 OR n.pinned = 1)
AND (? = '' OR EXISTS (SELECT 1 FROM json_each(n.tags_json) j WHERE j.value = ?))
AND (? = '' OR instr(lower(n.title || char(10) || json_extract(n.document_json, '$.markdown') || char(10) || a.title || char(10) || n.tags_json), lower(?)) > 0)`
	args := []any{query.ArticleID, query.ArticleID, query.Kind, query.Kind, query.TopicID, query.TopicID, query.Status, query.Status, query.Status, query.PinnedOnly, query.Tag, query.Tag, query.Query, query.Query}
	transaction, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return page, fmt.Errorf("开始查询笔记失败：%w", err)
	}
	defer transaction.Rollback()
	if err := transaction.QueryRowContext(ctx, "SELECT COUNT(*)"+condition, args...).Scan(&page.Total); err != nil {
		return page, fmt.Errorf("统计笔记查询结果失败：%w", err)
	}
	args = append(args, 40, query.Offset)
	rows, err := transaction.QueryContext(ctx, "SELECT n.document_json, a.title, a.source_url"+condition+" ORDER BY n.pinned DESC, n.updated_at DESC, n.id LIMIT ? OFFSET ?", args...)
	if err != nil {
		return page, fmt.Errorf("查询阅读笔记失败：%w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var encoded, title, sourceURL string
		if err := rows.Scan(&encoded, &title, &sourceURL); err != nil {
			return page, fmt.Errorf("读取笔记查询记录失败：%w", err)
		}
		note, err := decodeReadingNote(encoded, title, sourceURL)
		if err != nil {
			return page, err
		}
		page.Items = append(page.Items, note)
	}
	if err := rows.Err(); err != nil {
		return page, fmt.Errorf("读取笔记查询列表失败：%w", err)
	}
	if err := rows.Close(); err != nil {
		return page, fmt.Errorf("关闭笔记查询失败：%w", err)
	}
	if err := transaction.Commit(); err != nil {
		return page, fmt.Errorf("完成笔记查询失败：%w", err)
	}
	page.HasMore = query.Offset+len(page.Items) < page.Total
	return page, nil
}

func (s *Store) NoteTags(ctx context.Context, articleID string) ([]domain.NoteTag, error) {
	return s.noteTags(ctx, articleID, "")
}

func (s *Store) TopicNoteTags(ctx context.Context, topicID string) ([]domain.NoteTag, error) {
	return s.noteTags(ctx, "", topicID)
}

func (s *Store) noteTags(ctx context.Context, articleID, topicID string) ([]domain.NoteTag, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT j.value, COUNT(*) FROM reading_notes n, json_each(n.tags_json) j
WHERE (? = '' OR n.article_id = ?) AND (? = '' OR EXISTS (SELECT 1 FROM topic_notes t WHERE t.topic_id = ? AND t.note_id = n.id))
GROUP BY j.value ORDER BY COUNT(*) DESC, j.value LIMIT 100`, articleID, articleID, topicID, topicID)
	if err != nil {
		return nil, fmt.Errorf("读取笔记标签失败：%w", err)
	}
	defer rows.Close()
	tags := []domain.NoteTag{}
	for rows.Next() {
		var tag domain.NoteTag
		if err := rows.Scan(&tag.Name, &tag.Count); err != nil {
			return nil, fmt.Errorf("读取笔记标签记录失败：%w", err)
		}
		tags = append(tags, tag)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取笔记标签列表失败：%w", err)
	}
	return tags, nil
}
