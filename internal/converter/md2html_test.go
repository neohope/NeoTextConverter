package converter

import (
	"context"
	"strings"
	"testing"
)

func TestMarkdownToHTML_FullAndThemes(t *testing.T) {
	conv := NewMarkdownToHTMLConverter()
	src := "# 测试文档\n\n- [x] 完成\n- [ ] 待办\n\n| 列A | 列B |\n| --- | --- |\n| 1 | 2 |\n"

	for _, theme := range []string{"github", "reading", "tech", "dark"} {
		res, err := conv.Convert(context.Background(), ConvertRequest{
			Input: src,
			Options: map[string]any{
				"outputMode": "full",
				"theme":      theme,
				"sanitize":   true,
			},
		})
		if err != nil {
			t.Fatalf("theme %s convert failed: %v", theme, err)
		}
		if res.Title != "测试文档" {
			t.Fatalf("expected title 测试文档, got %q", res.Title)
		}
		if !strings.Contains(res.Output, "<!DOCTYPE html>") {
			t.Fatalf("expected full HTML document for theme %s", theme)
		}
		if !strings.Contains(res.Output, "<table>") || !strings.Contains(res.Output, `type="checkbox"`) {
			t.Fatalf("expected GFM table and task list checkbox in output for theme %s", theme)
		}
	}
}

func TestMarkdownToHTML_FragmentMode(t *testing.T) {
	conv := NewMarkdownToHTMLConverter()
	res, err := conv.Convert(context.Background(), ConvertRequest{
		Input: "## 小节标题\n\nHello **World**",
		Options: map[string]any{
			"outputMode": "fragment",
			"sanitize":   true,
		},
	})
	if err != nil {
		t.Fatalf("fragment convert failed: %v", err)
	}
	if strings.Contains(res.Output, "<!DOCTYPE html>") {
		t.Fatalf("fragment mode must not include DOCTYPE")
	}
	if !strings.Contains(res.Output, "<strong>World</strong>") {
		t.Fatalf("expected strong tag, got %s", res.Output)
	}
}

func TestMarkdownToHTML_SanitizeXSS(t *testing.T) {
	conv := NewMarkdownToHTMLConverter()
	malicious := "# 安全测试\n\n<script>alert('xss')</script>\n\n<img src=x onerror=\"alert(1)\">\n\n[点我](javascript:alert(2))\n\n<kbd>Ctrl</kbd>"

	res, err := conv.Convert(context.Background(), ConvertRequest{
		Input: malicious,
		Options: map[string]any{
			"outputMode": "fragment",
			"sanitize":   true,
		},
	})
	if err != nil {
		t.Fatalf("convert failed: %v", err)
	}
	lower := strings.ToLower(res.Output)
	if strings.Contains(lower, "<script") || strings.Contains(lower, "onerror") || strings.Contains(lower, "javascript:") {
		t.Fatalf("unsafe XSS payload leaked into output: %s", res.Output)
	}
	if !strings.Contains(res.Output, "<kbd>Ctrl</kbd>") {
		t.Fatalf("safe <kbd> tag should be preserved: %s", res.Output)
	}
}

func TestMarkdownToHTML_UTF8BOM(t *testing.T) {
	conv := NewMarkdownToHTMLConverter()
	res, err := conv.Convert(context.Background(), ConvertRequest{
		Input: "\uFEFF# 带BOM标题\n\n内容",
		Options: map[string]any{
			"outputMode": "full",
		},
	})
	if err != nil {
		t.Fatalf("convert failed: %v", err)
	}
	if res.Title != "带BOM标题" {
		t.Fatalf("expected title 带BOM标题, got %q", res.Title)
	}
	if !strings.Contains(res.Output, "<h1") {
		t.Fatalf("expected h1 heading after stripping BOM, got %s", res.Output)
	}
}

func TestRegistry(t *testing.T) {
	reg := NewRegistry()
	if err := reg.Register(NewMarkdownToHTMLConverter()); err != nil {
		t.Fatalf("register failed: %v", err)
	}
	list := reg.List()
	if len(list) != 1 || list[0].ID != "md-to-html" {
		t.Fatalf("unexpected converter list: %+v", list)
	}
}
