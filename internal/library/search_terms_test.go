package library

import (
	"slices"
	"strings"
	"testing"
)

func TestCompoundTermsRetainTechnicalWords(t *testing.T) {
	// 来自真实问题检索响应的复合关键词。
	terms := []string{"多Agent协作", "多智能体系统", "Agent任务分工", "任务分配", "Agent验证方法", "智能体验证"}
	expanded, err := expandSearchTerms(terms)
	if err != nil {
		t.Fatal(err)
	}
	for _, term := range []string{"agent", "验证", "分工"} {
		if !slices.Contains(expanded, term) {
			t.Fatalf("复合关键词没有保留可检索词语 %q：%v", term, expanded)
		}
	}
}

func TestExpandSearchTermsExtractsTechnicalIdentifiersAndSkipsLongSentences(t *testing.T) {
	longQuestion := "请问在 go.mod 和 internal/model/client.go 中，context.WithCancelCause 与 MAX_CONCURRENT_ANALYSES 是如何配合控制并发的？"
	longQuote := strings.Repeat("这是一段超过四十个字符的原文摘录，不应当作为整句关键词直接占用检索槽位。", 2)
	expanded, err := expandSearchTerms([]string{longQuestion, longQuote})
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"go.mod", "internal/model/client.go", "context.withcancelcause", "max_concurrent_analyses", "并发"} {
		if !slices.Contains(expanded, expected) {
			t.Fatalf("未能从长问题中保留完整技术标识符 %q：%v", expected, expanded)
		}
	}
	if slices.Contains(expanded, strings.ToLower(longQuestion)) || slices.Contains(expanded, strings.ToLower(longQuote)) {
		t.Fatalf("长疑问句或大段引文不应作为单个关键词占用槽位：%v", expanded)
	}
}
