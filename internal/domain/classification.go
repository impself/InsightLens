package domain

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// Category 是阅读馆提供的主题选项，ID 用于保存和筛选。
type Category struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Categories 为界面和模型提供同一组主题，调用方获得独立切片。
func Categories() []Category {
	return []Category{
		{ID: "ai", Label: "人工智能"},
		{ID: "development", Label: "软件开发"},
		{ID: "architecture", Label: "系统架构"},
		{ID: "data", Label: "数据与数据库"},
		{ID: "security", Label: "网络与安全"},
		{ID: "operations", Label: "开发与运维"},
		{ID: "industry", Label: "技术产品与行业"},
		{ID: "other", Label: "其他主题"},
	}
}

func ValidCategory(id string) bool {
	return slices.ContainsFunc(Categories(), func(category Category) bool { return category.ID == id })
}

// Classification 保存一个主要主题和帮助查找的关键词，空主题表示尚未分类。
type Classification struct {
	Category string   `json:"category"`
	Tags     []string `json:"tags"`
}

// Validate 检查模型分类；无效结果直接返回错误，保留已有分类。
func (c Classification) Validate() error {
	if !ValidCategory(c.Category) {
		return fmt.Errorf("文章分类必须使用已有主题选项")
	}
	if len(c.Tags) < 1 || len(c.Tags) > 5 {
		return fmt.Errorf("文章标签数量必须为 1 至 5 个")
	}
	seen := make(map[string]bool, len(c.Tags))
	for _, tag := range c.Tags {
		if tag == "" || strings.TrimSpace(tag) != tag || strings.HasPrefix(tag, "#") || utf8.RuneCountInString(tag) > 40 || strings.ContainsAny(tag, "\r\n\t") {
			return fmt.Errorf("文章标签需要是 1 至 40 个字符的单行关键词")
		}
		key := strings.ToLower(tag)
		if seen[key] {
			return fmt.Errorf("文章标签不能重复")
		}
		seen[key] = true
	}
	return nil
}
