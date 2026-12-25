---
packages: ["ui/split"]
---

# Split & Shell Layout (`ui/split`)

Two-pane and desktop workbench layouts with collapsible panes and retained widths.

## Use / Do Not Use

- Use `split.Layout` for two panes. `split.Main` and `split.Side` preserve hidden pane state.
- Use `split.ShellLayout` for multi-pane desktop shells with a navigation rail, collapsible navigation and tool panes, floating `Cards`, optional `ToolSwitch`, and a full-width desktop `TitleBar` (34 DIP by default; omit on the web).
- For simple dividers use `ui.Split`, `ui.SplitVertical` or `ui.SplitPercent`.
- `ShellLayoutSlots.Cards` floats over `Conversation`. Width is capped at `CardsMaxWidth` (280 DIP by default) and 90% of the canvas. Height caps at 80%. Increase `CardsTopInset` (16 DIP by default) to clear inner headers.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/split`.
- Primary calls: `split.Layout(o, main, side)`, `split.ShellLayout(o, slots)`, `split.TitleBar(o)` (`split.TitleBarOptions`, `split.ChromeStyle`: `ChromeAuto`/`ChromeWindows`/`ChromeMac`/`ChromeWeb`, `split.ResolveChromeStyle`, `split.ChromeSurface`), and `split.WindowControls(o)` (`split.WindowControlsOptions` for desktop Minimize/Maximize/Restore/Close caption buttons).
- Config & modes: `split.Options` (`Width`, `SideWidth`, `Reset`, `Mode`, `OnWidthCommit`), `split.SplitMode` (`split.Both`, `split.Main`, `split.Side`); `split.ShellLayoutPrefs`, `split.ShellLayoutOptions` (`Prefs`, `OnPrefsChange`, `NavigationWidth`, `ToolWidth`, `DragCollapse`, `NavigationClosed`, `ToolClosed`, `CardsClosed`, `Pane`, `HideTitleBar`, `HideToolSwitch`), `split.ShellLayoutSlots`, `split.WorkbenchPane` (`split.WorkbenchAll`, `split.WorkbenchNavigation`, `split.WorkbenchConversation`, `split.WorkbenchTool`).
- Reactive inputs: width bindings (`Options.SideWidth`, `NavigationWidth`, `ToolWidth`) and `ShellLayoutOptions.Prefs` are `*ui.Signal[float32]` / `*ui.Signal[split.ShellLayoutPrefs]`, while `Options.Mode`, `ShellLayoutOptions.Pane`, `NavigationClosed`, `ToolClosed`, `CardsClosed`, `DragCollapse`, `HideTitleBar`, and `HideToolSwitch` accept reactive getters (`prop.Bool` or `func()`) so changes apply in place without remounting panes. Configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Bounds & collapse: optional `NavigationMin/Max/MaxRatio`, `ToolMin/Max/MaxRatio`, and `ConversationMin` constrain live dragging and narrow-window compression without mutating saved widths; opt-in `DragCollapse` (`prop.Bool`, default false) collapses the navigation or tool pane on release past `NavigationCollapseThreshold`/`ToolCollapseThreshold` via `OnNavigationCollapse`/`OnToolCollapse`. `TitleBarOptions.{HideLeading,Center}` and `WindowControlsOptions` customize desktop title bars and caption buttons.
- Forms: `Resizable-01..06` (left/right `ui.Split`, above/below `ui.SplitVertical`, proportional `ui.SplitPercent`, three horizontal regions, nested horizontal+vertical splits, `split.Layout` close/expand/restore) and `ShellLayout-01..03` (`shell-layout`, `shell-layout-mac`, `shell-layout-web`: `split.ShellLayout` Windows, Mac, and Web platform shells).

## State, Identity & Host Ownership

- Pass the bounded container `Width` (or `0` to measure the host width automatically) to `split.Layout` and `split.ShellLayout`, and key siblings in `ui.For` if multiple split layouts reorder.
- Caller owns persistence: pass `ShellLayoutOptions.Prefs` (`*ui.Signal[split.ShellLayoutPrefs]`, whose zero value marshals to `{}` and uses `NavigationReset`/`ToolReset` with panes open) and `ShellLayoutOptions.OnPrefsChange`, or `*ui.Signal[float32]` width signals (`Options.SideWidth`, `NavigationWidth`, `ToolWidth`), visibility signals, and `WorkbenchPane` mode on the window model.
- No public `Close()` method exists on `ui/split`; reveal and divider states clean up automatically on unmount.
- The host owns recovery controls (placed outside collapsible panes, e.g., in `NavigationRail` and `ToolSwitch`), focus restoration, persistence, and responsive breakpoints.

## Key Contracts & Pitfalls

- When `Options.Width` is positive it fixes the outer width (leaving `0` tracks the mounted host's measured width); in `split.Both`, the native divider only mounts when width fits both pane minimums plus the divider (keep width `>= 81`).
- Initialize `NavigationWidth` and `ToolWidth` signals to at least their configured minimum (defaults: `280`/`340` DIPs with `52`-DIP rail, optional `34`-DIP full-width `TitleBar`, and optional `38`-DIP right-wing `ToolSwitch` strip); `nil` or sub-minimum values fall back to the configured minimum (or `40` DIP when unconstrained) and skip mounting a `nil` divider. When `ToolSwitch` is `nil`, `Conversation` and `Tool` start flush beneath `TitleBar` (or `Top=0` on web) so each pane owns its own aligned header/tab bar. `ShellLayout` uses flush-seam dividers to preserve exact `[min, max]` clamps, narrow-window `ConversationMin` protection, and opt-in `DragCollapse`.
- Body `ShellLayoutSlots` (`NavigationRail`, `Navigation`, `Conversation`, `Cards`, `Tool`) retain their keyed parents across visibility and `TitleBar`/`ToolSwitch` toggles and stay mounted while hidden; their builders run on mount (bind changing content to signals inside each slot). `TitleBar` and `ToolSwitch` mount and run only while active (`!= nil` and not hidden via `HideTitleBar`/`HideToolSwitch`). Keep all slot callbacks free of side effects or I/O.
- Collapsing a pane or switching to a single-pane mode ends any active divider drag; if a visible divider rail holds `FocusWithin`, reveal animations settle immediately to preserve native divider focus. `Options.OnWidthCommit` and `ShellLayoutOptions.OnPrefsChange` fire once on user commit (drag release after width changes, double-click reset, keyboard step, or drag-collapse), never during live drag frames.

## Related & Next Hop

- Adaptive navigation and sidebar composition: [sidebar.md](sidebar.md)
- Semantic tokens and divider surfaces: [theme-and-tokens.md](../theme-and-tokens.md)
