---
packages: ["ui/compare"]
---

# Compare (`ui/compare`)

Horizontal before/after viewport comparison slider (`Compare`) and programmatic curtain-wipe transition (`Wipe`) supporting both static media and live interactive UI subtrees.

## Use / Do Not Use

- Use `compare.Compare` when users interactively drag, click, or arrow-key a divider between aligned `before` (`position = 1`) and `after` (`position = 0`) viewports.
- Use `compare.Wipe` for one-click programmatic transitions between `compare.Before` and `compare.After` without a drag handle, keeping the inactive pane hidden (`Invisible`) at rest while preserving local subtree state.
- Do not use for line-by-line code or prose diffs; use `ui/diffviewer` ([diff-viewer.md](diff-viewer.md)) or `ui/textdiff`.
- Do not expect `compare.Compare` or `compare.Wipe` to infer container dimensions; always size the returned root element explicitly (`Height`, `Size`, `Fill`, or `Grow`).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/compare`.
- Primary calls: `compare.Compare(c, position, o, before, after)` and `compare.Wipe(c, active, o, before, after)`.
- Configuration types & enums: `compare.Options`, `compare.WipeOptions`, `compare.Interaction` (`compare.SurfaceDrag`, `compare.HandleOnly`), `compare.EdgeBehavior` (`compare.EdgePeek`, `compare.EdgeHide`), and `compare.Pane` (`compare.Before`, `compare.After`).
- Forms: `Compare-01..03` (comparison slider, interactive dual viewport with `HandleOnly`, programmatic `Wipe` curtain transition).

## State, Identity & Host Ownership

- Key `compare.Compare` and `compare.Wipe` with `c.Key(...)` when siblings can reorder or unmount.
- Caller optionally retains `*float64` in `[0, 1]` (`0` reveals only `after`, `1` reveals only `before`); passing `nil` falls back to local state initialized at `0.5` and still fires `Options.OnChange` and `Options.OnCommit`.
- No public `Close()` method exists on `ui/compare`.
- Both `before` and `after` closures build synchronously every frame inside full-size layers so child scroll and local state survive; keep those closures free of side effects.

## Key Contracts & Pitfalls

- Choose `compare.HandleOnly` in `Options.Interaction` whenever controls inside `before` and `after` must remain clickable, scrollable, and focusable; the default `compare.SurfaceDrag` lets drags/clicks anywhere on the viewport move the divider and blocks child input.
- `Options.Edge` defaults to `compare.EdgePeek` (leaving a centered edge grab tab at `0` and `1`); `compare.EdgeHide` fades the divider out at edges and passes input through in `compare.HandleOnly` mode.
- External writes to `*position` supersede any active drag and glide smoothly, whereas rebinding to a different `*float64` pointer jumps immediately; `NaN` renders as `0.5` without mutating `*position`.
- Because `Compare` and `Wipe` position both layers absolutely, omitting `Height`/`Size`/`Fill`/`Grow` collapses the container to zero height.

## Related & Next Hop

- Visual diffs and code comparison: [diff-viewer.md](diff-viewer.md)
- Motion and reduced-motion tokens: [theme-and-tokens.md](../theme-and-tokens.md)
