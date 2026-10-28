package storage

import (
	"context"
	"database/sql"
	"encoding/json/v2"
	"errors"
	"fmt"
	"time"

	"insightlens/internal/domain"
)

func (s *Store) ReadingPreferences(ctx context.Context) (domain.ReadingPreferences, error) {
	var encoded string
	err := s.db.QueryRowContext(ctx, "SELECT document_json FROM reading_preferences WHERE id = 1").Scan(&encoded)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ReadingPreferences{}, nil
	}
	if err != nil {
		return domain.ReadingPreferences{}, fmt.Errorf("读取阅读设置失败：%w", err)
	}
	var preferences domain.ReadingPreferences
	if err := json.Unmarshal([]byte(encoded), &preferences); err != nil {
		return preferences, fmt.Errorf("读取阅读设置内容失败：%w", err)
	}
	return preferences, preferences.Validate()
}

func (s *Store) SaveReadingPreferences(ctx context.Context, preferences domain.ReadingPreferences) error {
	if err := preferences.Validate(); err != nil {
		return err
	}
	encoded, err := json.Marshal(preferences)
	if err != nil {
		return fmt.Errorf("编码阅读设置失败：%w", err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO reading_preferences(id, document_json) VALUES (1, ?)
ON CONFLICT(id) DO UPDATE SET document_json = excluded.document_json`, string(encoded)); err != nil {
		return fmt.Errorf("保存阅读设置失败：%w", err)
	}
	return nil
}

func (s *Store) Feedback(ctx context.Context, articleID string) (domain.ReadingFeedback, error) {
	var encoded string
	err := s.db.QueryRowContext(ctx, "SELECT document_json FROM reading_feedback WHERE article_id = ?", articleID).Scan(&encoded)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ReadingFeedback{}, nil
	}
	if err != nil {
		return domain.ReadingFeedback{}, fmt.Errorf("读取阅读反馈失败：%w", err)
	}
	var feedback domain.ReadingFeedback
	if err := json.Unmarshal([]byte(encoded), &feedback); err != nil {
		return feedback, fmt.Errorf("读取阅读反馈内容失败：%w", err)
	}
	return feedback, feedback.Validate()
}

func (s *Store) SaveFeedback(ctx context.Context, articleID string, feedback domain.ReadingFeedback) error {
	if err := feedback.Validate(); err != nil {
		return err
	}
	encoded, err := json.Marshal(feedback)
	if err != nil {
		return fmt.Errorf("编码阅读反馈失败：%w", err)
	}
	result, err := s.db.ExecContext(ctx, `INSERT INTO reading_feedback(article_id, updated_at, document_json)
SELECT id, ?, ? FROM articles WHERE id = ?
ON CONFLICT(article_id) DO UPDATE SET updated_at = excluded.updated_at, document_json = excluded.document_json`, time.Now().UTC().Format(time.RFC3339Nano), string(encoded), articleID)
	if err != nil {
		return fmt.Errorf("保存阅读反馈失败：%w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("检查阅读反馈保存结果失败：%w", err)
	}
	if count == 0 {
		return fmt.Errorf("没有找到这篇文章")
	}
	return nil
}

func (s *Store) ReadingContext(ctx context.Context) (domain.ReadingContext, error) {
	preferences, err := s.ReadingPreferences(ctx)
	if err != nil {
		return domain.ReadingContext{}, err
	}
	result := domain.ReadingContext{Preferences: preferences, Feedback: []domain.FeedbackExample{}}
	rows, err := s.db.QueryContext(ctx, `SELECT a.title, f.document_json
FROM reading_feedback f JOIN articles a ON a.id = f.article_id
WHERE json_extract(f.document_json, '$.value') <> '' OR json_extract(f.document_json, '$.note') <> ''
ORDER BY f.updated_at DESC LIMIT 20`)
	if err != nil {
		return result, fmt.Errorf("读取最近阅读反馈失败：%w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item domain.FeedbackExample
		var encoded string
		if err := rows.Scan(&item.Title, &encoded); err != nil {
			return result, fmt.Errorf("读取阅读反馈记录失败：%w", err)
		}
		if err := json.Unmarshal([]byte(encoded), &item.Feedback); err != nil {
			return result, fmt.Errorf("读取阅读反馈记录内容失败：%w", err)
		}
		result.Feedback = append(result.Feedback, item)
	}
	if err := rows.Err(); err != nil {
		return result, fmt.Errorf("读取阅读反馈列表失败：%w", err)
	}
	return result, nil
}
