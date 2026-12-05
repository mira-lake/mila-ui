---
packages: ["ui/split"]
---

# Split & Shell Layout (`ui/split`)

Responsive two-pane split container (`SplitLayout`) and multi-region workbench shells (`WorkbenchLayout`, `ShellLayout`) built over native MyGo `ui.Split` with animated side-pane reveals and caller-retained pane widths.

## Use / Do Not Use

- Use `split.SplitLayout` for a local main/side split that supports collapsing to `split.SplitMain` or `split.SplitSide` without discarding pane state.
- Use `split.ShellLayout` (or `split.WorkbenchLayout`) for full multi-region workspace shells combining navigation rail, resizable navigation/tool panes, center canvas, floating cards, and top-right tool switchers.
- Use native `ui.Split`, `ui.SplitVertical`, or `ui.SplitPercent` directly for simple two-pane horizontal, vertical, or proportional dividers without collapse modes.
- `ShellLayoutSlots.Cards` floats over `Conversation` without changing its bounds. Width is capped at `CardsMaxWidth` (default `224` DIP in `ShellHeaderWorkspace`, `280` DIP in `ShellHeaderRightWing`) and 90% of the conversation width, and the layer is capped at 80% of its height.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/split`.
- Primary calls: `split.SplitLayout(c, o, main, side)`, `split.WorkbenchLayout(c, o, navigation, conversation, tool)`, `split.ShellLayout(c, o, slots)`, and `split.WindowControls(c, o)` (`split.WindowControlsOptions` for desktop Minimize/Maximize/Restore/Close caption buttons).
- Config & modes: `split.Options`, `split.SplitMode` (`split.SplitBoth`, `split.SplitMain`, `split.SplitSide`); `split.WorkbenchLayoutOptions`, `split.ShellLayoutOptions`, `split.ShellLayoutSlots`, `split.WorkbenchPane` (`split.WorkbenchAll`, `split.WorkbenchNavigation`, `split.WorkbenchConversation`, `split.WorkbenchTool`), `split.ShellHeaderPlacement` (`split.ShellHeaderWorkspace`, `split.ShellHeaderRightWing`).
- Bounds & collapse: optional `NavigationMin/Max/MaxRatio`, `ToolMin/Max/MaxRatio`, and `ConversationMin` constrain live dragging and narrow-window compression without mutating saved widths; opt-in `DragCollapse` (default `false`) collapses the navigation or tool pane on release past threshold via `OnNavigationCollapse`/`OnToolCollapse`.
- Forms: `Resizable-01..06` (left/right `ui.Split`, above/below `ui.SplitVertical`, proportional `ui.SplitPercent`, three horizontal regions, nested horizontal+vertical splits, `split.SplitLayout` close/expand/restore) and `ShellLayout-01` (`split.ShellLayout` 6-slot workbench).

## State, Identity & Host Ownership

- Key every `split.SplitLayout`, `split.WorkbenchLayout`, and `split.ShellLayout` call with `c.Key(...)` and pass a bounded container `Width` (excluding outer padding).
- Caller owns width pointers (`Options.SideWidth`, `ShellLayoutOptions.NavigationWidth`, `ShellLayoutOptions.ToolWidth`), visibility booleans, and `WorkbenchPane` mode on the window model.
- No public `Close()` method exists on `ui/split`; reveal and divider states clean up automatically on unmount.
- The host owns recovery controls (placed outside collapsible panes, e.g., in `NavigationRail` and `ToolSwitch`), focus restoration, persistence, and responsive breakpoints.

## Key Contracts & Pitfalls

- `Options.Width <= 0` produces a zero-width layout; in `split.SplitBoth`, the native divider only mounts when `Width` fits both pane minimums plus the divider (keep `Width >= 81`).
- Initialize `NavigationWidth` and `ToolWidth` to at least their configured minimum (defaults: `220`/`320` DIPs in `ShellHeaderWorkspace` with `44`-DIP header; `260`/`340` DIPs in `ShellHeaderRightWing` with `38`-DIP header and full-height rail and navigation sidebar); `nil` or sub-minimum values fall back to the configured minimum (or `40` DIP when unconstrained) and skip mounting a `nil` divider. Bounded layouts and `ShellHeaderRightWing` use flush-seam dividers to preserve exact `[min, max]` clamps, narrow-window `ConversationMin` protection, and opt-in `DragCollapse`.
- All `ShellLayoutSlots` closures retain their keyed parents and run every build even when hidden; keep slot callbacks free of side effects or I/O.
- Collapsing a pane or switching to a single-pane mode ends any active divider drag; if a visible divider rail holds `FocusWithin`, reveal animations settle immediately to preserve native divider focus.

## Related & Next Hop

- Adaptive navigation and sidebar composition: [sidebar.md](sidebar.md)
- Semantic tokens and divider surfaces: [theme-and-tokens.md](../theme-and-tokens.md)
