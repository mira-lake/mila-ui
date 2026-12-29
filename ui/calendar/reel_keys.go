package calendar

import (
	"math"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

func bindReelDrumInput(
	drum ui.Element,
	colKey string,
	ctrl *reelCardCtrl,
	motion *reelColumnMotion,
) {
	var marked bool
	var tracker reelDragTracker
	var dragActive bool

	abortDrag := func() bool {
		if !dragActive {
			return false
		}
		dragActive = false
		st := ctrl.state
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
	ctrl.dragRetirers[colKey] = func() { dragActive = false }
	ui.OnCleanup(func() {
		abortDrag()
		delete(ctrl.dragAborters, colKey)
		delete(ctrl.dragRetirers, colKey)
	})

	drum.OnPressOutside(func() {
		abortDrag()
	})

	drum.OnFocusLeave(func() {
		marked = false
		if !ctrl.committing {
			abortDrag()
		}
		sn := ctrl.snapMemo.Peek()
		if sn == nil || sn.state == nil {
			return
		}
		if idx, _, ok := sn.columnByKey(colKey); ok {
			sn.state.core.Cols[idx].ClearTypeahead()
		}
	})

	bindReelDrumTypeahead(drum, colKey, ctrl, motion, &marked, 750*time.Millisecond)
	bindReelDrumKeys(drum, colKey, ctrl, motion, &marked, abortDrag)
	bindReelDrumScroll(drum, colKey, ctrl, motion, 260*time.Millisecond)
	bindReelDrumPointer(drum, colKey, ctrl, motion, &tracker, &dragActive, abortDrag)

	// Clear preedit, typeahead, wheel remainder, and active drags on
	// unavailable or readOnly transitions.
	readers.WatchInt(func() int {
		sn := ctrl.snapMemo.Get()
		if sn == nil {
			return 1
		}
		bits := 0
		if sn.unavailable {
			bits |= 1
		}
		if sn.readOnly {
			bits |= 2
		}
		return bits
	}, func(next, _ int) {
		if next != 0 {
			abortDrag()
			marked = false
			if sn := ctrl.snapMemo.Peek(); sn != nil && sn.state != nil {
				if idx, _, ok := sn.columnByKey(colKey); ok {
					sn.state.core.Cols[idx].ClearTypeahead()
					sn.state.core.Cols[idx].WheelAcc = 0
				}
			}
		}
	})
}

func bindReelDrumTypeahead(
	drum ui.Element,
	colKey string,
	ctrl *reelCardCtrl,
	motion *reelColumnMotion,
	marked *bool,
	window time.Duration,
) {
	mount.ObserveInput(drum, func(ev ui.InputEvent) {
		sn := ctrl.snapMemo.Peek()
		c := ctrl.ctx.Value()
		if c == nil || sn == nil || sn.state == nil || sn.unavailable || ctrl.effDis.Peek() {
			return
		}
		idx, spec, ok := sn.columnByKey(colKey)
		if !ok {
			return
		}
		switch ev.Kind {
		case ui.InputCompose:
			if sn.readOnly {
				*marked = false
				return
			}
			*marked = ev.Text != ""
		case ui.InputText:
			*marked = false
			if sn.readOnly {
				return
			}
			col := &sn.state.core.Cols[idx]
			if !col.AppendTypeahead(ev.Text, c.Now(), window) {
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
			draft := sn.state.core.Draft
			origin := draft
			if spec.Kind < calendarcore.ReelColHour {
				origin = col.TypeaheadDraft(draft)
				if spec.Kind != calendarcore.ReelColCalendarDay {
					draft = origin
				}
			}
			if matched, ok := calendarcore.MatchTypeahead(spec, string(col.TypeBuf), draft, sn.domain, labels); ok {
				col.Shown = motion.anim.Peek()
				anchor := sn.state.core.InputAnchor(idx, sn.domain, spec)
				slot := calendarcore.NearestReelSlot(anchor, matched, spec)
				ctrl.lastEdited = colKey
				sn.state.core.ApplySlotFrom(idx, sn.specs, slot, origin, sn.domain)
				sn.state.bump()
			}
		}
	})
}

func bindReelDrumKeys(
	drum ui.Element,
	colKey string,
	ctrl *reelCardCtrl,
	motion *reelColumnMotion,
	marked *bool,
	abortDrag func() bool,
) {
	drum.OnKey(func(ev ui.KeyEvent) bool {
		sn := ctrl.snapMemo.Peek()
		if sn == nil || sn.state == nil || sn.unavailable || ctrl.effDis.Peek() {
			return false
		}
		if ev.Mods&(ui.Ctrl|ui.Alt|ui.Super) != 0 {
			return false
		}
		if *marked {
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
				opts := ui.FocusOptions{FocusVisible: true}
				if !ctrl.colSlots.Focus(nextKey, opts) {
					ctrl.colSlots.RequestFocus(nextKey, opts)
				}
			}
		case ui.KeyUp, ui.KeyDown, ui.KeyPageUp, ui.KeyPageDown:
			if !sn.readOnly {
				delta := calendarcore.ReelKeyDelta(spec.PageStep, ev.Key == ui.KeyPageUp || ev.Key == ui.KeyPageDown, ev.Key == ui.KeyUp || ev.Key == ui.KeyPageUp)
				ctrl.lastEdited = colKey
				sn.state.core.StepColumn(idx, sn.specs, delta, sn.domain)
				sn.state.bump()
			}
		case ui.KeyHome, ui.KeyEnd:
			if !sn.readOnly {
				col.ClearTypeahead()
				anchor := sn.state.core.InputAnchor(idx, sn.domain, spec)
				slot := calendarcore.HomeEndSlot(spec, sn.state.core.Draft, anchor, ev.Key == ui.KeyEnd)
				ctrl.lastEdited = colKey
				sn.state.core.ApplySlot(idx, sn.specs, slot, true, sn.domain)
				sn.state.bump()
			}
		case ui.KeyEscape:
			return abortDrag()
		case ui.KeyEnter:
			if sn.readOnly {
				return false
			}
			ctrl.commit(sn.state.core.Draft)
		default:
			return false
		}
		return true
	})
}

func bindReelDrumScroll(
	drum ui.Element,
	colKey string,
	ctrl *reelCardCtrl,
	motion *reelColumnMotion,
	window time.Duration,
) {
	drum.OnScroll(func(ev ui.ScrollEvent) bool {
		sn := ctrl.snapMemo.Peek()
		c := ctrl.ctx.Value()
		if c == nil || sn == nil || sn.state == nil || sn.unavailable || ctrl.effDis.Peek() {
			return false
		}
		idx, _, ok := sn.columnByKey(colKey)
		if !ok {
			return false
		}
		col := &sn.state.core.Cols[idx]
		col.Shown = motion.anim.Peek()
		// Keep vertical wheel input within the reel, including in read-only mode.
		steps, consumed := col.AccumulateWheel(ev.DY, ev.Precise, sn.readOnly, c.Now(), window, sn.rowH)
		if steps != 0 {
			ctrl.lastEdited = colKey
			sn.state.core.StepColumn(idx, sn.specs, steps, sn.domain)
			sn.state.bump()
		}
		return consumed
	})
}

func bindReelDrumPointer(
	drum ui.Element,
	colKey string,
	ctrl *reelCardCtrl,
	motion *reelColumnMotion,
	tracker *reelDragTracker,
	dragActive *bool,
	abortDrag func() bool,
) {
	var pressX float32
	var tapOutOfRange bool

	drum.OnPointer(func(ev ui.PointerEvent) {
		sn := ctrl.snapMemo.Peek()
		c := ctrl.ctx.Value()
		if c == nil || sn == nil || sn.state == nil {
			return
		}
		idx, spec, ok := sn.columnByKey(colKey)
		if !ok {
			return
		}
		col := &sn.state.core.Cols[idx]
		lx, ly, mapped := drum.WindowToLocal(ev.Window.X, ev.Window.Y)
		if !mapped {
			lx, ly = ev.X, ev.Y
		}

		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				// Any non-primary press replaces native pointer capture without
				// sending PointerCancel; abort an active primary drag cleanly.
				abortDrag()
				return
			}
			if sn.unavailable || ctrl.effDis.Peek() {
				return
			}
			col.ClearTypeahead()
			col.Shown = motion.anim.Peek()
			if !sn.readOnly {
				*dragActive = true
				pressX = lx
				tapOutOfRange = false
				tracker.reset(c.Now(), ly)
				sn.state.core.BeginDrag(idx, ly, sn.domain)
			}
			sn.state.core.FocusCol = idx
			drum.Focus()

		case ui.PointerMove:
			if !*dragActive || !col.Dragging || sn.unavailable || sn.readOnly || ctrl.effDis.Peek() {
				return
			}
			if !col.DragMoved && !tapOutOfRange {
				dx, dyTotal := lx-pressX, ly-col.PressY
				if dx*dx+dyTotal*dyTotal > calendarcore.ReelDragThreshold*calendarcore.ReelDragThreshold {
					tapOutOfRange = true
				}
			}
			if !col.DragMoved {
				col.SyncDragBase(motion.anim.Peek())
			}
			dy := tracker.push(c.Now(), ly)
			prevDraft := sn.state.core.Draft
			trackSlot := false
			if rawSlot, apply := col.UpdateDrag(dy, sn.rowH); apply {
				ctrl.lastEdited = colKey
				trackSlot = sn.domain.Constraints.DisabledDate != nil && (!col.HasDragRawSlot || col.LastDragRawSlot != rawSlot)
				sn.state.core.PreviewSlot(idx, sn.specs, rawSlot, sn.domain, ctrl.resolvePreview)
			}
			if trackSlot || !calendarcore.SameWallMoment(prevDraft, sn.state.core.Draft) {
				sn.state.bump()
			} else if col.DragMoved {
				motion.sync(col, sn.domain, spec, sn.state.core.Draft, sn.reduced, false)
			}

		case ui.PointerRelease:
			if !*dragActive {
				abortDrag()
				return
			}
			if ev.Button != 0 {
				// Any non-primary release drops native pointer capture; abort safely.
				abortDrag()
				return
			}
			*dragActive = false
			if !col.Dragging || sn.unavailable || sn.readOnly || ctrl.effDis.Peek() {
				return
			}
			if !col.DragMoved {
				col.Dragging = false
				lb := drum.LayoutBounds()
				inDrum := lx >= 0 && ly >= 0 && lx <= lb.W && ly <= lb.H
				inX := math.Abs(float64(lx-pressX)) <= float64(calendarcore.ReelDragThreshold)
				if !tapOutOfRange && inDrum && inX && col.ShouldTapRelease(ly) {
					if slot, tapOK := calendarcore.TapReelSlot(motion.anim.Peek(), sn.radius, sn.rowH, ly-sn.stageH/2, spec); tapOK {
						ctrl.lastEdited = colKey
						sn.state.core.ApplySlot(idx, sn.specs, slot, true, sn.domain)
						sn.state.bump()
						return
					}
				}
				if motion.settledSig.Peek() {
					if canon, snapped := calendarcore.CanonicalCyclicTarget(motion.anim.Peek(), col.Target, spec.Count, spec.Cyclic, true); snapped {
						col.Target = canon
						col.Shown = canon
						motion.jumpAtRest(canon)
					}
					ctrl.tryAnnounce()
				}
				return
			}
			prevDraft := sn.state.core.Draft
			vy, ended := tracker.velocity(c.Now())
			slot := col.ComputeFlingTarget(vy, sn.rowH, ended, sn.reduced, ui.Project)
			ctrl.lastEdited = colKey
			sn.state.core.ReleaseDrag(idx, sn.specs, slot, sn.domain)
			if !calendarcore.SameWallMoment(prevDraft, sn.state.core.Draft) {
				sn.state.bump()
			} else {
				motion.sync(col, sn.domain, spec, sn.state.core.Draft, sn.reduced, false)
				if motion.settledSig.Peek() {
					ctrl.tryAnnounce()
				}
			}

		case ui.PointerCancel:
			abortDrag()
		}
	})
}
