---
packages: ["ui/progressring"]
---

# Progress Ring (`ui/progressring`)

Discrete segmented or continuous circular progress ring supporting completed, active in-progress, and remaining steps with optional centered label text inside larger diameters.

## Use / Do Not Use

- Use `progressring.Ring` for compact circular completion indicators showing known step counts (`Total`, `Completed`, `InProgress`) or a continuous fraction (`Total: 1`).
- Use `ui/spinner` for indeterminate busy waiting without known total progress.
- Do not supply negative or huge `MaxSegments` expecting pixel gaps at tiny sizes; gaps appear only when diameter and stroke leave room.
- Do not rely on `Options.Center` to display text below 22 DIP diameter; center text is suppressed on tiny rings to keep strokes legible.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/progressring`.
- Primary call: `progressring.Ring(o)` with `progressring.Options`.
- Size presets (`float32` DIP): `progressring.Small` (20), `progressring.Medium` (24), `progressring.Large` (28, default when `Size <= 0` or non-finite), `progressring.XLarge` (36).
- `progressring.Options` fields: static `Total`, `Completed`, `InProgress`, `MaxSegments`, `Size`, `StrokeWidth`, `Center`, `Label`, `Color`, `ReduceMotion`, plus reactive `*Func` overrides (`TotalFunc`, `CompletedFunc`, `InProgressFunc`, `MaxSegmentsFunc`, `CenterFunc`, `LabelFunc`, `ColorFunc`, `ReduceMotionFunc`) that take precedence over the corresponding static fields when non-nil.
- Forms: `ProgressRing-01` (continuous and segmented completion rings across sizes, in-progress active arcs, and centered step counts).

## State, Identity & Host Ownership

- Keep `progressring.Ring` mounted and pass changing counts through `TotalFunc`, `CompletedFunc`, `InProgressFunc`, and `CenterFunc` so arc and center-numeral transitions animate smoothly in place across updates; key dynamic lists via `ui.For` (or `.Key(...)` on sibling elements).
- No retained state struct or public `Close()` method exists on `ui/progressring`; pending repaint timers clean up on unmount (`ui.OnCleanup`), and the host owns task counts and accessible `Options.Label` / `LabelFunc`.

## Key Contracts & Pitfalls

- `Options.Total <= 0` renders an empty track with `ui.RoleGroup` (no `Range`); `Total > 0` exposes `ui.RoleMeter` with `Completed` clamped to `[0, Total]` and `InProgress` clamped to the remaining slots after `Completed`. `Total == 1` draws an unbroken ring; larger `Total` draws up to `Options.MaxSegments` (default `8`, or `6` below 22 DIP) evenly spaced arcs clockwise from 12 o'clock when geometry allows visible gaps, falling back to a continuous arc otherwise.
- `Options.Size` defaults to `progressring.Large` (28 DIP) and clamps positive finite values to `16`–`64` DIP; `Options.StrokeWidth` caps at one quarter of the ring diameter.
- `Options.Center` / `CenterFunc` displays centered rolling numeric text at resolved diameters `>= 22` DIP; active `InProgress` arcs breathe gently only while visible in an active window and settle with zero idle frames under `ReduceMotion`, hidden/offscreen clipping, or disabled ancestors.
- `Ring` paints on an internal child (allowing callers to chain `Draw` or `DrawOver` safely); always set `Options.Label` or `LabelFunc` for screen-reader accessibility (empty labels fall back to a localized "Progress" label), especially when `Center` shows only a bare numeral.

## Related & Next Hop

- Semantic progress and accent colors: [theme-and-tokens.md](../theme-and-tokens.md)
- Data status indicators: [patterns-data.md](../patterns-data.md)
