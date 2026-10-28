package library

import (
	"slices"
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
