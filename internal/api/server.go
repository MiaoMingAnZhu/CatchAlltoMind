package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/CatchAlltoMind/internal/config"
	"github.com/CatchAlltoMind/internal/services"
)

// Server API服务器结构
type Server struct {
	config     *config.Config
	services   *services.Services
}

// NewServer 创建新的API服务器
func NewServer(cfg *config.Config) *Server {
	services := services.NewServices(cfg)
	return &Server{
		config:   cfg,
		services: services,
	}
}

// Run 启动服务器
func (s *Server) Run(addr string) error {
	// 注册路由
	mux := http.NewServeMux()
	mux.HandleFunc("/api/crawl", s.handleCrawl)
	mux.HandleFunc("/api/download", s.handleDownload)
	mux.HandleFunc("/api/files", s.handleFiles)
	mux.HandleFunc("/", s.handleIndex)

	// 启动服务器
	return http.ListenAndServe(addr, mux)
}

// handleIndex 处理根路径
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "CatchAlltoMind Service")
	fmt.Fprintln(w, "API Endpoints:")
	fmt.Fprintln(w, "  POST /api/crawl - 网页抓取")
	fmt.Fprintln(w, "  POST /api/download - 视频下载")
	fmt.Fprintln(w, "  GET /api/files - 列出下载文件")
}

// CrawlRequest 网页抓取请求
type CrawlRequest struct {
	URL       string            `json:"url"`
	Method    string            `json:"method"` // single-file, scrapling
	Params    map[string]string `json:"params,omitempty"` // 额外参数
}

// DownloadRequest 视频下载请求
type DownloadRequest struct {
	URL      string            `json:"url"`
	Format   string            `json:"format,omitempty"`
	Params    map[string]string `json:"params,omitempty"` // 额外参数
}

// Response 通用响应
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// handleCrawl 处理网页抓取请求
func (s *Server) handleCrawl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CrawlRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.sendError(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if req.URL == "" {
		s.sendError(w, "URL is required", http.StatusBadRequest)
		return
	}

	if req.Method == "" {
		req.Method = "single-file"
	}

	var result string
	var err error

	switch req.Method {
	case "single-file":
		result, err = s.services.CrawlWithSingleFile(req.URL, req.Params)
	case "scrapling":
		result, err = s.services.CrawlWithScrapling(req.URL, req.Params)
	default:
		s.sendError(w, "Invalid method", http.StatusBadRequest)
		return
	}

	if err != nil {
		s.sendError(w, fmt.Sprintf("Crawl failed: %v", err), http.StatusInternalServerError)
		return
	}

	// 保存结果到文件
	filename := filepath.Join(s.config.DownloadDir, fmt.Sprintf("%s.html", strings.ReplaceAll(req.URL, "/", "_")))
	if err := os.WriteFile(filename, []byte(result), 0644); err != nil {
		s.sendError(w, fmt.Sprintf("Save failed: %v", err), http.StatusInternalServerError)
		return
	}

	s.sendSuccess(w, "Crawl completed", map[string]string{
		"file": filename,
	})
}

// handleDownload 处理视频下载请求
func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req DownloadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.sendError(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if req.URL == "" {
		s.sendError(w, "URL is required", http.StatusBadRequest)
		return
	}

	filename, err := s.services.DownloadWithYtDlp(req.URL, req.Format, req.Params)
	if err != nil {
		s.sendError(w, fmt.Sprintf("Download failed: %v", err), http.StatusInternalServerError)
		return
	}

	s.sendSuccess(w, "Download completed", map[string]string{
		"file": filename,
	})
}

// handleFiles 处理文件列表请求
func (s *Server) handleFiles(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	files, err := s.services.ListFiles()
	if err != nil {
		s.sendError(w, fmt.Sprintf("List files failed: %v", err), http.StatusInternalServerError)
		return
	}

	s.sendSuccess(w, "Files listed", files)
}

// sendError 发送错误响应
func (s *Server) sendError(w http.ResponseWriter, message string, statusCode int) {
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(Response{
		Success: false,
		Message: message,
	})
}

// sendSuccess 发送成功响应
func (s *Server) sendSuccess(w http.ResponseWriter, message string, data interface{}) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}
