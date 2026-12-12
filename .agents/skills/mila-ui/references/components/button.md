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

- Import `github.com/mira-lake/mila-ui/ui/button`.
- Core buttons: `button.Button`, `button.IconButton`, `button.ToggleButton`, `button.ModeButton`, `button.MenuButton`, `button.SplitButton`, `button.LoadingButton`, `button.ActionGroup`, `button.StyleButton`, `button.StyleFace`, `button.RenderContent`.
- Specialized actions: `button.HoldButton`, `button.CopyButton`, `button.ExpandingIconButton`, `button.UndoButton`, `button.PixelButton`, `button.SlideConfirm`, `button.RetryField`, `button.SummaryField` (both have `*WithMotion` variants).
- Styling & reactive options: `button.Style` (with `Selected`, `Pill`, and `*Func` reactive overrides `VariantFunc`, `SelectedFunc`, `DisabledFunc`, `BusyFunc`, `ReduceMotionFunc`), `button.Options` (`IconFunc`, `EndIconFunc`, `IconAngleFunc`, `Content`), `button.Variant` (`button.Neutral`, `button.Primary`, `button.Quiet`, `button.Danger`), `button.Size` (alias for `theme.ControlSize`: `button.Mini`, `button.Compact`, `button.Small`, `button.Medium`, `button.Large`). Labels accept any `ui.StringValue` (`string`, `func() string`, `*ui.Signal[string]`, `*ui.Memo[string]`, `*ui.Async[string]`).
- Forms: `Button-01..19` (text, icon+text, icon, toggle, mode, menu, split, loading, animated icon, hold archive/delete/duration, copy icon/text, expanding icon, undo icon/text, pixel field, slide confirm) and `ReversibleAction-01` (undo archive row).

## State, Identity & Host Ownership

- Key dynamic lists of stateful or sibling buttons with `ui.For` by stable object ID, especially for `button.HoldButton`, `button.SlideConfirm`, `button.UndoButton`, `button.CopyButton`, `button.MenuButton`, and `button.SplitButton`.
- Caller owns all state bindings: `ui.Reader[bool]` (`ToggleButton`, `ModeButton`—pass `*ui.Signal[bool]` to toggle or a read-only reader/nil for display), `*ui.Signal[bool]` (`MenuButton`, `SplitButton`, `HoldButton`, `SlideConfirm`—with `ConfirmedFunc` supported on `HoldButton`/`SlideConfirm` and `TargetKeyFunc` on `SlideConfirm`), and `*button.UndoButtonState` (one per object and window, or via `StateFunc`; zero value is ready; never copy or share an active state).
- Call `UndoButtonState.Close()` on the UI thread when retiring a mounted undo action to detach the mount and invalidate outstanding commit tickets.
- For `button.UndoButton`, `OnCommit` receives a unique attempt `ticket uint64`; report the real host outcome back on the UI thread via `UndoButtonState.Complete(ticket, err)` (using `Window.Update` or `c.Post` for async work). Never infer success from elapsed time.
- The host owns all business mutations, clipboard data, and row removal; read reactive `UndoButtonState.Phase()` and `UndoButtonState.Settled()` to wait for settlement before collapsing or deleting a row.

## Key Contracts & Pitfalls

- `button.Options.Content` accepts a `func()` child builder that replaces the default icon/text body inside `button.Button` while preserving native button chrome, activation, and accessible `label`. Always provide an accessible `label` for `button.IconButton` and `button.ExpandingIconButton`; icons inside buttons are decorative.
- For `ToggleButton` and `ModeButton`, observe `OnChange` instead of inverting the signal again inside `OnClick`.
- `button.UndoButton` cancels a pending window on second activation, focused `Escape`, disabling, hiding, changing `Duration`, or unmount; `UndoButtonState.Reset()` returns to `button.UndoIdle` without reversing already submitted host I/O.
- `button.HoldButton`, `button.SlideConfirm`, and `button.UndoButton` deliver their confirmation (`Set(true)`, `OnConfirm`, `OnCommit`) only while mounted and enabled; reset `Set(false)` from host code when re-arming (a synchronous reset in `SlideConfirmOptions.OnConfirm` returns immediately to rest).
- `button.CopyButton` respects clipboard failures and updates receipt state only for the latest attempt (changing reactive `content` clears stale receipts).
- Use `button.Style{ReduceMotion: true}` (or `ReduceMotionFunc`) only for local overrides; standard controls automatically honor `motion.Reduced(...)`.

## Layout & Sizing

- `button.Mini` (`20` DIP), `button.Compact` (`24` DIP), `button.Small` (`28` DIP), `button.Medium` (`36` DIP), and `button.Large` (`44` DIP) align directly with `ui/input` heights and item heights inside `ui/segmented` and `button.ToggleGroup` across density settings (`SlideConfirm` maps `Compact` and `Mini` to its `Small` 48 DIP floor).
- Use `button.ActionGroup()` for consistently spaced wrapping button clusters.

## Related & Next Hop

- Forms and action ergonomics: [patterns-forms.md](../patterns-forms.md)
- Semantic tokens and high-contrast/OLED button surfaces: [theme-and-tokens.md](../theme-and-tokens.md)
