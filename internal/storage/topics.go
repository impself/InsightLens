package storage

import (
	"context"
	"database/sql"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
	"time"
	"uuid"

	"insightlens/internal/domain"
)

func readTopic(ctx context.Context, tx *sql.Tx, id string) (domain.Topic, error) {
	var topic domain.Topic
	var encoded string
	if err := tx.QueryRowContext(ctx, "SELECT document_json FROM reading_topics WHERE id = ?", id).Scan(&encoded); err != nil {
		return topic, fmt.Errorf("读取专题失败：%w", err)
	}
	if err := json.Unmarshal([]byte(encoded), &topic); err != nil {
		return topic, fmt.Errorf("读取专题内容失败：%w", err)
	}
	return topic, nil
}

func writeTopic(ctx context.Context, tx *sql.Tx, topic domain.Topic) (domain.Topic, error) {
	previous := topic.Revision
	topic.Revision++
	topic.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	encoded, err := json.Marshal(topic)
	if err != nil {
		return topic, fmt.Errorf("编码专题失败：%w", err)
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO reading_topics(id, title, archived, revision, updated_at, document_json)
VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT(id) DO UPDATE SET title = excluded.title,
archived = excluded.archived, revision = excluded.revision, updated_at = excluded.updated_at,
document_json = excluded.document_json WHERE reading_topics.revision = ?`,
		topic.ID, topic.Title, topic.Archived, topic.Revision, topic.UpdatedAt, string(encoded), previous)
	if err != nil {
		return topic, fmt.Errorf("保存专题失败：%w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return topic, fmt.Errorf("检查专题保存结果失败：%w", err)
	}
	if count != 1 {
		return topic, fmt.Errorf("专题已经更新，请重新读取后继续编辑")
	}
	return topic, nil
}

func (s *Store) SaveTopic(ctx context.Context, topic domain.Topic) (domain.Topic, error) {
	topic.Title, topic.Goal = strings.TrimSpace(topic.Title), strings.TrimSpace(topic.Goal)
	if err := topic.Validate(); err != nil {
		return domain.Topic{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Topic{}, fmt.Errorf("开始保存专题失败：%w", err)
	}
	defer tx.Rollback()
	if topic.ID == "" {
		topic.ID, topic.Revision, topic.CreatedAt = uuid.New().String(), 0, time.Now().UTC().Format(time.RFC3339Nano)
	} else {
		previous, err := readTopic(ctx, tx, topic.ID)
		if err != nil {
			return domain.Topic{}, err
		}
		if previous.Revision != topic.Revision {
			return domain.Topic{}, fmt.Errorf("专题已经更新，请重新读取后继续编辑")
		}
		topic.CreatedAt = previous.CreatedAt
	}
	topic, err = writeTopic(ctx, tx, topic)
	if err != nil {
		return domain.Topic{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Topic{}, fmt.Errorf("确认保存专题失败：%w", err)
	}
	return topic, nil
}

const topicSummarySelect = `SELECT t.document_json,
(SELECT COUNT(*) FROM topic_articles WHERE topic_id = t.id),
(SELECT COUNT(*) FROM topic_notes WHERE topic_id = t.id),
(SELECT COUNT(*) FROM topic_notes j JOIN reading_notes n ON n.id = j.note_id WHERE j.topic_id = t.id AND n.kind = 'question' AND n.completed = 0),
(SELECT COUNT(*) FROM topic_notes j JOIN reading_notes n ON n.id = j.note_id WHERE j.topic_id = t.id AND n.kind = 'action' AND n.completed = 0),
(SELECT COUNT(DISTINCT p.note_id) FROM topic_notes j JOIN practice_runs p ON p.note_id = j.note_id WHERE j.topic_id = t.id AND p.status = 'verified')
FROM reading_topics t`

func (s *Store) Topics(ctx context.Context) ([]domain.TopicItem, error) {
	rows, err := s.db.QueryContext(ctx, topicSummarySelect+" ORDER BY t.archived, t.updated_at DESC, t.id")
	if err != nil {
		return nil, fmt.Errorf("查询专题失败：%w", err)
	}
	defer rows.Close()
	items := []domain.TopicItem{}
	for rows.Next() {
		var item domain.TopicItem
		var encoded string
		if err := rows.Scan(&encoded, &item.Articles, &item.Notes, &item.Questions, &item.Actions, &item.Verified); err != nil {
			return nil, fmt.Errorf("读取专题记录失败：%w", err)
		}
		if err := json.Unmarshal([]byte(encoded), &item.Topic); err != nil {
			return nil, fmt.Errorf("读取专题内容失败：%w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取专题列表失败：%w", err)
	}
	return items, nil
}

func (s *Store) TopicWorkspace(ctx context.Context, id string) (domain.TopicWorkspace, error) {
	workspace := domain.TopicWorkspace{ArticleIDs: []string{}, NoteIDs: []string{}}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return workspace, fmt.Errorf("开始读取专题工作台失败：%w", err)
	}
	defer tx.Rollback()
	var encoded string
	if err := tx.QueryRowContext(ctx, topicSummarySelect+" WHERE t.id = ?", id).Scan(
		&encoded, &workspace.Articles, &workspace.Notes, &workspace.Questions, &workspace.Actions, &workspace.Verified,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return workspace, fmt.Errorf("专题不存在，请重新读取列表")
		}
		return workspace, fmt.Errorf("查询专题失败：%w", err)
	}
	if err := json.Unmarshal([]byte(encoded), &workspace.Topic); err != nil {
		return workspace, fmt.Errorf("读取专题内容失败：%w", err)
	}
	rows, err := tx.QueryContext(ctx, `SELECT 'article', article_id FROM topic_articles WHERE topic_id = ?
UNION ALL SELECT 'note', note_id FROM topic_notes WHERE topic_id = ?`, id, id)
	if err != nil {
		return workspace, fmt.Errorf("查询专题资料失败：%w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var kind, itemID string
		if err := rows.Scan(&kind, &itemID); err != nil {
			return workspace, fmt.Errorf("读取专题资料失败：%w", err)
		}
		if kind == "article" {
			workspace.ArticleIDs = append(workspace.ArticleIDs, itemID)
		} else {
			workspace.NoteIDs = append(workspace.NoteIDs, itemID)
		}
	}
	if err := rows.Err(); err != nil {
		return workspace, fmt.Errorf("读取专题资料列表失败：%w", err)
	}
	if err := rows.Close(); err != nil {
		return workspace, fmt.Errorf("关闭专题资料查询失败：%w", err)
	}
	if err := tx.Commit(); err != nil {
		return workspace, fmt.Errorf("完成读取专题工作台失败：%w", err)
	}
	return workspace, nil
}

func (s *Store) SetTopicArticles(ctx context.Context, id string, revision int, ids []string) (domain.Topic, error) {
	return s.setTopicMembers(ctx, id, revision, ids, false)
}

func (s *Store) SetTopicNotes(ctx context.Context, id string, revision int, ids []string) (domain.Topic, error) {
	return s.setTopicMembers(ctx, id, revision, ids, true)
}

func (s *Store) setTopicMembers(ctx context.Context, id string, revision int, ids []string, notes bool) (domain.Topic, error) {
	if err := domain.ValidateTopicIDs(ids); err != nil {
		return domain.Topic{}, err
	}
	encoded, err := json.Marshal(ids)
	if err != nil {
		return domain.Topic{}, fmt.Errorf("编码专题关联失败：%w", err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Topic{}, fmt.Errorf("开始关联专题资料失败：%w", err)
	}
	defer tx.Rollback()
	topic, err := readTopic(ctx, tx, id)
	if err != nil {
		return domain.Topic{}, err
	}
	if topic.Revision != revision {
		return domain.Topic{}, fmt.Errorf("专题已经更新，请重新读取后选择资料")
	}
	countQuery := "SELECT COUNT(*) FROM articles WHERE id IN (SELECT value FROM json_each(?))"
	deleteQuery := "DELETE FROM topic_articles WHERE topic_id = ?"
	insertQuery := "INSERT INTO topic_articles(topic_id, article_id) SELECT ?, value FROM json_each(?)"
	if notes {
		countQuery = "SELECT COUNT(*) FROM reading_notes WHERE id IN (SELECT value FROM json_each(?))"
		deleteQuery = "DELETE FROM topic_notes WHERE topic_id = ?"
		insertQuery = "INSERT INTO topic_notes(topic_id, note_id) SELECT ?, value FROM json_each(?)"
	}
	var count int
	if err := tx.QueryRowContext(ctx, countQuery, string(encoded)).Scan(&count); err != nil {
		return domain.Topic{}, fmt.Errorf("检查专题关联资料失败：%w", err)
	}
	if count != len(ids) {
		return domain.Topic{}, fmt.Errorf("部分资料已经删除，请重新选择")
	}
	if _, err := tx.ExecContext(ctx, deleteQuery, id); err != nil {
		return domain.Topic{}, fmt.Errorf("更新专题关联失败：%w", err)
	}
	if _, err := tx.ExecContext(ctx, insertQuery, id, string(encoded)); err != nil {
		return domain.Topic{}, fmt.Errorf("保存专题关联失败：%w", err)
	}
	if notes {
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO topic_articles(topic_id, article_id)
SELECT ?, article_id FROM reading_notes WHERE id IN (SELECT value FROM json_each(?))`, id, string(encoded)); err != nil {
			return domain.Topic{}, fmt.Errorf("关联笔记所属文章失败：%w", err)
		}
	} else {
		if _, err := tx.ExecContext(ctx, `DELETE FROM topic_notes WHERE topic_id = ? AND note_id IN
(SELECT n.id FROM reading_notes n WHERE NOT EXISTS (SELECT 1 FROM topic_articles a WHERE a.topic_id = ? AND a.article_id = n.article_id))`, id, id); err != nil {
			return domain.Topic{}, fmt.Errorf("更新专题笔记范围失败：%w", err)
		}
	}
	topic, err = writeTopic(ctx, tx, topic)
	if err != nil {
		return domain.Topic{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Topic{}, fmt.Errorf("确认专题关联失败：%w", err)
	}
	return topic, nil
}

func (s *Store) DeleteTopic(ctx context.Context, id string, revision int) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM reading_topics WHERE id = ? AND revision = ?", id, revision)
	if err != nil {
		return fmt.Errorf("删除专题失败：%w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("检查专题删除结果失败：%w", err)
	}
	if count != 1 {
		return fmt.Errorf("专题已经更新或删除，请重新读取")
	}
	return nil
}
