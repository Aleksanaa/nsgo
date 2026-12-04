---
title: 无样式组件
description: NSGo 自己的无外观控件，可以逐个部件设置样式，或在其上构建带样式的组件库。
group: 编写组件
order: 73
---

`base` 包含 `ui` 中的每个控件，带有行为、状态和无障碍，但没有外观。每个部件都接受 `Class`、`Style` 和 `StyleFunc`（[部件与状态](parts.md)），所以有自己设计的组件库或应用可以用它们代替 `ui`，或者像 `ui` 那样包装它们（[外观与主题](looks.md)）。本页覆盖[组件参考](../ui.md)中的控件；gallery 在每个控件的 `ui` 形式旁边展示它。

控件（如 `Button`、`Checkbox`、`Select`、`Slider` 和 `NumberInput`）接受 `Invalid: rejected.Get`，跟随校验信号。用 `Class: "aria-invalid:border-red-500"` 或 `Style.AriaInvalid` 设置该状态的样式。它更新无障碍状态和样式，不会禁用控件。复合字段会把它传给实际输入框和装饰部件；`ColorPicker` 会把它共享给内部控件。

以自己的视图为根的组件为这个视图接受 `Ref`，并嵌入 `base.Hooks`，包装它的组件库用它代替改写组件渲染的视图：`ClassFunc` 在组件自己的类之后加上跟随信号的类，`PartStates` 在组件自己的状态上加上 `data-*` 等状态，`OnFocus` 和 `OnBlur` 在组件自己的之后运行，`OnKeyDown` 先运行，返回 true 时组件收不到这个键。弹层和菜单的钩子和 `Class` 一样作用在触发视图上。`Tree`、`Command`、`OtpInput`、`EmojiPicker` 和 `List` 的 `Ref` 是句柄或行列表的，`Slider` 有滑块的 `ThumbRef`，它们根视图的引用用 `ViewRef`。

```go
base.Tab{Label: "文件", Selected: isFiles, OnPress: showFiles,
	Hooks: base.Hooks{
		PartStates: func() core.PartStates { return core.PartStates{Data: []string{"slot=tabs-tab"}} },
		OnKeyDown: func(e core.KeyEvent) bool { return e.Key == "down" && openPanel() },
	}}
```

`core.Text`、`core.Image` 和 `core.Scroll` 像视图一样接受 `PartStates`，组件库渲染成文字、图片或滚动视图的部件也能显示 `data-*` 状态。`base.Input`（即 `core.Input`）自身就有这些钩子的字段：`ClassFunc`、`PartStates`、`OnFocus`、`OnBlur` 和 `OnKeyDown`，单行和多行都一样，因此文本框或文本区域不必在外面包一层视图，就能在自身显示 `data-*` 状态和 `data-slot`，并听到自己的按键。

### 由应用放置的部件

设了 `Parts: true` 时，`Progress`、`Avatar`、`Pagination` 和 `Scrollbar` 不再生成内置的部件，由应用把部件放进 `Children`，每个部件都有自己的 `Ref`、`Hooks`、类和子视图：

- `Progress`：`ProgressTrack`，里面放 `ProgressIndicator`，按 `Min` 到 `Max`（默认 0 到 100）填充；指示条自己设的长度优先，设了 `FillWins` 时填充优先，自己的长度只在不确定时生效。
- `Avatar`：`AvatarImage` 和 `AvatarFallback`。`KeepPrevious` 在新图片加载时保留上一张，`LabelFunc` 让头像的名字跟随信号。`AvatarImage` 可以用 `Src` 或 `SrcFunc` 带自己的来源，`core.Image` 接受的各种来源都行，包括像素和数据，并用 `OnLoad`、`OnError` 等图片的回调监听加载。
- `Pagination`：各种 `Kind` 的 `PaginationControl`：上一页、下一页、首页、末页、页码或省略号，按 `base.PaginationItems(page, total, visible, boundaries)` 排布，或者按 `base.PaginationRange(page, total, siblings, boundaries)` 以当前页两侧的页数排布，翻页时列表长度不变。内置的一行也接受 `FirstLast` 和 `Boundaries`。
- `Scrollbar`：`ScrollbarThumb`。`PageOnTrackPress` 让按压轨道时朝按压处带动画翻一页，而不是把拇指移过去；拖动拇指时按 Escape 会回到拖动开始的位置。`AreaHovered` 在指针位于所属区域上时显示滚动条，`ForceMount` 让它一直显示，由应用按根视图的 `data-overflowing`、`data-scrolling`、`data-hovering` 和 `data-dragging` 状态隐藏。

```go
base.Progress{Value: copied.Get, Max: total, Parts: true, Label: "正在复制",
	Children: []core.Node{base.ProgressTrack{Class: "h-1 rounded-full bg-gray-200",
		Children: []core.Node{base.ProgressIndicator{Class: "rounded-full bg-blue-500"}}}}}
```

`Carousel` 的 `State` 由 `base.NewCarouselState(cx)` 创建，可以读出当前显示的幻灯片，并从任何地方的控件移动它；`CarouselPrevious`、`CarouselNext`、`CarouselPagination` 和 `CarouselPaginationItem` 接受它后可以放在轮播之外。`SlidesPerPage`（或按能放下多少张分页的 `FitPages`）、`Align`、`DragFree`、`SkipSnaps` 和 `Autoplay` 决定它怎样移动，自动播放在指针或焦点位于轮播上时暂停。`OnChanging` 在每次切换发生前收到它和原因 `CarouselReason`（拖动、按键、自动播放或控件），返回 false 即取消；状态的 `Offset` 和 `Progress` 随内容滚动变化，`Pages` 和 `PageOf` 给出幻灯片怎样分页，`Disabled` 让用户不能移动它；`Playing` 和 `OnPlayingChange` 让是否自动播放由应用掌握，状态的 `SetPlaying` 请求改变它。

没有 `Panels` 时，`ResizablePanelGroup` 的 `Children` 就是它的 `ResizablePanel` 和放在它们之间的 `ResizableHandle`。面板用 `SizePercent`、`MinPercent` 和 `MaxPercent` 按比例布局，设了 `Collapsible` 时折叠到 `CollapsedSize` 或占可用空间 `CollapsedPercent` 的尺寸，`Collapsed` 可由应用掌握，`AutoSave` 把布局保存在应用的存储里。面板分的是组内边距以内、除去手柄和 `Gap` 的空间。设了 `TakesRoom` 的手柄在布局中占据它的厚度，`OnDoublePress` 和 `Disabled` 属于单个手柄；组的 `HandleValuePercent` 和 `HandleValueText` 决定辅助技术读出的手柄取值，范围是 Home 和 End 能把面板调到的尺寸。`OnDragStart` 和 `OnDragEnd` 在手柄拖动开始和结束时收到通知，结束在 `OnResize` 之后。`OnResizing` 在布局每次变化前收到它和原因 `ResizeReason`，包括拖动的每一步，返回 false 即取消；设了 `Keyboard` 时手柄可以用 Tab 聚焦，方向键按 `Step` 移动，停在可折叠面板的最小尺寸，设了 `StepCollapses` 时再按一次就折叠，Shift、Page Up 和 Page Down 按 `LargeStep` 移动，Home 和 End 移到尽头，Enter 折叠或还原旁边的面板。拖动中按 Escape 会把布局恢复原样。

`base/toast` 的 `Toast` 接受 `Ref` 和 `Hooks`，用 `SwipeDirections` 支持多个滑动关闭方向，用 `SwipeValues` 读取滑动的位移，用 `NoAnnounce` 把播报交给应用。`SwipeDirectionsFunc` 让滑动方向（或不能滑动）随状态变化，例如通知能否关闭；`OnSwipeStart` 和 `OnSwipeEnd` 跟随滑动，便于应用在滑动期间暂停计时；`SwipeOnRoot` 直接移动根视图，不在外面另包一层视图；`Manager.Pause` 暂停单条通知的计时。

## Button

`base.Button` 的外观来自 `Style`，内容来自 `Children`。`OnPress` 在完整的按压后运行；`OnPressDown` 和 `OnPressUp` 跟随按压的开始和结束，用于你自己的反馈。

```go
base.Button{
	Label:   "保存",
	OnPress: func(core.PressEvent) { save() },
	Style: core.Style{Background: core.RGB(0x007aff), Padding: core.Symmetric(8, 14), CornerRadius: 8, AlignSelf: core.AlignStart,
		Active: &core.Style{Opacity: core.Alpha(0.85)}},
	Children: []core.Node{core.Text{Content: "保存", Style: core.Style{Color: core.RGB(0xffffff)}}},
}
```

`Disabled`、`Busy`、`Selected` 和 `Expanded` 把状态报告给应用、样式和辅助技术：仍在进行的操作用 `Busy`（以 `aria-busy:` 设置样式），开关按钮或列表的当前项用 `Selected`，展开控件用 `Expanded`。行或列表以其他方式到达按钮时，`NoFocus` 把它移出 Tab 停靠点。

## Checkbox

`base.Checkbox` 接受框的样式、指示器的样式，以及指示器里你自己的标记，标记根据应用保存的值显示。

```go
base.Checkbox{
	Checked:        done.Get,
	OnChange:       done.Set,
	Label:          "记住我",
	Style:          core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
	IndicatorStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), BorderWidth: 1, CornerRadius: 5},
	Indicator:      core.Icon{SVG: lucide.Check(), Style: core.Style{FontSize: 14}},
	Children:       []core.Node{core.Text{Content: "记住我"}},
}
```

指示器通过 `PartStates` 从框取得状态，所以 `checked:` class 可以给它设置样式，而它不会成为第二个停靠点。和 `Checkbox`、`Switch`、`Slider` 的每个部件一样，它接受 ref（`IndicatorRef`）和 `base.Hooks`（`IndicatorHooks`），组件库可以给它加上自己的 class 和状态；`NoIndicator` 省略它，由你在子元素里自己绘制。

需要修饰键时，设置 `OnChangeEvent func(checked bool, press core.PressEvent)`。它替代 `OnChange`，值仍由应用保存；列表可以用 `press.Modifiers.Shift` 选择范围。桌面和 Web 的空格/回车激活保留修饰键，应用快捷键会先处理按键；在 Windows 上，Alt 加空格或回车交给窗口菜单。在 TSX 中，`onChangeEvent` 接收 `{ checked, press }`。

## Switch

`base.Switch` 由轨道、轨道中的滑块，以及作为标签的子元素组成。按压报告它请求的值，即 `Checked` 的反面。

```go
base.Switch{
	Checked:    dark.Get,
	OnChange:   dark.Set,
	Label:      "深色外观",
	Style:      core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
	TrackStyle: core.Style{Width: core.Pt(38), Height: core.Pt(22), CornerRadius: 11},
	ThumbStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9},
}
```

轨道和滑块有各自的 `StyleFunc`，它们的状态样式跟随 `Checked`；`TrackRef`、`TrackHooks`、`ThumbRef` 和 `ThumbHooks` 作用于它们的视图，`NoTrack` 或 `NoThumb` 省略其中一个。`OnChangeEvent` 和 `Checkbox` 的一样，在值之外报告这次按压。

## Slider

`base.Slider` 接受 `base.SliderValue`：按顺序排列的值，每个值一个旋钮，可以是一个、表示范围的两个，或更多。轨道、指示器、范围和旋钮分别设置样式。

```go
level := core.NewSignal(cx, 3.0)
base.Slider{
	Value:      func() base.SliderValue { return base.SliderValue{level.Get()} },
	OnChange:   func(v base.SliderValue) { level.Set(v[0]) },
	Min:        func() float64 { return 0 },
	Max:        func() float64 { return 10 },
	Step:       func() float64 { return 1 },
	Label:      "等级",
	Style:      core.Style{Height: core.Pt(28)},
	TrackStyle: core.Style{Height: core.Pt(4), CornerRadius: 2},
	ThumbStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9},
}
```

`Min`、`Max` 和 `Step` 是响应式的 getter：改变它们的信号会更新已挂载的滑块及其无障碍范围，拖动中也一样。`Axis` 让它垂直，`Inverted` 把最小值放到另一端，`base.Progress` 的这两个字段也一样；`Marks` 在指示器上放置你自己的刻度，`OnChangeEnd` 在拖动停止时报告一次值。受控滑块在拖动中也跟随 `Value`，应用拦下或改写的值会立即显示。

`Thumbs` 给每个旋钮设置 `Ref`、`Hooks`、`Label` 和 `TestID`；没有标签的旋钮使用滑块的。`MinStepsBetweenThumbs` 让旋钮之间至少隔这么多步，`LargeStep` 是 Page Up、Page Down 和 Shift 加方向键移动的距离，未设置时为范围的十分之一。`TrackRef`、`IndicatorRef` 和 `RangeRef` 接受部件的 ref，旁边有对应的 `…Hooks`；`NoTrack` 或 `NoRange` 省略部件，没有轨道时由指示器接收按压。

## Rating

`base.Rating` 是没有外观的星级评分：你在 `Star` 里按每颗星的填充比例（0 到 1）绘制它，比例跟随分数或指针预览的分数。

```go
base.Rating{
	Value:    score.Get,
	OnChange: score.Set,
	Half:     true,
	Label:    "评分",
	Star: func(i int, fill func() float64) core.Node {
		return core.Icon{SVGFunc: func() *core.SVG { return starOf(fill()) }}
	},
}
```

按一颗星给出它的分数，设置 `Half` 时按到哪一半给出半星；再按当前分数会清除它，除非设置了 `NoClear`。它是一个可调节的 Tab 停靠点，响应方向键、Home 和 End，用 `ValueText` 朗读，默认是“3.5 星（满分 5 星）”；`Readonly` 的评分是以这段文字命名的图片。每颗星的视图在全满时是 `checked:`，部分填充时是 `indeterminate:`，指针预览时带 `data-preview:`。

## Select

`base.Select` 接受 `base.SelectItem` 和 `*string` 值，所以“未选择”是 `nil`。触发器、弹出层、行和分组的样式由你设置。

```go
choice := core.NewSignal[*string](cx, nil)
base.Select{
	Items: func() []base.SelectItem {
		return []base.SelectItem{{Value: "s", Title: "小"}, {Value: "m", Title: "中"}}
	},
	Value:      choice.Get,
	OnChange:   func(c base.SelectChange) { choice.Set(c.Value) },
	Label:      "尺寸",
	Style:      core.Style{Height: core.Pt(28), Padding: core.Symmetric(4, 10), BorderWidth: 1, CornerRadius: 6},
	PopupStyle: core.Style{Padding: core.All(4), CornerRadius: 8},
	ItemStyle:  core.Style{Padding: core.Symmetric(4, 8), CornerRadius: 4},
}
```

相邻的同 `Group` 项共用一个表头，typeahead 按项的标题匹配，`SearchField` 绘制你自己的搜索框，`Cleanable` 显示清除按钮。`OnChange` 收到 `base.SelectChange`：值、它的 `Reason`（点按某行、Return、typeahead、清除按钮或全选）以及造成它的 `Press`，其 `Keyboard` 表示由按键造成。`OnCancel` 收到 Escape、返回和点击外部，并带上原因。在桌面上，触发器在按键按下时打开列表，拖到某行上松开即选中该行。`Multiple` 在 `Values` 里保存多个值，每次选择切换一项并保持列表打开。`Loading`、`Error` 和 `OnLoadMore` 跟随列表接近末尾时加载的项，`ValueTitle` 给出项尚未到来的值的标题。

设置 `Parts: true` 后，由应用放置内含 `SelectValue` 的 `SelectTrigger`、`SelectClear`，以及装着 `SelectSearch`、`SelectList`、`SelectEmpty`、`SelectStatus`、`SelectSeparator` 和（`Multiple` 时）`SelectAll` 的 `SelectContent`。`SelectList.Item` 生成每一行 `SelectOption`，行内内容通过 `base.SelectItemStateOf(cx)` 读取它的值、标题、高亮、选中状态以及查询匹配到的标题片段。每个部件都接受 `Ref` 和 `Hooks`；行的高亮、选中和禁用状态以及触发器的 `data-placeholder` 都是部件状态。`KeepMounted`、`PopupRef` 和报告弹层实际方向、对齐与尺寸的 `OnPosition` 设置弹层，`NoItemAlign` 让弹层按 `Placement` 和 `Align` 放置，而不是把选中行对齐到触发器上。

`base.Combobox` 是同一列表上方的输入框，除 `ComboboxInput`、`ComboboxTrigger` 和 `ComboboxClear` 外使用同样的弹层部件。`Filter` 决定输入如何匹配标题（包含、词首、前缀、模糊或不过滤），`Match` 是应用自己的匹配方式。设置 `Autocomplete` 后，输入的文本就是值：`InlineComplete` 在输入框里补全第一个匹配项的标题，按 End 或 Right 接受；`SubmitOnSelect` 把选择报告给 `OnSubmit`；`OpenOnFocus` 在输入框获得焦点时打开列表。输入停顿后，读屏软件会播报匹配项的数量。

## Tabs

`base.Tabs` 包含 `base.Tab`，由 `IndicatorStyle` 绘制指示器；应用保存选中的标签。`base.Tab.OnPress` 在每次按压时运行，包括已选中的标签。

```go
base.Tabs{Label: "分区", IndicatorStyle: core.Style{Height: core.Pt(2), Background: core.RGB(0x007aff)}, Children: []core.Node{
	base.Tab{Label: "概览", Selected: func() bool { return section.Get() == "overview" },
		OnPress: func(core.PressEvent) { section.Set("overview") }, Children: []core.Node{core.Text{Content: "概览"}}},
	base.Tab{Label: "动态", Selected: func() bool { return section.Get() == "activity" },
		OnPress: func(core.PressEvent) { section.Set("activity") }, Children: []core.Node{core.Text{Content: "动态"}}},
}}
```

## Dialog

`base.Dialog` 接受背景、图层和弹出层的样式、一个 `Animation` 或 `TransitionShader`，以及你的子元素。`Open`、`DefaultOpen` 和 `OnOpenChange` 控制它；`OnOpen`、`OnClose` 和 `OnCancel` 报告发生了什么，`OnCancel` 带上 `Reason`，`MayClose` 可以拒绝一次关闭。`Modality` 设为 `DialogTrapFocus` 时只把焦点留在弹出层里、应用仍可使用，设为 `DialogNonModal` 时焦点也不受限，`ModalWhen` 让对话框只在它成立时模态。`KeepMounted` 在关闭期间保留内容及其状态。弹出层打开时获得焦点、关闭时交还，`InitialFocus` 和 `FinalFocus` 可以指定别的视图；`PopupRef`、`PopupHooks`、`PopupLabelledBy` 和 `PopupDescribedBy` 作用于它的视图。作为 `State` 传入、或在内容里用 `base.PopupStateOf` 读到的 `base.PopupState` 说明它是否打开、原因、`MotionPhase` 以及嵌套在其中的弹层，这些弹层随它一起关闭。`OnConfirm` 是默认操作：Return 执行它，然后以 `ReasonSelect` 关闭对话框；键盘焦点在自己接收 Return 的按钮或输入框上，或上方另有模态层时除外。`Role` 和 `AccessibilityDescription` 决定屏幕阅读器读出的内容，确认框用 `RoleAlertDialog`。`NoCloseOnSwipe` 让 iOS 的滑动不关闭它，`Presentation` 选择 iOS 的呈现方式，`StatusBar` 在打开期间改变状态栏。

`base.Sheet` 是任意一侧的面板，带背景和你的内容；设置 `CloseOnSwipe` 后，它跟随朝所在边的拖动，超过阈值后关闭，`OnProgress` 报告它拉进来多少，`EdgeSwipe` 让从窗口边缘拖入时打开它。它和 `base.Dialog` 一样接受 `OnConfirm`、`Role`、`AccessibilityDescription`、`ModalWhen`、`KeepMounted`、`MayClose`、`State` 和弹出层的属性。`base.Popover`、`base.HoverCard` 和 `base.Tooltip` 在适用处也接受它们，另有 `Anchor`，用你的视图代替触发器来定位，以及 `OnPosition`，收到带方向、对齐和 `ArrowRef` 箭头偏移的 `base.PopupPosition`；`base.Popover` 还接受用于触发器的 `Disabled`，以及返回 false 即保持关闭的 `OnPress`。`base.ShowAlertDialog` 显示系统的警告框或操作表，按钮按角色区分：

```go
base.ShowAlertDialog(cx, base.AlertDialog{
	Title: "删除这条笔记？",
	Actions: []core.AlertAction{
		{Label: "取消", Role: core.AlertCancel},
		{Label: "删除", Role: core.AlertDestructive},
	},
}, func(label string) {
	if label == "删除" {
		remove()
	}
})
```

## Menu

`base.Menu` 从你自己的触发器打开 `base.MenuItem`，`base.ContextMenu` 在指针处打开。条目报告 `OnSelect`，除非设置 `NoCloseOnSelect`，否则关闭菜单；`Checked` 让它成为可勾选条目，`Indicator` 在内容前绘制你的标记，`Role` 选择辅助技术听到的内容：菜单项、复选框或单选项。`base.Submenu` 包含更多条目。

```go
base.Menu{Trigger: core.Text{Content: "操作"}, Children: []core.Node{
	base.MenuItem{Label: "显示侧边栏", Checked: sidebar.Get, OnSelect: func() { sidebar.Set(!sidebar.Get()) }},
	base.Submenu{Label: "分享", Children: []core.Node{
		base.MenuItem{Label: "复制链接", OnSelect: copyLink},
		base.MenuItem{Label: "邮件", OnSelect: emailLink},
	}},
}}
```

桌面上由 `Placement`、`Align`、`Offset` 和 `Margin` 定位弹出层，`PopupStyle` 和 `BackdropStyle` 设置它的样式。

## EmojiPicker

`base.EmojiPicker` 按应用语言（或显式传入的 `Languages` / `LanguagesFunc`）的本地化 CLDR 名称、关键词和短代码搜索所有 Unicode 表情，提供分类标签、可选的 `Recent` 最近使用、肤色选择、键盘导航和虚拟化网格。所有默认文案和分类名都来自 `base/locales`，表情数据仅在使用 `EmojiPicker` 或其查询函数（`base.SearchEmojis`、`base.EmojisInCategory`、`base.EmojiByString`）时才会被链接。

```go
base.EmojiPicker{
	Recent:   recent.Get,
	OnSelect: func(e base.Emoji) { insert(e.Emoji) },
	Style:    core.Style{Width: core.Pt(320), Height: core.Pt(360)},
}
```

`Category` 和 `DefaultCategory` 选择浏览分类。分类标签与肤色选项各自只有一个 Tab 停靠点，可通过方向键切换。`EmojiPickerRef` 提供 `Focus`、`Query`、`SetQuery`、`SetCategory` 和 `MatchedCount`，带样式版本使用同一份查询状态。`LabelFunc`、`SearchLabelFunc` 和 `PlaceholderFunc` 可原位更新文案。`Emoji.WithSkinTone` 会将所选肤色同时应用到双人表情中的两个人，默认肤色恢复为中性形式；直接按表情搜索时保留其完整序列。

如需带主题外观的版本（包含 Lucide 分类图标、可清除搜索框、高亮表情预览与肤色色块），请使用 `ui.EmojiPicker`。
