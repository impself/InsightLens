package model

import (
	"cmp"
	"fmt"
	"slices"
	"unicode/utf8"

	"insightlens/internal/domain"
)

// PrepareTopicContext 仅从服务器提供的专题成员中选择连续原文。
func PrepareTopicContext(report domain.TopicReport, passages []domain.SourcePassage, terms []string) (domain.TopicReport, []domain.SourcePassage, error) {
	report.TotalBlocks = len(passages)
	selected := []domain.SourcePassage{}
	if report.Kind == "novelty" {
		if len(report.Priors) == 0 {
			return report, nil, fmt.Errorf("专题内需要至少一篇已读完或有明确掌握记录的其他文章用于对照")
		}
		for index := range report.Priors {
			prior := &report.Priors[index]
			prior.Score = chatScore(prior.Title, terms) * 4
			for _, passage := range passages {
				if passage.ArticleID == prior.ArticleID {
					prior.Score += chatScore(passage.Text, terms)
				}
			}
		}
		slices.SortStableFunc(report.Priors, func(a, b domain.NoveltyPrior) int { return cmp.Compare(b.Score, a.Score) })
		report.Priors = report.Priors[:min(4, len(report.Priors))]
		targetPassages := []domain.SourcePassage{}
		targetCharacters := 0
		for _, passage := range passages {
			if passage.ArticleID == report.ArticleID {
				targetPassages = append(targetPassages, passage)
				targetCharacters += utf8.RuneCountInString(passage.Text)
			}
		}
		if len(targetPassages) == 0 {
			return report, nil, fmt.Errorf("目标文章缺少可分析的正文")
		}
		if targetCharacters > 60000 {
			targetPassages = selectTopicPassages(targetPassages, terms, len(targetPassages), 2400, 60000)
		}
		selected = append(selected, targetPassages...)
		for _, prior := range report.Priors {
			candidates := []domain.SourcePassage{}
			for _, passage := range passages {
				if passage.ArticleID == prior.ArticleID {
					candidates = append(candidates, passage)
				}
			}
			selected = append(selected, selectTopicPassages(candidates, terms, 4, 1800, 7200)...)
		}
	} else {
		selected = selectTopicPassages(passages, terms, 24, 1600, 24000)
	}
	if len(selected) == 0 {
		return report, nil, fmt.Errorf("专题内缺少可使用的文章正文，请添加文章")
	}
	report.SourceBlocks = len(selected)
	report.Materials = []domain.TopicMaterial{}
	seen := make(map[string]bool)
	for _, passage := range selected {
		if !seen[passage.ArticleID] {
			report.Materials = append(report.Materials, domain.TopicMaterial{ArticleID: passage.ArticleID, ContentHash: passage.ContentHash, Title: passage.Title})
			seen[passage.ArticleID] = true
		}
	}
	return report, selected, nil
}

func selectTopicPassages(passages []domain.SourcePassage, terms []string, maximum, excerpt, characters int) []domain.SourcePassage {
	type scoredPassage struct {
		passage domain.SourcePassage
		score   int
	}
	candidates := make([]scoredPassage, len(passages))
	for index, passage := range passages {
		candidates[index] = scoredPassage{
			passage: passage,
			score:   chatScore(passage.Text, terms)*4 + chatScore(passage.Title, terms),
		}
	}
	slices.SortStableFunc(candidates, func(a, b scoredPassage) int {
		return cmp.Compare(b.score, a.score)
	})
	selected := []domain.SourcePassage{}
	perArticle := make(map[string]int)
	for _, candidate := range candidates {
		if len(selected) >= maximum || characters < 200 {
			break
		}
		passage := candidate.passage
		if perArticle[passage.ArticleID] >= 6 {
			continue
		}
		passage.Text = chatExcerpt(passage.Text, terms, min(excerpt, characters))
		characters -= utf8.RuneCountInString(passage.Text)
		selected = append(selected, passage)
		perArticle[passage.ArticleID]++
	}
	return selected
}
