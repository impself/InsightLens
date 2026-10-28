package model

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"testing"

	"insightlens/internal/domain"
)

func TestResearchReferencesKeepArticleIdentity(t *testing.T) {
	passages := []domain.SourcePassage{}
	references := []map[string]string{}
	for _, filename := range []string{"go.mod", "README.md"} {
		content, err := os.ReadFile(filepath.Join("..", "..", filename))
		if err != nil {
			t.Fatal(err)
		}
		passages = append(passages, domain.SourcePassage{ArticleID: filename, BlockID: "document", Title: filename, Text: string(content)})
		references = append(references, map[string]string{"articleId": filename, "blockId": "document", "quote": string(content), "note": "引用来源文件的完整原文"})
	}
	decode := func(items []map[string]string, kind string) error {
		t.Helper()
		encoded, err := json.Marshal(map[string]any{"markdown": "引用的项目文档原文分别保留来源编号。", "references": items})
		if err != nil {
			t.Fatal(err)
		}
		_, err = parseResearch(string(encoded), kind, passages, domain.ReadingContext{})
		return err
	}
	if err := decode(references, "compare"); err != nil {
		t.Fatal(err)
	}
	shortReference := map[string]string{"articleId": "go.mod", "blockId": "document", "quote": "module insightlens", "note": "引用模块声明"}
	if err := decode(append(references, shortReference), "compare"); err != nil {
		t.Fatalf("同一片段中的不同真实引文应当能够分别使用：%v", err)
	}
	if err := decode(references[:1], "compare"); err == nil {
		t.Fatal("比较结果需要覆盖全部文章")
	}
	if err := decode(append(references, references[0]), "research"); err == nil {
		t.Fatal("需要拒绝重复引用")
	}
	references[0]["articleId"] = "README.md"
	if err := decode(references[:1], "research"); err == nil {
		t.Fatal("相同片段编号不能使不同文章的引文混用")
	}
	references[0]["articleId"] = "missing-document"
	if err := decode(references[:1], "research"); err == nil {
		t.Fatal("引用需要属于实际提供的资料")
	}
}

func TestChatAllowsExplicitEmptyReferences(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(map[string]any{"markdown": string(content), "references": []any{}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parseResearch(string(encoded), "chat", nil, domain.ReadingContext{}); err != nil {
		t.Fatal(err)
	}
	if _, err := parseResearch(string(encoded), "research", nil, domain.ReadingContext{}); err == nil {
		t.Fatal("资料检索仍然需要有效原文依据")
	}
	if _, err := parseResearch(`{"markdown":"缺少引用字段"}`, "chat", nil, domain.ReadingContext{}); err == nil {
		t.Fatal("阅读助手不能省略引用数组")
	}
}
