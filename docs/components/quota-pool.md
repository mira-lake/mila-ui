# Subscription Quota Pools

`github.com/mira-lake/mila-ui/ui/quotapool` provides compact subscription quota
pool indicators, a scrollable 52-DIP navigation rail, and anchored multi-window
detail cards backed by `ui/meter` compact capacity bars.

Discover `QuotaPool-01` (Corner Badge Quota Pool, `quota-pool-badge`, page 778),
`QuotaPool-02` (Submerged Logo Quota Pool, `quota-pool-submerged`, page 779),
`QuotaPool-03` (Quota Pool Rail & Popover, `quota-pool-rail`, page 780), and
`QuotaPool-04` (Workbench Rail & Preferences, `quota-pool-workbench`, page
781) under **AI Ops & Setup → Quota Pools**.

## Information hierarchy

Each compact pool focuses on at most two dimensions:

1. **Interior water basin (`Primary`)**: remaining capacity (`0..100`) of the
   most immediate usable window (for example, a 5-hour pool or a single-pool
   subscription).
2. **Outer cycle ring (`Secondary`, optional)**: remaining capacity (`0..100`)
   of the next longer cycle window (for example, a 7-day quota) when
   `HasSecondary` is true. Single-pool subscriptions render a quiet uniform rim
   so every item in a rail shares the same outer diameter.
3. **Anchored detail card (`Groups`)**: deeper cycles (such as monthly quotas)
   and secondary provider buckets (such as an Opus/Codex bucket) live in the
   anchored `DetailCard`. Above the 6-DIP compact capacity bar, the window shows
   `Label` followed by any `Detail` and `Meta` notes, and a right-aligned tabular
   reading preceded by an optional `ValueLabel`. The bar can show an elapsed-time
   tick. Its accessible reading includes the active scale, complement percentage
   and elapsed cycle when available. The hover tooltip also includes the notes.
   - **`DisplayMode`**: defaults to `DisplayUsed` (zero value and any
     unrecognized enum value fall back to `DisplayUsed`: bar length
     `100 - Remaining`, elapsed tick at `Elapsed`, and tabular consumed
     percentage). Switch to `DisplayRemaining` to plot remaining percentage
     (`Remaining`) with the elapsed tick at `100 - Elapsed`. Compact rail
     indicators always represent remaining water level regardless of
     `DisplayMode`. Switching modes recomputes the generated percentage and bar
     readings. A non-empty `Window.ValueText` continues to override the tabular
     reading in either mode.
   - Set `OnDisplayModeChange` on `DetailCardOptions` or `RailOptions` to show the
     header toggle between `Used` and `Left`. The refresh action is optional.
     Store the mode received by the callback in host state and pass it back
     through `DisplayMode`.

## Two visual variants

- **`VariantSubmergedLogo`** (default, `QuotaPool-02`): keeps an unbroken
  360-degree outer ring and centers the vector provider mark, splitting the
  mark into wet and dry tones along the live liquid wave contour. Optional
  2-character badges (such as `Op` or `GP`) sit in the lower-right corner to
  distinguish split buckets or multiple accounts from the same provider.
- **`VariantCornerBadge`** (`QuotaPool-01`): carves an explicit arc gap out of
  the upper-right outer ring for the provider badge so the secondary arc stays
  completely visible from `0%` to `100%`. By default the center shows the
  primary remaining percentage; set `HidePercent: true` on `IndicatorOptions` or
  `RailOptions` to hide the center numeral for a calmer, purely visual basin.

## Semantic health palette

Healthy reserves use an exception-based quiet neutral smoked-glass tone matching
the host theme (warm stone-silver on dark/black, soft slate on light) so dense
sidebars stay calm without optical glare. Chromatic color wakes up only on
scarcity: `DefaultWarnAt` (`25%`, warm amber) and `DefaultDangerAt` (`10%`,
calibrated coral red), evaluated independently for the primary basin, secondary
ring, and each detail window. Leaving `WarnAt` or `DangerAt` at `0` (or
non-positive) adopts those defaults; positive values in `(0, 100]` override
them (values `<= 0`, `> 100`, or non-finite fall back to those defaults, and
`DangerAt > WarnAt` clamps `DangerAt` to `WarnAt`). Known `0%` (depleted) retains an alert meniscus and rim, whereas
`PrimaryUnknown: true` or non-finite values (`NaN`, `±Inf`) draw a dashed
neutral outline so unavailable telemetry is never confused with zero. Supply a
non-zero `Color` or `SecondaryColor` to override the healthy fill tint.

## Consumer example

```go
package example

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/quotapool"
)

type QuotaBarModel struct {
	Rail         quotapool.RailState
	Variant      quotapool.Variant
	HidePercent  bool
	OpenOnHover  bool
	DisplayMode  quotapool.DisplayMode
	RefreshingID string
	FetchQuota   func(poolID string, done func())
}

func RenderQuotaRail(c *ui.Context, m *QuotaBarModel) {
	elapsedShort := 42.0
	elapsedWeek := 64.0
	pools := []quotapool.Pool{
		{
			ID:           "codex",
			Label:        "Codex",
			Account:      "Plus",
			Icon:         brands.OpenAI(),
			Primary:      8,
			HasSecondary: true,
			Secondary:    39,
			Refreshing:   m.RefreshingID == "codex",
			Groups: []quotapool.Group{
				{
					ID: "codex-windows",
					Windows: []quotapool.Window{
						{ID: "5h", Label: "5-hour window", Remaining: 8, Elapsed: &elapsedShort, Meta: "Resets in 48m"},
						{ID: "7d", Label: "Weekly quota", Remaining: 39, Elapsed: &elapsedWeek, Meta: "Resets in 5d"},
					},
				},
			},
		},
	}

	quotapool.Rail(c, &m.Rail, pools, quotapool.RailOptions{
		Variant:     m.Variant,
		HidePercent: m.HidePercent,
		AlignBottom: true,
		OpenOnHover: m.OpenOnHover,
		DisplayMode: m.DisplayMode,
		OnDisplayModeChange: func(next quotapool.DisplayMode) {
			m.DisplayMode = next
		},
		OnRefresh: func(p quotapool.Pool) {
			m.RefreshingID = p.ID
			if m.FetchQuota != nil {
				// Host runs telemetry fetch off the UI thread and invokes done
				// on the UI thread (whether fetch succeeds or fails) so
				// Refreshing clears and returns to zero idle frames.
				m.FetchQuota(p.ID, func() {
					if m.RefreshingID == p.ID {
						m.RefreshingID = ""
					}
				})
			} else {
				m.RefreshingID = ""
			}
		},
	})
}
```

## Ownership and lifecycle

- Provide unique, stable `ID`s for every `Pool`, `Group`, and `Window` so
  programmatic selection (`RailState.Open`) and native animations stay bound
  across reorders; empty or duplicate IDs degrade safely to distinct internal
  keys without colliding or panicking.
- `Rail` calls `.Width(width).FillHeight().MinHeight(0).Shrink(0)` on its root
  element. When placed inside a vertical flex `ui.Column` alongside upper or
  lower siblings (such as navigation buttons), chain `.Grow(1).MinHeight(0)` on
  the returned `Rail` element (or place it inside a fixed-height container) so
  it occupies only remaining vertical space, scrolls on overflow, and lets
  `AlignBottom` anchor without pushing siblings off screen.
- Retain one `quotapool.RailState` per mounted rail/window and call
  `state.Close()` when disposing the window or hidden host to reset open popover
  state. Passing a `nil` `*quotapool.RailState` to `quotapool.Rail` falls back
  to element-local state so quick previews still function without panicking.
- Setting `IndicatorOptions.Disabled` (or `Pool.Disabled`) marks the indicator
  disabled (including non-interactive roots), suppresses clicks and hover/level
  animations, and renders disabled tokens.
  state and clear transient hover/grace timers cleanly (calling `Close()` is
  idempotent, and the state can be reused when shown again). `Rail` binds
  `state` to the mounted element and automatically closes the popover when the
  rail unmounts, switches state instances, becomes disabled (including disabled
  ancestors or disabled open pools), hides, or scrolls the anchor out of view.
- Click a pool to open its details. Once open, hover over or click another
  pool to switch immediately. With `OpenOnHover`, a 160 ms pause can also
  open the first card.
- The card stays open over the rail or card, and while the card holds keyboard
  focus. On hover-capable devices, leaving both gives the pointer 150 ms to
  cross the gap before a 110 ms fade-out. Click the selected pool again, use
  the close button, click outside, or press Escape to dismiss immediately.
  Keyboard activation moves focus into the card, where Tab reaches its
  actions. Escape returns focus to the current pool.
- `RailState.Open` opens a card programmatically and keeps it open until
  dismissal or an interactive switch. The `pinned` value in `OnOpenChange`
  identifies a selected card with a close button. Click-selected cards also
  participate in delayed pointer dismissal.
- When `AlignBottom` is true, pools anchor flush to the lower edge of the rail
  and stack upward, starting scrolled to the bottom when overflowing and
  continuing to follow the bottom across resizes/insertions until the user
  scrolls up. Detail cards track the active pool's vertical position in the rail
  and clamp to the available viewport bounds.
- `RailOptions.OnRefresh` fires on the first interactive open, on a click
  switch, and on activation of the card's refresh button. After a hover switch,
  the new card has to stay open for 140 ms before the automatic request.
  Switching away, closing the card, or refreshing it manually clears that
  pending request. Use `RailState.Open` for programmatic presentation without a
  refresh. Clear `Pool.Refreshing` on the UI thread when the fetch succeeds or
  fails so the card returns to idle.
- The rail imposes no item limit. Overflowing lists scroll smoothly without
  visible scrollbars, using gradient edge masks and hover nudge chevrons.
- Liquid ripples, hover springs, and compact detail bars honor both OS reduced
  motion and per-component `ReduceMotion` options, scheduling zero idle frames
  at rest.

[Implementation](../../ui/quotapool)
