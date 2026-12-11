# Reactive component properties (`X` / `XFunc`)

NSGo exposes reactive component properties as twin struct fields `X T` and `XFunc func() T` (see [Core](core.md#elements-and-components)). Issue [#3768](https://github.com/nsgo-dev/nsgo/issues/3768) evaluated whether unifying those twin pairs into a single-field abstraction—such as a generic `Value[T]` struct, a `Prop[T]` interface, or typed option/builder helpers—would deliver a net win in ergonomics, safety, and runtime cost.

## Decision

**Keep the `X` / `XFunc` twin-field convention.** Do not migrate `core`, `base`, `ui`, `mobile`, `desktop`, or `web` to `Value[T]`, `Prop[T]`, or option/builder constructors.

The prototype and repository audit establish four decisive reasons:

1. **Static values dominate Go call sites (78.0% in `examples/`, 70.5–71.0% in `ui/` and `base/`).** Go has no implicit type conversions or union types. Any single-field wrapper (`Value[T]` or `Prop[T]`) forces wrapper constructors (`core.Const("Save")`, `core.Base(style)`) onto roughly three-quarters of all prop assignments, degrading the readability of declarative Go struct literals.
2. **Over half of all twin pairs (248 of 471, or 52.7%) intentionally compose both halves.** `Style`/`StyleFunc`, `*Class`/`*ClassFunc`, and `Uniforms`/`UniformsFunc` merge dynamic overrides onto a static base, and real components set both on the same literal (`251+` same-literal co-occurrences across `examples/`, `base/`, and `ui/`). A mutually exclusive `Value[T]` or `Prop[T]` cannot express that pattern without adding a third merged constructor, re-introducing the merge-vs-replace distinction users already learn.
3. **Every alternative is equal or worse on static hot-path cost.** Steady-state reactive updates allocate `0 B/op, 0 allocs/op` under all approaches (governed by `core.Scope.renderEffect`), while `Prop[T]` incurs **4.0× allocations** on static `[]Node` construction (`401` vs `101 allocs/op`) and **7.4× slower / 300× more allocs** on static bind/mount because Go heap-boxes `string` and `1,408 B` `Style` values into interfaces. `Value[T]` saves **0 bytes** (`1,536 B` vs `1,536 B`) because Go still stores both `T` and `func() T` inline. Functional options double static construction allocations (`201` vs `101 allocs/op`) and bytes (`360 KB` vs `181 KB`), and value-receiver builders copy the `1,720 B` `Text` struct per chained method call.
4. **No alternative improves fine-grained reactivity.** All four designs bind one `renderEffect` per reactive prop; updating `Content` never re-runs `Style` or the parent component's `Render`.

Instead of a breaking API migration across 170 structs, NSGo keeps `X` / `XFunc`, splits permanently non-reactive fields out of `textFuncExceptions`, and burns down the remaining component text exceptions under [#1861](https://github.com/nsgo-dev/nsgo/issues/1861).

## Repository audit

Scanned across all 27 public component packages (`735` exported structs):

| Scope | `X`/`XFunc` pairs | Merge twins (`Style`, `*Class`, `Uniforms`) | Replace twins | `func()`-only reactive fields | Structs with twins |
| --- | ---: | ---: | ---: | ---: | ---: |
| `core` | 120 | 34 | 86 | 51 | 28 |
| `base` | 178 | 134 | 44 | 148 | 66 |
| `base/*` subpackages | 75 | 65 | 10 | 183 | 29 |
| `web` | 2 | 0 | 2 | 0 | 1 |
| `ui` | 82 | 15 | 67 | 147 | 39 |
| `ui/*` subpackages | 7 | 0 | 7 | 63 | 6 |
| **Total** | **471** | **248 (52.7%)** | **223 (47.3%)** | **592** | **170** |

Among the `223` replacing twins, `string` accounts for `144` (`64.6%`), followed by `bool` (`15`), `float64` (`5`), `float32` (`4`), and slice/enum props.

### Static vs dynamic call-site ratio

Across non-test Go files for the ten most common twinned props (`Content`, `Text`, `Label`, `Title`, `Style`, `Class`, `Placeholder`, `Description`, `Hint`, `TestID`):

| Tree | Files | Static assignments | `Func` assignments | Static share | Same-literal `Style`+`StyleFunc` |
| --- | ---: | ---: | ---: | ---: | ---: |
| `examples/` | 161 | 4,267 | 1,201 | **78.0%** | 83 |
| `ui/` | 113 | 911 | 381 | **70.5%** | 62 |
| `base/` | 254 | 1,159 | 473 | **71.0%** | 106 |

Static text fields (`Text`, `Label`, `Title`, `Placeholder`, `TestID`) are `85–100%` static in `examples/`; `Style` is `62.5%` static and frequently combines a static layout `Style` with a reactive `StyleFunc` delta.

### Merge vs panic rules today

- **Merge (`Style`, `*Class`, `Uniforms`):** `XFunc` composes over `X` (`Style.Merge`, class order, uniform map merge). Setting both is intentional and common.
- **Replace (all other `X`/`XFunc` pairs):** `XFunc` replaces `X`. `core/twins.go` (`Tree.checkTwins`) panics on mount if both `X` (non-zero) and `XFunc` (non-nil) are set on structs in `core`, `base`, `base/*`, `mobile`, `desktop`, and `web`.
- **Current consistency gap:** `ui` is outside `twinPackages` in `core/twins.go`, so `ui` components using `ui.textValue` silently prefer `XFunc` over `X` rather than panicking when both are set.

## Prototype and benchmark results

The isolated prototype and benchmarks live in `core/reactive_props_bench_test.go` and run against the real `core.Scope`, `core.Signal`, `renderEffect`, and `core.Tree` commit pipeline.

Measured via `UBUILD_GO_JOBS=3 UBUILD_JOBS=3 ubuild go tool nsgo test ./core -run 'TestReactivePropsPrototype' -bench 'BenchmarkReactiveProps' -- -benchmem -count=1` on `darwin/amd64` (12-core / 24-thread AMD Ryzen 9 3900X):

### Struct sizes (`unsafe.Sizeof`)

Real `core` reference sizes: `sizeof(Style) = 1,408 B`, `sizeof(Text) = 1,720 B`.

| Approach (6-prop prototype `Text`) | Struct size | Fields | Heap boxing for static `Style` + 2 `string`s |
| --- | ---: | ---: | --- |
| **A. Baseline (`X` + `XFunc`)** | 1,536 B | 12 | 0 extra boxes (only `Node` interface box) |
| **B. `Value[T]` struct** | 1,536 B | 6 | 0 extra boxes (only `Node` interface box) |
| **C. `Prop[T]` interface** | 96 B | 6 | **+3 heap boxes per element** (`1,408 B` `Style` + `2 × 16 B` `string`) |
| **D1. Functional options** | 1,720 B (`Text`) | — | Variadic option slice + closure captures |
| **D2. Fluent builder (ptr / val)** | 1,720 B (`Text`) | — | 0 extra (ptr merged with `Node` box) / 1,720 B copied per chained call (val) |

### Hot-path benchmarks

| Benchmark | A. Baseline (`X`/`XFunc`) | B. `Value[T]` struct | C. `Prop[T]` interface | D1. Functional options | D2. Builder (ptr / val) |
| --- | --- | --- | --- | --- | --- |
| **Construct 100 static `Text` into `[]Node`** | **58.6 µs**, 181.0 KB, **101 allocs** (`Text`: 57.6 µs) | 66.0 µs, 181.0 KB, 101 allocs | 87.5 µs, 168.2 KB, **401 allocs** | 130.1 µs, **360.2 KB**, **201 allocs** | 72.1 µs / 95.0 µs, 181.0 KB, 101 allocs |
| **Bind & mount 100 static `Text` (isolated)** | **14.2 µs**, **176 B**, **1 alloc** *(+reflect `checkTwins`: 98.9 µs, 179.4 KB, 101 allocs)* | 23.7 µs, 176 B, 1 alloc | **105.2 µs**, **157.0 KB**, **301 allocs** | — | — |
| **Bind & mount 100 direct-signal `Text`** | **87.5 µs**, **30.6 KB**, 401 allocs | 109.7 µs, 31.4 KB, 401 allocs | 111.6 µs, **182.6 KB**, 401 allocs | — | — |
| **Steady signal tick (isolated `sig.Set`)** | 453 ns, **0 B**, **0 allocs** | 412 ns, **0 B**, **0 allocs** | 317 ns, **0 B**, **0 allocs** | — | — |
| **End-to-end `Tree.Mount` + `Commit` (100 static + 20 dynamic)** | **1.13 ms**, 941.6 KB, 1,473 allocs *(real `Text`: 1.91 ms, 943.2 KB, 1,476 allocs)* | 1.73 ms, 941.7 KB, 1,471 allocs | 1.54 ms, 922.5 KB, **1,692 allocs (+219)** | 1.78 ms, **1,161.7 KB**, **1,597 allocs** | 1.18 ms (ptr), 943.0 KB, 1,475 allocs |

### Qualitative & API ergonomics comparison

Side-by-side declaration of a realistic mixed static/dynamic row:

```go
// A. Baseline (current NSGo idiom) — concise static literals, direct Style+StyleFunc merge
core.View{
    Style: core.Style{Direction: core.Row, Gap: 8},
    Children: []core.Node{
        core.Text{Content: "Status:", Style: baseStyle, TestID: "label"},
        core.Text{
            ContentFunc: status.Get,
            Style:       baseStyle,
            StyleFunc:   func() core.Style { return core.Style{Color: color.Get()} },
            TestID:      "value",
        },
    },
}

// B. Value[T] struct — forces Const/Base wrappers on every static prop + separate Merge for styles
core.View{
    Style: core.Base(core.Style{Direction: core.Row, Gap: 8}),
    Children: []core.Node{
        core.Text{Content: core.Const("Status:"), Style: core.Base(baseStyle), TestID: core.Const("label")},
        core.Text{
            Content: core.Sig(status),
            Style:   core.Merge(baseStyle, func() core.Style { return core.Style{Color: color.Get()} }),
            TestID:  core.Const("value"),
        },
    },
}

// C. Prop[T] interface — same Const noise on static props, plus 4x heap allocs from interface boxing
core.View{
    Style: core.Const(core.Style{Direction: core.Row, Gap: 8}),
    Children: []core.Node{
        core.Text{Content: core.Const("Status:"), Style: core.Const(baseStyle), TestID: core.Const("label")},
        core.Text{
            Content: status, // only win: *Signal[T] implements Prop[T] without a closure
            Style:   core.MergeProp(baseStyle, core.Func(func() core.Style { return core.Style{Color: color.Get()} })),
            TestID:  core.Const("value"),
        },
    },
}

// D. Functional options / Builder — loses struct literals and multiplies exported symbols across 170 types
core.NewView(
    core.ViewStyle(core.Style{Direction: core.Row, Gap: 8}),
    core.ViewChildren(
        core.NewText(core.TextContent("Status:"), core.TextStyle(baseStyle), core.TextTestID("label")),
        core.NewText(core.TextContentFunc(status.Get), core.TextStyle(baseStyle),
            core.TextStyleFunc(func() core.Style { return core.Style{Color: color.Get()} }), core.TextTestID("value")),
    ),
)
```

| Criterion | A. Baseline (`X`/`XFunc`) | B. `Value[T]` struct | C. `Prop[T]` interface | D. Options / Builders |
| --- | --- | --- | --- | --- |
| Static literal ergonomics (78% of calls) | **Best** (plain Go values) | Poor (`Const(...)` everywhere) | Poor (`Const(...)` everywhere) | Poor (non-literal API, symbol explosion) |
| Direct `*Signal[T]` ergonomics | Good (`sig.Get`) | Good (`Sig(sig)`) | **Best** (`sig` directly) | Good (`WithContentFunc(sig.Get)`) |
| Compile-time invalid-combination guard | No (runtime `checkTwins` panic) | **Yes** (unexported fields) | **Yes** (single interface) | No (last option wins unless split) |
| Native `Style`+`StyleFunc` composition | **Yes** | Needs second `MergedValue[T]` type | Needs `MergeProp` wrapper | Yes (two options) |
| Fine-grained reactive tracking | Equal (1 `renderEffect`/prop) | Equal | Equal | Equal |
| Static hot-path allocations | **Best** | Equal | **Worst (4× allocs, 300× bind allocs)** | Worse (2× options) / equal (ptr builder) |
| Steady-state tick allocations | **0 B / 0 allocs** | **0 B / 0 allocs** | **0 B / 0 allocs** | **0 B / 0 allocs** |

### Why code generation was also rejected

Generating `XFunc` setters, builders, or wrapper structs for 170 exported types adds build/tooling complexity without changing Go's lack of implicit conversions: callers either still write `X` and `XFunc` (same API) or wrap static literals in generated constructors (same ergonomic penalty as `Value[T]` and Builders).

## Audit and burn-down plan for `textFuncExceptions`

Auditing all `179` entries previously listed in `textFuncExceptions` (`internal/moduletest/api_test.go`) showed that **45 entries are permanently non-reactive** rather than missing bindings. Those 45 fields are now isolated in `textPropNonReactive` in `internal/moduletest/api_test.go` so `textFuncExceptions` tracks only genuine burn-down debt (`134` entries, tracked under [#1861](https://github.com/nsgo-dev/nsgo/issues/1861)):

### Permanent exclusions (`textPropNonReactive`, 45 entries)

- **`core` (24):** One-shot service/window/notification options (`DataSyncNotification.Title`, `Notification.Title`, `NotificationAction.Title`, `NotificationAction.ReplyPlaceholder`, `PickDirectoriesOptions.Title`, `PickFilesOptions.Title`, `ShareOptions.Text`, `TrayOptions.Title`, `WindowOptions.Title`), event/selection/automation snapshots (`AutomationResource.Description`, `AutomationResourceContent.Text`, `AutomationTool.Description`, `Composition.Text`, `NotificationResponse.Text`, `SelectionBlock.Label`/`Title`, `SelectionInline.Label`/`Text`/`Title`, `SuggestTrigger.Text`, `TextSelection.Text`), and item structs owned by a reactive parent slice prop (`HeaderSymbol.Label`, `MenuItem.Label`, `TabBarItem.Title`).
- **`base` (17):** Imperative alert options (`AlertDialog.Title`/`Description`), freshly built color-menu snapshots (`ColorChoice.Text`, `ColorMenuParts.Label`), render-callback row/segment snapshots (`CommandEntry.Label`/`Description`/`ShortcutLabel`, `SelectEntry.Title`, `SelectGroup.Title`, `TimeFieldSegmentEntry.Label`, `TreeEntry.Label`), and item structs owned by a reactive `Items func() []T` prop (`CommandItem.Label`/`Description`, `SelectItem.Title`, `SuggestItem.Label`/`Detail`, `TreeItem.Label`).
- **`ui` (4):** Imperative toast payload (`ToastContent.Title`/`Description`) and sidebar items already owned by `Sidebar.SectionsFunc` (`SidebarItem.Text`, `SidebarSection.Title`).

### Genuine burn-down backlog (`textFuncExceptions`, 134 entries for #1861)

| Priority | Category | Count | Scope |
| --- | --- | ---: | --- |
| **Tier 1** | Visible component text, titles, placeholders, and empty states | **17** | `base` (2): `ColorField.Placeholder`, `Combobox.Placeholder`. `ui` (15): `Collapsible.Text`, `Combobox.Placeholder`, `Combobox.Empty`, `DatePicker.Placeholder`, `DockTabLabel.Text`, `FormField.Title`, `HoldToConfirm.Text`, `Link.Text`, `MenuLabel.Text`, `PlainShell.Title`, `Radio.Text`, `Settings.Title`, `SidebarButton.Text`, `TagInput.Placeholder`, `ToggleButton.Text`. Highest value for live locale switching (`i18n`). |
| **Tier 2** | Mounted component accessibility `Label`/`Hint` & part configs | **68** | `base` (39): 36 component `Label`/`Hint` fields + `ScrollbarLook.Label`, `CalendarConfig.NextLabel`/`PreviousLabel`. `ui` (29): component `Label`/`Hint` fields. |
| **Tier 3** | Prefixed part labels & static slice-item structs | **49** | `base` (11): 10 prefixed part labels (`OverflowLabel`, `ClearButtonLabel`, `IncrementLabel`, `NextLabel`, `HandleLabel`, etc.) + `DatePreset.Label`. `ui` (38): 29 prefixed part labels + 9 static slice-item fields (`AccordionItem.Text`, `AvatarGroupMember.Label`, `SettingsCategory`/`Group`/`Item`, `StepperStep`). |

## Non-breaking follow-ups

1. **Burn down `textFuncExceptions` in priority order (#1861):** Start with Tier 1's 17 visible text/placeholder fields so live language switching covers every user-visible string without recreating subtrees.
2. **Fast-path `Tree.checkTwins` without per-mount reflection:** The isolated benchmark showed `checkTwins`'s reflection scan adds ~85 µs per 100 static mounts (`98.9 µs` vs `14.2 µs`). Checking host elements directly inside `mountIn` (or gating reflection checks on `nsgodev`/`CheckCommits`) preserves full conflict detection at near-zero release mount cost, and extending the check to `ui` eliminates the silent-override discrepancy with `core`/`base`.
