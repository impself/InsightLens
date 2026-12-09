package storage

import (
	"context"
	"database/sql"
	"encoding/json/v2"
	"fmt"

	"insightlens/internal/domain"
)

func readProfileActivity(ctx context.Context, transaction *sql.Tx, profile *domain.ReaderProfile) error {
	if err := readProfileNotes(ctx, transaction, profile); err != nil {
		return err
	}
	if err := readProfileFeedback(ctx, transaction, profile); err != nil {
		return err
	}
	rows, err := transaction.QueryContext(ctx, `SELECT a.id, a.title, r.status, r.updated_at
FROM article_reading_states r JOIN articles a ON a.id = r.article_id
WHERE r.status IN ('revisit', 'reading') ORDER BY r.status DESC, r.updated_at DESC LIMIT 20`)
	if err != nil {
		return fmt.Errorf("读取继续阅读列表失败：%w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var article domain.ProfileArticle
		if err := rows.Scan(&article.ID, &article.Title, &article.Status, &article.UpdatedAt); err != nil {
			return fmt.Errorf("读取继续阅读记录失败：%w", err)
		}
		profile.Review = append(profile.Review, article)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("读取继续阅读列表失败：%w", err)
	}
	return nil
}

func readProfileNotes(ctx context.Context, transaction *sql.Tx, profile *domain.ReaderProfile) error {
	rows, err := transaction.QueryContext(ctx, `SELECT n.id, n.article_id, a.title, n.title, n.kind, n.completed, n.updated_at
FROM reading_notes n JOIN articles a ON a.id = n.article_id ORDER BY n.updated_at DESC LIMIT 10`)
	if err != nil {
		return fmt.Errorf("读取最近笔记失败：%w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var note domain.ProfileNote
		if err := rows.Scan(&note.ID, &note.ArticleID, &note.ArticleTitle, &note.Title, &note.Kind, &note.Completed, &note.UpdatedAt); err != nil {
			return fmt.Errorf("读取最近笔记记录失败：%w", err)
		}
		profile.RecentNotes = append(profile.RecentNotes, note)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("读取最近笔记列表失败：%w", err)
	}
	return nil
}

func readProfileFeedback(ctx context.Context, transaction *sql.Tx, profile *domain.ReaderProfile) error {
	rows, err := transaction.QueryContext(ctx, `SELECT a.id, a.title, f.document_json FROM reading_feedback f
JOIN articles a ON a.id = f.article_id WHERE json_extract(f.document_json, '$.value') <> '' OR json_extract(f.document_json, '$.note') <> ''
ORDER BY f.updated_at DESC LIMIT 6`)
	if err != nil {
		return fmt.Errorf("读取画像阅读反馈失败：%w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item domain.ProfileFeedback
		var encoded string
		if err := rows.Scan(&item.ArticleID, &item.ArticleTitle, &encoded); err != nil {
			return fmt.Errorf("读取画像反馈记录失败：%w", err)
		}
		if err := json.Unmarshal([]byte(encoded), &item.Feedback); err != nil {
			return fmt.Errorf("读取画像反馈内容失败：%w", err)
		}
		profile.Feedback = append(profile.Feedback, item)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("读取画像反馈列表失败：%w", err)
	}
	return nil
}
