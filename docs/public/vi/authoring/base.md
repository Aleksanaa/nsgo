---
title: Thành phần không kiểu dáng
description: Các điều khiển của NSGo chưa có giao diện, để tạo kiểu từng phần hoặc dựng thư viện có kiểu dáng bên trên.
group: Viết thành phần
order: 103
---

`base` có mọi điều khiển của `ui`, với hành vi, trạng thái và trợ năng nhưng không có giao diện. Mỗi phần nhận `Class`, `Style` và `StyleFunc` ([Phần và trạng thái](parts.md)), để bạn cho nó thiết kế riêng, hoặc bọc nó như `ui` làm ([Giao diện và chủ đề](looks.md)). Gallery hiển thị mỗi điều khiển cạnh dạng `ui` của nó.

Điều khiển nhận `Invalid` để theo một signal kiểm tra hợp lệ, tạo kiểu bằng `aria-invalid:`.

## Button

`base.Button` lấy giao diện từ `Style` và nội dung từ `Children`:

```go
base.Button{
	Label:   "Save",
	OnPress: func(core.PressEvent) { save() },
	Style: core.Style{Background: core.RGB(0x007aff), Padding: core.Symmetric(8, 14), CornerRadius: 8, AlignSelf: core.AlignStart,
		Active: &core.Style{Opacity: core.Alpha(0.85)}},
	Children: []core.Node{core.Text{Content: "Save", Style: core.Style{Color: core.RGB(0xffffff)}}},
}
```

`Disabled`, `Busy`, `Selected` và `Expanded` báo trạng thái cho kiểu dáng và trình đọc màn hình. `OnPressDown` và `OnPressUp` cho phản hồi khi nhấn.

## Checkbox

Một kiểu cho ô, một kiểu cho chỉ báo, và dấu của bạn:

```go
base.Checkbox{
	Checked:        done.Get,
	OnChange:       done.Set,
	Label:          "Remember me",
	Style:          core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
	IndicatorStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), BorderWidth: 1, CornerRadius: 5},
	Indicator:      core.Icon{SVG: lucide.Check(), Style: core.Style{FontSize: 14}},
	Children:       []core.Node{core.Text{Content: "Remember me"}},
}
```

Class `checked:` tới được chỉ báo. `OnChangeEvent` cũng nhận các phím bổ trợ của lần nhấn, để chọn khoảng bằng Shift.

## Switch

Một rãnh và một núm, rồi tới nhãn:

```go
base.Switch{
	Checked:    dark.Get,
	OnChange:   dark.Set,
	Label:      "Dark appearance",
	Style:      core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
	TrackStyle: core.Style{Width: core.Pt(38), Height: core.Pt(22), CornerRadius: 11},
	ThumbStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9},
}
```

## Slider

`base.Slider` nhận `base.SingleValue(v)` hoặc `base.RangeValue(low, high)`, và tạo kiểu riêng cho rãnh, chỉ báo và các núm:

```go
level := core.NewSignal(cx, 3.0)
base.Slider{
	Value:      func() base.SliderValue { return base.SingleValue(level.Get()) },
	OnChange:   func(v base.SliderValue) { level.Set(v.End) },
	Min:        func() float64 { return 0 },
	Max:        func() float64 { return 10 },
	Step:       func() float64 { return 1 },
	Label:      "Level",
	Style:      core.Style{Height: core.Pt(28)},
	TrackStyle: core.Style{Height: core.Pt(4), CornerRadius: 2},
	ThumbStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9},
}
```

`Axis` làm nó dọc, `Marks` thêm vạch chia, và `OnChangeEnd` báo khi một lần kéo kết thúc.

## Rating

`base.Rating` vẽ mỗi ngôi sao theo mức đầy của nó, từ 0 đến 1:

```go
base.Rating{
	Value:    score.Get,
	OnChange: score.Set,
	Half:     true,
	Label:    "Rating",
	Star: func(i int, fill func() float64) core.Node {
		return core.Icon{SVGFunc: func() *core.SVG { return starOf(fill()) }}
	},
}
```

`Half` cho phép nửa sao. Nó là một điểm dừng Tab điều chỉnh được.

## Select

`base.Select` nhận các mục và giá trị `*string`, `nil` là không có. Tạo kiểu cho nút kích hoạt, popup và các dòng:

```go
choice := core.NewSignal[*string](cx, nil)
base.Select{
	Items: func() []base.SelectItem {
		return []base.SelectItem{{Value: "s", Title: "Small"}, {Value: "m", Title: "Medium"}}
	},
	Value:      choice.Get,
	OnChange:   choice.Set,
	Label:      "Size",
	Style:      core.Style{Height: core.Pt(28), Padding: core.Symmetric(4, 10), BorderWidth: 1, CornerRadius: 6},
	PopupStyle: core.Style{Padding: core.All(4), CornerRadius: 8},
	ItemStyle:  core.Style{Padding: core.Symmetric(4, 8), CornerRadius: 4},
}
```

Các mục cùng `Group` dùng chung tiêu đề; `SearchField` thêm tìm kiếm; `Cleanable` thêm nút xóa.

## Tabs

`base.Tabs` chứa các `base.Tab` và vẽ chỉ báo từ `IndicatorStyle`:

```go
base.Tabs{Label: "Sections", IndicatorStyle: core.Style{Height: core.Pt(2), Background: core.RGB(0x007aff)}, Children: []core.Node{
	base.Tab{Label: "Overview", Selected: func() bool { return section.Get() == "overview" },
		OnPress: func(core.PressEvent) { section.Set("overview") }, Children: []core.Node{core.Text{Content: "Overview"}}},
	base.Tab{Label: "Activity", Selected: func() bool { return section.Get() == "activity" },
		OnPress: func(core.PressEvent) { section.Set("activity") }, Children: []core.Node{core.Text{Content: "Activity"}}},
}}
```

## Dialog

`base.Dialog` nhận kiểu dáng cho nền mờ, lớp và popup, một `Animation` hoặc `TransitionShader`, và các con của bạn. `OnConfirm` chạy khi nhấn Return. `Presentation` chọn kiểu trình bày của iOS. `base.Sheet` trượt từ mọi cạnh; `base.Popover` neo vào nút kích hoạt. `base.ShowAlertDialog` hiển thị cảnh báo của hệ thống:

```go
base.ShowAlertDialog(cx, base.AlertDialog{
	Title: "Delete the note?",
	Actions: []core.AlertAction{
		{Label: "Cancel", Role: core.AlertCancel},
		{Label: "Delete", Role: core.AlertDestructive},
	},
}, func(label string) {
	if label == "Delete" {
		remove()
	}
})
```

## Menu

`base.Menu` mở các mục từ nút kích hoạt của bạn, và `base.ContextMenu` tại con trỏ. `Checked` làm mục đánh dấu được, và `Indicator` vẽ dấu của nó:

```go
base.Menu{Trigger: core.Text{Content: "Actions"}, Children: []core.Node{
	base.MenuItem{Label: "Show sidebar", Checked: sidebar.Get, OnSelect: func() { sidebar.Set(!sidebar.Get()) }},
	base.Submenu{Label: "Share", Children: []core.Node{
		base.MenuItem{Label: "Copy link", OnSelect: copyLink},
		base.MenuItem{Label: "Email", OnSelect: emailLink},
	}},
}}
```

## EmojiPicker

`base.EmojiPicker` tìm mọi emoji theo tên trong các ngôn ngữ của ứng dụng, có danh mục, gần đây và tông da:

```go
base.EmojiPicker{
	Recent:   recent.Get,
	OnSelect: func(e base.Emoji) { insert(e.Emoji) },
	Style:    core.Style{Width: core.Pt(320), Height: core.Pt(360)},
}
```

`ui.EmojiPicker` là dạng theo chủ đề.
