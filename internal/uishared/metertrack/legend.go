package metertrack

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type LegendEntry struct {
	Key           metercore.ItemKey
	Index         int
	Label         string
	Value         metercore.Amount
	Unit, Percent string
	color         s.Color
}

type LegendRows struct {
	keys  []string
	byKey map[string]LegendEntry
}

func NewLegendRows(n int) LegendRows {
	return LegendRows{keys: make([]string, 0, n), byKey: make(map[string]LegendEntry, n)}
}

func (rows *LegendRows) Add(e LegendEntry, colors []s.Color, i int) {
	if i < len(colors) {
		e.color = colors[i]
	}
	k := ItemKeyString(e.Key)
	// Only a change of role needs a new element. Reordering and edits keep
	// the native focus and bindings of the original item.
	if e.Index < 0 {
		k = "static-" + k
	}
	rows.keys = append(rows.keys, k)
	rows.byKey[k] = e
}

// LegendLayout selects the arrangement of rows in a legend.
type LegendLayout uint8

const (
	PanelLegend LegendLayout = iota
	WindowLegend
	QuantityLegend
)

type LegendView struct {
	Inspection   *InspectionController
	Active       ui.Reader[int]
	Tokens       ui.Reader[*theme.Tokens]
	Availability HostAvailability
	Instant      ui.Reader[bool] // optional override (e.g. category disclosure in-view)
}

func (v LegendView) instantReader() ui.Reader[bool] {
	if v.Instant != nil {
		return v.Instant
	}
	return v.Availability.Instant
}

func (v LegendView) Mount(layout LegendLayout, read func() LegendRows) {
	rows := readers.MemoFunc(func() *LegendRows { r := read(); return &r }, nil)

	var group ui.Element
	if layout == QuantityLegend {
		group = ui.Row().Style(s.Wrap(true), s.Gap(theme.SpaceMicro))
	} else {
		group = ui.Column().Style(s.Gap(2))
	}
	group.Style(s.Width(s.Fill), s.MinWidth(0)).FocusGroup(ui.Horizontal | ui.Vertical).OnKey(v.Inspection.Escape(v.Availability.InputUnavailable))
	group.Children(func() {
		ForRows(func() []string { return rows.Get().keys }, func(k string) {
			entry := readers.MemoFunc(func() *LegendEntry {
				e := rows.Get().byKey[k]
				return &e
			}, func(a, b *LegendEntry) bool { return *a == *b })
			v.row(layout, entry)
		})
	})
}

func (v LegendView) row(layout LegendLayout, entry ui.Reader[*LegendEntry]) {
	initial := entry.Peek()
	key := initial.Key
	interactive := initial.Index >= 0
	var row ui.Element
	if layout == QuantityLegend {
		row = ui.Column().Style(s.Align(s.Stretch), s.Justify(s.Start), s.Basis(100), s.Grow(1), s.Shrink(1))
	} else {
		row = ui.Row().Style(s.Width(s.Fill))
	}
	row.Style(s.MinWidth(0), s.Padding(0), paintutil.ControlRadius(v.Tokens))
	if interactive || layout == WindowLegend {
		row.Label(func() string {
			e := entry.Get()
			if layout == QuantityLegend {
				return e.Label + ", " + metercore.FormatUsageQuantity(e.Value.Amount, e.Unit)
			}
			return e.Label + ", " + metercore.FormatContextUsageAmount(e.Value) + ", " + e.Percent
		})
	}

	instReader := v.instantReader()
	unavail := v.Availability.InputUnavailable
	var fade *RowFade
	if interactive {
		alive := true
		ui.OnCleanup(func() {
			alive = false
			v.Inspection.SetHovered(key, false)
			v.Inspection.SetFocused(key, false)
		})
		row.Style(s.Cursor(s.CursorPointer))
		v.Inspection.bindToggle(row, &alive, key, func() bool {
			e := entry.Peek()
			return e.Key == key && e.Index >= 0
		}, unavail)
		fade = WatchRowFade(&alive, v.Availability.DisabledNow, func() RowHighlight {
			return TrackHighlight(entry.Get().Index, v.Active.Get(), instReader.Get() || v.Availability.Unavailable())
		})
		if layout != PanelLegend {
			row.Style(ui.LiveOpacity(func() float32 { return fade.rowOpacity() }))
		}
	}

	row.Children(func() {
		if fade != nil {
			fade.Background(v.Tokens)
		}
		if layout == QuantityLegend {
			ui.Column().Style(s.Width(s.Fill), s.Padding(6, 8), s.Gap(theme.SpaceMicro), s.MinWidth(0), s.ZIndex(1)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceInline)).Children(func() {
					UsageMark(v.Tokens, 7, 7, func() UsageInk {
						e := entry.Get()
						return UsageInk{Raw: e.color, Kind: e.Key.Kind, Slot: e.Index}
					})
					ui.Text(func() string { return entry.Get().Label }).Style(s.MinWidth(0), s.Grow(1), s.SingleLine(true), paintutil.Caption(v.Tokens))
				})
				ui.Text(func() string {
					e := entry.Get()
					return metercore.FormatUsageQuantity(e.Value.Amount, e.Unit)
				}).Style(s.MinWidth(0), s.FontFeatures("tnum"), s.FontWeight(s.Medium), paintutil.BodySize(v.Tokens))
			})
			return
		}
		height := float32(22)
		if layout == WindowLegend {
			height = 27
		}
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(height), s.Gap(theme.SpaceInline), s.Align(s.Center), s.ZIndex(1)).Children(func() {
			mark := LegendMark(key, func() s.Color { return entry.Get().color }, v.Tokens)
			if layout == PanelLegend && fade != nil {
				mark.Style(ui.LiveOpacity(func() float32 { return fade.MarkOpacity() }))
			}
			ui.Text(func() string { return entry.Get().Label }).Style(s.Grow(1), s.MinWidth(0), paintutil.Caption(v.Tokens))
			ui.Text(func() string { return metercore.FormatContextUsageAmount(entry.Get().Value) }).Style(
				s.Width(64), s.MinWidth(0), s.NoShrink(true), s.FontFeatures("tnum"), s.TextAlign(s.End), paintutil.Caption(v.Tokens),
			)
			ui.Text(func() string { return entry.Get().Percent }).Style(
				s.Width(50), s.MinWidth(0), s.NoShrink(true), s.FontFeatures("tnum"), s.TextAlign(s.End), paintutil.CaptionSize(v.Tokens),
			)
		})
	})
}

// UsageMark paints a legend sample with the same fallback as its track.
func UsageMark(tokens ui.Reader[*theme.Tokens], w, h float32, read func() UsageInk) {
	mark := paintutil.LegendMark(tokens, w, h, nil)
	var ink UsageInk
	var stamp uint64
	ready := false
	readers.Watch(func() bool {
		next, nextStamp := read(), paintutil.TokenStamp(tokens.Get())
		same := ink == next && stamp == nextStamp
		ink, stamp = next, nextStamp
		return same
	}, func() {
		if ready && mark.Valid() {
			mark.Repaint()
		}
		ready = true
	})
	mark.Draw(func(p *ui.Painter, r ui.Rect) {
		tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
		p.Fill(r, ink.resolve(p, tok), tok.Radius.Micro)
	})
}

func LegendMark(key metercore.ItemKey, color func() s.Color, tokens ui.Reader[*theme.Tokens]) ui.Element {
	if key.Kind != metercore.ItemReserve {
		return paintutil.LegendMark(tokens, 7, 7, color)
	}
	mark := paintutil.LegendMark(tokens, 7, 7, nil)
	mark.Draw(func(p *ui.Painter, r ui.Rect) {
		tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
		var col s.Color
		readers.Untrack(func() { col = color() })
		UsageReservePaint(p, r, paintutil.PainterColor(p, tok, col), paintutil.PainterColor(p, tok, tok.Surface.Subtle), 2)
	})
	type reserveMarkSnap struct {
		col   s.Color
		stamp uint64
	}
	paintutil.RepaintOn(func() any {
		return reserveMarkSnap{
			col:   color(),
			stamp: paintutil.TokenStamp(tokens.Get()),
		}
	}, mark)
	return mark
}

type RowHighlight struct {
	Dim, Active, Instant bool
}

func TrackHighlight(index, active int, instant bool) RowHighlight {
	return RowHighlight{Dim: index >= 0 && active >= 0 && active != index, Active: index >= 0 && active == index, Instant: instant}
}

type rowOpacity struct {
	dim, background float32
}

type rowTransition struct {
	from, to rowOpacity
}

// RowFade animates two opacities on one clock. Independent endpoints let a
// direct move between two rows dim one while its background fades out.
type RowFade struct {
	transition rowTransition
	rev        *ui.Signal[uint64]
	progress   *ui.Animated
}

func (f *RowFade) setTransition(next rowTransition) {
	if f.transition == next {
		return
	}
	f.transition = next
	f.rev.Set(f.rev.Peek() + 1)
}

func WatchRowFade(alive *bool, syncDis func() bool, read func() RowHighlight) *RowFade {
	f := &RowFade{
		rev:      ui.NewSignal[uint64](0).OwnedWrite(),
		progress: ui.NewAnimated(1, ui.Animation{Duration: usageHoverDuration}),
	}
	ui.OnCleanup(f.progress.Stop)
	first := true
	readers.WatchUint64(func() uint64 {
		h := read()
		var bits uint64
		if h.Dim {
			bits |= 1 << 0
		}
		if h.Active {
			bits |= 1 << 1
		}
		if h.Instant {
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
			f.setTransition(rowTransition{from: target, to: target})
			paintutil.Snap(f.progress, 1)
		} else if target != f.transition.to {
			var from rowOpacity
			readers.Untrack(func() { from = f.current() })
			f.setTransition(rowTransition{from: from, to: target})
			paintutil.Snap(f.progress, 0)
			f.progress.Set(1)
		}
	})
	return f
}

func (f *RowFade) current() rowOpacity {
	f.rev.Get()
	t, p := f.transition, f.progress.Get()
	return rowOpacity{
		dim:        t.from.dim*(1-p) + t.to.dim*p,
		background: t.from.background*(1-p) + t.to.background*p,
	}
}

func (f *RowFade) rowOpacity() float32 { return 1 - .72*f.current().dim }

func (f *RowFade) MarkOpacity() float32 { return 1 - .45*f.current().dim }

func (f *RowFade) Background(tokens ui.Reader[*theme.Tokens]) {
	ui.Box().Style(
		s.Position(s.Absolute),
		s.Insets(0),
		paintutil.ControlRadius(tokens),
		s.Background(func() s.Color { return tokens.Get().Surface.Hover }),
		ui.LiveOpacity(func() float32 { return f.current().background }),
	).AccessHidden(true)
}
