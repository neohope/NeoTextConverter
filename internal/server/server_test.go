package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"textconverter/internal/converter"
)

func newTestServer() *Server {
	reg := converter.NewRegistry()
	_ = reg.Register(converter.NewMarkdownToHTMLConverter())
	mockFS := fstest.MapFS{
		"index.html": {Data: []byte("<html><body>ok</body></html>")},
	}
	return New(reg, mockFS, false)
}

func TestServer_ConvertAndBatchZip(t *testing.T) {
	srv := newTestServer()
	handler := srv.Handler()

	// 1. Test /api/converters
	reqList := httptest.NewRequest(http.MethodGet, "/api/converters", nil)
	recList := httptest.NewRecorder()
	handler.ServeHTTP(recList, reqList)
	if recList.Code != http.StatusOK {
		t.Fatalf("expected 200 for /api/converters, got %d", recList.Code)
	}

	// 2. Test /api/convert
	body := `{"converterId":"md-to-html","input":"# 标题\n\n正文","options":{"outputMode":"fragment"}}`
	reqConv := httptest.NewRequest(http.MethodPost, "/api/convert", strings.NewReader(body))
	recConv := httptest.NewRecorder()
	handler.ServeHTTP(recConv, reqConv)
	if recConv.Code != http.StatusOK {
		t.Fatalf("expected 200 for /api/convert, got %d: %s", recConv.Code, recConv.Body.String())
	}
	var convResp converter.ConvertResult
	if err := json.Unmarshal(recConv.Body.Bytes(), &convResp); err != nil {
		t.Fatalf("decode convert resp failed: %v", err)
	}
	if !strings.Contains(convResp.Output, "<h1") || !strings.Contains(convResp.Output, "正文") {
		t.Fatalf("unexpected output: %s", convResp.Output)
	}

	// 3. Test /api/batch-zip
	batchPayload := `{"converterId":"md-to-html","files":[{"filename":"a.md","content":"# A"},{"filename":"a.md","content":"# A2"}]}`
	reqZip := httptest.NewRequest(http.MethodPost, "/api/batch-zip", strings.NewReader(batchPayload))
	recZip := httptest.NewRecorder()
	handler.ServeHTTP(recZip, reqZip)
	if recZip.Code != http.StatusOK {
		t.Fatalf("expected 200 for /api/batch-zip, got %d: %s", recZip.Code, recZip.Body.String())
	}

	zr, err := zip.NewReader(bytes.NewReader(recZip.Body.Bytes()), int64(recZip.Body.Len()))
	if err != nil {
		t.Fatalf("invalid zip returned: %v", err)
	}
	if len(zr.File) != 2 {
		t.Fatalf("expected 2 files in zip, got %d", len(zr.File))
	}
	if zr.File[0].Name != "a.html" || zr.File[1].Name != "a_2.html" {
		t.Fatalf("unexpected deduplicated zip filenames: %s, %s", zr.File[0].Name, zr.File[1].Name)
	}
}
