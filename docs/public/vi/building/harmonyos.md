---
title: HarmonyOS
description: Xây dựng bản xem trước HarmonyOS của ứng dụng Go và ký HAP.
group: Xây dựng và phát hành
order: 40
---

```sh
go tool nsgo build -target harmonyos -run
```

`harmonyos` ghi `<name>-<version>-harmonyos.hap` vào `dist/releases`. Engine chạy dưới dạng WebAssembly bên trong ArkWeb, và một ứng dụng chủ ArkTS vẽ những gì nó gắn lên bằng các view ArkUI, nhờ đó văn bản, trường nhập liệu, khung cuộn và hộp thoại đều là thành phần gốc của hệ thống. Khi có `hdc` trên `PATH`, `-run` cài đặt HAP lên thiết bị hoặc trình giả lập đang kết nối và khởi chạy nó, còn `nsgo test -target harmonyos` chạy các bài kiểm thử ứng dụng từ một HAP chưa ký trên trình giả lập dưới một danh tính gói `.nsgotest` riêng biệt, rồi gỡ bỏ HAP kiểm thử đó sau khi chạy xong để ứng dụng đã cài đặt vẫn còn nguyên.

Để biên dịch ứng dụng chủ ArkTS từ các mẫu và dùng đúng `id` của ứng dụng làm tên gói, hãy đưa `hvigorw` vào `PATH` và đặt `OHOS_BASE_SDK_HOME` trỏ tới OpenHarmony SDK có API 26 (`26.0.0`), phiên bản SDK biên dịch và mục tiêu của các mẫu. `build.harmonyos_bundles` chọn giữa `auto` (mặc định), `exact` (đòi hỏi phải có SDK), hoặc `padded` (đệm id cho khớp độ dài cố định của ứng dụng chủ đã commit sẵn và không cần SDK). Các bài kiểm thử theo đích dùng chung thiết lập này và in ra ứng dụng chủ nào đã được đóng gói. `harmonyos.permissions` liệt kê các tên quyền `ohos.permission` mà ứng dụng yêu cầu, như `MICROPHONE` và `CAMERA`, còn `widget.title` là tiêu đề hiển thị trên thẻ màn hình chính.

HarmonyOS đang ở bản xem trước (preview). Trình giả lập có thể cài các tệp HAP chưa ký. [Ghi chú kiến trúc](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md) liệt kê các tính năng ArkUI mà bản xem trước hỗ trợ vẽ.

## HAP đã ký

Thiết lập `harmonyos.signing` để ký một HAP bằng tài liệu từ AppGallery Connect của bạn. Cài đặt trực tiếp lên điện thoại Huawei cần có chứng chỉ gỡ lỗi và hồ sơ cho thiết bị đó. Hãy dùng tài liệu phát hành khi phân phối. [Hướng dẫn ký của Huawei](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

Các đường dẫn là tương đối so với `nsgo.yaml`. Đặt `NSGO_HARMONY_KEYSTORE_PASSWORD` và `NSGO_HARMONY_KEY_PASSWORD` trong biến môi trường. Việc ký số sử dụng `hap-sign-tool.jar` của SDK cùng Java từ `JAVA_HOME` hoặc `PATH`. Bản build giữ chính xác `id` của ứng dụng để khớp với hồ sơ, nên việc ký yêu cầu phải có SDK và `hvigorw` ngay cả khi đang ở chế độ `auto`. Chạy `go tool nsgo doctor` trong thư mục ứng dụng để kiểm tra cấu hình ký và tên gói trong hồ sơ mà không cần mật khẩu. `build -run` chuyển tệp HAP đã ký đó cho `hdc`.
