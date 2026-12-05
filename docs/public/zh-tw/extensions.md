---
title: 擴充命令與外掛
description: 給 nsgo 新增命令，用外掛參與建置，以及執行模組固定的 nsgo。
group: 工具鏈
order: 60
---

## 擴充命令

`X` 不是內建命令時，`nsgo X` 執行擴充命令，就像 git 和 cargo 那樣：

1. 模組 `go.mod` 中名為 `X` 或 `nsgo-X` 的工具，使用模組要求的版本。
2. 否則，`PATH` 上的 `nsgo-X` 程式。

程式庫以一個以命令命名的 Go main 包提供擴充。應用程式用 `go get -tool example.com/maps/cmd/maps@latest` 新增後，執行 `nsgo maps`。`nsgo help` 列出找到的擴充。

## 外掛

外掛參與 `nsgo build`、`dev`、`check` 和 `test`：它可以向建置新增檔案、重新載入自己的檔案，並新增檢查和測試。[NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) 就是一個外掛。把它加入模組，並在 `nsgo.yaml` 中啟用：

```sh
go get -tool github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx
```

```yaml
plugins:
  github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx:
    limits: default
```

`-plugin tsx.limits=default` 為單次執行設定參數。用 `toolplugin` 包編寫外掛，它的 `Handle` 應答 `nsgo` 的 JSON 請求。

## 模組的 nsgo

`go.mod` 固定了專案的 NSGo。在專案裡，已安裝的其他版本 `nsgo` 會執行固定的版本，所以大家建置的結果一致。`nsgo version` 說明執行的是哪一個。`NSGO_NO_DELEGATE=1` 改為執行已安裝的版本。
