package calendar

import (
	"fmt"
	"strconv"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func nextLocalDayDelay(now time.Time) time.Duration {
	base := calendarcore.Civil(now)
	for step := 1; step <= 7; step++ {
		nextDay := calendarcore.AddCivilDays(base, step)
		if d := nextDay.Sub(now); d > 0 {
			return d
		}
	}
	return time.Hour
}

func setupCalendarTodaySource(
	ctx weak.Pointer[ui.Context],
	todayFn func() time.Time,
	effDis ui.Reader[bool],
	winHidden ui.Reader[bool],
	binding ui.Reader[time.Time],
) (readTodayDay func() time.Time, sampleLiveToday func() time.Time) {
	c := ctx.Value()
	alive := mount.Alive()
	var cancelTimer func()
	stopTimer := func() {
		if cancelTimer != nil {
			cancelTimer()
			cancelTimer = nil
		}
	}
	usesClockNow := func() bool {
		return todayFn == nil || peekToday(todayFn).IsZero()
	}
	localNow := func(cur *ui.Context) time.Time {
		now := cur.Now()
		if binding != nil {
			return calendarcore.ReelReferenceNow(binding.Peek(), time.Time{}, now)
		}
		return now
	}
	clockDaySig := ui.NewSignal(calendarcore.Civil(localNow(c))).OwnedWrite()
	syncDay := func(now time.Time) time.Time {
		day := calendarcore.Civil(now)
		if prev := clockDaySig.Peek(); !calendarcore.SameDate(prev, day) || prev.Location() != day.Location() {
			clockDaySig.Set(day)
		}
		return day
	}
	var arm func()
	arm = func() {
		stopTimer()
		cur := ctx.Value()
		if !*alive || cur == nil || !usesClockNow() {
			return
		}
		now := localNow(cur)
		syncDay(now)
		if effDis.Peek() || winHidden.Peek() {
			return
		}
		cancelTimer = cur.After(nextLocalDayDelay(now), func() {
			cancelTimer = nil
			arm()
		})
	}
	// Rearm only when switching between a paused, window or bound clock.
	type clockState struct {
		location *time.Location
		paused   bool
	}
	readers.WatchChange(func() any {
		state := clockState{paused: effDis.Get() || winHidden.Get()}
		if todayFn != nil && !readToday(todayFn).IsZero() {
			return nil
		}
		if binding != nil {
			if v := binding.Get(); !v.IsZero() {
				state.location = v.Location()
			}
		}
		return state
	}, arm)
	if c != nil {
		winActive := c.WindowActive()
		readers.WatchBool(winActive.Get, func(active, prev bool) {
			if active && !prev {
				arm()
			}
		})
		region := c.Region()
		regionReady := false
		readers.WatchUint64(func() uint64 {
			r := region.Get()
			h := stampInit()
			h = stampString(h, r.Locale)
			h = stampUint64(h, uint64(r.FirstWeekday))
			h = stampUint64(h, uint64(r.HourCycle))
			return h
		}, func(_, _ uint64) {
			if !regionReady {
				regionReady = true
				return
			}
			arm()
		})
	}
	ui.OnCleanup(stopTimer)

	readTodayDay = func() time.Time {
		if todayFn != nil {
			if d := readToday(todayFn); !d.IsZero() {
				return calendarcore.Civil(d)
			}
		}
		return clockDaySig.Get()
	}
	sampleLiveToday = func() time.Time {
		if todayFn != nil {
			if d := peekToday(todayFn); !d.IsZero() {
				return calendarcore.Civil(d)
			}
		}
		if cur := ctx.Value(); cur != nil {
			return syncDay(localNow(cur))
		}
		return clockDaySig.Peek()
	}
	return readTodayDay, sampleLiveToday
}

// Header actions move to the last visible month. The first heading stays
// mounted when the second heading disappears or an action becomes disabled.
func (h *calendarHeaderSlots) bindAction(el ui.Element, slot *handlepool.Slot) {
	slot.Bind(el)
	handoff := mount.HandoffOnRemoval{Candidates: func() []ui.Element {
		return []ui.Element{slot.Element(), h.title.Element()}
	}}
	handoff.Watch(el)
}

func (g *calendarGridSnap) pageFallback() *handlepool.Slot {
	switch {
	case g.canStepPage(-1):
		return &g.header.previous
	case g.canStepPage(1):
		return &g.header.next
	default:
		return &g.header.title
	}
}

func (h *calendarHeaderSlots) bindNavigation(el ui.Element, slot *handlepool.Slot, disabled func() bool, view ui.Reader[calendarViewSnap]) {
	focusOnPrimaryPress(el)
	h.bindAction(el, slot)
	// Hand off before native disabling clears focus and its input modality.
	readers.WatchBool(disabled, func(off, _ bool) {
		if !off || !el.Focused() {
			return
		}
		g := view.Peek().grid
		if g.disabled || g.state.nav.Focus || g.state.nav.UnitFocus {
			return
		}
		target := g.pageFallback()
		if slot == &h.today && g.unitColumn < 0 {
			target = &h.title
		}
		if target == &h.title && g.mode >= Month && g.unitGrid.Enabled[g.state.nav.UnitCursor] {
			g.state.nav.UnitFocus = true
			g.state.bumpNav()
			return
		}
		if !target.Focus() {
			target.RequestFocus()
		}
	})
	el.Disabled(disabled)
}

func buildCalendarHeader(
	ctx weak.Pointer[ui.Context],
	tokens ui.Reader[*theme.Tokens],
	gridMemo ui.Reader[*calendarGridSnap],
	calMemo ui.Reader[calendarViewSnap],
	index int,
	sticky bool,
	sampleLiveToday func() time.Time,
	constraintsFn func() DateConstraints,
	fixedFirst *time.Weekday,
	readOnlyProp prop.Bool,
	pick func(time.Time) bool,
	anchorPointer func(*State),
) {
	var titlePad float32
	if sticky {
		// Leave room between the inset ring and the first and last glyphs.
		titlePad = theme.SpaceMicro
	}
	bindRing := func(b ui.Element) {
		if sticky {
			paintutil.InsetFocusRing(b, tokens)
		}
	}
	isUnitMode := ui.NewMemo(func() bool {
		g := gridMemo.Get()
		return g != nil && g.mode >= Month
	})
	isLastMonth := ui.NewMemo(func() bool {
		g := gridMemo.Get()
		return g != nil && index == g.months-1
	})
	showTodayMemo := ui.NewMemo(func() bool {
		g := gridMemo.Get()
		return g != nil && g.showToday && index == g.months-1
	})

	titleText := func() string {
		g := gridMemo.Get()
		if g == nil || g.state == nil {
			return ""
		}
		month := ShiftMonth(g.navMonth, index)
		switch {
		case g.mode == Year:
			base := calendarcore.YearGridStart(month.Year())
			return fmt.Sprintf("%d – %d", base, base+11)
		case g.unitColumn == index:
			return strconv.Itoa(g.pageMonth.Year())
		default:
			if index >= 0 && index < len(g.monthTitles) {
				return g.monthTitles[index]
			}
			return ""
		}
	}

	row := ui.Row().BaseStyle(calendarHeaderRowBase)
	row.OnKey(func(k ui.KeyEvent) bool {
		// A fully blocked unit page has only the non-interactive title.
		return k.Key == ui.KeyEnter && k.Mods == 0 && isUnitMode.Peek() && gridMemo.Peek().header.title.Focused()
	})
	row.Children(func() {
		ui.Show(isUnitMode, func() {
			title := ui.Text(titleText).Focusable().TabStop(false).HitTest(paintutil.NoHit)
			bindRing(title)
			gridMemo.Peek().header.title.Bind(title)
			title.Style(
				s.Padding(0, titlePad),
				s.Grow(1),
				paintutil.BodySize(tokens),
				s.FontWeight(s.Semibold),
			)
		}, func() {
			headingDisabled := ui.NewMemo(func() bool { g := gridMemo.Get(); return g == nil || g.disabled })
			heading := button.Button(titleText, button.Options{
				Style: button.Style{
					Variant: button.Quiet,
					Size:    button.Small,
				},
			}).Disabled(headingDisabled).OnKey(mount.RepeatActivation)
			bindRing(heading)
			focusOnPrimaryPress(heading)
			// Keep the original hit area when the shorter year replaces the title.
			header := gridMemo.Peek().header
			heading.Style(s.Dynamic(func() s.Attr {
				g := gridMemo.Get()
				if g.months == 2 && g.unitColumn == index && header.titleWidth[index] > 0 {
					return s.Width(header.titleWidth[index])
				}
				return s.Attr{}
			}))
			if index == 0 {
				header.title.Bind(heading)
			} else {
				header.bindAction(heading, &header.secondTitle)
			}
			styleCalendarHeaderText(heading, tokens, headingDisabled,
				s.Shrink(1),
				s.MinWidth(0),
				s.Justify(s.Start),
				s.Padding(0, titlePad),
			)
			mount.BindGuardedClick(heading, nil, func() {
				g := gridMemo.Peek()
				if g == nil || g.state == nil || g.disabled {
					return
				}
				month := ShiftMonth(g.navMonth, index)
				header.titleWidth[index] = heading.Bounds().W
				g.state.nav.ToggleZoom(month, index, g.cons)
				g.state.bump()
			})
			ui.Box().Style(s.MinWidth(0), s.Grow(1))
		})

		ui.Show(isLastMonth, func() {
			ui.Show(showTodayMemo, func() {
				bindRing(buildCalendarCurrentAction(ctx, tokens, calMemo, sampleLiveToday, constraintsFn, fixedFirst, readOnlyProp, pick))
			})
			bindRing(buildCalendarArrow(ctx, gridMemo, calMemo, true, anchorPointer))
			bindRing(buildCalendarArrow(ctx, gridMemo, calMemo, false, anchorPointer))
		})
	})
}

func buildCalendarArrow(ctx weak.Pointer[ui.Context], gridMemo ui.Reader[*calendarGridSnap], calMemo ui.Reader[calendarViewSnap], back bool, anchorPointer func(*State)) ui.Element {
	delta := 1
	labelKey := "Next"
	if back {
		delta = -1
		labelKey = "Previous"
	}
	arrowDis := func() bool { return !gridMemo.Get().canStepPage(delta) }
	arrowIcon := func() *ui.SVG {
		rtl := calMemo.Get().rtl
		if back != rtl {
			return icons.ChevronLeft()
		}
		return icons.ChevronRight()
	}
	arrowBtn := button.Button(
		func() string {
			label := calendarTextFor(ctx.Value(), labelKey)
			if g := gridMemo.Get(); g.zoom && g.months == 2 {
				return fmt.Sprintf("%s · %s %d", label, calendarTextFor(ctx.Value(), "ReelYear"), g.pageMonth.Year()+delta)
			}
			return label
		},
		button.Options{
			Icon: arrowIcon,
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Small,
				IconOnly: true,
			},
		},
	)
	header := gridMemo.Peek().header
	slot := &header.next
	if back {
		slot = &header.previous
	}
	mount.IgnoreInheritedRepeat(arrowBtn)
	header.bindNavigation(arrowBtn, slot, arrowDis, calMemo)
	bindCalendarUnitKeys(arrowBtn, calMemo, -1, anchorPointer)
	mount.BindGuardedClick(arrowBtn, nil, func() {
		g := gridMemo.Peek()
		if g.canStepPage(delta) {
			g.state.nav.StepPage(calendarcore.Mode(g.mode), g.cons, g.months, delta)
			g.state.bump()
		}
	})
	return arrowBtn
}

func styleCalendarHeaderText(b ui.Element, tokens ui.Reader[*theme.Tokens], disabled ui.Reader[bool], attrs ...s.Attr) ui.Element {
	// Text actions stay on the header surface; native focus rings remain intact.
	// The title's adjacent spacer owns flexible room, not its hit/hover region.
	if len(attrs) > 0 {
		b.Style(attrs...)
	}
	b.Style(
		s.Background(s.Transparent),
		s.BorderColor(s.Transparent),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			disAttr := s.Disabled(
				s.Background(s.Transparent),
				s.BorderColor(s.Transparent),
				s.TextColor(tok.Disabled.Text),
			)
			if disabled != nil && disabled.Get() {
				return disAttr
			}
			return s.Of(
				s.Hover(
					s.Background(s.Transparent),
					s.BorderColor(s.Transparent),
					s.TextColor(tok.Action.InlineText),
				),
				s.Pressed(
					s.Background(s.Transparent),
					s.BorderColor(s.Transparent),
					s.TextColor(tok.Action.InlineHover),
				),
				disAttr,
			)
		}),
	)
	return b
}

func buildCalendarCurrentAction(
	ctx weak.Pointer[ui.Context],
	tokens ui.Reader[*theme.Tokens],
	calMemo ui.Reader[calendarViewSnap],
	sampleLiveToday func() time.Time,
	constraintsFn func() DateConstraints,
	fixedFirst *time.Weekday,
	readOnlyProp prop.Bool,
	pick func(time.Time) bool,
) ui.Element {
	type currentSpec struct {
		key      string
		disabled bool
	}
	specMemo := readers.MemoFunc(func() currentSpec {
		sn := calMemo.Get()
		g := sn.grid
		if g == nil || g.state == nil {
			return currentSpec{key: "Today", disabled: true}
		}
		k, _, dis := calendarcore.CurrentActionSpec(
			calendarcore.Mode(g.mode),
			g.zoom,
			g.navMonth,
			g.today,
			g.months,
			g.cons,
			g.first,
			g.disabled,
			sn.readOnly,
		)
		return currentSpec{key: k, disabled: dis}
	}, func(a, b currentSpec) bool { return a == b })

	actionDisabled := ui.NewMemo(func() bool { return specMemo.Get().disabled })
	action := button.Button(
		func() string { return calendarTextFor(ctx.Value(), specMemo.Get().key) },
		button.Options{
			Style: button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			},
		},
	)
	header := calMemo.Peek().grid.header
	header.bindNavigation(action, &header.today, actionDisabled.Get, calMemo)
	styleCalendarHeaderText(action, tokens, actionDisabled,
		paintutil.CaptionSize(tokens),
		s.Padding(0, theme.SpaceMicro),
	)
	mount.BindGuardedClick(action, nil, func() {
		sn := calMemo.Peek()
		g := sn.grid
		if g == nil || g.state == nil || g.disabled {
			return
		}
		liveToday := sampleLiveToday()
		cons := toCoreConstraints(peekConstraints(constraintsFn))
		first := g.first
		if cur := ctx.Value(); cur != nil {
			first = calendarcore.FirstWeekday(fixedFirst, cur.Region().Peek().FirstWeekday)
		}
		ro := sn.readOnly || readers.PeekBool(readOnlyProp)
		_, nav, dis := calendarcore.CurrentActionSpec(
			calendarcore.Mode(g.mode),
			g.zoom,
			g.navMonth,
			liveToday,
			g.months,
			cons,
			first,
			g.disabled,
			ro,
		)
		if dis {
			return
		}
		if !nav && !pick(liveToday) {
			return
		}
		g.state.nav.JumpToToday(liveToday, calendarcore.Mode(g.mode), g.val, cons, first)
		g.state.bump()
	})
	return action
}

func bindCalendarDayKeys(b ui.Element, calMemo ui.Reader[calendarViewSnap], slot int, anchorPointer func(*State)) {
	b.OnKey(func(ev ui.KeyEvent) bool {
		sn := calMemo.Peek()
		g := sn.grid
		if g == nil || g.state == nil || !g.daySlot(slot) || g.disabled {
			return false
		}
		var nav calendarcore.DayNavKey
		matched := false
		switch {
		case ev.Mods == 0:
			switch ev.Key {
			case ui.KeyLeft:
				nav, matched = calendarcore.NavLeft, true
			case ui.KeyRight:
				nav, matched = calendarcore.NavRight, true
			case ui.KeyUp:
				nav, matched = calendarcore.NavUp, true
			case ui.KeyDown:
				nav, matched = calendarcore.NavDown, true
			case ui.KeyHome:
				nav, matched = calendarcore.NavHome, true
			case ui.KeyEnd:
				nav, matched = calendarcore.NavEnd, true
			case ui.KeyPageUp:
				nav, matched = calendarcore.NavPageUp, true
			case ui.KeyPageDown:
				nav, matched = calendarcore.NavPageDown, true
			}
		case ev.Mods == ui.Shift:
			switch ev.Key {
			case ui.KeyPageUp:
				nav, matched = calendarcore.NavYearUp, true
			case ui.KeyPageDown:
				nav, matched = calendarcore.NavYearDown, true
			}
		}
		if !matched {
			return false
		}
		if g.zoom {
			g.state.nav.CancelZoom()
		}
		prevMonth := g.state.nav.Month
		if !g.state.nav.StepDayKey(g.grid.Days[slot], nav, g.first, sn.rtl, calendarcore.Mode(g.mode), g.val, g.cons, &g.grid) {
			if g.zoom {
				g.state.bump()
			}
			return true
		}
		if anchorPointer != nil {
			anchorPointer(g.state)
		}
		if !g.zoom && calendarcore.SameDate(prevMonth, g.state.nav.Month) {
			g.state.bumpNav()
		} else {
			g.state.bump()
		}
		return true
	})
}
