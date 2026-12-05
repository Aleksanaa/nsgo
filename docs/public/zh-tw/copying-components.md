---
title: 複製元件
description: 用 nsgo add 把 chat、file-picker 等元件複製到應用程式中，並保持更新。
group: 元件
order: 53
---

當你需要修改元件而不只是配置它時，把它複製到應用程式裡。複製後它就是你自己的 Go 程式碼。

## 複製元件

```sh
nsgo add -list chat                              # 在 NSGo 內建索引中查詢 chat
nsgo add chat                                    # 將 ui/chat 複製到 components/chat
nsgo add file-picker                             # 將 ui/filepicker 複製到 components/filepicker
nsgo add -dir internal/components/chat chat      # 將 chat 複製到模組內的其他路徑
nsgo add -tests=false file-picker                # 跳過 _test.go 與 testdata/
nsgo add -dry-run -diff chat                     # 預覽計劃及每個檔案的完整內容
```

NSGo 可複製的元件有 `chat`、`code-editor`、`commit-graph`、`diff-view`、`file-picker`、`flow-diagram`、`rich-editor` 和 `terminal`。任何模組都可以在 `nsgo-module.yaml` 中宣告自己的元件，用 `nsgo add <module>#<component>` 複製。

副本放在 `nsgo.yaml` 旁的 `components/<package>`。在 `nsgo.yaml` 中修改目錄：

```yaml
components:
  dir: ui/components
```

`nsgo add` 寫入前會先顯示計劃。它會校驗下載內容、拒絕有風險的程式碼、把匯入改寫為副本的路徑、生成翻譯，並把需要的依賴加入 `go.mod`。

## 檢視你的變更

```sh
nsgo diff                              # 列出每個副本、版本以及是否被修改
nsgo diff chat                         # 輸出本地修改相對記錄版本的統一 diff
nsgo diff components/chat              # 按目錄路徑指定副本
nsgo diff chat@v0.5.0                  # 輸出從記錄版本到 v0.5.0 的統一 diff
nsgo diff chat@upgrade                 # 輸出從記錄版本到最新正式版的統一 diff
nsgo diff -stat chat                   # 按檔案輸出增刪行數（也用於 Apache-2.0 第 4(b) 條標明修改檔案）
nsgo diff -exit-code chat              # 存在差異時以狀態碼 1 退出
```

每個副本都有一個 `nsgo-copy.yaml`，記錄來源，`nsgo diff` 用它比較。

## 更新副本

```sh
nsgo add chat@v0.5.0                  # 按 nsgo-copy.yaml 中的元件名更新
nsgo add chat@upgrade                 # 更新到最新正式版
nsgo add chat@v0.4.0                  # 降級到更早版本（計劃中標為 downgrade）
nsgo add components/chat@v0.5.0       # 當模組記憶體在同名副本時按目錄指定
nsgo add -dry-run chat@v0.5.0         # 預覽逐檔案變更計劃而不寫入磁碟
```

`nsgo add` 會保留你的修改：只有作者變更的檔案會更新，只有你變更的檔案保持不變。雙方都改了同一個檔案時，它會停下而不寫入任何內容；這時手動遷移你的修改：

1. `nsgo diff chat > chat.patch` 儲存你的修改。
2. 撤銷你對沖突檔案的修改。
3. `nsgo add chat@v0.5.0` 獲取新版本。
4. 重新應用程式 `chat.patch`，然後執行 `nsgo diff chat` 和 `nsgo check`。

## 升級 NSGo 時

NSGo 修改 API 後，副本可能無法編譯。升級會破壞副本時，`nsgo add` 會事先警告。副本版本與 `go.mod` 要求的版本不同時，`nsgo check` 會警告；副本編譯失敗時，它會指出是哪個副本，並給出更新命令。

## 許可證

許可證檔案隨副本一起復制，`nsgo build` 會在 `THIRD_PARTY_NOTICES.txt` 中列出副本。對於 `chat` 等 Apache-2.0 元件，請標註你修改過的檔案；`nsgo diff -stat` 會列出它們。
