package quotapool

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type railRowKey metercore.RailSource

// String returns the compact key shown in the automation tree.
func (k railRowKey) String() string {
	return keyutil.HashKey("quota-rail-", strconv.FormatBool(k.Present),
		strconv.FormatBool(k.Native.Explicit), k.Native.ID, strconv.Itoa(k.Native.Occ))
}

func (r *rail) strip() {
	o := r.o
	scroll := r.state.Scroll()
	poolSize := metercore.ClampPoolSize(o.PoolSize, DefaultSize)
	gap := metercore.PositiveOr(o.Gap, 10)
	viewport := r.root.Size()

	justify := s.Start
	if o.AlignBottom {
		justify = s.End
	}
	scrollStyle := s.Of(s.Direction(s.Vertical), s.Overflow(s.Scroll), s.Justify(justify))
	listStyle := s.Of(s.Direction(s.Vertical), s.Width(s.Fill), s.Padding(10, 0), s.Gap(gap))
	if o.Horizontal {
		scrollStyle = s.Of(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Justify(justify))
		listStyle = s.Of(s.Direction(s.Horizontal), s.Height(s.Fill), s.Padding(0, 10), s.Gap(gap))
	}

	// The scroll viewport knows the available space during the first layout.
	// Waiting for a measured size would move the anchor under an open card.
	sc := ui.ScrollView().Key("quotapool-rail-scroll").Style(s.Width(s.Fill), s.Height(s.Fill), scrollStyle).Scrollbars(false)
	// An unmounted host can queue a glide. Bind it once the window is active.
	bound := false
	readers.WatchBool(func() bool { return r.c.WindowActive().Get() && !r.c.WindowHidden().Get() }, func(active, _ bool) {
		if active && !bound && sc.Valid() {
			sc.TrackScroll(scroll)
			bound = true
		}
	})
	sc.Children(func() {
		ui.Column().Style(s.Align(s.Center), s.NoShrink(true), listStyle).Children(func() {
			mount.ForStrings(func() []string { return r.data.Get().keys }, func(id string) {
				k := r.data.Peek().sources[id]
				pool := readers.MemoFunc(func() *Pool {
					v := r.data.Get().pool(k)
					return &v
				}, func(a, b *Pool) bool { return samePool(*a, *b) })
				item := &railItem{rail: r, key: k, id: id, pool: poolReader{pool}}
				options := IndicatorOptions{
					Variant:     o.Variant,
					Size:        poolSize,
					HidePercent: o.HidePercent,
					Selected:    func() bool { return r.selected.Is(id) },
					Interactive: true,
				}
				root := indicatorRoot(poolSize).Key(poolItemKeyString(k.Native))
				root.Children(func() { mountIndicator(root, item.pool, options, poolSize, true, item) })
			})
		})
	})

	type metrics struct {
		length, offset, end float32
		count               int
	}
	position := readers.MemoFunc(func() *metrics {
		v := viewport.Get()
		if o.Horizontal {
			return &metrics{v.Width, scroll.X(), scroll.MaxX(), len(r.data.Get().rows)}
		}
		return &metrics{v.Height, scroll.Y(), scroll.MaxY(), len(r.data.Get().rows)}
	}, func(a, b *metrics) bool { return *a == *b })

	if o.AlignBottom {
		bottom := metercore.BottomAlignState{WasAtBottom: true}
		readers.WatchFunc(position.Get, func(m, _ *metrics) {
			if m == nil || m.length <= 0 {
				return
			}
			if a := bottom.Step(m.length, m.count, m.offset, m.end); a.ShouldScroll {
				r.scrollTo(a.ScrollToY, true)
			}
		}, func(a, b *metrics) bool { return a == b })
	}

	edges := readers.MemoFunc(func() *[2]bool {
		m := position.Get()
		above, below := metercore.RailScrollIndicators(m.offset, m.end)
		return &[2]bool{above, below}
	}, func(a, b *[2]bool) bool { return *a == *b })

	ui.Effect(func() {
		if !r.alive || !sc.Valid() {
			return
		}
		e := edges.Get()
		if !e[0] && !e[1] {
			sc.Mask()
			return
		}
		solid := r.host.tokens.Get().Text.Primary
		start, end := solid, solid
		if e[0] {
			start = s.Transparent
		}
		if e[1] {
			end = s.Transparent
		}
		angle := float32(180)
		if o.Horizontal {
			angle = 90
			if r.host.rtl.Get() {
				start, end = end, start
			}
		}
		sc.Mask(ui.Mask{Image: ui.LinearGradient{Angle: angle, Stops: []ui.GradientStop{
			{At: 0, Color: start}, {At: 0.08, Color: solid}, {At: 0.92, Color: solid}, {At: 1, Color: end},
		}}})
	})

	stepSize := poolSize + gap
	for i := range 2 {
		ui.Show(func() bool {
			return edges.Get()[i] && !r.host.disabled.Get() && (r.overRail.Get() || r.root.Valid() && r.root.FocusWithin() && r.focused != nil && r.focused.face.Valid() && r.focused.face.FocusVisible())
		}, func() {
			r.nudge(i == 0, func() {
				step := stepSize
				if i == 0 {
					step = -step
				}
				m := position.Peek()
				r.scrollTo(min(m.end, max(float32(0), m.offset+step)), r.still.Peek())
			})
		})
	}
}

func (r *rail) scrollTo(offset float32, snap bool) {
	x, y := float32(0), offset
	if r.o.Horizontal {
		x, y = y, x
	}
	if snap {
		r.state.Scroll().ScrollTo(x, y)
	} else {
		r.state.Scroll().ScrollTo(x, y, ui.Smooth)
	}
}

func (r *rail) nudge(start bool, run func()) {
	key, msgKey := "quotapool-rail-nudge-down", "quotaPoolScrollDown"
	if start {
		key, msgKey = "quotapool-rail-nudge-up", "quotaPoolScrollUp"
	}
	if r.o.Horizontal {
		if start {
			msgKey = "paginationPrevious"
		} else {
			msgKey = "paginationNext"
		}
	}

	// The rail capsule owns its absolute hit target on the scrolling edge.
	btn := ui.ButtonBase().Key(key).Label(i18n.Live(r.c, msgKey)).Style(
		s.Position(s.Absolute), s.Radius(theme.RadiusPill), s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorPointer),
		tokensStyle(r.host.tokens, func(tok *theme.Tokens) s.Attr {
			return s.Of(s.Background(tok.Surface.Overlay), s.Hover(s.Background(tok.Surface.Hover)), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Base), tok.Shadow.Subtle.Attr())
		}),
		s.Dynamic(func() s.Attr {
			v := r.root.Size().Get()
			if r.o.Horizontal {
				edge := s.InsetEnd(3)
				if start {
					edge = s.InsetStart(3)
				}
				return s.Of(edge, s.Top(max(0, (v.Height-26)/2)), s.Width(14), s.Height(26))
			}
			edge := s.Bottom(3)
			if start {
				edge = s.Top(3)
			}
			return s.Of(edge, s.InsetStart(max(0, (v.Width-26)/2)), s.Width(26), s.Height(14))
		}),
	).TabStop(false).KeepFocus()
	bindAction(btn, func() cardAction { return r.action() }, func() bool { return r.available() }, func(bool) { run() })
	btn.Children(func() {
		if r.o.Horizontal {
			ui.Icon(func() *ui.SVG {
				if start != r.host.rtl.Get() {
					return icons.ChevronLeft()
				}
				return icons.ChevronRight()
			}).Style(s.Width(10), s.Height(10), paintutil.MutedText(r.host.tokens)).AccessHidden(true)
			return
		}
		glyph := icons.ChevronDown()
		if start {
			glyph = icons.ChevronUp()
		}
		ui.Icon(glyph).Style(s.Width(10), s.Height(10), paintutil.MutedText(r.host.tokens)).AccessHidden(true)
	})
}
