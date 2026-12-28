---
packages: ["ui/motion"]
---

# Panel Reveal (`ui/motion`)

Collapsible edge-panel reveal animation (`motion.PanelReveal`) supporting flex push layout (`motion.PanelRevealPush`) and persistent pass-through edge overlays (`motion.PanelRevealOverlay`) with brisk slide, subtle clearing cross-blur, and retained subtree state.

## Use / Do Not Use

- Use `motion.PanelReveal` for collapsible sidebars, inspectors, or bottom trays anchored to any physical container edge (`PanelEdgeRight`, `PanelEdgeLeft`, `PanelEdgeTop`, `PanelEdgeBottom`).
- Use `motion.NewPanelReveal(host, open, o)` when multi-pane split shells manage explicit draggable pane widths alongside the same reveal cadence.
- Do not use `motion.PanelRevealOverlay` when clicking outside the panel should block or dim the workspace; use `ui/surface` (`Drawer` or `Dialog`) for modal backdrops.
- Do not rely on `motion.PanelReveal` alone to resize a flex parent with non-zero `Gap` in push mode; keep direct flex `Gap` at `0` so opening does not cause a sudden gap jump.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/motion`.
- Primary call: `motion.PanelReveal(open, o, body)` (`open` accepts any `ui.BoolValue`, static or reactive) with `motion.PanelRevealOptions` (`Mode`, `Edge`, `Size`, `OpenDuration`, `CloseDuration`, `Blur`, `DisableBlur`, `UnmountOnClose`, `ZIndex`), `motion.PanelRevealMode` (`motion.PanelRevealPush`, `motion.PanelRevealOverlay`), and `motion.PanelRevealEdge` (`motion.PanelEdgeRight`, `motion.PanelEdgeLeft`, `motion.PanelEdgeTop`, `motion.PanelEdgeBottom`). Configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Controller API (`motion.NewPanelReveal(host, open, motion.PanelRevealStepOptions{...})`): `PanelRevealController.Frame()` returns `ui.Reader[motion.PanelRevealFrame]` (`Open`, `Progress`, `Opacity`, `Blur`, `Active`, `Visible`, `Closing`, `Edge`, plus `SlidePercent()`); `PanelRevealController.WatchDisabled(probe)`, `PanelRevealController.ApplyContent(layer)`, `PanelRevealController.ApplyOverlayPose(layer)`, and `PanelRevealController.Snap()` support custom split/overlay integration.
- Forms: `PanelReveal-01` (push-layout and persistent edge-overlay reveals across all four physical edges with retained drafts and reduced motion).

## State, Identity & Host Ownership

- Pass a signal or reactive `ui.BoolValue` for `open` and keep the reveal host mounted across toggles (keep `host` mounted and visible when using `NewPanelReveal` so it can observe route visibility).
- By default (`UnmountOnClose: false`), `body` stays mounted while closed so local signals, scroll offsets, drafts, and native undo history survive toggles; set `PanelRevealOptions.UnmountOnClose: true` to unmount `body` once closing settles.
- No public `Close()` method exists on `ui/motion`; offscreen layers and animation frames settle and release automatically on unmount (`ui.OnCleanup`) or when closed, disabled, or hidden.

## Key Contracts & Pitfalls

- If `open` reads a pending `ui.Async`, its first resolved value sets the initial panel position without an entrance animation.
- Initial mounts settle immediately at the requested `open` state (even `open: true`) with `Active: false` and zero entrance animation; passing `body == nil` is safe.
- Specify `PanelRevealOptions.Size` in DIPs whenever `body` uses `Fill` or must animate smoothly on its first cold open from a closed initial state (`Size <= 0` measures `body`'s intrinsic extent; in push mode, a cold open from closed settles immediately once to harvest the measurement).
- In `PanelRevealPush` mode, place left/right panels in a horizontal `ui.Row` (`Gap(0)`, `Align(Stretch)`) and top/bottom panels in a vertical `ui.Column` (`Gap(0)`, `Align(Stretch)`).
- In `PanelRevealOverlay` mode, paint the panel's background, border, radius, and shadow inside `body`, keep the parent bounded (and `.Style(s.Overflow(s.Clip))` if rounded), and chain `s.Top(...)` / `s.ZIndex(...)` on the returned host element (`ZIndex` defaults to `2`).
- Blur (`3.5 DIP` default, clamped to `24`, or `0` with `DisableBlur`) clears at `72%` progress ahead of open settlement; settled open and settled closed panels apply zero blur and schedule zero idle frames. Scoped `theme.WithReducedMotion`, window/system reduced motion, disabled ancestors, hidden routes, and hidden/inactive windows settle immediately.

## Related & Next Hop

- Page-level transitions between views: [page-transition.md](page-transition.md)
- Overlay surfaces and drawers: [patterns-overlays.md](../patterns-overlays.md)
