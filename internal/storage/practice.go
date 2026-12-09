package storage

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"strings"
	"time"
	"uuid"

	"insightlens/internal/domain"
)

func (s *Store) PracticeRuns(ctx context.Context, noteID string) ([]domain.PracticeRun, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT document_json FROM practice_runs WHERE note_id = ? ORDER BY updated_at DESC, id", noteID)
	if err != nil {
		return nil, fmt.Errorf("查询实践验证失败：%w", err)
	}
	defer rows.Close()
	runs := []domain.PracticeRun{}
	for rows.Next() {
		var encoded string
		var run domain.PracticeRun
		if err := rows.Scan(&encoded); err != nil {
			return nil, fmt.Errorf("读取验证记录失败：%w", err)
		}
		if err := json.Unmarshal([]byte(encoded), &run); err != nil {
			return nil, fmt.Errorf("读取验证内容失败：%w", err)
		}
		runs = append(runs, run)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取验证列表失败：%w", err)
	}
	return runs, nil
}

func (s *Store) SavePracticeRun(ctx context.Context, run domain.PracticeRun) (domain.PracticeRun, error) {
	run.Title = strings.TrimSpace(run.Title)
	if err := run.Validate(); err != nil {
		return domain.PracticeRun{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.PracticeRun{}, fmt.Errorf("开始保存实践验证失败：%w", err)
	}
	defer tx.Rollback()
	var kind, currentHash string
	if err := tx.QueryRowContext(ctx, `SELECT n.kind, n.title, n.article_id, n.content_hash, a.content_hash
FROM reading_notes n JOIN articles a ON a.id = n.article_id WHERE n.id = ?`, run.NoteID).Scan(&kind, &run.NoteTitle, &run.ArticleID, &run.ContentHash, &currentHash); err != nil {
		return domain.PracticeRun{}, fmt.Errorf("检查验证所属实践任务失败：%w", err)
	}
	if kind != "action" || currentHash != run.ContentHash {
		return domain.PracticeRun{}, fmt.Errorf("验证记录需要关联当前文章版本的实践任务")
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if run.ID == "" {
		run.ID, run.Revision, run.CreatedAt = uuid.New().String(), 0, now
	} else {
		var encoded string
		if err := tx.QueryRowContext(ctx, "SELECT document_json FROM practice_runs WHERE id = ? AND note_id = ?", run.ID, run.NoteID).Scan(&encoded); err != nil {
			return domain.PracticeRun{}, fmt.Errorf("读取待更新验证记录失败：%w", err)
		}
		var previous domain.PracticeRun
		if err := json.Unmarshal([]byte(encoded), &previous); err != nil {
			return domain.PracticeRun{}, fmt.Errorf("读取验证原内容失败：%w", err)
		}
		if run.Revision != previous.Revision {
			return domain.PracticeRun{}, fmt.Errorf("验证记录已经更新，请重新读取后编辑")
		}
		run.CreatedAt = previous.CreatedAt
	}
	// 每次保存通过的验证都记录本次明确确认的时间。
	run.VerifiedAt = ""
	if run.Status == "verified" {
		run.VerifiedAt = now
	} else {
		run.Confirmed = false
	}
	previousRevision := run.Revision
	run.Revision++
	run.UpdatedAt = now
	encoded, err := json.Marshal(run)
	if err != nil {
		return domain.PracticeRun{}, fmt.Errorf("编码验证记录失败：%w", err)
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO practice_runs(id, note_id, status, revision, updated_at, document_json)
VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT(id) DO UPDATE SET status = excluded.status,
revision = excluded.revision, updated_at = excluded.updated_at, document_json = excluded.document_json
WHERE practice_runs.revision = ?`, run.ID, run.NoteID, run.Status, run.Revision, now, string(encoded), previousRevision)
	if err != nil {
		return domain.PracticeRun{}, fmt.Errorf("保存验证记录失败：%w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return domain.PracticeRun{}, fmt.Errorf("检查验证保存结果失败：%w", err)
	}
	if count != 1 {
		return domain.PracticeRun{}, fmt.Errorf("验证记录已经更新，请重新读取后编辑")
	}
	if err := tx.Commit(); err != nil {
		return domain.PracticeRun{}, fmt.Errorf("确认保存验证记录失败：%w", err)
	}
	return run, nil
}

func (s *Store) DeletePracticeRun(ctx context.Context, id string, revision int) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM practice_runs WHERE id = ? AND revision = ?", id, revision)
	if err != nil {
		return fmt.Errorf("删除验证记录失败：%w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("检查验证删除结果失败：%w", err)
	}
	if count != 1 {
		return fmt.Errorf("验证记录已经更新或删除，请重新读取")
	}
	return nil
}
