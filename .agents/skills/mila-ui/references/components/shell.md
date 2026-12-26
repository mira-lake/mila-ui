---
packages: ["x/shell"]
---

# Workbench Shell (`x/shell`)

Multi-region desktop and web workbench layout with optional full-width title bar, fixed navigation rail, collapsible navigation and tool panes, floating cards, and an optional right-wing header.

## Use / Do Not Use

- Use `shell.Layout` for multi-pane workbench shells combining a navigation rail, collapsible navigation and tool panes, floating `Cards`, optional `ToolSwitch`, and optional full-width `TitleBar` (34 DIP by default; omit on the web).
- Pair `Slots.TitleBar` with `split.TitleBar` and `split.WindowControls` from `ui/split` on desktop hosts.
- For two-pane splits without workbench regions, use `ui/split` (`split.Layout`) or native `ui.Split`.
- `Slots.Cards` floats over `Conversation`. Width is capped at `CardsMaxWidth` (280 DIP by default) and 90% of the canvas; height caps at 80%. Increase `CardsTopInset` (16 DIP by default) to clear inner headers.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/shell`.
- Primary call: `shell.Layout(o, slots)` with `shell.Options` and `shell.Slots` (`TitleBar`, `NavigationRail`, `Navigation`, `Conversation`, `Cards`, `Tool`, `ToolSwitch`).
- Config & modes: `shell.Prefs` (`NavigationWidth`, `ToolWidth`, `NavigationClosed`, `ToolClosed`), `shell.Options` (`Width`, `TitleBarHeight`, `RailWidth`, `HeaderHeight`, `CardsMaxWidth`, `CardsTopInset`, `Prefs`, `OnPrefsChange`, `NavigationWidth`, `ToolWidth`, `NavigationReset`, `ToolReset`, `DragCollapse`, `NavigationClosed`, `ToolClosed`, `CardsClosed`, `Pane`, `HideTitleBar`, `HideToolSwitch`), and `shell.Pane` (`shell.PaneAll`, `shell.PaneNavigation`, `shell.PaneConversation`, `shell.PaneTool`).
- Reactive inputs: `Options.Prefs` (`*ui.Signal[shell.Prefs]`) and width signals (`NavigationWidth`, `ToolWidth`) bind persistent geometry, while `Options.Pane`, `NavigationClosed`, `ToolClosed`, `CardsClosed`, `DragCollapse`, `HideTitleBar`, and `HideToolSwitch` accept reactive getters (`prop.Bool` or `func()`) so changes apply in place without remounting body slots. Configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Bounds & collapse: optional `NavigationMin`, `NavigationMax`, `NavigationMaxRatio`, `ToolMin`, `ToolMax`, `ToolMaxRatio`, and `ConversationMin` constrain live dragging and narrow-window compression without mutating saved widths; opt-in `DragCollapse` collapses the navigation or tool pane on release past `NavigationCollapseThreshold` / `ToolCollapseThreshold` (`<= 0` uses the built-in threshold) via `OnNavigationCollapse` / `OnToolCollapse` and `OnPrefsChange`.
- Forms: `ShellLayout-01..03` (`shell-layout`, `shell-layout-mac`, `shell-layout-web`: `shell.Layout` Windows, Mac, and Web platform shells).

## State, Identity & Host Ownership

- Pass the bounded container `Width` (or `0` to measure the host width automatically) to `shell.Layout`, and key siblings in `ui.For` if multiple shells reorder.
- Caller owns persistence: pass `Options.Prefs` (`*ui.Signal[shell.Prefs]`, whose zero value marshals to `{}` and uses `NavigationReset`/`ToolReset` with panes open) and `Options.OnPrefsChange`, or separate `*ui.Signal[float32]` width signals, visibility signals, and `shell.Pane` mode on the window model.
- No public `Close()` method exists on `x/shell`; reveal and divider states clean up automatically on unmount.
- The host owns recovery controls (placed outside collapsible panes, e.g. in `NavigationRail` and `ToolSwitch`), focus restoration, persistence, and responsive breakpoints.

## Key Contracts & Pitfalls

- Initialize `NavigationWidth` and `ToolWidth` signals to at least their configured minimum (defaults: `280`/`340` DIPs with `52`-DIP rail, optional `34`-DIP full-width `TitleBar`, and optional `38`-DIP right-wing `ToolSwitch` strip); `nil` or sub-minimum values fall back to the configured minimum (or `40` DIP when unconstrained) and skip mounting a `nil` divider.
- When `ToolSwitch` is `nil`, `Conversation` and `Tool` start flush beneath `TitleBar` (or `Top=0` on web) so each pane owns its own aligned header/tab bar.
- Body `Slots` (`NavigationRail`, `Navigation`, `Conversation`, `Cards`, `Tool`) retain their keyed parents across visibility and `TitleBar`/`ToolSwitch` toggles and stay mounted while hidden; their builders run on mount (bind changing content to signals inside each slot). `TitleBar` and `ToolSwitch` mount and run only while active. Keep all slot callbacks free of side effects or I/O.
- Collapsing a pane or switching to a single-pane mode ends any active divider drag; if a visible divider rail holds `FocusWithin`, reveal animations settle immediately to preserve native divider focus. `Options.OnPrefsChange` fires once on user commit (drag release after width changes, double-click reset, keyboard step, or drag-collapse), never during live drag frames.

## Related & Next Hop

- Two-pane splits and desktop window chrome: [split.md](split.md)
- Adaptive navigation and sidebar composition: [sidebar.md](sidebar.md)
- Semantic tokens and divider surfaces: [theme-and-tokens.md](../theme-and-tokens.md)
