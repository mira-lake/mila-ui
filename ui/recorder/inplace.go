package recorder

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/recordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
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

func inPlaceRecorder(c *ui.Context, o Options, reduced ui.Reader[bool]) ui.Element {
	ambientPace := motion.PaceOf(motion.CadenceAmbient)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	readPhase := func() recordercore.Phase { return readCorePhase(o.Phase) }
	readElapsed := func() time.Duration {
		if o.Elapsed == nil {
			return 0
		}
		return o.Elapsed()
	}
	readSamples := func() []float32 {
		if o.Samples == nil {
			return nil
		}
		return o.Samples()
	}

	root := recorderRoot(c, readPhase).DimDisabled(false)
	tokens := paintutil.ObserveTheme(root)
	effDis := paintutil.EffectiveDisabled(root)
	disProbe := paintutil.DisabledProbe(root)

	isDisabledSync := func() bool {
		if disProbe.Valid() {
			return paintutil.DisabledNow(root, disProbe)
		}
		return effDis.Peek()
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

	metrics := metricsFor(o.Size)

	readPlan := func() recordercore.InPlaceActionPlan {
		return recordercore.ResolveInPlaceAction(readPhase(), false, o.OnStart != nil, o.OnConfirm != nil)
	}
	readEffectiveDisabled := func() bool {
		return readPlan().NativeDisabled || effDis.Get()
	}
	readEffectiveAction := func() recordercore.InPlaceAction {
		if effDis.Get() {
			return recordercore.InPlaceNoAction
		}
		return readPlan().Action
	}

	root.Style(
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Width(metrics.Slot),
		s.Height(metrics.Slot),
	)

	var initPhase recordercore.Phase
	var initSamples []float32
	readers.Untrack(func() {
		initPhase = readPhase()
		initSamples = readSamples()
	})
	initPlan := recordercore.ResolveInPlaceAction(initPhase, false, o.OnStart != nil, o.OnConfirm != nil)
	initPaused := winHidden.Peek() || !winActive.Peek() || initPlan.NativeDisabled
	initSignal := recordercore.RecentInPlaceSamples(initSamples)
	initSnap := st.core.SyncPhase(initPhase, c.Now(), inPlaceTransition, reduced.Peek(), initPaused)
	refreshActions(&st.ActionSlots, initPhase, o, winHidden.Peek())

	curGlyphState := inPlaceGlyphState{
		phase:      initPhase,
		appearance: o.Appearance,
		snap:       initSnap,
		signal:     initSignal,
		disabled:   initPlan.NativeDisabled,
		reduced:    reduced.Peek(),
		paused:     initPaused,
	}

	var buttonHovered bool
	showTooltipSig := ui.NewSignal(true).OwnedWrite()

	reading := ui.NewMemo(func() string {
		if readPhase() == recordercore.PhaseIdle {
			return ""
		}
		return st.core.FormatElapsed(readElapsed())
	})
	root.Value(reading.Get)
	label := ui.NewMemo(func() string { return inPlaceLabel(i18n.ResolveLocaleIn(c), o, readPhase()) })
	readTip := func() string {
		ph := readPhase()
		elapsed := ""
		if ph == recordercore.PhaseRecording {
			elapsed = reading.Get()
		}
		return inPlaceTip(i18n.ResolveLocaleIn(c), label.Get(), elapsed, recordercore.ResolveInPlaceHint(ph, o.OnCancel != nil))
	}

	root.Children(func() {
		btnStyle := button.Style{
			Variant:  button.Quiet,
			Size:     metrics.buttonSize,
			IconOnly: true,
		}
		b = button.StyleButton(ui.ButtonBase(), btnStyle).Disabled(func() bool { return readPlan().NativeDisabled })
		paintutil.BindFocusRing(b, tokens, nil)

		b.DimDisabled(false)
		b.Busy(func() bool { return readPhase() == recordercore.PhaseProcessing }).Value(reading.Get)
		b.AccessDisabled(func() bool {
			plan := readPlan()
			return !readEffectiveDisabled() && plan.Action == recordercore.InPlaceNoAction
		}).
			Label(label.Get).
			Tooltip(func() string {
				if showTooltipSig.Get() {
					return readTip()
				}
				return ""
			}).
			Description(func() string {
				if !showTooltipSig.Get() {
					return readTip()
				}
				return ""
			})

		b.Style(
			s.Padding(0),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.BorderWidth(theme.BorderWidthBase),
			s.Width(metrics.Slot),
			s.Height(metrics.Slot),
			s.Radius(metrics.Slot/2),
			s.Dynamic(func() s.Attr {
				tok := *tokens.Get()
				ph := Phase(readPhase())
				plan := readPlan()
				ancDis := effDis.Get()
				effDisabled := plan.NativeDisabled || ancDis
				interactive := plan.Interactive && !ancDis

				if ph == Idle && o.Appearance == Quiet && interactive && !effDisabled {
					return s.Of(
						tok.Recipes.ButtonQuietIconOnly,
						s.Radius(metrics.Slot/2),
						s.TextColor(tok.Text.Secondary),
						s.Hover(s.TextColor(tok.Text.Primary)),
						s.Pressed(s.TextColor(tok.Text.Primary)),
						s.Focused(s.TextColor(tok.Text.Primary)),
					)
				}

				restBg, restEdge, restInk := inPlaceFaceColors(tok, o.Appearance, ph, effDisabled, false, false, false)
				hoverBg, hoverEdge, hoverInk := inPlaceFaceColors(tok, o.Appearance, ph, effDisabled, interactive, false, false)
				pressBg, pressEdge, pressInk := inPlaceFaceColors(tok, o.Appearance, ph, effDisabled, interactive, interactive, false)
				_, _, focusInk := inPlaceFaceColors(tok, o.Appearance, ph, effDisabled, false, false, !effDisabled)
				disBg, disEdge, disInk := inPlaceFaceColors(tok, o.Appearance, ph, true, false, false, false)

				pressAttr := s.Pressed(s.Background(pressBg), s.BorderColor(pressEdge), s.TextColor(pressInk))
				if !interactive {
					pressAttr = s.Pressed(s.Background(restBg), s.BorderColor(restEdge), s.TextColor(restInk), s.Scale(1))
				}
				return s.Of(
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

		readLiveControlDisabled := func() bool {
			blocked := isDisabledSync()
			var ph recordercore.Phase
			readers.Untrack(func() { ph = readPhase() })
			refreshActions(&st.ActionSlots, ph, o, blocked || winHidden.Peek())
			return blocked
		}
		peekLiveAction := func() uint8 {
			if readLiveControlDisabled() || winHidden.Peek() {
				return uint8(recordercore.InPlaceNoAction)
			}
			var action recordercore.InPlaceAction
			readers.Untrack(func() { action = readPlan().Action })
			return uint8(action)
		}
		dispatchAction := func(act uint8) {
			if cb := st.actionCallback(recordercore.InPlaceAction(act)); cb != nil {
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
				if !ev.Repeat {
					if act := peekLiveAction(); act != 0 {
						dispatchAction(act)
					}
				}
				return true
			}
			return false
		})
		bindRecorderPress(b, func() uint8 { return uint8(readEffectiveAction()) }, peekLiveAction, dispatchAction)

		b.Children(func() {
			// Passive inner acoustic breath ring painted strictly inside the fixed circle.
			pulseBox = ui.Box().
				Style(paintutil.CanvasStyle).
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true).
				DimDisabled(false)
			pulsePacer := mount.NewFramePacer(c, pulseBox)
			pulseStop = func() { pulsePacer.Cancel() }
			paintutil.RepaintOnWindowState(pulseBox)
			pulseBox.Draw(func(p *ui.Painter, r ui.Rect) {
				if !rectVisible(p, r) {
					pulsePacer.Cancel()
					return
				}
				dis := curGlyphState.disabled || p.Disabled()
				red := curGlyphState.reduced || p.ReduceMotion()
				if curGlyphState.phase != recordercore.PhaseRecording || dis || red {
					pulsePacer.Cancel()
					return
				}
				tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
				paused := curGlyphState.paused || dis || winHidden.Peek() || !winActive.Peek()
				now := p.Now()
				bounds := toCoreRect(r)
				pf := recordercore.SampleInPlacePulse(
					bounds, now, curGlyphState.snap.RecordingAt, inPlacePulsePeriod,
					curGlyphState.signal, paused, false,
				)
				if !pf.Visible {
					pulsePacer.Cancel()
					return
				}
				if pf.NeedsFrame {
					pulsePacer.Request(p, ambientPace.Peek())
				} else {
					pulsePacer.Cancel()
				}
				ringColor := themerecipe.RecorderPulseColor(
					tok, p.Theme(), bounds.X, bounds.Y, bounds.W, bounds.H,
					now.Sub(curGlyphState.snap.RecordingAt),
					inPlacePulsePeriod, curGlyphState.signal, paused,
				)
				p.Border(fromCoreRect(pf.Ring), ringColor, 2.0, pf.Ring.H/2)
			})

			glyphEl, glyphStop = mountInPlaceGlyphs(c, b, tokens, metrics, func() inPlaceGlyphState {
				return curGlyphState
			})
		})
	})

	type inPlaceSnap struct {
		phase     recordercore.Phase
		signal    recordercore.InPlaceSignal
		tokStamp  uint64
		reduced   bool
		winHidden bool
		winActive bool
		ancDis    bool
	}
	firstWatch := true
	readers.WatchAny(func() any {
		return inPlaceSnap{
			phase:     readPhase(),
			signal:    recordercore.RecentInPlaceSamples(readSamples()),
			tokStamp:  paintutil.TokenStamp(tokens.Get()),
			reduced:   reduced.Get(),
			winHidden: winHidden.Get(),
			winActive: winActive.Get(),
			ancDis:    effDis.Get(),
		}
	}, func(nextAny, _ any) {
		next := nextAny.(inPlaceSnap)
		ph := next.phase
		plan := recordercore.ResolveInPlaceAction(ph, false, o.OnStart != nil, o.OnConfirm != nil)
		controlDis := next.ancDis
		effDisabled := plan.NativeDisabled || next.ancDis
		refreshActions(&st.ActionSlots, ph, o, controlDis || next.winHidden)

		animPaused := next.winHidden || !next.winActive || effDisabled

		if firstWatch {
			firstWatch = false
			return
		}

		snap := st.core.SyncPhase(ph, c.Now(), inPlaceTransition, next.reduced, animPaused)
		curGlyphState = inPlaceGlyphState{
			phase:      ph,
			appearance: o.Appearance,
			snap:       snap,
			signal:     next.signal,
			disabled:   effDisabled,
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
	})

	return root
}

func inPlaceLabel(locale string, o Options, phase recordercore.Phase) string {
	switch phase {
	case recordercore.PhaseRecording:
		return recorderLabelFor(locale, prop.ReadText(o.ConfirmLabel), "recorderConfirm")
	case recordercore.PhaseProcessing:
		return recorderLabelFor(locale, prop.ReadText(o.BusyLabel), "recorderBusy")
	default:
		return recorderLabelFor(locale, prop.ReadText(o.StartLabel), "recorderStart")
	}
}

func inPlaceTip(locale, label, reading string, kind recordercore.InPlaceHintKind) string {
	switch kind {
	case recordercore.InPlaceHintRecordingWithCancel:
		return i18n.TextFor(locale, "recorderInPlaceRecordingHint", map[string]any{
			"label":   label,
			"elapsed": reading,
		})
	case recordercore.InPlaceHintRecordingNoCancel:
		return i18n.TextFor(locale, "recorderInPlaceRecordingNoCancelHint", map[string]any{
			"label":   label,
			"elapsed": reading,
		})
	case recordercore.InPlaceHintBusyWithCancel:
		return i18n.TextFor(locale, "recorderInPlaceBusyCancelHint", map[string]any{
			"label": label,
		})
	default:
		return label
	}
}
