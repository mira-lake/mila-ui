---
packages: ["ui/scrollprogress"]
---

# Scroll Progress (`ui/scrollprogress`)

Monochrome edge-attached reading progress bar (`Bar`), hollow circular progress indicator (`Ring`), and clipped scroll container wrapper (`Scroll`) bound to `*ui.ScrollState` or an explicit fraction.

## Use / Do Not Use

- Use `scrollprogress.Scroll` to wrap scrollable reading content with a hairline `Bar`, optional corner `Ring`, and `HideScrollbar: true` when hiding MyGo's native scrollbar.
- Use standalone `scrollprogress.Bar` and `scrollprogress.Ring` inside a clipped parent when an existing `*ui.ScrollState` or virtualized list owns scrolling (`Progress func() float32` and `OnSeek`).
- Do not use `ui/scrollprogress` for determinate task uploads or multi-step completion ([progress-ring.md](progress-ring.md)).
- Do not omit `s.Overflow(s.Clip)` or bounded dimensions on a parent hosting standalone `scrollprogress.Bar`, which anchors with `s.Position(s.Absolute)` and `s.ZIndex(1)` to the chosen edge.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/scrollprogress`.
- Primary calls: `scrollprogress.Scroll(scroll, scrollOpts, content)`, `scrollprogress.Bar(barOpts)`, `scrollprogress.Ring(ringOpts)`.
- Options, constants & edges: `scrollprogress.ScrollOptions` (`HideScrollbar`, `NoBar`, `Bar`, `ShowRing`, `Ring`, `RingInset`, `NoSpring`), `scrollprogress.BarOptions` (`Scroll`, `Progress func() float32`, `Position`, `Thickness`, `Color`, `TrackColor`, `Label prop.Text`, `Scrub`, `OnSeek`, `NoSpring`), `scrollprogress.RingOptions` (`Scroll`, `Progress func() float32`, `Size`, `StrokeWidth`, `Color`, `TrackColor`, `Label prop.Text`, `OnClick`, `NoSpring`), `scrollprogress.Position` (`scrollprogress.Top`, `scrollprogress.Bottom`, `scrollprogress.Right`, `scrollprogress.Left`), `scrollprogress.DefaultBarThickness` (2 DIP), `scrollprogress.DefaultRingSize` (22 DIP), `scrollprogress.DefaultRingStroke` (1.75 DIP). Disable via native `.Disabled(...)` on the returned element, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Forms: `ScrollProgress-01` (`scroll-progress`: wrapped scroll container with hidden native scrollbar, edge scrub bars across all four edges, and interactive back-to-top corner ring).

## State, Identity & Host Ownership

- Retain a `*ui.ScrollState` created with `ui.NewScrollState()` for each independently scrolling region; when rendering multiple readers in `ui.For`, key each row by a stable item ID so each indicator keeps its own local spring state.
- Passing `nil` for `scroll` in `scrollprogress.Scroll` safely renders the clipped scroll container without calling `TrackScroll` (`content == nil` is also safe); child indicators then read their own `Scroll` or explicit `Progress` getter.
- No public `Close()` method exists on `ui/scrollprogress`; spring state is element-local and cleans up on unmount, while the host retains `*ui.ScrollState` and virtualized `Progress` / `OnSeek` callbacks.

## Key Contracts & Pitfalls

- `Bar` and `Ring` repaint when a `Progress` getter first resolves, including with reduced motion enabled.
- When `Progress` is nil and `Scroll` is non-nil, `Y() / MaxY()` drives the ratio reactively (`MaxY() <= 0` or non-finite values resolve to `0`); when `Progress` is non-nil, it drives the ratio directly (`[0, 1]`).
- `BarOptions.Scrub` creates a 10 DIP edge hit target that seeks without stealing keyboard focus; with explicit `Progress` (and no `Scroll`), `Scrub` requires a non-nil `BarOptions.OnSeek` to remain interactive. When driven by `Scroll` with `OnSeek` also set, scrubbing calls `ScrollTo` without animation and invokes `OnSeek(fraction)`.
- A nil `RingOptions.OnClick` renders `Ring` as a passive, pointer pass-through `ui.RoleProgress` element; a non-nil `OnClick` upgrades it to a focusable circular `ui.RoleButton` (`Enter`/`Space`).
- `ScrollOptions.NoSpring` snaps directly without critically damped spring smoothing; scoped `theme.WithReducedMotion`, window `motion.Adopt`, and system reduced motion snap motion immediately (default `RingInset` is 14 DIP to clear a 10 DIP scrub strip).
- Native `.Disabled(...)` (and disabled ancestors) disables scrub seeking and interactive ring activation and snaps motion immediately.

## Related & Next Hop

- Task completion rings: [progress-ring.md](progress-ring.md)
- Document readers and scroll rails: [markdown.md](markdown.md)
