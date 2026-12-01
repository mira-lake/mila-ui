---
packages: ["ui/scrollprogress"]
---

# Scroll Progress (`ui/scrollprogress`)

Monochrome edge-attached reading progress bar (`Bar`), hollow circular progress indicator (`Ring`), and clipped scroll container wrapper (`Scroll`) bound to `*ui.ScrollState` or an explicit fraction.

## Use / Do Not Use

- Use `scrollprogress.Scroll` to wrap scrollable reading content with a hairline `Bar`, optional corner `Ring`, and `HideScrollbar: true` when hiding MyGo's native scrollbar.
- Use standalone `scrollprogress.Bar` and `scrollprogress.Ring` inside a clipped parent when an existing `ui.Scroll` or virtualized list owns scrolling (`HasProgress: true`, `Progress`, and `OnSeek`).
- Do not use `ui/scrollprogress` for determinate task uploads or multi-step completion (`components/progress-ring.md`).
- Do not omit `.Clip()` or bounded dimensions on a parent hosting standalone `scrollprogress.Bar`, which anchors `.Absolute().ZIndex(1)` to the chosen edge.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/scrollprogress`.
- Primary calls: `scrollprogress.Scroll(c, scrollState, scrollOpts, content)`, `scrollprogress.Bar(c, barOpts)`, `scrollprogress.Ring(c, ringOpts)`.
- Options & edges: `scrollprogress.ScrollOptions`, `scrollprogress.BarOptions`, `scrollprogress.RingOptions`, `scrollprogress.Position` (`scrollprogress.Top`, `scrollprogress.Bottom`, `scrollprogress.Right`, `scrollprogress.Left`).
- Forms: `ScrollProgress-01` (wrapped scroll container with hidden native scrollbar, edge scrub bars across all four edges, and interactive back-to-top corner ring).

## State, Identity & Host Ownership

- Key every `scrollprogress.Bar`, `scrollprogress.Ring`, and `scrollprogress.Scroll` call with `c.Key(...)` among siblings so spring and scrub state stay attached to the right instance.
- No public `Close()` method exists on `ui/scrollprogress`; spring state is element-local, while the host retains `*ui.ScrollState` and virtualized `Progress`/`OnSeek` callbacks.

## Key Contracts & Pitfalls

- When `HasProgress` is false and `Scroll` is non-nil, the bound `*ui.ScrollState` (`Y` / `MaxY`) drives the ratio; when `HasProgress` is true or `Scroll` is nil, `Progress` drives it directly (`[0, 1]`).
- `BarOptions.Scrub: true` creates a 10 DIP edge hit target that seeks without stealing keyboard focus; with `HasProgress: true`, `Scrub` requires a non-nil `BarOptions.OnSeek` to remain interactive.
- `RingOptions.OnClick == nil` renders `Ring` as a passive `ui.RoleProgress` element (ignoring `Tooltip`); non-nil `OnClick` turns it into a focusable circular button (`Enter`/`Space`).
- `ScrollOptions.NoSpring` snaps directly without critically damped spring smoothing; `ScrollOptions.ReduceMotion` forwards to both `Bar` and `Ring` (default `RingInset` is 14 DIP to clear a 10 DIP scrub strip).

## Related & Next Hop

- Task completion rings: [progress-ring.md](progress-ring.md)
- Document readers and scroll rails: [markdown.md](markdown.md)
