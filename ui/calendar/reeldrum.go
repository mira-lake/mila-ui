package calendar

import (
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

var (
	reelStageBase = s.Of(
		s.Width(s.Fill),
		s.Overflow(s.Clip),
	)
	reelReelsRowBase = s.Of(
		s.Direction(s.Horizontal),
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Justify(s.Center),
		s.Align(s.Center),
		s.Gap(0),
	)
	reelDrumBase = s.Of(
		s.NoShrink(true),
	)
	reelColonBoxBase = s.Of(
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	reelKeysRelative24    = []string{"day", "hour", "minute"}
	reelKeysRelative12    = []string{"day", "hour", "minute", "period"}
	reelKeysCalendarMDY24 = []string{"month", "day", "year", "hour", "minute"}
	reelKeysCalendarMDY12 = []string{"month", "day", "year", "hour", "minute", "period"}
	reelKeysCalendarYMD24 = []string{"year", "month", "day", "hour", "minute"}
	reelKeysCalendarYMD12 = []string{"year", "month", "day", "hour", "minute", "period"}
	reelKeysTime24        = []string{"hour", "minute"}
	reelKeysTime12        = []string{"hour", "minute", "period"}
)

func reelColumnKeysFor(d calendarcore.ReelDomain) []string {
	switch d.Layout {
	case calendarcore.ReelCalendar:
		if d.YMDOrder {
			if d.TwentyFour {
				return reelKeysCalendarYMD24
			}
			return reelKeysCalendarYMD12
		}
		if d.TwentyFour {
			return reelKeysCalendarMDY24
		}
		return reelKeysCalendarMDY12
	case calendarcore.ReelTime:
		if d.TwentyFour {
			return reelKeysTime24
		}
		return reelKeysTime12
	default:
		if d.TwentyFour {
			return reelKeysRelative24
		}
		return reelKeysRelative12
	}
}

type reelDrumMeta struct {
	label    string
	value    string
	width    float32
	height   float32
	lo, hi   float64
	idx      int
	paintSig uint64
	disabled bool
	readOnly bool
	unavail  bool
	radius   float32
	hasCol   bool
}

func reelStamp(vals ...uint64) uint64 {
	h := stampInit()
	for _, v := range vals {
		h = stampUint64(h, v)
	}
	return h
}

func dateColumnPaintSig(sn *reelCardSnap, spec calendarcore.ReelColSpec, centerSlot int) uint64 {
	switch spec.Kind {
	case calendarcore.ReelColRelativeDay, calendarcore.ReelColMonth, calendarcore.ReelColCalendarDay, calendarcore.ReelColYear:
	default:
		return 0
	}
	p := sn.domain
	var dimMask uint64
	if spec.Kind != calendarcore.ReelColYear && spec.Count > 0 {
		for k := -5; k <= 5; k++ {
			slot := centerSlot + k
			var idx int
			if spec.Cyclic {
				idx = calendarcore.ModFloor(slot, spec.Count)
			} else {
				if slot < 0 || slot >= spec.Count {
					continue
				}
				idx = slot
			}
			var dimmed bool
			switch spec.Kind {
			case calendarcore.ReelColRelativeDay:
				_, dimmed, _ = p.RelativeDaySlot(idx)
			case calendarcore.ReelColMonth:
				dimmed = p.MonthDimmed(sn.draft, idx)
			case calendarcore.ReelColCalendarDay:
				_, dimmed = p.CalendarDayEntry(sn.draft, idx)
			}
			if dimmed {
				dimMask |= 1 << uint(k+5)
			}
		}
	}
	return reelStamp(
		sn.consGen,
		uint64(calendarcore.DateNumber(p.Today)),
		uint64(calendarcore.DateNumber(p.MinDay)),
		uint64(calendarcore.DateNumber(p.MaxDay)),
		uint64(calendarcore.DateNumber(p.Constraints.Min)),
		uint64(calendarcore.DateNumber(p.Constraints.Max)),
		dimMask,
	)
}

func (ctrl *reelCardCtrl) renderStage() {
	stage := ui.Box().BaseStyle(reelStageBase).Style(s.Dynamic(func() s.Attr {
		sn := ctrl.snapMemo.Get()
		if sn == nil {
			return s.Attr{}
		}
		return s.Height(sn.stageH)
	}))
	attachReelLensDraw(stage, ctrl.tokens, ctrl.snapMemo)

	stageInit := false
	readers.WatchUint64(func() uint64 {
		var rh float32
		if sn := ctrl.snapMemo.Get(); sn != nil {
			rh = sn.rowH
		}
		return reelStamp(paintutil.TokenStamp(ctrl.tokens.Get()), uint64(math.Float32bits(rh)))
	}, func(_, _ uint64) {
		if stageInit && stage.Valid() {
			stage.Repaint()
		}
		stageInit = true
	})

	columnKeysMemo := ui.NewMemoFunc(func() []string {
		sn := ctrl.snapMemo.Get()
		if sn == nil || len(sn.specs) == 0 {
			return nil
		}
		return reelColumnKeysFor(sn.domain)
	}, slices.Equal)

	stage.Children(func() {
		ui.Row().BaseStyle(reelReelsRowBase).Children(func() {
			mount.ForStrings(columnKeysMemo.Get, func(k string) { ctrl.renderColumnItem(k) })
		})
	})
}

func (ctrl *reelCardCtrl) mountColumnMotion(colKey string) *reelColumnMotion {
	sn0 := ctrl.snapMemo.Peek()
	var initTarget float32
	if sn0 != nil && sn0.state != nil {
		if idx, _, ok := sn0.columnByKey(colKey); ok {
			initTarget = sn0.state.core.Cols[idx].Target
		}
	}
	m := newReelColumnMotion(initTarget, func(cm *reelColumnMotion) {
		sn := ctrl.snapMemo.Peek()
		if sn != nil && sn.state != nil {
			if idx, spec, ok := sn.columnByKey(colKey); ok {
				col := &sn.state.core.Cols[idx]
				if !col.Dragging {
					if canon, snapped := calendarcore.CanonicalCyclicTarget(cm.anim.Peek(), col.Target, spec.Count, spec.Cyclic, true); snapped {
						col.Target = canon
						col.Shown = canon
						cm.jumpAtRest(canon)
					}
				}
			}
		}
		ctrl.tryAnnounce()
	})
	ctrl.motions[colKey] = m
	ui.OnCleanup(func() {
		if ctrl.motions[colKey] == m {
			delete(ctrl.motions, colKey)
		}
	})
	return m
}

func (ctrl *reelCardCtrl) buildDrumMetaMemo(colKey string, colMotion *reelColumnMotion) ui.Reader[reelDrumMeta] {
	var animSlotMemo *ui.Memo[int]
	if colMotion != nil && (colKey == "day" || colKey == "month") {
		animSlotMemo = ui.NewMemo(func() int {
			v := colMotion.anim.Get()
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
				return 0
			}
			return int(math.Round(float64(v)))
		})
	}
	return readers.MemoFunc(func() reelDrumMeta {
		sn := ctrl.snapMemo.Get()
		tok := ctrl.tokens.Get()
		c := ctrl.ctx.Value()
		if sn == nil || sn.state == nil || c == nil {
			return reelDrumMeta{radius: tok.Radius.Control, disabled: true, unavail: true}
		}
		idx, spec, ok := sn.columnByKey(colKey)
		if !ok {
			return reelDrumMeta{radius: tok.Radius.Control, disabled: true, unavail: true}
		}
		entryIdx := sn.domain.IndexFor(sn.draft, spec.Kind)
		centerSlot := entryIdx
		// Before a pending jump, the animation still uses the previous origin.
		if colMotion != nil && !sn.state.core.Cols[idx].ForceJump {
			if animSlotMemo != nil {
				centerSlot = spec.SlotBase + animSlotMemo.Get()
			} else {
				centerSlot = spec.SlotBase + int(math.Round(float64(colMotion.anim.Peek())))
			}
		}
		val, _ := reelEntry(c, sn.domain, spec, &sn.state.metrics, sn.draft, entryIdx)
		lo, hi := calendarcore.ColumnBoundsRange(spec, sn.draft)
		return reelDrumMeta{
			label:    spec.Label,
			value:    val,
			width:    spec.Width,
			height:   sn.stageH,
			lo:       float64(lo),
			hi:       float64(hi),
			idx:      entryIdx,
			paintSig: dateColumnPaintSig(sn, spec, centerSlot),
			disabled: sn.disabled,
			readOnly: sn.readOnly,
			unavail:  sn.unavailable,
			radius:   tok.Radius.Control,
			hasCol:   true,
		}
	}, func(a, b reelDrumMeta) bool { return a == b })
}

func (ctrl *reelCardCtrl) renderColumnItem(colKey string) {
	colMotion := ctrl.mountColumnMotion(colKey)

	// Optional gap before Hour when preceded by a date column.
	showDateGap := ui.NewMemo(func() bool {
		sn := ctrl.snapMemo.Get()
		if sn == nil || sn.dateTimeGap <= 0 {
			return false
		}
		idx, spec, ok := sn.columnByKey(colKey)
		return ok && spec.Kind == calendarcore.ReelColHour && idx > 0
	})
	ui.Show(showDateGap, func() {
		ui.Box().AccessHidden(true).Style(s.Dynamic(func() s.Attr {
			sn := ctrl.snapMemo.Get()
			if sn == nil {
				return s.Attr{}
			}
			return s.Of(s.Width(sn.dateTimeGap), s.Height(sn.rowH), s.NoShrink(true))
		}))
	})

	metaMemo := ctrl.buildDrumMetaMemo(colKey, colMotion)

	drum := ui.Box().
		BaseStyle(reelDrumBase).
		Focusable().
		FocusRing(false).
		Role(ui.RoleStepper).
		Label(func() string { return metaMemo.Get().label }).
		Value(func() string { return metaMemo.Get().value }).
		Step(1).
		Disabled(func() bool { return metaMemo.Get().disabled }).
		IgnoreInput(func() bool { return metaMemo.Get().disabled }).
		ReadOnly(func() bool { return metaMemo.Get().readOnly }).
		DimDisabled(false)

	drum.Style(s.Dynamic(func() s.Attr {
		m := metaMemo.Get()
		var cur s.Attr
		if !m.unavail && !m.readOnly && !m.disabled {
			cur = s.Cursor(s.CursorPointer)
		}
		return s.Of(
			s.Width(m.width),
			s.Height(m.height),
			s.Radius(m.radius),
			cur,
		)
	}))

	ctrl.colSlots.Bind(colKey, drum)

	// Keep accessibility Range(lo, hi, now) updated cleanly when dynamic day counts change (28/29/30/31).
	readers.WatchUint64(func() uint64 {
		m := metaMemo.Get()
		return reelStamp(math.Float64bits(m.lo), math.Float64bits(m.hi), uint64(m.idx))
	}, func(_, _ uint64) {
		if drum.Valid() {
			m := metaMemo.Peek()
			drum.Range(m.lo, m.hi, float64(m.idx))
		}
	})

	// Synchronize spring / jump motion on state, availability, or reduced-motion changes.
	readers.WatchSnapshot(ctrl.snapMemo.Get, func(sn, _ *reelCardSnap) {
		if sn == nil || sn.state == nil {
			return
		}
		idx, spec, ok := sn.columnByKey(colKey)
		if !ok {
			return
		}
		colMotion.sync(&sn.state.core.Cols[idx], sn.domain, spec, sn.draft, sn.reduced, sn.unavailable)
		if sn.state.core.RequestFocus && sn.state.core.FocusCol == idx && !sn.unavailable {
			sn.state.core.RequestFocus = false
			if !ctrl.colSlots.Focus(colKey) {
				ctrl.colSlots.RequestFocus(colKey)
			}
		}
		if colMotion.settledSig.Peek() {
			ctrl.tryAnnounce()
		}
	})

	bindReelDrumInput(drum, colKey, ctrl, colMotion)
	if ctrl.popupAction == nil {
		mount.IgnoreInheritedRepeat(drum)
	}
	attachReelDrumDraw(drum, colKey, ctrl, colMotion)
	ctrl.watchDrumRepaint(drum, metaMemo, colMotion)
	ctrl.renderColumnColon(colKey)
}

func (ctrl *reelCardCtrl) watchDrumRepaint(drum ui.Element, metaMemo ui.Reader[reelDrumMeta], colMotion *reelColumnMotion) {
	// Split high-frequency animation position from lower-frequency metadata and
	// theme state using typed watchers to keep animation frames allocation-free.
	animReady := false
	readers.WatchUint64(func() uint64 {
		return uint64(canonicalFloat32Bits(colMotion.anim.Get()))
	}, func(_, _ uint64) {
		if !animReady {
			animReady = true
			return
		}
		if drum.Valid() {
			drum.Repaint()
		}
	})

	staticReady := false
	var prevStatic, nextStatic struct {
		stamp  uint64
		accent s.Color
	}
	readers.Watch(func() bool {
		sn := ctrl.snapMemo.Get()
		m := metaMemo.Get()
		h := stampInit()
		h = stampUint64(h, paintutil.TokenStamp(ctrl.tokens.Get()))
		if c := ctrl.ctx.Value(); c != nil {
			h = stampString(h, c.Locale())
		}
		var accent s.Color
		if sn != nil {
			h = stampBool(h, sn.rtl)
			accent = sn.accent
			h = stampUint64(h, uint64(sn.draft.Unix()))
		}
		h = stampBool(h, drum.FocusVisible())
		h = stampBool(h, m.disabled)
		h = stampBool(h, m.readOnly)
		h = stampBool(h, m.unavail)
		h = stampBool(h, m.hasCol)
		h = stampUint64(h, uint64(m.idx))
		h = stampUint64(h, m.paintSig)
		h = stampUint64(h, uint64(canonicalFloat32Bits(m.width)))
		h = stampUint64(h, uint64(canonicalFloat32Bits(m.height)))
		h = stampUint64(h, uint64(canonicalFloat32Bits(m.radius)))
		nextStatic.stamp = h
		nextStatic.accent = accent
		return staticReady && nextStatic == prevStatic
	}, func() {
		prevStatic = nextStatic
		if !staticReady {
			staticReady = true
			return
		}
		if drum.Valid() {
			drum.Repaint()
		}
	})
}

func (ctrl *reelCardCtrl) renderColumnColon(colKey string) {
	// Optional ":" separator between Hour and Minute.
	showColon := ui.NewMemo(func() bool {
		sn := ctrl.snapMemo.Get()
		if sn == nil || sn.colonW <= 0 {
			return false
		}
		idx, spec, ok := sn.columnByKey(colKey)
		return ok && spec.Kind == calendarcore.ReelColHour && idx+1 < len(sn.specs) && sn.specs[idx+1].Kind == calendarcore.ReelColMinute
	})
	ui.Show(showColon, func() {
		ui.Box().BaseStyle(reelColonBoxBase).AccessHidden(true).Style(s.Dynamic(func() s.Attr {
			sn := ctrl.snapMemo.Get()
			if sn == nil {
				return s.Attr{}
			}
			return s.Of(s.Width(sn.colonW), s.Height(sn.rowH))
		})).Children(func() {
			ui.Text(":").Style(
				s.FontWeight(s.Medium),
				s.FontFeatures("tnum"),
				s.SingleLine(true),
				s.FontSize(func() float32 {
					if sn := ctrl.snapMemo.Get(); sn != nil {
						return sn.fontSize
					}
					return ctrl.tokens.Get().Typography.Body
				}),
				s.TextColor(func() s.Color {
					tok := ctrl.tokens.Get()
					if sn := ctrl.snapMemo.Get(); sn != nil && sn.disabled {
						return tok.Disabled.Text
					}
					return tok.Text.Primary
				}),
			)
		})
	})
}
