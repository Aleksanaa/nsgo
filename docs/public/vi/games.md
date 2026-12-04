---
title: Trò chơi
description: Đánh dấu ứng dụng là trò chơi, đọc tay cầm và dùng dịch vụ Game Center và Play Games.
group: Tính năng nền tảng
order: 72
---

Đặt `game: true` trong `nsgo.yaml` cho ứng dụng trò chơi. Android phân loại ứng dụng là trò chơi và áp dụng các tối ưu Game Mode của hệ thống. macOS và iOS kích hoạt Game Mode, macOS mặc định xếp vào danh mục Games, và Linux thêm `Game` vào mục desktop entry. Một giá trị `macos.category` tường minh hoặc khóa Game Mode trong `apple.info` sẽ được ưu tiên.

Đặt `gamepad: true` khi ứng dụng xử lý tay cầm chơi game phần cứng. Android khai báo cả tay cầm và màn hình cảm ứng là tùy chọn. macOS, iOS và tvOS khai báo hồ sơ Extended Gamepad, và tvOS khai báo thêm Micro Gamepad của Siri Remote, với các khóa bộ điều khiển trong `apple.info` được ưu tiên nếu có.

## Tay cầm chơi game

Gói `gamepad` đọc các tay cầm chơi game đã kết nối theo bố cục W3C Standard Gamepad (`ButtonSouth`/`ButtonA` đến `ButtonHome`, `AxisLeftX`/`AxisLeftY`/`AxisRightX`/`AxisRightY`). `cx.Env().SupportsGamepads()` báo cáo target có hỗ trợ tay cầm không (macOS, iOS, Windows, Linux, Android và các trình duyệt có Gamepad API).

`gamepad.Pads(cx)` là một lần đọc phản ứng được theo dõi, kết xuất lại các scope khi tay cầm kết nối hoặc ngắt kết nối mà không kết xuất lại khi nút hoặc cần analog thay đổi. Mỗi `gamepad.Pad` cung cấp `Family` của nó (`FamilyXbox`, `FamilyPlayStation`, `FamilyNintendo` hoặc `FamilyGeneric`, cũng được phân loại qua `gamepad.DetectFamily`), `VendorID` và `ProductID` USB ở nơi nền tảng báo cáo chúng, và `CanRumble` cho khả năng hỗ trợ động cơ rung. Bên trong một vòng lặp `RequestAnimationFrame`, `gamepad.State(cx, id)` trả về các nút của tay cầm (`[0, 1]`, với `Pad.Pressed` là true khi `>= 0.5`) và các trục (`[-1, 1]`, âm là trái/lên và dương là phải/xuống) được chụp nhanh một lần mỗi khung hình hiển thị.

`gamepad.Rumble(cx, id, lowFreq, highFreq, duration)` điều khiển các động cơ rung tần số thấp (nặng/trái) và tần số cao (nhẹ/phải) với cường độ được kẹp trong `[0, 1]`, thay thế mọi lần rung đang chạy trên tay cầm đó và tự động dừng sau `duration`, khi ứng dụng chuyển sang nền hoặc mất tiêu điểm (`cx.Env().Lifecycle() != core.LifecycleActive`), khi `cx` bị hủy, hoặc khi tay cầm ngắt kết nối. `gamepad.StopRumble(cx, id)` dừng rung sớm; các tay cầm có `CanRumble == false` bỏ qua các lời gọi rung một cách gọn gàng.

```go
var loop func(time.Time)
loop = func(time.Time) {
	if pad, ok := gamepad.State(cx, 0); ok {
		move(pad.Axes[gamepad.AxisLeftX], pad.Axes[gamepad.AxisLeftY], pad.Pressed(gamepad.ButtonA))
		if hit {
			gamepad.Rumble(cx, pad.ID, 0.8, 0.3, 180*time.Millisecond)
		}
	}
	cx.RequestAnimationFrame(loop)
}
cx.RequestAnimationFrame(loop)
```

Gọi `gamepad.EnableFocusNavigation(cx)` để chọn dùng việc điều hướng giữa các điểm dừng tiêu điểm gốc bằng tay cầm (D-pad và cần analog trái di chuyển tiêu điểm, `ButtonSouth` kích hoạt điều khiển đang có tiêu điểm và `ButtonEast` kích hoạt quay lại). Các view gameplay đang hoạt động gọi `gamepad.CaptureInput(cx)` để tạm dừng điều hướng tiêu điểm trong khi chúng được gắn kết.

## Dịch vụ trò chơi

Gói `gameservices` cung cấp một API trung lập với nhà cung cấp cho việc đăng nhập người chơi, thành tích, bảng xếp hạng và các lớp phủ gốc Game Center / Play Games ở nơi `cx.Env().CanUseGameServices()` là true. Mọi hàm gọi lại đều chạy trên goroutine của engine nên có thể đặt signal trực tiếp mà không chặn các khung hình.

```go
if cx.Env().CanUseGameServices() {
	gameservices.Authenticate(cx, func(p gameservices.Player, err error) {
		if err == nil && p.Authenticated {
			playerName.Set(p.DisplayName)
			gameservices.ReportAchievement(cx, "first-run", 100, nil)
			gameservices.SubmitScore(cx, "high-scores", 1250, nil)
		}
	})
}
```

`gameservices.ReportAchievement` kẹp tiến độ trong `0..100` (`100` mở khóa thành tích). `gameservices.LoadScores` đọc các hàng `gameservices.ScoreEntry` đã xếp hạng cho `Global` hoặc `Friends` trong khoảng `AllTime`, `Week` hoặc `Today`, và `gameservices.ShowAchievements` cùng `gameservices.ShowLeaderboard` mở các lớp phủ gốc của nền tảng. macOS, iOS và tvOS truy cập GameKit qua purego; Android sẽ truy cập Play Games Services qua một hook runtime Java chưa có trong runtime, nên hiện nó báo `CanUseGameServices() == false`; Windows, Linux, web, watchOS và mini program báo `CanUseGameServices() == false` và trả lời `gameservices.ErrUnsupported`.

Trong kiểm thử, bật dịch vụ trò chơi bằng `nsgotest.Environment(core.Environment{CanUseGameServices: true})` và điều khiển bản giả lập cô lập của mỗi ứng dụng bằng `App.SetGameServicesPlayer`, `App.SetGameServicesFriends`, `App.SeedLeaderboardScores`, `App.SetGameServicesError`, `App.GameServicesAchievements`, `App.GameServicesScores`, `App.GameServicesShownAchievements` và `App.GameServicesShownLeaderboards`.
