# Service status bar

`statusbar.Bar` renders an ordered sequence of discrete service status intervals
with rounded vertical bars, gap-snapping pointer and keyboard period inspection,
an anchored floating tooltip, optional start/end labels, and a coordinated
bidirectional [status legend](#standalone-legend-and-counts). The Gallery form
is `StatusBar-01` (Service Status Bar, slug `status-bar`, page `806`) under
**Feedback & Status → Status Bar**.

## Usage

```go
package statusbarexample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/statusbar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type Model struct {
	Segments   *ui.Signal[[]statusbar.Segment]
	Inspection statusbar.Inspection
	Appearance *ui.Signal[*theme.Appearance]
}

func NewModel(segments []statusbar.Segment, appearance *theme.Appearance) *Model {
	return &Model{
		Segments:   ui.NewSignalFunc(segments, nil),
		Appearance: ui.NewSignal(appearance),
	}
}

func (m *Model) View() {
	theme.AdoptAppearance(m.Appearance)
	statusbar.Bar(m.Segments, statusbar.Options{
		Label:      prop.Str("API Gateway"),
		StartLabel: prop.Str("24h ago"),
		EndLabel:   prop.Str("Now"),
		ShowLegend: true,
		ShowCounts: true,
		Inspection: &m.Inspection,
	})
}
```

Mount `m.View` once per window. On the UI thread, call `m.Segments.Set(next)`
with each new snapshot. `statusbar.Bar` accepts any `ui.ListValue[statusbar.Segment]`
(static slice, getter, signal, memo, or async) to drive both the strip and its
built-in counts. Pass a `func() []statusbar.Status` getter to `Statuses` for a
changing dictionary. To change the theme, call `m.Appearance.Set(nextAppearance)`.

## Standalone legend and counts

Share one `*statusbar.Inspection` across a standalone `statusbar.Legend` and
one or more `statusbar.Bar` strips. This helper takes `&m.Inspection` and
`m.Segments` from the model above. Import `s "github.com/egoist/mygo/style"`
alongside the example imports. `Counts` derives the legend counts from
the same signal that feeds the strip.

```go
func sharedLegendView(insp *statusbar.Inspection, segments *ui.Signal[[]statusbar.Segment]) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceTight)).Children(func() {
		statusbar.Legend(statusbar.DefaultStatuses(), statusbar.LegendOptions{
			Counts: func() map[statusbar.StatusID]int {
				return statusbar.CountSegments(segments.Get(), nil)
			},
			ShowCounts: true,
			HideZero:   true,
			Inspection: insp,
		})
		statusbar.Bar(segments, statusbar.Options{
			Label:      prop.Str("Worker Pool"),
			Inspection: insp,
		})
	})
}
```

## Built-in and custom statuses

When `Statuses` is omitted, `statusbar.Bar` and `statusbar.Legend` use
`statusbar.DefaultStatuses()`, providing five localized categories mapped to
`ui/theme` semantic `Status` marks across Moon Light, Moon Dark, OLED Pure
Black, and High Contrast:

| Constant | Tone | Severity | Meaning |
| --- | --- | --- | --- |
| `Operational` | `ToneSuccess` | `0` | Normal service operation |
| `Unknown` | `ToneNeutral` | `10` | Missing telemetry or unrecognized status |
| `Maintenance` | `ToneInfo` | `20` | Planned maintenance window |
| `Degraded` | `ToneWarning` | `30` | Elevated latency or partial degradation |
| `Outage` | `ToneDanger` | `40` | Service interruption |

`statusbar.ResolveTone(tok, st)` resolves a set `Status.Color` against
`*theme.Tokens` (`tok.Native`, falling back to the active theme or default Light
tokens when `tok` is `nil`) before checking its alpha. A non-transparent result takes
precedence and passes through `tok.ToneFromSeed` for contrast-checked tokens.
For an unset or transparent color, `Tone` selects `tok.Status.*`. The zero
value `ToneNeutral` maps to `tok.Status.Neutral`. If a custom `Statuses` slice
omits `Unknown`, unrecognized segment status IDs still fall back to a
neutral `Unknown` entry (and `CountSegments` counts them under
`Unknown`) without inserting `Unknown` into the legend.

## Inspection, options, and live updates

- **Segment silhouettes, `Height`, and `Compact`**: `StyleStrip` (default)
  renders slim vertical strips (`20` DIP standard / `16` DIP compact) with slim
  vertical swatches in `Legend`. `StyleBlock` renders shorter blocks
  (`13` DIP standard / `10` DIP compact). Setting a finite positive `Height`
  overrides the default visual height and clamps to `[8, 64]` DIP; `Compact`
  also tightens the minimum hit height (`22` vs `26` DIP) and vertical stack
  spacing.
- **Accessible labels and empty segments.** `Options.Label` names the group
  and supplies each segment’s accessible description. The floating period tooltip
  inherits the active appearance. Passing an empty `Segments` slice renders a localized empty-state
  placeholder inset row (and still renders the legend if `ShowLegend: true`,
  with no counts).
- **Optional counts and inspection.** `LegendOptions.Counts` is a
  `func() map[StatusID]int` getter; a nil getter or nil map leaves
  all statuses visible without count badges, regardless of `ShowCounts` or
  `HideZero`. A nil `Inspection` gives `Legend` or `Bar` local hover, focus
  and pin state. Share the same inspection pointer to link controls.
- **`Inspection` methods**: All four methods are nil-safe. `Pinned()` and
  `ActiveStatus()` track changes in a binding. `ActiveStatus()`
  returns the currently spotlighted status ID in priority order, first
  legend hover, then active legend focus (unless suppressed by `Escape`),
  then the pin. With none active it returns `""`. `Pinned()` returns the
  pinned status ID (or `""`). `SetPinned(id)` pins `id`. Both `SetPinned("")`
  and `Clear()` clear the pin without disturbing live hover or focus.
- **Gap-snapping hover and keyboard focus**: Narrow gaps between segments snap
  to the nearest interval so horizontal sweeps do not flicker, and at most one
  bar tooltip displays at a time across a window. Pointer clicks on the
  read-only plot never show a focus ring or pin a tooltip. Keyboard `Tab` focus
  steps through intervals with `Left` / `Right` / `Home` / `End`, and `Escape`
  dismisses the tooltip while keeping focus.
- **Bidirectional legend coordination**: Share one `*statusbar.Inspection`
  between `statusbar.Legend` and one or more `statusbar.Bar` strips. Hovering or
  focusing a legend item spotlights matching bars and softens others; clicking
  pins that spotlight until clicked again, cleared with `Escape`, or reconciled
  away if the pinned status is removed from the legend's `Statuses` dictionary.
  Hovering or focusing a bar softly illuminates its status in the legend,
  yielding whenever a legend hover, active legend focus, or pin is active.
  `Escape` handling is scoped to the focused control (`Bar` plot or `Legend`
  root) and dismisses one layer at a time (on a focused `Bar`, the first
  `Escape` clears active segment inspection/tooltip while a subsequent `Escape`
  clears the legend pin).
- **Segment fields and in-place color updates**: Each `Segment` carries `ID`
  (stable unique key for live updates and tooltip tracking—color transitions
  match by `(ID, occurrence index)`, while tooltip leave-grace requires the
  same slot index and key, and for empty or duplicate IDs additionally requires
  the full `Segment` value at that slot to remain identical), `Label`
  (tooltip header; empty falls back to a localized 1-based label), `Status`,
  and optional `Description` (appended in full to the accessible label, while
  the visual floating tooltip clamps display to 3 lines). Idle settled bars
  schedule zero animation frames. Hidden, inactive, or disabled views suppress
  motion and floating tooltips immediately, while `theme.WithReducedMotion` (or
  system reduced motion) disables transition animations and keeps period tooltips inspectable.

[Implementation](../../ui/statusbar)
