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
- Primary call: `progressring.Ring(c, o)` with `progressring.Options`.
- `progressring.Options` fields: `Total`, `Completed`, `InProgress`, `MaxSegments`, `Size`, `StrokeWidth`, `Center`, `Label`, `Color`, `ReduceMotion`.
- Forms: `ProgressRing-01` (continuous and segmented completion rings across sizes, in-progress active arcs, and centered step counts).

## State, Identity & Host Ownership

- Key `progressring.Ring` with `c.Key(...)` among siblings so arc transitions animate smoothly across progress updates.
- No retained state struct or public `Close()` method exists on `ui/progressring`; the host owns task counts (`Total`, `Completed`, `InProgress`) and accessible `Options.Label`.

## Key Contracts & Pitfalls

- `Options.Total <= 0` renders an empty track; `Total == 1` draws an unbroken ring; larger `Total` draws up to `Options.MaxSegments` evenly spaced arcs when geometry allows visible gaps.
- `Options.Completed` clamps to `[0, Total]`, and `Options.InProgress` clamps to the remaining slots after `Completed`.
- `Options.Size` defaults to Large and clamps positive finite values to `16`–`64` DIP; `Options.StrokeWidth` caps at one quarter of the ring diameter.
- Always set `Options.Label` for screen-reader accessibility, especially when `Options.Center` shows only a bare numeral.

## Related & Next Hop

- Semantic progress and accent colors: [theme-and-tokens.md](../theme-and-tokens.md)
- Data status indicators: [patterns-data.md](../patterns-data.md)
