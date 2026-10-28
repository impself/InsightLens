package model

import (
	"context"
	_ "embed"
	"encoding/json/v2"
	"fmt"

	"insightlens/internal/domain"
)

//go:embed prompts/article-classification.md
var classificationInstruction string

// Classify 使用已有正文补充分类，历史报告继续保留。
func (c *Client) Classify(ctx context.Context, article domain.Article, onReasoning func(string)) (domain.Classification, error) {
	payload, err := buildRequest(article, c.modelName, false)
	if err != nil {
		return domain.Classification{}, err
	}
	payload.Messages[0].Content = classificationInstruction
	content, err := c.complete(ctx, payload, onReasoning)
	if err != nil {
		return domain.Classification{}, err
	}
	var classification domain.Classification
	if err := json.Unmarshal([]byte(content), &classification, json.RejectUnknownMembers(true)); err != nil {
		return domain.Classification{}, fmt.Errorf("模型分类未遵循规定 JSON 结构")
	}
	if err := classification.Validate(); err != nil {
		return domain.Classification{}, err
	}
	return classification, nil
}
