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

//go:embed prompts/reader-profile.md
var profileInstruction string

func (c *Client) ReaderInsight(ctx context.Context, profile domain.ReaderProfile, onReasoning func(string)) (domain.ReaderInsight, error) {
	encoded, err := json.Marshal(profile)
	if err != nil {
		return domain.ReaderInsight{}, fmt.Errorf("编码个人阅读资料失败：%w", err)
	}
	if utf8.RuneCount(encoded)+utf8.RuneCountInString(profileInstruction) > 24000 {
		return domain.ReaderInsight{}, fmt.Errorf("个人阅读资料超过 24000 个字符，请缩短画像说明或阅读反馈")
	}
	content, err := c.completeJSON(ctx, profileInstruction, profile, onReasoning)
	if err != nil {
		return domain.ReaderInsight{}, err
	}
	return parseReaderInsight(content, profile)
}

func parseReaderInsight(content string, profile domain.ReaderProfile) (domain.ReaderInsight, error) {
	var result struct {
		Markdown  string                   `json:"markdown"`
		Interests []domain.ProfileInterest `json:"interests"`
	}
	if err := json.Unmarshal([]byte(content), &result, json.RejectUnknownMembers(true)); err != nil {
		return domain.ReaderInsight{}, fmt.Errorf("画像分析没有返回规定的 JSON 结构")
	}
	if strings.TrimSpace(result.Markdown) == "" || utf8.RuneCountInString(result.Markdown) > 6000 || result.Interests == nil || len(result.Interests) > 8 {
		return domain.ReaderInsight{}, fmt.Errorf("画像分析缺少正文或兴趣建议范围无效")
	}
	names := []string{}
	for _, interest := range result.Interests {
		names = append(names, interest.Name)
		if strings.TrimSpace(interest.Reason) == "" || utf8.RuneCountInString(interest.Reason) > 300 || !profileInterestSourceExists(profile, interest) {
			return domain.ReaderInsight{}, fmt.Errorf("兴趣建议缺少真实的记录来源或说明")
		}
	}
	if err := domain.ValidateReadingTags(names, 8); err != nil {
		return domain.ReaderInsight{}, err
	}
	return domain.ReaderInsight{Markdown: result.Markdown, Interests: result.Interests, Profile: profile}, nil
}

func profileInterestSourceExists(profile domain.ReaderProfile, interest domain.ProfileInterest) bool {
	switch interest.SourceKind {
	case "topic":
		return interest.SourceID != "" && slices.ContainsFunc(profile.Topics, func(topic domain.ProfileTopic) bool { return topic.Category == interest.SourceID })
	case "tag":
		return slices.ContainsFunc(profile.Tags, func(tag domain.ProfileTag) bool { return tag.Name == interest.SourceID })
	case "note":
		return slices.ContainsFunc(profile.RecentNotes, func(note domain.ProfileNote) bool { return note.ID == interest.SourceID })
	case "feedback":
		return slices.ContainsFunc(profile.Feedback, func(feedback domain.ProfileFeedback) bool { return feedback.ArticleID == interest.SourceID })
	default:
		return false
	}
}
