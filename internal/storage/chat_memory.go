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

func (s *Store) ChatMemories(ctx context.Context, articleID string) ([]domain.ChatMemory, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT m.document_json FROM article_chat_memories m
JOIN articles a ON a.id = m.article_id AND a.content_hash = m.content_hash
WHERE m.article_id = ? ORDER BY m.created_at, m.id`, articleID)
	if err != nil {
		return nil, fmt.Errorf("读取文章记忆失败：%w", err)
	}
	defer rows.Close()
	memories := []domain.ChatMemory{}
	for rows.Next() {
		var encoded string
		var memory domain.ChatMemory
		if err := rows.Scan(&encoded); err != nil {
			return nil, fmt.Errorf("读取记忆记录失败：%w", err)
		}
		if err := json.Unmarshal([]byte(encoded), &memory); err != nil {
			return nil, fmt.Errorf("读取记忆内容失败：%w", err)
		}
		memories = append(memories, memory)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取文章记忆列表失败：%w", err)
	}
	return memories, nil
}

func (s *Store) SaveChatMemory(ctx context.Context, memory domain.ChatMemory) (domain.ChatMemory, error) {
	memory.Text = strings.TrimSpace(memory.Text)
	if err := memory.Validate(); err != nil {
		return domain.ChatMemory{}, err
	}
	transaction, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.ChatMemory{}, fmt.Errorf("开始保存文章记忆失败：%w", err)
	}
	defer transaction.Rollback()
	var hash string
	if err := transaction.QueryRowContext(ctx, `SELECT t.content_hash FROM article_chat_turns t
JOIN articles a ON a.id = t.article_id AND a.content_hash = t.content_hash
WHERE t.id = ? AND t.article_id = ?`, memory.SourceTurnID, memory.ArticleID).Scan(&hash); err != nil {
		return domain.ChatMemory{}, fmt.Errorf("检查记忆来源问答失败：%w", err)
	}
	if hash != memory.ContentHash {
		return domain.ChatMemory{}, fmt.Errorf("记忆来源与当前文章版本不一致")
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	memory.CreatedAt, memory.UpdatedAt = now, now
	if memory.ID == "" {
		var count int
		if err := transaction.QueryRowContext(ctx, "SELECT COUNT(*) FROM article_chat_memories WHERE article_id = ? AND content_hash = ?", memory.ArticleID, hash).Scan(&count); err != nil {
			return domain.ChatMemory{}, fmt.Errorf("检查文章记忆数量失败：%w", err)
		}
		if count >= 12 {
			return domain.ChatMemory{}, fmt.Errorf("每篇文章最多保存十二条记忆，请编辑或删除已有记录")
		}
		memory.ID = uuid.New().String()
	} else {
		var sourceID string
		if err := transaction.QueryRowContext(ctx, "SELECT source_turn_id, created_at FROM article_chat_memories WHERE id = ? AND article_id = ? AND content_hash = ?", memory.ID, memory.ArticleID, hash).Scan(&sourceID, &memory.CreatedAt); err != nil {
			return domain.ChatMemory{}, fmt.Errorf("读取待更新的文章记忆失败：%w", err)
		}
		if sourceID != memory.SourceTurnID {
			return domain.ChatMemory{}, fmt.Errorf("编辑记忆时不能变更来源问答")
		}
	}
	var existingID string
	err = transaction.QueryRowContext(ctx, "SELECT id FROM article_chat_memories WHERE article_id = ? AND content_hash = ? AND source_turn_id = ? AND kind = ?", memory.ArticleID, hash, memory.SourceTurnID, memory.Kind).Scan(&existingID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return domain.ChatMemory{}, fmt.Errorf("检查已有记忆失败：%w", err)
	}
	if existingID != "" && existingID != memory.ID {
		return domain.ChatMemory{}, fmt.Errorf("这轮问答已有同类记忆，请编辑已有记录")
	}
	encoded, err := json.Marshal(memory)
	if err != nil {
		return domain.ChatMemory{}, fmt.Errorf("编码文章记忆失败：%w", err)
	}
	if _, err := transaction.ExecContext(ctx, `INSERT INTO article_chat_memories
(id, article_id, content_hash, source_turn_id, kind, created_at, updated_at, document_json)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET kind = excluded.kind, updated_at = excluded.updated_at, document_json = excluded.document_json`,
		memory.ID, memory.ArticleID, memory.ContentHash, memory.SourceTurnID, memory.Kind, memory.CreatedAt, memory.UpdatedAt, string(encoded)); err != nil {
		return domain.ChatMemory{}, fmt.Errorf("保存文章记忆失败：%w", err)
	}
	if err := transaction.Commit(); err != nil {
		return domain.ChatMemory{}, fmt.Errorf("确认保存文章记忆失败：%w", err)
	}
	return memory, nil
}

func (s *Store) DeleteChatMemory(ctx context.Context, articleID, memoryID string) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM article_chat_memories WHERE id = ? AND article_id = ?
AND content_hash = (SELECT content_hash FROM articles WHERE id = ?)`, memoryID, articleID, articleID)
	if err != nil {
		return fmt.Errorf("删除文章记忆失败：%w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("检查记忆删除结果失败：%w", err)
	}
	if count != 1 {
		return fmt.Errorf("没有找到当前文章的这条记忆")
	}
	return nil
}
