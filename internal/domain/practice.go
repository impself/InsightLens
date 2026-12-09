package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type PracticeRun struct {
	ID          string `json:"id"`
	NoteID      string `json:"noteId"`
	NoteTitle   string `json:"noteTitle"`
	ArticleID   string `json:"articleId"`
	ContentHash string `json:"contentHash"`
	Title       string `json:"title"`
	Status      string `json:"status"`
	Environment string `json:"environment"`
	Steps       string `json:"steps"`
	Expected    string `json:"expected"`
	Actual      string `json:"actual"`
	Evidence    string `json:"evidence"`
	Conclusion  string `json:"conclusion"`
	Confirmed   bool   `json:"confirmed"`
	VerifiedAt  string `json:"verifiedAt"`
	Revision    int    `json:"revision"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

func (p PracticeRun) Validate() error {
	if p.NoteID == "" || strings.TrimSpace(p.Title) == "" || utf8.RuneCountInString(p.Title) > 100 || strings.ContainsRune(p.Title, 0) {
		return fmt.Errorf("验证记录需要关联实践任务，并填写一至一百个字符的标题")
	}
	if p.Status != "draft" && p.Status != "running" && p.Status != "verified" && p.Status != "failed" {
		return fmt.Errorf("验证状态需要选择草稿、进行中、验证通过或未通过")
	}
	for _, field := range []struct {
		name string
		text string
		max  int
	}{{"运行环境", p.Environment, 2000}, {"操作步骤", p.Steps, 8000}, {"预期结果", p.Expected, 4000}, {"实际结果", p.Actual, 8000}, {"验证证据", p.Evidence, 12000}, {"验证结论", p.Conclusion, 4000}} {
		if utf8.RuneCountInString(field.text) > field.max || strings.ContainsRune(field.text, 0) {
			return fmt.Errorf("%s最多 %d 个字符，不能包含空字符", field.name, field.max)
		}
		if p.Status == "verified" && strings.TrimSpace(field.text) == "" {
			return fmt.Errorf("确认验证通过前，请填写%s", field.name)
		}
	}
	if p.Status == "verified" && !p.Confirmed {
		return fmt.Errorf("请核对实际结果与证据，并明确确认验证通过")
	}
	if p.Status == "failed" && (strings.TrimSpace(p.Actual) == "" || strings.TrimSpace(p.Conclusion) == "") {
		return fmt.Errorf("未通过的验证需要记录实际结果与结论")
	}
	return nil
}
