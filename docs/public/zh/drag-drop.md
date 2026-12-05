---
title: 拖放
description: 在视图之间拖动值，以及把文件拖出应用。
group: 核心概念
order: 29
---

## 应用内拖放

`base/dragdrop` 在同一个 `Area` 中连接 `Source` 和 `Target`：

```go
import "github.com/nsgo-dev/nsgo/base/dragdrop"

dragdrop.Area{Children: []core.Node{
	dragdrop.Source{
		View: core.View{
			Label: "Film", TestID: "poster",
			Style: core.Style{Width: core.Pt(80), Height: core.Pt(80)},
			Children: []core.Node{core.Text{Content: "Poster"}},
		},
		Data: func() any { return filmID },
		Preview: func(any) core.Node { return core.Text{Content: "Film"} },
	},
	dragdrop.Target{
		View: core.View{
			TestID: "playlist",
			Style: core.Style{Width: core.Pt(160), Height: core.Pt(80)},
			Children: []core.Node{core.Text{Content: "Playlist"}},
		},
		Accept: func(value any) bool { _, ok := value.(string); return ok },
		OnDrop: func(e dragdrop.Event) { addToPlaylist(e.Data.(string)) },
	},
}}
```

- `Data` 在开始拖动时运行。返回切片可以一起拖动多个条目；返回 nil 则禁止拖动。
- `Preview` 跟随指针；没有时显示来源的标签。
- `Accept` 决定目标接受什么，`OnDrop` 处理放下。`OnEnter` 和 `OnLeave` 可以高亮目标。
- `Activation: dragdrop.AfterLongPress` 等待长按，这样滑动仍然能滚动。
- `OnEnd` 报告是否放下了。

拖动只是捷径：请为同一操作提供菜单项或按钮。用 `app.DragTo("id:poster", "id:playlist")` 测试（[测试](testing.md)）。

从其他应用拖入的文件通过 `OnFileDrop` 到达。

## 把文件拖出应用

在桌面上，`Desktop.DragFiles` 让视图把文件拖到访达、资源管理器、邮件或任何接受文件的应用：

```go
core.View{
	Label: "Recording", OnPress: func(core.PressEvent) { open(rec) },
	Desktop: core.DesktopViewProps{
		DragFiles:      func() []string { return []string{rec.Path} },
		OnDragFilesEnd: func(op core.DragOperation) { status.Set(op.String()) },
	},
	Children: []core.Node{thumbnail(rec)},
}
```

- 对方应用复制文件；`DragFilesMove` 允许它移动文件。
- `OnDragFilesEnd` 报告 `core.DragCopied`、`DragMoved`、`DragLinked` 或 `DragCancelled`。
- 手机和 Web 忽略它。

用 `app.DragFilesOut("id:recording", core.DragCopied)` 测试。
