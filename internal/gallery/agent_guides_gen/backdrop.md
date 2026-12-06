---
packages: ["ui/backdrop"]
---

# Interactive Backdrop (`ui/backdrop`)

Clipped container that paints a restrained pointy-top hexagonal honeycomb pattern behind foreground content, lighting the hovered cell with a smooth fading trail while requesting zero idle frames.

## Use / Do Not Use

- Use `backdrop.Hexagon` behind empty workspaces, new-session welcome panes, or quiet hero surfaces where the host wants subtle spatial depth without distracting from foreground copy or inputs.
- Omit `backdrop.Hexagon` once active conversation streams, editors, or dense tables take over the pane; do not keep decorative backdrops mounted underneath dense reading flows.
- Do not mount `backdrop.Hexagon` inside an unbounded container without chaining explicit dimensions or `.Grow(1).MinHeight(0)`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/backdrop`.
- Primary call: `backdrop.Hexagon(c, o, body)` configured by `backdrop.HexagonOptions`.
- Key options on `backdrop.HexagonOptions`: `CellSize` (default `72` DIP, clamped `[28, 160]`), `CellGap` (default `3` DIP, clamped `[1, 16]`; together they set horizontal pitch `CellSize + CellGap` with shared seam width `clamp(0.75 * CellGap, 1, 8)` DIPs), `NoEdgeFade` (false enables soft perimeter falloff), `FadeDuration` (default `1s`, clamped `[150ms, 4s]`), and `ReduceMotion`.
- Forms: `Backdrop-01` (live hexagon honeycomb stage with cell size, gap, perimeter falloff, and reduced-motion controls).

## State, Identity & Host Ownership

- Key `backdrop.Hexagon` with `c.Key(...)` when sibling order can change.
- No public state struct or `Close()` method exists on `ui/backdrop`; transient trail state lives on the mounted element and is automatically released when the host stops rendering the backdrop.

## Key Contracts & Pitfalls

- `backdrop.Hexagon` paints behind `body` without consuming clicks, focus, or native scroll events in foreground children. Descendants with their own raw `HandleInput` own pointer moves inside their bounds and release the backdrop's prior cell to fade; place custom raw-input controls inside `body` rather than wrapping `Hexagon` in an ancestor raw `HandleInput`.
- Touch taps, native touches, and finger drags clear hover lighting immediately so cells never remain stuck lit on touch devices; mouse or pen movement resumes hover lighting automatically.
- At rest (or when the pointer rests steadily on one cell after trailing cells expire) the backdrop schedules zero animation frames.
- `backdrop.HexagonOptions.ReduceMotion`, window motion policy, and system reduced motion disable hover lighting and trail transitions while retaining the static resting grid.
- All colors derive from `theme.TokensOf(c)`; in OLED Pure Black, resting cells keep transparent interiors over `#000000` with understated neutral outlines.

## Related & Next Hop

- Page-level transitions between empty and active views: [page-transition.md](page-transition.md)
- Shell layout panes where empty-state backdrops live: [split.md](split.md)
