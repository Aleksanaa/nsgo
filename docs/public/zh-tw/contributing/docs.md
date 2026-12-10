---
title: 文件與網站
description: 編寫和翻譯一頁文件，執行網站，並讓智慧體的技能保持最新。
group: 參與貢獻
order: 113
---

## 一個頁面

這些文件就是 `docs/public/` 中的 Markdown，在 GitHub 上也能直接閱讀。每種語言的目錄都與 `en/` 按路徑一一對應；某種語言缺少的頁面會顯示英文版並附上提示。每個頁面以 front matter 開頭：

```yaml
---
title: Testing
description: Test an app the way a user uses it, headless or in a native window.
group: Toolchain
order: 56
---
```

- `group` 是頁面在側欄中的分組，用頁面自己的語言書寫，`order` 決定它的位置。分組按讀者的上手順序排列：入門教程、核心概念、元件、工具鏈、平台功能、建置與發佈，然後是撰寫元件和參與專案。沒有分組的頁面（比如簡介）排在它們前面。
- 版面配置會顯示標題和描述，所以正文從 `##` 開始。

頁面之間用相對的 `.md` 連結（`[測試](testing.md#在平台上執行)`），網站會把它們轉換成自己的 URL。每個頁面只回答一個問題；NSGo 內部如何工作留在 `docs/architecture/` 中。

## 寫一個頁面

讀者是帶著手頭的任務來掃讀的，所以頁面先給大多數人需要的內容，其餘的往後放：

1. **常見情況在前**。開頭用一兩句話交代背景，緊跟最短的可用命令或程式碼；試驗性的功能或必需的前提也在這裡說明。
2. **一節一個任務**。每個 `##` 按讀者想做的事命名（“預覽與上傳”），先用一句話說明它做什麼，再給程式碼，然後是簡短的要點。
3. **多用表格和清單，少用大段文字**來列選項、平台、限制和各平台的支援情況。一個段落只講一件事，幾句話即可。
4. **簡短、平實**。用短句和日常用語，刪掉讀者不會想念的內容。工具的判斷規則、時間限制和少見的邊界情況，留在 `docs/architecture/`、程式碼註釋和技能裡。

一個頁面講了讀者會分開查詢的兩件事時就拆開，比如小程式和小遊戲。其他頁面、技能或 README 連結到的標題要保留。

## 網站

nsgo.dev 的原始碼在 [nsgo-website](https://github.com/nsgo-dev/nsgo-website)，它建置時從本儲存庫讀取 `docs/public/`、`benchmark/results/`、`examples/gallery` 和 `examples/previews`。在這裡合併改動不會發佈網站，要由維護者手動執行 [Website workflow](https://github.com/nsgo-dev/nsgo-website/actions/workflows/website.yml)。要自己執行網站，需要 [Bun](https://bun.com) 1.4 或更新版本：

```sh
git clone https://github.com/nsgo-dev/nsgo-website
cd nsgo-website/source
bun install
bun run dev    # 訪問 http://localhost:4321/
bun run build  # 型別檢查並構建，與部署時相同
```

把 `NSGO_WEBSITE_REPOS` 設為一個資料夾，其中的 `<folder>/nsgo-dev/nsgo` 是你的檢出，就能看到自己的改動，而不是 `main` 的內容。網站如何建置和發佈，見它的 [README](https://github.com/nsgo-dev/nsgo-website#readme)。

## 面向智慧體

網站還為語言模型發佈英文頁面：`/llms.txt` 列出它們，`/llms-full.txt` 包含全部頁面，`/docs/<page>.md` 是單個頁面，連結都是絕對地址，程式碼塊去掉了標記（[`llms.ts`](https://github.com/nsgo-dev/nsgo-website/blob/main/source/src/lib/llms.ts)）。它們隨頁面自動更新，無需額外步驟。

`skills/nsgo/` 是智慧體用 `bunx skills add nsgo-dev/nsgo` 安裝的技能：`SKILL.md` 寫應用程式要遵循的規則，`references/` 在任務需要時閱讀。當應用程式的寫法、工具的命令、測試或打包發生變化時，在同一個變更中和文件一起更新它；只寫智慧體必須遵循的內容，其餘連結到文件。`go tool nsgo test -run TestSkills .` 檢查它的 front matter、連結以及其中提到的每個 NSGo 名稱。
