package model

import (
	"encoding/json/v2"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"insightlens/internal/domain"
)

type chatContextTurn struct {
	ID              string   `json:"id"`
	Question        string   `json:"question"`
	Answer          string   `json:"answer"`
	AnswerOmitted   bool     `json:"answerOmitted"`
	AnswerExcerpt   bool     `json:"answerExcerpt"`
	UserCorrections []string `json:"userCorrections"`
}

type chatContextData struct {
	Question       string                 `json:"question"`
	Selection      domain.ChatSelection   `json:"selection,omitzero"`
	Passages       []domain.SourcePassage `json:"passages"`
	Analysis       string                 `json:"analysisExcerpt"`
	History        []chatContextTurn      `json:"history"`
	Memories       []domain.ChatMemory    `json:"userConfirmedMemories"`
	ReadingContext domain.ReadingContext  `json:"readingContext"`
	TotalBlocks    int                    `json:"totalSourceBlocks"`
	TotalTurns     int                    `json:"totalHistoryTurns"`
}

// 按实际 JSON 字符计量，并计算 system 提示词；输入字符与模型 token 分别配置。
type chatBudget struct {
	used  int
	limit int
}

func (b *chatBudget) add(value any, ceiling int) (bool, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return false, fmt.Errorf("计算阅读背景容量失败：%w", err)
	}
	// 一个额外字符为数组分隔符预留空间。
	size := utf8.RuneCount(encoded) + 1
	if b.used+size > min(b.limit, ceiling) {
		return false, nil
	}
	b.used += size
	return true, nil
}

func (b *chatBudget) replace(previous, next any, ceiling int) (bool, error) {
	prevEncoded, err := json.Marshal(previous)
	if err != nil {
		return false, fmt.Errorf("计算阅读背景容量失败：%w", err)
	}
	nextEncoded, err := json.Marshal(next)
	if err != nil {
		return false, fmt.Errorf("计算阅读背景容量失败：%w", err)
	}
	delta := max(0, utf8.RuneCount(nextEncoded)-utf8.RuneCount(prevEncoded))
	if b.used+delta > min(b.limit, ceiling) {
		return false, nil
	}
	b.used += delta
	return true, nil
}

func buildChatContext(input ChatInput) (chatContextData, domain.ChatContextUsage, error) {
	data := chatContextData{Question: input.Request.Question, Selection: input.Request.Selection, Passages: []domain.SourcePassage{}, History: []chatContextTurn{}, Memories: input.Memories, ReadingContext: domain.ReadingContext{Preferences: input.ReadingContext.Preferences, Feedback: []domain.FeedbackExample{}}, TotalBlocks: len(input.Article.Blocks), TotalTurns: len(input.History)}
	usage := domain.ChatContextUsage{InputLimit: input.CharacterLimit, OutputTokens: input.MaxOutputTokens, TotalBlocks: len(input.Article.Blocks), TotalTurns: len(input.History), RecalledTurnIDs: []string{}, MemoryIDs: []string{}}
	if err := validateChatInput(input); err != nil {
		return data, usage, err
	}
	for _, memory := range data.Memories {
		usage.MemoryIDs = append(usage.MemoryIDs, memory.ID)
	}
	usedBlocks := make(map[string]bool)
	if data.Selection.BlockID != "" {
		data.Passages = append(data.Passages, sourcePassage(input.Article, data.Selection.BlockID, data.Selection.Quote))
		usedBlocks[data.Selection.BlockID] = true
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		return data, usage, fmt.Errorf("编码必要阅读背景失败：%w", err)
	}
	budget := chatBudget{used: utf8.RuneCount(encoded) + utf8.RuneCountInString(chatInstruction), limit: input.CharacterLimit}
	if budget.used > budget.limit {
		return data, usage, fmt.Errorf("问题、选中文字和已确认记忆超过 CHAT_CONTEXT_CHARACTERS，请缩短问题、引用或记忆内容")
	}
	if data.Selection.BlockID != "" {
		index := slices.IndexFunc(input.Article.Blocks, func(block domain.Block) bool { return block.ID == data.Selection.BlockID })
		text := chatExcerpt(input.Article.Blocks[index].Text, []string{data.Selection.Quote}, 4000)
		added, err := budget.replace(data.Passages[0].Text, text, min(budget.limit-2000, budget.used+3000))
		if err != nil {
			return data, usage, err
		}
		if added {
			data.Passages[0].Text = text
		}
	}
	if err := selectChatHistory(input, &data, &usage, &budget); err != nil {
		return data, usage, err
	}
	candidates := rankChatPassages(input, data.History)
	// 为所选报告预留空间；原文依据始终优先于报告解释。
	reportReserve := min(3000, utf8.RuneCountInString(input.Analysis.Markdown)+100)
	for _, candidate := range candidates {
		if candidate.score <= 0 && len(data.Passages) > 0 {
			continue
		}
		if err := addChatPassage(input, candidate.index, &data, &budget, usedBlocks, max(budget.used, budget.limit-reportReserve)); err != nil {
			return data, usage, err
		}
	}
	if input.Analysis.Markdown != "" {
		excerpt := chatExcerpt(input.Analysis.Markdown, input.Terms, 2800)
		added, err := budget.add(excerpt, budget.limit)
		if err != nil {
			return data, usage, err
		}
		if added {
			data.Analysis, usage.AnalysisUsed = excerpt, true
		}
	}
	for _, feedback := range input.ReadingContext.Feedback {
		if chatScore(feedback.Title+feedback.Feedback.Note, input.Terms) == 0 || len(data.ReadingContext.Feedback) >= 3 {
			continue
		}
		added, err := budget.add(feedback, budget.limit)
		if err != nil {
			return data, usage, err
		}
		if added {
			data.ReadingContext.Feedback = append(data.ReadingContext.Feedback, feedback)
		}
	}
	for _, candidate := range candidates {
		if err := addChatPassage(input, candidate.index, &data, &budget, usedBlocks, budget.limit); err != nil {
			return data, usage, err
		}
	}
	if len(data.Passages) == 0 {
		return data, usage, fmt.Errorf("阅读背景容量不足以容纳原文依据，请提高 CHAT_CONTEXT_CHARACTERS 或减少记忆内容")
	}
	encoded, err = json.Marshal(data)
	if err != nil {
		return data, usage, fmt.Errorf("编码阅读背景失败：%w", err)
	}
	usage.InputCharacters = utf8.RuneCount(encoded) + utf8.RuneCountInString(chatInstruction)
	usage.SourceBlocks = len(data.Passages)
	if usage.InputCharacters > budget.limit {
		return data, usage, fmt.Errorf("阅读背景超过配置容量")
	}
	return data, usage, nil
}

func validateChatInput(input ChatInput) error {
	if err := domain.ValidateChatQuestion(input.Request.Question); err != nil {
		return err
	}
	if input.Article.ID != input.Request.ArticleID || input.Article.ContentHash != input.Request.ContentHash {
		return fmt.Errorf("提问对应的文章版本已经变化，请重新打开文章")
	}
	if len(input.Article.Blocks) == 0 || input.CharacterLimit < 4000 || input.MaxOutputTokens < 1 {
		return fmt.Errorf("阅读助手缺少正文或有效的容量配置")
	}
	if input.Analysis.ID != "" && (input.Analysis.ArticleID != input.Article.ID || input.Analysis.ContentHash != input.Article.ContentHash) {
		return fmt.Errorf("所选报告与当前文章版本不一致")
	}
	selection := input.Request.Selection
	if selection.BlockID != "" || selection.Quote != "" {
		index := slices.IndexFunc(input.Article.Blocks, func(block domain.Block) bool { return block.ID == selection.BlockID })
		if index < 0 || strings.TrimSpace(selection.Quote) == "" || utf8.RuneCountInString(selection.Quote) > 2000 || !strings.Contains(input.Article.Blocks[index].Text, selection.Quote) {
			return fmt.Errorf("选中文字需要是当前原文片段中连续的 1 至 2000 个字符")
		}
	}
	for _, turn := range input.History {
		if turn.ArticleID != input.Article.ID || turn.ContentHash != input.Article.ContentHash {
			return fmt.Errorf("历史问答与当前文章版本不一致")
		}
	}
	if len(input.Memories) > 12 {
		return fmt.Errorf("文章记忆数量超过十二条")
	}
	for _, memory := range input.Memories {
		if err := memory.Validate(); err != nil {
			return err
		}
		if memory.ArticleID != input.Article.ID || memory.ContentHash != input.Article.ContentHash || !slices.ContainsFunc(input.History, func(turn domain.ChatTurn) bool { return turn.ID == memory.SourceTurnID }) {
			return fmt.Errorf("文章记忆缺少当前版本的来源问答")
		}
	}
	return nil
}

func sourcePassage(article domain.Article, blockID, text string) domain.SourcePassage {
	return domain.SourcePassage{ArticleID: article.ID, ContentHash: article.ContentHash, Title: article.Title, SourceURL: article.SourceURL, BlockID: blockID, Text: text}
}

func addChatPassage(input ChatInput, index int, data *chatContextData, budget *chatBudget, used map[string]bool, ceiling int) error {
	block := input.Article.Blocks[index]
	if used[block.ID] {
		return nil
	}
	available := min(budget.limit, ceiling) - budget.used - 260
	maximum := min(4000, max(available/2, min(512, available)))
	if maximum < 128 && utf8.RuneCountInString(block.Text) > max(0, available) {
		return nil
	}
	if maximum < 1 {
		return nil
	}
	passage := sourcePassage(input.Article, block.ID, chatExcerpt(block.Text, input.Terms, maximum))
	added, err := budget.add(passage, ceiling)
	if err != nil {
		return err
	}
	if added {
		data.Passages = append(data.Passages, passage)
		used[block.ID] = true
	}
	return nil
}
