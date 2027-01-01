---
packages: ["ui/button", "ui/slideconfirm", "ui/undobutton", "ui/holdbutton", "ui/pixelbutton"]
extended: true
---

# Button (`ui/button`, `ui/slideconfirm`, `ui/undobutton`, `ui/holdbutton`, `ui/pixelbutton`)

Native action buttons, icon and toggle actions, split and menu triggers, hold-to-confirm, slide-to-confirm, reversible undo buttons, copy buttons, pixel-field actions, and action groups.

## Use / Do Not Use

- Use `button.Button`, `button.IconButton`, `button.ToggleButton`, `button.ModeButton`, `button.LoadingButton`, `button.MenuButton`, and `button.SplitButton` for standard triggers and stateful button variants. When the target can change, `button.BindClick(buttonElement, capture, action)` captures it on press and checks it on release.
- Use `holdbutton.Button`, `slideconfirm.Confirm`, and `undobutton.Button` for destructive or irreversible actions that need deliberate confirmation or a reversible waiting window.
- Use `button.CopyButton` for clipboard copy with built-in receipt feedback, `button.ExpandingIconButton` for hover-expanding icon actions, and `pixelbutton.Button` for ambient status/retry actions. In message footers and round actions, transient labels cover neighboring content without moving the icons or extending click targets. Buttons with `Style.Selected` still reserve space.
- Do not use `button.Button` for exclusive option pickers or persistent boolean settings; use `ui/segmented` or `ui/toggle`.
- Do not use `undobutton.Button` to cancel in-flight network requests; the waiting window runs before `OnCommit`, not after.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/button`, `github.com/mira-lake/mila-ui/ui/slideconfirm`, `github.com/mira-lake/mila-ui/ui/undobutton`, `github.com/mira-lake/mila-ui/ui/holdbutton`, or `github.com/mira-lake/mila-ui/ui/pixelbutton` as needed (and `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text` / `prop.Bool` options).
- Core buttons: `button.Button`, `button.IconButton`, `button.ToggleButton`, `button.ModeButton`, `button.MenuButton`, `button.SplitButton` (takes `button.SplitOptions{Button, MenuLabel}` and returns `(ui.Element, *ui.MenuParts)`), `button.LoadingButton`, `button.CopyButton`, `button.ExpandingIconButton`, `button.ToggleGroup`, `button.ActionGroup`, `button.StyleButton`, `button.StyleFace`, `button.RenderContent`.
- Specialized action packages: `holdbutton.Button` (`holdbutton.Options`), `slideconfirm.Confirm` (`slideconfirm.Options`, `slideconfirm.Variant`: `slideconfirm.Danger`, `slideconfirm.Primary`, `slideconfirm.Neutral`), `undobutton.Button` (`undobutton.State`, `undobutton.Options`, `undobutton.Phase`: `undobutton.Idle`, `undobutton.Pending`, `undobutton.Committing`, `undobutton.Succeeded`, `undobutton.Failed`), and `pixelbutton.Button` (`pixelbutton.Options`, `pixelbutton.Motion`: `pixelbutton.Ripple`, `pixelbutton.Thread`, `pixelbutton.Diamond`, `pixelbutton.Stars`, plus `pixelbutton.RetryField`, `pixelbutton.SummaryField`).
- Styling & reactive options: `button.Style` exposes static `Variant` (`button.Neutral`, `button.Primary`, `button.Quiet`, `button.Danger`), `Size` (`button.Mini`, `button.Compact`, `button.Small`, `button.Medium`, `button.Large`), `IconOnly`, `Pill`, plus reactive `Selected` (`prop.Bool`) and `Busy` (`prop.Bool`). `button.Options` takes `Style`, `Icon` (`func() *ui.SVG`), `EndIcon` (`func() *ui.SVG`), `Progress`, `IconAngle` (`func() float32`), and `Content`. Option labels (`button.SplitOptions.MenuLabel`, `button.ButtonMode.Label`, `button.ToggleGroupOptions.Label`, `holdbutton.Options.ConfirmedLabel`, `slideconfirm.Options.*Label`, `undobutton.Options.*Label`) use `prop.Text` (`prop.Str` for literals or live closures for localized text); primary labels accept any `ui.StringValue`.
- Forms: `Button-01..12` (text, icon+text, icon, toggle, mode, menu, split, loading, animated icon, copy icon/text, expanding icon), `HoldButton-01..03` (hold archive/delete/duration), `UndoButton-01..03` (undo icon/text/archive row), `PixelButton-01` (pixel field), and `SlideConfirm-01` (slide confirm).

## State, Identity & Host Ownership

- Key dynamic lists of stateful or sibling buttons with `ui.For` by stable object ID, especially for `holdbutton.Button`, `slideconfirm.Confirm`, `undobutton.Button`, `button.CopyButton`, `button.MenuButton`, and `button.SplitButton`.
- Caller owns all state bindings: `*ui.Signal[bool]` (`button.ToggleButton`, `button.ModeButton`, `button.MenuButton`, `button.SplitButton`, `holdbutton.Button`, `slideconfirm.Confirm`; nil renders an inactive display control), `button.ToggleItem.On` (`*ui.Signal[bool]`), and `*undobutton.State` (one per object and window; zero value is ready; never copy or share an active state). Wrap the control in `ui.DynamicOn` keyed by both the target's stable business ID and the owner `*ui.Signal[bool]` pointer when switching targets or swapping owner signals under the same ID (for `slideconfirm.Confirm`, keying by ID alone keeps writing to the previous signal instead of remounting and canceling an armed gesture), or to swap `undobutton.State` or static `button.Variant` reactively.
- No public `Close()` method exists on `ui/button`, `ui/holdbutton`, or `ui/undobutton`. Call `undobutton.State.Reset()` on the UI thread to stop active countdown/feedback timers, invalidate outstanding commit tickets, and return to `Idle` while keeping the state reusable.
- For `undobutton.Button`, `OnCommit` receives a unique attempt `ticket uint64` using the callback captured at activation, even if unmounted before the deadline; report the real host outcome back on the UI thread via `undobutton.State.Complete(ticket, err)` (using `Window.Update` or `c.Post` for async work). `Complete` and `Settled()` stay active while unmounted. Never infer success from elapsed time.
- The host owns all business mutations, clipboard data, and row removal; read reactive `undobutton.State.Phase()` and `undobutton.State.Settled()` to wait for settlement before collapsing or deleting a row.

## Key Contracts & Pitfalls

- `button.Options.Content` accepts a `func()` child builder that replaces the default icon/text body inside `button.Button` while preserving native button chrome, activation, and accessible `label`. Always provide an accessible `label` for `button.IconButton` and `button.ExpandingIconButton`; icons inside buttons are decorative.
- Disable buttons via native `.Disabled(...)` on the returned `ui.Element` or a shared ancestor (for `SplitButton`, disable a common parent or both returned elements); `Style.Busy` blocks activation without writing native `Element.Disabled`. Scope reduced motion via `theme.WithReducedMotion` or `motion.Adopt` (all buttons and fields also honor `motion.Reduced`).
- For `ToggleButton` and `ModeButton`, observe `OnChange` instead of inverting the signal again inside `OnClick`.
- `undobutton.Button` cancels a pending window only on second activation or `undobutton.State.Reset()` (`Escape` propagates without cancelling). Scrolling out of view, collapsing a parent, unmounting, virtual recycling, page switches, hiding/deactivating the window, modal covers, blur, disabling, `Busy`/`Duration` changes, or theme/locale switches do not cancel; while disabled or `Busy`, activation is blocked and the undo hint is hidden until re-enabled before the deadline (`Reset()` still cancels). Remounting the same `State` resumes showing remaining progress or current phase. Closing the window drops pending timers without committing and allows window context reclamation; `Reset()` or discard `State` when retiring a window. `Reset()` returns to `undobutton.Idle` and invalidates old tickets without reversing already submitted host I/O.
- `holdbutton.Button` and `slideconfirm.Confirm` confirm only while mounted and enabled. Call `Set(false)` on the host signal to rearm Hold or Slide. A synchronous reset in `slideconfirm.Options.OnConfirm` returns the slider to rest.
- `button.CopyButton` respects clipboard failures and updates receipt state only for the latest attempt (changing reactive `content` clears stale receipts; set `button.CopyButtonOptions.SourceVersion` (`prop.Int`) to retire receipts by revision so a `func() string` payload is evaluated lazily on activation).

## Layout & Sizing

- `button.Mini` (`20` DIP), `button.Compact` (`24` DIP), `button.Small` (`28` DIP), `button.Medium` (`36` DIP), and `button.Large` (`44` DIP) align directly with `ui/input` heights and item heights inside `ui/segmented` and `button.ToggleGroup` across density settings (`slideconfirm.Confirm` accepts `theme.ControlSize` and maps `ControlCompact` and `ControlMini` to its `ControlSmall` 48 DIP floor).
- Use `button.ActionGroup()` for consistently spaced wrapping button clusters.

## Related & Next Hop

- Forms and action ergonomics: [patterns-forms.md](../patterns-forms.md)
- Semantic tokens and high-contrast/OLED button surfaces: [theme-and-tokens.md](../theme-and-tokens.md)
