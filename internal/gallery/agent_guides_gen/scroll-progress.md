---
packages: ["ui/scrollprogress"]
---

# Scroll Progress (`ui/scrollprogress`)

Monochrome edge-attached reading progress bar (`Bar`), hollow circular progress indicator (`Ring`), and clipped scroll container wrapper (`Scroll`) bound to `*ui.ScrollState` or an explicit fraction.

## Use / Do Not Use

- Use `scrollprogress.Scroll` to wrap scrollable reading content with a hairline `Bar`, optional corner `Ring`, and `HideScrollbar: true` when hiding MyGo's native scrollbar.
- Use standalone `scrollprogress.Bar` and `scrollprogress.Ring` inside a clipped parent when an existing `ui.ScrollState` or virtualized list owns scrolling (`HasProgress: true`, `Progress` / `ProgressFunc`, and `OnSeek`).
- Do not use `ui/scrollprogress` for determinate task uploads or multi-step completion ([progress-ring.md](progress-ring.md)).
- Do not omit `s.Overflow(s.Clip)` or bounded dimensions on a parent hosting standalone `scrollprogress.Bar`, which anchors with `s.Position(s.Absolute)` and `s.ZIndex(1)` to the chosen edge.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/scrollprogress`.
- Primary calls: `scrollprogress.Scroll(scroll, scrollOpts, content)`, `scrollprogress.Bar(barOpts)`, `scrollprogress.Ring(ringOpts)`.
- Options, constants & edges: `scrollprogress.ScrollOptions`, `scrollprogress.BarOptions`, `scrollprogress.RingOptions`, `scrollprogress.Position` (`scrollprogress.Top`, `scrollprogress.Bottom`, `scrollprogress.Right`, `scrollprogress.Left`), `scrollprogress.DefaultBarThickness` (2 DIP), `scrollprogress.DefaultRingSize` (22 DIP), `scrollprogress.DefaultRingStroke` (1.75 DIP).
- Reactive options: `BarOptions` and `RingOptions` support `*Func` counterparts (`ScrollFunc`, `ProgressFunc`, `HasProgressFunc`, `PositionFunc` on `BarOptions`, `ColorFunc`, `TrackColorFunc`, `LabelFunc`, `ScrubFunc` on `BarOptions`, `TooltipFunc` / `OnClickFunc` on `RingOptions`, `DisabledFunc`, `NoSpringFunc`, `ReduceMotionFunc`), and `ScrollOptions` adds `HideScrollbarFunc`.
- Forms: `ScrollProgress-01` (`scroll-progress`: wrapped scroll container with hidden native scrollbar, edge scrub bars across all four edges, and interactive back-to-top corner ring).

## State, Identity & Host Ownership

- Retain a `*ui.ScrollState` created with `ui.NewScrollState()` for each independently scrolling region; when rendering multiple readers in `ui.For`, key each row by a stable item ID so each indicator keeps its own local spring state.
- Passing `nil` for `scroll` in `scrollprogress.Scroll` safely renders the clipped scroll container without calling `TrackScroll` (`content == nil` is also safe); child indicators then read their own `Scroll`, `ScrollFunc`, or explicit `Progress` / `ProgressFunc`.
- No public `Close()` method exists on `ui/scrollprogress`; spring state is element-local and cleans up on unmount, while the host retains `*ui.ScrollState` and virtualized `ProgressFunc` / `OnSeek` callbacks.

## Key Contracts & Pitfalls

- When `HasProgress` (or `HasProgressFunc`) is false and the active `Scroll` is non-nil, `Y() / MaxY()` drives the ratio reactively (`MaxY() <= 0` or non-finite values resolve to `0`); when `HasProgress` is true or `Scroll` is `nil`, `Progress` / `ProgressFunc` drives it directly (`[0, 1]`).
- `BarOptions.Scrub` (or `ScrubFunc`) creates a 10 DIP edge hit target that seeks without stealing keyboard focus; with `HasProgress: true`, `Scrub` requires a non-nil `BarOptions.OnSeek` to remain interactive. When `!HasProgress` and both `Scroll` and `OnSeek` are set, scrubbing calls `ScrollTo` without animation and invokes `OnSeek(fraction)`.
- `RingOptions.OnClick` / `OnClickFunc` resolving to `nil` renders `Ring` as a passive, pointer pass-through `ui.RoleProgress` element (ignoring `Tooltip`); non-nil upgrades it to a focusable circular `ui.RoleButton` (`Enter`/`Space`), and `OnClickFunc` switches dynamically between passive and interactive modes.
- `ScrollOptions.NoSpring` / `NoSpringFunc` snaps directly without critically damped spring smoothing; `ScrollOptions.ReduceMotion` / `ReduceMotionFunc` combines with `Bar`/`Ring` flags via logical OR (default `RingInset` is 14 DIP to clear a 10 DIP scrub strip).
- `Disabled` / `DisabledFunc` (and disabled ancestors) disables scrub seeking and interactive ring activation and snaps motion immediately.

## Related & Next Hop

- Task completion rings: [progress-ring.md](progress-ring.md)
- Document readers and scroll rails: [markdown.md](markdown.md)
