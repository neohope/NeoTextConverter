# NeoTextConverter · 文本格式转换器

<p align="left">
  <img src="assets/preview.png" alt="NeoTextConverter Icon" width="84" />
</p>

一个**离线独立运行**的桌面文本格式转换工具（单文件可执行程序），当前已完成 **Markdown → HTML** 转换通道，并基于可扩展的转换器注册表架构设计，便于后续平滑扩展更多格式转换能力。

## 核心特性

- **完全离线独立**：使用 Go 编译为单个 `.exe` 可执行文件，前端界面通过 `//go:embed` 内嵌，数据仅在本地处理，不上传至任何外部服务器。
- **原生桌面窗口 + 自动生命周期**：在 Windows 上通过原生 WebView2 宿主窗口运行，关闭窗口后自动释放本地端口并退出进程（无 WebView2 环境时自动回退至浏览器模式）。
- **Markdown（GFM）高保真转换**：基于 `goldmark` 支持标题自动 ID、表格、任务列表复选框、删除线、自动链接、代码块、脚注与定义列表，并自动处理 Windows UTF-8 BOM 与 CRLF 换行。
- **防 XSS 安全过滤**：默认启用 `bluemonday` 安全策略，自动剔除 `<script>`、事件属性和危险链接，同时保留 `<kbd>`、`<details>`、任务复选框等安全标签。
- **双输出模式与 4 套离线样式主题**：
  - 支持「**完整 HTML 文档（含内嵌 CSS）**」与「**仅 HTML 正文片段**」一键切换。
  - 内置 `GitHub 简约`（`github`）、`优雅阅读`（`reading`）、`技术文档`（`tech`）、`深色极客`（`dark`）四套主题。
- **桌面交互与批量转换**：
  - 支持文件拖拽上传、实时自动转换、渲染预览 / HTML 源代码双视图、一键复制与下载 `.html`。
  - 支持多文件批量转换并打包导出为 `converted_html.zip`。
  - 支持 CLI 命令行与快捷拖放转换。

---

## 快速使用

### 1. 桌面图形界面（推荐）
直接双击运行 `TextConverter.exe` 即可打开独立桌面窗口。

### 2. 快捷拖放转换
在 Windows 资源管理器中将任意 `.md` / `.markdown` 文件直接拖放到 `TextConverter.exe` 图标上，将在源文件同目录自动生成同名 `.html` 文件。

### 3. 命令行模式（CLI）

```powershell
# 查看帮助
TextConverter.exe --help

# 单文件转换（指定输出文件与主题）
TextConverter.exe convert README.md -o README.html -theme tech

# 输出仅 HTML 正文片段（不含 <html> 与样式外壳）
TextConverter.exe convert article.md -mode fragment -o snippet.html

# 批量转换整个目录下的 Markdown 文件到指定目录
TextConverter.exe convert ./docs -d ./dist -theme github

# 以本地 HTTP 服务模式启动（不自动退出）
TextConverter.exe --server --port 8080
```

#### 常用转换参数

| 参数 | 默认值 | 说明 |
| :--- | :--- | :--- |
| `-o <path>` | 同目录同名 `.html` | 指定单个输出文件路径 |
| `-d <dir>` | 同源文件目录 | 批量转换输出目录 |
| `-mode` | `full` | 输出模式：`full`（完整网页）\| `fragment`（正文片段） |
| `-theme` | `github` | 样式主题：`github` \| `reading` \| `tech` \| `dark` |
| `-title` | 自动识别首个 `#` 标题 | 自定义完整 HTML 文档的 `<title>` |
| `-no-sanitize` | `false` | 关闭 XSS 安全过滤（输出原始 HTML） |
| `-hard-wraps` | `false` | 将单个换行直接渲染为 `<br>` |
| `-typographer` | `false` | 启用智能排版标点替换 |

---

## 目录结构

```text
NeoTextConverter/
├── main.go                       # 程序入口（桌面模式 / CLI 模式 / HTTP 服务模式）
├── assets/
│   ├── app.ico                   # 多分辨率 Windows 应用图标 (16~256px)
│   └── preview.png               # 图标预览图
├── frontend/                     # 内嵌前端界面 (//go:embed)
│   ├── index.html
│   ├── style.css
│   ├── app.js
│   └── favicon.svg
├── internal/
│   ├── converter/                # 可扩展格式转换核心层
│   │   ├── registry.go           # Converter 接口与格式注册表
│   │   ├── md2html.go            # Markdown → HTML 实现
│   │   ├── themes.go             # 内置离线 HTML 排版主题
│   │   └── md2html_test.go
│   ├── desktop/                  # 桌面窗口宿主与控制台桥接
│   │   ├── launch_windows.go     # WebView2 原生窗口 + 浏览器兜底
│   │   └── launch_other.go
│   └── server/                   # 本地 HTTP API 与 ZIP 批量打包服务
│       ├── server.go
│       └── server_test.go
├── tools/
│   └── genicon.go                # 零依赖多尺寸 ICO 图标生成器
└── winres/
    └── winres.json               # Windows 图标、PerMonitorV2 清单与版本资源配置
```

---

## 从源码构建与测试

环境要求：**Go 1.24+**（纯 Go 实现，无需 GCC / CGo）。

```powershell
# 1. 运行单元测试
go test -v ./...

# 2. （可选）重新生成应用图标与 Windows 资源文件 (.syso)
go run tools/genicon.go
go run github.com/tc-hib/go-winres@latest make --arch amd64

# 3. 编译 Windows 独立桌面程序（无黑框控制台）
go build -ldflags="-s -w -H windowsgui" -o TextConverter.exe .
```

---

## 扩展新的文本格式

`internal/converter/registry.go` 定义了统一的 `Converter` 接口：

```go
type Converter interface {
    Info() ConverterInfo
    Convert(ctx context.Context, req ConvertRequest) (ConvertResult, error)
}
```

新增格式转换（例如 `Markdown → DOCX`、`HTML → Markdown` 或 `JSON ↔ YAML`）只需：
1. 在 `internal/converter/` 下实现 `Converter` 接口及 `OptionsSchema`；
2. 在 `main.go` 中通过 `registry.Register(...)` 注册该转换器；
3. 前端界面会自动从 `/api/converters` 拉取已注册的转换通道。

---

## 开源协议

本项目基于 [MIT License](LICENSE) 开源。
