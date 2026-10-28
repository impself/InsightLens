package storage

import (
	"context"
	"database/sql"
	"encoding/json/v2"
	"fmt"

	"insightlens/internal/domain"
)

func saveClassification(ctx context.Context, transaction *sql.Tx, articleID string, classification domain.Classification, replaceManual bool) error {
	if err := classification.Validate(); err != nil {
		return err
	}
	tags, err := json.Marshal(classification.Tags)
	if err != nil {
		return fmt.Errorf("编码文章标签失败：%w", err)
	}
	_, err = transaction.ExecContext(ctx, `INSERT INTO article_classifications(article_id, category, tags_json, manual)
VALUES (?, ?, ?, 0)
ON CONFLICT(article_id) DO UPDATE SET category = excluded.category, tags_json = excluded.tags_json, manual = 0
WHERE article_classifications.manual = 0 OR ?`, articleID, classification.Category, string(tags), replaceManual)
	if err != nil {
		return fmt.Errorf("保存文章分类失败：%w", err)
	}
	return nil
}

// SaveClassification 保存独立分类结果，并检查所分析的文章版本。
func (s *Store) SaveClassification(ctx context.Context, articleID, contentHash string, classification domain.Classification) error {
	transaction, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("开始保存文章分类失败：%w", err)
	}
	defer transaction.Rollback()
	var hash string
	if err := transaction.QueryRowContext(ctx, "SELECT content_hash FROM articles WHERE id = ?", articleID).Scan(&hash); err != nil {
		return fmt.Errorf("检查分类对应的文章失败：%w", err)
	}
	if hash != contentHash {
		return fmt.Errorf("分类引用的文章内容版本不一致")
	}
	if err := saveClassification(ctx, transaction, articleID, classification, true); err != nil {
		return err
	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("确认保存文章分类失败：%w", err)
	}
	return nil
}

// SetCategory 保留已有标签，手动选择的主题在重新分析时继续保留。
func (s *Store) SetCategory(ctx context.Context, articleID, category string) error {
	if !domain.ValidCategory(category) {
		return fmt.Errorf("文章分类必须使用已有主题选项")
	}
	result, err := s.db.ExecContext(ctx, `INSERT INTO article_classifications(article_id, category, tags_json, manual)
SELECT id, ?, '[]', 1 FROM articles WHERE id = ?
ON CONFLICT(article_id) DO UPDATE SET category = excluded.category, manual = 1`, category, articleID)
	if err != nil {
		return fmt.Errorf("修改文章分类失败：%w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("读取分类保存结果失败：%w", err)
	}
	if count == 0 {
		return fmt.Errorf("没有找到这篇文章")
	}
	return nil
}
