package calendar

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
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
)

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
	readers.WatchSnapshot(func() struct {
		tok  any
		rowH float32
	} {
		sn := ctrl.snapMemo.Get()
		var rh float32
		if sn != nil {
			rh = sn.rowH
		}
		return struct {
			tok  any
			rowH float32
		}{tok: ctrl.tokens.Get(), rowH: rh}
	}, func(_, _ struct {
		tok  any
		rowH float32
	}) {
		if stageInit && stage.Valid() {
			stage.Repaint()
		}
		stageInit = true
	})

	colKeysMemo := ui.NewMemoFunc(func() []string {
		sn := ctrl.snapMemo.Get()
		if sn == nil || len(sn.specs) == 0 {
			return nil
		}
		keys := make([]string, len(sn.specs))
		for i, sp := range sn.specs {
			keys[i] = sp.Key
		}
		return keys
	}, slices.Equal)

	stage.Children(func() {
		ui.Row().BaseStyle(reelReelsRowBase).Children(func() {
			ui.For(colKeysMemo, func(k string) string { return k }, func(k string) {
				ctrl.renderColumnItem(k)
			})
		})
	})
}

func (ctrl *reelCardCtrl) renderColumnItem(colKey string) {
	c := ctrl.c
	sn0 := ctrl.snapMemo.Peek()
	var initTarget float32
	if sn0 != nil && sn0.state != nil {
		if idx, _, ok := sn0.columnByKey(colKey); ok {
			initTarget = sn0.state.core.Cols[idx].Target
		}
	}

	motion := newReelColumnMotion(initTarget, func(m *reelColumnMotion) {
		sn := ctrl.snapMemo.Peek()
		if sn != nil && sn.state != nil {
			if idx, spec, ok := sn.columnByKey(colKey); ok {
				col := &sn.state.core.Cols[idx]
				if !col.Dragging {
					if canon, snapped := calendarcore.CanonicalCyclicTarget(m.anim.Peek(), col.Target, spec.Count, spec.Cyclic, true); snapped {
						col.Target = canon
						col.Shown = canon
						m.jumpAtRest(canon)
					}
				}
			}
		}
		ctrl.tryAnnounce()
	})
	ctrl.motions[colKey] = motion
	ui.OnCleanup(func() {
		if ctrl.motions[colKey] == motion {
			delete(ctrl.motions, colKey)
		}
	})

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

	type drumMeta struct {
		label    string
		value    string
		width    float32
		height   float32
		lo, hi   float64
		idx      int
		disabled bool
		readOnly bool
		unavail  bool
		radius   float32
		hasCol   bool
	}
	metaMemo := ui.NewMemo(func() drumMeta {
		sn := ctrl.snapMemo.Get()
		tok := ctrl.tokens.Get()
		if sn == nil || sn.state == nil {
			return drumMeta{radius: tok.Radius.Control, disabled: true, unavail: true}
		}
		_, spec, ok := sn.columnByKey(colKey)
		if !ok {
			return drumMeta{radius: tok.Radius.Control, disabled: true, unavail: true}
		}
		entryIdx := sn.domain.IndexFor(sn.draft, spec.Kind)
		val, _ := reelEntry(c, sn.domain, spec, &sn.state.metrics, sn.draft, entryIdx)
		lo, hi := calendarcore.ColumnBoundsRange(spec, sn.draft)
		return drumMeta{
			label:    spec.Label,
			value:    val,
			width:    spec.Width,
			height:   sn.stageH,
			lo:       float64(lo),
			hi:       float64(hi),
			idx:      entryIdx,
			disabled: sn.disabled,
			readOnly: sn.readOnly,
			unavail:  sn.unavailable,
			radius:   tok.Radius.Control,
			hasCol:   true,
		}
	})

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
	type rangeSnap struct {
		lo, hi float64
		idx    int
	}
	readers.WatchSnapshot(func() rangeSnap {
		m := metaMemo.Get()
		return rangeSnap{lo: m.lo, hi: m.hi, idx: m.idx}
	}, func(next, _ rangeSnap) {
		if drum.Valid() {
			drum.Range(next.lo, next.hi, float64(next.idx))
		}
	})

	// Synchronize spring / jump motion on state, availability, or reduced-motion changes.
	ui.Watch(func() *reelCardSnap {
		return ctrl.snapMemo.Get()
	}, func(sn, _ *reelCardSnap) {
		if sn == nil || sn.state == nil {
			return
		}
		idx, spec, ok := sn.columnByKey(colKey)
		if !ok {
			return
		}
		motion.sync(&sn.state.core.Cols[idx], sn.domain, spec, sn.draft, sn.reduced, sn.unavailable)
		if sn.state.core.RequestFocus && sn.state.core.FocusCol == idx && !sn.unavailable {
			sn.state.core.RequestFocus = false
			if !ctrl.colSlots.Focus(colKey) {
				ctrl.colSlots.RequestFocus(colKey)
			}
		}
		if motion.settledSig.Peek() {
			ctrl.tryAnnounce()
		}
	})

	bindReelDrumInput(c, drum, colKey, ctrl, motion)
	attachReelDrumDraw(c, drum, colKey, ctrl, motion)

	// Pure-paint repaint trigger: steady animation frames only update motion.anim,
	// triggering drum.Repaint() with zero layout or element churn.
	type drumPaintWatch struct {
		pos      float32
		tok      any
		focusVis bool
		meta     drumMeta
		rtl      bool
		accent   s.Color
		draft    int64
	}
	drumPaintInit := false
	readers.WatchSnapshot(func() drumPaintWatch {
		sn := ctrl.snapMemo.Get()
		var rtl bool
		var acc s.Color
		var draftUnix int64
		if sn != nil {
			rtl = sn.rtl
			acc = sn.accent
			draftUnix = sn.draft.Unix()
		}
		return drumPaintWatch{
			pos:      motion.anim.Get(),
			tok:      ctrl.tokens.Get(),
			focusVis: drum.FocusVisible(),
			meta:     metaMemo.Get(),
			rtl:      rtl,
			accent:   acc,
			draft:    draftUnix,
		}
	}, func(_, _ drumPaintWatch) {
		if drumPaintInit && drum.Valid() {
			drum.Repaint()
		}
		drumPaintInit = true
	})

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
			ui.Text(":").Style(s.Dynamic(func() s.Attr {
				tok := ctrl.tokens.Get()
				sn := ctrl.snapMemo.Get()
				fs := float32(15)
				clr := tok.Text.Primary
				if sn != nil {
					fs = sn.fontSize
					if sn.disabled {
						clr = tok.Disabled.Text
					}
				}
				return s.Of(
					s.FontSize(fs),
					s.FontWeight(s.Medium),
					s.FontFeatures("tnum"),
					s.TextColor(clr),
					s.SingleLine(true),
				)
			}))
		})
	})
}
