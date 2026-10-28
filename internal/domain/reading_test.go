package domain

import (
	"strings"
	"testing"
)

func TestReadingInputBoundaries(t *testing.T) {
	for _, preferences := range []ReadingPreferences{{}, {Project: "InsightLens", Goal: "理解任务取消", Focus: "实现步骤和验证"}} {
		if err := preferences.Validate(); err != nil {
			t.Fatal(err)
		}
	}
	for _, preferences := range []ReadingPreferences{{Goal: strings.Repeat("中", 1501)}, {Knowledge: "Go\x00"}} {
		if err := preferences.Validate(); err == nil {
			t.Fatal("需要拒绝超长或包含空字符的阅读设置")
		}
	}
	for _, value := range []string{"", "useful", "not_useful", "misjudged", "mastered"} {
		if err := (ReadingFeedback{Value: value, Note: "希望理解实现条件"}).Validate(); err != nil {
			t.Fatal(err)
		}
	}
	for _, feedback := range []ReadingFeedback{{Value: "unknown"}, {Note: strings.Repeat("中", 1001)}, {Note: "\x00"}} {
		if err := feedback.Validate(); err == nil {
			t.Fatal("需要拒绝无效阅读反馈")
		}
	}
	if err := (ReadingAssessment{}).Validate(); err == nil {
		t.Fatal("需要拒绝没有具体说明的阅读评价")
	}
}
