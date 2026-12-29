# Scroll Progress (`ui/scrollprogress`)

`ui/scrollprogress` provides two monochrome geometric reading-progress
indicators plus a composable scroll container wrapper that bind directly to a
host `*ui.ScrollState` or accept an explicit `Progress` fraction for
virtualized views:

- **`Bar`**: An edge-attached hairline (`DefaultBarThickness`, 2 DIP) pinned
  flush along any of the four container inner edges (`Top`, `Bottom`, `Right`,
  or `Left`), with optional `Scrub` support for hover thickening and direct
  click-or-drag seeking.
- **`Ring`**: A compact hollow circle (`DefaultRingSize`, 22 DIP;
  `DefaultRingStroke`, 1.75 DIP) with a subtle track and a clockwise
  primary-ink arc starting at twelve o'clock.
- **`Scroll`**: A clipped container wrapper combining `ui.ScrollView` with optional
  `HideScrollbar` (hides MyGo's native vertical scrollbar to avoid double
  bars), `Bar`, and corner `Ring`.

The Gallery showcases all options together under **Feedback & Status → Scroll
Progress** (`ScrollProgress-01`).

## Wrapped Scroll container with hidden native scrollbar

Use `scrollprogress.Scroll` when replacing MyGo's native vertical scrollbar
with a vertical `Right` scrub bar or pairing a `Top` hairline with a compact
corner `Ring`. Wheel, trackpad, keyboard, and programmatic scrolling stay
active when `HideScrollbar` is enabled. Call `NewReaderModel()` once per
reader. Keep its `ui.NewScrollState()` instance across remounts to restore the
scroll position.

```go
package scrollprogressexample

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/scrollprogress"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type ReaderModel struct {
	Scroll *ui.ScrollState
}

func NewReaderModel() *ReaderModel {
	return &ReaderModel{Scroll: ui.NewScrollState()}
}

func (m *ReaderModel) View() {
	reduced := motion.Reduced()
	scrollprogress.Scroll(m.Scroll, scrollprogress.ScrollOptions{
		HideScrollbar: true,
		Bar: scrollprogress.BarOptions{
			Position: scrollprogress.Right,
			Scrub:    true,
		},
		ShowRing: true,
		Ring: scrollprogress.RingOptions{
			Label: prop.Str("Back to top"),
			OnClick: func() {
				if reduced.Peek() {
					m.Scroll.ScrollTo(0, 0)
					return
				}
				m.Scroll.ScrollTo(0, 0, ui.Smooth)
			},
		},
	}, func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(24, 52, 24, 24),
			s.Gap(theme.SpaceGroup),
		).Children(func() {
			for range 24 {
				ui.Text("Long reading paragraph with enough vertical content to scroll the container.")
			}
		})
	}).Style(
		s.Width(s.Fill), s.Height(360),
		theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.Panel }),
	)
}
```

## Standalone Bar and Ring for existing containers

When a host already owns its `ui.ScrollView` container (such as a document reader
or dialog body), mount `Bar` and `Ring` directly inside a clipped wrapper bound
to the same `*ui.ScrollState`. Pass a `Progress` reader (`func() float32`) in
`[0, 1]` (which takes precedence over `Scroll` when non-nil) and optional
`OnSeek` for virtualized lists. For changing values, pass a reader such as
`ratio := ui.NewSignal(float32(0))` to `VirtualBar`. The host's seek handler
scrolls the list and the host publishes the resulting fraction with
`ratio.Set`. Both indicators follow `ratio.Get` through `Progress`.

```go
package virtualprogressexample

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/scrollprogress"
)

func VirtualBar(ratio ui.Reader[float32], seek func(float32)) {
	ui.Box().Style(s.Width(s.Fill), s.Height(240), s.Overflow(s.Clip)).Children(func() {
		scrollprogress.Bar(scrollprogress.BarOptions{
			Progress: ratio.Get,
			Position: scrollprogress.Bottom,
			Scrub:    true,
			OnSeek:   seek,
		})
		scrollprogress.Ring(scrollprogress.RingOptions{
			Progress:    ratio.Get,
			Size:        18,
			StrokeWidth: 1.5,
		}).Style(s.Position(s.Absolute), s.Top(14), s.InsetEnd(14))
	})
}
```

## Behavior and contracts

- For **standalone placement**, key changing rows of `ui.For` by stable
  item ID so each reader keeps its own state.
  A standalone `Bar` sets `s.Position(s.Absolute)` and `s.ZIndex(1)` and anchors
  itself to the chosen edge. Give its parent bounded dimensions and use
  `s.Overflow(s.Clip)` to clip the contents.
- **`Scroll` wrapper options and `nil` safety**: `Scroll(nil, ...)` renders
  the clipped scrollable container without calling `TrackScroll` (and tolerates
  a `nil` `content` callback); child indicators then use their own `Scroll` or
  explicit progress (defaulting to `0`). By default, indicators inherit the
  wrapper's scroll state. Wrap a standalone indicator in `ui.DynamicOn` to
  switch between scroll states. Set `NoBar: true` to
  omit `Bar`; set `ShowRing: true` to mount the top-trailing corner `Ring` inset
  by `RingInset` (defaults to `14` DIP when `<= 0` or non-finite, keeping the
  default corner ring clear of a 10 DIP scrub edge strip, and clamps to
  `[4, 64]` DIP; smaller custom insets such as `4`–`9` DIP can overlap a scrub
  strip).
- **Four edges, thickness, and `Scrub`**: `Position` accepts `Top` (default),
  `Bottom`, `Right`, or `Left`. `Right` and `Left` fill top-to-bottom flush
  along the vertical edge. `BarOptions.Thickness` defaults to `2` DIP and
  clamps to `[1, 8]` DIP (expanding up to `min(max(thickness+2, 4), 8)` DIP on
  scrub hover). Leaving `Scrub` false keeps `Bar` purely passive and pointer
  pass-through. Setting `Scrub: true` requires a seek target (`OnSeek != nil`,
  or `Progress == nil && Scroll != nil`): when `Progress != nil` and
  `OnSeek == nil`, `Scrub` stays inactive and pass-through even if `Scroll` is
  set. When `Progress == nil` and both `Scroll` and `OnSeek` are set, scrubbing
  calls `ScrollTo` without animation (canceling any active glide) and also
  invokes `OnSeek(fraction)`. Scrubbing uses a 10 DIP edge hit strip without
  stealing keyboard focus and cancels cleanly if disabled, hidden, inactive,
  non-scrollable, or rebound mid-drag.
- **Zero and non-scrollable safety**: `scroll.Y() / scroll.MaxY()` clamps to
  `[0, 1]`, and non-finite inputs (`NaN`, `Inf`) or non-scrollable states
  (`MaxY() <= 0`) resolve cleanly to `0`. Once settled at `0%` with hover
  retracted, or when not scrollable, `Bar` paints zero pixels; while retracting
  toward `0%` or fading out from hover/scrub, `Bar` continues painting until
  settled, and a scrollable bar with `Scrub: true` at `0%` paints its expanded
  track strip while hovered or scrubbed (with zero progress fill). `Ring`
  always paints its quiet track circle at `0%`.
- **Passive and interactive rings**: `Ring` defaults to 22 DIP
  diameter (clamped to `[14, 64]` DIP) and 1.75 DIP stroke (clamped to
  `[1, Size*0.25]` DIP), with a localized default accessible label when `Label`
  is empty (shared by `Bar`). Leaving `OnClick` nil keeps `Ring` passive,
  non-focusable, and pointer pass-through (`ui.RoleProgress`). Supplying
  `OnClick` upgrades `Ring` to a native focusable `ui.RoleButton` supporting
  pointer clicks and `Enter`/`Space` activation (chain `.Tooltip(...)` on the
  returned element when adding a hover tooltip) while keeping the same minimal
  hollow appearance at rest. Wrap `Ring` in `ui.DynamicOn` to switch between
  interactive and passive modes.
- **Critically damped spring and zero idle frames**: Spring smoothing is
  enabled by default. The spring runs in paint-only frames and stops once
  settled. Accessibility values follow the target fraction directly.
  Active scrub drags track 1:1 immediately. Set `NoSpring: true` to snap
  directly to the live ratio. Reduced motion (`theme.WithReducedMotion`,
  `motion.Adopt`, or system reduced motion),
  instant updates, hidden or inactive windows, hidden routes, offscreen bounds,
  disabled ancestors, source swaps, and non-scrollable transitions snap
  immediately with zero pending frames.
- **Appearances, `TrackColor`, and direction**: Monochrome ink resolves from
  `tok.Text.Primary` and `tok.Border.Quiet` across Moon Light, Moon Dark, and
  OLED Pure Black (including High Contrast), with optional
  `Color` and `TrackColor` overrides. On `Bar`, `TrackColor` only paints while
  a scrub-enabled bar is hovered, actively scrubbed, or finishing its hover
  fade-out transition (passive and settled resting bars never draw a track).
  Horizontal `Bar` mirrors fill and scrub direction in right-to-left layouts,
  and `Scroll` mirrors its corner `Ring` to the top-left edge in RTL.

[Implementation](../../ui/scrollprogress)
