package model

import (
	"context"
	_ "embed"
	"encoding/json/v2"
	"fmt"

	"insightlens/internal/domain"
)

//go:embed prompts/article-chat.md
var chatInstruction string

type ChatInput struct {
	Article         domain.Article
	Analysis        domain.Analysis
	Request         domain.ChatRequest
	History         []domain.ChatTurn
	Memories        []domain.ChatMemory
	ReadingContext  domain.ReadingContext
	Terms           []string
	FollowTerms     []string
	CharacterLimit  int
	MaxOutputTokens int
}

func (c *Client) Chat(ctx context.Context, input ChatInput, onReasoning func(string)) (domain.ChatTurn, error) {
	data, usage, err := buildChatContext(input)
	if err != nil {
		return domain.ChatTurn{}, err
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		return domain.ChatTurn{}, fmt.Errorf("编码阅读对话背景失败：%w", err)
	}
	payload := chatRequest{Model: c.modelName, Stream: true, MaxTokens: input.MaxOutputTokens, Messages: []chatMessage{
		{Role: "system", Content: chatInstruction}, {Role: "user", Content: string(encoded)},
	}}
	payload.ResponseFormat.Type = "json_object"
	content, err := c.complete(ctx, payload, onReasoning)
	if err != nil {
		return domain.ChatTurn{}, err
	}
	result, err := parseResearch(content, "chat", data.Passages, data.ReadingContext)
	if err != nil {
		return domain.ChatTurn{}, err
	}
	if len(result.References) > 6 {
		return domain.ChatTurn{}, fmt.Errorf("阅读助手引用数量超过六项")
	}
	contextIDs := make([]string, 0, len(data.History))
	for _, turn := range data.History {
		contextIDs = append(contextIDs, turn.ID)
	}
	return domain.ChatTurn{ArticleID: input.Article.ID, ContentHash: input.Article.ContentHash, AnalysisID: input.Analysis.ID, ContextTurnIDs: contextIDs, Question: input.Request.Question, Markdown: result.Markdown, References: result.References, ReadingContext: data.ReadingContext, ModelName: c.modelName, Selection: input.Request.Selection, Context: usage, Memories: data.Memories}, nil
}
