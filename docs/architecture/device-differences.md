# Device differences

Every place a component in `base` or `ui` changes by device, and what decides it. Read this before branching a component on `Env.Desktop`, `Env.Idiom`, `Env.OS` or a width, and add the branch here.

## Rules

- Keep a control's look, size and form the same on every device unless the app asks. `ui`'s touch sizes, small windows' forms and system controls follow only the app's `ui.SetAdapt` ([adapting](themes.md#adapting)); `core` and `base` never change a size or form by device.
- Let the app ask for a different size or form through `ui.SetAdapt`, a field or a style, never a field per component for what `SetAdapt` decides.
- Branch on its own only for what a device cannot do, such as hover without a pointer, or a resize handle's 3-point band, which a finger cannot take.
- Never branch by device in `core` or `base` ([principles](../../AGENTS.md#principles)); the branches of `base` below follow what an input can do, such as hover or a held finger.
- Use `ui.Touch` for a branch on input, and the setting (`touchForm`, `compactForms`, `AdaptOf`) for a size, form or look. Use `Env.Idiom` or `Env.OS` only when touch is not the reason, and never to leave the web out: a phone's browser is a touch device. A TV takes no touches: its remote moves a focus, so `ui.Touch` is false there and `TouchAuto` leaves its sizes alone.

Other sizes are constants: `ui.ButtonHeight` is a default button's 28 points without touch sizes, [`Button` and `Tabs`](themes.md#variants-and-sizes) taking another size when an app asks for one, and `ui.RowHeight` 36 on every device. `Button.Style`, a field's `Style` and `OtpInput`’s `Size`, `CellWidth` and `CellHeight` take the app’s dimensions either way.

## Adapting

What `ui.SetAdapt` turns on is listed in [themes](themes.md#adapting): with `Touch`, taller buttons, fields as tall as a default button, larger OTP cells and form rows and a `NumberInput`'s minus and plus, on touch devices under `TouchAuto`; with `Compact`, dialogs, menus and dropdowns as sheets and a `CommandDialog` of no fixed width, in windows narrower than 600 points under `CompactAuto`; with `System`, the platform's `Switch`, on macOS and iOS under `SystemAuto`. `ui.MenuItem` rows follow the presentation: 26 points in a popup and 44 across a sheet, which also hides `Shortcut`.

## Presentation

| Component | Wide | Narrow | Decided by |
| --- | --- | --- | --- |
| `ui/commitgraph.View` | Refs, subject, author, hash and date | Refs, subject and author's avatar | Width under 560 points |

`base`'s `Menu`, `ContextMenu`, `Select`, `Combobox` and `DatePicker` are popups unless the app sets `Presentation` to `PresentSheet`, and `dock.Area` keeps its panels docked unless the app makes it `Compact`: `base` chooses neither by device (decided by the user, 2026-11-12).

## Hover and pointer

Touch screens have no pointer, so these exist on desktops alone.

| Component | Desktop only |
| --- | --- |
| `base.Tooltip`, `View.Tooltip` | Opening on hover; the app can still open a controlled tooltip on touch screens |
| `ui.Rating` | The hovered star preview |
| `ui.AvatarGroup` | The fan on hover and each member's tooltip |
| `ui.MenuItem` | Row hover in a popup |
| `base/diff` | A drag over the line numbers selects lines |
| `base/datatable` | Its own scroll bars; touch screens show the system's indicator |

`ui.HandleThumb` covers the same gap the other way. Phones have no resize cursor, so a handle shows a pill while pressed.

## Touch input

| Component | Desktop | Touch screen |
| --- | --- | --- |
| `base.ResizeHandle`, `base.ResizablePanelGroup` | 3-point band | 10 more points either side, since 3 points cannot take a finger |
| `base.Popover` | A press outside closes and goes on | A transparent backdrop takes the press |
| `base/dock` tab drag | Starts after moving | Starts after a long press |
| `base/editor` | Press places the caret, drag selects | Tap, long press and selection handles |
| `base/terminal` | No key bar | A bar of keys over the software keyboard, unless `NoKeyBar` is set |
| `base/camera` pan inertia | Mouse and pen pans stop where released | Touch and touchpad pans glide on with inertia (`PanEvent.Pointer`) |

## Keyboard and focus

| Component | Desktop | Touch screen |
| --- | --- | --- |
| `base.List` | One Tab stop with a focus ring; a double press activates | No focus stop; a tap activates, or toggles in `Multiple` |
| `base.Combobox` | Focusing the input leaves the list closed; pressing the trigger focuses the input (`Env.HardwareKeyboard`) | Focusing the input opens the list; pressing the trigger leaves focus alone |
| `base.NumberInput` | Pressing a stepper focuses the input (`Env.HardwareKeyboard`) | Pressing a stepper leaves focus alone |
| `ui.Slider`, `ui.Rating` | A press focuses and rings the control | No focus |
| `ui/chat` effort picker | Takes focus as it opens | Leaves the focus alone |
| `ui/chat` composer | Return submits | Return adds a line |

## System look

| Component | Differs on | What differs |
| --- | --- | --- |
| `ui.TabShell` | iOS | Floats over the content when it uses the system's tab bar |
| `ui.TabShell` | iOS, Android | The system's tab bar when every tab has a `SystemIcon` or an `Icon`, whose SVG shows where `SystemIcon` names no SF Symbol on iOS or drawable on Android. watchOS, which reports iOS, gets the drawn bar |
| `ui.NavPage` | iOS, Android | iOS: the system's transparent header over the page, with its own glass, title and back button; content scrolls under it with a progressive blur. Android: Material 3's transparent 64 dp toolbar over the page, with a 22 sp title, back arrow and the header's views below the status bar, and a 152 dp large title that collapses as the scroll view at the top of the page scrolls under it with a progressive blur (API 31+ `RenderEffect`, translucent scrim before API 31); explicit custom header backgrounds override transparency. A page's own `Header` becomes the title view on both, filling the room between its ends when its views grow or take a percentage width and taking its content's size otherwise, keeping the page's left and right views; elsewhere, including watchOS, it is drawn above the page at the page's width |
| `ui/chat` glass surfaces | macOS, iOS, Windows | No drawn rim, as the system's glass draws its own |
| `ui/filepicker` | macOS | Shortcuts use Command instead of Control |
| `core.Input`'s and `base.Command`'s `InputSource` | macOS, Windows, Linux | Selects the keyboard input source; nothing elsewhere |
