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
- Styling enums: `button.Style` (including `Selected` for active destination/filter buttons on `Neutral`/`Quiet` variants and `Pill` for capsule/circular radii), `button.Options`, `button.Variant` (`button.Neutral`, `button.Primary`, `button.Quiet`, `button.Danger`), `button.Size` (alias for `theme.ControlSize`: `button.Mini`, `button.Compact`, `button.Small`, `button.Medium`, `button.Large`).
- Forms: `Button-01..19` (text, icon+text, icon, toggle, mode, menu, split, loading, animated icon, hold archive/delete/duration, copy icon/text, expanding icon, undo icon/text, pixel field, slide confirm) and `ReversibleAction-01` (undo archive row).

## State, Identity & Host Ownership

- Key every stateful or sibling button with `c.Key(...)`, especially `button.HoldButton`, `button.SlideConfirm`, `button.UndoButton`, `button.CopyButton`, `button.MenuButton`, and `button.SplitButton`.
- Caller owns all state pointers: `*bool` (`ToggleButton`, `ModeButton`, `MenuButton`, `SplitButton`, `HoldButton`, `SlideConfirm`) and `*button.UndoButtonState` (one per object and window; zero value is ready; never copy or share an active state).
- Call `UndoButtonState.Close` on the UI thread when retiring a mounted undo action to detach the mount and invalidate outstanding commit tickets.
- For `button.UndoButton`, `OnCommit` receives a unique attempt `ticket uint64`; report the real host outcome back on the UI thread via `UndoButtonState.Complete(ticket, err)` (using `Window.Update` for async work). Never infer success from elapsed time.
- The host owns all business mutations, clipboard data, and row removal; wait for `UndoButtonState.Settled()` before collapsing or deleting a row.

## Key Contracts & Pitfalls

- `button.Options.Content` accepts a synchronous `func()` child builder that replaces the default icon/text body inside `button.Button` while preserving native button chrome, activation, and accessible `label`.
- Always provide an accessible `label` for `button.IconButton` and `button.ExpandingIconButton`; icons inside buttons are decorative.
- `button.UndoButton` cancels a pending window on second activation, focused `Escape`, disabling, hiding, or unmount; `UndoButtonState.Reset()` returns to `button.UndoIdle` without reversing already submitted host I/O.
- `button.HoldButton`, `button.SlideConfirm`, and `button.UndoButton` deliver their confirmation (`*confirmed = true`, `OnConfirm`, `OnCommit`) in the action phase after the completed tree permits activation; reset `*confirmed` from host code when re-arming (a synchronous reset in `SlideConfirmOptions.OnConfirm` returns immediately to rest).
- `button.CopyButton` respects clipboard failures and updates receipt state only for the latest attempt.
- Use `button.Style{ReduceMotion: true}` only for local overrides; standard controls automatically honor `motion.Reduced(c, ...)`.

## Layout & Sizing

- `button.Mini` (`20` DIP), `button.Compact` (`24` DIP), `button.Small` (`28` DIP), `button.Medium` (`36` DIP), and `button.Large` (`44` DIP) align directly with `ui/input` heights and item heights inside `ui/segmented` and `ToggleGroup` across density and zoom settings (`SlideConfirm` maps `Compact` and `Mini` to its `Small` 48 DIP floor).
- Use `button.ActionGroup(c)` for consistently spaced button clusters.

## Related & Next Hop

- Forms and action ergonomics: [patterns-forms.md](../patterns-forms.md)
- Semantic tokens and high-contrast/OLED button surfaces: [theme-and-tokens.md](../theme-and-tokens.md)
