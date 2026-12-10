---
title: Tài liệu và trang web
description: Viết một trang của tài liệu này, dịch nó, chạy trang web và giữ skill của agent luôn mới.
group: Đóng góp
order: 113
---

## Một trang

Tài liệu này là Markdown trong `docs/public/`, đọc được nguyên trạng trên GitHub. Thư mục của mỗi ngôn ngữ phản chiếu `en/` theo từng đường dẫn; trang thiếu ở một ngôn ngữ sẽ hiện bản tiếng Anh kèm thông báo. Mỗi trang bắt đầu bằng front matter:

```yaml
---
title: Testing
description: Test an app the way a user uses it, headless or in a native window.
group: Toolchain
order: 56
---
```

- `group` là nhóm của trang trong thanh bên, bằng ngôn ngữ của trang, và `order` đặt vị trí. Các nhóm đi theo lộ trình của người đọc: hướng dẫn, khái niệm cốt lõi, thành phần, bộ công cụ, tính năng nền tảng, xây dựng và phát hành, rồi viết thành phần và đóng góp. Trang không có nhóm, như phần giới thiệu, đứng trước.
- Bố cục hiển thị tiêu đề và mô tả, nên nội dung bắt đầu từ `##`.

Liên kết giữa các trang bằng liên kết `.md` tương đối (`[Kiểm thử](testing.md#chạy-trên-một-nền-tảng)`); trang web biến chúng thành URL của nó. Mỗi trang trả lời một câu hỏi; cách NSGo hoạt động bên trong ở lại `docs/architecture/`.

## Viết một trang

Người đọc lướt tìm việc họ đang cần làm, nên trang mở đầu bằng những gì đa số cần và để phần còn lại về sau:

1. **Trường hợp thông dụng trước.** Mở đầu bằng lệnh hoặc mã ngắn nhất chạy được, kèm một hai câu ngữ cảnh; phần thử nghiệm hay bắt buộc nói rõ ở đây.
2. **Mỗi mục một việc.** Đặt tên mỗi `##` theo điều người đọc muốn làm ("Xem trước và tải lên"), kèm một câu về tác dụng, mã của nó, rồi các gạch đầu dòng ngắn.
3. **Bảng và danh sách thay cho văn xuôi** với tùy chọn, nền tảng, giới hạn và cái gì chạy ở đâu. Mỗi đoạn một ý, trong vài câu.
4. **Ngắn và đơn giản.** Câu ngắn, từ ngữ thường ngày; cắt bỏ những gì người đọc không thấy thiếu. Cách công cụ quyết định, giới hạn thời gian và trường hợp hiếm ở lại `docs/architecture/`, chú thích trong mã và skill.

Tách trang bao gồm hai thứ mà người đọc tìm riêng, như mini program và mini game. Giữ các tiêu đề mà trang khác, skill hoặc README liên kết tới.

## Trang web

Mã nguồn của nsgo.dev nằm trong [nsgo-website](https://github.com/nsgo-dev/nsgo-website), bản build của nó đọc `docs/public/`, `benchmark/results/`, `examples/gallery` và `examples/previews` từ repository này. Merge một thay đổi ở đây không phát hành nó: người bảo trì chạy [Website workflow](https://github.com/nsgo-dev/nsgo-website/actions/workflows/website.yml) bằng tay. Để tự chạy trang web, với [Bun](https://bun.com) 1.4 trở lên:

```sh
git clone https://github.com/nsgo-dev/nsgo-website
cd nsgo-website/source
bun install
bun run dev    # at http://localhost:4321/
bun run build  # type-check and build, as the deployment does
```

Đặt `NSGO_WEBSITE_REPOS` thành thư mục chứa bản checkout của bạn ở `<folder>/nsgo-dev/nsgo` để xem thay đổi của chính bạn thay vì `main`. [README](https://github.com/nsgo-dev/nsgo-website#readme) của trang web mô tả cách nó được build và phát hành.

## Cho agent

Trang web cũng phát hành các trang tiếng Anh cho mô hình ngôn ngữ: `/llms.txt` liệt kê chúng, `/llms-full.txt` chứa tất cả và `/docs/<page>.md` chứa một trang, với liên kết tuyệt đối và không có dấu khối mã ([`llms.ts`](https://github.com/nsgo-dev/nsgo-website/blob/main/source/src/lib/llms.ts)). Chúng theo các trang mà không cần bước riêng.

`skills/nsgo/` là skill mà agent cài bằng `bunx skills add nsgo-dev/nsgo`: `SKILL.md` với các quy tắc mà ứng dụng tuân theo, và `references/` được đọc khi việc cần đến. Sửa nó cùng lúc với tài liệu khi những gì ứng dụng viết, lệnh của công cụ, kiểm thử hay đóng gói thay đổi; chỉ giữ những gì agent phải tuân theo và liên kết tài liệu cho phần còn lại. `go tool nsgo test -run TestSkills .` kiểm tra front matter, liên kết và mọi tên NSGo mà nó nhắc tới.
