// internal/services/link_fetcher.go
package services

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/CatchAlltoMind/internal/config"
)

// LinkFetcher 链接抓取服务
type LinkFetcher struct {
	cfg *config.Config
}

// NewLinkFetcher 创建新的链接抓取服务
func NewLinkFetcher(cfg *config.Config) *LinkFetcher {
	return &LinkFetcher{cfg: cfg}
}

// FetchLink 抓取网页链接
func (lf *LinkFetcher) FetchLink(url string) (string, error) {
	// 确保保存目录存在
	saveDir := filepath.Join(lf.cfg.DataDir, "links")
	os.MkdirAll(saveDir, 0755)

	// 生成文件名
	timestamp := time.Now().Format("20060102_150405")
	fileName := fmt.Sprintf("%s_%s.html", timestamp, strings.ReplaceAll(url, "/", "_"))
	// 清理文件名中的特殊字符
	fileName = strings.ReplaceAll(fileName, "?", "_")
	fileName = strings.ReplaceAll(fileName, "&", "_")
	fileName = strings.ReplaceAll(fileName, "=", "_")
	savePath := filepath.Join(saveDir, fileName)

	// 首先尝试使用 Scrapling
	err := lf.fetchWithScrapling(url, savePath)
	if err == nil {
		return savePath, nil
	}
	log.Printf("Scrapling 抓取失败: %v，尝试使用 SingleFile CLI", err)

	// 如果 Scrapling 失败，尝试使用 SingleFile CLI
	err = lf.fetchWithSingleFile(url, savePath)
	if err == nil {
		return savePath, nil
	}

	// 两个工具都失败了
	return "", fmt.Errorf("所有抓取工具都失败了: %v", err)
}

// fetchWithScrapling 使用 Scrapling 抓取网页
func (lf *LinkFetcher) fetchWithScrapling(url, savePath string) error {
	cmd := exec.Command("python3", "-m", "scrapling", "extract", "get", url, savePath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("Scrapling 抓取失败: %v, 输出: %s", err, output)
	}
	return nil
}

// fetchWithSingleFile 使用 SingleFile CLI 抓取网页
func (lf *LinkFetcher) fetchWithSingleFile(url, savePath string) error {
	cmd := exec.Command("single-file", url, savePath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("SingleFile CLI 抓取失败: %v, 输出: %s", err, output)
	}
	return nil
}
