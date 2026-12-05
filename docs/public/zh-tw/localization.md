---
title: 在地化
description: 翻譯應用程式的文字，並跟隨應用程式顯示的語言。
group: 核心概念
order: 33
---

## 文字

在 `nsgo.yaml` 旁的 `locales/` 中為每種語言放一個 YAML 檔案，使用 ICU MessageFormat：

```yaml
greeting: Hello, {name}!
appName:
  message: Hello
  description: The app's name, for translators.
```

`dev`、`build` 和 `test` 會把每條文字生成一個 Go 函式，比如 `locales.Greeting(cx, "Ada")`，它跟隨應用程式語言的變化。`nsgo i18n` 只做這一步。

- 文字可以格式化複數、數字和日期：`{d, date, medium}`。
- `description` 給譯者提供說明。
- `appName` 給出應用程式在各語言中的名稱；`NSCameraUsageDescription` 這樣的鍵會翻譯對應的權限說明（[系統權限](permissions.md#使用說明)）。

## 語言

`cx.SetLocale("de")` 選擇語言，從右到左的語言會翻轉版面配置。`cx.SetLocale("")` 重新跟隨系統。

要找出未翻譯或被截斷的文字，用偽語言執行：

```sh
nsgo dev -lang en-XA
```

任何建置也接受 `--nsgo-lang=en-XA`。

## 星期、時間與單位

`i18n.Regional(cx)` 給出使用者的每週第一天、12 或 24 小時制和單位。日期選擇器和時間欄位跟隨它。`i18n.RegionalOf(lang)` 給出某種語言的預設值，以及建置日曆用的月份和星期名稱。

## NSGo 自己的文字

NSGo 的元件已經翻譯好。對於其他語言，在你的檔案里加一個以包路徑命名的鍵，比如 `github.com/nsgo-dev/nsgo/base/locales`，寫入它的文字。依賴缺少你的某種語言時 `nsgo` 會警告；在 `nsgo.yaml` 中設定 `i18n: { coverage: off }` 關閉警告。
