---
packages: ["ui/status"]
---

# Status Indicator (`ui/status`)

Noninteractive task/operation status readout (`status.StatusIndicator`) and compact 16-DIP monochrome row mark (`status.TaskMarker`) backed by a shared 5-phase `status.State` vocabulary.

## Use / Do Not Use

- Use `status.StatusIndicator` beside task text or inside dialogs to show one task or operation phase (`StatusUnknown`, `StatusPending`, `StatusRunning`, `StatusDone`, `StatusFailed`).
- Use `status.TaskMarker` when embedding the 16-DIP monochrome mark inside custom task rows, checklists, or steppers that own their own row text and semantics.
- Do not use `status.StatusIndicator` for multi-step procedures or interactive checklists; use `ui/stepper` or `ui/checklist`.
- Do not use `status.StatusIndicator` as a clickable button or toggle; it has no Tab stop, click handler, or execution logic.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/status`.
- Primary calls: `status.StatusIndicator(c, o)` with `status.StatusIndicatorOptions`, and `status.TaskMarker(c, o)` with `status.TaskMarkerOptions`.
- Shared state enum & methods: `status.State` (`status.StatusUnknown`, `status.StatusPending`, `status.StatusRunning`, `status.StatusDone`, `status.StatusFailed`) with `State.Text(c)`, `State.Glyph()`, `State.Color(c)`, plus `status.Symbol(...)`, `status.IndicatorSize` (24 DIP), and `status.TaskMarkerSize` (16 DIP).
- Forms: `StatusIndicator-01` (all five status phases plus interactive state-transition preview).

## State, Identity & Host Ownership

- Key every `status.StatusIndicator` and `status.TaskMarker` with `c.Key(...)` tied to the underlying task and window so phase transitions animate smoothly in place without colliding across tasks.
- `status.State` is a plain caller-supplied value (zero value is `status.StatusUnknown`); no mutable state struct is retained by the indicator.
- No public `Close()` method exists on `status.StatusIndicatorOptions` or `status.TaskMarkerOptions`; running spinner and done-check animations settle and retire automatically on unmount.
- The host owns task execution, retries, cancellation, stale-reply filtering, and localized `Label` strings.

## Key Contracts & Pitfalls

- `StatusIndicator` exposes `RoleStatus` using `Label` (or the localized state name when `Label` is empty) with internal glyph decoration hidden from assistive technology; `TaskMarker` is purely decorative and hidden from accessibility so the enclosing row owns accessibility text.
- Keep `StatusIndicator` outside any ancestor marked `Busy(true)` so assistive technology announces status changes immediately.
- `status.StatusRunning` embeds the 16-DIP `ui/spinner` arc-glow; `status.StatusDone` reveals its check over 160 ms (`StatusIndicator`) or 180 ms (`TaskMarker`) only when transitioning into done after mount, never when initially mounted already complete.
- `ReduceMotion: true` or the system preference suppresses transition animations and shows a static loader glyph on `StatusIndicator` without implying completion or failure.

## Related & Next Hop

- Connected multi-step sequences: [stepper.md](stepper.md)
- Arc-glow spinner primitive: [spinner.md](spinner.md)
- Service history status bars in the same package: [status-bar.md](status-bar.md)
