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
- **`Scroll`**: A clipped container wrapper combining `ui.Scroll` with optional
  `HideScrollbar` (hides MyGo's native vertical scrollbar to avoid double
  bars), `Bar`, and corner `Ring`.

The Gallery showcases all options together under **Feedback & Status → Scroll
Progress** (`ScrollProgress-01`, slug `scroll-progress`, page `803`).

## Wrapped Scroll container with hidden native scrollbar

Use `scrollprogress.Scroll` when replacing MyGo's native vertical scrollbar
with a vertical `Right` scrub bar or pairing a `Top` hairline with a compact
corner `Ring`. Wheel, trackpad, keyboard, and programmatic scrolling stay
active when `HideScrollbar` is enabled.

```go
package scrollprogressexample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/scrollprogress"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type ReaderModel struct {
	Scroll ui.ScrollState
}

func (m *ReaderModel) View(c *ui.Context) {
	card := scrollprogress.Scroll(c, &m.Scroll, scrollprogress.ScrollOptions{
		HideScrollbar: true,
		Bar: scrollprogress.BarOptions{
			Position: scrollprogress.Right,
			Scrub:    true,
		},
		ShowRing: true,
		Ring: scrollprogress.RingOptions{
			Label:   "Back to top",
			Tooltip: "Back to top",
			OnClick: func() {
				m.Scroll.ScrollTo(0, 0, ui.Smooth)
			},
		},
	}, func() {
		ui.Column(c).FillWidth().Padding(24, 52, 24, 24).Gap(16).Children(func() {
			for range 24 {
				ui.Text(c, "Long reading paragraph with enough vertical content to scroll the container.")
			}
		})
	}).FillWidth().Height(360)
	theme.TokensFor(c.Theme()).ApplyPanel(card)
}
```

## Standalone Bar and Ring for existing containers

When a host already owns its `ui.Scroll` container (such as a document reader
or dialog body), mount `Bar` and `Ring` directly inside a clipped wrapper bound
to the same `*ui.ScrollState`. Pass `Progress` in `[0, 1]` (with `Scroll: nil`,
or `HasProgress: true` to override a bound `Scroll`) and optional `OnSeek` for
virtualized lists.

```go
package virtualprogressexample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/scrollprogress"
)

func VirtualBar(c *ui.Context, ratio float32, seek func(float32)) {
	ui.Box(c).FillWidth().Height(240).Clip().Children(func() {
		scrollprogress.Bar(c.Key("virtual-bar"), scrollprogress.BarOptions{
			Progress:    ratio,
			HasProgress: true,
			Position:    scrollprogress.Bottom,
			Scrub:       true,
			OnSeek:      seek,
		})
		scrollprogress.Ring(c.Key("virtual-ring"), scrollprogress.RingOptions{
			Progress:    ratio,
			HasProgress: true,
			Size:        18,
			StrokeWidth: 1.5,
		}).Absolute().Top(14).Right(14)
	})
}
```

## Behavior and contracts

- **Keying and standalone placement**: Call `c.Key(...)` before `Bar`, `Ring`,
  or `Scroll` whenever sibling order can change so local spring and scrub state
  stay attached to the right instance. Standalone `Bar` already sets
  `.Absolute().ZIndex(1)` anchored to its chosen edge, so mount it inside a
  bounded (typically `.Clip()`) parent container.
- **`Scroll` wrapper options and `nil` safety**: `Scroll(c, nil, ...)` renders
  the clipped scrollable container without calling `TrackScroll` (and tolerates
  a `nil` `content` callback); child indicators then use their own `Scroll` or
  explicit `Progress`/`HasProgress` (defaulting to `0`). Set `NoBar: true` to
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
  or `!HasProgress && Scroll != nil`): when `HasProgress: true` and
  `OnSeek == nil`, `Scrub` stays inactive and pass-through even if `Scroll` is
  set. When `!HasProgress` and both `Scroll` and `OnSeek` are set, scrubbing
  updates `Scroll.Y` directly (canceling any active smooth glide) and also
  invokes `OnSeek(fraction)`. Scrubbing uses a 10 DIP edge hit strip without
  stealing keyboard focus and cancels cleanly if disabled, hidden, inactive,
  non-scrollable, or rebound mid-drag.
- **Zero and non-scrollable safety**: `Scroll.Y / Scroll.MaxY` clamps to
  `[0, 1]`, and non-finite inputs (`NaN`, `Inf`) or non-scrollable states
  (`MaxY <= 0`) resolve cleanly to `0`. Once settled at `0%` with hover
  retracted, or when not scrollable, `Bar` paints zero pixels; while retracting
  toward `0%` or fading out from hover/scrub, `Bar` continues painting until
  settled, and a scrollable bar with `Scrub: true` at `0%` paints its expanded
  track strip while hovered or scrubbed (with zero progress fill). `Ring`
  always paints its quiet track circle at `0%`.
- **Compact passive vs. interactive `Ring`**: `Ring` defaults to 22 DIP
  diameter (clamped to `[14, 64]` DIP) and 1.75 DIP stroke (clamped to
  `[1, Size*0.25]` DIP), with a localized default accessible label when `Label`
  is empty (shared by `Bar`). Leaving `OnClick` nil keeps `Ring` passive,
  non-focusable, and pointer pass-through (`ui.RoleProgress`), and ignores
  `RingOptions.Tooltip`. Supplying `OnClick` upgrades `Ring` to a native
  focusable `ui.RoleButton` supporting pointer clicks, `Enter`/`Space`
  activation, and `Tooltip` while keeping the same minimal hollow appearance at
  rest.
- **Critically damped spring and zero idle frames**: Spring smoothing is
  enabled by default; spring sampling itself advances in paint-only frames
  without rebuilding the parent view and stops completely once settled (changes
  that cross the accessibility sync threshold or flip scrub scrollability still
  request `Invalidate` to keep assistive state and scrub availability current).
  Active scrub drags track 1:1 immediately. Set `NoSpring: true` to snap
  directly to the live ratio. `ReduceMotion`, system reduced motion,
  `c.Instant()`, hidden or inactive windows, hidden routes, offscreen bounds,
  disabled ancestors, source swaps, and non-scrollable transitions snap
  immediately with zero pending frames.
- **Appearances, `TrackColor`, and direction**: Monochrome ink resolves from
  `tok.Text.Primary` and `tok.Border.Subtle` (`tok.Border.Base` in High
  Contrast) across Moon Light, Moon Dark, and OLED Pure Black, with optional
  `Color` and `TrackColor` overrides. On `Bar`, `TrackColor` only paints while
  a scrub-enabled bar is hovered, actively scrubbed, or finishing its hover
  fade-out transition (passive and settled resting bars never draw a track).
  Horizontal `Bar` mirrors fill and scrub direction in right-to-left layouts,
  and `Scroll` mirrors its corner `Ring` to the top-left edge in RTL.

[Implementation](../../ui/scrollprogress)
