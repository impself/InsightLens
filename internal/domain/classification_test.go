package domain

import "testing"

func TestClassificationValidation(t *testing.T) {
	valid := Classification{Category: "development", Tags: []string{"Go", "SQLite"}}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, classification := range []Classification{
		{},
		{Category: "unknown", Tags: valid.Tags},
		{Category: valid.Category},
		{Category: valid.Category, Tags: []string{"Go", "go"}},
		{Category: valid.Category, Tags: []string{" Go"}},
		{Category: valid.Category, Tags: []string{"#Go"}},
		{Category: valid.Category, Tags: []string{"Go\nSQLite"}},
		{Category: valid.Category, Tags: []string{"Go", "SQLite", "React", "TypeScript", "MyGo", "Bun"}},
	} {
		if err := classification.Validate(); err == nil {
			t.Errorf("必须拒绝无效分类：%+v", classification)
		}
	}
	seen := make(map[string]bool)
	for _, category := range Categories() {
		if seen[category.ID] || category.Label == "" || !ValidCategory(category.ID) {
			t.Fatalf("分类选项无效：%+v", category)
		}
		seen[category.ID] = true
	}
}
