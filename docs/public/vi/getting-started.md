---
title: Cài đặt
description: Cài đặt những gì NSGo cần, tạo một ứng dụng và chạy nó trên mọi nền tảng đích.
group: Bắt đầu
order: 10
---

## Yêu cầu

- [Go](https://go.dev/dl/) 1.27.4 trở lên.
- Để build cho iOS, tvOS và watchOS, cần một máy Mac có Xcode. Mọi nền tảng đích khác đều build được từ macOS chỉ với Go; riêng trình giả lập Android x86_64 cần thêm Android NDK.
- Để chạy trên iPhone, cần một Apple ID trong mục Accounts của Xcode và iPhone đã được tin cậy, với Developer Mode được bật.
- Để chạy trên Android, cần `adb` từ platform-tools của Android SDK.
- Để chạy trên Windows, chỉ cần Go, và Go cũng build được các gói cho Windows và web.
- Trên Linux, cần GTK 4.14 trở lên, Pango và Cairo. Ảnh từ mạng dùng libsoup 3, web view dùng WebKitGTK 6.0, còn âm thanh và video dùng các plug-in GStreamer. Trên các hệ thống có giới hạn user namespace của AppArmor, [WebKitGTK cần một profile bubblewrap](debugging.md#web-view-trên-linux).

## Tạo một ứng dụng

Tạo một module, thêm NSGo và công cụ của nó, rồi để công cụ viết ra một ứng dụng:

```sh
mkdir hello && cd hello
go mod init example.com/hello
go get github.com/nsgo-dev/nsgo
go get -tool github.com/nsgo-dev/nsgo/cmd/nsgo
go tool nsgo init
```

`go get -tool` thêm `nsgo` vào module một lần, nhờ đó `go tool nsgo` chạy được nó mà không cần cài đặt gì. `init` tạo ra:

| Tệp | Nội dung |
| --- | --- |
| `app.go` | Ứng dụng, một bộ đếm: một thành phần `Root` và `main`, hàm gọi `nsgo.Run(Root)` |
| `app_test.go` | Một bài kiểm thử nhấn vào nút |
| `nsgo.yaml` | Tên, id, phiên bản và các nền tảng đích của ứng dụng |
| `.gitignore` | Bỏ qua `.nsgo/` và `dist/` mà `nsgo` ghi ra; `.gitignore` đã có sẵn trong thư mục được giữ nguyên |

`nsgo init -template github.com/nsgo-dev/nsgo-tsx#tsx` thay vào đó tạo một ứng dụng TSX của [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx), và `init` thêm plugin mà ứng dụng bật vào `go.mod`. `nsgo init -template server-todolist` tạo một danh sách việc cần làm bằng Go có máy chủ riêng, từ module của NSGo ở chính phiên bản của `init` (`main` với bản dựng phát triển; `server-todolist@v0.6.0` chỉ định phiên bản khác, một tag hoặc một commit, mà ứng dụng sẽ yêu cầu thay cho phiên bản của `init`), được triển khai tách khỏi ứng dụng: một API [gin](https://gin-gonic.com) trên [GORM](https://gorm.io) và Postgres trong `server` và `cmd/server`, các kiểu và giới hạn hai phía dùng chung trong `api`, một `Dockerfile` cho máy chủ, một `compose.yaml` chạy máy chủ và Postgres và được `nsgo dev` khởi động bên cạnh ứng dụng ([dịch vụ](debugging.md)), cùng các bài kiểm thử chạy ứng dụng với API thật trên SQLite trong bộ nhớ. `nsgo dev` không cần những thứ đó: khi chạy dưới nó, ứng dụng chạy cùng API đó trong tiến trình của chính mình trên một tệp SQLite (`devserver.go`), còn `SERVER_URL=http://localhost:8080 nsgo dev` thì gọi một máy chủ đang chạy. Trong module của riêng bạn, `go get` thêm các module mà template import nhưng `go.mod` chưa yêu cầu, như gin và GORM, mà không dọn phần còn lại, điều này có thể nâng phiên bản của các module dùng chung. Khi đó `Dockerfile` vẫn dựng máy chủ từ thư mục của ứng dụng, vốn không có `go.mod` riêng, nên hãy dựng image của nó từ thư mục gốc của module.

Hai đối số là template và thư mục: `nsgo init platformer2d hello` tương đương `nsgo init -template platformer2d hello`. Tên template không phải template dựng sẵn cũng không phải đường dẫn module, như `platformer2d`, là template cùng tên của [NSGo Game](https://github.com/nsgo-dev/game), tức module `github.com/nsgo-dev/game/template/<name>`, có thể thêm `@version`: `nsgo init platformer2d mygame`.

Thêm thư viện bằng `nsgo add <module>` thay cho `go get`: nó cho thấy `go.mod` và `go.sum` sẽ nhận gì trước khi ghi, và không bao giờ đưa NSGo của dự án ra khỏi các bản phát hành ([Thêm thư viện](libraries.md#thêm-thư-viện)).

### Mẫu từ module Go

Truyền đường dẫn module của mẫu kèm phiên bản tùy chọn. Nếu bỏ qua phiên bản, nó sẽ được phân giải thành phiên bản mới nhất mà module proxy của Go tìm thấy.

```sh
go tool nsgo init -template example.com/my-template@v1.2.0 -module example.com/hello hello
```

Xuất bản bộ khởi đầu bên trong thư mục `template/` của module. Bao gồm `nsgo.yaml` và `main.go`. Công cụ render cả hai tệp này, cùng mọi tệp có đuôi `.tmpl`, bằng `text/template` của Go, và bỏ `.tmpl` khỏi tên tệp đầu ra. Các tệp khác, kể cả tài nguyên nhị phân, được sao chép nguyên vẹn.

Mẫu nhận `.Name` (tên hiển thị của ứng dụng), `.ID` (ID ứng dụng được sinh ra), `.Slug` (tên viết thường, nối bằng dấu gạch ngang) và `.Module` (giá trị của `-module`, hoặc slug). Hãy kèm theo một `go.mod.tmpl` để khai báo module và các phụ thuộc của ứng dụng được sinh ra, vì Go loại trừ các tệp `go.mod` lồng nhau khỏi bản tải module. Nếu không có tệp này, `-module` sẽ viết ra cùng một `go.mod` tối giản như với mẫu dựng sẵn.

## Chạy ứng dụng

```sh
go tool nsgo dev
```

`dev` build ứng dụng cho máy này và mở nó. Mỗi lần lưu, nó build lại và khởi động lại ứng dụng. Một lần build thất bại sẽ hiển thị đè lên ứng dụng, kèm các nút để sao chép lỗi và build lại.

Chạy ở nơi khác bằng `-target`:

```sh
go tool nsgo dev -target web                # in the browser
go tool nsgo dev -target ios_simulator      # in the iOS simulator
go tool nsgo dev -target tvos_simulator     # in the Apple TV simulator
go tool nsgo dev -target watchos_simulator  # in the Apple Watch simulator
go tool nsgo dev -target android            # on a connected device or emulator
```

`go tool nsgo doctor` liệt kê mọi nền tảng đích, cho biết máy này có build và chạy được nền tảng đó hay không, và còn thiếu gì với những nền tảng chưa làm được, chẳng hạn Xcode, `adb`, một thiết bị đã kết nối hoặc GTK.

[Chạy và gỡ lỗi](debugging.md) trình bày về thiết bị, theo dõi cập nhật, trình giám sát hiệu năng và các ngôn ngữ khác.

## Với một coding agent

Skill của NSGo dạy các coding agent, như Claude Code, Codex và Cursor, cách viết, kiểm thử và phát hành một ứng dụng NSGo. Thêm nó vào thư mục của ứng dụng, hoặc dùng `-g` cho mọi dự án:

```sh
bunx skills add nsgo-dev/nsgo
```

Các agent tự đọc tài liệu sẽ bắt đầu từ <https://nsgo.dev/llms.txt>, nơi liệt kê mọi trang dưới dạng Markdown tại `https://nsgo.dev/docs/<page>.md`; <https://nsgo.dev/llms-full.txt> chứa tất cả các trang. Agent cũng có thể sử dụng ứng dụng đang chạy ([Chạy và gỡ lỗi](debugging.md#agent-tự-động-hóa)).

## Tiếp theo

- [Ví dụ: Ứng dụng việc cần làm](tutorials/todo.md): trạng thái, một danh sách và một bài kiểm thử, trong khoảng mười phút.
- [Ví dụ: Ứng dụng ghi chú](tutorials/notes.md): một ngăn xếp điều hướng và các ghi chú được lưu trên thiết bị.
- [Ví dụ: Các kho GitHub phổ biến](tutorials/repos.md): tải dữ liệu từ mạng, kèm xử lý lỗi và thử lại.
