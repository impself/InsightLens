package model

import (
	"encoding/json/v2"
	"slices"
	"strings"
	"testing"

	"insightlens/internal/domain"
)

func TestNoveltySelectionUsesOnlyEligibleArticles(t *testing.T) {
	input := projectChatInput(t)
	passages := []domain.SourcePassage{}
	priors := []domain.NoveltyPrior{}
	for _, block := range input.Article.Blocks {
		passages = append(passages, domain.SourcePassage{ArticleID: block.ID, ContentHash: input.Article.ContentHash, BlockID: "document", Text: block.Text, Title: block.ID})
		if block.ID != "go.mod" && block.ID != "README.md" {
			priors = append(priors, domain.NoveltyPrior{TopicMaterial: domain.TopicMaterial{ArticleID: block.ID, Title: block.ID}, Basis: "明确标记已读完"})
		}
	}
	report, selected, err := PrepareTopicContext(domain.TopicReport{Kind: "novelty", ArticleID: "go.mod", Priors: priors, EligiblePriors: len(priors)}, passages, []string{"Go", "context"})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Priors) != 4 || len(report.Materials) != 5 || report.EligiblePriors != len(priors) {
		t.Fatal("新增价值对照数量或来源数量无效")
	}
	for _, source := range selected {
		if source.ArticleID == "README.md" || (source.ArticleID != "go.mod" && !slices.ContainsFunc(report.Priors, func(prior domain.NoveltyPrior) bool { return prior.ArticleID == source.ArticleID })) {
			t.Fatal("原文超出目标文章与已选对照资料范围")
		}
		original := slices.IndexFunc(passages, func(item domain.SourcePassage) bool {
			return item.ArticleID == source.ArticleID && item.BlockID == source.BlockID
		})
		if original < 0 || !strings.Contains(passages[original].Text, source.Text) {
			t.Fatal("提供给模型的文字应为连续原文")
		}
	}
	if _, _, err := PrepareTopicContext(domain.TopicReport{Kind: "novelty", ArticleID: "go.mod"}, passages, nil); err == nil {
		t.Fatal("没有对照资料时应停止分析")
	}
}

func TestNoveltyValidatesBothSidesOfCitations(t *testing.T) {
	input := projectChatInput(t)
	target, prior := input.Article.Blocks[0], input.Article.Blocks[1]
	passages := []domain.SourcePassage{
		{ArticleID: target.ID, BlockID: "document", Text: target.Text},
		{ArticleID: prior.ID, BlockID: "document", Text: prior.Text},
	}
	report := domain.TopicReport{Kind: "novelty", ArticleID: target.ID, Priors: []domain.NoveltyPrior{{TopicMaterial: domain.TopicMaterial{ArticleID: prior.ID}}}}
	targetReference := topicReference{ArticleID: target.ID, BlockID: "document", Quote: string([]rune(target.Text)[:40]), Note: "当前项目的依赖声明"}
	priorReference := topicReference{ArticleID: prior.ID, BlockID: "document", Quote: string([]rune(prior.Text)[:40]), Note: "当前项目的开发要求"}
	for _, scenario := range []struct {
		name   string
		kind   string
		target topicReference
		priors []topicReference
		valid  bool
	}{
		{"双方原文", "difference", targetReference, []topicReference{priorReference}, true},
		{"新增范围", "addition", targetReference, []topicReference{}, true},
		{"缺少对照引文", "overlap", targetReference, []topicReference{}, false},
		{"目标文章错误", "addition", priorReference, []topicReference{}, false},
		{"对照文章错误", "difference", targetReference, []topicReference{targetReference}, false},
		{"缺少原文", "addition", topicReference{ArticleID: target.ID, BlockID: "document", Quote: "引用文字需要来自对应文档", Note: "核对引文"}, []topicReference{}, false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			payload := noveltyResponse{Markdown: "核对当前项目文件中的引文", Findings: []noveltyResponseFinding{
				{scenario.kind, "项目文件引文核对", "判断范围限定于本次提供的项目文件", []topicReference{scenario.target}, scenario.priors},
			}}
			encoded, err := json.Marshal(payload)
			if err != nil {
				t.Fatal(err)
			}
			_, err = parseNovelty(string(encoded), report, passages)
			if (err == nil) != scenario.valid {
				t.Fatalf("引文校验结果与输入不符：%v", err)
			}
		})
	}
}
