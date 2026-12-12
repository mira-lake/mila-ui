package calendar

import (
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

func bindReelDrumInput(
	c *ui.Context,
	drum ui.Element,
	colKey string,
	ctrl *reelCardCtrl,
	motion *reelColumnMotion,
) {
	var marked bool
	var tracker reelDragTracker
	var dragState *DateReelState
	var dragSessionGen uint64
	var dragActive bool

	abortDrag := func() bool {
		if !dragActive {
			return false
		}
		st := dragState
		dragActive = false
		dragState = nil
		dragSessionGen = 0
		if st == nil {
			return false
		}
		sn := ctrl.snapMemo.Peek()
		var domain calendarcore.ReelDomain
		var reduced bool
		if sn != nil {
			domain = sn.domain
			reduced = sn.reduced
		}
		wasDragging := false
		if sn != nil && sn.state == st {
			if idx, spec, ok := sn.columnByKey(colKey); ok {
				col := &st.core.Cols[idx]
				col.WheelAcc = 0
				if col.Dragging {
					wasDragging = true
					st.core.AbortDrag(domain)
					motion.sync(&st.core.Cols[idx], domain, spec, st.core.Draft, reduced, false)
					st.bump()
				}
				return wasDragging
			}
		}
		for i := range st.core.Cols {
			st.core.Cols[i].WheelAcc = 0
			if st.core.Cols[i].Dragging {
				wasDragging = true
			}
		}
		if wasDragging {
			st.core.AbortDrag(domain)
			st.bump()
		}
		return wasDragging
	}

	ctrl.dragAborters[colKey] = abortDrag
	ui.OnCleanup(func() {
		abortDrag()
		delete(ctrl.dragAborters, colKey)
	})

	drum.OnPressOutside(func() {
		abortDrag()
	})

	drum.OnFocusLeave(func() {
		marked = false
		abortDrag()
		sn := ctrl.snapMemo.Peek()
		if sn == nil || sn.state == nil {
			return
		}
		if idx, _, ok := sn.columnByKey(colKey); ok {
			sn.state.core.Cols[idx].ClearTypeahead()
		}
	})

	drum.ObserveInput(func(ev ui.InputEvent) {
		sn := ctrl.snapMemo.Peek()
		if sn == nil || sn.state == nil || sn.unavailable || ctrl.probe.Peek() {
			return
		}
		idx, spec, ok := sn.columnByKey(colKey)
		if !ok {
			return
		}
		switch ev.Kind {
		case ui.InputCompose:
			marked = ev.Text != ""
		case ui.InputText:
			marked = false
			if sn.readOnly {
				return
			}
			col := &sn.state.core.Cols[idx]
			if !col.AppendTypeahead(ev.Text, c.Now(), 750*time.Millisecond) {
				return
			}
			locale := reelLocale(c)
			m := &sn.state.metrics
			labels := calendarcore.ReelTypeaheadLabels{
				AMText:      m.amText,
				PMText:      m.pmText,
				MonthsShort: m.monthsShort,
				MonthsLong:  m.monthsLong,
				RelativeDayWord: func(day, today time.Time) string {
					word, _ := formatRelativeDayWord(locale, day, today)
					return word
				},
				RelativeDayFormat: func(day time.Time) string {
					return i18n.FormatDate(locale, day, i18n.DateOptions{Skeleton: "MMMEd"})
				},
			}
			if matched, ok := calendarcore.MatchTypeahead(spec, string(col.TypeBuf), sn.state.core.Draft, sn.domain, labels); ok {
				col.Shown = motion.anim.Peek()
				anchor := sn.state.core.InputAnchor(idx, sn.domain, spec)
				sn.state.core.ApplySlot(idx, sn.specs, calendarcore.NearestReelSlot(anchor, matched, spec), true, sn.domain)
				sn.state.bump()
			}
		}
	})

	drum.OnKey(func(ev ui.KeyEvent) bool {
		sn := ctrl.snapMemo.Peek()
		if sn == nil || sn.state == nil || sn.unavailable || ctrl.probe.Peek() {
			return false
		}
		if ev.Mods&(ui.Ctrl|ui.Alt|ui.Super) != 0 {
			return false
		}
		if marked {
			switch ev.Key {
			case ui.KeyEnter, ui.KeyUp, ui.KeyDown, ui.KeyLeft, ui.KeyRight, ui.KeyPageUp, ui.KeyPageDown, ui.KeyHome, ui.KeyEnd:
				return true
			}
			return false
		}
		idx, spec, ok := sn.columnByKey(colKey)
		if !ok {
			return false
		}
		col := &sn.state.core.Cols[idx]
		col.Shown = motion.anim.Peek()

		switch ev.Key {
		case ui.KeyLeft, ui.KeyRight:
			if next, ok := calendarcore.StepFocusColumn(idx, len(sn.specs), ev.Key == ui.KeyRight, sn.rtl); ok {
				sn.state.core.FocusCol = next
				nextKey := sn.specs[next].Key
				if !ctrl.colSlots.Focus(nextKey) {
					ctrl.colSlots.RequestFocus(nextKey)
				}
			}
		case ui.KeyUp, ui.KeyDown, ui.KeyPageUp, ui.KeyPageDown:
			if !sn.readOnly {
				delta := calendarcore.ReelKeyDelta(spec.PageStep, ev.Key == ui.KeyPageUp || ev.Key == ui.KeyPageDown, ev.Key == ui.KeyUp || ev.Key == ui.KeyPageUp)
				sn.state.core.StepColumn(idx, sn.specs, delta, sn.domain)
				sn.state.bump()
			}
		case ui.KeyHome, ui.KeyEnd:
			if !sn.readOnly {
				col.ClearTypeahead()
				anchor := sn.state.core.InputAnchor(idx, sn.domain, spec)
				slot := calendarcore.HomeEndSlot(spec, sn.state.core.Draft, anchor, ev.Key == ui.KeyEnd)
				sn.state.core.ApplySlot(idx, sn.specs, slot, true, sn.domain)
				sn.state.bump()
			}
		case ui.KeyEscape:
			return abortDrag()
		case ui.KeyEnter:
			if sn.readOnly {
				return false
			}
			ctrl.commit(sn.sessionGen, sn.state, sn.valueSig, sn.state.core.Draft)
		default:
			return false
		}
		return true
	})

	drum.OnScroll(func(ev ui.ScrollEvent) bool {
		sn := ctrl.snapMemo.Peek()
		if sn == nil || sn.state == nil || sn.unavailable || ctrl.probe.Peek() {
			return false
		}
		idx, _, ok := sn.columnByKey(colKey)
		if !ok {
			return false
		}
		col := &sn.state.core.Cols[idx]
		col.Shown = motion.anim.Peek()
		// Keep vertical wheel input within the reel, including in read-only mode.
		steps, consumed := col.AccumulateWheel(ev.DY, ev.Precise, sn.readOnly, c.Now(), 260*time.Millisecond, sn.rowH)
		if steps != 0 {
			sn.state.core.StepColumn(idx, sn.specs, steps, sn.domain)
			sn.state.bump()
		}
		return consumed
	})

	drum.OnPointer(func(ev ui.PointerEvent) {
		sn := ctrl.snapMemo.Peek()
		if sn == nil || sn.state == nil {
			return
		}
		idx, spec, ok := sn.columnByKey(colKey)
		if !ok {
			return
		}
		col := &sn.state.core.Cols[idx]
		_, ly, mapped := drum.WindowToLocal(ev.Window.X, ev.Window.Y)
		if !mapped {
			ly = ev.Y
		}

		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				// Any non-primary press replaces native pointer capture without
				// sending PointerCancel; abort an active primary drag cleanly.
				abortDrag()
				return
			}
			if sn.unavailable || ctrl.probe.Peek() {
				return
			}
			col.ClearTypeahead()
			col.Shown = motion.anim.Peek()
			if !sn.readOnly {
				dragActive = true
				dragState = sn.state
				dragSessionGen = sn.sessionGen
				tracker.reset(c.Now(), ly)
				sn.state.core.BeginDrag(idx, ly, sn.domain)
			}
			sn.state.core.FocusCol = idx
			drum.Focus()

		case ui.PointerMove:
			if !dragActive || dragState != sn.state || dragSessionGen != sn.sessionGen || !col.Dragging || sn.unavailable || sn.readOnly || ctrl.probe.Peek() {
				return
			}
			dy := tracker.push(c.Now(), ly)
			if rawSlot, apply := col.UpdateDrag(dy, sn.rowH); apply {
				sn.state.core.ApplySlot(idx, sn.specs, rawSlot, false, sn.domain)
			}
			motion.sync(col, sn.domain, spec, sn.state.core.Draft, sn.reduced, false)
			sn.state.bump()

		case ui.PointerRelease:
			if !dragActive || dragState != sn.state || dragSessionGen != sn.sessionGen {
				abortDrag()
				return
			}
			if ev.Button != 0 {
				// Any non-primary release drops native pointer capture; abort safely.
				abortDrag()
				return
			}
			dragActive = false
			dragState = nil
			dragSessionGen = 0
			if !col.Dragging || sn.unavailable || sn.readOnly || ctrl.probe.Peek() {
				return
			}
			if !col.DragMoved {
				if col.ShouldTapRelease(ly) {
					col.Dragging = false
					if slot, tapOK := calendarcore.TapReelSlot(motion.anim.Peek(), sn.radius, sn.rowH, ly-sn.stageH/2, spec); tapOK {
						sn.state.core.ApplySlot(idx, sn.specs, slot, true, sn.domain)
						sn.state.bump()
					}
				} else {
					col.Dragging = false
				}
				return
			}
			col.Dragging = false
			vy, ended := tracker.velocity(c.Now())
			slot := col.ComputeFlingTarget(vy, sn.rowH, ended, sn.reduced, ui.Project)
			sn.state.core.ApplySlot(idx, sn.specs, slot, true, sn.domain)
			sn.state.bump()

		case ui.PointerCancel:
			abortDrag()
		}
	})

	// Clear preedit, typeahead, and any active drag on unavailable/readOnly transitions.
	readers.WatchSnapshot(func() struct {
		unavail, ro bool
	} {
		sn := ctrl.snapMemo.Get()
		if sn == nil {
			return struct{ unavail, ro bool }{unavail: true}
		}
		return struct{ unavail, ro bool }{unavail: sn.unavailable, ro: sn.readOnly}
	}, func(next, _ struct{ unavail, ro bool }) {
		if next.unavail || next.ro {
			abortDrag()
		}
		if next.unavail {
			marked = false
		}
		if next.unavail || next.ro {
			if sn := ctrl.snapMemo.Peek(); sn != nil && sn.state != nil {
				if idx, _, ok := sn.columnByKey(colKey); ok {
					sn.state.core.Cols[idx].ClearTypeahead()
					sn.state.core.Cols[idx].WheelAcc = 0
				}
			}
		}
	})
}
