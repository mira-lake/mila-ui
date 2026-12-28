# Subscription Quota Pools

`github.com/mira-lake/mila-ui/x/quotapool` provides compact subscription quota
pool indicators, a scrollable 52-DIP navigation rail, and anchored multi-window
detail cards backed by `ui/meter` compact capacity bars. Packages under `x/*`
are experimental, are not covered by the stable `ui/*` v1 compatibility
commitment, and may change as domain patterns evolve.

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
   and secondary buckets (such as a separate build quota) live in the
   anchored `DetailCard`. Above the 6-DIP compact capacity bar, the window shows
   `Label` followed by any `Detail` and `Meta` notes, and a right-aligned tabular
   reading preceded by an optional `ValueLabel`. The bar can show an elapsed-time
   tick. Its accessible reading includes the active scale, complement percentage
   and elapsed cycle when available. The hover tooltip also includes the notes.
   - Identify the rail readings in the host data. For example, use
     `Group.Title` for the model family and `Window.Detail` for “Rail · 85% left”
     on its five-hour window and “Outer ring” on its weekly window. The same
     five-hour row shows 15% in used mode. Only mark another family's row when
     it supplies its own indicator. The card does not infer the mapping from
     row order or matching percentages.
   - Set `Window.ResetsAt` to the absolute reset time from the observation.
     While visible, the card updates its shared countdown column at display
     boundaries. Hover, focus or press a time to see the local date and time.
     A dash indicates a missing or expired reset. Inspect it to see whether the
     host omitted the time or to read the original timestamp. Expiration leaves
     quota unchanged. If all times are zero the column disappears.
     Pass the update caption once in `Pool.Updated`.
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
     Store the mode received by the callback in host state and pass a getter
     back through `DisplayMode` (`func() quotapool.DisplayMode`).

## Two visual variants

- **`VariantSubmergedLogo`** (default, `QuotaPool-02`): keeps an unbroken
  360-degree outer ring and centers the vector provider mark, splitting the
  mark into wet and dry tones along the live liquid wave contour. Optional
  2-character badges (such as `EU` or `US`) sit in the lower-right corner to
  distinguish split buckets or multiple accounts from the same provider.
- **`VariantCornerBadge`** (`QuotaPool-01`): carves an explicit arc gap out of
  the upper-right outer ring for the provider badge so the secondary arc stays
  completely visible from `0%` to `100%`. By default the center shows the
  primary remaining percentage; set `HidePercent: true` on `IndicatorOptions` or
  `RailOptions` to hide the center numeral for a calmer, purely visual basin.
  `IndicatorOptions.Selected` (`prop.Bool`) controls the active selected visual
  state of a standalone indicator, while `DetailCardOptions.ShowClose` (`bool`)
  and `DetailCardOptions.OnClose` (`func()`) show and handle a header close
  button on `DetailCard`.

## Semantic health palette

Healthy reserves use a neutral tint that follows the host theme (warm silver
on dark or black, soft slate on light). Supply a non-transparent `Color` or
`SecondaryColor` to override the healthy tint. The basin, ring and each detail
window evaluate their remaining percentages independently. At or below
`DefaultWarnAt` (25%) they turn amber, and at or below `DefaultDangerAt`
(10%) they turn coral red.

Set `WarnAt` and `DangerAt` in `(0, 100]` to override the defaults. A window
inherits each nonpositive or nonfinite threshold from its pool. Invalid
pool thresholds and values above 100 use the defaults. `DangerAt` is capped
at `WarnAt`. Known `0%` retains an alert meniscus and rim. An unknown reading
(`PrimaryUnknown: true` or a nonfinite value) draws a dashed neutral outline.

## Consumer example

```go
package example

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/x/quotapool"
)

type QuotaBarModel struct {
	Rail        quotapool.RailState
	Pool        *ui.Signal[quotapool.Pool]
	Variant     *ui.Signal[quotapool.Variant]
	HidePercent *ui.Signal[bool]
	OpenOnHover *ui.Signal[bool]
	DisplayMode *ui.Signal[quotapool.DisplayMode]
	FetchQuota  func(poolID string, done func())
}

func NewQuotaBarModel(observed time.Time) *QuotaBarModel {
	elapsedShort := 84.0
	elapsedWeek := 29.0
	pool := quotapool.Pool{
		ID:           "build",
		Label:        "Cloud builds",
		Account:      "Plus",
		Icon:         icons.Cloud(),
		Primary:      8,
		HasSecondary: true,
		Secondary:    39,
		Groups: []quotapool.Group{
			{
				ID: "build-windows",
				Windows: []quotapool.Window{
					{ID: "5h", Label: "5-hour window", Remaining: 8, Elapsed: &elapsedShort, ResetsAt: observed.Add(48 * time.Minute)},
					{ID: "7d", Label: "Weekly quota", Remaining: 39, Elapsed: &elapsedWeek, ResetsAt: observed.Add(5 * 24 * time.Hour)},
				},
			},
		},
	}
	return &QuotaBarModel{
		Pool:        ui.NewSignalFunc(pool, nil),
		Variant:     ui.NewSignal(quotapool.VariantSubmergedLogo),
		HidePercent: ui.NewSignal(false),
		OpenOnHover: ui.NewSignal(false),
		DisplayMode: ui.NewSignal(quotapool.DisplayUsed),
	}
}

func RenderQuotaRail(m *QuotaBarModel) {
	refreshingID := ui.NewSignal("")
	var generation uint64
	ui.OnCleanup(func() { generation++ })
	pools := func() []quotapool.Pool {
		pool := m.Pool.Get()
		pool.Refreshing = refreshingID.Get() == pool.ID
		return []quotapool.Pool{pool}
	}
	type railCfg struct {
		variant     quotapool.Variant
		hidePercent bool
		openOnHover bool
	}
	ui.DynamicOn(func() railCfg {
		return railCfg{
			variant:     m.Variant.Get(),
			hidePercent: m.HidePercent.Get(),
			openOnHover: m.OpenOnHover.Get(),
		}
	}, func(cfg railCfg) {
		opts := quotapool.RailOptions{
			Variant:             cfg.variant,
			HidePercent:         cfg.hidePercent,
			AlignBottom:         true,
			OpenOnHover:         cfg.openOnHover,
			DisplayMode:         m.DisplayMode.Get,
			OnDisplayModeChange: m.DisplayMode.Set,
		}
		if fetch := m.FetchQuota; fetch != nil {
			opts.OnRefresh = func(p quotapool.Pool) {
				generation++
				request := generation
				refreshingID.Set(p.ID)
				fetch(p.ID, func() {
					if request == generation {
						refreshingID.Set("")
					}
				})
			}
		}
		quotapool.Rail(&m.Rail, pools, opts)
	})
}
```

Create the model with `NewQuotaBarModel(observed)` and set its optional `FetchQuota`
before mounting the rail. Run the fetch off the UI thread. On the UI thread,
publish a fresh snapshot with `m.Pool.Set(next)` only if the response still
belongs to the current request, and call `done` on both success and failure.
The generation check prevents a late completion from clearing a newer
refresh or writing to an unmounted rail.

## Ownership and lifecycle

- Provide unique, stable `ID`s for every `Pool`, `Group`, and `Window` so
  programmatic selection (`RailState.Open`) and native animations stay bound
  across reorders; empty or duplicate IDs degrade safely to distinct internal
  keys without colliding or panicking.
- `Rail` accepts a slice, signal, memo, async value, or function returning the
  pool slice (`ui.ListValue[quotapool.Pool]`), while `Indicator` and
  `DetailCard` accept `func() quotapool.Pool`. Use a live getter for telemetry and pass
  `DisplayMode` (`func() quotapool.DisplayMode`) for live mode changes; wrap
  in `ui.DynamicOn` to reconfigure structural options such as `Variant`,
  `HidePercent`, or `OpenOnHover`. For custom footers, `RenderCardFooter` on a
  rail and `RenderFooter` on a detail card receive a `ui.Reader[quotapool.Pool]`.
  Bind labels to `pool.Get()` inside a function and use `pool.Peek()` in
  handlers. The footer stays mounted across updates to the same pool ID
  with the same builder. The reader returns a zero pool after unmount.
- A vertical rail fills its parent's height at the configured width.
  Import `s "github.com/egoist/mygo/style"` for layout attributes. In a
  `ui.Column` with other controls, put the rail in a column styled
  with `.Style(s.Height(0), s.Grow(1), s.MinHeight(0))` so it scrolls
  within the remaining space. A horizontal rail fills the available width
  and uses `Width` as its height. Bound the parent along the scroll axis.
- Retain one `quotapool.RailState` per rail and window. A nil state uses
  local selection and scrolling. Wrap `quotapool.Rail` in `ui.DynamicOn` to
  switch between retained state owners. Read `OpenID()` and `Pinned()` in
  bindings. Use `Dismiss()` to
  hide the card without a callback or `Reset()` to also stop transient
  motion, scroll momentum, and timers. Call `Reset()` when hiding or clearing a host.
  The viewport survives remounts. Keep the state at a stable address.
- The rail closes the card when the rail unmounts, changes state owners,
  becomes disabled, hides, or scrolls the anchor out of view. Disabling an
  ancestor or the selected pool also dismisses it.
- Chain native `.Disabled(...)` on the returned element or an ancestor (or set
  `Pool.Disabled` on an individual pool) to disable an indicator, suppress
  clicks and hover/level animations, and render disabled tokens.
- Click a pool to open its details. Once open, hover over or click another
  pool to switch immediately. With `OpenOnHover`, hovering can also
  open the first card after a theme-dependent delay (160 ms by default).
- The card stays open over the rail or card, and while the card holds keyboard
  focus. On hover-capable devices, leaving both gives the pointer 150 ms to
  cross the gap before a 110 ms fade-out. Click the selected pool again, use
  the close button, click outside, or press Escape to dismiss immediately.
  Keyboard activation moves focus into the card, where Tab reaches its
  actions. Escape returns focus to the current pool.
- `RailState.Open` opens a card programmatically and keeps it open until
  dismissal or an interactive switch. Use `SetOpen(id, false)` for an
  unpinned preview with `OpenOnHover`. The `pinned` value in `OnOpenChange`
  identifies a selected card with a close button. Click-selected cards also
  participate in delayed pointer dismissal.
- When `AlignBottom` is true, pools anchor flush to the lower edge of the rail
  and stack upward, starting scrolled to the bottom when overflowing and
  continuing to follow the bottom across resizes/insertions until the user
  scrolls up. Detail cards track the active pool's vertical position in the rail
  and clamp to the available viewport bounds. For a horizontal rail,
  `AlignBottom` aligns pools to the logical end.
- `RailOptions.OnRefresh` fires on the first interactive open, on a click
  switch, and on activation of the card's refresh button. After a hover switch,
  the new card has to stay open for 140 ms before the automatic request.
  Switching away, closing the card, or refreshing it manually clears that
  pending request. Use `RailState.Open` for programmatic presentation without a
  refresh. Clear `Pool.Refreshing` on the UI thread when the fetch succeeds or
  fails so the card returns to idle.
- The rail imposes no item limit. Overflowing lists scroll smoothly without
  visible scrollbars, using gradient edge masks and hover nudge chevrons.
- Liquid ripples, hover springs, and compact detail bars honor OS reduced
  motion, window `motion.Adopt`, and scoped `theme.WithReducedMotion`,
  scheduling zero idle frames at rest.

[Implementation](../../x/quotapool)
