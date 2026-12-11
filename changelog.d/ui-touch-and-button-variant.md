### Breaking

- Remove `Color` from `ui.Button` and `ui.AlertAction` so button fills and contrasting label colors come solely from `ui.ButtonVariant` and the theme palette (#4045): replace `Color: colors.Danger` with `Variant: ui.ButtonDanger`, or set a custom brand accent on the subtree's `core.Theme` (`Accent`, `AccentHover`, `AccentPressed`, `AccentText`) with `Variant: ui.ButtonPrimary`:

  ```go
  ui.Button{Text: "Delete", Variant: ui.ButtonDanger, OnPress: remove}
  ui.AlertAction{Text: "Delete", Variant: ui.ButtonDanger, Role: core.AlertDestructive, OnPress: remove}
  ```

### Fixed

- Make `ui.Touch` follow `Env.Pointer() == core.PointerCoarse`, gate hover-only `ui` reveals (`AvatarGroup`, collapsible `Sidebar` arrows) on `Env.Pointer() == core.PointerFine`, and decide shortcut hints reactively from `Env.HardwareKeyboard()` across `ui.Button`, `ui.SidebarButton`, `ui.IconButton` tooltips, popup `ui.MenuItem`, and `ui.CommandRow` (#4044).
