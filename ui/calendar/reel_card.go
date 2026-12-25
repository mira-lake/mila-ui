package calendar

import (
	"fmt"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type reelCardSnap struct {
	state         *DateReelState
	valueSig      *ui.Signal[time.Time]
	value         time.Time
	now           time.Time
	domain        calendarcore.ReelDomain
	draft         time.Time
	specs         []calendarcore.ReelColSpec
	cardMaxW      float32
	estW          float32
	pad           float32
	contentW      float32
	compact       bool
	shortViewport bool
	rowH          float32
	stageH        float32
	radius        float32
	fontSize      float32
	dateTimeGap   float32
	colonW        float32
	disabled      bool
	readOnly      bool
	reduced       bool
	unavailable   bool
	canConfirm    bool
	showCancel    bool
	rtl           bool
	headline      string
	detail        string
	accent        s.Color
	presets       []DateReelPreset
}

func (sn *reelCardSnap) columnByKey(key string) (int, calendarcore.ReelColSpec, bool) {
	for i, sp := range sn.specs {
		if sp.Key == key {
			return i, sp, true
		}
	}
	return -1, calendarcore.ReelColSpec{}, false
}

type reelCardCtrl struct {
	ctx             weak.Pointer[ui.Context]
	alive           *bool
	root            ui.Element
	tokens          ui.Reader[*theme.Tokens]
	rtlReader       ui.Reader[bool]
	reduceRead      ui.Reader[bool]
	state           *DateReelState
	valueSig        *ui.Signal[time.Time]
	effDis          ui.Reader[bool]
	popupAction     func() bool
	popupCommit     func() bool
	onConfirm       func(time.Time)
	onCancel        func()
	titleProp       prop.Text
	labelMemo       *ui.Memo[string]
	confirmTextMemo *ui.Memo[string]
	cancelTextMemo  *ui.Memo[string]
	colSlots        handlepool.Slots[string]
	motions         map[string]*reelColumnMotion
	dragAborters    map[string]func() bool
	snapMemo        ui.Reader[*reelCardSnap]
}

func (ctrl *reelCardCtrl) abortAllDrags() {
	for _, fn := range ctrl.dragAborters {
		if fn != nil {
			fn()
		}
	}
}

func observeReelDisabled(root ui.Element) ui.Reader[bool] {
	eff := paintutil.EffectiveDisabled(root)
	probe := paintutil.DisabledProbe(root)
	alive := mount.Alive()
	checkSync := func(painted bool) bool {
		if !*alive || !root.Valid() {
			return true
		}
		if probe.Valid() {
			if !paintutil.DisabledNow(root, probe) {
				return false
			}
			_, _, rootOK := root.WindowToLocal(0, 0)
			if rootOK {
				return true
			}
		}
		return painted
	}
	return readers.Pair[bool]{
		Read: func() bool {
			return checkSync(eff.Get())
		},
		Sample: func() bool {
			return checkSync(eff.Peek())
		},
	}
}

func dateReelCard(state *DateReelState, value *ui.Signal[time.Time], o DateReelOptions, fixedWidth ui.Reader[float32], popupAction func() bool, popupCommit func() bool) ui.Element {
	c := ui.Current()
	ctx := weak.Make(c)
	if state == nil {
		state = &DateReelState{}
	}

	root := ui.Column().Role(ui.RoleGroup)
	tokens := paintutil.ObserveTheme(root)
	effDis := observeReelDisabled(root)
	reduceReader := motion.Reduced()
	rtlReader := mount.WatchRTL(c, root)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	inView := root.InView(ui.InViewOptions{})
	rootSize := root.Size()
	winSize := c.Size()
	alive := mount.Alive()

	ctrl := &reelCardCtrl{
		ctx:          ctx,
		alive:        alive,
		root:         root,
		tokens:       tokens,
		rtlReader:    rtlReader,
		reduceRead:   reduceReader,
		state:        state,
		valueSig:     value,
		effDis:       effDis,
		popupAction:  popupAction,
		popupCommit:  popupCommit,
		onConfirm:    o.OnConfirm,
		onCancel:     o.OnCancel,
		titleProp:    o.Title,
		motions:      make(map[string]*reelColumnMotion, calendarcore.MaxReelColumns),
		dragAborters: make(map[string]func() bool, calendarcore.MaxReelColumns),
	}

	// Claim ownership of state; on DynamicOn remounts sharing state with a new
	// binding, retire the previous mount cleanly and reset the draft so the new
	// mount re-seeds even when initial wall moments are equal.
	if prev := state.owner; prev != nil && prev != ctrl {
		prev.abortAllDrags()
		mount.Blur(prev.root)
		reqFocus := state.core.RequestFocus
		state.core = calendarcore.ReelState{RequestFocus: reqFocus}
		state.bump()
	}
	state.owner = ctrl

	ui.OnCleanup(func() {
		ctrl.abortAllDrags()
		mount.Blur(ctrl.root)
		ctrl.colSlots.Clear()
		clear(ctrl.motions)
		clear(ctrl.dragAborters)
		ctrl.root = ui.Element{}
		if state.owner == ctrl {
			state.owner = nil
			state.detach()
		}
	})

	offscreenMemo := ui.NewMemo(func() bool {
		return !inView.Get()
	})

	type cardMetricsSnap struct {
		cardMaxW      float32
		estW          float32
		pad           float32
		compact       bool
		shortViewport bool
	}
	cardMetricsMemo := ui.NewMemoFunc(func() *cardMetricsSnap {
		ws := winSize.Get()
		rs := rootSize.Get()
		var fw float32
		if fixedWidth != nil {
			fw = fixedWidth.Get()
		}
		cardMaxW, estW, pad, compact, shortViewport := calendarcore.CardLayoutMetrics(
			calendarcore.ReelLayout(o.Layout), ws.Width, ws.Height, rs.Width, fw,
		)
		return &cardMetricsSnap{
			cardMaxW:      cardMaxW,
			estW:          estW,
			pad:           pad,
			compact:       compact,
			shortViewport: shortViewport,
		}
	}, func(a, b *cardMetricsSnap) bool { return *a == *b })

	ctrl.snapMemo = ui.NewMemoFunc(func() *reelCardSnap {
		curCtx := ctrl.ctx.Value()
		if curCtx == nil {
			return nil
		}
		_ = state.version()
		tok := tokens.Get()
		var val time.Time
		if value != nil {
			val = value.Get()
		}
		cons := readConstraints(o.Constraints)
		today := readToday(o.Today)
		var presets []DateReelPreset
		if o.Presets != nil {
			if raw := o.Presets(); len(raw) > 0 {
				presets = make([]DateReelPreset, len(raw))
				copy(presets, raw)
			}
		}
		var accent s.Color
		if o.Accent != nil {
			accent = o.Accent()
		}
		disabled := effDis.Get()
		readOnly := prop.ReadBool(o.ReadOnly)
		rtl := rtlReader.Get()
		wh := winHidden.Get()
		wa := winActive.Get()
		offscreen := offscreenMemo.Get()
		cm := cardMetricsMemo.Get()
		prefRed := reduceReader.Get()

		inactive := wh || !wa
		unavailable := disabled || inactive || offscreen
		reduced := prefRed || unavailable

		now := reelReferenceNow(curCtx, val, today)
		domain := newReelDomain(curCtx, now, o.Layout, o.Clock, cons, o.MinuteStep)

		focusedCol := func() int {
			for i := 0; i < state.core.LastColCount; i++ {
				if i < len(state.metrics.colBuf) {
					key := state.metrics.colBuf[i].Key
					if key != "" && ui.Untrack(func() bool { return ctrl.colSlots.Focused(key) }) {
						return i
					}
				}
			}
			return -1
		}
		valid := false
		if popupAction == nil || ui.Untrack(popupAction) {
			valid = state.update(val, now, domain, unavailable, readOnly, reduced, focusedCol)
		}
		if disabled || inactive {
			state.core.RequestFocus = false
		}

		cardMaxW, estW, pad, compact, shortViewport := cm.cardMaxW, cm.estW, cm.pad, cm.compact, cm.shortViewport
		contentW := max(1, estW-2*pad)
		rowH, fontSize, stageH, radius := calendarcore.StageMetrics(compact, shortViewport)
		specsSlice, fittedFontSize, dateGap, colonW := state.metrics.measureColumns(curCtx, tok, domain, contentW, fontSize)
		specs := make([]calendarcore.ReelColSpec, len(specsSlice))
		copy(specs, specsSlice)

		headline := ""
		detail := ""
		if domain.Layout == calendarcore.ReelTime {
			headline = formatReelTime(curCtx, state.core.Draft, domain.TwentyFour)
		} else {
			headline = formatReelHeadline(curCtx, state.core.Draft, domain.Today, domain.TwentyFour)
			detail = formatReelDetail(curCtx, state.core.Draft)
		}

		return &reelCardSnap{
			state:         state,
			valueSig:      value,
			value:         val,
			now:           now,
			domain:        domain,
			draft:         state.core.Draft,
			specs:         specs,
			cardMaxW:      cardMaxW,
			estW:          estW,
			pad:           pad,
			contentW:      contentW,
			compact:       compact,
			shortViewport: shortViewport,
			rowH:          rowH,
			stageH:        stageH,
			radius:        radius,
			fontSize:      fittedFontSize,
			dateTimeGap:   dateGap,
			colonW:        colonW,
			disabled:      disabled,
			readOnly:      readOnly,
			reduced:       reduced,
			unavailable:   unavailable,
			canConfirm:    valid && !readOnly && !disabled,
			showCancel:    o.ShowCancel,
			rtl:           rtl,
			headline:      headline,
			detail:        detail,
			accent:        accent,
			presets:       presets,
		}
	}, nil)

	ctrl.labelMemo = ui.NewMemo(func() string {
		if l := prop.ReadText(o.Label); l != "" {
			return l
		}
		if curCtx := ctrl.ctx.Value(); curCtx != nil {
			return reelModeText(curCtx, o.Layout, "Label")
		}
		return ""
	})
	ctrl.confirmTextMemo = ui.NewMemo(func() string {
		if l := prop.ReadText(o.ConfirmLabel); l != "" {
			return l
		}
		if curCtx := ctrl.ctx.Value(); curCtx != nil {
			return reelText(curCtx, "Confirm", nil)
		}
		return ""
	})
	ctrl.cancelTextMemo = ui.NewMemo(func() string {
		if l := prop.ReadText(o.CancelLabel); l != "" {
			return l
		}
		if curCtx := ctrl.ctx.Value(); curCtx != nil {
			return reelText(curCtx, "Reset", nil)
		}
		return ""
	})

	readers.WatchSnapshot(ctrl.snapMemo.Get, func(sn, _ *reelCardSnap) {
		if sn != nil && sn.state != nil {
			sn.state.publishDraft()
		}
	})

	root.Label(ctrl.labelMemo.Get)
	root.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		sn := ctrl.snapMemo.Get()
		if sn == nil {
			return s.Attr{}
		}
		gap := float32(14)
		if sn.shortViewport {
			gap = 10
		}
		base := s.Of(
			s.Width(s.Fill),
			s.MaxWidth(sn.cardMaxW),
			s.MinWidth(0),
			s.Padding(sn.pad),
			s.Gap(gap),
		)
		if popupAction != nil {
			return base
		}
		return s.Of(tok.PanelStyle(), base)
	}))

	root.Children(func() {
		ctrl.renderHeader()
		ctrl.renderStage()
		ctrl.renderFooter()
	})

	return root
}

func (ctrl *reelCardCtrl) summary(c *ui.Context, sn *reelCardSnap, moment time.Time) string {
	if sn.domain.Layout == calendarcore.ReelTime {
		return formatReelTime(c, moment, sn.domain.TwentyFour)
	}
	return formatReelHeadline(c, moment, sn.domain.Today, sn.domain.TwentyFour)
}

func (ctrl *reelCardCtrl) beginAction(requireConfirm bool) (*reelCardSnap, *ui.Context, bool) {
	if !*ctrl.alive || ctrl.state.owner != ctrl || ctrl.effDis.Peek() {
		return nil, nil, false
	}
	sn := ctrl.snapMemo.Peek()
	if sn == nil || sn.state != ctrl.state {
		return nil, nil, false
	}
	if requireConfirm {
		if !sn.canConfirm {
			return nil, nil, false
		}
	} else if sn.disabled {
		return nil, nil, false
	}
	if ctrl.popupCommit != nil {
		if !ctrl.popupCommit() {
			return nil, nil, false
		}
	} else if ctrl.popupAction != nil && !ctrl.popupAction() {
		return nil, nil, false
	}
	return sn, ctrl.ctx.Value(), true
}

func (ctrl *reelCardCtrl) commit(confirmed time.Time) {
	sn, c, ok := ctrl.beginAction(true)
	if !ok || !sn.domain.Allowed(confirmed) {
		return
	}
	sn.state.core.Commit(confirmed, sn.domain)
	if ctrl.valueSig != nil {
		ctrl.valueSig.Set(confirmed)
	}
	sn.state.bump()
	if c != nil {
		c.Announce(fmt.Sprintf("%s — %s", ctrl.confirmTextMemo.Peek(), ctrl.summary(c, sn, confirmed)))
	}
	if ctrl.onConfirm != nil {
		ctrl.onConfirm(confirmed)
	}
}

func (ctrl *reelCardCtrl) resetSession() {
	sn, _, ok := ctrl.beginAction(false)
	if !ok {
		return
	}
	var val time.Time
	if ctrl.valueSig != nil {
		val = ctrl.valueSig.Peek()
	}
	sn.state.reset(val, sn.now, sn.domain, sn.reduced)
	if ctrl.onCancel != nil {
		ctrl.onCancel()
	}
}

func (ctrl *reelCardCtrl) tryAnnounce() {
	if !*ctrl.alive {
		return
	}
	sn := ctrl.snapMemo.Peek()
	if sn == nil || sn.state == nil || sn.unavailable {
		return
	}
	for i, sp := range sn.specs {
		col := &sn.state.core.Cols[i]
		m := ctrl.motions[sp.Key]
		settled := true
		shown := col.Shown
		if m != nil {
			settled = m.settledSig.Peek()
			shown = m.anim.Peek()
		}
		if calendarcore.IsReelColumnMoving(col.Dragging, settled, shown, col.Target) {
			return
		}
	}
	if spoken, ok := sn.state.core.ConsumeAnnouncement(sn.headline, sn.detail); ok {
		if c := ctrl.ctx.Value(); c != nil {
			c.Announce(spoken)
		}
	}
}

func (ctrl *reelCardCtrl) renderHeader() {
	titleMemo := ui.NewMemo(func() string {
		return prop.ReadText(ctrl.titleProp)
	})
	hasTitle := ui.NewMemo(func() bool {
		return titleMemo.Get() != ""
	})
	hasDetail := ui.NewMemo(func() bool {
		sn := ctrl.snapMemo.Get()
		return sn != nil && sn.detail != ""
	})
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(3)).Children(func() {
		ui.Show(hasTitle, func() {
			ui.Text(titleMemo.Get).Style(paintutil.SecondaryLabel(ctrl.tokens), s.FontWeight(s.Regular), s.SingleLine(true))
		})
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(2)).AccessHidden(true).Children(func() {
			ui.Text(func() string {
				if sn := ctrl.snapMemo.Get(); sn != nil {
					return sn.headline
				}
				return ""
			}).Style(
				paintutil.PrimaryText(ctrl.tokens),
				s.FontWeight(s.Medium),
				s.FontFeatures("tnum"),
				s.SingleLine(true),
				s.FontSize(func() float32 {
					tok := ctrl.tokens.Get()
					if sn := ctrl.snapMemo.Get(); sn != nil && sn.compact {
						return tok.Typography.Subheading
					}
					return tok.Typography.Heading
				}),
			)
			ui.Show(hasDetail, func() {
				ui.Text(func() string {
					if sn := ctrl.snapMemo.Get(); sn != nil {
						return sn.detail
					}
					return ""
				}).Style(paintutil.SecondaryLabel(ctrl.tokens), s.FontWeight(s.Regular), s.SingleLine(true))
			})
		})
	})
}
