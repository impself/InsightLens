package storage

import (
	"context"
	"encoding/json/v2"
	"fmt"

	"insightlens/internal/domain"
)

// SearchPassages 在完整正文中匹配关键词，每篇最多六处，合计最多六十处。
func (s *Store) SearchPassages(ctx context.Context, terms []string) (domain.SourceSearch, error) {
	result := domain.SourceSearch{Passages: []domain.SourcePassage{}}
	encoded, err := json.Marshal(terms)
	if err != nil {
		return result, fmt.Errorf("编码检索关键词失败：%w", err)
	}
	rows, err := s.db.QueryContext(ctx, `WITH matches AS (
SELECT a.id, a.content_hash, a.title, a.source_url,
json_extract(b.value, '$.id') AS block_id, json_extract(b.value, '$.text') AS text,
(SELECT COALESCE(SUM(MIN(length(t.value), 12)), 0) FROM json_each(?) t WHERE instr(lower(json_extract(b.value, '$.text')), lower(t.value)) > 0) AS score
FROM articles a, json_each(a.document_json, '$.blocks') b
), ranked AS (
SELECT *, ROW_NUMBER() OVER (PARTITION BY id ORDER BY score DESC, block_id) AS position,
COUNT(*) OVER () AS total FROM matches WHERE score > 0
)
SELECT id, content_hash, title, source_url, block_id, text, total
FROM ranked WHERE position <= 6 ORDER BY score DESC, id, block_id LIMIT 60`, string(encoded))
	if err != nil {
		return result, fmt.Errorf("查询文章正文失败：%w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var passage domain.SourcePassage
		if err := rows.Scan(&passage.ArticleID, &passage.ContentHash, &passage.Title, &passage.SourceURL, &passage.BlockID, &passage.Text, &result.Total); err != nil {
			return result, fmt.Errorf("读取正文检索结果失败：%w", err)
		}
		result.Passages = append(result.Passages, passage)
	}
	if err := rows.Err(); err != nil {
		return result, fmt.Errorf("读取正文检索列表失败：%w", err)
	}
	return result, nil
}

// ArticlePassages 只读取正文片段，比较请求不会重复读取图片数据。
func (s *Store) ArticlePassages(ctx context.Context, ids []string) ([]domain.SourcePassage, error) {
	encoded, err := json.Marshal(ids)
	if err != nil {
		return nil, fmt.Errorf("编码比较文章编号失败：%w", err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, content_hash, title, source_url, json_extract(document_json, '$.blocks')
FROM articles WHERE id IN (SELECT value FROM json_each(?)) ORDER BY created_at DESC`, string(encoded))
	if err != nil {
		return nil, fmt.Errorf("读取比较文章失败：%w", err)
	}
	defer rows.Close()
	passages := []domain.SourcePassage{}
	count := 0
	for rows.Next() {
		var source domain.SourcePassage
		var encodedBlocks string
		if err := rows.Scan(&source.ArticleID, &source.ContentHash, &source.Title, &source.SourceURL, &encodedBlocks); err != nil {
			return nil, fmt.Errorf("读取比较文章内容失败：%w", err)
		}
		var blocks []domain.Block
		if err := json.Unmarshal([]byte(encodedBlocks), &blocks); err != nil {
			return nil, fmt.Errorf("读取比较文章片段失败：%w", err)
		}
		if len(blocks) == 0 {
			return nil, fmt.Errorf("文章缺少可比较的正文片段：%s", source.Title)
		}
		for _, block := range blocks {
			passage := source
			passage.BlockID, passage.Text = block.ID, block.Text
			passages = append(passages, passage)
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取比较文章列表失败：%w", err)
	}
	if count != len(ids) {
		return nil, fmt.Errorf("部分比较文章已被删除，请重新选择")
	}
	return passages, nil
}

func (s *Store) SaveResearch(ctx context.Context, report domain.ResearchReport) error {
	if report.ID == "" || report.Question == "" || report.Markdown == "" || (report.Kind != "research" && report.Kind != "compare") {
		return fmt.Errorf("资料分析结果缺少必要信息")
	}
	transaction, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("开始保存资料分析失败：%w", err)
	}
	defer transaction.Rollback()
	checkedHashes := make(map[string]string, len(report.References))
	for _, reference := range report.References {
		hash, checked := checkedHashes[reference.ArticleID]
		if !checked {
			if err := transaction.QueryRowContext(ctx, "SELECT content_hash FROM articles WHERE id = ?", reference.ArticleID).Scan(&hash); err != nil {
				return fmt.Errorf("检查资料分析引用失败：%w", err)
			}
			checkedHashes[reference.ArticleID] = hash
		}
		if hash != reference.ContentHash {
			return fmt.Errorf("资料分析引用的文章版本已经变化")
		}
	}
	encoded, err := json.Marshal(report)
	if err != nil {
		return fmt.Errorf("编码资料分析结果失败：%w", err)
	}
	if _, err := transaction.ExecContext(ctx, `INSERT INTO research_reports(id, kind, question, created_at, document_json) VALUES (?, ?, ?, ?, ?)`, report.ID, report.Kind, report.Question, report.CreatedAt, string(encoded)); err != nil {
		return fmt.Errorf("保存资料分析结果失败：%w", err)
	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("确认保存资料分析失败：%w", err)
	}
	return nil
}

func (s *Store) Research(ctx context.Context, id string) (domain.ResearchReport, error) {
	var encoded string
	var report domain.ResearchReport
	if err := s.db.QueryRowContext(ctx, "SELECT document_json FROM research_reports WHERE id = ?", id).Scan(&encoded); err != nil {
		return report, fmt.Errorf("读取资料分析失败：%w", err)
	}
	if err := json.Unmarshal([]byte(encoded), &report); err != nil {
		return report, fmt.Errorf("读取资料分析内容失败：%w", err)
	}
	return report, nil
}

func (s *Store) ResearchHistory(ctx context.Context) ([]domain.ResearchItem, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, kind, question, created_at FROM research_reports ORDER BY created_at DESC, rowid DESC")
	if err != nil {
		return nil, fmt.Errorf("读取资料分析历史失败：%w", err)
	}
	defer rows.Close()
	items := []domain.ResearchItem{}
	for rows.Next() {
		var item domain.ResearchItem
		if err := rows.Scan(&item.ID, &item.Kind, &item.Question, &item.CreatedAt); err != nil {
			return nil, fmt.Errorf("读取资料分析历史记录失败：%w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取资料分析历史列表失败：%w", err)
	}
	return items, nil
}
