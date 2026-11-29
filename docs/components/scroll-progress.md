# Scroll Progress (`ui/scrollprogress`)

`ui/scrollprogress` provides two monochrome geometric reading-progress
indicators that bind directly to a host `*ui.ScrollState` or accept an explicit
`Progress` fraction for virtualized views:

- **`Bar`**: An edge-attached hairline (`DefaultBarThickness`, 2 DIP) pinned
  flush along the top (`Top`, default) or bottom (`Bottom`) inner edge of a
  clipped container.
- **`Ring`**: A compact hollow circle (`DefaultRingSize`, 30 DIP;
  `DefaultRingStroke`, 2 DIP) with a subtle track and a clockwise primary-ink
  arc starting at twelve o'clock.

The Gallery showcases both forms together under **Basic Controls → Scroll
Progress** (`ScrollProgress-01`, slug `scroll-progress`, page `803`).

## Synchronized Bar and Ring

Wrap a `ui.Scroll` container in a clipped box and mount `Bar` and `Ring` against
the same `*ui.ScrollState`. `Bar` uses absolute positioning inside the parent's
padding box with pointer pass-through, so it hugs rounded corners cleanly without
taking layout space or blocking pointer or wheel input.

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
	card := ui.Box(c).FillWidth().Height(360).Clip()
	theme.TokensFor(c.Theme()).ApplyPanel(card)
	card.Children(func() {
		ui.Scroll(c.Key("article")).Fill().TrackScroll(&m.Scroll).Children(func() {
			ui.Column(c).FillWidth().Padding(24, 56, 24, 24).Gap(16).Children(func() {
				ui.Text(c, "Long reading content…")
			})
		})
		scrollprogress.Bar(c.Key("bar"), scrollprogress.BarOptions{
			Scroll:   &m.Scroll,
			Position: scrollprogress.Top,
		})
		scrollprogress.Ring(c.Key("ring"), scrollprogress.RingOptions{
			Scroll:  &m.Scroll,
			Label:   "Back to top",
			Tooltip: "Back to top",
			OnClick: func() {
				m.Scroll.ScrollTo(0, 0, ui.Smooth)
			},
		}).Absolute().Top(12).Right(14)
	})
}
```

## Virtualized and explicit progress

Pass `Progress` in `[0, 1]` with `Scroll: nil` when driving progress from a
virtualized list or custom viewport. When a non-nil `Scroll` is also present,
set `HasProgress: true` so explicit `Progress` (including `0`) always takes
precedence over `Scroll`.

```go
package virtualprogressexample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/scrollprogress"
)

func VirtualBar(c *ui.Context, ratio float32) {
	ui.Box(c).FillWidth().Height(240).Clip().Children(func() {
		scrollprogress.Bar(c.Key("virtual-bar"), scrollprogress.BarOptions{
			Progress: ratio,
			Position: scrollprogress.Bottom,
		})
	})
}
```

## Behavior and contracts

- **Zero and non-scrollable safety**: `Scroll.Y / Scroll.MaxY` clamps to
  `[0, 1]`, and non-finite inputs (`NaN`, `Inf`) or non-scrollable states
  (`MaxY <= 0`) resolve cleanly to `0`. At `0%` or when not scrollable, `Bar`
  paints zero pixels and `Ring` paints only its quiet track circle.
- **Passive vs. interactive `Ring`**: Leaving `OnClick` nil renders `Ring` as a
  passive, non-focusable, pointer pass-through `ui.RoleProgress` element.
  Supplying `OnClick` upgrades `Ring` to a native focusable `ui.RoleButton`
  supporting pointer clicks and `Enter`/`Space` activation with subtle hover and
  press feedback while keeping the same minimal hollow appearance at rest.
- **Critically damped spring and zero idle frames**: Spring smoothing is enabled
  by default and advances in paint-only frames without rebuilding the parent
  view, stopping completely once settled. Set `NoSpring: true` to snap directly
  to the live ratio. `ReduceMotion`, system reduced motion, `c.Instant()`,
  hidden or inactive windows, hidden routes, offscreen bounds, disabled
  ancestors, source swaps, and non-scrollable transitions snap immediately with
  zero pending frames.
- **Appearances and direction**: Monochrome ink resolves from `tok.Text.Primary`
  and `tok.Border.Subtle` (`tok.Border.Base` in High Contrast) across Moon
  Light, Moon Dark, and OLED Pure Black, with optional `Color` and `TrackColor`
  overrides. `Bar` automatically mirrors its fill direction in right-to-left
  layouts.

[Implementation](../../ui/scrollprogress)
