(() => {
  "use strict";

  const SAMPLE_MARKDOWN = `# Markdown 转 HTML 离线工具示例

欢迎使用 **文本格式转换器**！本工具完全在本地独立运行，无需联网，内容不会上传到任何外部服务器。

## 核心特性

- 支持 **GFM 扩展语法**：表格、删除线、任务列表、自动链接、脚注[^1]
- 支持 **完整 HTML 文档**（内嵌精美 CSS 主题）与 **仅 HTML 正文片段** 切换
- 默认开启 **XSS 安全过滤**，自动剔除危险脚本与事件属性
- 支持拖拽导入与多文件 **批量转换打包 (.zip)**

### 任务清单

- [x] 解析标准 Markdown 与 GFM 扩展语法
- [x] 支持多款离线排版主题切换
- [x] 一键复制 HTML 或下载 \`.html\` 文件
- [ ] 后续扩展更多文本格式（如 Word / PDF / TXT 等）

### 数据表格

| 特性 | 完整文档模式 | 正文片段模式 |
| :--- | :---: | :--- |
| 包含 \`<!DOCTYPE html>\` | 是 | 否 |
| 内置样式主题 | 是（4 套可选） | 否（便于嵌入博客/CMS） |
| XSS 安全过滤 | 支持 | 支持 |

### 代码示例

\`\`\`go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Markdown to HTML!")
}
\`\`\`

> 提示：你也可以在命令行中直接调用本程序执行批量转换，或双击启动桌面窗口。

[^1]: 这是一条自动编号的 Markdown 脚注示例。
`;

  const state = {
    converterId: "md-to-html",
    outputMode: "full",
    theme: "github",
    title: "",
    sanitize: true,
    hardWraps: false,
    typographer: false,
    autoConvert: true,
    viewTab: "preview", // "preview" | "source"
    currentFilename: "",
    lastOutput: "",
    lastPreviewDoc: "",
    batchFiles: [],
    debounceTimer: null,
  };

  // Elements
  const converterSelect = document.getElementById("converterSelect");
  const mdInput = document.getElementById("mdInput");
  const fileInput = document.getElementById("fileInput");
  const uploadBtn = document.getElementById("uploadBtn");
  const sampleBtn = document.getElementById("sampleBtn");
  const clearBtn = document.getElementById("clearBtn");
  const convertNowBtn = document.getElementById("convertNowBtn");
  const copyBtn = document.getElementById("copyBtn");
  const downloadBtn = document.getElementById("downloadBtn");
  const currentFileNameEl = document.getElementById("currentFileName");

  const themeGroup = document.getElementById("themeGroup");
  const titleGroup = document.getElementById("titleGroup");
  const themeSelect = document.getElementById("themeSelect");
  const titleInput = document.getElementById("titleInput");
  const sanitizeToggle = document.getElementById("sanitizeToggle");
  const hardWrapsToggle = document.getElementById("hardWrapsToggle");
  const typographerToggle = document.getElementById("typographerToggle");
  const autoConvertToggle = document.getElementById("autoConvertToggle");

  const outputModeButtons = document.querySelectorAll("[data-output-mode]");
  const tabPreview = document.getElementById("tabPreview");
  const tabSource = document.getElementById("tabSource");
  const previewPanel = document.getElementById("previewPanel");
  const sourcePanel = document.getElementById("sourcePanel");
  const previewFrame = document.getElementById("previewFrame");
  const htmlSourceCode = document.getElementById("htmlSourceCode");
  const emptyOutput = document.getElementById("emptyOutput");
  const fragmentNotice = document.getElementById("fragmentNotice");

  const inputStats = document.getElementById("inputStats");
  const outputStats = document.getElementById("outputStats");
  const securityStatus = document.getElementById("securityStatus");

  const dropZone = document.getElementById("dropZone");
  const dropOverlay = document.getElementById("dropOverlay");

  // Batch modal elements
  const batchBtn = document.getElementById("batchBtn");
  const batchModal = document.getElementById("batchModal");
  const closeBatchModal = document.getElementById("closeBatchModal");
  const batchDropArea = document.getElementById("batchDropArea");
  const batchFileInput = document.getElementById("batchFileInput");
  const batchFileList = document.getElementById("batchFileList");
  const batchSummary = document.getElementById("batchSummary");
  const clearBatchBtn = document.getElementById("clearBatchBtn");
  const runBatchBtn = document.getElementById("runBatchBtn");

  const toastEl = document.getElementById("toast");
  let toastTimer = null;

  function showToast(message) {
    toastEl.textContent = message;
    toastEl.classList.remove("hidden");
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => {
      toastEl.classList.add("hidden");
    }, 2400);
  }

  function currentOptions() {
    return {
      outputMode: state.outputMode,
      theme: state.theme,
      title: state.title,
      sanitize: state.sanitize,
      hardWraps: state.hardWraps,
      typographer: state.typographer,
    };
  }

  function updateInputStatsLocal() {
    const text = mdInput.value;
    const chars = Array.from(text).length;
    const lines = text === "" ? 0 : text.split(/\r?\n/).length;
    inputStats.textContent = `${lines} 行 · ${chars} 字符`;
  }

  function syncOptionUI() {
    outputModeButtons.forEach((btn) => {
      btn.classList.toggle("active", btn.dataset.outputMode === state.outputMode);
    });
    const isFull = state.outputMode === "full";
    themeGroup.classList.toggle("is-disabled", !isFull);
    titleGroup.classList.toggle("is-disabled", !isFull);
    fragmentNotice.classList.toggle("hidden", isFull || !state.lastOutput);

    if (state.sanitize) {
      securityStatus.textContent = "已启用 XSS 安全过滤";
      securityStatus.className = "status-badge status-safe";
    } else {
      securityStatus.textContent = "原始 HTML 模式（未过滤）";
      securityStatus.className = "status-badge status-warn";
    }
  }

  function switchViewTab(tab) {
    state.viewTab = tab;
    const isPreview = tab === "preview";
    tabPreview.classList.toggle("active", isPreview);
    tabPreview.setAttribute("aria-selected", String(isPreview));
    tabSource.classList.toggle("active", !isPreview);
    tabSource.setAttribute("aria-selected", String(!isPreview));
    previewPanel.classList.toggle("hidden", !isPreview);
    sourcePanel.classList.toggle("hidden", isPreview);
  }

  async function convertNow() {
    const input = mdInput.value;
    if (!input.trim()) {
      state.lastOutput = "";
      state.lastPreviewDoc = "";
      htmlSourceCode.textContent = "";
      previewFrame.srcdoc = "";
      emptyOutput.classList.remove("hidden");
      fragmentNotice.classList.add("hidden");
      outputStats.textContent = "输出 0 字符 · 耗时 0 ms";
      return;
    }

    try {
      const res = await fetch("/api/convert", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          converterId: state.converterId,
          input,
          filename: state.currentFilename,
          options: currentOptions(),
        }),
      });

      const data = await res.json();
      if (!res.ok) {
        showToast(data.error || "转换失败");
        return;
      }

      state.lastOutput = data.output || "";
      htmlSourceCode.textContent = state.lastOutput;
      emptyOutput.classList.add("hidden");

      if (state.outputMode === "full") {
        state.lastPreviewDoc = state.lastOutput;
        previewFrame.srcdoc = state.lastPreviewDoc;
      } else {
        // Request a full-styled preview document when output is fragment, without changing copied/downloaded output.
        const previewRes = await fetch("/api/convert", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            converterId: state.converterId,
            input,
            filename: state.currentFilename,
            options: { ...currentOptions(), outputMode: "full" },
          }),
        });
        const previewData = await previewRes.json();
        previewFrame.srcdoc = previewRes.ok ? (previewData.output || state.lastOutput) : state.lastOutput;
      }

      const st = data.stats || {};
      inputStats.textContent = `${st.inputLines ?? 0} 行 · ${st.inputWords ?? 0} 词 · ${st.inputChars ?? 0} 字符`;
      outputStats.textContent = `输出 ${st.outputChars ?? 0} 字符 · 耗时 ${st.durationMs ?? 0} ms`;
      syncOptionUI();
    } catch (err) {
      showToast("本地转换服务通信异常");
    }
  }

  function scheduleConvert() {
    updateInputStatsLocal();
    if (!state.autoConvert) return;
    clearTimeout(state.debounceTimer);
    state.debounceTimer = setTimeout(convertNow, 120);
  }

  async function loadSingleFile(file) {
    if (!file) return;
    try {
      const content = await file.text();
      state.currentFilename = file.name;
      currentFileNameEl.textContent = file.name;
      currentFileNameEl.classList.remove("hidden");
      mdInput.value = content;
      await convertNow();
      showToast(`已导入 ${file.name}`);
    } catch (err) {
      showToast("读取文件失败");
    }
  }

  function buildDownloadFilename() {
    if (state.currentFilename) {
      return state.currentFilename.replace(/\.[^/.]+$/, "") + ".html";
    }
    return "converted.html";
  }

  async function copyHTML() {
    if (!state.lastOutput) {
      showToast("当前没有可复制的 HTML 内容");
      return;
    }
    try {
      await navigator.clipboard.writeText(state.lastOutput);
      showToast("已复制 HTML 到剪贴板");
    } catch {
      const ta = document.createElement("textarea");
      ta.value = state.lastOutput;
      document.body.appendChild(ta);
      ta.select();
      document.execCommand("copy");
      ta.remove();
      showToast("已复制 HTML 到剪贴板");
    }
  }

  function downloadHTML() {
    if (!state.lastOutput) {
      showToast("当前没有可下载的 HTML 内容");
      return;
    }
    const blob = new Blob([state.lastOutput], { type: "text/html;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = buildDownloadFilename();
    document.body.appendChild(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(url);
    showToast(`已导出 ${a.download}`);
  }

  // Batch modal logic
  function renderBatchList() {
    batchFileList.innerHTML = "";
    state.batchFiles.forEach((item, idx) => {
      const li = document.createElement("li");
      li.className = "batch-item";

      const left = document.createElement("div");
      const nameSpan = document.createElement("strong");
      nameSpan.textContent = item.filename;
      const sizeSpan = document.createElement("span");
      sizeSpan.className = "batch-item-meta";
      sizeSpan.textContent = `${(item.size / 1024).toFixed(1)} KB`;
      left.append(nameSpan, sizeSpan);

      const rmBtn = document.createElement("button");
      rmBtn.type = "button";
      rmBtn.className = "batch-remove";
      rmBtn.innerHTML = "&times;";
      rmBtn.title = "移除";
      rmBtn.addEventListener("click", () => {
        state.batchFiles.splice(idx, 1);
        renderBatchList();
      });

      li.append(left, rmBtn);
      batchFileList.appendChild(li);
    });

    const count = state.batchFiles.length;
    batchSummary.textContent = count > 0 ? `已选择 ${count} 个文件` : "尚未选择文件";
    runBatchBtn.disabled = count === 0;
  }

  async function addBatchFiles(fileList) {
    const files = Array.from(fileList || []);
    for (const file of files) {
      const content = await file.text();
      state.batchFiles.push({
        filename: file.name,
        size: file.size,
        content,
      });
    }
    renderBatchList();
  }

  async function runBatchDownload() {
    if (state.batchFiles.length === 0) return;
    runBatchBtn.disabled = true;
    runBatchBtn.textContent = "正在打包...";
    try {
      const res = await fetch("/api/batch-zip", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          converterId: state.converterId,
          options: currentOptions(),
          files: state.batchFiles.map((f) => ({ filename: f.filename, content: f.content })),
        }),
      });
      if (!res.ok) {
        const errData = await res.json().catch(() => ({}));
        showToast(errData.error || "批量转换失败");
        return;
      }
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = "converted_html.zip";
      document.body.appendChild(a);
      a.click();
      a.remove();
      URL.revokeObjectURL(url);
      showToast(`已导出 ${state.batchFiles.length} 个 HTML 文件到 converted_html.zip`);
      batchModal.classList.add("hidden");
    } catch {
      showToast("批量转换失败");
    } finally {
      runBatchBtn.textContent = "转换并下载 ZIP";
      runBatchBtn.disabled = state.batchFiles.length === 0;
    }
  }

  // Event bindings
  mdInput.addEventListener("input", scheduleConvert);
  mdInput.addEventListener("keydown", (e) => {
    if (e.key === "Tab") {
      e.preventDefault();
      const start = mdInput.selectionStart;
      const end = mdInput.selectionEnd;
      mdInput.value = mdInput.value.substring(0, start) + "  " + mdInput.value.substring(end);
      mdInput.selectionStart = mdInput.selectionEnd = start + 2;
      scheduleConvert();
    }
  });

  uploadBtn.addEventListener("click", () => fileInput.click());
  fileInput.addEventListener("change", (e) => {
    const file = e.target.files?.[0];
    if (file) loadSingleFile(file);
    fileInput.value = "";
  });

  sampleBtn.addEventListener("click", () => {
    state.currentFilename = "sample.md";
    currentFileNameEl.textContent = "sample.md";
    currentFileNameEl.classList.remove("hidden");
    mdInput.value = SAMPLE_MARKDOWN;
    convertNow();
    showToast("已加载示例文档");
  });

  clearBtn.addEventListener("click", () => {
    state.currentFilename = "";
    currentFileNameEl.textContent = "";
    currentFileNameEl.classList.add("hidden");
    mdInput.value = "";
    updateInputStatsLocal();
    convertNow();
  });

  convertNowBtn.addEventListener("click", convertNow);
  copyBtn.addEventListener("click", copyHTML);
  downloadBtn.addEventListener("click", downloadHTML);

  outputModeButtons.forEach((btn) => {
    btn.addEventListener("click", () => {
      state.outputMode = btn.dataset.outputMode;
      syncOptionUI();
      convertNow();
    });
  });

  themeSelect.addEventListener("change", () => {
    state.theme = themeSelect.value;
    convertNow();
  });

  titleInput.addEventListener("input", () => {
    state.title = titleInput.value;
    scheduleConvert();
  });

  sanitizeToggle.addEventListener("change", () => {
    state.sanitize = sanitizeToggle.checked;
    syncOptionUI();
    convertNow();
  });

  hardWrapsToggle.addEventListener("change", () => {
    state.hardWraps = hardWrapsToggle.checked;
    convertNow();
  });

  typographerToggle.addEventListener("change", () => {
    state.typographer = typographerToggle.checked;
    convertNow();
  });

  autoConvertToggle.addEventListener("change", () => {
    state.autoConvert = autoConvertToggle.checked;
  });

  tabPreview.addEventListener("click", () => switchViewTab("preview"));
  tabSource.addEventListener("click", () => switchViewTab("source"));

  // Drag & Drop single file
  let dragDepth = 0;
  dropZone.addEventListener("dragenter", (e) => {
    e.preventDefault();
    dragDepth++;
    dropOverlay.classList.remove("hidden");
  });
  dropZone.addEventListener("dragover", (e) => e.preventDefault());
  dropZone.addEventListener("dragleave", () => {
    dragDepth = Math.max(0, dragDepth - 1);
    if (dragDepth === 0) dropOverlay.classList.add("hidden");
  });
  dropZone.addEventListener("drop", (e) => {
    e.preventDefault();
    dragDepth = 0;
    dropOverlay.classList.add("hidden");
    const file = e.dataTransfer?.files?.[0];
    if (file) loadSingleFile(file);
  });

  // Batch modal events
  batchBtn.addEventListener("click", () => batchModal.classList.remove("hidden"));
  closeBatchModal.addEventListener("click", () => batchModal.classList.add("hidden"));
  batchModal.addEventListener("click", (e) => {
    if (e.target === batchModal) batchModal.classList.add("hidden");
  });
  batchDropArea.addEventListener("click", () => batchFileInput.click());
  batchFileInput.addEventListener("change", (e) => {
    addBatchFiles(e.target.files);
    batchFileInput.value = "";
  });
  batchDropArea.addEventListener("dragover", (e) => {
    e.preventDefault();
    batchDropArea.classList.add("dragover");
  });
  batchDropArea.addEventListener("dragleave", () => batchDropArea.classList.remove("dragover"));
  batchDropArea.addEventListener("drop", (e) => {
    e.preventDefault();
    batchDropArea.classList.remove("dragover");
    addBatchFiles(e.dataTransfer?.files);
  });
  clearBatchBtn.addEventListener("click", () => {
    state.batchFiles = [];
    renderBatchList();
  });
  runBatchBtn.addEventListener("click", runBatchDownload);

  // Shortcuts
  document.addEventListener("keydown", (e) => {
    if ((e.ctrlKey || e.metaKey) && e.key === "Enter") {
      e.preventDefault();
      convertNow();
    } else if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "s") {
      e.preventDefault();
      downloadHTML();
    }
  });

  // Load converter registry dynamically (extensible for future formats)
  async function initConverters() {
    try {
      const res = await fetch("/api/converters");
      if (!res.ok) return;
      const data = await res.json();
      const list = data.converters || [];
      if (list.length > 0) {
        converterSelect.innerHTML = "";
        list.forEach((c) => {
          const opt = document.createElement("option");
          opt.value = c.id;
          opt.textContent = c.name;
          converterSelect.appendChild(opt);
        });
        state.converterId = list[0].id;
      }
    } catch {
      // keep default
    }
  }

  // Heartbeat & graceful shutdown for standalone desktop mode
  setInterval(() => {
    fetch("/api/heartbeat", { method: "POST" }).catch(() => {});
  }, 3000);

  window.addEventListener("pagehide", () => {
    navigator.sendBeacon("/api/shutdown");
  });

  syncOptionUI();
  updateInputStatsLocal();
  initConverters();
})();
