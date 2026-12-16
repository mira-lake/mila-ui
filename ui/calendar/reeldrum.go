package calendar

import (
	"math"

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
)

type reelDrumMeta struct {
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

func reelStamp(vals ...uint64) uint64 {
	const (
		offset64 = 14695981039346656037
		prime64  = 1099511628211
	)
	h := uint64(offset64)
	for _, v := range vals {
		h ^= v
		h *= prime64
	}
	return h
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

	columnKeys := func() []string {
		sn := ctrl.snapMemo.Get()
		if sn == nil || len(sn.specs) == 0 {
			return nil
		}
		keys := make([]string, len(sn.specs))
		for i, sp := range sn.specs {
			keys[i] = sp.Key
		}
		return keys
	}

	stage.Children(func() {
		ui.Row().BaseStyle(reelReelsRowBase).Children(func() {
			mount.ForStrings(columnKeys, func(k string) { ctrl.renderColumnItem(k) })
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

func (ctrl *reelCardCtrl) buildDrumMetaMemo(colKey string) *ui.Memo[*reelDrumMeta] {
	return ui.NewMemoFunc(func() *reelDrumMeta {
		sn := ctrl.snapMemo.Get()
		tok := ctrl.tokens.Get()
		c := ctrl.ctx.Value()
		if sn == nil || sn.state == nil || c == nil {
			return &reelDrumMeta{radius: tok.Radius.Control, disabled: true, unavail: true}
		}
		_, spec, ok := sn.columnByKey(colKey)
		if !ok {
			return &reelDrumMeta{radius: tok.Radius.Control, disabled: true, unavail: true}
		}
		entryIdx := sn.domain.IndexFor(sn.draft, spec.Kind)
		val, _ := reelEntry(c, sn.domain, spec, &sn.state.metrics, sn.draft, entryIdx)
		lo, hi := calendarcore.ColumnBoundsRange(spec, sn.draft)
		return &reelDrumMeta{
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
	}, func(a, b *reelDrumMeta) bool { return *a == *b })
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

	metaMemo := ctrl.buildDrumMetaMemo(colKey)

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
	attachReelDrumDraw(drum, colKey, ctrl, colMotion)
	ctrl.watchDrumRepaint(drum, metaMemo, colMotion)
	ctrl.renderColumnColon(colKey)
}

func (ctrl *reelCardCtrl) watchDrumRepaint(drum ui.Element, metaMemo *ui.Memo[*reelDrumMeta], colMotion *reelColumnMotion) {
	// Pure-paint repaint trigger: steady animation frames only update colMotion.anim,
	// triggering drum.Repaint() with zero layout or element churn.
	paintutil.RepaintOn(func() any {
		sn := ctrl.snapMemo.Get()
		m := metaMemo.Get()
		var locale string
		if c := ctrl.ctx.Value(); c != nil {
			locale = c.Locale()
		}
		var rtl bool
		var acc s.Color
		var draftUnix int64
		if sn != nil {
			rtl = sn.rtl
			acc = sn.accent
			draftUnix = sn.draft.Unix()
		}
		return struct {
			anim      uint32
			tokStamp  uint64
			locale    string
			rtl       bool
			focusVis  bool
			disabled  bool
			readOnly  bool
			unavail   bool
			hasCol    bool
			acc       s.Color
			draftUnix int64
			idx       int
			width     uint32
			height    uint32
			radius    uint32
		}{
			anim:      canonicalFloat32Bits(colMotion.anim.Get()),
			tokStamp:  paintutil.TokenStamp(ctrl.tokens.Get()),
			locale:    locale,
			rtl:       rtl,
			focusVis:  drum.FocusVisible(),
			disabled:  m.disabled,
			readOnly:  m.readOnly,
			unavail:   m.unavail,
			hasCol:    m.hasCol,
			acc:       acc,
			draftUnix: draftUnix,
			idx:       m.idx,
			width:     canonicalFloat32Bits(m.width),
			height:    canonicalFloat32Bits(m.height),
			radius:    canonicalFloat32Bits(m.radius),
		}
	}, drum)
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
