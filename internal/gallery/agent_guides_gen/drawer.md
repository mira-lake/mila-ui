---
packages: ["ui/surface"]
---

# Drawer (`ui/surface`)

Full-height window-edge modal slide-over sheet (`Drawer`) with header close button, independently scrolling body, optional wrapping actions, and animated focus-managed exit.

## Use / Do Not Use

- Use `surface.Drawer` (`surface.DrawerRight` default or `surface.DrawerLeft`) for secondary detail inspectors, file previews, or slide-over task panels anchored to a window edge.
- Use `surface.Surface` directly only when building a custom header/body/footer drawer or expanded sheet layout.
- Do not use for centered short forms or destructive confirmations; use `surface.Dialog` or `surface.AlertDialog` ([dialog.md](dialog.md)).
- Do not mount `surface.Drawer` conditionally (a conditional `Get()` check or `ui.Show(open, ...)`); call it unconditionally so exit animations and focus return complete cleanly.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/surface`.
- Primary call: `surface.Drawer(open, o, body, actions, scroll)` with `surface.DrawerOptions`, `surface.DrawerSide` (`surface.DrawerRight`, `surface.DrawerLeft`), and `surface.DrawerScrim` (`surface.DrawerScrimDefault`, `surface.DrawerScrimSubtle`, `surface.DrawerScrimTransparent`).
- Reactive options: `DrawerOptions` accepts `prop.Text` getters for `Title` and `Description`; swap `open` or static options via `ui.DynamicOn`, disable via the enclosing container, and control reduced motion via `theme.WithReducedMotion`.
- Forms: `Drawer-01..02` (trailing right drawer, leading left drawer).

## State, Identity & Host Ownership

- Bind each drawer to its own stable `open` (`*ui.Signal[bool]`), draft signals, and optional `*ui.ScrollState` on the host model; passing nil `open` renders nothing safely, and swapping the signal via `ui.DynamicOn` resets motion cleanly without mutating either signal.
- No public `Close()` method exists on `ui/surface`; native `ui.DialogBase` owns modal focus trapping, top-layer dismissal, and returning focus to the opener after the 300 ms exit spring finishes.
- `DrawerOptions.Configure` runs once per panel mount. Reopening during exit reuses the panel.
- `body` and `actions` build when the panel mounts—remaining alive through the exit transition—and must never retain `ui.Element` values across unmounts.

## Key Contracts & Pitfalls

- Call `surface.Drawer` unconditionally (even when `Peek()` is false); removing the call abruptly tears down the modal without exit animation or smooth retargeting, whereas reopening while exiting reverses smoothly from the current position and velocity.
- Closing, `Escape`, and backdrop clicks set `Set(false)` before calling `OnDismiss` (direct `Set(false)` skips `OnDismiss`, and disabling hides the drawer while preserving `open`); keep validation, submission, and state cleanup in explicit `actions` callbacks.
- `DrawerOptions.Width` defaults to 460 DIP and clamps to the viewport; in windows narrower than 720 DIP, the drawer automatically fills the full window width. Partial-width drawers apply a leading/trailing edge seam border (and floating lift in Light/Dark, zero shadow on OLED Black).
- `DrawerOptions.Scrim` defaults to `DrawerScrimDefault`; use `DrawerScrimSubtle` to keep the underlying page legible during live inspection or `DrawerScrimTransparent` for an untinted click-to-dismiss backdrop. Wrap in `theme.WithReducedMotion` (or rely on system reduced motion) to snap drawer slide and fade transitions immediately.
- Oversized headers and wrapping `actions` rows scroll independently of `body`.

## Related & Next Hop

- Overlay modality and surface comparison: [patterns-overlays.md](../patterns-overlays.md)
- Centered modal dialogs and alert dialogs: [dialog.md](dialog.md)
