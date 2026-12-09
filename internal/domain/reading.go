package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ReadingPreferences 只记录用户明确填写的目标与已有知识。
type ReadingPreferences struct {
	DisplayName string   `json:"displayName,omitempty"`
	Background  string   `json:"background,omitempty"`
	Interests   []string `json:"interests,omitempty"`
	Depth       string   `json:"depth,omitempty"`
	Project     string   `json:"project"`
	Goal        string   `json:"goal"`
	Focus       string   `json:"focus"`
	Knowledge   string   `json:"knowledge"`
}

func (p ReadingPreferences) Validate() error {
	for _, value := range []string{p.Project, p.Goal, p.Focus, p.Knowledge, p.Background} {
		if utf8.RuneCountInString(value) > 1500 || strings.ContainsRune(value, 0) {
			return fmt.Errorf("阅读设置的每个字段最多 1500 个字符，不能包含空字符")
		}
	}
	if utf8.RuneCountInString(p.DisplayName) > 60 || strings.ContainsRune(p.DisplayName, 0) {
		return fmt.Errorf("显示名称最多 60 个字符，不能包含空字符")
	}
	if p.Depth != "" && p.Depth != "beginner" && p.Depth != "practical" && p.Depth != "advanced" {
		return fmt.Errorf("讲解方式需要选择按需解释、从基础解释、关注实现或深入原理")
	}
	if err := ValidateReadingTags(p.Interests, 12); err != nil {
		return err
	}
	return nil
}

type ReadingFeedback struct {
	Value string `json:"value"`
	Note  string `json:"note"`
}

func (f ReadingFeedback) Validate() error {
	switch f.Value {
	case "", "useful", "not_useful", "misjudged", "mastered":
	default:
		return fmt.Errorf("请选择已有的阅读反馈选项")
	}
	if utf8.RuneCountInString(f.Note) > 1000 || strings.ContainsRune(f.Note, 0) {
		return fmt.Errorf("阅读反馈说明最多 1000 个字符，不能包含空字符")
	}
	return nil
}

type FeedbackExample struct {
	Title    string          `json:"title"`
	Feedback ReadingFeedback `json:"feedback"`
}

// ReadingContext 随报告保存，方便确认生成时使用了哪些阅读设置。
type ReadingContext struct {
	Preferences ReadingPreferences `json:"preferences"`
	Feedback    []FeedbackExample  `json:"feedback"`
}

type ReadingAssessment struct {
	Quality     string `json:"quality"`
	Relevance   string `json:"relevance"`
	Gain        string `json:"gain"`
	ReadingPath string `json:"readingPath"`
	Limitations string `json:"limitations"`
}

func (a ReadingAssessment) Validate() error {
	for _, value := range []string{a.Quality, a.Relevance, a.Gain, a.ReadingPath, a.Limitations} {
		if strings.TrimSpace(value) == "" || utf8.RuneCountInString(value) > 600 {
			return fmt.Errorf("阅读评价的每项说明需要包含 1 至 600 个字符")
		}
	}
	return nil
}

// SourcePassage 是从当前数据库读取的完整正文片段。
type SourcePassage struct {
	ArticleID   string `json:"articleId"`
	ContentHash string `json:"contentHash"`
	Title       string `json:"title"`
	SourceURL   string `json:"sourceUrl"`
	BlockID     string `json:"blockId"`
	Text        string `json:"text"`
}

type SourceReference struct {
	SourcePassage
	Quote string `json:"quote"`
	Note  string `json:"note"`
}

type SourceSearch struct {
	Passages []SourcePassage `json:"passages"`
	Total    int             `json:"total"`
}

type ResearchReport struct {
	ReadingContext ReadingContext    `json:"readingContext"`
	ID             string            `json:"id"`
	Kind           string            `json:"kind"`
	Question       string            `json:"question"`
	Markdown       string            `json:"markdown"`
	References     []SourceReference `json:"references"`
	Keywords       []string          `json:"keywords"`
	SourceCount    int               `json:"sourceCount"`
	TotalMatches   int               `json:"totalMatches"`
	ModelName      string            `json:"modelName"`
	CreatedAt      string            `json:"createdAt"`
}

type ResearchItem struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	Question  string `json:"question"`
	CreatedAt string `json:"createdAt"`
}
