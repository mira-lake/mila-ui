package recorder

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/recordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	inPlaceTransition  = theme.DurationNormal
	inPlacePulsePeriod = 1500 * time.Millisecond
)

type inPlaceState struct {
	core recordercore.InPlaceState
	recordercore.ActionSlots
}

func (st *inPlaceState) actionCallback(action recordercore.InPlaceAction) func() {
	switch action {
	case recordercore.InPlaceStart:
		if st.CanDispatch(recordercore.ActionStart) {
			return st.StartAction()
		}
	case recordercore.InPlaceConfirm:
		if st.CanDispatch(recordercore.ActionConfirm) {
			return st.ConfirmAction()
		}
	}
	return nil
}

func inPlaceRecorder(c *ui.Context, readOpts func() Options, optsDyn bool, initOpts Options, focusOnMount bool) ui.Element {
	ambientPace := motion.PaceOf(motion.CadenceAmbient)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	reduced := mount.OptionsReduced(optsDyn, initOpts.ReduceMotion, func() bool { return readOpts().ReduceMotion })

	initPhase := recordercore.NormalizePhase(recordercore.Phase(initOpts.Phase))
	root := ui.Row().Role(ui.RoleGroup)
	if optsDyn {
		root.Busy(func() bool {
			return recordercore.NormalizePhase(recordercore.Phase(readOpts().Phase)) == recordercore.PhaseProcessing
		})
	} else {
		root.Busy(initPhase == recordercore.PhaseProcessing)
	}
	bindLabel(root, c, optsDyn, initOpts.Label, "recorderLabel", func() string { return readOpts().Label })

	var ownDisFn func() bool
	if !optsDyn {
		if initOpts.Disabled {
			root.Disabled(true)
			ownDisFn = func() bool { return true }
		}
	} else {
		root.AccessDisabled(func() bool { return readOpts().Disabled })
	}

	var (
		pulseStop func()
		glyphStop func()
		pulseBox  ui.Element
		glyphEl   ui.Element
		b         ui.Element
		st        inPlaceState
	)

	stopAllPacers := func() {
		if pulseStop != nil {
			pulseStop()
		}
		if glyphStop != nil {
			glyphStop()
		}
	}

	var probe *disabledProbe
	probe = attachDisabledProbe(root, true, ownDisFn, func(dis bool) {
		if dis {
			stopAllPacers()
		}
		o := initOpts
		if optsDyn {
			o = ui.Untrack(readOpts)
		}
		ph := recordercore.NormalizePhase(recordercore.Phase(o.Phase))
		st.Refresh(recordercore.ActionAvailability{
			Phase:       ph,
			Unavailable: o.Disabled || dis || winHidden.Peek(),
			HasStart:    o.OnStart != nil,
			HasConfirm:  o.OnConfirm != nil,
			HasCancel:   o.OnCancel != nil,
		}, o.OnStart, o.OnConfirm, o.OnCancel)
	}, nil, nil, nil)
	tokens := probe.Tokens()

	readMetrics := func() recorderMetrics {
		o := initOpts
		if optsDyn {
			o = readOpts()
		}
		return metricsFor(o.Size, tokens.Get().Typography)
	}
	readCorePhase := func() recordercore.Phase {
		o := initOpts
		if optsDyn {
			o = readOpts()
		}
		return recordercore.NormalizePhase(recordercore.Phase(o.Phase))
	}
	readPlan := func() recordercore.InPlaceActionPlan {
		o := initOpts
		if optsDyn {
			o = readOpts()
		}
		return recordercore.ResolveInPlaceAction(recordercore.Phase(o.Phase), o.Disabled, o.OnStart != nil, o.OnConfirm != nil)
	}
	readEffectiveDisabled := func() bool {
		o := initOpts
		if optsDyn {
			o = readOpts()
		}
		plan := recordercore.ResolveInPlaceAction(recordercore.Phase(o.Phase), o.Disabled, o.OnStart != nil, o.OnConfirm != nil)
		return o.Disabled || plan.NativeDisabled || probe.Get()
	}
	readControlDisabled := func() bool {
		o := initOpts
		if optsDyn {
			o = readOpts()
		}
		return o.Disabled || probe.Get()
	}
	readEffectiveAction := func() recordercore.InPlaceAction {
		if readControlDisabled() {
			return recordercore.InPlaceNoAction
		}
		return readPlan().Action
	}

	root.Style(
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Dynamic(func() s.Attr {
			m := readMetrics()
			return s.Of(s.Width(m.Slot), s.Height(m.Slot))
		}),
	)

	initPlan := recordercore.ResolveInPlaceAction(initPhase, initOpts.Disabled, initOpts.OnStart != nil, initOpts.OnConfirm != nil)
	initPaused := winHidden.Peek() || !winActive.Peek() || initOpts.Disabled || initPlan.NativeDisabled
	initSignal := recordercore.RecentInPlaceSamples(initOpts.Samples)
	initSnap := st.core.SyncPhase(initPhase, initPlan.Action, c.Now(), reduced.Peek(), initPaused)
	st.Refresh(recordercore.ActionAvailability{
		Phase:       initPhase,
		Unavailable: initOpts.Disabled || winHidden.Peek(),
		HasStart:    initOpts.OnStart != nil,
		HasConfirm:  initOpts.OnConfirm != nil,
		HasCancel:   initOpts.OnCancel != nil,
	}, initOpts.OnStart, initOpts.OnConfirm, initOpts.OnCancel)

	curGlyphState := inPlaceGlyphState{
		phase:      initPhase,
		appearance: initOpts.Appearance,
		snap:       initSnap,
		signal:     initSignal,
		metrics:    metricsFor(initOpts.Size, tokens.Peek().Typography),
		disabled:   initOpts.Disabled || initPlan.NativeDisabled,
		reduced:    reduced.Peek(),
		paused:     initPaused,
	}

	var buttonHovered bool
	wantInitFocus := focusOnMount && !initOpts.Disabled && !initPlan.NativeDisabled && !probe.DisabledNow()
	showTooltipSig := ui.NewSignal(!wantInitFocus).OwnedWrite()

	readReading := func() string {
		o := initOpts
		if optsDyn {
			o = readOpts()
		}
		if recordercore.NormalizePhase(recordercore.Phase(o.Phase)) == recordercore.PhaseIdle {
			return ""
		}
		return st.core.FormatElapsed(o.Elapsed)
	}
	if optsDyn {
		root.Value(readReading)
	} else if initPhase != recordercore.PhaseIdle {
		root.Value(st.core.FormatElapsed(initOpts.Elapsed))
	}

	readLabelAndTip := func() (string, string) {
		o := initOpts
		if optsDyn {
			o = readOpts()
		}
		ph := recordercore.NormalizePhase(recordercore.Phase(o.Phase))
		reading := ""
		if ph != recordercore.PhaseIdle {
			reading = st.core.FormatElapsed(o.Elapsed)
		}
		return inPlaceLabels(i18n.ResolveLocaleIn(c), o, ph, reading)
	}

	initMetrics := curGlyphState.metrics
	root.Children(func() {
		btnStyle := button.Style{
			Variant:          button.Quiet,
			Size:             initMetrics.buttonSize,
			IconOnly:         true,
			ReduceMotionFunc: func() bool { return reduced.Get() || !readPlan().Interactive || readControlDisabled() },
		}
		if optsDyn {
			btnStyle.DisabledFunc = func() bool { return readPlan().NativeDisabled }
		} else {
			btnStyle.Disabled = initPlan.NativeDisabled
		}
		b = button.StyleButton(ui.ButtonBase(), btnStyle)

		initTok := tokens.Peek()
		initTok.ConfigureFocusRing(b, false)
		ui.Watch(tokens.Get, func(next, _ *theme.Tokens) {
			if b.Valid() && next != nil {
				next.ConfigureFocusRing(b, false)
			}
		})

		b.DimDisabled(false)
		if optsDyn {
			b.Busy(func() bool { return readCorePhase() == recordercore.PhaseProcessing }).
				Value(readReading)
		} else {
			b.Busy(initPhase == recordercore.PhaseProcessing)
			if initPhase != recordercore.PhaseIdle {
				b.Value(st.core.FormatElapsed(initOpts.Elapsed))
			}
		}
		b.AccessDisabled(func() bool {
			plan := readPlan()
			return !readEffectiveDisabled() && plan.Action == recordercore.InPlaceNoAction
		}).
			Label(func() string {
				lbl, _ := readLabelAndTip()
				return lbl
			}).
			Tooltip(func() string {
				if showTooltipSig.Get() {
					_, tip := readLabelAndTip()
					return tip
				}
				return ""
			}).
			Description(func() string {
				if !showTooltipSig.Get() {
					_, tip := readLabelAndTip()
					return tip
				}
				return ""
			})

		b.Style(
			s.Padding(0),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.BorderWidth(theme.BorderWidthBase),
			s.Dynamic(func() s.Attr {
				o := initOpts
				if optsDyn {
					o = readOpts()
				}
				tok := *tokens.Get()
				m := metricsFor(o.Size, tok.Typography)
				ph := Phase(recordercore.NormalizePhase(recordercore.Phase(o.Phase)))
				plan := readPlan()
				effDis := o.Disabled || plan.NativeDisabled || probe.Get()
				interactive := plan.Interactive && !o.Disabled && !probe.Get()

				restBg, restEdge, restInk := inPlaceFaceColors(tok, o.Appearance, ph, effDis, false, false, false)
				hoverBg, hoverEdge, hoverInk := inPlaceFaceColors(tok, o.Appearance, ph, effDis, interactive, false, false)
				pressBg, pressEdge, pressInk := inPlaceFaceColors(tok, o.Appearance, ph, effDis, interactive, interactive, false)
				_, _, focusInk := inPlaceFaceColors(tok, o.Appearance, ph, effDis, false, false, !effDis)
				disBg, disEdge, disInk := inPlaceFaceColors(tok, o.Appearance, ph, true, false, false, false)

				pressAttr := s.Pressed(s.Background(pressBg), s.BorderColor(pressEdge), s.TextColor(pressInk))
				if !interactive {
					pressAttr = s.Pressed(s.Background(restBg), s.BorderColor(restEdge), s.TextColor(restInk), s.Scale(1))
				}
				return s.Of(
					s.Width(m.Slot),
					s.Height(m.Slot),
					s.Radius(m.Slot/2),
					s.Background(restBg),
					s.BorderColor(restEdge),
					s.TextColor(restInk),
					s.Hover(s.Background(hoverBg), s.BorderColor(hoverEdge), s.TextColor(hoverInk)),
					pressAttr,
					s.Focused(s.TextColor(focusInk)),
					s.Disabled(s.Background(disBg), s.BorderColor(disEdge), s.TextColor(disInk), s.Scale(1)),
				)
			}),
		)

		// Guard against press-across-phase, press-then-ancestor-disable, and
		// keyboard auto-repeat without writing b.Disabled.
		var (
			pressedAction   recordercore.InPlaceAction
			hadFocusOnPress bool
			rejectRelease   bool
		)
		ui.Watch(func() [2]int {
			dis := 0
			if readControlDisabled() {
				dis = 1
			}
			return [2]int{int(readEffectiveAction()), dis}
		}, func(next, _ [2]int) {
			if pressedAction != recordercore.InPlaceNoAction && (recordercore.InPlaceAction(next[0]) != pressedAction || next[1] != 0) {
				pressedAction = recordercore.InPlaceNoAction
			}
		})

		readLiveControlDisabled := func() bool {
			o := initOpts
			if optsDyn {
				o = ui.Untrack(readOpts)
			}
			return o.Disabled || probe.DisabledNow()
		}
		readLiveAction := func() recordercore.InPlaceAction {
			if readLiveControlDisabled() {
				return recordercore.InPlaceNoAction
			}
			return ui.Untrack(readPlan).Action
		}
		dispatchPrimary := func() {
			if readLiveControlDisabled() || winHidden.Peek() {
				return
			}
			act := readLiveAction()
			if cb := st.actionCallback(act); cb != nil {
				cb()
			}
		}

		b.OnHover(func(in bool) {
			buttonHovered = in
			showTooltipSig.Set(st.core.SyncTooltip(false, b.Bounds().W > 0, in))
		})
		b.OnFocus(func(focused bool) {
			if !focused && !showTooltipSig.Peek() {
				showTooltipSig.Set(st.core.SyncTooltip(false, b.Bounds().W > 0, buttonHovered))
			}
		})
		b.OnKey(func(ev ui.KeyEvent) bool {
			rejectRelease = false
			if ev.Mods == 0 && ev.Key == ui.KeyEscape {
				if readLiveControlDisabled() || winHidden.Peek() || !st.CanDispatch(recordercore.ActionCancel) {
					return false
				}
				if !ev.Repeat {
					st.TriggerCancel()
				}
				return true
			}
			if ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
				if st.core.ObserveKeyDown(true, true, ev.Repeat) {
					return true
				}
				if !ev.Repeat {
					dispatchPrimary()
				}
				return true
			}
			return false
		})
		b.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerCancel || (ev.Kind == ui.PointerPress && ev.Button != 0) {
				st.core.ObservePointer(true, false, true, true)
				pressedAction = recordercore.InPlaceNoAction
				hadFocusOnPress = false
				rejectRelease = false
				return
			}
			if ev.Button != 0 {
				return
			}
			switch ev.Kind {
			case ui.PointerPress:
				st.core.ObservePointer(true, true, false, false)
				pressedAction = readLiveAction()
				hadFocusOnPress = ui.Untrack(b.Focused)
				rejectRelease = false
			case ui.PointerRelease:
				st.core.ObservePointer(true, false, true, false)
				cur := readLiveAction()
				lostFocus := hadFocusOnPress && !ui.Untrack(b.Focused)
				rejectRelease = pressedAction == recordercore.InPlaceNoAction ||
					pressedAction != cur ||
					lostFocus ||
					readLiveControlDisabled()
				pressedAction = recordercore.InPlaceNoAction
				hadFocusOnPress = false
			}
		})
		b.OnClick(func() {
			if rejectRelease {
				rejectRelease = false
				return
			}
			dispatchPrimary()
		})

		b.Children(func() {
			// Passive inner acoustic breath ring painted strictly inside the fixed circle.
			pulsePacer := newPaintPacer(c, func() ui.Element { return pulseBox })
			pulseStop = pulsePacer.stop
			pulseBox = ui.Box().
				Style(paintutil.CanvasStyle).
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true).
				DimDisabled(false)
			paintutil.RepaintOnWindowState(pulseBox)
			pulseBox.Draw(func(p *ui.Painter, r ui.Rect) {
				if !rectVisible(p, r) {
					pulsePacer.stop()
					return
				}
				dis := curGlyphState.disabled || p.Disabled()
				red := curGlyphState.reduced || p.ReduceMotion()
				if curGlyphState.phase != recordercore.PhaseRecording || dis || red {
					pulsePacer.stop()
					return
				}
				tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
				paused := curGlyphState.paused || dis || winHidden.Peek() || !winActive.Peek()
				pf := recordercore.SampleInPlacePulse(
					toCoreRect(r), p.Now(), curGlyphState.snap.RecordingAt, inPlacePulsePeriod,
					curGlyphState.signal, paused, tok.Traits.StrokeElevation,
				)
				if !pf.Visible {
					pulsePacer.stop()
					return
				}
				if pf.NeedsFrame {
					pulsePacer.request(p, ambientPace.Peek())
				} else {
					pulsePacer.stop()
				}
				blueMark := paintutil.Color(p.Theme(), tok.Accent.Blue.Mark)
				p.Border(fromCoreRect(pf.Ring), blueMark.Alpha(pf.Alpha), 2.0, pf.Ring.H/2)
			})

			glyphEl, glyphStop = mountInPlaceGlyphs(c, b, tokens, func() inPlaceGlyphState {
				return curGlyphState
			})
		})
	})

	type inPlaceSnap struct {
		opts      Options
		tok       *theme.Tokens
		reduced   bool
		winHidden bool
		winActive bool
		ancDis    bool
	}
	firstWatch := true
	ui.WatchFunc(func() inPlaceSnap {
		o := initOpts
		if optsDyn {
			o = readOpts()
		}
		return inPlaceSnap{
			opts:      o,
			tok:       tokens.Get(),
			reduced:   reduced.Get(),
			winHidden: winHidden.Get(),
			winActive: winActive.Get(),
			ancDis:    probe.Get(),
		}
	}, func(next, _ inPlaceSnap) {
		o := next.opts
		ph := recordercore.NormalizePhase(recordercore.Phase(o.Phase))
		plan := recordercore.ResolveInPlaceAction(ph, o.Disabled, o.OnStart != nil, o.OnConfirm != nil)
		controlDis := o.Disabled || next.ancDis
		effDis := o.Disabled || plan.NativeDisabled || next.ancDis
		action := plan.Action
		if controlDis {
			action = recordercore.InPlaceNoAction
		}
		st.Refresh(recordercore.ActionAvailability{
			Phase:       ph,
			Unavailable: controlDis || next.winHidden,
			HasStart:    o.OnStart != nil,
			HasConfirm:  o.OnConfirm != nil,
			HasCancel:   o.OnCancel != nil,
		}, o.OnStart, o.OnConfirm, o.OnCancel)

		animPaused := next.winHidden || !next.winActive || effDis
		signal := recordercore.RecentInPlaceSamples(o.Samples)
		metrics := metricsFor(o.Size, next.tok.Typography)

		if firstWatch {
			firstWatch = false
			return
		}

		snap := st.core.SyncPhase(ph, action, c.Now(), next.reduced, animPaused)
		curGlyphState = inPlaceGlyphState{
			phase:      ph,
			appearance: o.Appearance,
			snap:       snap,
			signal:     signal,
			metrics:    metrics,
			disabled:   effDis,
			reduced:    next.reduced,
			paused:     animPaused,
		}

		if snap.PhaseChanged {
			showTooltipSig.Set(st.core.SyncTooltip(true, b.Bounds().W > 0, buttonHovered))
		}
		if animPaused || next.reduced {
			stopAllPacers()
		}
		if pulseBox.Valid() {
			pulseBox.Repaint()
		}
		if glyphEl.Valid() {
			glyphEl.Repaint()
		}
	}, nil)

	if wantInitFocus && b.Valid() {
		b.Focus(ui.FocusOptions{PreventScroll: true})
	}

	return root
}

func inPlaceLabels(locale string, o Options, phase recordercore.Phase, reading string) (label, tip string) {
	switch phase {
	case recordercore.PhaseRecording:
		label = recorderLabelFor(locale, o.ConfirmLabel, "recorderConfirm")
	case recordercore.PhaseProcessing:
		label = recorderLabelFor(locale, o.BusyLabel, "recorderBusy")
	default:
		label = recorderLabelFor(locale, o.StartLabel, "recorderStart")
	}
	switch recordercore.ResolveInPlaceHint(phase, o.OnCancel != nil) {
	case recordercore.InPlaceHintRecordingWithCancel:
		tip = i18n.TextFor(locale, "recorderInPlaceRecordingHint", map[string]any{
			"label":   label,
			"elapsed": reading,
		})
	case recordercore.InPlaceHintRecordingNoCancel:
		tip = i18n.TextFor(locale, "recorderInPlaceRecordingNoCancelHint", map[string]any{
			"label":   label,
			"elapsed": reading,
		})
	case recordercore.InPlaceHintBusyWithCancel:
		tip = i18n.TextFor(locale, "recorderInPlaceBusyCancelHint", map[string]any{
			"label": label,
		})
	default:
		tip = label
	}
	return label, tip
}
