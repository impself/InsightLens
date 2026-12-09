package library

import (
	"fmt"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/go-ego/gse"
)

type searchTokenizer struct {
	mutex     sync.Mutex
	segmenter gse.Segmenter
}

// 词典随程序嵌入且只初始化一次；互斥锁保护多个模型任务同时使用分词器。
var loadSearchTokenizer = sync.OnceValues(func() (*searchTokenizer, error) {
	tokenizer := &searchTokenizer{}
	if err := tokenizer.segmenter.LoadDictEmbed("zh_s"); err != nil {
		return nil, fmt.Errorf("加载正文检索词典失败：%w", err)
	}
	if err := tokenizer.segmenter.LoadStopEmbed(); err != nil {
		return nil, fmt.Errorf("加载检索停用词失败：%w", err)
	}
	return tokenizer, nil
})

func expandSearchTerms(terms []string) ([]string, error) {
	tokenizer, err := loadSearchTokenizer()
	if err != nil {
		return nil, err
	}
	tokenizer.mutex.Lock()
	defer tokenizer.mutex.Unlock()
	seen := make(map[string]bool)
	result := []string{}
	add := func(term string) {
		term = strings.ToLower(strings.TrimSpace(term))
		if !seen[term] && term != "" && len(result) < 64 {
			seen[term] = true
			result = append(result, term)
		}
	}
	for _, term := range terms {
		trimmed := strings.TrimSpace(term)
		if count := utf8.RuneCountInString(trimmed); count >= 2 && count <= 40 && !strings.ContainsAny(trimmed, "\r\n\t，。？！；：、,!?;:") {
			add(trimmed)
		}
		for _, identifier := range extractTechnicalIdentifiers(trimmed) {
			add(identifier)
		}
	}
	for _, term := range terms {
		for _, token := range tokenizer.segmenter.CutSearch(term, true) {
			if utf8.RuneCountInString(token) >= 2 && strings.IndexFunc(token, unicode.IsLetter) >= 0 && !tokenizer.segmenter.IsStop(token) {
				add(token)
			}
		}
	}
	return result, nil
}

// extractTechnicalIdentifiers 从自然语言句子中提取带连接符的技术标识符（如 go.mod、context.WithCancel、MAX_IMAGES），
// 避免中文分词按标点切碎完整的代码符号、配置名与文件名。
func extractTechnicalIdentifiers(text string) []string {
	isIdentBody := func(r rune) bool {
		return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || strings.ContainsRune("._-/+#", r)
	}
	isAlphaNum := func(r rune) bool {
		return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
	}
	var identifiers []string
	var current strings.Builder
	flush := func() {
		token := strings.TrimFunc(current.String(), func(r rune) bool { return !isAlphaNum(r) && r != '+' && r != '#' })
		current.Reset()
		if len(token) >= 2 && len(token) <= 40 && strings.IndexFunc(token, unicode.IsLetter) >= 0 {
			identifiers = append(identifiers, token)
		}
	}
	for _, r := range text {
		if isIdentBody(r) {
			current.WriteRune(r)
		} else if current.Len() > 0 {
			flush()
		}
	}
	if current.Len() > 0 {
		flush()
	}
	return identifiers
}
