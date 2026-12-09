package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type Topic struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Goal        string `json:"goal"`
	Description string `json:"description"`
	Archived    bool   `json:"archived"`
	Revision    int    `json:"revision"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

func (t Topic) Validate() error {
	for _, field := range []struct {
		name     string
		text     string
		max      int
		required bool
	}{{"专题名称", t.Title, 80, true}, {"学习目标", t.Goal, 2000, true}, {"专题说明", t.Description, 4000, false}} {
		if utf8.RuneCountInString(field.text) > field.max || strings.ContainsRune(field.text, 0) || (field.required && strings.TrimSpace(field.text) == "") {
			return fmt.Errorf("%s需要填写有效文字，最多 %d 个字符", field.name, field.max)
		}
	}
	return nil
}

type TopicItem struct {
	Topic
	Articles  int `json:"articles"`
	Notes     int `json:"notes"`
	Questions int `json:"questions"`
	Actions   int `json:"actions"`
	Verified  int `json:"verified"`
}

type TopicWorkspace struct {
	TopicItem
	ArticleIDs []string `json:"articleIds"`
	NoteIDs    []string `json:"noteIds"`
}

type TopicNoteContext struct {
	ID        string `json:"id"`
	ArticleID string `json:"articleId"`
	Title     string `json:"title"`
	Markdown  string `json:"markdown"`
	Kind      string `json:"kind"`
	Completed bool   `json:"completed"`
	Revision  int    `json:"revision"`
}

type TopicMaterial struct {
	ArticleID   string `json:"articleId"`
	ContentHash string `json:"contentHash"`
	Title       string `json:"title"`
}

type NoveltyPrior struct {
	TopicMaterial
	Basis string `json:"basis"`
	Score int    `json:"-"`
}

type NoveltyFinding struct {
	Kind             string            `json:"kind"`
	Title            string            `json:"title"`
	Explanation      string            `json:"explanation"`
	TargetReferences []SourceReference `json:"targetReferences"`
	PriorReferences  []SourceReference `json:"priorReferences"`
}

type TopicReport struct {
	ID               string             `json:"id"`
	TopicID          string             `json:"topicId"`
	Kind             string             `json:"kind"`
	ArticleID        string             `json:"articleId"`
	Question         string             `json:"question"`
	Markdown         string             `json:"markdown"`
	References       []SourceReference  `json:"references"`
	Findings         []NoveltyFinding   `json:"findings"`
	Topic            Topic              `json:"topic"`
	ReadingContext   ReadingContext     `json:"readingContext"`
	Materials        []TopicMaterial    `json:"materials"`
	Notes            []TopicNoteContext `json:"notes"`
	Priors           []NoveltyPrior     `json:"priors"`
	EligiblePriors   int                `json:"eligiblePriors"`
	ContextReportIDs []string           `json:"contextReportIds"`
	SourceBlocks     int                `json:"sourceBlocks"`
	TotalBlocks      int                `json:"totalBlocks"`
	ModelName        string             `json:"modelName"`
	CreatedAt        string             `json:"createdAt"`
}

type TopicReportItem struct {
	ID        string `json:"id"`
	TopicID   string `json:"topicId"`
	Kind      string `json:"kind"`
	ArticleID string `json:"articleId"`
	Question  string `json:"question"`
	CreatedAt string `json:"createdAt"`
}

func ValidateTopicIDs(ids []string) error {
	if len(ids) > 2000 {
		return fmt.Errorf("单个专题最多关联两千条记录")
	}
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if id == "" || strings.TrimSpace(id) != id || len(id) > 128 || seen[id] {
			return fmt.Errorf("专题关联编号无效或重复")
		}
		seen[id] = true
	}
	return nil
}
