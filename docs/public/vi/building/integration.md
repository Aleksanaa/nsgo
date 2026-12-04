---
title: Tích hợp hệ thống
description: Khởi chạy khi đăng nhập, mở tài liệu và liên kết, nhận nội dung chia sẻ, xem trước bằng QuickLook và App Clip.
group: Xây dựng và phát hành
order: 32
---

## Khởi chạy khi đăng nhập

`desktop.SetLaunchAtLogin(cx, on)` đăng ký ứng dụng với cơ chế đăng nhập của nền tảng, và `desktop.LaunchAtLogin(cx, done)` đọc trạng thái đó. Một gói MSIX do công cụ hiện tại xây dựng tự động kèm theo một tác vụ khởi động đang tắt; việc bật nó tuân theo công tắc Ứng dụng khởi động của người dùng và chính sách quản trị viên. Bản cài đặt Windows và Linux thông thường lưu giữ khóa Run và mục XDG autostart của chúng. macOS sử dụng dịch vụ đăng nhập gốc của gói ứng dụng.

Flatpak gửi yêu cầu tới Background portal (có thể hỏi người dùng chấp thuận) mà không cần cấp quyền truy cập vào các tệp cấu hình của máy chủ. Lệnh đọc tiếp theo sẽ đợi phản hồi gốc. Portal này không có truy vấn khởi động chỉ đọc: các lệnh đọc trên Flatpak chỉ trả về phản hồi đã xác nhận gần nhất trong lượt chạy này (false nếu chưa có), và không thể phát hiện thay đổi từ bên ngoài ứng dụng hay khôi phục trạng thái ở lượt chạy kế tiếp.

Một gói Snap được đóng gói từ bên ngoài cần khai báo tên tệp tự khởi động trên ứng dụng của nó:

```yaml
apps:
  app:
    command: bin/app
    autostart: app.desktop
```

NSGo ghi tệp có tên đó vào `$SNAP_USER_DATA/.config/autostart`, để snapd khởi chạy thông qua trình bọc của ứng dụng. `desktop.LaunchedAtLogin(cx)` phân biệt một lần khởi chạy khi đăng nhập ngay trước khi ứng dụng dựng giao diện, bao gồm cả lượt kích hoạt MSIX StartupTask.

## Loại tệp

`file_types` đăng ký các tài liệu mà ứng dụng có thể mở: từ Finder, Dock và Open With trên macOS; từ Open With của Explorer thông qua trình cài đặt Windows hoặc MSIX trên Windows; thông qua desktop entry của các gói Debian, Arch, AppImage và Flatpak trên Linux; và thông qua Open In trên iOS:

```yaml
file_types:
  - name: Flow File
    extensions: [flow]
    # id: dev.example.hello.flow   # <id>.<first extension> by default; another's ID imports its type
    # icon: assets/Flow.icns       # macOS document icon; or a square PNG
    # role: viewer                 # editor by default
    # conforms: [public.json]      # public.data by default
    # mime: [application/json]     # existing MIME types; otherwise inferred on Linux
```

Trình cài đặt Windows thêm ứng dụng vào Open With mà không ghi đè lựa chọn mặc định của người dùng, và gỡ bỏ các đăng ký của nó khi nâng cấp và gỡ cài đặt. Linux đặt tên kiểu MIME cho các phần mở rộng phổ biến từ một bảng cố định, và gán cho phần mở rộng lạ thuộc loại riêng của ứng dụng kiểu `application/x-<type id>` kèm một định nghĩa shared-mime-info. `mime` chỉ định các kiểu MIME có sẵn để thay thế; một kiểu được nhập vào mà phần mở rộng không có trong bảng thì bắt buộc phải khai báo trường này. Chạy trực tiếp một AppImage không đăng ký gì: một công cụ tích hợp desktop sẽ cài đặt desktop entry và các định nghĩa của nó.

Ứng dụng nhận danh sách tệp qua `desktop.OnOpenFiles`, bao gồm cả trường hợp khởi chạy Windows hoặc Linux lần sau trong lúc ứng dụng đang chạy và thao tác mở tài liệu trên scene iOS. Các tệp đã khởi chạy ứng dụng sẽ chờ trình xử lý đầu tiên được đăng ký:

```go
desktop.OnOpenFiles(cx, func(paths []string) { open(paths[0]) })
```

Trên iOS, các tài liệu thông thường được nhập vào các tệp tạm thuộc quyền sở hữu của ứng dụng với giữ nguyên tên gốc. Các thao tác đọc từ trình cung cấp tệp được điều phối ngoài luồng UI, và phạm vi bảo mật của chúng kết thúc trước khi trình xử lý chạy. Hãy di chuyển bản nhập vào `cx.DataDir()` nếu muốn giữ lại lâu dài; mọi chỉnh sửa sẽ tác động lên bản sao này. iOS dùng biểu tượng tài liệu của ứng dụng; `icon` chỉ áp dụng trên macOS. App Clip và gói tvOS không đăng ký loại tài liệu nào. Thao tác mở tệp tách biệt hoàn toàn với `OnOpenLinks`.

`desktop.AddRecentFile(cx, path)` ghi lại một tài liệu người dùng vừa mở: trong menu Dock và File › Open Recent trên macOS, mục Recent của Jump List trên Windows, và danh sách tệp dùng gần đây của desktop trên Linux. Khi người dùng chọn lại, sự kiện đi tới cùng trình xử lý trên. `desktop.ClearRecentFiles` xóa lịch sử đã đăng ký của ứng dụng, vẫn giữ nguyên lịch sử của các ứng dụng khác đối với tệp dùng chung trên Linux; Linux cũng tuân thủ cài đặt lịch sử của GTK.

`desktop.SetDockMenu(cx, items)` thiết lập các hành động trên biểu tượng ứng dụng: menu Dock trên macOS, các tác vụ Jump List trên Windows và quicklist trên dock của Ubuntu, Plasma cùng Dash to Dock ở những nơi hỗ trợ quicklist. Linux yêu cầu có desktop entry đã cài đặt khớp với `id` của ứng dụng, và giữ nguyên được menu con, đường phân cách, mục đã đánh dấu và mục bị vô hiệu hóa. Menu này gắn với scope đã thiết lập nó, và lần thiết lập cuối cùng trên toàn bộ các cửa sổ của ứng dụng sẽ thay thế các lần trước.

## Liên kết

`url_schemes` cấp cho ứng dụng các liên kết riêng như `myapp://settings`, giúp mở ứng dụng từ trình duyệt, ứng dụng khác, `open`, `start` hoặc `xdg-open`. Các ứng dụng macOS, iOS và Android tự đăng ký chúng, tương tự với trình cài đặt Windows, gói MSIX và desktop entry trên Linux (được mang theo bởi các gói Debian, Arch, AppImage và Flatpak). Việc gỡ cài đặt sẽ xóa các đăng ký này.

```yaml
url_schemes: [myapp]
# app_links: [links.example.com]  # HTTPS hosts for the full app
```

Ứng dụng nhận các liên kết này qua `desktop.OnOpenLinks`, kể cả khi đang chạy: trên Windows và Linux, một lần khởi chạy thứ hai sẽ chuyển liên kết của nó cho ứng dụng đang chạy rồi thoát. Một liên kết đã khởi chạy ứng dụng sẽ chờ trình xử lý đầu tiên. Bất kỳ ai cũng có thể tạo ra một liên kết như vậy, và trên Windows cùng Linux trình xử lý nhận mọi URL được truyền lúc khởi động ứng dụng, vì vậy hãy kiểm tra scheme và hỏi ý kiến người dùng trước khi để một liên kết làm thay đổi điều gì:

```go
desktop.OnOpenLinks(cx, func(links []string) { show(links[0]) })
```

Trên iOS và Android, `mobile.OnOpenLinks` nhận các liên kết lúc khởi chạy và trong khi ứng dụng đang chạy. Hãy mở thử bằng `xcrun simctl openurl booted myapp://settings` trên trình giả lập iOS hoặc `adb shell am start -a android.intent.action.VIEW -d myapp://settings` trên Android. `app.OpenLinks("myapp://settings")` gửi một liên kết trong bài kiểm thử.

Đối với universal link trên iOS, hãy khai báo tường minh các máy chủ HTTPS bằng `app_links: [links.example.com]`. Mỗi máy chủ là một tên miền DNS không có scheme, đường dẫn, cổng, địa chỉ IP hay ký tự đại diện; tên miền được chuyển về chữ thường và các mục trùng lặp bị từ chối. Công cụ ghi `applinks:<host>` vào entitlement Associated Domains của ứng dụng đầy đủ, kể cả khi dùng ký tự động của Xcode; một hồ sơ cấp phép cho IPA phải cho phép quyền này. App Clip vẫn giữ riêng các khai báo `appclips:` từ `app_clip.domains`.

Mỗi máy chủ phải phục vụ tệp `apple-app-site-association` có ghi tên ứng dụng đầy đủ tại `https://<host>/.well-known/apple-app-site-association`; chỉ riêng siêu dữ liệu gói không thể cấp quyền cho universal link. [Yêu cầu liên kết của Apple](https://developer.apple.com/documentation/xcode/supporting-associated-domains) mô tả cách thiết lập máy chủ. Chữ ký ad hoc trên trình giả lập bỏ qua các entitlement dành cho nhà phát triển bị hạn chế, nên một bài kiểm thử delegate không chứng minh được sự liên kết từ phía máy chủ.

Trên iOS, `mobile.OpenedURL(cx)` theo dõi lượt gọi App Clip, universal link hoặc URL scheme tùy chỉnh gần nhất, bao gồm cả giá trị ban đầu trước khi thành phần gốc được gắn lên cây. Lượt chuyển tiếp custom scheme vẫn đi tới `mobile.OnOpenLinks`; giá trị lượt gọi luôn là giá trị mới nhất khi trình xử lý đó chạy. Thao tác mở tệp vẫn nằm ở `OnOpenFiles` và không ghi đè lên URL lượt gọi. Hỗ trợ lượt gọi trên Android/Web được theo dõi riêng tại #1475.

## Android App Links

`app_links` liệt kê tường minh các máy chủ HTTPS mà liên kết của chúng sẽ mở trực tiếp ứng dụng Android đầy đủ:

```yaml
app_links: [example.com, shop.example.com]
```

APK và App Bundle khai báo một bộ lọc `ACTION_VIEW` có thể duyệt với `autoVerify` cho từng máy chủ. Hãy dùng tên miền DNS không có scheme, đường dẫn, cổng, ký tự đại diện hoặc địa chỉ IP. Phục vụ tệp `https://<host>/.well-known/assetlinks.json` chứa mã gói của ứng dụng và dấu vân tay chứng chỉ ký; Android sẽ xác minh liên kết đó trước khi định tuyến các đường dẫn về ứng dụng. Công cụ không tự xuất bản các tệp xác minh liên kết này; [hướng dẫn xác minh của Android](https://developer.android.com/training/app-links/verify-applinks) mô tả cách thiết lập chúng. Một ứng dụng chủ Android nhúng tự khai báo các intent filter riêng và chuyển tiếp các liên kết được chấp nhận tới `NsgoView` của nó.

`mobile.OpenedURL(cx)` đọc lượt gọi được chấp nhận trước lần kết xuất gốc đầu tiên và cập nhật khi có liên kết khác mở lại ứng dụng đang chạy. `mobile.OnOpenLinks` vẫn nhận từng liên kết được chấp nhận. Một ứng dụng web toàn trang đọc địa chỉ trang hiện tại qua `mobile.OpenedURL`, bao gồm cả lịch sử trình duyệt và thay đổi phần hash; một ứng dụng gắn bên trong trang khác không đọc được địa chỉ của trang chứa. Hãy sử dụng [`cx.AppURL`](../addresses.md) khi ứng dụng cũng cần tự ghi lại địa chỉ của nó.

## Nội dung chia sẻ đến trên Android

Chọn các kiểu MIME mà ứng dụng xử lý từ bảng chia sẻ của Android:

```yaml
android:
  share_types: [text/plain, 'image/*', application/pdf]
```

Các bản build APK và App Bundle đăng ký các kiểu đó cho cả trường hợp chia sẻ một hoặc nhiều mục. Hãy đăng ký [`mobile.OnShared`](../services.md#mở-liên-kết-và-tệp) để nhận từng đợt chia sẻ.

Đối với ứng dụng web dùng địa chỉ theo đường dẫn, hãy đặt `web.base` thành thư mục triển khai của nó (`/` hoặc `/my-app/`) và cấu hình máy chủ sản xuất trả về `index.html` cho các tuyến đường ứng dụng. Máy chủ phát triển đã cung cấp sẵn cơ chế dự phòng đó cho các yêu cầu điều hướng HTML. Tài nguyên vẫn giữ đường dẫn tương đối theo thẻ base HTML cố định đó khi tải lại một liên kết sâu. Xem [Địa chỉ ứng dụng](../addresses.md).

## Nội dung chia sẻ đến trên iOS

Khai báo các Uniform Type Identifier mà tiện ích mở rộng chia sẻ chấp nhận, đặt các kiểu URL và văn bản trước các kiểu tệp tổng quát hơn:

```yaml
apple:
  share_types: [public.url, public.plain-text, public.image, com.adobe.pdf]
  # app_group: group.com.example.app  # defaults to group.<id>
sign:
  # share_profile: assets/Share.mobileprovision
```

`build` và `dev` đóng gói một tiện ích mở rộng chia sẻ viết bằng Go có tên `<id>.share` cùng với ứng dụng. Xcode ký nó và đăng ký App Group của nó khi chạy trên thiết bị thật. Với một IPA, hãy bật cùng App Group cho cả `<id>` và `<id>.share`; `sign.profile` và `sign.share_profile` đều phải cấp quyền cho nhóm đó. App Clip, tvOS và watchOS không có tiện ích mở rộng chia sẻ.

Tiện ích mở rộng sao chép tối đa 128 mục và 512 MiB tệp vào App Group, rồi hoàn tất bảng chia sẻ. `mobile.OnShared` nhận các lô dữ liệu đó trong khi ứng dụng đang hoạt động hoặc vào lần kế tiếp người dùng mở ứng dụng; dữ liệu vẫn được bảo toàn ngay cả khi tiện ích mở rộng và ứng dụng đã thoát trước lúc giao nhận. iOS không cung cấp API được hỗ trợ nào cho phép Share extension đưa ứng dụng chứa nó lên tiền cảnh hay tự khởi chạy ứng dụng đó. Vì vậy bước bàn giao này không tự động mở ứng dụng.

## App Clip

App Clip là một phần gọn nhẹ của ứng dụng iOS có thể chạy từ một liên kết, mã quét hoặc thẻ NFC mà không cần cài đặt toàn bộ ứng dụng. `app_clip` đóng gói một App Clip vào trong gói iOS, lấy mã nguồn từ một gói `main` riêng biệt để chỉ liên kết đúng những gì nó hiển thị:

```yaml
app_clip:
  main: ./clip              # the clip's main package, the app's own by default
  domains: [example.com]    # whose links open it
  # name: Hello Clip        # "<name> Clip" by default
  # id: dev.example.hello.Clip  # <id>.Clip by default
  # minimum: "17.0"         # 16.0 by default; 17.0 allows 100 MB when only links open it
  # notifications: true     # ask for notifications for a day
  # location: true          # let the clip confirm where it was opened
```

Clip đọc liên kết đã mở nó bằng `mobile.OpenedURL` (giá trị này thay đổi khi một liên kết khác mở lại nó), và `mobile.IsAppClip` cho biết mã có đang chạy dưới dạng App Clip hay không. Hệ thống tải về clip có dung lượng tối đa 15 MB, hoặc 100 MB từ iOS 17 khi chỉ được mở qua liên kết, và `build` sẽ từ chối bản build vượt ngưỡng; một clip liên kết `ui` chiếm khoảng 11 MB. `dev -target ios_simulator -clip https://example.com/order?table=12` chạy riêng clip đó trong trình giả lập và mở từ liên kết kia; `-target ios` chạy nó trên iPhone và in ra mã QR của liên kết: hãy thêm liên kết vào Settings > Developer > Local Experiences, rồi quét mã bằng camera. Dùng `-release` nếu các ký hiệu gỡ lỗi phát triển đẩy dung lượng clip vượt quá giới hạn kích thước QR. Apple chỉ cấp quyền ký App Clip cho các tài khoản nhóm thuộc Apple Developer Program, không áp dụng cho tài khoản cá nhân.

`dev -target ios` và `build -run -target ios` cũng giữ clip nằm bên trong ứng dụng đầy đủ: Xcode ký nó như một target riêng biệt và nhúng vào trước khi ký ứng dụng chính. Chế độ ký tự động đòi hỏi một tài khoản nhóm trả phí đã xác thực trong Xcode, có cấu hình cấp phép cho cả ứng dụng và clip. Để đưa lên App Store, hãy bật App Clips cho `<id>`, ký clip bằng `sign.clip_profile`, và phục vụ tệp `apple-app-site-association` trên các tên miền đã khai báo. Thư mục `examples/appclip` trong kho mã nguồn là ví dụ một quán cà phê cho phép dùng clip để đặt món tại bàn.

Để chuyển giao đơn hàng hoặc dữ liệu cục bộ khác sang cho ứng dụng đầy đủ, hãy thiết lập tường minh một nhóm dùng chung bên cạnh `app_clip`:

```yaml
apple:
  app_group: group.dev.example.hello
```

Khi đó clip và ứng dụng đầy đủ sẽ dùng chung `cx.DataDir()` và `cx.Storage()` trong container của nhóm. Các tệp dưới thư mục dữ liệu và các mục khóa-giá trị mà clip ghi vào đều sẵn sàng khi ứng dụng đầy đủ khởi chạy; `cx.LogsDir()` đi theo thư mục đó, trong khi mỗi gói vẫn giữ riêng bộ nhớ đệm (cache) của mình. Quy trình ký của Xcode yêu cầu quyền nhóm cho cả hai target; khi dùng hồ sơ cấp phép thủ công, hãy bật cùng nhóm cho cả hai App ID và cấp quyền trong `sign.profile` lẫn `sign.clip_profile`. Thiếu quyền cấp sẽ khiến việc ký bị từ chối, và nhóm không truy cập được sẽ làm dừng quá trình khởi động. Thư mục dữ liệu tường minh của ứng dụng chủ vẫn được ưu tiên nếu có.

Nếu không có `apple.app_group`, mỗi gói giữ riêng vùng lưu trữ sandbox của mình. Việc bật thiết lập này không tự động di chuyển dữ liệu đã lưu trước đó trong các sandbox cũ, và các ứng dụng chỉ có widget vẫn giữ nguyên vị trí lưu trữ hiện tại của chúng. Hãy lưu các bí mật dùng chung trong keychain thay vì bộ nhớ thuần. Ví dụ quán cà phê lưu bền vững đơn hàng từ clip và hiển thị lại trong ứng dụng đầy đủ.

Từ một hành động tường minh của người dùng bên trong clip, hãy gọi `mobile.ShowAppClipOverlay(cx, mobile.AppClipOverlayBottom)` để đề nghị StoreKit gợi ý cài đặt ứng dụng đầy đủ tương ứng. `AppClipOverlayBottomRaised` chừa khoảng trống cho thanh dưới cùng. Hàm trả về dùng để ẩn yêu cầu đó; việc dọn dẹp scope cũng tự động ẩn nó, và một yêu cầu cũ không thể ẩn một yêu cầu mới hơn. Gọi hàm này bên ngoài App Clip gốc trên iOS sẽ không làm gì cả. App Store tự quyết định có thể tải và hiển thị đề xuất hay không, nên lệnh gọi không báo cáo liệu đề xuất có hiện ra hay người dùng có cài đặt hay không. Hãy luôn giữ tác vụ của clip dùng được trọn vẹn mà không bắt buộc phải cài ứng dụng đầy đủ. [Hướng dẫn overlay của Apple](https://developer.apple.com/documentation/appclip/recommending-your-app-to-app-clip-users)

## Widget và Live Activities

`build` và `dev` tự động biên dịch tiện ích mở rộng vẽ widget và Live Activities của ứng dụng vào các gói macOS và iOS bằng trình biên dịch Swift của Xcode mà không cần bước riêng nào. Trên iOS, ứng dụng và các widget của nó dùng chung một app group: `-run` trên iPhone để Xcode tự ký cả hai và đăng ký nhóm; với tệp IPA, hãy bật nhóm đó cho cả `<id>` và `<id>.widgets`, đồng thời ký tiện ích mở rộng bằng `sign.widgets_profile`. Các tệp APK và AAB độc lập trên Android đã bao gồm các trình cung cấp App Widget và tài nguyên từ `widgets`; Java runtime dựng sẵn tự vẽ dòng thời gian của chúng mà không cần đến SDK hay trình biên dịch Java trong quá trình build ứng dụng. Android 16 hiển thị Live Activities dưới dạng Live Updates và không cần tiện ích mở rộng. [Widget](../widgets.md) và [Live Activities](../live-activities.md) trình bày chi tiết cấu hình và API của chúng.
