---
title: 程式庫
description: 用 nsgo add 和 nsgo remove 新增和移除 Go 程式庫。
group: 工具鏈
order: 57
---

## 新增程式庫

`nsgo add` 就是先顯示計劃的 `go get`：

```sh
nsgo add -list                           # 列出 NSGo 內建索引中的庫和元件
nsgo add -list icons flags               # 不區分大小寫地按詞在名稱、簡介和標籤中篩選
nsgo add media                           # 從 NSGo 內建索引解析短名稱
nsgo add github.com/acme/chart           # 最新的正式版本，go.mod 已有它時保持不變
nsgo add github.com/acme/chart@v1.3.0    # 這個版本，即使低於 go.mod 中的版本
nsgo add -dry-run github.com/acme/chart  # 只列印計劃，什麼也不寫
```

計劃會顯示每個模組的版本、所有者和許可證、它的原生函式庫，以及 `go.mod` 和 `go.sum` 將要寫入的內容：

```text
github.com/acme/chart
  module     github.com/acme/chart v1.3.0, published 2026-11-20
  owner      github.com/acme, the first module from it in go.mod
  licenses   github.com/acme/chart: MIT
             example.com/units: MIT
  next       import "github.com/acme/chart"

example.com/hello
  go.mod     + require github.com/acme/chart v1.3.0 // indirect
             + require example.com/units v1.0.0 // indirect
             ~ require github.com/nsgo-dev/nsgo v0.4.0 => v0.4.2, a release
  go.sum     + 6 lines
  tools      go tool nsgo then runs v0.4.2, and so does an installed nsgo here
Apply these changes? [y/N]
```

- 寫入前會詢問；`-y` 直接應用程式。
- `media` 這樣的短名稱來自 NSGo 的內建索引。
- 它會拒絕許可證不符合應用程式 `licenses` 策略的程式庫、需要更新 Go 版本的程式庫，以及把 NSGo 移到正式版本之外的操作。
- 中斷時不寫入任何內容。

### 自定義索引

在 `nsgo.yaml` 中為團隊的程式庫命名：

```yaml
registries:
  "@acme": https://nsgo.acme.example/registry.yaml
  "@team": tools/registry.yaml
```

```sh
nsgo add @acme/chart                 # 透過 @acme 解析 chart；不帶字首的短名不會查詢自定義登錄檔
nsgo add @acme/chart@v1.3.0          # 指定版本
nsgo add -list                       # 列出 NSGo 內建索引及所有已配置登錄檔的條目（自定義條目帶 @字首）
nsgo add -list @acme charts          # 按登錄檔字首和關鍵詞（名稱、描述、標籤）篩選
```

索引是一個套件含 `items` 的 YAML 檔案，每項有 `name`、`module`、`description` 和 `license`。遠端索引會快取，供離線使用。

## 移除程式庫

不再有程式碼匯入某個程式庫時，移除它：

```sh
nsgo remove media                           # 從 NSGo 內建索引解析短名
nsgo remove @acme/chart                     # 透過已配置的自定義登錄檔解析名稱
nsgo remove github.com/acme/chart           # 展示 go mod tidy 將移除的內容，詢問後再寫入
nsgo remove -dry-run github.com/acme/chart  # 只列印計劃，什麼也不寫
nsgo remove -y github.com/acme/chart        # 不經詢問直接應用計劃
```

它會預覽 `go mod tidy` 的結果，只要還有包匯入這個程式庫就會拒絕。

## Go 包中的原生函式庫

應用程式建置不使用 cgo。需要原生函式庫的程式庫透過 `nsgo-natives.yaml` 附帶預編譯檔案，NSGo 會複製、簽署並打套件，應用程式作者無需任何額外步驟（[原生函式庫](native-libraries.md)）。
