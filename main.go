package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"textconverter/internal/converter"
	"textconverter/internal/desktop"
	"textconverter/internal/server"
)

//go:embed frontend/*
var embeddedFrontend embed.FS

func main() {
	desktop.AttachParentConsole()

	registry := converter.NewRegistry()
	if err := registry.Register(converter.NewMarkdownToHTMLConverter()); err != nil {
		fmt.Fprintf(os.Stderr, "初始化转换器失败: %v\n", err)
		os.Exit(1)
	}

	args := os.Args[1:]
	if len(args) > 0 {
		switch args[0] {
		case "-h", "--help", "help":
			printUsage()
			return
		case "convert":
			if err := runCLI(registry, args[1:]); err != nil {
				fmt.Fprintf(os.Stderr, "错误: %v\n", err)
				os.Exit(1)
			}
			return
		case "--server":
			runServerMode(registry, args[1:])
			return
		default:
			// Support dragging a .md file directly onto TextConverter.exe
			if !strings.HasPrefix(args[0], "-") {
				if err := runCLI(registry, args); err != nil {
					fmt.Fprintf(os.Stderr, "错误: %v\n", err)
					os.Exit(1)
				}
				return
			}
		}
	}

	runDesktopMode(registry)
}

func runDesktopMode(registry *converter.Registry) {
	frontendFS, err := fs.Sub(embeddedFrontend, "frontend")
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载内嵌界面失败: %v\n", err)
		os.Exit(1)
	}

	// Start with autoShutdown=false; if we fall back to external browser, enable heartbeat/idle shutdown.
	srv := server.New(registry, frontendFS, false)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Fprintf(os.Stderr, "监听本地端口失败: %v\n", err)
		os.Exit(1)
	}

	httpServer := &http.Server{
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		_ = httpServer.Serve(ln)
	}()

	url := fmt.Sprintf("http://%s", ln.Addr().String())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Primary path on Windows: native WebView2 window owned directly by this process.
	usedNative, winErr := desktop.RunWindow(url, "文本格式转换器 · Markdown 转 HTML")
	if !usedNative {
		// Fallback path: open in browser/Edge app window and monitor heartbeat/shutdown.
		srv.EnableAutoShutdown()
		srv.StartIdleMonitor(ctx, 25*time.Second)
		if openErr := desktop.OpenInBrowser(url); openErr != nil {
			fmt.Fprintf(os.Stderr, "启动窗口失败 (%v / %v)，请手动访问 %s\n", winErr, openErr, url)
		}
		select {
		case <-ctx.Done():
		case <-srv.ShutdownChan():
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdownCtx)
}

func runServerMode(registry *converter.Registry, args []string) {
	fsFlags := flag.NewFlagSet("server", flag.ExitOnError)
	port := fsFlags.Int("port", 8080, "HTTP 服务端口")
	_ = fsFlags.Parse(args)

	frontendFS, err := fs.Sub(embeddedFrontend, "frontend")
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载内嵌界面失败: %v\n", err)
		os.Exit(1)
	}

	srv := server.New(registry, frontendFS, false)
	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	fmt.Printf("文本格式转换器服务已启动: http://%s\n按 Ctrl+C 退出\n", addr)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
	}()

	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Fprintf(os.Stderr, "服务运行出错: %v\n", err)
		os.Exit(1)
	}
}

func runCLI(registry *converter.Registry, args []string) error {
	fsFlags := flag.NewFlagSet("convert", flag.ContinueOnError)
	convID := fsFlags.String("type", "md-to-html", "转换类型 ID")
	outFile := fsFlags.String("o", "", "输出文件路径（仅单文件时生效）")
	outDir := fsFlags.String("d", "", "输出目录路径（批量转换时生效）")
	outputMode := fsFlags.String("mode", "full", "输出模式: full | fragment")
	theme := fsFlags.String("theme", "github", "样式主题: github | reading | tech | dark")
	title := fsFlags.String("title", "", "自定义 HTML 文档标题")
	noSanitize := fsFlags.Bool("no-sanitize", false, "关闭 XSS 安全过滤")
	hardWraps := fsFlags.Bool("hard-wraps", false, "开启硬换行 (<br>)")
	typographer := fsFlags.Bool("typographer", false, "开启智能标点替换")

	if err := fsFlags.Parse(reorderFlagArgs(args, map[string]bool{
		"type":  true,
		"o":     true,
		"d":     true,
		"mode":  true,
		"theme": true,
		"title": true,
	})); err != nil {
		return err
	}

	inputs := fsFlags.Args()
	if len(inputs) == 0 {
		return fmt.Errorf("请指定至少一个输入文件或目录，使用 --help 查看用法")
	}

	conv, ok := registry.Get(*convID)
	if !ok {
		return fmt.Errorf("不支持的转换类型: %s", *convID)
	}

	files, err := collectInputFiles(inputs)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("未找到可转换的 Markdown 文件")
	}
	if *outFile != "" && len(files) > 1 {
		return fmt.Errorf("-o 仅支持单个输入文件；多文件请使用 -d 指定输出目录")
	}
	if *outDir != "" {
		if err := os.MkdirAll(*outDir, 0o755); err != nil {
			return fmt.Errorf("创建输出目录失败: %w", err)
		}
	}

	opts := map[string]any{
		"outputMode":  *outputMode,
		"theme":       *theme,
		"title":       *title,
		"sanitize":    !*noSanitize,
		"hardWraps":   *hardWraps,
		"typographer": *typographer,
	}

	for _, srcPath := range files {
		raw, err := os.ReadFile(srcPath)
		if err != nil {
			return fmt.Errorf("读取 %s 失败: %w", srcPath, err)
		}

		res, err := conv.Convert(context.Background(), converter.ConvertRequest{
			Input:    string(raw),
			Filename: filepath.Base(srcPath),
			Options:  opts,
		})
		if err != nil {
			return fmt.Errorf("转换 %s 失败: %w", srcPath, err)
		}

		targetPath := *outFile
		if targetPath == "" {
			stem := strings.TrimSuffix(filepath.Base(srcPath), filepath.Ext(srcPath))
			if *outDir != "" {
				targetPath = filepath.Join(*outDir, stem+res.FileExt)
			} else {
				targetPath = filepath.Join(filepath.Dir(srcPath), stem+res.FileExt)
			}
		}

		if err := os.WriteFile(targetPath, []byte(res.Output), 0o644); err != nil {
			return fmt.Errorf("写入 %s 失败: %w", targetPath, err)
		}
		fmt.Printf("[OK] %s -> %s (%d ms)\n", srcPath, targetPath, res.Stats.DurationMs)
	}

	return nil
}

// reorderFlagArgs moves flags ahead of positional arguments so both
// `convert -o out.html in.md` and `convert in.md -o out.html` work naturally.
func reorderFlagArgs(args []string, valueFlags map[string]bool) []string {
	var flags, positional []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") && a != "-" {
			flags = append(flags, a)
			name := strings.TrimLeft(a, "-")
			if !strings.Contains(name, "=") && valueFlags[name] && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		positional = append(positional, a)
	}
	return append(flags, positional...)
}

func collectInputFiles(inputs []string) ([]string, error) {
	var result []string
	for _, p := range inputs {
		info, err := os.Stat(p)
		if err != nil {
			return nil, fmt.Errorf("无法访问 %s: %w", p, err)
		}
		if !info.IsDir() {
			result = append(result, p)
			continue
		}
		entries, err := os.ReadDir(p)
		if err != nil {
			return nil, fmt.Errorf("读取目录 %s 失败: %w", p, err)
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			ext := strings.ToLower(filepath.Ext(entry.Name()))
			if ext == ".md" || ext == ".markdown" || ext == ".mdown" {
				result = append(result, filepath.Join(p, entry.Name()))
			}
		}
	}
	return result, nil
}

func printUsage() {
	fmt.Println(`文本格式转换器 (TextConverter) - 离线独立运行程序

用法:
  TextConverter.exe                        启动独立桌面图形界面
  TextConverter.exe <file.md>              直接将指定 Markdown 转换为同名 .html
  TextConverter.exe convert [选项] <文件或目录...>
  TextConverter.exe --server [--port 8080] 以本地 HTTP 服务模式启动

常用选项 (convert):
  -o <path>         指定单个输出文件路径
  -d <dir>          指定批量输出目录
  -mode <mode>      输出模式: full (完整网页，默认) | fragment (仅正文片段)
  -theme <name>     样式主题: github (默认) | reading | tech | dark
  -title <text>     自定义 HTML 文档标题
  -no-sanitize      关闭 XSS 安全过滤
  -hard-wraps       开启硬换行 (<br>)
  -typographer      开启智能标点替换`)
}
