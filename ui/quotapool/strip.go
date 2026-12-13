package quotapool

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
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
	align := readers.Live(o.AlignBottom, o.AlignBottomFunc)
	size := readers.Live(o.PoolSize, o.PoolSizeFunc)
	gap := readers.Live(o.Gap, o.GapFunc)
	viewport := r.root.Size()
	// The scroll viewport knows the available space during the first layout.
	// Waiting for a measured size would move the anchor under an open card.
	sc := ui.ScrollView().Key("quotapool-rail-scroll").Style(s.Width(s.Fill), s.Height(s.Fill), s.Dynamic(func() s.Attr {
		justify := s.Start
		if align() {
			justify = s.End
		}
		if r.horizontal() {
			return s.Of(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Justify(justify))
		}
		return s.Of(s.Direction(s.Vertical), s.Overflow(s.Scroll), s.Justify(justify))
	})).Scrollbars(false)
	// An unmounted host can queue a glide. Bind it once the window is active.
	bound := false
	ui.Watch(func() bool { return r.c.WindowActive().Get() && !r.c.WindowHidden().Get() }, func(active, _ bool) {
		if active && !bound {
			sc.TrackScroll(scroll)
			bound = true
		}
	})
	sc.Children(func() {
		ui.Column().Style(s.Align(s.Center), s.NoShrink(true), s.Dynamic(func() s.Attr {
			attrs := s.Of(s.Direction(s.Vertical), s.Width(s.Fill), s.Padding(10, 0))
			if r.horizontal() {
				attrs = s.Of(s.Direction(s.Horizontal), s.Height(s.Fill), s.Padding(0, 10))
			}
			return s.Of(attrs, s.Gap(metercore.PositiveOr(gap(), 10)))
		})).Children(func() {
			ui.For[string, string](func() []string { return r.data.Get().keys }, func(k string) string { return k }, func(id string) {
				k := r.data.Peek().sources[id]
				pool := ui.NewMemoFunc(func() *Pool {
					v := r.data.Get().pool(k)
					return &v
				}, func(a, b *Pool) bool { return samePool(*a, *b) })
				item := &railItem{rail: r, key: k, id: id, pool: poolReader{pool}}
				options := IndicatorOptions{Interactive: true, DisabledFunc: r.disabled, SelectedFunc: func() bool { return r.selected.Is(id) },
					SizeFunc: size, Variant: o.Variant, VariantFunc: o.VariantFunc, HidePercent: o.HidePercent, HidePercentFunc: o.HidePercentFunc,
					ReduceMotionFunc: r.still.Get}
				root := indicatorRoot(options).Key(poolItemKeyString(k.Native))
				root.Children(func() { mountIndicator(root, item.pool, options, true, item) })
			})
		})
	})
	type metrics struct {
		length, offset, end float32
		count               int
		horizontal, align   bool
	}
	position := ui.NewMemoFunc(func() *metrics {
		v := viewport.Get()
		if r.horizontal() {
			return &metrics{v.Width, scroll.X(), scroll.MaxX(), len(r.data.Get().rows), true, align()}
		}
		return &metrics{v.Height, scroll.Y(), scroll.MaxY(), len(r.data.Get().rows), false, align()}
	}, func(a, b *metrics) bool { return *a == *b })
	var bottom metercore.BottomAlignState
	readers.WatchSnapshot(func() metrics { return *position.Get() }, func(m, prev metrics) {
		if m.horizontal != prev.horizontal || m.align != prev.align {
			bottom = metercore.BottomAlignState{WasAtBottom: true}
		}
		if !m.align || m.length <= 0 {
			return
		}
		if a := bottom.Step(m.length, m.count, m.offset, m.end); a.ShouldScroll {
			r.scrollTo(a.ScrollToY, true)
		}
	})
	edges := ui.NewMemoFunc(func() *[2]bool {
		m := position.Get()
		above, below := metercore.RailScrollIndicators(m.offset, m.end)
		return &[2]bool{above, below}
	}, func(a, b *[2]bool) bool { return *a == *b })
	ui.Effect(func() {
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
		if r.horizontal() {
			angle = 90
			if r.c.Direction() == ui.RightToLeft {
				start, end = end, start
			}
		}
		sc.Mask(ui.Mask{Image: ui.LinearGradient{Angle: angle, Stops: []ui.GradientStop{
			{At: 0, Color: start}, {At: 0.08, Color: solid}, {At: 0.92, Color: solid}, {At: 1, Color: end},
		}}})
	})
	for i := range 2 {
		ui.Show(func() bool {
			return edges.Get()[i] && !r.disabled() && !r.host.Get() && (r.overRail.Get() || r.root.FocusWithin() && r.focused != nil && r.focused.face.FocusVisible())
		}, func() {
			r.nudge(i == 0, func() {
				step := metercore.ClampPoolSize(size(), DefaultSize) + metercore.PositiveOr(gap(), 10)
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
	if ui.Untrack(r.horizontal) {
		x, y = y, x
	}
	if snap {
		r.state.Scroll().ScrollTo(x, y)
	} else {
		r.state.Scroll().ScrollTo(x, y, ui.Smooth)
	}
}

func (r *rail) nudge(start bool, run func()) {
	key, label := "quotapool-rail-nudge-down", "quotaPoolScrollDown"
	if start {
		key, label = "quotapool-rail-nudge-up", "quotaPoolScrollUp"
	}
	// The rail capsule owns its absolute hit target on the scrolling edge.
	btn := ui.ButtonBase().Key(key).Label(func() string {
		if r.horizontal() {
			if start {
				return i18n.TextFor(i18n.ResolveLocaleIn(r.c), "paginationPrevious", nil)
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(r.c), "paginationNext", nil)
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(r.c), label, nil)
	}).Style(s.Position(s.Absolute), s.Radius(theme.RadiusPill), s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorPointer), s.Dynamic(func() s.Attr {
			tok := r.host.tokens.Get()
			return s.Of(s.Background(tok.Surface.Overlay), s.Hover(s.Background(tok.Surface.Hover)), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Base), tok.Shadow.Subtle.Attr())
		}), s.Dynamic(func() s.Attr {
			v := r.root.Size().Get()
			if r.horizontal() {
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
		})).TabStop(false).KeepFocus()
	bindAction(btn, r.host.HostProbe, r.action, r.available, func(bool) { run() })
	btn.Children(func() {
		ui.Icon(func() *ui.SVG {
			if r.horizontal() {
				if start != (r.c.Direction() == ui.RightToLeft) {
					return icons.ChevronLeft()
				}
				return icons.ChevronRight()
			}
			if start {
				return icons.ChevronUp()
			}
			return icons.ChevronDown()
		}).Style(s.Width(10), s.Height(10), paintutil.MutedText(r.host.tokens)).AccessHidden(true)
	})
}
