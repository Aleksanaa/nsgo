---
title: Checkbox
description: A check box, checked, unchecked or indeterminate.
group: Components
order: 44
---

`ui.Checkbox` is a box with a label. The app holds whether it is checked and updates it in `OnChange`.

```go preview=checkbox/basic
done := core.NewSignal(cx, false)
ui.Checkbox{Checked: done.Get, OnChange: done.Set, Text: "Remember me"}
```

## States

- `Indeterminate` shows a mixed state, such as "select all" over a partial selection.
- `Disabled` stops presses and focus.

```go preview=checkbox/indeterminate height=220
ui.Checkbox{
	Checked:       func() bool { return chosen.Get() == len(files) },
	Indeterminate: func() bool { return chosen.Get() > 0 && chosen.Get() < len(files) },
	OnChange:      chooseAll,
	Text:          "Select all",
}
```

## Shift to select a range

`OnChangeEvent` replaces `OnChange` and also gets the press, with its modifier keys:

```go
ui.Checkbox{Checked: done.Get, Text: "Remember me", OnChangeEvent: func(next bool, press core.PressEvent) {
	if press.Modifiers.Shift {
		chooseRange(next)
		return
	}
	done.Set(next)
}}
```

## Accessibility

It reads as a checkbox with its state, named by `Text` or `Label`. Space toggles it.

Need your own look? Use [`base.Checkbox`](../authoring/base.md#checkbox).
