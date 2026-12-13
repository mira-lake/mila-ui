---
packages: ["ui/button"]
extended: true
---

# Button (`ui/button`)

Native action buttons, icon and toggle actions, split and menu triggers, hold-to-confirm, slide-to-confirm, reversible undo buttons, copy buttons, pixel-field actions, and action groups.

## Use / Do Not Use

- Use `button.Button`, `button.IconButton`, `button.ToggleButton`, `button.ModeButton`, `button.LoadingButton`, `button.MenuButton`, and `button.SplitButton` for standard triggers and stateful button variants.
- Use `button.HoldButton`, `button.SlideConfirm`, and `button.UndoButton` for destructive or irreversible actions that need deliberate confirmation or a reversible waiting window.
- Use `button.CopyButton` for clipboard copy with built-in receipt feedback, `button.ExpandingIconButton` for hover-expanding icon actions, and `button.PixelButton` for ambient status/retry actions.
- Do not use `button.Button` for exclusive option pickers or persistent boolean settings; use `ui/segmented` or `ui/toggle`.
- Do not use `button.UndoButton` to cancel in-flight network requests; the waiting window runs before `OnCommit`, not after.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/button` (and `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text` / `prop.Bool` options).
- Core buttons: `button.Button`, `button.IconButton`, `button.ToggleButton`, `button.ModeButton`, `button.MenuButton`, `button.SplitButton` (takes `button.SplitOptions{Button, MenuLabel}` and returns `(ui.Element, *ui.MenuParts)`), `button.LoadingButton`, `button.ToggleGroup`, `button.ActionGroup`, `button.StyleButton`, `button.StyleFace`, `button.RenderContent`.
- Specialized actions: `button.HoldButton`, `button.CopyButton`, `button.ExpandingIconButton`, `button.UndoButton`, `button.PixelButton`, `button.SlideConfirm`, `button.RetryField`, `button.SummaryField`.
- Styling & reactive options: `button.Style` exposes static `Variant` (`button.Neutral`, `button.Primary`, `button.Quiet`, `button.Danger`), `Size` (`button.Mini`, `button.Compact`, `button.Small`, `button.Medium`, `button.Large`), `IconOnly`, `Pill`, plus reactive `Selected` (`prop.Bool`) and `Busy` (`prop.Bool`). `button.Options` takes `Style`, `Icon` (`func() *ui.SVG`), `EndIcon` (`func() *ui.SVG`), `Progress`, `IconAngle` (`func() float32`), and `Content`. Option labels (`SplitOptions.MenuLabel`, `ButtonMode.Label`, `ToggleGroupOptions.Label`, `HoldButtonOptions.ConfirmedLabel`, `SlideConfirmOptions.*Label`, `UndoButtonOptions.*Label`) use `prop.Text` (`prop.Str` for literals or live closures for localized text); primary labels accept any `ui.StringValue`.
- Forms: `Button-01..19` (text, icon+text, icon, toggle, mode, menu, split, loading, animated icon, hold archive/delete/duration, copy icon/text, expanding icon, undo icon/text, pixel field, slide confirm) and `ReversibleAction-01` (undo archive row).

## State, Identity & Host Ownership

- Key dynamic lists of stateful or sibling buttons with `ui.For` by stable object ID, especially for `button.HoldButton`, `button.SlideConfirm`, `button.UndoButton`, `button.CopyButton`, `button.MenuButton`, and `button.SplitButton`.
- Caller owns all state bindings: `*ui.Signal[bool]` (`ToggleButton`, `ModeButton`, `MenuButton`, `SplitButton`, `HoldButton`, `SlideConfirm`; nil renders an inactive display control), `ToggleItem.On` (`*ui.Signal[bool]`), and `*button.UndoButtonState` (one per object and window; zero value is ready; never copy or share an active state). Wrap the control in `ui.DynamicOn` to swap owner signals, `UndoButtonState`, or static `button.Variant` reactively.
- Call `UndoButtonState.Close()` on the UI thread when retiring a mounted undo action to detach the mount and invalidate outstanding commit tickets.
- For `button.UndoButton`, `OnCommit` receives a unique attempt `ticket uint64`; report the real host outcome back on the UI thread via `UndoButtonState.Complete(ticket, err)` (using `Window.Update` or `c.Post` for async work). Never infer success from elapsed time.
- The host owns all business mutations, clipboard data, and row removal; read reactive `UndoButtonState.Phase()` and `UndoButtonState.Settled()` to wait for settlement before collapsing or deleting a row.

## Key Contracts & Pitfalls

- `button.Options.Content` accepts a `func()` child builder that replaces the default icon/text body inside `button.Button` while preserving native button chrome, activation, and accessible `label`. Always provide an accessible `label` for `button.IconButton` and `button.ExpandingIconButton`; icons inside buttons are decorative.
- Disable buttons via native `.Disabled(...)` on the returned `ui.Element` or a shared ancestor (for `SplitButton`, disable a common parent or both returned elements); `Style.Busy` blocks activation without writing native `Element.Disabled`. Scope reduced motion via `theme.WithReducedMotion` or `motion.Adopt` (all buttons and fields also honor `motion.Reduced`).
- For `ToggleButton` and `ModeButton`, observe `OnChange` instead of inverting the signal again inside `OnClick`.
- `button.UndoButton` cancels a pending window on second activation, focused `Escape`, disabling, hiding, or unmount; `UndoButtonState.Reset()` returns to `button.UndoIdle` without reversing already submitted host I/O.
- `button.HoldButton`, `button.SlideConfirm`, and `button.UndoButton` confirm only while mounted and enabled. Call `Set(false)` on the host signal to rearm Hold or Slide. A synchronous reset in `SlideConfirmOptions.OnConfirm` returns the slider to rest.
- `button.CopyButton` respects clipboard failures and updates receipt state only for the latest attempt (changing reactive `content` clears stale receipts).

## Layout & Sizing

- `button.Mini` (`20` DIP), `button.Compact` (`24` DIP), `button.Small` (`28` DIP), `button.Medium` (`36` DIP), and `button.Large` (`44` DIP) align directly with `ui/input` heights and item heights inside `ui/segmented` and `button.ToggleGroup` across density settings (`SlideConfirm` maps `Compact` and `Mini` to its `Small` 48 DIP floor).
- Use `button.ActionGroup()` for consistently spaced wrapping button clusters.

## Related & Next Hop

- Forms and action ergonomics: [patterns-forms.md](../patterns-forms.md)
- Semantic tokens and high-contrast/OLED button surfaces: [theme-and-tokens.md](../theme-and-tokens.md)
