package config

import (
	"os"
	"strconv"
)

// Config 服务配置结构
type Config struct {
	Port                 int    `json:"port"`
	SingleFileCLIPath    string `json:"single_file_cli_path"`
	ScraplingPath        string `json:"scrapling_path"`
	YtDlpPath            string `json:"yt_dlp_path"`
	DownloadDir          string `json:"download_dir"`
	DataDir              string `json:"data_dir"`
	MaxConcurrentTasks   int    `json:"max_concurrent_tasks"`
	VideoQuality         string `json:"video_quality"`
}

// LoadConfig 加载配置
func LoadConfig() (*Config, error) {
	// 默认配置
	config := &Config{
		Port:                8080,
		SingleFileCLIPath:   "single-file",
		ScraplingPath:       "scrapling",
		YtDlpPath:           "yt-dlp",
		DownloadDir:         "./downloads",
		DataDir:             "./data",
		MaxConcurrentTasks:  5,
		VideoQuality:        "best",
	}

	// 从环境变量加载配置
	if port := os.Getenv("PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			config.Port = p
		}
	}

	if path := os.Getenv("SINGLE_FILE_CLI_PATH"); path != "" {
		config.SingleFileCLIPath = path
	}

	if path := os.Getenv("SCRAPLING_PATH"); path != "" {
		config.ScraplingPath = path
	}

	if path := os.Getenv("YT_DLP_PATH"); path != "" {
		config.YtDlpPath = path
	}

	if dir := os.Getenv("DOWNLOAD_DIR"); dir != "" {
		config.DownloadDir = dir
	}

	if dir := os.Getenv("DATA_DIR"); dir != "" {
		config.DataDir = dir
	}

	if maxTasks := os.Getenv("MAX_CONCURRENT_TASKS"); maxTasks != "" {
		if m, err := strconv.Atoi(maxTasks); err == nil {
			config.MaxConcurrentTasks = m
		}
	}

	// 确保下载目录存在
	if err := os.MkdirAll(config.DownloadDir, 0755); err != nil {
		return nil, err
	}

	// 确保数据目录存在
	if err := os.MkdirAll(config.DataDir, 0755); err != nil {
		return nil, err
	}

	return config, nil
}
