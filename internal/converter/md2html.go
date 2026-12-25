package converter

import (
	"bytes"
	"context"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
)

var headingRe = regexp.MustCompile(`(?m)^#\s+(.+?)\s*#*\s*$`)

// MarkdownToHTMLConverter converts Markdown text into clean, safe HTML.
type MarkdownToHTMLConverter struct{}

// NewMarkdownToHTMLConverter constructs a Markdown -> HTML converter.
func NewMarkdownToHTMLConverter() *MarkdownToHTMLConverter {
	return &MarkdownToHTMLConverter{}
}

// Info describes the converter metadata and options schema.
func (c *MarkdownToHTMLConverter) Info() ConverterInfo {
	return ConverterInfo{
		ID:           "md-to-html",
		Name:         "Markdown → HTML",
		Description:  "将 Markdown（支持 GFM 表格、任务列表、脚注、代码块）转换为安全可靠的 HTML 文档或片段。",
		SourceFormat: "Markdown",
		TargetFormat: "HTML",
		SourceExts:   []string{".md", ".markdown", ".mdown", ".txt"},
		TargetExt:    ".html",
		OptionsSchema: []OptionSchema{
			{
				Key:     "outputMode",
				Label:   "输出模式",
				Type:    "select",
				Default: "full",
				Choices: []OptionChoice{
					{Value: "full", Label: "完整 HTML 文档（含样式）"},
					{Value: "fragment", Label: "仅 HTML 正文片段"},
				},
			},
			{
				Key:     "theme",
				Label:   "排版主题",
				Type:    "select",
				Default: "github",
				Choices: ThemeChoices(),
			},
			{
				Key:         "sanitize",
				Label:       "安全过滤 (防 XSS)",
				Type:        "boolean",
				Default:     true,
				Description: "移除潜在危险标签与事件属性（如 script、onclick、javascript: 链接）",
			},
			{
				Key:         "hardWraps",
				Label:       "硬换行",
				Type:        "boolean",
				Default:     false,
				Description: "将单个换行符直接渲染为 <br>",
			},
			{
				Key:         "typographer",
				Label:       "智能标点",
				Type:        "boolean",
				Default:     false,
				Description: "将 --、---、... 等替换为排版符号",
			},
		},
	}
}

// Convert renders Markdown into HTML according to request options.
func (c *MarkdownToHTMLConverter) Convert(ctx context.Context, req ConvertRequest) (ConvertResult, error) {
	start := time.Now()
	if err := ctx.Err(); err != nil {
		return ConvertResult{}, err
	}

	outputMode := getStringOption(req.Options, "outputMode", "full")
	theme := getStringOption(req.Options, "theme", "github")
	sanitize := getBoolOption(req.Options, "sanitize", true)
	hardWraps := getBoolOption(req.Options, "hardWraps", false)
	typographer := getBoolOption(req.Options, "typographer", false)
	customTitle := getStringOption(req.Options, "title", "")

	// Strip optional UTF-8 BOM and normalize CRLF -> LF for consistent parsing across Windows files.
	normalized := strings.TrimPrefix(req.Input, "\uFEFF")
	normalized = strings.ReplaceAll(normalized, "\r\n", "\n")

	extensions := []goldmark.Extender{
		extension.GFM,
		extension.Footnote,
		extension.DefinitionList,
	}
	if typographer {
		extensions = append(extensions, extension.Typographer)
	}

	rendererOpts := []renderer.Option{
		html.WithUnsafe(),
	}
	if hardWraps {
		rendererOpts = append(rendererOpts, html.WithHardWraps())
	}

	md := goldmark.New(
		goldmark.WithExtensions(extensions...),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
		goldmark.WithRendererOptions(rendererOpts...),
	)

	var buf bytes.Buffer
	if err := md.Convert([]byte(normalized), &buf); err != nil {
		return ConvertResult{}, err
	}

	bodyHTML := buf.String()
	if sanitize {
		policy := buildSafeHTMLPolicy()
		bodyHTML = policy.Sanitize(bodyHTML)
	}

	docTitle := resolveTitle(customTitle, req.Filename, normalized)
	finalOutput := bodyHTML
	if outputMode == "full" {
		finalOutput = WrapHTMLDocument(docTitle, bodyHTML, theme)
	}

	return ConvertResult{
		Output:   finalOutput,
		Title:    docTitle,
		MimeType: "text/html; charset=utf-8",
		FileExt:  ".html",
		Stats: ConvertStats{
			InputChars:  utf8.RuneCountInString(req.Input),
			InputLines:  countLines(normalized),
			InputWords:  countWords(normalized),
			OutputChars: utf8.RuneCountInString(finalOutput),
			DurationMs:  time.Since(start).Milliseconds(),
		},
	}, nil
}

func buildSafeHTMLPolicy() *bluemonday.Policy {
	p := bluemonday.UGCPolicy()
	// Preserve GFM heading IDs, task list checkboxes, footnote attributes, and code language classes.
	p.AllowAttrs("id").OnElements("h1", "h2", "h3", "h4", "h5", "h6", "li", "sup", "a", "section")
	p.AllowAttrs("class").Matching(regexp.MustCompile(`^[a-zA-Z0-9 _-]+$`)).OnElements("code", "pre", "div", "span", "section", "a", "ol", "ul", "li")
	p.AllowAttrs("type").Matching(regexp.MustCompile(`^checkbox$`)).OnElements("input")
	p.AllowAttrs("checked", "disabled").OnElements("input")
	p.AllowAttrs("align").Matching(regexp.MustCompile(`^(left|center|right|justify)$`)).OnElements("th", "td")
	p.AllowAttrs("role").OnElements("section", "a")
	p.AllowElements("details", "summary", "kbd", "mark", "u", "sub", "sup", "section", "hr", "br")
	p.AllowDataURIImages()
	return p
}

func resolveTitle(customTitle, filename, markdown string) string {
	if strings.TrimSpace(customTitle) != "" {
		return strings.TrimSpace(customTitle)
	}
	if match := headingRe.FindStringSubmatch(markdown); len(match) > 1 {
		cleaned := strings.TrimSpace(match[1])
		if cleaned != "" {
			return cleaned
		}
	}
	if strings.TrimSpace(filename) != "" {
		base := filepath.Base(filename)
		ext := filepath.Ext(base)
		name := strings.TrimSuffix(base, ext)
		if name != "" {
			return name
		}
	}
	return "Markdown 转换文档"
}

func countLines(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(s, "\n") + 1
}

func countWords(s string) int {
	// Count CJK runes individually and Latin/number tokens as words.
	count := 0
	inToken := false
	for _, r := range s {
		if unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r) {
			if inToken {
				count++
				inToken = false
			}
			count++
		} else if unicode.IsLetter(r) || unicode.IsNumber(r) {
			inToken = true
		} else {
			if inToken {
				count++
				inToken = false
			}
		}
	}
	if inToken {
		count++
	}
	return count
}

func getStringOption(opts map[string]any, key, fallback string) string {
	if opts == nil {
		return fallback
	}
	v, ok := opts[key]
	if !ok || v == nil {
		return fallback
	}
	if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
		return s
	}
	return fallback
}

func getBoolOption(opts map[string]any, key string, fallback bool) bool {
	if opts == nil {
		return fallback
	}
	v, ok := opts[key]
	if !ok || v == nil {
		return fallback
	}
	if b, ok := v.(bool); ok {
		return b
	}
	return fallback
}
