---
packages: ["ui/status"]
---

# Status Indicator (`ui/status`)

Noninteractive task/operation status readout (`status.Indicator`) and compact 16-DIP monochrome row mark (`status.TaskMarker`) backed by a shared 5-phase `status.State` vocabulary.

## Use / Do Not Use

- Use `status.Indicator` beside task text or inside dialogs to show one task or operation phase (`Unknown`, `Pending`, `Running`, `Done`, `Failed`).
- Use `status.TaskMarker` when embedding the 16-DIP monochrome mark inside custom task rows, checklists, or steppers that own their own row text and semantics.
- Do not use `status.Indicator` for multi-step procedures or interactive checklists; use `ui/stepper` or `ui/checklist`.
- Do not use `status.Indicator` as a clickable button or toggle; it has no Tab stop, click handler, or execution logic.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/status`.
- Primary calls: `status.Indicator(state, o)` (`state func() status.State`, `status.StatusIndicatorOptions`) and `status.TaskMarker(state, o)` (`state func() status.State`, `status.TaskMarkerOptions`).
- Shared state enum & methods: `status.State` (`status.Unknown`, `status.Pending`, `status.Running`, `status.Done`, `status.Failed`) with `State.Text()`, `State.Glyph()`, `State.Color(tok)` (`*theme.Tokens`), plus `status.Symbol(marker, state, o)` (`ui.Element`, `func() status.State`, `status.SymbolOptions`), `status.IndicatorSize` (24 DIP), and `status.TaskMarkerSize` (16 DIP).
- Forms: `StatusIndicator-01` (Task Status Indicator: all five status phases plus interactive state-transition preview).

## State, Identity & Host Ownership

- Keep one mounted `status.Indicator` or `status.TaskMarker` per task and window, passing a reactive `state` getter (such as a signal or memo getter) and dynamic `prop.Text` / getter option fields (`StatusIndicatorOptions.Label`; `TaskMarkerOptions.Text`, `TaskMarkerOptions.Icon`) so phase transitions animate smoothly in place without colliding across tasks. In dynamic lists, key `ui.For` by task ID (or chain `.Key(...)`) and keep signals with the task.
- `status.State` is a plain caller-supplied value (zero value is `status.Unknown`); no mutable state struct is retained by the indicator.
- No public `Close()` method exists on `status.StatusIndicatorOptions` or `status.TaskMarkerOptions`; running spinner and done-check animations settle and retire automatically on unmount.
- The host owns task execution, retries, cancellation, stale-reply filtering, and localized `Label` strings. For background work, capture `c := ui.Current()` and post signal updates via `c.Post`.

## Key Contracts & Pitfalls

- `Symbol` repaints on the first result of an asynchronous `Color` getter even when the state stays unchanged.
- `Indicator` exposes `RoleStatus` using `Label` (or the localized state name when `Label` is empty) with internal glyph decoration hidden from assistive technology; `TaskMarker` is purely decorative and hidden from accessibility so the enclosing row owns accessibility text.
- Keep `Indicator` outside any ancestor marked `Busy(true)` so assistive technology announces status changes immediately.
- `status.Running` embeds the 16-DIP `ui/spinner` arc-glow; `status.Done` reveals its check over 160 ms (`Indicator`) or 180 ms (`TaskMarker`) only when transitioning into done after mount, never when initially mounted already complete.
- `theme.WithReducedMotion` or the system preference suppresses transition animations and shows a static loader glyph on `Indicator` without implying completion or failure (while `TaskMarker` slows the spinner orbit to 6 s and skips the check reveal).
- Inside reactive bindings, pass `theme.TokensOf().Get()` to `State.Color(tok)`; passing `nil` falls back to the active window's scoped tokens without creating a reactive subscription (or default Light tokens outside a window), and `State.Text()` falls back safely to the default locale outside a window.

## Related & Next Hop

- Connected multi-step sequences: [stepper.md](stepper.md)
- Arc-glow spinner primitive: [spinner.md](spinner.md)
- Service history status bars in `ui/statusbar`: [status-bar.md](status-bar.md)
