package model

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"insightlens/internal/domain"
)

// 边界输入直接使用项目文档与源文件，不调用替代模型服务。
func projectChatInput(t *testing.T) ChatInput {
	t.Helper()
	filenames := []string{"go.mod", "AGENTS.md", "docs/development.md", "docs/verification.md", "internal/config/config.go", "internal/storage/storage.go", "internal/domain/types.go", "README.md"}
	article := domain.Article{ID: "project-files", Title: "InsightLens", SourceURL: "file:InsightLens"}
	for _, filename := range filenames {
		content, err := os.ReadFile(filepath.Join("..", "..", filename))
		if err != nil {
			t.Fatal(err)
		}
		article.Blocks = append(article.Blocks, domain.Block{ID: filename, Text: string(content)})
		article.Markdown += string(content)
	}
	hash := sha256.Sum256([]byte(article.Markdown))
	article.ContentHash = hex.EncodeToString(hash[:])
	input := ChatInput{Article: article, Request: domain.ChatRequest{ArticleID: article.ID, ContentHash: article.ContentHash, Question: "go.mod 中的依赖有哪些？"}, Terms: []string{"go.mod", "require"}, CharacterLimit: 12000, MaxOutputTokens: 16384}
	for _, block := range article.Blocks {
		input.History = append(input.History, domain.ChatTurn{ID: block.ID, ArticleID: article.ID, ContentHash: article.ContentHash, Question: block.ID, Markdown: block.Text})
	}
	return input
}

func TestChatContextRecallsEarlySourcesWithinBudget(t *testing.T) {
	input := projectChatInput(t)
	input.Request.Selection = domain.ChatSelection{BlockID: "go.mod", Quote: "module insightlens"}
	data, usage, err := buildChatContext(input)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(usage.RecalledTurnIDs, "go.mod") || !slices.ContainsFunc(data.History, func(turn chatContextTurn) bool { return turn.ID == "go.mod" }) {
		t.Fatal("超过六轮的相关记录没有进入上下文")
	}
	for _, id := range []string{"internal/domain/types.go", "README.md"} {
		if !slices.ContainsFunc(data.History, func(turn chatContextTurn) bool { return turn.ID == id }) {
			t.Fatalf("近期问答没有保留：%s", id)
		}
	}
	if len(data.History) > 6 || usage.TotalTurns != 8 || data.Selection != input.Request.Selection {
		t.Fatal("历史选择范围或选中文字无效")
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	actual := utf8.RuneCount(encoded) + utf8.RuneCountInString(chatInstruction)
	if usage.InputCharacters != actual || actual > input.CharacterLimit {
		t.Fatalf("上下文字符计量无效：%d / %d", actual, input.CharacterLimit)
	}
	for _, passage := range data.Passages {
		block := input.Article.Blocks[slices.IndexFunc(input.Article.Blocks, func(block domain.Block) bool { return block.ID == passage.BlockID })]
		if !strings.Contains(block.Text, passage.Text) {
			t.Fatal("上下文中出现了无法对应连续原文的片段")
		}
	}
}

func TestChatCorrectionSuppressesOldAnswerAndKeepsConfirmation(t *testing.T) {
	input := projectChatInput(t)
	memory := domain.ChatMemory{ID: "confirmed-correction", ArticleID: input.Article.ID, ContentHash: input.Article.ContentHash, SourceTurnID: "go.mod", Kind: "correction", Text: "请结合 go.mod 中声明的版本解释依赖。"}
	input.Memories = []domain.ChatMemory{memory}
	input.ReadingContext.Preferences.Goal = "理解现有依赖的用途"
	data, usage, err := buildChatContext(input)
	if err != nil {
		t.Fatal(err)
	}
	index := slices.IndexFunc(data.History, func(turn chatContextTurn) bool { return turn.ID == "go.mod" })
	if index < 0 || data.History[index].Answer != "" || !data.History[index].AnswerOmitted || !slices.Contains(data.History[index].UserCorrections, memory.Text) {
		t.Fatal("用户纠正没有替换对应的历史回答")
	}
	if !slices.Contains(usage.MemoryIDs, memory.ID) || len(data.Memories) != 1 || !reflect.DeepEqual(data.ReadingContext.Preferences, input.ReadingContext.Preferences) {
		t.Fatal("已确认记忆或当前阅读目标没有保留")
	}
	if input.History[0].Markdown == "" || input.ReadingContext.Preferences.Knowledge != "" {
		t.Fatal("上下文选择修改了原始问答或自动添加了已掌握知识")
	}
}

func TestChatRejectsForeignContextAndInvalidSelection(t *testing.T) {
	for _, field := range []string{"selection", "article", "history", "memory"} {
		t.Run(field, func(t *testing.T) {
			input := projectChatInput(t)
			switch field {
			case "selection":
				input.Request.Selection = domain.ChatSelection{BlockID: "go.mod", Quote: input.Article.Blocks[1].Text}
			case "article":
				input.Request.ContentHash = "another-version"
			case "history":
				input.History[0].ArticleID = "another-article"
			case "memory":
				input.Memories = []domain.ChatMemory{{ID: "foreign", ArticleID: "another-article", ContentHash: input.Article.ContentHash, SourceTurnID: input.History[0].ID, Kind: "note", Text: input.History[0].Question}}
			}
			if _, _, err := buildChatContext(input); err == nil {
				t.Fatal("需要拒绝无效原文或其他文章的资料")
			}
		})
	}
}

func TestChatCapacityRetainsOnlyContinuousExcerpts(t *testing.T) {
	input := projectChatInput(t)
	input.History = nil
	input.CharacterLimit = 5000
	data, usage, err := buildChatContext(input)
	if err != nil {
		t.Fatal(err)
	}
	if usage.InputCharacters > 5000 || len(data.Passages) == 0 || usage.SourceBlocks >= usage.TotalBlocks {
		t.Fatal("受限容量下需要保留相关原文并明确记录使用范围")
	}
	input.Request.Selection = domain.ChatSelection{BlockID: input.Article.Blocks[1].ID, Quote: string([]rune(input.Article.Blocks[1].Text)[:40])}
	selected, selectionUsage, err := buildChatContext(input)
	if err != nil || selectionUsage.InputCharacters > 5000 || !strings.Contains(selected.Passages[0].Text, input.Request.Selection.Quote) {
		t.Fatalf("受限容量下没有保留选中文字：%v", err)
	}
	input.Request.Question = input.Article.Blocks[1].Text
	input.ReadingContext.Preferences = domain.ReadingPreferences{Project: input.Article.Markdown}
	if _, _, err := buildChatContext(input); err == nil {
		t.Fatal("必要输入超过容量时需要报告错误")
	}
}

func TestChatExcerptPrefersDenseMultiTermCluster(t *testing.T) {
	prefix := "开头只提到一次任务。" + strings.Repeat("填充文字", 150)
	cluster := "核心段落同时讨论任务的并发控制、context.WithCancelCause 超时原因以及 SQLite 事务提交。"
	suffix := strings.Repeat("结尾文字", 100)
	full := prefix + cluster + suffix
	excerpt := chatExcerpt(full, []string{"任务", "context.withcancelcause", "sqlite", "事务"}, 200)
	if !strings.Contains(full, excerpt) {
		t.Fatal("摘录必须是原文的连续子串")
	}
	for _, keyword := range []string{"context.WithCancelCause", "SQLite", "事务"} {
		if !strings.Contains(excerpt, keyword) {
			t.Fatalf("摘录窗口未能定位于关键词高密度聚集区，缺少 %q：%s", keyword, excerpt)
		}
	}
}

func TestRankChatPassagesPropagatesHeadingToFollowingCodeBlock(t *testing.T) {
	input := ChatInput{
		Article: domain.Article{
			ID: "structured", ContentHash: "v1",
			Blocks: []domain.Block{
				{ID: "block_0001", Kind: "paragraph", Text: "背景介绍与杂项说明"},
				{ID: "block_0002", Kind: "heading", Text: "并发任务的取消机制"},
				{ID: "block_0003", Kind: "code", Text: "taskCtx, cancel := context.WithCancel(parent)\ndefer cancel()"},
			},
		},
		Terms: []string{"并发", "取消机制"},
	}
	ranked := rankChatPassages(input, nil)
	if len(ranked) != 3 || ranked[0].index != 1 || ranked[1].index != 2 || ranked[1].score <= 0 {
		t.Fatalf("章节标题下的代码块未获得结构上下文加权：%+v", ranked)
	}
}
