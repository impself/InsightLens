package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type NoteSource struct {
	Selection     ChatSelection `json:"selection,omitzero"`
	TurnID        string        `json:"turnId,omitempty"`
	Question      string        `json:"question,omitempty"`
	Answer        string        `json:"answer,omitempty"`
	AnswerExcerpt bool          `json:"answerExcerpt,omitzero"`
}

// ReadingNote 的正文由用户保存，来源快照由服务器核对后填写。
type ReadingNote struct {
	ID           string     `json:"id"`
	ArticleID    string     `json:"articleId"`
	ContentHash  string     `json:"contentHash"`
	ArticleTitle string     `json:"articleTitle"`
	SourceURL    string     `json:"sourceUrl"`
	Title        string     `json:"title"`
	Markdown     string     `json:"markdown"`
	Tags         []string   `json:"tags"`
	Kind         string     `json:"kind"`
	Completed    bool       `json:"completed"`
	Pinned       bool       `json:"pinned"`
	Source       NoteSource `json:"source,omitzero"`
	Revision     int        `json:"revision"`
	CreatedAt    string     `json:"createdAt"`
	UpdatedAt    string     `json:"updatedAt"`
}

func (n ReadingNote) Validate() error {
	if n.ArticleID == "" || n.ContentHash == "" {
		return fmt.Errorf("阅读笔记需要关联文章内容版本")
	}
	if strings.TrimSpace(n.Title) == "" || utf8.RuneCountInString(n.Title) > 100 || strings.ContainsRune(n.Title, 0) {
		return fmt.Errorf("笔记标题需要包含 1 至 100 个字符，不能包含空字符")
	}
	if strings.TrimSpace(n.Markdown) == "" || utf8.RuneCountInString(n.Markdown) > 20000 || strings.ContainsRune(n.Markdown, 0) {
		return fmt.Errorf("笔记正文需要包含 1 至 20000 个字符，不能包含空字符")
	}
	if n.Kind != "note" && n.Kind != "question" && n.Kind != "action" {
		return fmt.Errorf("笔记类型需要选择心得、疑问或实践任务")
	}
	if n.Kind == "note" && n.Completed {
		return fmt.Errorf("只有疑问和实践任务可以标记完成")
	}
	return ValidateReadingTags(n.Tags, 8)
}

func ValidateReadingTags(tags []string, maximum int) error {
	if len(tags) > maximum {
		return fmt.Errorf("标签最多 %d 个", maximum)
	}
	seen := make(map[string]bool)
	for _, tag := range tags {
		key := strings.ToLower(tag)
		if strings.TrimSpace(tag) != tag || tag == "" || utf8.RuneCountInString(tag) > 40 || strings.ContainsAny(tag, "\x00\n\r") || seen[key] {
			return fmt.Errorf("每个标签需要包含 1 至 40 个字符，不能重复或包含换行和首尾空白")
		}
		seen[key] = true
	}
	return nil
}

type NoteQuery struct {
	TopicID    string `json:"topicId,omitempty"`
	Query      string `json:"query"`
	ArticleID  string `json:"articleId"`
	Kind       string `json:"kind"`
	Status     string `json:"status"`
	Tag        string `json:"tag"`
	PinnedOnly bool   `json:"pinnedOnly"`
	Offset     int    `json:"offset"`
}

func (q NoteQuery) Validate() error {
	if utf8.RuneCountInString(q.Query) > 200 || strings.ContainsRune(q.Query, 0) || utf8.RuneCountInString(q.Tag) > 40 || q.Offset < 0 || q.Offset > 1000000 {
		return fmt.Errorf("笔记查询条件超过允许范围")
	}
	if q.Kind != "" && q.Kind != "note" && q.Kind != "question" && q.Kind != "action" {
		return fmt.Errorf("笔记类型查询无效")
	}
	if q.Status != "" && q.Status != "open" && q.Status != "done" {
		return fmt.Errorf("笔记完成状态查询无效")
	}
	return nil
}

type NoteTag struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type NotePage struct {
	Items   []ReadingNote `json:"items"`
	Total   int           `json:"total"`
	HasMore bool          `json:"hasMore"`
}

type ReadingState struct {
	ArticleID string `json:"articleId"`
	Status    string `json:"status"`
	UpdatedAt string `json:"updatedAt"`
}

func ValidateReadingStatus(status string) error {
	if status != "unread" && status != "reading" && status != "read" && status != "revisit" {
		return fmt.Errorf("阅读状态需要选择未开始、阅读中、已读完或待回顾")
	}
	return nil
}
