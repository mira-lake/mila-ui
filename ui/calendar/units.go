package calendar

import (
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type calendarUnitSnap struct {
	visible  bool
	label    string
	selected bool
	current  bool
	disabled bool
	readOnly bool
	keyNav   bool
	stop     bool
}

func calendarUnitRepaintStamp(tokStamp uint64, un calendarUnitSnap, foc, vis bool) uint64 {
	var bits uint64
	if un.visible {
		bits |= 1 << 0
	}
	if un.selected {
		bits |= 1 << 1
	}
	if un.current {
		bits |= 1 << 2
	}
	if un.disabled {
		bits |= 1 << 3
	}
	if un.readOnly {
		bits |= 1 << 4
	}
	if un.keyNav {
		bits |= 1 << 5
	}
	if un.stop {
		bits |= 1 << 6
	}
	if foc {
		bits |= 1 << 7
	}
	if vis {
		bits |= 1 << 8
	}
	h := stampInit()
	h = stampUint64(h, tokStamp)
	h = stampUint64(h, bits)
	h = stampString(h, un.label)
	return h
}

func buildCalendarUnits(
	tokens ui.Reader[*theme.Tokens],
	calMemo ui.Reader[calendarViewSnap],
	unitSlots *[calendarcore.MaxUnitCells]handlepool.Slot,
	focusedUnitSig *ui.Signal[int],
	readOnlyProp prop.Bool,
	readOnlyEpoch func() uint64,
	pick func(time.Time),
	anchorPointer func(*State),
) {
	isQuarter := ui.NewMemo(func() bool {
		g := calMemo.Get().grid
		return g != nil && !g.dayGrid && g.unitGrid.Columns == 2
	})

	renderGrid := func(cols, rows int) {
		cellW := (calendarMonthWidth - float32(cols-1)*theme.SpaceMicro) / float32(cols)
		ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceMicro)).Children(func() {
			for row := range rows {
				ui.Row().Style(s.Gap(theme.SpaceMicro)).Children(func() {
					for col := range cols {
						idx := row*cols + col
						unitSnap := ui.NewMemo(func() calendarUnitSnap {
							sn := calMemo.Get()
							g := sn.grid
							if g == nil || g.dayGrid || idx >= g.unitGrid.Count {
								return calendarUnitSnap{}
							}
							d := g.unitGrid.Dates[idx]
							label := g.monthNames[idx]
							if g.mode == Year {
								label = strconv.Itoa(d.Year())
							} else if g.mode == Quarter {
								label = "Q" + strconv.Itoa(idx+1)
							}
							return calendarUnitSnap{
								visible:  true,
								label:    label,
								selected: g.unitGrid.Selected[idx],
								current:  g.unitGrid.Current[idx],
								disabled: g.disabled || !g.unitGrid.Enabled[idx],
								readOnly: sn.readOnly && !g.zoom,
								keyNav:   sn.keyNav,
								stop:     idx == sn.unitCursor,
							}
						})

						b := mountCalendarUnitButton(tokens, unitSnap, calMemo, focusedUnitSig, readOnlyProp, readOnlyEpoch, idx, cellW, pick, anchorPointer)
						unitSlots[idx].Bind(b)
					}
				})
			}
		})
	}

	ui.Show(isQuarter, func() {
		renderGrid(2, 2)
	}, func() {
		renderGrid(3, 4)
	})
}

func mountCalendarUnitButton(
	tokens ui.Reader[*theme.Tokens],
	unitSnap ui.Reader[calendarUnitSnap],
	calMemo ui.Reader[calendarViewSnap],
	focusedUnitSig *ui.Signal[int],
	readOnlyProp prop.Bool,
	readOnlyEpoch func() uint64,
	idx int,
	cellW float32,
	pick func(time.Time),
	anchorPointer func(*State),
) ui.Element {
	b := button.Button(
		func() string { return unitSnap.Get().label },
		button.Options{
			Style: button.Style{
				Variant: button.Quiet,
			},
		},
	).Disabled(func() bool { return unitSnap.Get().disabled }).
		AccessSelected(func() bool { return unitSnap.Get().selected }).
		ReadOnly(func() bool { return unitSnap.Get().readOnly }).
		FocusRing(false)

	readers.WatchBool(func() bool { return unitSnap.Get().stop }, func(stop, _ bool) {
		if b.Valid() {
			b.TabStop(stop)
		}
	})

	b.OnFocus(func(focused bool) {
		if focused {
			focusedUnitSig.Set(idx)
			if ui.Untrack(b.FocusVisible) {
				if g := calMemo.Peek().grid; g != nil && g.state != nil && !g.state.nav.KeyNav {
					g.state.nav.EnterKeyNav()
					if anchorPointer != nil {
						anchorPointer(g.state)
					}
					g.state.bumpNav()
				}
			}
		} else if focusedUnitSig.Peek() == idx {
			focusedUnitSig.Set(-1)
		}
	})

	b.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		un := unitSnap.Get()
		base := s.Of(
			s.Width(cellW),
			s.MinWidth(0),
			s.Shrink(1),
			s.Height(calendarUnitRowHeight),
		)
		if un.disabled {
			return base
		}
		var face s.Attr
		if un.selected {
			bg := tok.Action.Primary
			var hov, prs s.Attr
			if !un.readOnly {
				if !un.keyNav {
					hov = s.Hover(s.Background(tok.Action.PrimaryHover), s.BorderColor(tok.Action.PrimaryHover))
				}
				prs = s.Pressed(s.Background(tok.Action.PrimaryPressed), s.BorderColor(tok.Action.PrimaryPressed))
			}
			face = s.Of(
				s.Background(bg),
				s.TextColor(tok.Action.OnPrimary),
				s.FontWeight(s.Semibold),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(bg),
				hov,
				prs,
			)
		} else {
			var hov, prs s.Attr
			if un.readOnly {
				hov = s.Hover(s.Background(s.Transparent), s.BorderColor(s.Transparent))
				prs = s.Pressed(s.Background(s.Transparent), s.BorderColor(s.Transparent))
			} else if un.keyNav {
				hov = s.Hover(s.Background(s.Transparent), s.BorderColor(s.Transparent))
			}
			var curAttr s.Attr
			if un.current {
				curAttr = s.Of(s.TextColor(tok.Action.InlineText), s.FontWeight(s.Semibold))
			}
			face = s.Of(hov, prs, curAttr)
		}
		return s.Of(base, face)
	}))

	b.Draw(func(p *ui.Painter, rect ui.Rect) {
		un := unitSnap.Peek()
		if !un.visible || !un.current {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		var dot s.Color
		if un.disabled || p.Disabled() {
			dot = tok.Disabled.Icon
		} else if un.selected {
			dot = tok.Action.OnPrimary
		} else {
			dot = tok.Action.InlineText
		}
		paintCalendarTodayDot(p, rect, dot)
	})

	b.DrawOver(func(p *ui.Painter, rect ui.Rect) {
		un := unitSnap.Peek()
		if !un.visible || un.disabled || p.Disabled() {
			return
		}
		focused := ui.Untrack(b.Focused)
		focusVis := ui.Untrack(b.FocusVisible)
		if !focused || (!focusVis && !un.keyNav) {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		paintCalendarFocusRing(p, resolveCalendarFocusRingStyle(tok), rect, tok.Radius.Control, un.selected)
	})

	repaintReady := false
	readers.WatchUint64(func() uint64 {
		return calendarUnitRepaintStamp(paintutil.TokenStamp(tokens.Get()), unitSnap.Get(), b.Focused(), b.FocusVisible())
	}, func(_, _ uint64) {
		if !b.Valid() {
			return
		}
		b.FocusRing(false)
		if !repaintReady {
			repaintReady = true
			return
		}
		b.Repaint()
	})

	bindCalendarUnitKeys(b, calMemo, idx, anchorPointer)

	blocked := mount.GuardTargetRelease(b, func() func() bool {
		sn := calMemo.Peek()
		g := sn.grid
		if g == nil || g.state == nil || g.dayGrid || g.disabled || idx >= g.unitGrid.Count || !g.unitGrid.Enabled[idx] {
			return func() bool { return false }
		}
		dateNum := calendarcore.DateNumber(g.unitGrid.Dates[idx])
		mode := g.mode
		zoom := g.zoom
		pressedRO := !zoom && (sn.readOnly || readers.PeekBool(readOnlyProp))
		epoch := readOnlyEpoch()
		return func() bool {
			cur := calMemo.Peek()
			cg := cur.grid
			if cg == nil || cg.state != g.state || cg.dayGrid || cg.disabled || idx >= cg.unitGrid.Count || !cg.unitGrid.Enabled[idx] {
				return false
			}
			if cg.mode != mode || cg.zoom != zoom || calendarcore.DateNumber(cg.unitGrid.Dates[idx]) != dateNum {
				return false
			}
			if zoom {
				return true
			}
			curRO := cur.readOnly || readers.PeekBool(readOnlyProp)
			if pressedRO {
				return curRO
			}
			return !curRO && readOnlyEpoch() == epoch
		}
	})

	b.OnClick(func() {
		if blocked() {
			return
		}
		sn := calMemo.Peek()
		g := sn.grid
		if g == nil || g.state == nil || g.dayGrid || g.disabled || idx >= g.unitGrid.Count || !g.unitGrid.Enabled[idx] {
			return
		}
		d := g.unitGrid.Dates[idx]
		if g.zoom {
			g.state.nav.SelectZoomMonth(idx, d)
			g.state.bump()
		} else {
			g.state.nav.SelectUnit(idx)
			g.state.bumpNav()
			pick(d)
		}
	})
	return b
}

func bindCalendarUnitKeys(b ui.Element, calMemo ui.Reader[calendarViewSnap], idx int, anchorPointer func(*State)) {
	b.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		sn := calMemo.Peek()
		g := sn.grid
		if g == nil || g.state == nil || g.disabled {
			return false
		}
		right := 1
		if sn.rtl {
			right = -1
		}
		var stepDelta, pageDelta int
		switch ev.Key {
		case ui.KeyLeft:
			stepDelta = -right
		case ui.KeyRight:
			stepDelta = right
		case ui.KeyUp:
			stepDelta = -g.unitGrid.Columns
		case ui.KeyDown:
			stepDelta = g.unitGrid.Columns
		case ui.KeyPageUp:
			pageDelta = -1
		case ui.KeyPageDown:
			pageDelta = 1
		default:
			return false
		}
		if stepDelta != 0 {
			if at, ok := calendarcore.StepUnitCursor(idx, stepDelta, g.unitGrid.Count, &g.unitGrid.Enabled); ok {
				g.state.nav.FocusUnit(at)
				if anchorPointer != nil {
					anchorPointer(g.state)
				}
				g.state.bumpNav()
			}
			return true
		}
		g.state.nav.SelectUnit(idx)
		if g.state.nav.StepUnitPage(calendarcore.Mode(g.mode), g.cons, pageDelta) {
			if anchorPointer != nil {
				anchorPointer(g.state)
			}
			g.state.bump()
		}
		return true
	})
}
