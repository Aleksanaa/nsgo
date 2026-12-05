---
title: Từ ngữ, kiểm thử và phát hành
description: Dịch những gì thành phần nói, kiểm thử như người dùng, và cung cấp nó cho ứng dụng khác.
group: Viết thành phần
order: 104
---

## Từ ngữ

Thành phần nói từ ngữ của nó, như nhãn cho trình đọc màn hình, qua catalog của package, không bao giờ bằng chuỗi literal:

```yaml
# locales/en.yaml
clear:
  message: Clear
  description: What screen readers say of the button that empties a chip input.
```

```go
// Package locales says the chips' words in the language the app shows.
package locales

//go:generate go tool nsgo i18n
```

`go generate ./locales` viết một hàm cho mỗi thông điệp: `locales.Clear(cx)` nói nó bằng ngôn ngữ của ứng dụng. Commit `catalog_gen.go`, để ứng dụng build chỉ với Go, và thêm một tệp cho mỗi ngôn ngữ bạn dịch. Ứng dụng có thể cung cấp ngôn ngữ khác ([Từ ngữ của NSGo](../localization.md#từ-ngữ-của-nsgo)).

## Kiểm thử

Gắn thành phần vào một gốc nhỏ và dùng nó theo vai trò và văn bản:

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestToggle(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		on := core.NewSignal(cx, false)
		return chips.Toggle{On: on.Get, OnChange: on.Set, Label: "Bold"}
	})
	app.Press("role:switch Bold")
	if !app.Find("role:switch Bold").Props.Checked {
		t.Fatal("the toggle did not turn on")
	}
}
```

`nsgo test` từ gốc thư viện kiểm thử mọi package; `-target macos` làm tương tự trong cửa sổ. Kiểm thử cả hai chế độ hiển thị và `-lang en-XA` để bắt màu và từ ngữ viết cứng.

## Phát hành

Thư viện là một module Go; ứng dụng thêm nó bằng `nsgo add <module>`. Giữ dạng không kiểu dáng và có kiểu dáng ở các package riêng, để ứng dụng có giao diện riêng không phải import kiểu dáng.

Để đưa nó vào chỉ mục của NSGo, cho `nsgo add <name>` tìm thấy, hãy mở pull request thêm nó vào [`cmd/nsgo/registry.yaml`](https://github.com/nsgo-dev/nsgo/blob/main/cmd/nsgo/registry.yaml). Nó cần một bản phát hành có tag, đường dẫn module không chuyển hướng, phụ thuộc giữ ứng dụng trên NSGo đã phát hành, và giấy phép SPDX. Một workflow hằng tuần kiểm tra từng mục. Các nhóm có thể chạy [registry](../libraries.md#registry-riêng) riêng.

### Manifest của module

Một `nsgo-module.yaml` tùy chọn cạnh `go.mod` cho `nsgo add` và `nsgo check` biết những gì ứng dụng cần biết:

```yaml
version: 1
import: [player]
targets: [macos, windows_x64, linux_x64, ios, ios_simulator]
notes: |
  FFmpeg's libraries are LGPL 2.1: offer their source beside your downloads,
  credit FFmpeg and allow replacing them.
components:
  chat: ui/chat
  file-picker: ui/filepicker
```

- `import`: các package mà ứng dụng import; `nsgo add` in dòng import của chúng.
- `targets`: nơi thư viện hoạt động; `nsgo check` cảnh báo với target khác.
- `notes`: văn bản thuần mà `nsgo add` hiển thị, như nghĩa vụ giấy phép.
- `components`: các package mà ứng dụng có thể [sao chép](../copying-components.md).

### Thành phần sao chép được

`nsgo check` áp cho mỗi thành phần được khai báo các quy tắc mà `nsgo add` dùng khi sao chép:

- **Tệp**: Go ở gốc và trong `locales/`, catalog, ảnh, phông chữ, âm thanh, giấy phép và README. Không assembly, C, WebAssembly hay module lồng nhau.
- **Giới hạn**: 256 tệp, mỗi tệp 1 MiB, tổng 4 MiB, văn bản UTF-8.
- **Go**: không cgo, không import `internal` mà bản sao không với tới được, và không `//go:generate` nào ngoài `go tool nsgo i18n` trong `locales/`.
- **Bị gắn cờ**, và `nsgo add -y` từ chối: ký tự điều khiển vô hình, định danh không phải ASCII, và import `unsafe`, `syscall`, `purego`, `os/exec` hoặc `plugin`.
