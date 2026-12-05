---
title: Sao chép thành phần
description: Sao chép các thành phần như chat và file-picker vào ứng dụng bằng nsgo add, và giữ chúng luôn mới.
group: Thành phần
order: 53
---

Khi cần sửa một thành phần thay vì cấu hình nó, hãy sao chép nó vào ứng dụng. Bản sao khi đó là mã Go của bạn.

## Sao chép một thành phần

```sh
nsgo add -list chat                              # find chat in NSGo's built-in index
nsgo add chat                                    # copy ui/chat into components/chat
nsgo add file-picker                             # copy ui/filepicker into components/filepicker
nsgo add -dir internal/components/chat chat      # place chat at another path in the module
nsgo add -tests=false file-picker                # omit _test.go files and testdata/
nsgo add -dry-run -diff chat                     # preview the plan and every copied file
```

Các thành phần sao chép được của NSGo là `chat`, `code-editor`, `commit-graph`, `diff-view`, `file-picker`, `flow-diagram`, `rich-editor` và `terminal`. Bất kỳ module nào cũng có thể khai báo thành phần riêng trong `nsgo-module.yaml`; sao chép chúng bằng `nsgo add <module>#<component>`.

Bản sao nằm trong `components/<package>` cạnh `nsgo.yaml`. Đổi thư mục trong `nsgo.yaml`:

```yaml
components:
  dir: ui/components
```

`nsgo add` hiện kế hoạch trước khi ghi. Nó kiểm tra bản tải về, từ chối mã rủi ro, viết lại import theo đường dẫn của bản sao, tạo bản dịch và thêm vào `go.mod` những gì nó cần.

## Xem bạn đã sửa gì

```sh
nsgo diff                              # list each copy, its version, and edited/unedited status
nsgo diff chat                         # unified diff of local edits against the recorded version
nsgo diff components/chat              # target a copy by directory path
nsgo diff chat@v0.5.0                  # unified diff from the recorded version to v0.5.0
nsgo diff chat@upgrade                 # unified diff from the recorded version to the newest release
nsgo diff -stat chat                   # changed lines per file (also lists modified files for Apache-2.0 §4(b))
nsgo diff -exit-code chat              # exit with status 1 when there are differences
```

Mỗi bản sao có một `nsgo-copy.yaml` ghi lại nguồn gốc, để `nsgo diff` so sánh.

## Cập nhật bản sao

```sh
nsgo add chat@v0.5.0                  # update by component name from nsgo-copy.yaml
nsgo add chat@upgrade                 # update to the newest release
nsgo add chat@v0.4.0                  # downgrade to an earlier version
nsgo add components/chat@v0.5.0       # disambiguate by directory when two copies share a name
nsgo add -dry-run chat@v0.5.0         # preview per-file actions without writing
```

`nsgo add` giữ chỉnh sửa của bạn: tệp chỉ tác giả sửa thì được cập nhật, tệp chỉ bạn sửa thì giữ nguyên. Khi cả hai cùng sửa một tệp, nó dừng mà không ghi; hãy chuyển chỉnh sửa của bạn bằng tay:

1. `nsgo diff chat > chat.patch` lưu chỉnh sửa của bạn.
2. Hoàn tác chỉnh sửa của bạn ở tệp xung đột.
3. `nsgo add chat@v0.5.0` lấy phiên bản mới.
4. Áp dụng lại `chat.patch`, rồi chạy `nsgo diff chat` và `nsgo check`.

## Khi NSGo nâng cấp

Bản sao có thể không biên dịch được sau khi NSGo đổi API. `nsgo add` cảnh báo trước khi nâng cấp làm hỏng bản sao. `nsgo check` cảnh báo khi phiên bản của bản sao khác với phiên bản `go.mod` yêu cầu, và nêu tên bản sao khi nó không build được, kèm lệnh để cập nhật.

## Giấy phép

Tệp giấy phép đi kèm bản sao, và `nsgo build` liệt kê bản sao trong `THIRD_PARTY_NOTICES.txt`. Với thành phần Apache-2.0 như `chat`, hãy đánh dấu các tệp bạn sửa; `nsgo diff -stat` liệt kê chúng.
