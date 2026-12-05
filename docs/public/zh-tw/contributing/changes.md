---
title: 提交變更
description: 給 NSGo 提交拉取請求需要什麼：每個後端、測試、文件和更新日誌。
group: 參與貢獻
order: 112
---

## 開始之前

比修復更大的變更，請先開 issue 或討論，事先就設計達成一致。待定問題在 [ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md#open-questions) 中決定。

## 每個後端

一個後端的變更通常也屬於其他後端。請在每個目標上完成，或在[路線圖](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md)中記錄缺口。

## 檢查

```sh
go tool nsgo check   # 檢查所有包
go tool nsgo test    # 執行所有包的測試
```

為你的變更新增測試，並在涉及的平台上執行[線上體驗應用程式](../contributing.md#線上體驗應用程式)。用 `gofmt` 格式化；未格式化的檔案會讓 CI 失敗。

## 拉取請求

1. 用 Conventional Commit 的格式寫標題，比如 `fix(linux): keep the caret after a paste`；它會成為合併後的提交資訊。
2. 填寫模板：涉及的目標、變更前後的截圖、執行過的檢查。
3. 填寫 `Local CI` 塊：你推送的提交、它所基於的 `main` 提交、每條命令及其退出碼（寫作 `→ N`）、結果，以及本地執行覆蓋不到的內容。

機器人會根據這個塊給拉取請求打上 `local-ci-pass`、`local-ci-fail` 或 `local-ci-skipped` 標籤。是否合併仍由必需的檢查決定。

## 文件與更新日誌

- 更新事實發生變化的文件：NSGo 的工作原理在 `docs/architecture/`，應用程式的用法在 `docs/public/`（[文件與網站](docs.md)）。
- 保持 `README.md` 和 `docs/readme/README.zh-CN.md` 內容一致。
- 使用者能看到的變更寫成一行，比如 `(#12 by @you)`，放在 `changelog.d/` 中單獨的檔案裡，歸到對應的標題下，比如 `### Fixed`（[格式](https://github.com/nsgo-dev/nsgo/blob/main/changelog.d/README.md)）。
- 需要應用程式修改程式碼的變更放在 `### Breaking` 下，並說明如何更新。
