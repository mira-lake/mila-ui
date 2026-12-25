---
packages: ["ui/split"]
---

# Split & Window Chrome (`ui/split`)

Two-pane resizable split layouts, cross-platform frameless window title bars, and desktop window caption controls.

## Use / Do Not Use

- Use `split.Layout` for two retained panes with an interactive flush-seam divider; `split.Main` and `split.Side` preserve hidden pane state.
- Use `split.TitleBar` and `split.WindowControls` for frameless desktop window chrome (`ChromeAuto`, `ChromeWindows`, `ChromeMac`, `ChromeWeb`).
- For simple dividers without retained single-pane modes, use `ui.Split`, `ui.SplitVertical`, or `ui.SplitPercent`.
- For multi-region desktop/web workbench shells with navigation rail, collapsible sidebars, and floating cards, use `x/shell` (`shell.Layout`).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/split`.
- Primary calls: `split.Layout(o, main, side)`, `split.TitleBar(o)` (`split.TitleBarOptions`, `split.ChromeStyle`: `ChromeAuto`/`ChromeWindows`/`ChromeMac`/`ChromeWeb`, `split.ResolveChromeStyle`, `split.ChromeSurface`), and `split.WindowControls(o)` (`split.WindowControlsOptions` for desktop Minimize/Maximize/Restore/Close caption buttons).
- Config & modes: `split.Options` (`Width`, `SideWidth`, `Reset`, `Mode`, `OnWidthCommit`), `split.SplitMode` (`split.Both`, `split.Main`, `split.Side`).
- Reactive inputs: `Options.SideWidth` is `*ui.Signal[float32]`, `Options.Mode` accepts a `func() SplitMode`, and `TitleBarOptions` / `WindowControlsOptions` labels, disabled flags, `HideLeading`, and `Maximized` accept `prop.Text` / `prop.Bool` so changes apply in place without remounting panes or chrome; `TitleBarOptions.Center` renders optional centered content inside the draggable bar.
- Forms: `Resizable-01..06` (left/right `ui.Split`, above/below `ui.SplitVertical`, proportional `ui.SplitPercent`, three horizontal regions, nested horizontal+vertical splits, `split.Layout` close/expand/restore).

## State, Identity & Host Ownership

- Pass the bounded container `Width` (or `0` to measure the host width automatically) to `split.Layout`, and key siblings in `ui.For` if multiple split layouts reorder.
- Caller owns persistence: retain `Options.SideWidth` (`*ui.Signal[float32]`), `Mode`, and `WindowControlsOptions.Maximized` on the window model and persist committed resizes via `Options.OnWidthCommit`.
- No public `Close()` method exists on `ui/split`; divider capture and width tracking clean up automatically on unmount.
- The host owns recovery controls outside collapsible panes, window minimize/maximize/close actions, and focus restoration.

## Key Contracts & Pitfalls

- When `Options.Width` is positive it fixes the outer width (leaving `0` tracks the mounted host's measured width); in `split.Both`, the native divider only mounts when width fits both pane minimums plus the divider (keep width `>= 81`).
- Both `main` and `side` panes stay mounted across `split.Main` and `split.Side` switches so drafts and native undo history survive; switching to one pane ends any active divider drag.
- `Options.OnWidthCommit` fires once on user commit (pointer drag release after width changes, double-click reset, or keyboard step), never during live drag frames.
- `TitleBar` returns a hidden zero-footprint element on `ChromeWeb` without invoking slot callbacks; on `ChromeMac` it clears `Context.TitleBar().Left` and omits Windows `WindowControls`.

## Related & Next Hop

- Multi-region workbench shell layout: [shell.md](shell.md)
- Semantic tokens and divider surfaces: [theme-and-tokens.md](../theme-and-tokens.md)
