package server

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"textconverter/internal/converter"
)

const maxRequestBytes = 16 << 20 // 16 MB

// Server exposes the converter API and embedded web UI.
type Server struct {
	registry      *converter.Registry
	frontendFS    fs.FS
	shutdownCh    chan struct{}
	shutdownOnce  sync.Once
	autoShutdown  atomic.Bool
	lastHeartbeat atomic.Int64
	pendingClose  atomic.Bool
}

// New creates a new HTTP server instance.
func New(registry *converter.Registry, frontendFS fs.FS, autoShutdown bool) *Server {
	s := &Server{
		registry:   registry,
		frontendFS: frontendFS,
		shutdownCh: make(chan struct{}),
	}
	s.autoShutdown.Store(autoShutdown)
	s.lastHeartbeat.Store(time.Now().UnixMilli())
	return s
}

// EnableAutoShutdown enables browser-close / idle auto shutdown (used in fallback browser mode).
func (s *Server) EnableAutoShutdown() {
	s.lastHeartbeat.Store(time.Now().UnixMilli())
	s.autoShutdown.Store(true)
}

// ShutdownChan returns a channel closed when the UI requests exit.
func (s *Server) ShutdownChan() <-chan struct{} {
	return s.shutdownCh
}

// TriggerShutdown closes the shutdown channel once.
func (s *Server) TriggerShutdown() {
	s.shutdownOnce.Do(func() {
		close(s.shutdownCh)
	})
}

// Handler returns the configured http.Handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/converters", s.handleListConverters)
	mux.HandleFunc("POST /api/convert", s.handleConvert)
	mux.HandleFunc("POST /api/batch-zip", s.handleBatchZip)
	mux.HandleFunc("POST /api/heartbeat", s.handleHeartbeat)
	mux.HandleFunc("POST /api/shutdown", s.handleShutdown)

	fileServer := http.FileServer(http.FS(s.frontendFS))
	mux.Handle("/", fileServer)

	return withSecurityHeaders(mux)
}

func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
	})
}

func (s *Server) handleListConverters(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"converters": s.registry.List(),
	})
}

type convertAPIRequest struct {
	ConverterID string         `json:"converterId"`
	Input       string         `json:"input"`
	Filename    string         `json:"filename,omitempty"`
	Options     map[string]any `json:"options,omitempty"`
}

func (s *Server) handleConvert(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	var payload convertAPIRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "无效的请求数据: "+err.Error())
		return
	}

	convID := payload.ConverterID
	if convID == "" {
		convID = "md-to-html"
	}

	conv, ok := s.registry.Get(convID)
	if !ok {
		writeError(w, http.StatusNotFound, "未找到指定的格式转换器: "+convID)
		return
	}

	res, err := conv.Convert(r.Context(), converter.ConvertRequest{
		Input:    payload.Input,
		Filename: payload.Filename,
		Options:  payload.Options,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "转换失败: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, res)
}

type batchFileItem struct {
	Filename string `json:"filename"`
	Content  string `json:"content"`
}

type batchZipRequest struct {
	ConverterID string          `json:"converterId"`
	Options     map[string]any  `json:"options,omitempty"`
	Files       []batchFileItem `json:"files"`
}

func (s *Server) handleBatchZip(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes*4)
	var payload batchZipRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "无效的批量请求数据: "+err.Error())
		return
	}
	if len(payload.Files) == 0 {
		writeError(w, http.StatusBadRequest, "请至少选择一个文件")
		return
	}

	convID := payload.ConverterID
	if convID == "" {
		convID = "md-to-html"
	}
	conv, ok := s.registry.Get(convID)
	if !ok {
		writeError(w, http.StatusNotFound, "未找到指定的格式转换器: "+convID)
		return
	}

	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)
	usedNames := make(map[string]int)

	for _, f := range payload.Files {
		res, err := conv.Convert(r.Context(), converter.ConvertRequest{
			Input:    f.Content,
			Filename: f.Filename,
			Options:  payload.Options,
		})
		if err != nil {
			_ = zw.Close()
			writeError(w, http.StatusInternalServerError, "转换文件 "+f.Filename+" 失败: "+err.Error())
			return
		}

		outName := buildTargetFilename(f.Filename, res.FileExt, usedNames)
		entry, err := zw.Create(outName)
		if err != nil {
			_ = zw.Close()
			writeError(w, http.StatusInternalServerError, "打包 ZIP 失败: "+err.Error())
			return
		}
		if _, err := entry.Write([]byte(res.Output)); err != nil {
			_ = zw.Close()
			writeError(w, http.StatusInternalServerError, "写入 ZIP 失败: "+err.Error())
			return
		}
	}

	if err := zw.Close(); err != nil {
		writeError(w, http.StatusInternalServerError, "完成 ZIP 压缩失败: "+err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="converted_html.zip"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(zipBuf.Bytes())
}

func buildTargetFilename(srcName, targetExt string, used map[string]int) string {
	base := filepath.Base(strings.TrimSpace(srcName))
	if base == "" || base == "." || base == string(filepath.Separator) {
		base = "document"
	}
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	if stem == "" {
		stem = "document"
	}
	candidate := stem + targetExt
	count := used[candidate]
	if count > 0 {
		candidate = stem + "_" + itoa(count+1) + targetExt
	}
	used[stem+targetExt] = count + 1
	return candidate
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func (s *Server) handleHeartbeat(w http.ResponseWriter, _ *http.Request) {
	s.lastHeartbeat.Store(time.Now().UnixMilli())
	s.pendingClose.Store(false)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleShutdown(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"closing": true})
	if !s.autoShutdown.Load() {
		return
	}
	s.pendingClose.Store(true)
	go func() {
		// Allow brief reload grace period so F5 doesn't terminate the desktop process.
		time.Sleep(1500 * time.Millisecond)
		if s.pendingClose.Load() {
			s.TriggerShutdown()
		}
	}()
}

// StartIdleMonitor stops the server if no heartbeat is seen for timeout (fallback safety).
func (s *Server) StartIdleMonitor(ctx context.Context, timeout time.Duration) {
	if !s.autoShutdown.Load() || timeout <= 0 {
		return
	}
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-s.shutdownCh:
				return
			case <-ticker.C:
				last := time.UnixMilli(s.lastHeartbeat.Load())
				if time.Since(last) > timeout {
					s.TriggerShutdown()
					return
				}
			}
		}
	}()
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
