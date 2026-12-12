package calendar

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type reelCardSnap struct {
	sessionGen    uint64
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
	title         string
	label         string
	headline      string
	detail        string
	confirmText   string
	cancelText    string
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
	c            *ui.Context
	root         ui.Element
	tokens       ui.Reader[*theme.Tokens]
	rtlReader    ui.Reader[bool]
	reduceRead   ui.Reader[bool]
	readOwnDis   func() bool
	stateMemo    ui.Reader[*DateReelState]
	valSigRead   func() *ui.Signal[time.Time]
	sessionSig   *ui.Signal[uint64]
	probe        *disabledProbe
	popupAction  func() bool
	popupCommit  func() bool
	onConfirm    func(time.Time)
	onCancel     func()
	colSlots     handlepool.Slots[string]
	motions      map[string]*reelColumnMotion
	dragAborters map[string]func() bool
	snapMemo     ui.Reader[*reelCardSnap]
}

func (ctrl *reelCardCtrl) abortAllDrags() {
	for _, fn := range ctrl.dragAborters {
		if fn != nil {
			fn()
		}
	}
}

func dateReelCard(state *DateReelState, value *ui.Signal[time.Time], o DateReelOptions, fixedWidth float32, popupAction func() bool, popupCommit func() bool) ui.Element {
	c := ui.Current()

	var localState *DateReelState
	fallbackState := func() *DateReelState {
		if localState == nil {
			localState = &DateReelState{}
		}
		return localState
	}

	readStateRaw, _ := resolveOptionReader(state, o.StateFunc)
	stateMemo := ui.NewMemo(func() *DateReelState {
		if st := readStateRaw(); st != nil {
			return st
		}
		return fallbackState()
	})
	readValSig, _ := resolveOptionReader(value, o.ValueFunc)
	readTitle, _ := resolveOptionReader(o.Title, o.TitleFunc)
	readLabel, _ := resolveOptionReader(o.Label, o.LabelFunc)
	readConfirmLabel, _ := resolveOptionReader(o.ConfirmLabel, o.ConfirmLabelFunc)
	readCancelLabel, _ := resolveOptionReader(o.CancelLabel, o.CancelLabelFunc)
	readLayout, _ := resolveOptionReader(o.Layout, o.LayoutFunc)
	readClock, _ := resolveOptionReader(o.Clock, o.ClockFunc)
	readMinuteStep, _ := resolveOptionReader(o.MinuteStep, o.MinuteStepFunc)
	readConstraints, _ := resolveOptionReaderFunc(o.Constraints, o.ConstraintsFunc, nil)
	readToday, _ := resolveOptionReader(o.Today, o.TodayFunc)
	readPresets, _ := resolveOptionReaderFunc(o.Presets, o.PresetsFunc, nil)
	readAccent, _ := resolveOptionReader(o.Accent, o.AccentFunc)
	readOwnDis, _ := resolveOptionReader(o.Disabled, o.DisabledFunc)
	readReadOnly, _ := resolveOptionReader(o.ReadOnly, o.ReadOnlyFunc)
	readShowCancel, _ := resolveOptionReader(o.ShowCancel, o.ShowCancelFunc)
	reduceReader := mount.LiveReduced(o.ReduceMotion, o.ReduceMotionFunc)

	root := ui.Column().Role(ui.RoleGroup)

	probe := attachDisabledProbe(root, true, readers.False, nil)
	tokens := probe.Tokens()
	rtlReader := mount.WatchRTL(c, root)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	inView := root.InView(ui.InViewOptions{})
	rootSize := root.Size()
	winSize := c.Size()

	mount.BindReader(stateMemo, (*DateReelState).detach)

	sessionSig := ui.NewSignal(uint64(1)).OwnedWrite()
	ctrl := &reelCardCtrl{
		c:            c,
		root:         root,
		tokens:       tokens,
		rtlReader:    rtlReader,
		reduceRead:   reduceReader,
		readOwnDis:   readOwnDis,
		stateMemo:    stateMemo,
		valSigRead:   readValSig,
		sessionSig:   sessionSig,
		probe:        probe,
		popupAction:  popupAction,
		popupCommit:  popupCommit,
		onConfirm:    o.OnConfirm,
		onCancel:     o.OnCancel,
		motions:      make(map[string]*reelColumnMotion, calendarcore.MaxReelColumns),
		dragAborters: make(map[string]func() bool, calendarcore.MaxReelColumns),
	}

	ui.OnCleanup(func() {
		ctrl.abortAllDrags()
		ctrl.colSlots.Clear()
	})

	// Key each edit session jointly by (*DateReelState, *ui.Signal[time.Time]).
	// Swapping either binding aborts active drags, blurs focus, advances the
	// session generation, and resets the draft so a prior binding's preview can
	// never carry over or submit into a new signal (even when both signals hold
	// equal initial wall moments).
	type ownerPair struct {
		st  *DateReelState
		val *ui.Signal[time.Time]
	}
	ownerInit := false
	readers.WatchSnapshot(func() ownerPair {
		return ownerPair{st: stateMemo.Get(), val: readValSig()}
	}, func(next, prev ownerPair) {
		if ownerInit && (next.st != prev.st || next.val != prev.val) {
			ctrl.abortAllDrags()
			sessionSig.Set(sessionSig.Peek() + 1)
			blurElement(root)
			if prev.st != nil && prev.st != next.st {
				prev.st.detach()
			}
			if next.st != nil && next.st == prev.st && next.val != prev.val {
				reqFocus := next.st.core.RequestFocus
				next.st.core = calendarcore.ReelState{RequestFocus: reqFocus}
				next.st.bump()
			}
		}
		ownerInit = true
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
	cardMetricsMemo := ui.NewMemo(func() cardMetricsSnap {
		layout := readLayout()
		ws := winSize.Get()
		rs := rootSize.Get()
		cardMaxW, estW, pad, compact, shortViewport := calendarcore.CardLayoutMetrics(
			calendarcore.ReelLayout(layout), ws.Width, ws.Height, rs.Width, fixedWidth,
		)
		return cardMetricsSnap{
			cardMaxW:      cardMaxW,
			estW:          estW,
			pad:           pad,
			compact:       compact,
			shortViewport: shortViewport,
		}
	})

	ctrl.snapMemo = ui.NewMemoFunc(func() *reelCardSnap {
		sessGen := sessionSig.Get()
		st := stateMemo.Get()
		_ = st.version()
		tok := tokens.Get()
		valSig := readValSig()
		var val time.Time
		if valSig != nil {
			val = valSig.Get()
		}
		layout := readLayout()
		clock := readClock()
		step := readMinuteStep()
		cons := readConstraints()
		today := readToday()
		presets := readPresets()
		accent := readAccent()
		ownDis := readOwnDis()
		probeDis := probe.Get()
		disabled := ownDis || probeDis
		readOnly := readReadOnly()
		showCancel := readShowCancel()
		rtl := rtlReader.Get()
		wh := winHidden.Get()
		wa := winActive.Get()
		offscreen := offscreenMemo.Get()
		cm := cardMetricsMemo.Get()
		prefRed := reduceReader.Get()

		inactive := wh || !wa
		unavailable := disabled || inactive || offscreen
		reduced := prefRed || unavailable

		now := reelReferenceNow(c, val, today)
		domain := newReelDomain(c, now, layout, clock, cons, step)

		focusedCol := func() int {
			for i := 0; i < st.core.LastColCount; i++ {
				if i < len(st.metrics.colBuf) {
					key := st.metrics.colBuf[i].Key
					if key != "" && ui.Untrack(func() bool { return ctrl.colSlots.Focused(key) }) {
						return i
					}
				}
			}
			return -1
		}
		valid := false
		if popupAction == nil || ui.Untrack(popupAction) {
			valid = st.update(val, now, domain, unavailable, readOnly, reduced, focusedCol)
		}
		if disabled || inactive {
			st.core.RequestFocus = false
		}

		cardMaxW, estW, pad, compact, shortViewport := cm.cardMaxW, cm.estW, cm.pad, cm.compact, cm.shortViewport
		contentW := max(1, estW-2*pad)
		rowH, fontSize, stageH, radius := calendarcore.StageMetrics(compact, shortViewport)
		specsSlice, fittedFontSize, dateGap, colonW := st.metrics.measureColumns(c, tok, domain, contentW, fontSize)
		specs := make([]calendarcore.ReelColSpec, len(specsSlice))
		copy(specs, specsSlice)

		groupLabel := readLabel()
		if groupLabel == "" {
			groupLabel = reelModeText(c, layout, "Label")
		}
		confirmText := readConfirmLabel()
		if confirmText == "" {
			confirmText = reelText(c, "Confirm", nil)
		}
		cancelText := readCancelLabel()
		if cancelText == "" {
			cancelText = reelText(c, "Reset", nil)
		}
		headline := ""
		detail := ""
		if domain.Layout == calendarcore.ReelTime {
			headline = formatReelTime(c, st.core.Draft, domain.TwentyFour)
		} else {
			headline = formatReelHeadline(c, st.core.Draft, domain.Today, domain.TwentyFour)
			detail = formatReelDetail(c, st.core.Draft)
		}

		return &reelCardSnap{
			sessionGen:    sessGen,
			state:         st,
			valueSig:      valSig,
			value:         val,
			now:           now,
			domain:        domain,
			draft:         st.core.Draft,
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
			showCancel:    showCancel,
			rtl:           rtl,
			title:         readTitle(),
			label:         groupLabel,
			headline:      headline,
			detail:        detail,
			confirmText:   confirmText,
			cancelText:    cancelText,
			accent:        accent,
			presets:       presets,
		}
	}, nil)

	root.Label(func() string {
		if sn := ctrl.snapMemo.Get(); sn != nil {
			return sn.label
		}
		return ""
	})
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
		var darkBorder s.Attr
		if tok.Mode == theme.AppearanceDark {
			darkBorder = s.BorderColor(tok.Border.Base)
		}
		return s.Of(tok.PanelStyle(), darkBorder, base)
	}))

	root.Children(func() {
		ctrl.renderHeader()
		ctrl.renderStage()
		ctrl.renderFooter()
	})

	return root
}

func (ctrl *reelCardCtrl) summary(sn *reelCardSnap, moment time.Time) string {
	if sn.domain.Layout == calendarcore.ReelTime {
		return formatReelTime(ctrl.c, moment, sn.domain.TwentyFour)
	}
	return formatReelHeadline(ctrl.c, moment, sn.domain.Today, sn.domain.TwentyFour)
}

func (ctrl *reelCardCtrl) commit(expectedGen uint64, expectedState *DateReelState, expectedVal *ui.Signal[time.Time], confirmed time.Time) {
	sn := ctrl.snapMemo.Peek()
	curGen := ctrl.sessionSig.Peek()
	curState := ctrl.stateMemo.Peek()
	curVal := ui.Untrack(ctrl.valSigRead)
	if sn == nil || sn.state == nil || !sn.canConfirm || ui.Untrack(ctrl.readOwnDis) || ctrl.probe.Peek() || !sn.domain.Allowed(confirmed) {
		return
	}
	if sn.sessionGen != curGen || sn.state != curState || sn.valueSig != curVal {
		return
	}
	if expectedGen != 0 && (expectedGen != curGen || expectedState != curState || expectedVal != curVal) {
		return
	}
	if ctrl.popupCommit != nil {
		if !ctrl.popupCommit() {
			return
		}
	} else if ctrl.popupAction != nil && !ctrl.popupAction() {
		return
	}
	sn.state.core.Commit(confirmed, sn.domain)
	if curVal != nil {
		curVal.Set(confirmed)
	}
	sn.state.bump()
	ctrl.c.Announce(fmt.Sprintf("%s — %s", sn.confirmText, ctrl.summary(sn, confirmed)))
	if ctrl.onConfirm != nil {
		ctrl.onConfirm(confirmed)
	}
}

func (ctrl *reelCardCtrl) resetSession(expectedGen uint64, expectedState *DateReelState, expectedVal *ui.Signal[time.Time]) {
	sn := ctrl.snapMemo.Peek()
	curGen := ctrl.sessionSig.Peek()
	curState := ctrl.stateMemo.Peek()
	curVal := ui.Untrack(ctrl.valSigRead)
	if sn == nil || sn.state == nil || sn.disabled || ui.Untrack(ctrl.readOwnDis) || ctrl.probe.Peek() {
		return
	}
	if sn.sessionGen != curGen || sn.state != curState || sn.valueSig != curVal {
		return
	}
	if expectedGen != 0 && (expectedGen != curGen || expectedState != curState || expectedVal != curVal) {
		return
	}
	if ctrl.popupCommit != nil {
		if !ctrl.popupCommit() {
			return
		}
	} else if ctrl.popupAction != nil && !ctrl.popupAction() {
		return
	}
	var val time.Time
	if curVal != nil {
		val = curVal.Peek()
	}
	sn.state.reset(val, sn.now, sn.domain, sn.reduced)
	if ctrl.onCancel != nil {
		ctrl.onCancel()
	}
}

func (ctrl *reelCardCtrl) tryAnnounce() {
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
		ctrl.c.Announce(spoken)
	}
}

func (ctrl *reelCardCtrl) renderHeader() {
	hasTitle := ui.NewMemo(func() bool {
		sn := ctrl.snapMemo.Get()
		return sn != nil && sn.title != ""
	})
	hasDetail := ui.NewMemo(func() bool {
		sn := ctrl.snapMemo.Get()
		return sn != nil && sn.detail != ""
	})
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(3)).Children(func() {
		ui.Show(hasTitle, func() {
			ui.Text(func() string {
				if sn := ctrl.snapMemo.Get(); sn != nil {
					return sn.title
				}
				return ""
			}).Style(s.Dynamic(func() s.Attr {
				tok := ctrl.tokens.Get()
				return s.Of(
					s.FontSize(tok.Typography.Label),
					s.FontWeight(s.Regular),
					s.TextColor(tok.Text.Secondary),
					s.SingleLine(true),
				)
			}))
		})
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(2)).AccessHidden(true).Children(func() {
			ui.Text(func() string {
				if sn := ctrl.snapMemo.Get(); sn != nil {
					return sn.headline
				}
				return ""
			}).Style(s.Dynamic(func() s.Attr {
				tok := ctrl.tokens.Get()
				sn := ctrl.snapMemo.Get()
				sz := float32(20)
				if sn != nil && sn.compact {
					sz = 17
				}
				return s.Of(
					s.FontSize(sz),
					s.FontWeight(s.Medium),
					s.FontFeatures("tnum"),
					s.TextColor(tok.Text.Primary),
					s.SingleLine(true),
				)
			}))
			ui.Show(hasDetail, func() {
				ui.Text(func() string {
					if sn := ctrl.snapMemo.Get(); sn != nil {
						return sn.detail
					}
					return ""
				}).Style(s.Dynamic(func() s.Attr {
					tok := ctrl.tokens.Get()
					return s.Of(
						s.FontSize(tok.Typography.Label),
						s.FontWeight(s.Regular),
						s.TextColor(tok.Text.Secondary),
						s.SingleLine(true),
					)
				}))
			})
		})
	})
}
