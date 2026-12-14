package meter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type legendEntry struct {
	key           metercore.ItemKey
	index         int
	label         string
	value         metercore.Amount
	unit, percent string
	color         s.Color
}

type legendRows struct {
	keys  []string
	byKey map[string]legendEntry
}

func newLegendRows(n int) legendRows {
	return legendRows{keys: make([]string, 0, n), byKey: make(map[string]legendEntry, n)}
}

func (rows *legendRows) add(e legendEntry, colors []s.Color, i int) {
	if i < len(colors) {
		e.color = colors[i]
	}
	k := itemKeyString(e.key)
	// Only a change of role needs a new element. Reordering and edits keep
	// the native focus and bindings of the original item.
	if e.index < 0 {
		k = "static-" + k
	}
	rows.keys = append(rows.keys, k)
	rows.byKey[k] = e
}

func contextLegendRows(source []metercore.ContextUsageRow, colors []s.Color, categoriesOnly bool) legendRows {
	rows := newLegendRows(len(source))
	for i, r := range source {
		if categoriesOnly && (r.Key.Kind == metercore.ItemFree || r.Key.Kind == metercore.ItemReserve) {
			continue
		}
		rows.add(legendEntry{key: r.Key, index: r.TrackIndex, label: r.Label, value: r.Value, percent: r.Percent}, colors, i)
	}
	return rows
}

type legendLayout uint8

const (
	panelLegend legendLayout = iota
	windowLegend
	quantityLegend
)

type usageLegendView struct {
	ic          *inspectionController
	active      ui.Reader[int]
	tokens      ui.Reader[*theme.Tokens]
	avail       hostAvailability
	instant     ui.Reader[bool] // optional override (e.g. category disclosure in-view)
	unavailable func() bool     // optional override for input checks
}

func (v usageLegendView) instantReader() ui.Reader[bool] {
	if v.instant != nil {
		return v.instant
	}
	return v.avail.instant
}

func (v usageLegendView) unavailFn() func() bool {
	if v.unavailable != nil {
		return v.unavailable
	}
	return v.avail.inputUnavailable
}

func (v usageLegendView) mount(layout legendLayout, read func() legendRows) {
	rows := ui.NewMemoFunc(func() *legendRows { r := read(); return &r }, nil)

	var group ui.Element
	if layout == quantityLegend {
		group = ui.Row().Style(s.Wrap(true), s.Gap(theme.SpaceMicro))
	} else {
		group = ui.Column().Style(s.Gap(2))
	}
	group.Style(s.Width(s.Fill), s.MinWidth(0)).FocusGroup(ui.Horizontal | ui.Vertical).OnKey(v.ic.escape(v.unavailFn()))
	group.Children(func() {
		forMeterRows(func() []string { return rows.Get().keys }, func(k string) {
			entry := ui.NewMemoFunc(func() *legendEntry {
				e := rows.Get().byKey[k]
				return &e
			}, func(a, b *legendEntry) bool { return *a == *b })
			v.row(layout, entry)
		})
	})
}

func (v usageLegendView) row(layout legendLayout, entry ui.Reader[*legendEntry]) {
	initial := entry.Peek()
	key := initial.key
	interactive := initial.index >= 0
	var row ui.Element
	if layout == quantityLegend {
		row = ui.Column().Style(s.Align(s.Stretch), s.Justify(s.Start), s.Basis(100), s.Grow(1), s.Shrink(1))
	} else {
		row = ui.Row().Style(s.Width(s.Fill))
	}
	row.Style(s.MinWidth(0), s.Padding(0), paintutil.ControlRadius(v.tokens))
	if interactive || layout == windowLegend {
		row.Label(func() string {
			e := entry.Get()
			if layout == quantityLegend {
				return e.label + ", " + metercore.FormatUsageQuantity(e.value.Amount, e.unit)
			}
			return e.label + ", " + metercore.FormatContextUsageAmount(e.value) + ", " + e.percent
		})
	}

	instReader := v.instantReader()
	unavail := v.unavailFn()
	var fade *rowFade
	if interactive {
		alive := true
		ui.OnCleanup(func() {
			alive = false
			v.ic.SetHovered(key, false)
			v.ic.SetFocused(key, false)
		})
		row.Style(s.Cursor(s.CursorPointer))
		v.ic.bindToggle(row, &alive, key, func() bool {
			e := entry.Peek()
			return e.key == key && e.index >= 0
		}, unavail)
		fade = watchRowFade(&alive, v.avail.syncDis, func() rowHighlight {
			return trackHighlight(entry.Get().index, v.active.Get(), instReader.Get() || v.avail.unavailable())
		})
		if layout != panelLegend {
			row.Style(ui.LiveOpacity(func() float32 { return fade.rowOpacity() }))
		}
	}

	row.Children(func() {
		if fade != nil {
			fade.background(v.tokens)
		}
		if layout == quantityLegend {
			ui.Column().Style(s.Width(s.Fill), s.Padding(6, 8), s.Gap(theme.SpaceMicro), s.MinWidth(0), s.ZIndex(1)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceInline)).Children(func() {
					legendMark(key, func() s.Color { return entry.Get().color }, v.tokens)
					ui.Text(func() string { return entry.Get().label }).Style(s.MinWidth(0), s.Grow(1), s.SingleLine(true), paintutil.Caption(v.tokens))
				})
				ui.Text(func() string {
					e := entry.Get()
					return metercore.FormatUsageQuantity(e.value.Amount, e.unit)
				}).Style(s.MinWidth(0), s.FontFeatures("tnum"), s.FontWeight(s.Medium), paintutil.BodySize(v.tokens))
			})
			return
		}
		height := float32(22)
		if layout == windowLegend {
			height = 27
		}
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(height), s.Gap(theme.SpaceInline), s.Align(s.Center), s.ZIndex(1)).Children(func() {
			mark := legendMark(key, func() s.Color { return entry.Get().color }, v.tokens)
			if layout == panelLegend && fade != nil {
				mark.Style(ui.LiveOpacity(func() float32 { return fade.markOpacity() }))
			}
			ui.Text(func() string { return entry.Get().label }).Style(s.Grow(1), s.MinWidth(0), paintutil.Caption(v.tokens))
			ui.Text(func() string { return metercore.FormatContextUsageAmount(entry.Get().value) }).Style(
				s.Width(64), s.MinWidth(0), s.NoShrink(true), s.FontFeatures("tnum"), s.TextAlign(s.End), paintutil.Caption(v.tokens),
			)
			ui.Text(func() string { return entry.Get().percent }).Style(
				s.Width(50), s.MinWidth(0), s.NoShrink(true), s.FontFeatures("tnum"), s.TextAlign(s.End), paintutil.CaptionSize(v.tokens),
			)
		})
	})
}

func legendMark(key metercore.ItemKey, color func() s.Color, tokens ui.Reader[*theme.Tokens]) ui.Element {
	if key.Kind != metercore.ItemReserve {
		return paintutil.LegendMark(tokens, 7, 7, color)
	}
	mark := paintutil.LegendMark(tokens, 7, 7, nil)
	mark.Draw(func(p *ui.Painter, r ui.Rect) {
		tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
		usageReservePaint(p, r, paintutil.PainterColor(p, tok, readers.UntrackValue(color)), paintutil.PainterColor(p, tok, tok.Surface.Subtle), 2)
	})
	var (
		init      bool
		lastCol   s.Color
		lastStamp uint64
		rev       uint64
	)
	readers.WatchUint64(func() uint64 {
		col := color()
		stamp := paintutil.TokenStamp(tokens.Get())
		if !init || col != lastCol || stamp != lastStamp {
			lastCol, lastStamp = col, stamp
			rev++
		}
		return rev
	}, func(_, _ uint64) {
		if !init {
			init = true
			return
		}
		if mark.Valid() {
			mark.Repaint()
		}
	})
	return mark
}

type rowHighlight struct {
	dim, active, instant bool
}

func trackHighlight(index, active int, instant bool) rowHighlight {
	return rowHighlight{dim: index >= 0 && active >= 0 && active != index, active: index >= 0 && active == index, instant: instant}
}

type rowOpacity struct {
	dim, background float32
}

type rowTransition struct {
	from, to rowOpacity
}

// Both opacities run on the same clock. Keep independent endpoints so a
// direct move between two rows can dim one while its background fades out.
type rowFade struct {
	transition *ui.Signal[rowTransition]
	progress   *ui.Animated
}

func watchRowFade(alive *bool, syncDis func() bool, read func() rowHighlight) *rowFade {
	f := &rowFade{
		transition: ui.NewSignal(rowTransition{}).OwnedWrite(),
		progress:   ui.NewAnimated(1, ui.Animation{Duration: usageHoverDuration}),
	}
	ui.OnCleanup(f.progress.Stop)
	first := true
	readers.WatchUint64(func() uint64 {
		h := read()
		var bits uint64
		if h.dim {
			bits |= 1 << 0
		}
		if h.active {
			bits |= 1 << 1
		}
		if h.instant {
			bits |= 1 << 2
		}
		return bits
	}, func(bits, _ uint64) {
		if !*alive {
			return
		}
		var target rowOpacity
		if bits&(1<<0) != 0 {
			target.dim = 1
		}
		if bits&(1<<1) != 0 {
			target.background = 1
		}
		instant := bits&(1<<2) != 0 || (syncDis != nil && syncDis())
		if first || instant {
			first = false
			f.transition.Set(rowTransition{from: target, to: target})
			paintutil.Snap(f.progress, 1)
		} else if target != f.transition.Peek().to {
			from := ui.Untrack(func() rowOpacity { return f.current() })
			f.transition.Set(rowTransition{from: from, to: target})
			paintutil.Snap(f.progress, 0)
			f.progress.Set(1)
		}
	})
	return f
}

func (f *rowFade) current() rowOpacity {
	t, p := f.transition.Get(), f.progress.Get()
	return rowOpacity{
		dim:        t.from.dim*(1-p) + t.to.dim*p,
		background: t.from.background*(1-p) + t.to.background*p,
	}
}

func (f *rowFade) rowOpacity() float32  { return 1 - .72*f.current().dim }
func (f *rowFade) markOpacity() float32 { return 1 - .45*f.current().dim }

func (f *rowFade) background(tokens ui.Reader[*theme.Tokens]) {
	ui.Box().Style(
		s.Position(s.Absolute),
		s.Insets(0),
		paintutil.ControlRadius(tokens),
		s.Background(func() s.Color { return tokens.Get().Surface.Hover }),
		ui.LiveOpacity(func() float32 { return f.current().background }),
	).AccessHidden(true)
}
