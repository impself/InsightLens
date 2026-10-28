package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ChatTurn 保存一轮已完成的文章问答及生成时的阅读背景。
type ChatTurn struct {
	ID             string            `json:"id"`
	ArticleID      string            `json:"articleId"`
	ContentHash    string            `json:"contentHash"`
	AnalysisID     string            `json:"analysisId"`
	ContextTurnIDs []string          `json:"contextTurnIds"`
	Question       string            `json:"question"`
	Markdown       string            `json:"markdown"`
	References     []SourceReference `json:"references"`
	ReadingContext ReadingContext    `json:"readingContext"`
	ModelName      string            `json:"modelName"`
	CreatedAt      string            `json:"createdAt"`
}

func ValidateChatQuestion(question string) error {
	if strings.TrimSpace(question) == "" || utf8.RuneCountInString(question) > 2000 || strings.ContainsRune(question, 0) {
		return fmt.Errorf("阅读问题需要包含 1 至 2000 个字符，不能包含空字符")
	}
	return nil
}
