package services

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/CatchAlltoMind/internal/config"
)

// Services 服务结构
type Services struct {
	config *config.Config
}

// NewServices 创建新的服务实例
func NewServices(cfg *config.Config) *Services {
	return &Services{
		config: cfg,
	}
}

// CrawlWithSingleFile 使用single-file-cli抓取网页
func (s *Services) CrawlWithSingleFile(url string, params map[string]string) (string, error) {
	// 构建命令参数
	args := []string{url, "--dump-content"}
	
	// 添加额外参数
	for key, value := range params {
		args = append(args, "--"+key, value)
	}
	
	cmd := exec.Command(s.config.SingleFileCLIPath, args...)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("single-file-cli error: %w", err)
	}
	return string(output), nil
}

// CrawlWithScrapling 使用Scrapling抓取网页
func (s *Services) CrawlWithScrapling(url string, params map[string]string) (string, error) {
	// 由于Scrapling是Python库，我们需要创建一个临时Python脚本
	script := fmt.Sprintf(`
from scrapling.fetchers import StealthyFetcher
StealthyFetcher.adaptive = True

# 构建参数
fetch_params = {'headless': True, 'network_idle': True}

# 添加额外参数
%s

p = StealthyFetcher.fetch('%s', **fetch_params)
print(p.html)
`, s.generateScraplingParams(params), url)

	tmpFile, err := os.CreateTemp("", "scrapling_*.py")
	if err != nil {
		return "", fmt.Errorf("create temp file error: %w", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(script); err != nil {
		return "", fmt.Errorf("write script error: %w", err)
	}
	tmpFile.Close()

	cmd := exec.Command("python", tmpFile.Name())
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("scrapling error: %w", err)
	}
	return string(output), nil
}

// DownloadWithYtDlp 使用yt-dlp下载视频
func (s *Services) DownloadWithYtDlp(url string, format string, params map[string]string) (string, error) {
	// 构建命令参数
	args := []string{
		"--output", filepath.Join(s.config.DownloadDir, "%(title)s.%(ext)s"),
		url,
	}

	if format != "" {
		args = append([]string{"--format", format}, args...)
	}

	// 添加额外参数
	for key, value := range params {
		args = append(args, "--"+key, value)
	}

	cmd := exec.Command(s.config.YtDlpPath, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("yt-dlp error: %w, output: %s", err, string(output))
	}

	// 解析输出，找到下载的文件名
	outputStr := string(output)
	lines := strings.Split(outputStr, "\n")
	var filename string

	for _, line := range lines {
		if strings.Contains(line, "Destination:") {
			parts := strings.Split(line, "Destination:")
			if len(parts) > 1 {
				filename = strings.TrimSpace(parts[1])
				break
			}
		}
	}

	if filename == "" {
		return "", fmt.Errorf("failed to parse download filename from output")
	}

	return filename, nil
}

// generateScraplingParams 生成Scrapling参数代码
func (s *Services) generateScraplingParams(params map[string]string) string {
	if len(params) == 0 {
		return ""
	}

	var code string
	for key, value := range params {
		// 处理不同类型的参数
		if value == "true" || value == "false" {
			code += fmt.Sprintf("fetch_params['%s'] = %s\n", key, value)
		} else {
			code += fmt.Sprintf("fetch_params['%s'] = '%s'\n", key, value)
		}
	}
	return code
}

// ListFiles 列出下载目录中的文件
func (s *Services) ListFiles() ([]string, error) {
	entries, err := os.ReadDir(s.config.DownloadDir)
	if err != nil {
		return nil, fmt.Errorf("read directory error: %w", err)
	}

	var files []string
	for _, entry := range entries {
		if !entry.IsDir() {
			files = append(files, entry.Name())
		}
	}

	return files, nil
}
