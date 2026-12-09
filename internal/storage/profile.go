package storage

import (
	"context"
	"database/sql"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
	"time"

	"insightlens/internal/domain"
)

// 统计来自同一个读取事务；文章导入数量与用户明确的阅读状态分别计量。
func (s *Store) ReaderProfile(ctx context.Context) (domain.ReaderProfile, error) {
	profile := domain.ReaderProfile{Topics: []domain.ProfileTopic{}, Tags: []domain.ProfileTag{}, RecentNotes: []domain.ProfileNote{}, Feedback: []domain.ProfileFeedback{}, Review: []domain.ProfileArticle{}, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
	transaction, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return profile, fmt.Errorf("开始读取个人画像失败：%w", err)
	}
	defer transaction.Rollback()
	var preferencesJSON string
	err = transaction.QueryRowContext(ctx, "SELECT document_json FROM reading_preferences WHERE id = 1").Scan(&preferencesJSON)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return profile, fmt.Errorf("读取画像设置失败：%w", err)
	}
	if err == nil {
		if err := json.Unmarshal([]byte(preferencesJSON), &profile.Preferences); err != nil {
			return profile, fmt.Errorf("读取画像设置内容失败：%w", err)
		}
		if err := profile.Preferences.Validate(); err != nil {
			return profile, err
		}
	}
	stats := &profile.Statistics
	err = transaction.QueryRowContext(ctx, `SELECT
(SELECT COUNT(*) FROM articles),
(SELECT COUNT(*) FROM favorites),
(SELECT COUNT(DISTINCT article_id) FROM analyses),
(SELECT COUNT(*) FROM article_reading_states WHERE status = 'reading'),
(SELECT COUNT(*) FROM article_reading_states WHERE status = 'read'),
(SELECT COUNT(*) FROM article_reading_states WHERE status = 'revisit'),
(SELECT COUNT(*) FROM reading_notes),
(SELECT COUNT(*) FROM reading_notes WHERE kind = 'question' AND completed = 0),
(SELECT COUNT(*) FROM reading_notes WHERE kind = 'action' AND completed = 0),
(SELECT COUNT(*) FROM reading_feedback WHERE json_extract(document_json, '$.value') = 'mastered') +
(SELECT COUNT(*) FROM article_chat_memories m JOIN articles a ON a.id = m.article_id AND a.content_hash = m.content_hash WHERE m.kind = 'mastered'),
(SELECT COUNT(DISTINCT note_id) FROM practice_runs WHERE status = 'verified')`).Scan(&stats.Articles, &stats.Favorites, &stats.Analyzed, &stats.Reading, &stats.Read, &stats.Revisit, &stats.Notes, &stats.OpenQuestions, &stats.OpenActions, &stats.MasteredRecords, &stats.VerifiedPractices)
	if err != nil {
		return profile, fmt.Errorf("读取阅读统计失败：%w", err)
	}
	if err := readProfileTopics(ctx, transaction, &profile); err != nil {
		return profile, err
	}
	if err := readProfileTags(ctx, transaction, &profile); err != nil {
		return profile, err
	}
	if err := readProfileActivity(ctx, transaction, &profile); err != nil {
		return profile, err
	}
	if err := transaction.Commit(); err != nil {
		return profile, fmt.Errorf("完成读取个人画像失败：%w", err)
	}
	return profile, nil
}

func readProfileTopics(ctx context.Context, transaction *sql.Tx, profile *domain.ReaderProfile) error {
	rows, err := transaction.QueryContext(ctx, `SELECT COALESCE(c.category, ''), COUNT(*),
SUM(CASE WHEN f.article_id IS NOT NULL THEN 1 ELSE 0 END),
SUM(CASE WHEN r.status = 'read' THEN 1 ELSE 0 END)
FROM articles a LEFT JOIN article_classifications c ON c.article_id = a.id
LEFT JOIN favorites f ON f.article_id = a.id LEFT JOIN article_reading_states r ON r.article_id = a.id
GROUP BY COALESCE(c.category, '') ORDER BY COUNT(*) DESC, c.category`)
	if err != nil {
		return fmt.Errorf("读取主题分布失败：%w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var topic domain.ProfileTopic
		if err := rows.Scan(&topic.Category, &topic.Articles, &topic.Favorites, &topic.Read); err != nil {
			return fmt.Errorf("读取主题统计失败：%w", err)
		}
		profile.Topics = append(profile.Topics, topic)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("读取主题列表失败：%w", err)
	}
	return nil
}

func readProfileTags(ctx context.Context, transaction *sql.Tx, profile *domain.ReaderProfile) error {
	rows, err := transaction.QueryContext(ctx, `SELECT name, SUM(articles), SUM(favorites), SUM(notes) FROM (
SELECT j.value AS name, 1 AS articles, CASE WHEN f.article_id IS NULL THEN 0 ELSE 1 END AS favorites, 0 AS notes
FROM article_classifications c JOIN json_each(c.tags_json) j LEFT JOIN favorites f ON f.article_id = c.article_id
UNION ALL SELECT j.value, 0, 0, 1 FROM reading_notes n JOIN json_each(n.tags_json) j
) GROUP BY name ORDER BY SUM(favorites) DESC, SUM(notes) DESC, SUM(articles) DESC, name LIMIT 16`)
	if err != nil {
		return fmt.Errorf("读取阅读标签统计失败：%w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var tag domain.ProfileTag
		if err := rows.Scan(&tag.Name, &tag.Articles, &tag.Favorites, &tag.Notes); err != nil {
			return fmt.Errorf("读取阅读标签失败：%w", err)
		}
		profile.Tags = append(profile.Tags, tag)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("读取阅读标签列表失败：%w", err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("关闭阅读标签查询失败：%w", err)
	}
	return readProfileTagSources(ctx, transaction, profile)
}

func readProfileTagSources(ctx context.Context, transaction *sql.Tx, profile *domain.ReaderProfile) error {
	if len(profile.Tags) == 0 {
		return nil
	}
	indices := make(map[string]int, len(profile.Tags))
	args := make([]any, 0, len(profile.Tags))
	for index, tag := range profile.Tags {
		indices[tag.Name] = index
		args = append(args, tag.Name)
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(args)), ",")
	rows, err := transaction.QueryContext(ctx, `WITH sources AS (
SELECT j.value AS name, a.id AS article_id, a.title AS article_title, '' AS note_id
FROM article_classifications c JOIN articles a ON a.id = c.article_id JOIN json_each(c.tags_json) j
UNION ALL SELECT j.value, a.id, a.title, n.id FROM reading_notes n
JOIN articles a ON a.id = n.article_id JOIN json_each(n.tags_json) j
), ranked AS (SELECT *, ROW_NUMBER() OVER (PARTITION BY name ORDER BY note_id DESC, article_id) AS position
FROM sources WHERE name IN (`+placeholders+`))
SELECT name, article_id, article_title, note_id FROM ranked WHERE position <= 3 ORDER BY name, position`, args...)
	if err != nil {
		return fmt.Errorf("读取标签来源失败：%w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		var source domain.ProfileTagSource
		if err := rows.Scan(&name, &source.ArticleID, &source.ArticleTitle, &source.NoteID); err != nil {
			return fmt.Errorf("读取标签来源记录失败：%w", err)
		}
		index := indices[name]
		profile.Tags[index].Sources = append(profile.Tags[index].Sources, source)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("读取标签来源列表失败：%w", err)
	}
	return nil
}
