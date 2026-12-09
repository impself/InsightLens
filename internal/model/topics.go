package model

import (
	"context"
	_ "embed"
	"encoding/json/v2"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"insightlens/internal/domain"
)

//go:embed prompts/topic-assistant.md
var topicInstruction string

//go:embed prompts/article-novelty.md
var noveltyInstruction string

type topicHistory struct {
	ID       string `json:"id"`
	Question string `json:"question"`
	Answer   string `json:"answerExcerpt"`
}

func (c *Client) TopicAnalysis(ctx context.Context, report domain.TopicReport, passages []domain.SourcePassage, history []domain.TopicReport, maxOutputTokens int, onReasoning func(string)) (domain.TopicReport, error) {
	report.ContextReportIDs = []string{}
	previous := []topicHistory{}
	for _, item := range history {
		if len(previous) >= 2 {
			break
		}
		if item.Kind == "qa" && item.Topic.Revision == report.Topic.Revision {
			previous = append(previous, topicHistory{item.ID, item.Question, chatExcerpt(item.Markdown, nil, 1600)})
			report.ContextReportIDs = append(report.ContextReportIDs, item.ID)
		}
	}
	data := struct {
		Topic          domain.Topic              `json:"topic"`
		Question       string                    `json:"question"`
		TargetID       string                    `json:"targetArticleId"`
		ReadingContext domain.ReadingContext     `json:"readingContext"`
		Notes          []domain.TopicNoteContext `json:"notes"`
		Priors         []domain.NoveltyPrior     `json:"priors"`
		EligiblePriors int                       `json:"eligiblePriors"`
		Passages       []domain.SourcePassage    `json:"passages"`
		History        []topicHistory            `json:"history"`
	}{report.Topic, report.Question, report.ArticleID, report.ReadingContext, report.Notes, report.Priors, report.EligiblePriors, passages, previous}
	instruction := topicInstruction
	if report.Kind == "novelty" {
		instruction = noveltyInstruction
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		return report, fmt.Errorf("编码专题请求失败：%w", err)
	}
	limit := 60000
	if report.Kind == "novelty" {
		limit = 120000
	}
	if utf8.RuneCount(encoded)+utf8.RuneCountInString(instruction) > limit {
		return report, fmt.Errorf("专题请求超过 %d 个字符，请缩短学习目标、笔记或目标文章", limit)
	}
	content, err := c.completeJSONTokens(ctx, instruction, data, maxOutputTokens, onReasoning)
	if err != nil {
		return report, err
	}
	if report.Kind == "novelty" {
		return parseNovelty(content, report, passages)
	}
	parsed, err := parseResearch(content, "chat", passages, report.ReadingContext)
	if err != nil {
		return report, err
	}
	if utf8.RuneCountInString(parsed.Markdown) > 8000 {
		return report, fmt.Errorf("专题问答正文超过八千个字符")
	}
	report.Markdown, report.References = parsed.Markdown, parsed.References
	report.Findings = []domain.NoveltyFinding{}
	return report, nil
}

type topicReference struct {
	ArticleID string `json:"articleId"`
	BlockID   string `json:"blockId"`
	Quote     string `json:"quote"`
	Note      string `json:"note"`
}

type noveltyResponseFinding struct {
	Kind             string           `json:"kind"`
	Title            string           `json:"title"`
	Explanation      string           `json:"explanation"`
	TargetReferences []topicReference `json:"targetReferences"`
	PriorReferences  []topicReference `json:"priorReferences"`
}

type noveltyResponse struct {
	Markdown string                   `json:"markdown"`
	Findings []noveltyResponseFinding `json:"findings"`
}

func parseNovelty(content string, report domain.TopicReport, passages []domain.SourcePassage) (domain.TopicReport, error) {
	var result noveltyResponse
	if err := json.Unmarshal([]byte(content), &result, json.RejectUnknownMembers(true)); err != nil {
		return report, fmt.Errorf("新增价值判断没有返回规定的 JSON 结构")
	}
	if strings.TrimSpace(result.Markdown) == "" || utf8.RuneCountInString(result.Markdown) > 12000 || len(result.Findings) == 0 || len(result.Findings) > 6 {
		return report, fmt.Errorf("新增价值判断缺少正文，或发现项数量超出一至六项")
	}
	report.Markdown, report.Findings, report.References = result.Markdown, []domain.NoveltyFinding{}, []domain.SourceReference{}
	priorIDs := make(map[string]bool)
	for _, prior := range report.Priors {
		priorIDs[prior.ArticleID] = true
	}
	for _, item := range result.Findings {
		if item.Kind != "addition" && item.Kind != "overlap" && item.Kind != "difference" && item.Kind != "uncertain" {
			return report, fmt.Errorf("新增价值判断包含无效的发现类型")
		}
		if strings.TrimSpace(item.Title) == "" || utf8.RuneCountInString(item.Title) > 100 || strings.TrimSpace(item.Explanation) == "" || utf8.RuneCountInString(item.Explanation) > 2000 {
			return report, fmt.Errorf("新增价值发现项需要有效的标题和说明")
		}
		if len(item.TargetReferences) < 1 || len(item.TargetReferences) > 2 || item.PriorReferences == nil || len(item.PriorReferences) > 2 {
			return report, fmt.Errorf("每项发现需要一至两处目标文章引文，对照引文最多两处")
		}
		if (item.Kind == "overlap" || item.Kind == "difference") && len(item.PriorReferences) == 0 {
			return report, fmt.Errorf("重复内容与观点差异需要新旧文章双方的原文依据")
		}
		for _, ref := range item.TargetReferences {
			if ref.ArticleID != report.ArticleID {
				return report, fmt.Errorf("目标文章引文超出选定文章范围")
			}
		}
		for _, ref := range item.PriorReferences {
			if !priorIDs[ref.ArticleID] {
				return report, fmt.Errorf("对照引文超出本次选定的已读资料范围")
			}
		}
		validated, err := validateReferences(slices.Concat(item.TargetReferences, item.PriorReferences), "chat", passages)
		if err != nil {
			return report, err
		}
		split := len(item.TargetReferences)
		report.Findings = append(report.Findings, domain.NoveltyFinding{Kind: item.Kind, Title: item.Title, Explanation: item.Explanation,
			TargetReferences: validated[:split], PriorReferences: validated[split:]})
		report.References = append(report.References, validated...)
	}
	return report, nil
}
