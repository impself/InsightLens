package storage

import (
	"context"
	"fmt"
	"time"
)

// SetFavorite 单独保存用户的收藏选择，重复导入和重新分析均保留收藏状态。
func (s *Store) SetFavorite(ctx context.Context, articleID string, favorited bool) error {
	transaction, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("开始保存收藏失败：%w", err)
	}
	defer transaction.Rollback()
	var exists bool
	if err := transaction.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM articles WHERE id = ?)", articleID).Scan(&exists); err != nil {
		return fmt.Errorf("检查收藏文章失败：%w", err)
	}
	if !exists {
		return fmt.Errorf("没有找到这篇文章")
	}
	if favorited {
		_, err = transaction.ExecContext(ctx, `INSERT INTO favorites (article_id, created_at) VALUES (?, ?)
ON CONFLICT(article_id) DO NOTHING`, articleID, time.Now().UTC().Format(time.RFC3339Nano))
	} else {
		_, err = transaction.ExecContext(ctx, "DELETE FROM favorites WHERE article_id = ?", articleID)
	}
	if err != nil {
		return fmt.Errorf("保存收藏状态失败：%w", err)
	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("确认收藏状态失败：%w", err)
	}
	return nil
}
