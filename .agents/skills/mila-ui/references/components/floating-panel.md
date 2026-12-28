---
packages: ["ui/floatingpanel"]
---

# FloatingPanel (`ui/floatingpanel`)

Anchored position-aware modal panels (`Panel`, `TextPanel`, and `Trigger`) for quick renames, inline notes, and short forms beside a triggering control or row.

## Use / Do Not Use

- Use `floatingpanel.TextPanel` when inline editing (`ui/editabletext`, [editable-text.md](editable-text.md)) is too narrow or needs auxiliary buttons such as prefix insertion or AI-assisted title generation.
- Use `floatingpanel.Panel` for custom anchored forms with a stationary header/footer and scrolling body (`BackdropScrim`, `BackdropNone`, or `BackdropBlur`).
- Do not use for centered modal forms or destructive confirmations; use `surface.Dialog` or `surface.AlertDialog` ([dialog.md](dialog.md)).
- Do not mount `Panel` or `TextPanel` conditionally (`if state.IsOpen()` or `ui.Show(...)`); mount once in the view so exit motion, `PanelOptions.OnClose`, and focus return run cleanly.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/floatingpanel`.
- Primary calls: `floatingpanel.Panel(state, o, body, footer)`, `floatingpanel.TextPanel(state, source, o)` (taking `source func() Source`, such as a signal or memo getter), and `floatingpanel.Trigger(state, label, o)` (where `label` accepts any `ui.StringValue`).
- Configuration & draft types: `floatingpanel.State`, `floatingpanel.Anchor`, `floatingpanel.PanelOptions` (`Width` zero defaults to 360 DIP, `ShowCloseButton`, `Configure`), `floatingpanel.TextPanelOptions` (`MinLines`/`MaxLines` zero defaults to 3/6 in `Multiline`), `floatingpanel.TriggerOptions` (`Anchor`, `OnOpen`), `floatingpanel.Source`, `floatingpanel.Change`, `floatingpanel.DraftToken`, `floatingpanel.Placement` (`floatingpanel.PlacementAuto`, `floatingpanel.PlacementBelow`, `floatingpanel.PlacementAbove`, `floatingpanel.PlacementEnd`), and `floatingpanel.BackdropStyle` (`floatingpanel.BackdropScrim`, `floatingpanel.BackdropNone`, `floatingpanel.BackdropBlur`). Dynamic option fields use `prop.Text` (`Title`, `Subtitle`, `Label`, `Placeholder`, `SubmitLabel`, `CancelLabel`, `BusyText`) and `prop.Bool` (`Busy`) directly; disable via `.Disabled(...)` on the returned `ui.Element` and control reduced motion via `theme.WithReducedMotion`.
- Forms: `FloatingPanel-01..03` (session rename `TextPanel`, quick note multiline panel, composable `Panel` form).

## State, Identity & Host Ownership

- Retain one `*floatingpanel.State` (and any custom `*floatingpanel.Anchor`) per panel and window at a stable address; never copy after first use. Passing a nil `state` returns an empty `ui.Element{}`, and swapping `State` owners via `ui.DynamicOn` retires the previous panel cleanly.
- No public `Close()` method exists on `ui/floatingpanel`. Call `State.Dismiss()` to programmatically close the panel and schedule immediate focus return to its anchor (or `PanelOptions.FallbackFocus` / `State.Anchor()` if the anchor unmounted or is disabled) without submitting or mutating host data while keeping the state reusable.
- The host owns persistence, validation (`TextPanelOptions.OnConfirm`), `Source.Revision` updates, and anchor handles (`State.Open`, `State.OpenDraft`, `TriggerOptions.Anchor`, or `Anchor.Bind(el)` for custom triggers).

## Key Contracts & Pitfalls

- If the source getter reads a pending `ui.Async`, `TextPanel` waits for the first source before seeding the draft or accepting confirmation.
- Each `*floatingpanel.Anchor` tracks one mounted element. Let `Trigger` bind `State.Anchor()` for a single trigger, pass a separate `TriggerOptions.Anchor` for each additional trigger, or call `Anchor.Bind(el)` inside a custom element's branch.
- In `TextPanel`, returning an error from `OnConfirm` keeps the panel open with `ui.RoleAlert` and refocuses the input without firing `PanelOptions.OnClose`; returning `nil` closes and fires `OnClose` once.
- Synchronous `TextPanelOptions.Actions` helpers render in the scrolling body below the editor and use `State.ReplaceDraft`, whereas async helpers (such as AI title generation) must capture `State.DraftToken` before starting work and apply via `State.ReplaceDraftForToken` on the UI thread.
- `TextPanelOptions.Label` sets the accessible input name (whitespace-only falls back to `Title`), whitespace-only `SubmitLabel`/`CancelLabel` fall back to localized defaults, and `BusyText` renders a body status row while the submit button keeps its label.
- Single-line `TextPanel` selects all text on open and confirms on `Enter`; multiline places the caret at the end and confirms on `Ctrl/Cmd+Enter`, guarding active IME composition on `Escape` and submit. Hiding and restoring the window preserves editor focus and text selection for the same active session (collapsing non-empty right-to-left or bidirectional selections to a caret).

## Related & Next Hop

- Overlay patterns and anchor handles: [patterns-overlays.md](../patterns-overlays.md)
- Centered dialogs and drawers: [dialog.md](dialog.md)
