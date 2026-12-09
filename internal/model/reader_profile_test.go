package model

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"testing"

	"insightlens/internal/domain"
)

func TestReaderInsightSourcesMustExistInInput(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	profile := domain.ReaderProfile{Topics: []domain.ProfileTopic{{Category: "development", Articles: 1}}, Tags: []domain.ProfileTag{{Name: "go.mod", Articles: 1}}, RecentNotes: []domain.ProfileNote{{ID: "go.mod", Title: "go.mod"}}, Feedback: []domain.ProfileFeedback{{ArticleID: "go.mod", ArticleTitle: "go.mod"}}}
	for _, source := range []struct{ kind, id string }{{"topic", "development"}, {"tag", "go.mod"}, {"note", "go.mod"}, {"feedback", "go.mod"}} {
		t.Run(source.kind, func(t *testing.T) {
			result := struct {
				Markdown  string                   `json:"markdown"`
				Interests []domain.ProfileInterest `json:"interests"`
			}{string(content), []domain.ProfileInterest{{Name: "Go", Reason: "阅读项目依赖声明", SourceKind: source.kind, SourceID: source.id}}}
			encoded, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := parseReaderInsight(string(encoded), profile); err != nil {
				t.Fatal(err)
			}
			result.Interests[0].SourceID = "unknown-source"
			encoded, err = json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := parseReaderInsight(string(encoded), profile); err == nil {
				t.Fatal("需要拒绝输入记录中不存在的兴趣来源")
			}
		})
	}
}
