package storage

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"strings"

	"insightlens/internal/domain"
)

func (s *Store) ChatHistory(ctx context.Context, articleID string) ([]domain.ChatTurn, error) {
	var hash string
	if err := s.db.QueryRowContext(ctx, "SELECT content_hash FROM articles WHERE id = ?", articleID).Scan(&hash); err != nil {
		return nil, fmt.Errorf("读取对话所属文章失败：%w", err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT document_json FROM article_chat_turns
WHERE article_id = ? AND content_hash = ? ORDER BY created_at, rowid`, articleID, hash)
	if err != nil {
		return nil, fmt.Errorf("读取文章对话失败：%w", err)
	}
	defer rows.Close()
	turns := []domain.ChatTurn{}
	for rows.Next() {
		var encoded string
		var turn domain.ChatTurn
		if err := rows.Scan(&encoded); err != nil {
			return nil, fmt.Errorf("读取对话记录失败：%w", err)
		}
		if err := json.Unmarshal([]byte(encoded), &turn); err != nil {
			return nil, fmt.Errorf("读取对话内容失败：%w", err)
		}
		turns = append(turns, turn)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取文章对话列表失败：%w", err)
	}
	return turns, nil
}

func (s *Store) SaveChatTurn(ctx context.Context, turn domain.ChatTurn) error {
	if err := domain.ValidateChatQuestion(turn.Question); err != nil {
		return err
	}
	if turn.ID == "" || turn.ArticleID == "" || turn.ContentHash == "" || strings.TrimSpace(turn.Markdown) == "" || turn.CreatedAt == "" {
		return fmt.Errorf("阅读对话缺少保存所需的信息")
	}
	for _, reference := range turn.References {
		if reference.ArticleID != turn.ArticleID || reference.ContentHash != turn.ContentHash {
			return fmt.Errorf("阅读对话引用了其他文章或内容版本")
		}
	}
	transaction, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("开始保存阅读对话失败：%w", err)
	}
	defer transaction.Rollback()
	var hash string
	if err := transaction.QueryRowContext(ctx, "SELECT content_hash FROM articles WHERE id = ?", turn.ArticleID).Scan(&hash); err != nil {
		return fmt.Errorf("检查对话文章版本失败：%w", err)
	}
	if hash != turn.ContentHash {
		return fmt.Errorf("阅读对话对应的文章版本已经变化")
	}
	encoded, err := json.Marshal(turn)
	if err != nil {
		return fmt.Errorf("编码阅读对话失败：%w", err)
	}
	if _, err := transaction.ExecContext(ctx, `INSERT INTO article_chat_turns(id, article_id, content_hash, created_at, document_json) VALUES (?, ?, ?, ?, ?)`, turn.ID, turn.ArticleID, turn.ContentHash, turn.CreatedAt, string(encoded)); err != nil {
		return fmt.Errorf("保存阅读对话失败：%w", err)
	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("确认保存阅读对话失败：%w", err)
	}
	return nil
}

func (s *Store) ClearChat(ctx context.Context, articleID string) error {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM article_chat_turns WHERE article_id = ?", articleID); err != nil {
		return fmt.Errorf("清空文章对话失败：%w", err)
	}
	return nil
}
