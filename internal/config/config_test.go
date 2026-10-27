package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"uuid"
)

func configDirectory(t *testing.T) string {
	t.Helper()
	directory := filepath.Join("..", "..", ".work", "config-tests", uuid.New().String())
	if err := os.MkdirAll(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	return directory
}

func TestUnconfiguredModelKeepsLocalReadingAvailable(t *testing.T) {
	for _, name := range []string{"BASE_URL", "API_KEY", "MODEL_NAME", "DATA_DIR", "REQUEST_TIMEOUT_SECONDS", "MAX_IMAGES", "MAX_IMAGE_BYTES", "MAX_TOTAL_IMAGE_BYTES", "MAX_ARTICLE_CHARACTERS", "MAX_CONCURRENT_IMPORTS", "MAX_CONCURRENT_ANALYSES"} {
		t.Setenv(name, "")
	}
	settings, err := Load(filepath.Join(configDirectory(t), ".env"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(settings.Missing(), ","); got != "BASE_URL,API_KEY,MODEL_NAME" {
		t.Fatalf("配置缺项 = %q", got)
	}
	if settings.RequestTimeout != 180*time.Second || settings.MaxImages != 20 || !filepath.IsAbs(settings.DataDir) {
		t.Fatal("本地阅读的默认设置不完整")
	}
	if settings.MaxConcurrentImports != 2 || settings.MaxConcurrentAnalyses != 2 {
		t.Fatal("任务并发默认设置不完整")
	}
}

func TestTaskConcurrencyLimitsAreValidated(t *testing.T) {
	for _, name := range []string{"MAX_CONCURRENT_IMPORTS", "MAX_CONCURRENT_ANALYSES"} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(name, "0")
			if _, err := Load(filepath.Join(configDirectory(t), ".env")); err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("无效任务并发上限没有被识别：%v", err)
			}
		})
	}
}

func TestInvalidLimitIsRejectedAtConfiguration(t *testing.T) {
	t.Setenv("MAX_IMAGES", "0")
	_, err := Load(filepath.Join(configDirectory(t), ".env"))
	if err == nil || !strings.Contains(err.Error(), "MAX_IMAGES") {
		t.Fatalf("图片数量限制错误没有被识别：%v", err)
	}
}

func TestProcessConfigurationTakesPriority(t *testing.T) {
	for _, name := range []string{"BASE_URL", "API_KEY", "MODEL_NAME", "REQUEST_TIMEOUT_SECONDS", "MAX_IMAGES", "MAX_IMAGE_BYTES", "MAX_TOTAL_IMAGE_BYTES", "MAX_ARTICLE_CHARACTERS"} {
		t.Setenv(name, "")
	}
	directory := configDirectory(t)
	envPath := filepath.Join(directory, ".env")
	if err := os.WriteFile(envPath, []byte("MAX_IMAGES=8\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// 进程中的显式设置应覆盖文件中的对应配置。
	t.Setenv("MAX_IMAGES", "3")
	settings, err := Load(envPath)
	if err != nil {
		t.Fatal(err)
	}
	if settings.MaxImages != 3 {
		t.Fatalf("进程配置未生效：%d", settings.MaxImages)
	}
}
