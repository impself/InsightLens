package model

import (
	"cmp"
	"slices"
	"strings"
	"unicode/utf8"

	"insightlens/internal/domain"
)

type chatCandidate struct {
	index int
	score int
}

func chatScore(text string, terms []string) int {
	text = strings.ToLower(text)
	score := 0
	for _, term := range terms {
		if term != "" && strings.Contains(text, strings.ToLower(term)) {
			score += min(utf8.RuneCountInString(term), 12)
		}
	}
	return score
}

// 长片段只提供围绕高密度命中词的连续文字，保留原始字符用于引用校验。
func chatExcerpt(text string, terms []string, maximum int) string {
	if utf8.RuneCountInString(text) <= maximum {
		return text
	}
	runes := []rune(text)
	lower := strings.ToLower(text)
	type termMatch struct {
		termIndex int
		start     int
		end       int
		weight    int
	}
	matches := []termMatch{}
	for termIndex, rawTerm := range terms {
		term := strings.ToLower(rawTerm)
		if term == "" {
			continue
		}
		termRunes := utf8.RuneCountInString(term)
		weight := min(termRunes, 12)
		offset := 0
		for count := 0; count < 8; count++ {
			pos := strings.Index(lower[offset:], term)
			if pos < 0 {
				break
			}
			byteStart := offset + pos
			startRune := utf8.RuneCountInString(lower[:byteStart])
			matches = append(matches, termMatch{
				termIndex: termIndex,
				start:     startRune,
				end:       startRune + termRunes,
				weight:    weight,
			})
			offset = byteStart + len(term)
		}
	}
	if len(matches) == 0 {
		return string(runes[:maximum])
	}
	bestStart := 0
	bestScore := -1
	for _, anchor := range matches {
		slack := max(0, maximum-(anchor.end-anchor.start))
		start := min(max(0, anchor.start-slack/3), len(runes)-maximum)
		end := start + maximum
		score := 0
		var seen uint64
		for _, m := range matches {
			if m.start >= start && m.end <= end {
				bit := uint64(1) << min(m.termIndex, 63)
				if seen&bit == 0 {
					seen |= bit
					score += m.weight * 4
				} else {
					score += m.weight
				}
			}
		}
		if score > bestScore {
			bestScore = score
			bestStart = start
		}
	}
	return string(runes[bestStart : bestStart+maximum])
}

func selectChatHistory(input ChatInput, data *chatContextData, usage *domain.ChatContextUsage, budget *chatBudget) error {
	start := max(0, len(input.History)-2)
	candidates := []chatCandidate{}
	for index, turn := range input.History[:start] {
		previous := chatHistoryTurn(input, index)
		score := chatScore(turn.Question, input.Terms)*4 + chatScore(previous.Answer+strings.Join(previous.UserCorrections, " "), input.Terms)
		if score > 0 {
			candidates = append(candidates, chatCandidate{index, score})
		}
	}
	slices.SortStableFunc(candidates, func(a, b chatCandidate) int { return cmp.Compare(b.score, a.score) })
	indices := []int{}
	for index := start; index < len(input.History); index++ {
		indices = append(indices, index)
	}
	for _, candidate := range candidates[:min(4, len(candidates))] {
		indices = append(indices, candidate.index)
	}
	ceiling := min(budget.limit-2000, budget.used+6500)
	recentCeiling := min(ceiling, budget.used+3200)
	for _, index := range indices {
		turn := input.History[index]
		previous := chatHistoryTurn(input, index)
		turnCeiling := ceiling
		if index >= start {
			turnCeiling = recentCeiling
		}
		added, err := budget.add(previous, turnCeiling)
		if err != nil {
			return err
		}
		if !added {
			previous.Answer, previous.AnswerOmitted = "", true
			previous.AnswerExcerpt = false
			added, err = budget.add(previous, turnCeiling)
			if err != nil {
				return err
			}
		}
		if added {
			data.History = append(data.History, previous)
			if index < start {
				usage.RecalledTurnIDs = append(usage.RecalledTurnIDs, turn.ID)
			}
		}
	}
	// 所选记录按原有顺序提供，保留追问的先后关系。
	positions := make(map[string]int, len(input.History))
	for index, turn := range input.History {
		positions[turn.ID] = index
	}
	slices.SortFunc(data.History, func(a, b chatContextTurn) int { return cmp.Compare(positions[a.ID], positions[b.ID]) })
	return nil
}

func chatHistoryTurn(input ChatInput, index int) chatContextTurn {
	turn := input.History[index]
	previous := chatContextTurn{ID: turn.ID, Question: turn.Question, Answer: turn.Markdown, UserCorrections: []string{}}
	for _, memory := range input.Memories {
		if memory.Kind == "correction" && memory.SourceTurnID == turn.ID {
			previous.UserCorrections = append(previous.UserCorrections, memory.Text)
			previous.Answer, previous.AnswerOmitted = "", true
		}
	}
	if utf8.RuneCountInString(previous.Answer) > 1400 {
		previous.Answer = chatExcerpt(previous.Answer, input.Terms, 1400)
		previous.AnswerExcerpt = true
	}
	return previous
}

func rankChatPassages(input ChatInput, history []chatContextTurn) []chatCandidate {
	referenced := make(map[string]bool)
	for _, turn := range input.History {
		if slices.ContainsFunc(history, func(previous chatContextTurn) bool { return previous.ID == turn.ID }) {
			for _, reference := range turn.References {
				referenced[reference.BlockID] = true
			}
		}
	}
	blocks := input.Article.Blocks
	directScores := make([]int, len(blocks))
	for index, block := range blocks {
		directScores[index] = chatScore(block.Text, input.Terms)*4 + chatScore(block.Text, input.FollowTerms)
	}
	candidates := make([]chatCandidate, 0, len(blocks))
	selectionIndex := slices.IndexFunc(blocks, func(block domain.Block) bool { return block.ID == input.Request.Selection.BlockID })
	sectionBoost := 0
	sectionRemaining := 0
	for index, block := range blocks {
		if block.Kind == "heading" {
			sectionBoost = directScores[index] / 2
			sectionRemaining = 3
		}
		score := directScores[index]
		if block.Kind != "heading" && sectionRemaining > 0 && sectionBoost > 0 {
			score += sectionBoost
			sectionRemaining--
		}
		if (block.Kind == "code" || block.Kind == "table") && index > 0 && directScores[index-1] > 0 {
			score += directScores[index-1] / 2
		}
		if index+1 < len(blocks) && (blocks[index+1].Kind == "code" || blocks[index+1].Kind == "table") && directScores[index+1] > 0 {
			score += directScores[index+1] / 2
		}
		if referenced[block.ID] {
			score += 12
		}
		if selectionIndex >= 0 && index >= selectionIndex-1 && index <= selectionIndex+1 {
			score += 96
		}
		candidates = append(candidates, chatCandidate{index, score})
	}
	slices.SortStableFunc(candidates, func(a, b chatCandidate) int { return cmp.Compare(b.score, a.score) })
	return candidates
}
