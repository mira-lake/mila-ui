---
packages: ["ui/compare"]
---

# Compare (`ui/compare`)

Horizontal before/after viewport comparison slider (`Compare`) and programmatic curtain-wipe transition (`Wipe`) supporting both static media and live interactive UI subtrees.

## Use / Do Not Use

- Use `compare.Compare` when users interactively drag, click, or arrow-key a divider between aligned `before` (`position = 1`) and `after` (`position = 0`) viewports.
- Use `compare.Wipe` for one-click programmatic transitions between `compare.Before` and `compare.After` without a drag handle, keeping the inactive pane hidden (`Invisible`) at rest while preserving local subtree state.
- Do not use for line-by-line code or prose diffs; use `ui/diffviewer` ([diff-viewer.md](diff-viewer.md)) or `ui/textdiff`.
- Do not expect `compare.Compare` or `compare.Wipe` to infer container dimensions; always size the returned root element explicitly (`s.Height`, `s.Size`, `s.Fill`, or `s.Grow`).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/compare`.
- Primary calls: `compare.Compare(position, o, before, after)` (`position` is `*ui.Signal[float64]`, or `nil` for local fallback) and `compare.Wipe(active, o, before, after)` (`active` accepts `compare.PaneValue`: static `compare.Pane` or a `func() compare.Pane` getter from a signal or memo, not `*ui.Signal` or `*ui.Memo` directly).
- Configuration types & enums: `compare.Options` (`Label`, `BeforeLabel`, `AfterLabel` `prop.Text`; `Interaction`, `Edge`, `Radius`, `Step`, `DisableFlick`, `OnChange`, `OnCommit`), `compare.WipeOptions` (`Radius`, `Duration`), `compare.Interaction` (`compare.SurfaceDrag`, `compare.HandleOnly`), `compare.EdgeBehavior` (`compare.EdgePeek`, `compare.EdgeHide`), and `compare.Pane` (`compare.Before`, `compare.After`). Disable via native `.Disabled(...)` on the returned element, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Forms: `Compare-01..03` (comparison slider, interactive dual viewport with `HandleOnly`, programmatic `Wipe` curtain transition).

## State, Identity & Host Ownership

- Keep `compare.Compare` and `compare.Wipe` mounted across position or pane changes (key dynamic lists with `ui.For` or `.Key(...)` on sibling containers).
- Caller optionally retains `*ui.Signal[float64]` in `[0, 1]` (`0` reveals only `after`, `1` reveals only `before`); passing `nil` falls back to local state initialized at `0.5` and still fires `Options.OnChange()` and `Options.OnCommit()`.
- No public `Close()` method exists on `ui/compare`; active springs and animations clean up automatically on unmount (`ui.OnCleanup`).
- Both `before` and `after` builders may be `nil`; each runs once on mount inside an absolutely positioned full-size layer, so bind live content to signals to preserve scroll offsets and local state across drags and wipes.

## Key Contracts & Pitfalls

- A `Wipe` pane getter can read a pending `ui.Async`. The first resolved pane replaces the initial selection if it differs.
- Choose `compare.HandleOnly` in `Options.Interaction` whenever controls inside `before` and `after` must remain clickable, scrollable, and focusable; the default `compare.SurfaceDrag` lets drags/clicks anywhere on the viewport move the divider and blocks child input. Only endpoint panes (`0` or `1`) are input-inert: at partial splits or mid-wipe, clipped buttons can still receive keyboard focus, so disable them by split position or place commit actions outside the split.
- `Options.Edge` defaults to `compare.EdgePeek` (leaving a centered edge grab tab at `0` and `1`); `compare.EdgeHide` fades the divider out at edges and passes input through in `compare.HandleOnly` mode.
- External `Set(...)` writes supersede any active drag and glide smoothly; wrap in `ui.DynamicOn` to swap `position` signals cleanly; `NaN` renders as `0.5` without mutating the signal.
- `Options.OnChange` and `Options.OnCommit` take no parameters (`func()`) and run after the signal has been written; native `.Disabled(...)`, disabled ancestors, hidden routes, and hidden windows interrupt active drags cleanly, and reduced motion (`theme.WithReducedMotion`, `motion.Adopt`, or system preference) settles immediately. A flick commits the same edge with or without reduced motion.
- Because `Compare` and `Wipe` position both layers absolutely, omitting `Height`/`Size`/`Fill`/`Grow` collapses the container to zero height.

## Related & Next Hop

- Visual diffs and code comparison: [diff-viewer.md](diff-viewer.md)
- Motion and reduced-motion tokens: [theme-and-tokens.md](../theme-and-tokens.md)
