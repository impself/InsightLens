// Package config 读取 .env 与环境变量并校验，产出运行配置。
// 同名环境变量优先于 .env；数值项有默认值和上限，范围外直接报错而不是悄悄截断。
package config

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config 是一次完整校验后的运行配置。
// 每次操作重新 Load；数据目录和并发上限在启动时读取，变更需要重启。
type Config struct {
	BaseURL               string
	APIKey                string
	ModelName             string
	DataDir               string
	RequestTimeout        time.Duration
	MaxArticleCharacters  int
	MaxImages             int
	MaxImageBytes         int
	MaxTotalImageBytes    int
	MaxConcurrentImports  int
	MaxConcurrentAnalyses int
	ChatContextCharacters int
	ChatMaxOutputTokens   int
}

// Load 从 envPath 读取 .env（允许文件不存在），合并环境变量并校验全部配置。
// DataDir 留空时落到系统用户配置目录下的 InsightLens 子目录，并统一转为绝对路径。
func Load(envPath string) (Config, error) {
	values := map[string]string{}
	if _, err := os.Stat(envPath); err == nil {
		var readErr error
		values, readErr = godotenv.Read(envPath)
		if readErr != nil {
			return Config{}, fmt.Errorf("读取环境配置失败：%w", readErr)
		}
	} else if !os.IsNotExist(err) {
		return Config{}, fmt.Errorf("检查环境配置失败：%w", err)
	}
	// 同名环境变量优先于 .env，取值统一去掉首尾空白
	value := func(name string) string {
		if result, ok := os.LookupEnv(name); ok {
			return strings.TrimSpace(result)
		}
		return strings.TrimSpace(values[name])
	}
	result := Config{
		BaseURL:   strings.TrimRight(value("BASE_URL"), "/"),
		APIKey:    value("API_KEY"),
		ModelName: value("MODEL_NAME"),
		DataDir:   value("DATA_DIR"),
	}
	// 只接受干净的 http(s) 基础地址：拒绝凭据、查询参数和片段，避免拼进最终模型请求
	if result.BaseURL != "" {
		parsed, err := url.Parse(result.BaseURL)
		if err != nil || parsed.Hostname() == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
			return Config{}, fmt.Errorf("BASE_URL 必须是有效的 HTTP 或 HTTPS API 基础地址")
		}
	}
	if result.DataDir == "" {
		userDir, err := os.UserConfigDir()
		if err != nil {
			return Config{}, fmt.Errorf("获取用户数据目录失败：%w", err)
		}
		result.DataDir = filepath.Join(userDir, "InsightLens")
	}
	absoluteDir, err := filepath.Abs(result.DataDir)
	if err != nil {
		return Config{}, fmt.Errorf("确定用户数据目录失败：%w", err)
	}
	result.DataDir = absoluteDir
	// 数值限制：默认值兜底、上限封顶，超出范围报错
	settings := []struct {
		name       string
		defaultVal int
		maximum    int
		target     *int
	}{
		{"MAX_ARTICLE_CHARACTERS", 80000, 500000, &result.MaxArticleCharacters},
		{"MAX_IMAGES", 20, 100, &result.MaxImages},
		{"MAX_IMAGE_BYTES", 5 * 1024 * 1024, 20 * 1024 * 1024, &result.MaxImageBytes},
		{"MAX_TOTAL_IMAGE_BYTES", 25 * 1024 * 1024, 100 * 1024 * 1024, &result.MaxTotalImageBytes},
		{"MAX_CONCURRENT_IMPORTS", 2, 16, &result.MaxConcurrentImports},
		{"MAX_CONCURRENT_ANALYSES", 2, 16, &result.MaxConcurrentAnalyses},
		{"CHAT_CONTEXT_CHARACTERS", 24000, 120000, &result.ChatContextCharacters},
		{"CHAT_MAX_OUTPUT_TOKENS", 16384, 65536, &result.ChatMaxOutputTokens},
	}
	for _, setting := range settings {
		parsed, err := integer(value(setting.name), setting.defaultVal, setting.maximum)
		if err != nil {
			return Config{}, fmt.Errorf("%s：%w", setting.name, err)
		}
		*setting.target = parsed
	}
	if result.ChatContextCharacters < 4000 {
		return Config{}, fmt.Errorf("CHAT_CONTEXT_CHARACTERS 必须填写 4000 至 120000 的整数")
	}
	seconds, err := integer(value("REQUEST_TIMEOUT_SECONDS"), 180, 1800)
	if err != nil {
		return Config{}, fmt.Errorf("REQUEST_TIMEOUT_SECONDS：%w", err)
	}
	result.RequestTimeout = time.Duration(seconds) * time.Second
	return result, nil
}

// Missing 返回尚未填写的必填项名称（BASE_URL、API_KEY、MODEL_NAME）。
func (c Config) Missing() []string {
	missing := []string{}
	for _, field := range []struct {
		name  string
		value string
	}{{"BASE_URL", c.BaseURL}, {"API_KEY", c.APIKey}, {"MODEL_NAME", c.ModelName}} {
		if field.value == "" {
			missing = append(missing, field.name)
		}
	}
	return missing
}

// integer 解析一个可选整数配置：空值取默认值，范围外返回错误。
func integer(value string, defaultVal, maximum int) (int, error) {
	if value == "" {
		return defaultVal, nil
	}
	number, err := strconv.Atoi(value)
	if err != nil || number < 1 || number > maximum {
		return 0, fmt.Errorf("必须填写 1 至 %d 的整数", maximum)
	}
	return number, nil
}
