---
packages: ["ui/backdrop"]
---

# Interactive Backdrop (`ui/backdrop`)

Clipped container that paints a restrained pointy-top hexagonal honeycomb pattern behind foreground content, lighting the hovered cell with a smooth fading trail and supporting finite geometric exit choreography while requesting zero idle frames at rest or once settled dismissed.

## Use / Do Not Use

- Use `backdrop.Hexagon` behind empty workspaces, new-session welcome panes, or quiet hero surfaces where the host wants subtle spatial depth without distracting from foreground copy or inputs.
- Flip `HexagonOptions.DismissedReader` to `true` (or unmount the backdrop) once active conversation streams, editors, or dense tables take over the pane; do not keep active decorative backdrops painting underneath dense reading flows.
- Do not mount `backdrop.Hexagon` inside an unbounded container without chaining explicit dimensions or `.Style(s.Grow(1), s.MinHeight(0))`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/backdrop`.
- Primary call: `backdrop.Hexagon(o, body)` configured by `backdrop.HexagonOptions` (`body` may be `nil` for a standalone backdrop box).
- Geometry & trail options on `backdrop.HexagonOptions`: `CellSize` (default `72` DIP, clamped `[28, 160]`), `CellGap` (default `3` DIP, clamped `[1, 16]`; together they set horizontal pitch `CellSize + CellGap` with shared seam width `clamp(0.40 * CellGap, 1, 6)` DIPs), `NoEdgeFade` (false enables soft perimeter falloff), `FadeDuration` (default `1s`, clamped `[150ms, 4s]`), and `ReduceMotion`.
- Exit choreography options on `backdrop.HexagonOptions`: `Dismissed`, `ExitStyle` (`backdrop.HexagonExitStyle`: `backdrop.HexagonExitRipple` default radial wavefront with subtle rim glint, `backdrop.HexagonExitZoomFade` calm fade with `1.0 -> 1.022` outward scale, or `backdrop.HexagonExitSweep` top-to-bottom dissolve band), `ExitOriginX`/`ExitOriginY` (optional `(0, 1]` ripple origin, defaulting to `0.5, 0.48`), `ExitDuration` (default `340ms`, clamped `[120ms, 1200ms]`), and `OnExitComplete`.
- Reactive overrides: every configuration option has a matching `*Reader` (`ui.Reader[T]`) field (`CellSizeReader`, `CellGapReader`, `NoEdgeFadeReader`, `FadeDurationReader`, `ReduceMotionReader`, `DismissedReader`, `ExitStyleReader`, `ExitOriginXReader`, `ExitOriginYReader`, `ExitDurationReader`) that updates the mounted backdrop in place without remounting `body` and takes precedence over the static field when non-nil.
- Forms: `Backdrop-01` (live hexagon honeycomb stage with cell size, gap, exit choreography, dismiss/restore preview, perimeter falloff, and reduced-motion controls).

## State, Identity & Host Ownership

- Keep `backdrop.Hexagon` mounted and drive dismissal or geometry updates via `DismissedReader` and the other `*Reader` fields so `body` preserves descendant state; key sibling containers via `ui.For` or `.Key(...)` when order changes.
- No public state struct or `Close()` method exists on `ui/backdrop`; transient trail and exit-transition state live on the mounted element and clean up automatically on unmount (`ui.OnCleanup`).

## Key Contracts & Pitfalls

- `backdrop.Hexagon` paints behind `body` without consuming clicks, focus, or native scroll events in foreground children. Interactive descendants inside `body` own pointer motion inside their bounds and release the backdrop's prior cell to fade; caller-chained `Padding`, `Radius`, `Disabled`, `Draw`, `DrawOver`, and `ObserveInput` on the returned root remain intact.
- Touch taps, native touches, and finger drags clear hover lighting immediately so cells never remain stuck lit on touch devices; mouse or pen movement resumes hover lighting automatically.
- At rest, when the pointer rests steadily on one cell after trailing cells expire, and once settled at `Dismissed: true`, the backdrop skips cell painting/input work and schedules zero animation frames while keeping `body` mounted.
- `Dismissed: false -> true` plays one finite exit animation and fires `OnExitComplete` once when visible and enabled (held until re-enabled if an ancestor is disabled, or immediately under `ReduceMotion`); mounting initially with `Dismissed: true` skips paint and never fires `OnExitComplete`. Toggling `Dismissed: true -> false` cleanly restores the resting honeycomb; changing `CellSizeReader` or `CellGapReader` clears stale trail cells and reprojects a stationary pointer onto the new grid.
- `HexagonOptions.ReduceMotion` / `ReduceMotionReader`, window motion policy, and system reduced motion disable hover lighting, trail transitions, and animated exits while retaining the static resting grid when not dismissed.
- All colors derive from `theme.TokensOf()`; in OLED Pure Black, resting and exiting cells keep transparent `#000000` interiors with understated neutral hairline seams and zero gray wash.

## Related & Next Hop

- Launch-to-active session container composing `backdrop.Hexagon`: [thread-info.md](thread-info.md)
- Page-level transitions between empty and active views: [page-transition.md](page-transition.md)
- Shell layout panes where empty-state backdrops live: [split.md](split.md)
