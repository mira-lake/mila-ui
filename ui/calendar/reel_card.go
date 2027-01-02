package calendar

import (
	"fmt"
	"math"
	"slices"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type reelCardSnap struct {
	state         *DateReelState
	value         time.Time
	now           time.Time
	domain        calendarcore.ReelDomain
	consGen       uint64
	draft         time.Time
	specs         []calendarcore.ReelColSpec
	cardMaxW      float32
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
}

func (sn *reelCardSnap) columnByKey(key string) (int, calendarcore.ReelColSpec, bool) {
	for i, sp := range sn.specs {
		if sp.Key == key {
			sp.SlotBase = sn.state.core.Cols[i].SlotBase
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
	state           *DateReelState
	valueSig        *ui.Signal[time.Time]
	effDis          ui.Reader[bool]
	readOnlyProp    prop.Bool
	readOnlyEpoch   uint64
	popupAction     func() bool
	popupCommit     func(confirmed time.Time, prepare func() bool, apply func()) bool
	committing      bool
	onConfirm       func(time.Time)
	onCancel        func()
	titleProp       prop.Text
	labelMemo       *ui.Memo[string]
	confirmTextMemo *ui.Memo[string]
	cancelTextMemo  *ui.Memo[string]
	presetsSource   *ui.Memo[*[]DateReelPreset]
	footerTextCache textmeasure.Table
	colSlots        handlepool.Slots[string]
	lastEdited      string
	resetFocus      mount.HandoffOnRemoval
	motions         map[string]*reelColumnMotion
	dragAborters    map[string]func() bool
	dragRetirers    map[string]func()
	snapMemo        ui.Reader[*reelCardSnap]
}

func (ctrl *reelCardCtrl) abortAllDrags() {
	for _, fn := range ctrl.dragAborters {
		if fn != nil {
			fn()
		}
	}
}

func (ctrl *reelCardCtrl) retireAllDrags() {
	for _, fn := range ctrl.dragRetirers {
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

func dateReelCard(state *DateReelState, value *ui.Signal[time.Time], o DateReelOptions, fixedWidth ui.Reader[float32], popupLive func() bool, popupAction func() bool, popupCommit func(confirmed time.Time, prepare func() bool, apply func()) bool) ui.Element {
	c := ui.Current()
	ctx := weak.Make(c)
	if state == nil {
		state = &DateReelState{}
	}
	callerSig := value
	if value == nil {
		value = ui.NewSignal(time.Time{}).OwnedWrite()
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

	var presetsSource *ui.Memo[*[]DateReelPreset]
	if o.Presets != nil {
		presetsSource = ui.NewMemoFunc(func() *[]DateReelPreset {
			return new(slices.Clone(o.Presets()))
		}, nil)
	}

	ctrl := &reelCardCtrl{
		ctx:             ctx,
		alive:           alive,
		root:            root,
		tokens:          tokens,
		state:           state,
		valueSig:        value,
		effDis:          effDis,
		readOnlyProp:    o.ReadOnly,
		popupAction:     popupAction,
		popupCommit:     popupCommit,
		onConfirm:       o.OnConfirm,
		onCancel:        o.OnCancel,
		titleProp:       o.Title,
		presetsSource:   presetsSource,
		footerTextCache: textmeasure.Table{Cap: 64},
		motions:         make(map[string]*reelColumnMotion, calendarcore.MaxReelColumns),
		dragAborters:    make(map[string]func() bool, calendarcore.MaxReelColumns),
		dragRetirers:    make(map[string]func(), calendarcore.MaxReelColumns),
	}

	// Claim ownership of state and track binding identity separately from the
	// live controller so rebinding across unmount frames re-seeds cleanly while
	// remounting the same signal preserves the uncommitted draft.
	if prev := state.owner; prev != nil && prev != ctrl {
		prev.abortAllDrags()
		mount.Blur(prev.root)
	}
	sameBinding := state.boundInit && callerSig != nil && state.boundSig.Value() == callerSig
	if state.boundInit && !sameBinding {
		reqFocus := state.core.RequestFocus
		state.core = calendarcore.ReelState{RequestFocus: reqFocus}
		state.bump()
	}
	state.boundInit = true
	if callerSig != nil {
		state.boundSig = weak.Make(callerSig)
	} else {
		state.boundSig = weak.Pointer[ui.Signal[time.Time]]{}
	}
	state.owner = ctrl

	if o.ReadOnly != nil {
		readers.WatchInt(func() int {
			flags := 0
			if effDis.Get() {
				flags |= 1
			}
			if prop.ReadBool(o.ReadOnly) {
				flags |= 2
			}
			return flags
		}, func(next, prev int) {
			if next&2 != 0 && prev&2 == 0 {
				ctrl.readOnlyEpoch++
			}
		})
	}

	var readClockDay func() time.Time
	if o.Layout != DateReelTime {
		readClockDay, _ = setupCalendarTodaySource(ctx, o.Today, effDis, winHidden, value)
	}

	type reelConstraintSnap struct {
		gen   uint64
		cons  DateConstraints
		today time.Time
	}
	var consGen uint64
	constraintsMemo := ui.NewMemoFunc(func() *reelConstraintSnap {
		consGen++
		_ = value.Get()
		var cons DateConstraints
		if o.Layout != DateReelTime {
			cons = readConstraints(o.Constraints)
		}
		today := readToday(o.Today)
		if today.IsZero() && readClockDay != nil {
			_ = readClockDay()
		}
		return &reelConstraintSnap{gen: consGen, cons: cons, today: today}
	}, nil)

	ui.OnCleanup(func() {
		ctrl.abortAllDrags()
		mount.Blur(ctrl.root)
		ctrl.colSlots.Clear()
		ctrl.footerTextCache.Clear()
		clear(ctrl.motions)
		clear(ctrl.dragAborters)
		clear(ctrl.dragRetirers)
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
	cardMetricsMemo := readers.MemoFunc(func() cardMetricsSnap {
		ws := winSize.Get()
		rs := rootSize.Get()
		var fw float32
		if fixedWidth != nil {
			fw = fixedWidth.Get()
		}
		cardMaxW, estW, pad, compact, shortViewport := calendarcore.CardLayoutMetrics(
			calendarcore.ReelLayout(o.Layout), ws.Width, ws.Height, rs.Width, fw,
		)
		return cardMetricsSnap{
			cardMaxW:      cardMaxW,
			estW:          estW,
			pad:           pad,
			compact:       compact,
			shortViewport: shortViewport,
		}
	}, func(a, b cardMetricsSnap) bool { return a == b })

	ctrl.snapMemo = ui.NewMemoFunc(func() *reelCardSnap {
		curCtx := ctrl.ctx.Value()
		if curCtx == nil {
			return nil
		}
		_ = state.version()
		tok := tokens.Get()
		val := value.Get()
		cs := constraintsMemo.Get()
		cons := cs.cons
		today := cs.today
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
		state.core.ConstraintGen = cs.gen
		valid := false
		if popupLive == nil || ui.Untrack(popupLive) {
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

		// DisabledDate may depend on signals read only for the held slot.
		if !unavailable && !readOnly {
			for i := range specs {
				if i >= calendarcore.MaxReelColumns {
					break
				}
				col := &state.core.Cols[i]
				if col.Dragging && col.DragMoved {
					state.core.ApplySlot(i, specs, col.SlotBase+int(math.Round(float64(col.DragRaw))), false, domain)
					valid = domain.Allowed(state.core.Draft)
					break
				}
			}
		}

		headline := ""
		detail := ""
		if domain.Layout == calendarcore.ReelTime {
			headline = formatReelTime(curCtx, state.core.Draft, domain.TwentyFour)
		} else {
			headline = formatReelHeadline(curCtx, state.core.Draft, domain.Today, domain.TwentyFour)
			detail = formatReelDetail(curCtx, state.core.Draft)
		}

		// The zero instant is editable, but reserved for clearing the binding.
		return &reelCardSnap{
			state:         state,
			value:         val,
			now:           now,
			domain:        domain,
			consGen:       cs.gen,
			draft:         state.core.Draft,
			specs:         specs,
			cardMaxW:      cardMaxW,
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
			canConfirm:    valid && !state.core.Draft.IsZero() && !readOnly && !disabled,
			showCancel:    o.ShowCancel,
			rtl:           rtl,
			headline:      headline,
			detail:        detail,
			accent:        accent,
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

type reelCommitPayload struct {
	state       *DateReelState
	domain      calendarcore.ReelDomain
	confirmed   time.Time
	valueSig    *ui.Signal[time.Time]
	ctx         weak.Pointer[ui.Context]
	confirmText string
	summaryText string
	onConfirm   func(time.Time)
}

func (ctrl *reelCardCtrl) captureCommit(sn *reelCardSnap, confirmed time.Time) reelCommitPayload {
	p := reelCommitPayload{
		state:       sn.state,
		domain:      sn.domain,
		confirmed:   confirmed,
		valueSig:    ctrl.valueSig,
		ctx:         ctrl.ctx,
		confirmText: ctrl.confirmTextMemo.Peek(),
		onConfirm:   ctrl.onConfirm,
	}
	if c := p.ctx.Value(); c != nil {
		p.summaryText = ctrl.summary(c, sn, confirmed)
	}
	return p
}

func (p reelCommitPayload) apply() {
	p.state.core.Commit(p.confirmed, p.domain)
	p.valueSig.Set(p.confirmed)
	p.state.bump()
	if c := p.ctx.Value(); c != nil {
		c.Announce(fmt.Sprintf("%s — %s", p.confirmText, p.summaryText))
	}
	if p.onConfirm != nil {
		p.onConfirm(p.confirmed)
	}
}

func (ctrl *reelCardCtrl) commit(confirmed time.Time) {
	if !*ctrl.alive || ctrl.state.owner != ctrl || ctrl.effDis.Peek() || readers.PeekBool(ctrl.readOnlyProp) {
		return
	}
	sn := ctrl.snapMemo.Peek()
	if sn == nil || sn.state != ctrl.state || !sn.canConfirm || !sn.domain.Allowed(confirmed) {
		return
	}
	beforeVal := ctrl.valueSig.Peek()
	beforeDraft := sn.state.core.Draft
	if ctrl.popupCommit != nil {
		var payload reelCommitPayload
		ctrl.committing = true
		ok := ctrl.popupCommit(confirmed, func() bool {
			if !*ctrl.alive || ctrl.state.owner != ctrl || ctrl.effDis.Peek() || readers.PeekBool(ctrl.readOnlyProp) {
				return false
			}
			if ctrl.valueSig.Peek() != beforeVal {
				return false
			}
			cur := ctrl.snapMemo.Peek()
			if cur == nil || cur.state != ctrl.state || !cur.canConfirm ||
				cur.state.core.Draft != beforeDraft ||
				!cur.domain.Allowed(confirmed) {
				return false
			}
			payload = ctrl.captureCommit(cur, confirmed)
			ctrl.retireAllDrags()
			return true
		}, func() {
			payload.apply()
		})
		ctrl.committing = false
		if !ok && *ctrl.alive && ctrl.state.owner == ctrl {
			ctrl.abortAllDrags()
		}
		return
	}
	if ctrl.popupAction != nil && !ctrl.popupAction() {
		return
	}

	payload := ctrl.captureCommit(sn, confirmed)
	ctrl.retireAllDrags()
	payload.apply()
}

func (ctrl *reelCardCtrl) cancelOrReset() {
	if !*ctrl.alive || ctrl.state.owner != ctrl || ctrl.effDis.Peek() {
		return
	}
	sn := ctrl.snapMemo.Peek()
	if sn == nil || sn.state != ctrl.state || sn.disabled {
		return
	}
	if ctrl.popupAction != nil {
		// Popover Cancel closes the session without overwriting the last edited
		// Draft (matching Escape, outside click, and SetOpen(false)).
		if !ctrl.popupAction() {
			return
		}
		ctrl.abortAllDrags()
		if ctrl.onCancel != nil {
			ctrl.onCancel()
		}
		return
	}
	if sn.readOnly || readers.PeekBool(ctrl.readOnlyProp) {
		return
	}
	sn.state.reset(ctrl.valueSig.Peek(), sn.now, sn.domain, sn.reduced)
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
