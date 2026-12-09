package storage

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"strings"

	"insightlens/internal/domain"
)

func (s *Store) SaveReaderInsight(ctx context.Context, insight domain.ReaderInsight) error {
	if insight.ID == "" || insight.CreatedAt == "" || strings.TrimSpace(insight.Markdown) == "" {
		return fmt.Errorf("阅读画像分析缺少保存信息")
	}
	encoded, err := json.Marshal(insight)
	if err != nil {
		return fmt.Errorf("编码画像分析失败：%w", err)
	}
	if _, err := s.db.ExecContext(ctx, "INSERT INTO reader_insights(id, created_at, document_json) VALUES (?, ?, ?)", insight.ID, insight.CreatedAt, string(encoded)); err != nil {
		return fmt.Errorf("保存画像分析失败：%w", err)
	}
	return nil
}

func (s *Store) ReaderInsight(ctx context.Context, id string) (domain.ReaderInsight, error) {
	var encoded string
	if err := s.db.QueryRowContext(ctx, "SELECT document_json FROM reader_insights WHERE id = ?", id).Scan(&encoded); err != nil {
		return domain.ReaderInsight{}, fmt.Errorf("读取画像分析失败：%w", err)
	}
	var insight domain.ReaderInsight
	if err := json.Unmarshal([]byte(encoded), &insight); err != nil {
		return insight, fmt.Errorf("读取画像分析内容失败：%w", err)
	}
	return insight, nil
}

func (s *Store) ReaderInsights(ctx context.Context) ([]domain.ReaderInsightItem, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, created_at, json_extract(document_json, '$.modelName') FROM reader_insights ORDER BY created_at DESC, id")
	if err != nil {
		return nil, fmt.Errorf("读取画像分析历史失败：%w", err)
	}
	defer rows.Close()
	items := []domain.ReaderInsightItem{}
	for rows.Next() {
		var item domain.ReaderInsightItem
		if err := rows.Scan(&item.ID, &item.CreatedAt, &item.ModelName); err != nil {
			return nil, fmt.Errorf("读取画像分析历史记录失败：%w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取画像分析历史列表失败：%w", err)
	}
	return items, nil
}
