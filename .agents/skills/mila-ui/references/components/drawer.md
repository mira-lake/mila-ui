---
packages: ["ui/surface"]
---

# Drawer (`ui/surface`)

Full-height window-edge modal slide-over sheet (`Drawer`) with header close button, independently scrolling body, optional wrapping actions, and animated focus-managed exit.

## Use / Do Not Use

- Use `surface.Drawer` (`surface.DrawerRight` default or `surface.DrawerLeft`) for secondary detail inspectors, file previews, or slide-over task panels anchored to a window edge.
- Use `surface.Surface` directly only when building a custom header/body/footer drawer or expanded sheet layout.
- Do not use for centered short forms or destructive confirmations; use `surface.Dialog` or `surface.AlertDialog` ([dialog.md](dialog.md)).
- Do not mount `surface.Drawer` conditionally (`if open { Drawer(...) }`); call it on every build even while closed so exit animations and focus return complete cleanly.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/surface`.
- Primary call: `surface.Drawer(c, open, o, body, actions, scroll)` with `surface.DrawerOptions`, `surface.DrawerSide` (`surface.DrawerRight`, `surface.DrawerLeft`), and `surface.DrawerScrim` (`surface.DrawerScrimDefault`, `surface.DrawerScrimSubtle`, `surface.DrawerScrimTransparent`).
- Forms: `Drawer-01..02` (trailing right drawer, leading left drawer).

## State, Identity & Host Ownership

- Key `surface.Drawer` with `c.Key(...)` before construction and bind each drawer to its own stable `open` (`*bool`), draft fields, and optional `*ui.ScrollState` on the host model.
- No public `Close()` method exists on `ui/surface`; native `DialogBase` owns modal focus trapping, top-layer dismissal, and returning focus to the opener after exit finishes.
- `body` and `actions` build synchronously—including during the exit transition—and must never retain `ui.Element` or `*ui.Context` values.

## Key Contracts & Pitfalls

- Call `surface.Drawer` unconditionally on every frame (even when `*open` is false); removing the call abruptly tears down the modal without exit animation or smooth retargeting, whereas reopening while exiting reverses smoothly from the current offset.
- Closing, `Escape`, and backdrop clicks only set `*open = false`; keep validation, submission, and state cleanup in explicit `actions` callbacks.
- `DrawerOptions.Width` defaults to 460 DIP and clamps to the viewport; in windows narrower than 720 DIP, the drawer automatically fills the full window width. Partial-width drawers apply a leading/trailing edge seam border (and floating lift in Light/Dark, zero shadow on OLED Black).
- `DrawerOptions.Scrim` defaults to `DrawerScrimDefault`; use `DrawerScrimSubtle` to keep the underlying page legible during live inspection (such as appearance tuning) or `DrawerScrimTransparent` for an untinted click-to-dismiss backdrop. Set `DrawerOptions.ReduceMotion` to snap drawer slide and fade transitions immediately alongside system reduced motion.
- Oversized headers and wrapping `actions` rows scroll independently of `body`.

## Related & Next Hop

- Overlay modality and surface comparison: [patterns-overlays.md](../patterns-overlays.md)
- Centered modal dialogs and alert dialogs: [dialog.md](dialog.md)
