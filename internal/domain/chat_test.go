package domain

import (
	"strings"
	"testing"
)

func TestChatQuestionBoundary(t *testing.T) {
	for _, question := range []string{"gRPC 在本文中起什么作用？", strings.Repeat("中", 2000)} {
		if err := ValidateChatQuestion(question); err != nil {
			t.Fatal(err)
		}
	}
	for _, question := range []string{"", " \n ", strings.Repeat("中", 2001), "问题\x00"} {
		if err := ValidateChatQuestion(question); err == nil {
			t.Fatal("需要拒绝空白、超长或包含空字符的阅读问题")
		}
	}
}
