---
packages: ["ui/floatingpanel"]
---

# FloatingPanel (`ui/floatingpanel`)

Anchored position-aware modal panels (`Panel`, `TextPanel`, and `Trigger`) for quick renames, inline notes, and short forms beside a triggering control or row.

## Use / Do Not Use

- Use `floatingpanel.TextPanel` when inline editing (`ui/editabletext`, [editable-text.md](editable-text.md)) is too narrow or needs auxiliary buttons such as prefix insertion or AI-assisted title generation.
- Use `floatingpanel.Panel` for custom anchored forms with a stationary header/footer and scrolling body (`BackdropScrim`, `BackdropNone`, or `BackdropBlur`).
- Do not use for centered modal forms or destructive confirmations; use `surface.Dialog` or `surface.AlertDialog` ([dialog.md](dialog.md)).
- Do not mount `Panel` or `TextPanel` conditionally (`if state.IsOpen()`); call on every build so exit motion, `PanelOptions.OnClose`, and focus return run cleanly.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/floatingpanel`.
- Primary calls: `floatingpanel.Panel(c, state, o, body, footer)`, `floatingpanel.TextPanel(c, state, source, o)`, and `floatingpanel.Trigger(c, state, label, o)`.
- Configuration & draft types: `floatingpanel.State`, `floatingpanel.PanelOptions`, `floatingpanel.TextPanelOptions`, `floatingpanel.TriggerOptions`, `floatingpanel.Source`, `floatingpanel.Change`, `floatingpanel.DraftToken`, `floatingpanel.Placement` (`floatingpanel.PlacementAuto`, `floatingpanel.PlacementBelow`, `floatingpanel.PlacementAbove`, `floatingpanel.PlacementRight`), and `floatingpanel.BackdropStyle` (`floatingpanel.BackdropScrim`, `floatingpanel.BackdropNone`, `floatingpanel.BackdropBlur`).
- Forms: `FloatingPanel-01..03` (session rename `TextPanel`, quick note multiline panel, composable `Panel` form).

## State, Identity & Host Ownership

- Key every `floatingpanel.Panel` and `floatingpanel.TextPanel` with `c.Key(...)` and retain one `*floatingpanel.State` at a stable address per panel and window (never copy after first use).
- Call `State.Close` to programmatically dismiss the panel and schedule immediate focus return to its anchor (or `PanelOptions.FallbackFocus` if the anchor unmounted) without submitting or mutating host data.
- The host owns persistence, validation (`TextPanelOptions.OnConfirm`), `Source.Revision` updates, and anchor handles (`State.Open`, `State.OpenDraft`, `TriggerOptions.Anchor`).

## Key Contracts & Pitfalls

- Because each `*ui.Handle` binds at most one element per build, mount at most one default `Trigger` (`TriggerOptions.Anchor == nil`) per `State`, or supply distinct caller-retained `Anchor` handles for multiple triggers.
- In `TextPanel`, returning an error from `OnConfirm` keeps the panel open with `ui.RoleAlert` and refocuses the input without firing `PanelOptions.OnClose`; returning `nil` closes and fires `OnClose` once.
- Synchronous `TextPanelOptions.Actions` helpers use `State.ReplaceDraft`, whereas async helpers (such as AI title generation) must capture `State.DraftToken` before starting work and apply via `State.ReplaceDraftForToken` on the UI thread.
- Single-line `TextPanel` selects all text on open and confirms on `Enter`; multiline places the caret at the end and confirms on `Ctrl/Cmd+Enter`, guarding active IME composition on `Escape` and submit.

## Related & Next Hop

- Overlay patterns and anchor handles: [patterns-overlays.md](../patterns-overlays.md)
- Centered dialogs and drawers: [dialog.md](dialog.md)
