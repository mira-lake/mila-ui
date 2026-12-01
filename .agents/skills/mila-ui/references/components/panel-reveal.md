---
packages: ["ui/motion"]
---

# Panel Reveal (`ui/motion`)

Collapsible edge-panel reveal animation (`motion.PanelReveal`) supporting flex push layout (`motion.PanelRevealPush`) and persistent pass-through edge overlays (`motion.PanelRevealOverlay`) with brisk slide, subtle clearing cross-blur, and retained subtree state.

## Use / Do Not Use

- Use `motion.PanelReveal` for collapsible sidebars, inspectors, or bottom trays anchored to any physical container edge (`PanelEdgeRight`, `PanelEdgeLeft`, `PanelEdgeTop`, `PanelEdgeBottom`).
- Use `motion.PanelRevealState` (`Step`, `PanelRevealFrame`, `WatchDisabled`) when multi-pane split shells manage explicit draggable pane widths alongside the same reveal cadence.
- Do not use `motion.PanelRevealOverlay` when clicking outside the panel should block or dim the workspace; use `ui/surface` (`Drawer` or `Dialog`) for modal backdrops.
- Do not rely on `motion.PanelReveal` alone to resize a flex parent with non-zero `Gap` in push mode; keep direct flex `Gap` at `0` so opening does not cause a sudden gap jump.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/motion`.
- Primary call: `motion.PanelReveal(c, open, o, body)` with `motion.PanelRevealOptions`, `motion.PanelRevealMode` (`motion.PanelRevealPush`, `motion.PanelRevealOverlay`), and `motion.PanelRevealEdge` (`motion.PanelEdgeRight`, `motion.PanelEdgeLeft`, `motion.PanelEdgeTop`, `motion.PanelEdgeBottom`).
- Lower-level split-pane driver: `motion.PanelRevealState` (`PanelRevealState.Step`, `PanelRevealState.WatchDisabled`), `motion.PanelRevealFrame`, `motion.PanelRevealStepOptions`.
- Forms: `PanelReveal-01` (push-layout and persistent edge-overlay reveals across all four physical edges with retained drafts and reduced motion).

## State, Identity & Host Ownership

- Key each `motion.PanelReveal` call site with `c.Key(...)` and retain the `open` boolean in host state.
- By default (`UnmountOnClose: false`), `body` stays mounted while closed so scroll offsets, drafts, and native undo history survive toggles; set `PanelRevealOptions.UnmountOnClose: true` to unmount `body` after closing settles.
- No public `Close()` method exists on `ui/motion`; offscreen layers and animation frames settle and release automatically when closed, disabled, hidden, or unmounted.

## Key Contracts & Pitfalls

- Initial mounts settle immediately at the requested `open` state (even `open: true`) with zero entrance animation; passing `body == nil` is safe.
- Specify `PanelRevealOptions.Size` in DIPs whenever `body` uses `Fill`/`FillWidth`/`FillHeight` or must animate smoothly on its first cold open from a closed initial state.
- In `PanelRevealPush` mode, place left/right panels in a horizontal `ui.Row` (`Gap(0)`) and top/bottom panels in a vertical `ui.Column` (`Gap(0)`).
- In `PanelRevealOverlay` mode, paint the panel's background, border, radius, and shadow inside `body`, keep the parent bounded (and `.Clip()` if rounded), and chain `.Top(...)` / `.ZIndex(...)` on the returned host element.
- Settled open and settled closed panels apply zero blur and schedule zero idle frames; `PanelRevealOptions.ReduceMotion` or system `ReduceMotion` settles immediately.

## Related & Next Hop

- Page-level transitions between views: [page-transition.md](page-transition.md)
- Overlay surfaces and drawers: [patterns-overlays.md](../patterns-overlays.md)
