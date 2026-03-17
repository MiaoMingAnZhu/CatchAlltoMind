// internal/services/video_downloader.go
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

// VideoDownloader 视频下载服务
type VideoDownloader struct {
	cfg *config.Config
}

// NewVideoDownloader 创建新的视频下载服务
func NewVideoDownloader(cfg *config.Config) *VideoDownloader {
	return &VideoDownloader{cfg: cfg}
}

// DownloadVideo 下载视频
func (vd *VideoDownloader) DownloadVideo(url string) (string, error) {
	// 确保保存目录存在
	saveDir := filepath.Join(vd.cfg.DataDir, "videos")
	os.MkdirAll(saveDir, 0755)

	// 生成文件名
	timestamp := time.Now().Format("20060102_150405")
	fileName := fmt.Sprintf("%s_", timestamp)
	savePath := filepath.Join(saveDir, fileName)

	// 使用 yt-dlp 下载视频
	cmd := exec.Command("yt-dlp", "-o", savePath+"%(ext)s", "-f", vd.cfg.VideoQuality, url)
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("下载视频失败: %v, 输出: %s", err, output)
		return "", err
	}

	// 查找下载的文件
	files, err := os.ReadDir(saveDir)
	if err != nil {
		return "", err
	}

	var downloadedFile string
	for _, file := range files {
		if strings.HasPrefix(file.Name(), fileName) {
			downloadedFile = filepath.Join(saveDir, file.Name())
			break
		}
	}

	if downloadedFile == "" {
		return "", fmt.Errorf("找不到下载的视频文件")
	}

	log.Printf("视频已下载并保存到: %s", downloadedFile)
	return downloadedFile, nil
}
