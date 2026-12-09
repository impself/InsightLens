package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"insightlens/internal/domain"
)

func (s *Store) ReadingState(ctx context.Context, articleID string) (domain.ReadingState, error) {
	state := domain.ReadingState{ArticleID: articleID, Status: "unread"}
	var status, updatedAt sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT r.status, r.updated_at FROM articles a
LEFT JOIN article_reading_states r ON r.article_id = a.id WHERE a.id = ?`, articleID).Scan(&status, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return state, fmt.Errorf("没有找到这篇文章")
	}
	if err != nil {
		return state, fmt.Errorf("读取阅读状态失败：%w", err)
	}
	if status.Valid {
		state.Status, state.UpdatedAt = status.String, updatedAt.String
	}
	return state, nil
}

func (s *Store) SaveReadingState(ctx context.Context, articleID, status string) (domain.ReadingState, error) {
	state := domain.ReadingState{ArticleID: articleID, Status: status, UpdatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
	if err := domain.ValidateReadingStatus(status); err != nil {
		return state, err
	}
	result, err := s.db.ExecContext(ctx, `INSERT INTO article_reading_states(article_id, status, updated_at)
SELECT id, ?, ? FROM articles WHERE id = ?
ON CONFLICT(article_id) DO UPDATE SET status = excluded.status, updated_at = excluded.updated_at`, status, state.UpdatedAt, articleID)
	if err != nil {
		return state, fmt.Errorf("保存阅读状态失败：%w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return state, fmt.Errorf("检查阅读状态保存结果失败：%w", err)
	}
	if count != 1 {
		return state, fmt.Errorf("没有找到这篇文章")
	}
	return state, nil
}
