package calendar

import (
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type calendarUnitSnap struct {
	visible  bool
	paired   bool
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
	sticky ui.Element,
	tokens ui.Reader[*theme.Tokens],
	tokenStamp ui.Reader[uint64],
	calMemo ui.Reader[calendarViewSnap],
	unitSlots *[calendarcore.MaxUnitCells]handlepool.Slot,
	readOnlyProp prop.Bool,
	readOnlyEpoch func() uint64,
	pick func(time.Time) bool,
	anchorPointer func(*State),
) {
	// A page round trip must invalidate a held press even when the slot
	// resolves to its original date again.
	var pageEpoch uint64
	readers.WatchInt(func() int {
		g := calMemo.Get().grid
		if g == nil || g.unitColumn < 0 {
			return 0
		}
		return g.unitGrid.Dates[0].Year()
	}, func(_, _ int) { pageEpoch++ })

	isQuarter := ui.NewMemo(func() bool {
		g := calMemo.Get().grid
		return g != nil && g.unitColumn >= 0 && g.unitGrid.Columns == 2
	})

	// Inherited disabling can precede the grid snapshot by one frame.
	// Keep the native override ready and share it until the theme changes.
	var cachedTokens *theme.Tokens
	var disabledFace s.Attr
	selectedDisabled := func(tok *theme.Tokens) s.Attr {
		if cachedTokens != tok {
			disabledFace = s.Disabled(
				s.Background(tok.Selection.Surface),
				s.BorderColor(tok.Disabled.Border),
				s.TextColor(tok.Disabled.Text),
			)
			cachedTokens = tok
		}
		return disabledFace
	}

	renderGrid := func(cols, rows int) {
		cellW := (calendarMonthWidth - float32(cols-1)*theme.SpaceMicro) / float32(cols)
		ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceMicro)).Children(func() {
			for row := range rows {
				ui.Row().Style(s.Gap(theme.SpaceMicro)).Children(func() {
					for col := range cols {
						idx := row*cols + col
						var year int
						var yearLabel string
						unitSnap := readers.MemoFunc(func() calendarUnitSnap {
							sn := calMemo.Get()
							g := sn.grid
							if g == nil || g.unitColumn < 0 || idx >= g.unitGrid.Count {
								return calendarUnitSnap{}
							}
							label := g.monthNames[idx]
							if g.mode == Year {
								if y := g.unitGrid.Dates[idx].Year(); y != year || yearLabel == "" {
									year, yearLabel = y, strconv.Itoa(y)
								}
								label = yearLabel
							} else if g.mode == Quarter {
								label = [...]string{"Q1", "Q2", "Q3", "Q4"}[idx]
							}
							return calendarUnitSnap{
								visible:  true,
								paired:   g.months == 2,
								label:    label,
								selected: g.unitGrid.Selected[idx],
								current:  g.unitGrid.Current[idx],
								disabled: g.disabled || !g.unitGrid.Enabled[idx],
								readOnly: sn.readOnly && !g.zoom,
								keyNav:   sn.keyNav,
								stop:     idx == sn.unitCursor && g.unitGrid.Enabled[idx],
							}
						}, func(a, b calendarUnitSnap) bool { return a == b })

						b := mountCalendarUnitButton(tokens, tokenStamp, selectedDisabled, unitSnap, calMemo, readOnlyProp, readOnlyEpoch, &pageEpoch, idx, cellW, pick, anchorPointer)
						focusOnPrimaryPress(b)
						bindCalendarReveal(b, sticky)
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
	tokenStamp ui.Reader[uint64],
	selectedDisabled func(*theme.Tokens) s.Attr,
	unitSnap ui.Reader[calendarUnitSnap],
	calMemo ui.Reader[calendarViewSnap],
	readOnlyProp prop.Bool,
	readOnlyEpoch func() uint64,
	pageEpoch *uint64,
	idx int,
	cellW float32,
	pick func(time.Time) bool,
	anchorPointer func(*State),
) ui.Element {
	b := buttonface.LiveButton(
		func() string { return unitSnap.Get().label },
		buttonface.ContentOptions{Style: buttonface.Style{Variant: buttonface.Quiet}},
		buttonface.StyleOpts{SkipFocusRing: true},
	).OnKey(mount.RepeatActivation).Disabled(func() bool { return unitSnap.Get().disabled }).
		AccessSelected(func() bool { return unitSnap.Get().selected }).
		ReadOnly(func() bool { return unitSnap.Get().readOnly }).
		FocusRing(false)

	readers.WatchBool(func() bool { return unitSnap.Get().stop }, func(stop, _ bool) {
		if b.Valid() {
			b.TabStop(stop)
		}
	})

	b.OnFocus(func(focused bool) {
		if focused && ui.Untrack(b.FocusVisible) {
			if g := calMemo.Peek().grid; g != nil && g.state != nil && !g.state.nav.KeyNav {
				g.state.nav.EnterKeyNav()
				if anchorPointer != nil {
					anchorPointer(g.state)
				}
				g.state.bumpNav()
			}
		}
	})

	b.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		un := unitSnap.Get()
		height := calendarUnitRowHeight
		if un.paired {
			height = calendarcore.PairedMonthRowHeight(calendarLayoutMetrics())
		}
		base := s.Of(
			s.Width(cellW),
			s.MinWidth(0),
			s.Shrink(1),
			s.Height(height),
		)
		if un.disabled && !un.selected {
			return base
		}
		var face s.Attr
		if un.selected {
			bg := tok.Action.Primary
			hover, pressed := bg, bg
			if !un.readOnly {
				if !un.keyNav {
					hover = tok.Action.PrimaryHover
				}
				pressed = tok.Action.PrimaryPressed
			}
			face = s.Of(
				s.Background(bg),
				s.TextColor(tok.Action.OnPrimary),
				s.FontWeight(s.Semibold),
				s.BorderColor(bg),
				s.Hover(s.Background(hover), s.BorderColor(hover)),
				s.Pressed(s.Background(pressed), s.BorderColor(pressed)),
				selectedDisabled(tok),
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
		tok := calendarPaintTokens(p, tokens.Peek())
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
		tok := calendarPaintTokens(p, tokens.Peek())
		paintCalendarFocusRing(p, themerecipe.CalendarFocus(tok), rect, tok.Radius.Control, un.selected)
	})

	repaintReady := false
	readers.WatchUint64(func() uint64 {
		return calendarUnitRepaintStamp(tokenStamp.Get(), unitSnap.Get(), b.Focused(), b.FocusVisible())
	}, func(_, _ uint64) {
		if !b.Valid() {
			return
		}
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
		d, ok := g.enabledUnit(idx)
		if !ok {
			return func() bool { return false }
		}
		dateNum := calendarcore.DateNumber(d)
		page := *pageEpoch
		mode := g.mode
		zoom := g.zoom
		pressedRO := !zoom && (sn.readOnly || readers.PeekBool(readOnlyProp))
		epoch := readOnlyEpoch()
		return func() bool {
			cur := calMemo.Peek()
			cg := cur.grid
			current, ok := cg.enabledUnit(idx)
			if !ok || cg.state != g.state || page != *pageEpoch {
				return false
			}
			if cg.mode != mode || cg.zoom != zoom || calendarcore.DateNumber(current) != dateNum {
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
		d, ok := g.enabledUnit(idx)
		if !ok {
			return
		}
		if g.zoom {
			g.state.nav.SelectZoomMonth(idx, d, g.cons)
			g.state.bump()
		} else {
			g.state.nav.SelectUnit(idx)
			g.state.bumpNav()
			pick(d)
		}
	})
	return b
}

func (g *calendarGridSnap) enabledUnit(idx int) (time.Time, bool) {
	if g == nil || g.state == nil || g.unitColumn < 0 || g.disabled || idx < 0 || idx >= g.unitGrid.Count || !g.unitGrid.Enabled[idx] {
		return time.Time{}, false
	}
	return g.unitGrid.Dates[idx], true
}

// A negative index denotes a header arrow taking focus on an empty unit page.
func bindCalendarUnitKeys(b ui.Element, calMemo ui.Reader[calendarViewSnap], idx int, anchorPointer func(*State)) {
	b.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		sn := calMemo.Peek()
		g := sn.grid
		if g == nil || g.state == nil || g.disabled || g.unitColumn < 0 {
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
		if idx < 0 && (pageDelta == 0 || g.unitGrid.Enabled[sn.unitCursor]) {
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
		if idx >= 0 {
			g.state.nav.SelectUnit(idx)
		}
		if g.state.nav.StepUnitPage(calendarcore.Mode(g.mode), g.cons, pageDelta) {
			if anchorPointer != nil {
				anchorPointer(g.state)
			}
			g.state.bump()
		}
		return true
	})
}
