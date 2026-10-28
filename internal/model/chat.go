package model

import (
	"context"
	_ "embed"
	"encoding/json/v2"
	"fmt"
	"unicode/utf8"

	"insightlens/internal/domain"
)

//go:embed prompts/article-chat.md
var chatInstruction string

func (c *Client) Chat(ctx context.Context, article domain.Article, analysis domain.Analysis, question string, history []domain.ChatTurn, readingContext domain.ReadingContext, onReasoning func(string)) (domain.ChatTurn, error) {
	if err := domain.ValidateChatQuestion(question); err != nil {
		return domain.ChatTurn{}, err
	}
	passages := make([]domain.SourcePassage, 0, len(article.Blocks))
	for _, block := range article.Blocks {
		passages = append(passages, domain.SourcePassage{ArticleID: article.ID, ContentHash: article.ContentHash, Title: article.Title, SourceURL: article.SourceURL, BlockID: block.ID, Text: block.Text})
	}
	if len(passages) == 0 {
		return domain.ChatTurn{}, fmt.Errorf("当前文章没有可供阅读助手使用的正文")
	}
	type contextTurn struct {
		Question string `json:"question"`
		Answer   string `json:"answer"`
	}
	previous := []contextTurn{}
	contextIDs := []string{}
	for _, turn := range history[max(0, len(history)-6):] {
		previous = append(previous, contextTurn{Question: turn.Question, Answer: turn.Markdown})
		contextIDs = append(contextIDs, turn.ID)
	}
	data := struct {
		Question       string                 `json:"question"`
		Passages       []domain.SourcePassage `json:"passages"`
		Analysis       string                 `json:"analysis"`
		History        []contextTurn          `json:"history"`
		ReadingContext domain.ReadingContext  `json:"readingContext"`
	}{question, passages, analysis.Markdown, previous, readingContext}
	encoded, err := json.Marshal(data)
	if err != nil {
		return domain.ChatTurn{}, fmt.Errorf("编码阅读对话背景失败：%w", err)
	}
	if utf8.RuneCount(encoded) > 120000 {
		return domain.ChatTurn{}, fmt.Errorf("本次文章、报告与对话背景超过 120000 个字符，请清空历史对话或选择原文后提问")
	}
	content, err := c.completeJSON(ctx, chatInstruction, data, onReasoning)
	if err != nil {
		return domain.ChatTurn{}, err
	}
	result, err := parseResearch(content, "chat", passages, readingContext)
	if err != nil {
		return domain.ChatTurn{}, err
	}
	if len(result.References) > 6 {
		return domain.ChatTurn{}, fmt.Errorf("阅读助手引用数量超过六项")
	}
	return domain.ChatTurn{ArticleID: article.ID, ContentHash: article.ContentHash, AnalysisID: analysis.ID, ContextTurnIDs: contextIDs, Question: question, Markdown: result.Markdown, References: result.References, ReadingContext: readingContext, ModelName: c.modelName}, nil
}
