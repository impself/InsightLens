package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ChatTurn 保存一轮已完成的文章问答及生成时的阅读背景。
type ChatTurn struct {
	ID             string            `json:"id"`
	ArticleID      string            `json:"articleId"`
	ContentHash    string            `json:"contentHash"`
	AnalysisID     string            `json:"analysisId"`
	ContextTurnIDs []string          `json:"contextTurnIds"`
	Question       string            `json:"question"`
	Markdown       string            `json:"markdown"`
	References     []SourceReference `json:"references"`
	ReadingContext ReadingContext    `json:"readingContext"`
	ModelName      string            `json:"modelName"`
	CreatedAt      string            `json:"createdAt"`
	Selection      ChatSelection     `json:"selection,omitzero"`
	Context        ChatContextUsage  `json:"context,omitzero"`
	Memories       []ChatMemory      `json:"memories,omitempty"`
}

// ChatSelection 关联用户选中的连续原文；服务器会重新核对所属片段。
type ChatSelection struct {
	BlockID string `json:"blockId"`
	Quote   string `json:"quote"`
}

type ChatRequest struct {
	ArticleID   string        `json:"articleId"`
	ContentHash string        `json:"contentHash"`
	AnalysisID  string        `json:"analysisId"`
	Question    string        `json:"question"`
	Selection   ChatSelection `json:"selection,omitzero"`
}

// ChatContextUsage 记录实际发送范围，便于查看回答使用了哪些资料。
type ChatContextUsage struct {
	InputCharacters int      `json:"inputCharacters"`
	InputLimit      int      `json:"inputLimit"`
	OutputTokens    int      `json:"outputTokens"`
	SourceBlocks    int      `json:"sourceBlocks"`
	TotalBlocks     int      `json:"totalBlocks"`
	TotalTurns      int      `json:"totalTurns"`
	RecalledTurnIDs []string `json:"recalledTurnIds"`
	MemoryIDs       []string `json:"memoryIds"`
	AnalysisUsed    bool     `json:"analysisUsed"`
}

// ChatMemory 仅由用户确认保存，适用于指定文章内容版本。
type ChatMemory struct {
	ID           string `json:"id"`
	ArticleID    string `json:"articleId"`
	ContentHash  string `json:"contentHash"`
	SourceTurnID string `json:"sourceTurnId"`
	Kind         string `json:"kind"`
	Text         string `json:"text"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
}

func (m ChatMemory) Validate() error {
	if m.ArticleID == "" || m.ContentHash == "" || m.SourceTurnID == "" {
		return fmt.Errorf("文章记忆需要关联文章版本和来源问答")
	}
	if m.Kind != "note" && m.Kind != "correction" && m.Kind != "mastered" {
		return fmt.Errorf("记忆类型需要选择笔记、纠正回答或已掌握")
	}
	if strings.TrimSpace(m.Text) == "" || utf8.RuneCountInString(m.Text) > 600 || strings.ContainsRune(m.Text, 0) {
		return fmt.Errorf("记忆内容需要包含 1 至 600 个字符，不能包含空字符")
	}
	return nil
}

func ValidateChatQuestion(question string) error {
	if strings.TrimSpace(question) == "" || utf8.RuneCountInString(question) > 2000 || strings.ContainsRune(question, 0) {
		return fmt.Errorf("阅读问题需要包含 1 至 2000 个字符，不能包含空字符")
	}
	return nil
}
