# Themes

How an app, a component library and an embedding host give the UI its colors in both appearances, and how a subtree takes another theme or appearance. Read this before changing `core/theme.go` or the gallery's look.

## Model

A `core.Theme` is one look in both appearances: a `Palette` for light and one for dark, a corner radius and font families. Its roles are NSGo's, and `DefaultTheme`, which a tree shows until the app sets a theme, holds a look with no character of its own and every role `ui` reads, neutral grays and macOS's blue as the accent, `#007AFF` in light and `#0A84FF` in dark:

| Role | What it colors |
| --- | --- |
| `Background` | The page |
| `Surface`, `SurfaceHover`, `SurfacePressed` | A card or control, under the pointer, held down |
| `Border` | Edges and separators, the text's color at 16% |
| `Text`, `TextMuted` | Text and secondary text |
| `Accent`, `AccentHover`, `AccentPressed`, `AccentText` | The accent fill, its states, what is drawn on it |
| `Danger`, `Warning`, `Success` | Semantic colors |
| `Selection`, `Focus`, `Scrollbar` | Selected text, focus rings, scroll indicators |

`Palette.Colors` holds roles a library or app adds by name (`inset`, `info`), which `Palette.Color` and `SetColor` reach as they reach the fields, by their names in lower camel case. Gradients, shadows and other finishes are not colors and stay in the library's code, chosen by `Dark`.

Overlays (muted and faint text, hover, press, edges, scroll bars, switch tracks) are the text's color at a lower opacity, so one role holds on every surface and over glass. `ui.Alpha` replaces a color's opacity rather than scaling it, so a fainter edge takes `line`, the hairlines' role, not `Alpha(Border, …)`; `Mix` keeps working. `Fins.Menu` draws floating popups opaque on `Surface` (since anchored overlays render outside the window on desktops) and uses macOS's system menu vibrancy (`core.BackdropRegular`) over a translucent surface tint on native macOS. A dialog's rim is the one solid edge (`Fins.Dialog`), mixed from the page and the text, with more of the text in light, since what shows through it there is the dim and its own shadow.

## Scope

- `cx.SetTheme(t)` gives `cx` and what it builds from then on `t`; at the root it is the app's. A deeper call wins for its subtree, so a sidebar can carry another theme. Calling it again changes it; a theme changed after it is set is not followed, so a change sets a changed copy. Classes recognize custom color names from that subtree's theme in either appearance and from the host's tokens ([hosts](#hosts)); another theme or engine cannot register names for it or clear its cache. `core.UnknownClasses`, which has no scope, always checks the default theme.
- `cx.SetSubtreeAppearance(a)` forces light or dark for `cx` and what it builds from then on; `AppearanceSystem` follows the appearance above. `cx.SetAppearance` keeps forcing the app's, with its window chrome.
- `cx.Theme()`, `cx.Palette()` and `cx.Dark()` read the nearest theme, its palette in the appearance its subtree shows, and that appearance. They are tracked, so a `StyleFunc` that reads them follows every change without a rebuild.
- Both setters keep a signal in the scope's values, as `core.Key` does; a node made under a forced subtree binds the nearest one, so lookups cost nothing until an app forces one.
- `base` components read no theme. `Editor`, `DiffView` and highlighting follow `cx.Dark()`, so they match their subtree. `TestBaseComponentsDoNotReadTheme` (`internal/moduletest`) type-checks `base` and fails a package that calls `cx.Palette()`, `cx.Theme()` or `core.DefaultTheme()`, or `cx.Dark()` outside those three.

Without an explicit text color above, text, icons and `CurrentColor` take the subtree's `Palette.Text`, including host overrides, and follow changes in place. Default ink stays distinct from an explicit inherited color, so a nested theme or forced appearance supplies its own default. Views of one owner share a palette binding, released with the owner; discarded views leave it.

Native views follow a subtree's forced appearance through `ViewProps.Appearance`, which each node carries: `NSView.appearance` on macOS, `overrideUserInterfaceStyle` on iOS, `color-scheme` on the web. Windows, Linux and Android scope appearance per window only, so their native parts keep the app's.

## Theme files

`core.ParseTheme` reads a theme file over `DefaultTheme`, which an app embeds with `go:embed` and gives to `SetTheme`:

```yaml
radius: 8
light:
  background: "#fbfbfb"
  inset: "#f1f1f1" # a role of Palette.Colors
dark:
  background: "#1f1f1f"
```

Values are CSS colors. JSON is YAML, so a theme exported as JSON reads too.

It reads a shadcn/ui theme file too, as NSH's apps write theirs: the CSS variables of `cssVars`' `theme`, `light` and `dark` sections, where a value may name another (`var(--brand)`) and dark's go over light's. A variable that is a color is a role of the palettes, which classes name (`bg-muted-foreground`); the others are `Theme.Tokens` (`radius-card: 16px`), `radius`, `font-sans` and `font-mono` setting `Radius`, `Sans` and `Mono` too. `DefaultTheme` holds shadcn/ui's neutral tokens under their names, but those that name the palette's roles (`background`, `border`, `accent`), so NSH's apps without a theme of their own still resolve them. An app [nsgo-tsx](https://github.com/nsgo-dev/nsgo-tsx) compiles names its theme file in that plugin's `theme` setting.

## Tailwind

`Theme.Tailwind` extends Tailwind's default theme for the classes of the theme's subtree, as NSH's `nsh.json` `tailwind` does: `core.ParseTailwind` reads its colors (with shades and `DEFAULT`), spacing, rem, breakpoints, containers, font families, sizes and weights, tracking, leading, radii, shadows, inset and drop shadows, blurs, perspectives, aspect ratios and easings, an entry of a known name replacing the default's and an unknown key an error. Each class string is parsed once per Tailwind theme. An app nsgo-tsx compiles writes it in that plugin's `tailwind` setting, which the compiler checks, so a mistake fails the build. Classes also read the theme's lengths as variables: `rounded-(--radius)`, `text-(length:--font-size)`, and `font-(family-name:--font-mono)` its families.

## Hosts

An embedding host's `core.Tokens` go over every theme's palette by the same role names: `Values` in both appearances, `Dark` over them where a subtree shows dark. A value that is no color is dropped. A token's name is a color classes name in that host's app while the host gives it (`bg-brand`), as a theme's are.

## Color schemes

A `core.ColorScheme` maps colors from the space an app writes them in to another scheme's, so an app written in one palette, such as a dark flavor, shows in any scheme it offers without a second set of colors: `theme.Mapped(s)` returns a copy of a theme with every color of both palettes, roles and `Colors` alike, passed through `s.Map`, and an app maps a color it holds outside the theme with `s.Map` itself. Mapping keeps alpha and the zero `Color`, which means unset, and leaves `Theme.Tailwind` alone. A scheme is a mechanism; which palette is the source and which schemes an app offers are the app's.

| Scheme | Parameters | How it maps |
| --- | --- | --- |
| `AnchorScheme` | Pairs of opaque anchors, `NewAnchorScheme(from, to)` | Each anchor maps to its counterpart exactly; other colors follow a polyharmonic spline in OKLab over an affine fit, so far from the anchors the mapping keeps their overall shift. Anchors in a plane, as grays are, fit a constant instead |
| `OKLCHScheme` | Lightness range, hue turn, chroma change | Moves colors in OKLCH; `Lightness: {1, 0}` turns a dark palette light |
| `HCTScheme` | Tone range, hue turn, chroma change | Moves colors in Material's HCT, as Android's dynamic colors measure them |

The zero values of `OKLCHScheme` and `HCTScheme` map every color to itself. A mapped color past sRGB keeps its lightness, or tone, and hue, and takes the most chroma sRGB has there. Between anchors that lie close to other anchors, a spline can overshoot slightly: Catppuccin Mocha's text sits near its lavender, so the color between its text and subtext maps about 0.01 lighter than Latte's two.

`internal/colorspace` holds the conversions: sRGB's transfer function and luminance, OKLab and OKLCH, and HCT, ported from Material Color Utilities with the solver's matrices derived from the viewing conditions. Gradients, `base`'s color picker, plots, the terminal's contrast and the tool's launch screens compute through it too.

### System accent

`cx.Env().SystemAccent()` returns the accent color the user chose in the system and `false` when the user left the system's default or the platform reports none, backed by `driver.Environment.Accent` and pinned in tests with `nsgotest.Environment`. On macOS, `systemAccent` checks `NSUserDefaults` for `AppleAccentColor` first so Multicolor returns `(0, false)` instead of reading back the accent `input.followAccent` sets through `_setAccentColor:`; when present, it resolves `NSColor.controlAccentColor` in `NSAppearanceNameAqua` so forcing light or dark appearance leaves the seed color unchanged, and refreshes on `NSSystemColorsDidChangeNotification`. Other platforms report `(0, false)` for now ([roadmap](../roadmap.md)).

## ui

`ui` styles `base`, as NSH's gallery does with `examples/nsh-gallery-ui`, in NSGo's own look, for apps and the gallery alike: flat bordered cards and controls, controls 28 pt tall in 13 pt text by default, with touch sizes, small windows' sheets and the platform's switch an app turns on with `ui.SetAdapt` ([adapting](#adapting)). Its components read their roles from `Palette.Colors`, which `core.DefaultTheme` holds, so an app needs no theme to show them right. It holds `ui.WarmDuskTheme` (Warm Dusk, 暖暮), a warm palette with a terracotta accent, which an app passes to `SetTheme` and the gallery's settings offer, its finishes, which take what floats from the theme's colors, and motion, and components written as structs with a `Render` method (`ui.Button{Text: …, Variant: ui.ButtonSecondary, OnPress: …}`): controls, popups, menus, panels, navigation, shells, lists and a tree, form fields, settings, images, and `ui/chat`, a conversation (`chat.FloatingConversation`, `chat.Turn` with its `chat.Reasoning` and `chat.Actions`, `chat.Composer` and their chips, pickers and meters, `ui/chat`'s own). What only the gallery's demos share is in `examples/gallery/parts.go`. Each reads its colors where it is built, so a subtree's theme reaches it, and reads `ui.ColorsOf`, `ui.TintsOf` and `ui.FinOf` only inside a `StyleFunc`, a `Draw` or another function the engine runs again, as NSH's styles read its colors: a change of theme or appearance restyles every view in place, keeping scroll positions and state. Each color is a method (`colors.Text()`), and a method value (`colors.Text`) is a color to hand on; `colors.Now()` reads them all at once for a `Draw`, and `ui.Themed` holds a component's styles by part for its `StylesFunc` or a `TextView`'s `StyleOf`. `TestAppearanceRestylesInPlace` checks every demo against a fresh dark build, and the package's own every component.

`ui.Link.Style.Color` overrides the accent for its text and hover underline; its text inherits from the press target, so hover colors and appearance changes reach both.

Every `base` part style has a `…StyleFunc` (`DataTable`, `Editor` and `DiffView` a `StylesFunc`, `TextView` a `StyleOf`), as `core.Span` has, so an app restyles them in place too.

### Variants and sizes

Each `ui` component that has several looks takes `Variant`, a type of its own whose zero value is the default. A `Variant` type names only looks its component draws, the color it shows included: `BadgeVariant`, `ButtonVariant`, `CollapsibleVariant`, `HoldVariant`, `IconButtonVariant`, `MenuItemVariant`, `MeterVariant`, `SpinnerVariant` and `TabsVariant`.

Most components have one size, so controls line up without an app choosing. `Button`, `Tabs` and `Switch` take `Size`, a `ui.Size` whose zero value is the default; these are their measures without [touch sizes](#adapting):

| `ui.Size` | Height | Text | Icon in a button |
| --- | --- | --- | --- |
| `SizeSmall` | 24 pt | 12 pt | 12 pt |
| `SizeDefault` | 28 pt | 13 pt | 14 pt |
| `SizeLarge` | 32 pt | 14 pt | 16 pt |

A `Switch` has a track of its own: 30 × 16, 40 × 20 and 48 × 24 pt. `Size.Height` gives the height without touch sizes, for what lines up with a control.

- `Size` is `core.Points` on `Avatar`, `AvatarGroup`, `IconButton`, `ProgressRing` and `Spinner`: each is one shape that lines up with what surrounds it at any scale. `Button.Side` is the same for a button of an icon alone, since `Menu` takes a `Button` as its trigger.
- `Button.Style` is merged onto the pressable, whose face fills its content box, so an app can make a button fill its row or choose another size. `OtpInput.Size` sets both cell dimensions, 36 pt or 44 with touch sizes; `CellWidth` and `CellHeight` override either dimension, and `TextStyle`, `CornerRadius` and `CaretHeight` customize the cell’s typography, corners and caret.
- Fields take no `Size`: a single-line field is as tall as a default `Button` with touch sizes or without, and an `Input`'s, a `Select`'s or a `DatePicker`'s `Style` sets its height, padding and type, as `Height: core.Pt(ui.SizeSmall.Height())` with `FontSize: 12` lines one up with small buttons. A multiline `Input` grows from three lines either way.
- A field that changes a component's form or behavior is neither: `Pagination.Compact` and `Stepper.Compact` choose what shows, `Tabs.Equal` how tabs share the width, and `Dialog.Bare` what the surface leaves to its content.

### Adapting

`ui.SetAdapt(cx, a)` gives a subtree its `ui.Adapt`, a context key a deeper call overrides, which `ui.AdaptOf` reads so a subtree changes one way alone. Each way takes a mode type of its own, off, automatic or on (`ui.TouchOff`, `ui.TouchAuto`, `ui.TouchOn`; `ui.CompactOff`…; `ui.SystemOff`…), so a mode cannot go to another way, and the zero value adapts in none, the same sizes, forms and looks on every device and at any size. One setting replaced what grew on its own and what each app set per component: `Button` grew on touch idioms while fields did not, menus and pickers took a `Presentation`, and `Switch` a `SwitchSystem` variant (#3349).

| Way | Its `Auto` applies it | What it changes |
| --- | --- | --- |
| `Touch` | Where `ui.Touch` reports touches, the web's phones included, as no branch reads `Env.OS` | `Button`, and `Menu` and `Popover` triggers drawn by one, 40, 44 and 48 pt for `SizeSmall`, `SizeDefault` and `SizeLarge`, grown by their padding around a line of the size's height, and 16, 20 and 24 pt at the sides (a height the app's `Style` sets keeps the desktop's measures); single-line `Input`, the input in `FormField`, the `Select`, `Combobox`, `DatePicker` and `NumberInput` faces and `TagInput`'s minimum 44 pt, a default button's height; `OtpInput` cells 44 pt; `FormRow`, `FormField` and `Settings` rows at least 48 pt; `NumberInput`'s minus and plus |
| `Compact` | While the window is narrower than `ui.CompactWidth`, 600 pt, as `dock.Area.Compact` is NSH's; the components build again as the window crosses it | `Dialog` a bottom sheet with its footer stacked; `CommandDialog` of no fixed 640-point width; `Menu`, `ContextMenu`, `Select`, `Combobox` and `DatePicker` `base.PresentSheet`, `MenuItem` rows 44 pt |
| `System` | On macOS and iOS, whose apps look their system's; `SystemOn` adds the other platforms that have the control, Android | `Switch` the platform's own (`core.SystemSwitch`): NSSwitch, UISwitch or Android's Material 3 switch, sized as the system's, `Size` choosing macOS's control size or Android's density variants; ui's look on a watch and elsewhere |

`TouchOn` and `CompactOn` apply a way everywhere, as touch sizes on a kiosk or sheets on a desktop. `nsgo init`'s templates set `TouchAuto` and `CompactAuto` at their roots; the gallery sets none, and a playground whose component follows a way shows it as a knob, Off, Auto or On (`Playground.Adapt`), building its styled stage under it. `base.Presentation` stays `base`'s explicit input, which `ui` passes from `Compact`. What follows what an input cannot do stays on `Env.Pointer()` (`ui.Touch`) and `Env.HardwareKeyboard()` whatever the setting: hover-only reveals, shortcut hints, a field left unfocused so the keyboard stays down, and the resize handle's band ([device differences](device-differences.md)).

## Departures from NSH

| NSH | NSGo | Why |
| --- | --- | --- |
| shadcn's roles from `nsh.json`, as Tailwind tokens | Roles as typed fields of a Go value, plus named ones (shadcn/ui's and `ui`'s among them), which classes name in kebab case | Go code reads the fields |
| Black when no text color is set | The subtree's palette text color | Unstyled text and monochrome icons stay readable in both appearances |
| One theme per engine | A theme and an appearance per subtree | Apps can theme a sidebar or panel apart |
| A theme file in `nsh.json` | `ParseTheme` over an embedded file | Go embeds files itself; the tool stays out of it |
| `nsh.json`'s `tailwind`, one per engine | `Theme.Tailwind`, per subtree; nsgo-tsx's plugin setting `tailwind` | It travels with the theme a subtree takes |
| `env()` variables of any edge on any side | Each side's own edge's | `PaddingEnv` holds one term per side ([styles](styles.md)) |
