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
	probe       *motionHost
	ic          *inspectionController
	active      ui.Reader[int]
	tokens      ui.Reader[*theme.Tokens]
	unavailable func() bool
	instant     ui.Reader[bool]
}

func (v usageLegendView) mount(layout legendLayout, read func() legendRows) {
	rows := ui.NewMemoFunc(func() *legendRows { v := read(); return &v }, nil)

	var group ui.Element
	if layout == quantityLegend {
		group = ui.Row().Style(s.Wrap(true), s.Gap(theme.SpaceMicro))
	} else {
		group = ui.Column().Style(s.Gap(2))
	}
	group.Style(s.Width(s.Fill), s.MinWidth(0)).FocusGroup(ui.Horizontal | ui.Vertical).OnKey(v.ic.escape(v.unavailable))
	group.Children(func() {
		forMeterRows(func() []string { return rows.Get().keys }, func(k string) {
			entry := readers.Memo(func() legendEntry { return rows.Get().byKey[k] })
			v.row(layout, entry)
		})
	})
}

func (v usageLegendView) row(layout legendLayout, entry ui.Reader[legendEntry]) {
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

	var fade *rowFade
	if interactive {
		alive := true
		ui.OnCleanup(func() {
			alive = false
			v.ic.SetHovered(key, false)
			v.ic.SetFocused(key, false)
		})
		row.Style(s.Cursor(s.CursorPointer))
		v.ic.bindToggle(row, &alive, key, func() metercore.ItemKey { return entry.Get().key },
			func(k metercore.ItemKey) bool { e := entry.Peek(); return e.key == k && e.index >= 0 }, v.unavailable)
		fade = watchRowFade(v.probe, &alive, func() rowHighlight {
			return trackHighlight(entry.Get().index, v.active.Get(), v.instant.Get() || v.unavailable())
		})
		if layout != panelLegend {
			row.Style(ui.LiveOpacity(fade.rowOpacity))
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
				mark.Style(ui.LiveOpacity(fade.markOpacity))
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
	mark := ui.Box().Style(s.Width(7), s.Height(7), s.NoShrink(true), paintutil.MicroRadius(tokens))
	if key.Kind != metercore.ItemReserve {
		return mark.Style(s.Background(color))
	}
	mark.Draw(func(p *ui.Painter, r ui.Rect) {
		tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
		usageReservePaint(p, r, paintutil.PainterColor(p, tok, readers.UntrackValue(color)), paintutil.PainterColor(p, tok, tok.Surface.Subtle), 2)
	})
	readers.WatchSnapshot(func() [2]any { return [2]any{color(), tokens.Get()} }, func(_, _ [2]any) {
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

func watchRowFade(probe *motionHost, alive *bool, read func() rowHighlight) *rowFade {
	f := &rowFade{
		transition: ui.NewSignal(rowTransition{}).OwnedWrite(),
		progress:   ui.NewAnimated(1, ui.Animation{Duration: usageHoverDuration}),
	}
	ui.OnCleanup(f.progress.Stop)
	watcher := newSyncDisableWatcher(probe, alive, func() bool {
		return !ui.Untrack(f.progress.Settled)
	}, func() {
		f.transition.Set(rowTransition{})
		paintutil.Snap(f.progress, 1)
	})
	first := true
	readers.WatchSnapshot(read, func(h, _ rowHighlight) {
		if !*alive {
			return
		}
		var target rowOpacity
		if h.dim {
			target.dim = 1
		}
		if h.active {
			target.background = 1
		}
		if first || h.instant {
			first = false
			f.transition.Set(rowTransition{from: target, to: target})
			paintutil.Snap(f.progress, 1)
			watcher.Stop()
		} else if target != f.transition.Peek().to {
			from := readers.UntrackValue(f.current)
			f.transition.Set(rowTransition{from: from, to: target})
			paintutil.Snap(f.progress, 0)
			f.progress.Set(1)
			watcher.Start()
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
		s.Position(s.Absolute), s.Insets(0),
		s.Dynamic(func() s.Attr {
			t := tokens.Get()
			return s.Of(s.Radius(t.Radius.Control), s.Background(t.Surface.Hover))
		}),
		ui.LiveOpacity(func() float32 { return f.current().background }),
	).AccessHidden(true)
}
