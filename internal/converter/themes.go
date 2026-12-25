package converter

import (
	"fmt"
	stdhtml "html"
	"strings"
)

// Theme defines a built-in HTML document stylesheet theme.
type Theme struct {
	ID    string
	Label string
	CSS   string
}

var builtinThemes = map[string]Theme{
	"github": {
		ID:    "github",
		Label: "GitHub 简约",
		CSS: `
:root {
  color-scheme: light;
}
body {
  margin: 0;
  padding: 36px 24px 56px;
  background: #ffffff;
  color: #1f2328;
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", "Helvetica Neue", Arial, sans-serif;
  font-size: 16px;
  line-height: 1.7;
  word-wrap: break-word;
}
.markdown-body {
  max-width: 860px;
  margin: 0 auto;
}
h1, h2, h3, h4, h5, h6 {
  margin-top: 1.5em;
  margin-bottom: 0.65em;
  font-weight: 600;
  line-height: 1.3;
  color: #1f2328;
}
h1 { font-size: 2em; padding-bottom: 0.3em; border-bottom: 1px solid #d1d9e0; }
h2 { font-size: 1.5em; padding-bottom: 0.25em; border-bottom: 1px solid #d1d9e0; }
h3 { font-size: 1.25em; }
h4 { font-size: 1em; }
p, blockquote, ul, ol, dl, table, pre {
  margin-top: 0;
  margin-bottom: 16px;
}
a { color: #0969da; text-decoration: none; }
a:hover { text-decoration: underline; }
blockquote {
  margin-left: 0;
  padding: 0.1em 1em;
  color: #59636e;
  border-left: 0.25em solid #d1d9e0;
}
ul, ol { padding-left: 1.8em; }
li + li { margin-top: 0.25em; }
li input[type="checkbox"] {
  margin-right: 0.45em;
  vertical-align: middle;
}
code {
  padding: 0.18em 0.4em;
  margin: 0;
  font-size: 87%;
  background-color: rgba(175, 184, 193, 0.2);
  border-radius: 6px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace;
}
pre {
  padding: 16px;
  overflow: auto;
  font-size: 87%;
  line-height: 1.5;
  background-color: #f6f8fa;
  border: 1px solid #e5e9f0;
  border-radius: 8px;
}
pre code {
  padding: 0;
  margin: 0;
  background: transparent;
  border-radius: 0;
  font-size: 100%;
}
table {
  border-spacing: 0;
  border-collapse: collapse;
  width: 100%;
  overflow: auto;
}
table th, table td {
  padding: 8px 13px;
  border: 1px solid #d1d9e0;
}
table th {
  font-weight: 600;
  background-color: #f6f8fa;
}
table tr:nth-child(2n) {
  background-color: #f9fbfd;
}
hr {
  height: 0.2em;
  padding: 0;
  margin: 24px 0;
  background-color: #d1d9e0;
  border: 0;
}
img {
  max-width: 100%;
  height: auto;
  border-radius: 6px;
}
@media print {
  body { padding: 0; }
}
`,
	},
	"reading": {
		ID:    "reading",
		Label: "优雅阅读",
		CSS: `
:root {
  color-scheme: light;
}
body {
  margin: 0;
  padding: 44px 24px 64px;
  background: #fbfaf7;
  color: #2c2a29;
  font-family: "PingFang SC", "Hiragino Sans GB", "Noto Serif SC", "Songti SC", "Microsoft YaHei", Georgia, serif;
  font-size: 17px;
  line-height: 1.85;
  word-wrap: break-word;
}
.markdown-body {
  max-width: 740px;
  margin: 0 auto;
}
h1, h2, h3, h4, h5, h6 {
  font-family: -apple-system, BlinkMacSystemFont, "PingFang SC", "Microsoft YaHei", sans-serif;
  color: #181615;
  margin-top: 1.6em;
  margin-bottom: 0.6em;
  line-height: 1.35;
}
h1 { font-size: 2.05em; letter-spacing: -0.02em; }
h2 { font-size: 1.45em; border-bottom: 1px solid #e6e1d6; padding-bottom: 0.3em; }
p, blockquote, ul, ol, table, pre { margin-top: 0; margin-bottom: 1.1em; }
a { color: #8c4a27; text-decoration: underline; text-underline-offset: 3px; }
blockquote {
  margin-left: 0;
  padding: 0.6em 1.2em;
  background: #f3efe6;
  border-left: 3px solid #b88b61;
  color: #575049;
  border-radius: 0 6px 6px 0;
}
code {
  padding: 0.15em 0.4em;
  background: #efeae0;
  border-radius: 4px;
  font-size: 0.88em;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}
pre {
  padding: 16px 18px;
  background: #f2ede3;
  border-radius: 8px;
  overflow: auto;
  line-height: 1.55;
}
pre code { background: transparent; padding: 0; }
table { width: 100%; border-collapse: collapse; }
th, td { padding: 9px 12px; border-bottom: 1px solid #dfd9cc; text-align: left; }
th { font-weight: 600; color: #181615; border-bottom: 2px solid #c9c0b0; }
hr { border: 0; height: 1px; background: #e3ddd0; margin: 28px 0; }
img { max-width: 100%; border-radius: 8px; }
`,
	},
	"tech": {
		ID:    "tech",
		Label: "技术文档",
		CSS: `
:root {
  color-scheme: light;
}
body {
  margin: 0;
  padding: 36px 24px 56px;
  background: #f8fafc;
  color: #0f172a;
  font-family: "Inter", -apple-system, BlinkMacSystemFont, "PingFang SC", "Microsoft YaHei", sans-serif;
  font-size: 15.5px;
  line-height: 1.72;
}
.markdown-body {
  max-width: 900px;
  margin: 0 auto;
  background: #ffffff;
  padding: 40px 44px;
  border: 1px solid #e2e8f0;
  border-radius: 12px;
  box-shadow: 0 1px 3px rgba(15, 23, 42, 0.05);
}
h1, h2, h3, h4 {
  color: #0f172a;
  font-weight: 650;
  margin-top: 1.5em;
  margin-bottom: 0.6em;
}
h1 { font-size: 1.9em; border-bottom: 2px solid #2563eb; padding-bottom: 0.35em; margin-top: 0; }
h2 { font-size: 1.4em; border-bottom: 1px solid #e2e8f0; padding-bottom: 0.25em; }
a { color: #2563eb; text-decoration: none; }
a:hover { text-decoration: underline; }
blockquote {
  margin: 0 0 16px;
  padding: 10px 16px;
  background: #eff6ff;
  border-left: 4px solid #2563eb;
  color: #1e3a8a;
  border-radius: 0 6px 6px 0;
}
code {
  padding: 0.18em 0.42em;
  background: #f1f5f9;
  color: #be123c;
  border-radius: 5px;
  font-size: 0.88em;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}
pre {
  padding: 16px;
  background: #0f172a;
  color: #e2e8f0;
  border-radius: 8px;
  overflow: auto;
  line-height: 1.55;
}
pre code { background: transparent; color: inherit; padding: 0; }
table { width: 100%; border-collapse: collapse; margin-bottom: 18px; }
th, td { padding: 9px 12px; border: 1px solid #cbd5e1; }
th { background: #f1f5f9; font-weight: 600; }
hr { border: 0; height: 1px; background: #e2e8f0; margin: 24px 0; }
img { max-width: 100%; border-radius: 6px; }
@media (max-width: 640px) {
  .markdown-body { padding: 22px 18px; }
}
`,
	},
	"dark": {
		ID:    "dark",
		Label: "深色极客",
		CSS: `
:root {
  color-scheme: dark;
}
body {
  margin: 0;
  padding: 36px 24px 56px;
  background: #0d1117;
  color: #e6edf3;
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC", "Microsoft YaHei", sans-serif;
  font-size: 16px;
  line-height: 1.72;
}
.markdown-body {
  max-width: 860px;
  margin: 0 auto;
}
h1, h2, h3, h4, h5, h6 {
  color: #f0f6fc;
  margin-top: 1.5em;
  margin-bottom: 0.65em;
  font-weight: 600;
}
h1, h2 { border-bottom: 1px solid #30363d; padding-bottom: 0.3em; }
a { color: #58a6ff; text-decoration: none; }
a:hover { text-decoration: underline; }
blockquote {
  margin-left: 0;
  padding: 0.2em 1em;
  color: #8b949e;
  border-left: 0.25em solid #3b434b;
}
code {
  padding: 0.18em 0.42em;
  background: rgba(110, 118, 129, 0.35);
  border-radius: 6px;
  font-size: 87%;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}
pre {
  padding: 16px;
  background: #161b22;
  border: 1px solid #30363d;
  border-radius: 8px;
  overflow: auto;
  line-height: 1.55;
}
pre code { background: transparent; padding: 0; }
table { width: 100%; border-collapse: collapse; margin-bottom: 16px; }
th, td { padding: 8px 13px; border: 1px solid #30363d; }
th { background: #161b22; font-weight: 600; }
tr:nth-child(2n) { background: #12171e; }
hr { border: 0; height: 1px; background: #30363d; margin: 24px 0; }
img { max-width: 100%; border-radius: 6px; }
`,
	},
}

// ThemeChoices returns ordered choices for UI and CLI.
func ThemeChoices() []OptionChoice {
	return []OptionChoice{
		{Value: "github", Label: "GitHub 简约"},
		{Value: "reading", Label: "优雅阅读"},
		{Value: "tech", Label: "技术文档"},
		{Value: "dark", Label: "深色极客"},
	}
}

// WrapHTMLDocument wraps a body fragment into a standalone HTML5 document with theme CSS.
func WrapHTMLDocument(title, bodyHTML, themeID string) string {
	theme, ok := builtinThemes[themeID]
	if !ok {
		theme = builtinThemes["github"]
	}
	if strings.TrimSpace(title) == "" {
		title = "Converted Document"
	}
	escapedTitle := stdhtml.EscapeString(title)
	trimmedBody := strings.TrimSpace(bodyHTML)

	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>%s</title>
  <style>%s</style>
</head>
<body>
  <article class="markdown-body">
%s
  </article>
</body>
</html>
`, escapedTitle, strings.TrimSpace(theme.CSS), trimmedBody)
}
