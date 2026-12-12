package recorder

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/recordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Phase describes the caller-reported recording state.
type Phase uint8

const (
	// Idle shows the microphone, ready to request a recording.
	Idle Phase = iota
	// Recording shows supplied samples and elapsed time with cancel and finish.
	Recording
	// Processing keeps the strip open while the caller prepares the result.
	Processing
)

// Appearance selects the strip's surface without changing its behavior.
type Appearance uint8

const (
	// Outline uses a quiet border and the theme's surface.
	Outline Appearance = iota
	// Soft uses a softly filled surface without a visible border.
	Soft
	// Quiet shows only a quiet icon button while idle and smoothly reveals a
	// lifted bordered capsule with soft elevation as the strip expands.
	Quiet
)

// Size selects the recorder's height, anchor slot, icon scale and compact
// layout thresholds. Zero and unsupported values use SizeDefault.
type Size uint8

const (
	// SizeDefault is the standard 40-DIP recorder slot and capsule height.
	SizeDefault Size = iota
	// SizeMedium is the 36-DIP size matching button.Medium and SendButton Medium.
	SizeMedium
	// SizeSmall is the compact 28-DIP size matching button.Small and SendButton Small.
	SizeSmall
)

// Expansion selects how the capsule opens around the microphone.
type Expansion uint8

const (
	// Centered grows the control's layout width around its parent's alignment.
	Centered Expansion = iota
	// SlideLeft keeps a fixed square layout slot and reveals the capsule to its
	// left. The microphone and finish action share the same fixed center. The
	// caller supplies enough unclipped space to the left through Width.
	SlideLeft
	// SlideRight preserves the microphone slot and reveals the capsule to its right.
	SlideRight
	// SlideAuto prefers leftward expansion when it fits, otherwise chooses the
	// side with more room inside SlideBounds. The direction stays stable until
	// closing finishes, unless resizing leaves too little room for the actions.
	SlideAuto
	// InPlace keeps a fixed square layout slot matching Size and switches
	// states in place without expanding or sliding a capsule. Idle shows the
	// microphone, Recording switches in place to a calm accent-tinted live
	// four-bar equalizer (reactive to Samples when supplied) with elapsed time
	// in its tooltip and accessible value, and Processing shows a waiting arc
	// while preserving keyboard focus so Escape can still cancel.
	InPlace
)

// Options configures a controlled recording strip. Samples is amplitude
// history ordered oldest to newest; only its newest 56 values are displayed.
// Values are clamped to [0,1], and nonfinite values are treated as silence.
// Elapsed is supplied by the caller and never advances on its own.
// Size selects 40-DIP (SizeDefault), 36-DIP (SizeMedium) or 28-DIP (SizeSmall)
// geometry. Width defaults to 320 DIPs. Centered shrinks to the available
// parent width; Sliding modes keep a fixed square slot matching Size.
// SlideBounds optionally supplies the allowed horizontal area in window DIPs;
// its zero value uses the window. Width is capped to the selected side's space.
// Provide at least twice the slot width on one side, including the anchor;
// narrow strips omit time, then the waveform. Even a fixed direction reverses
// when only the other side fits both actions. Ancestors must allow the capsule
// to paint within that area without clipping.
//
// OnStart, OnConfirm and OnCancel are deferred native input actions. Set Phase
// in the caller after accepting the action. Confirm requests stopping capture;
// the caller may show Processing or return straight to Idle. These callbacks do
// not run from rendering, animation or elapsed-time changes. Nil callbacks
// disable their corresponding actions. All labels have localized defaults.
type Options struct {
	Phase                                                   Phase
	Appearance                                              Appearance
	Size                                                    Size
	Expansion                                               Expansion
	Elapsed                                                 time.Duration
	Samples                                                 []float32
	Width                                                   float32
	SlideBounds                                             ui.Rect
	Disabled, ReduceMotion                                  bool
	Label, StartLabel, CancelLabel, ConfirmLabel, BusyLabel string
	OnStart, OnConfirm, OnCancel                            func()
}

type recorderMetrics struct {
	recordercore.Metrics
	buttonSize   button.Size
	iconSize     float32
	timeFontSize float32
	busyFontSize float32
}

func metricsFor(size Size, typography theme.TypographyTokens) recorderMetrics {
	core := recordercore.MetricsFor(recordercore.Size(size))
	switch core.Size {
	case recordercore.SizeSmall:
		return recorderMetrics{
			Metrics:      core,
			buttonSize:   button.Small,
			iconSize:     button.Small.IconSize(),
			timeFontSize: typography.Micro,
			busyFontSize: typography.Caption,
		}
	default:
		return recorderMetrics{
			Metrics:      core,
			buttonSize:   button.Medium,
			iconSize:     button.Medium.IconSize(),
			timeFontSize: typography.Caption,
			busyFontSize: typography.Label,
		}
	}
}

type recorderMotion struct {
	core recordercore.StripState
	recordercore.ActionSlots
}

var recorderExpandAnim = ui.Animation{
	Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0},
}

// Recorder renders a microphone that expands into a recording capsule.
// Retain the caller's recording model per object and window. Centered owns an
// animated layout width. SlideLeft keeps that group at its fixed slot width,
// paints the capsule outside it, and preserves its anchor throughout reversal.
// SlideRight and SlideAuto retain the same slot and ownership contract.
// Configure Width rather than overriding either form's layout width afterward.
// Sliding forms must not be placed inside an ancestor that clips their reveal.
//
// Tab navigates native buttons; Enter or Space activates them. Escape cancels
// while focus is inside the active strip. Opening transfers trigger focus to
// Cancel, or to Finish if Cancel is unavailable. Processing moves focus from
// Finish to Cancel when available. Closing returns strip focus to the microphone.
// Disabled blocks input without changing caller state. The caller owns capture
// and result handling, including when the presentation is hidden or removed.
// System or explicit reduced motion removes expansion, smoothing and shimmer.
func Recorder[V OptionsValue](o V) ui.Element {
	c := ui.Current()
	readOpts, optsDyn, initOpts := readers.Source[Options](o)
	if !optsDyn {
		if initOpts.Expansion == InPlace {
			return inPlaceRecorder(c, readOpts, false, initOpts, false)
		}
		return stripRecorder(c, readOpts, false, initOpts, false, nil)
	}
	isInPlace := ui.NewMemo(func() bool {
		return readOpts().Expansion == InPlace
	})
	initCorePhase := recordercore.NormalizePhase(recordercore.Phase(initOpts.Phase))
	stripShownSig := ui.NewSignal(initCorePhase != recordercore.PhaseIdle).OwnedWrite()
	shell := ui.Row().Style(
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Dynamic(func() s.Attr {
			opts := readOpts()
			if opts.Expansion == InPlace {
				return s.NoShrink(true)
			}
			if recordercore.IsSliding(recordercore.Expansion(opts.Expansion)) {
				z := 1
				if stripShownSig.Get() || recordercore.NormalizePhase(recordercore.Phase(opts.Phase)) != recordercore.PhaseIdle {
					z = 2
				}
				return s.Of(s.NoShrink(true), s.ZIndex(z))
			}
			return s.Of(s.MinWidth(0), s.Shrink(1))
		}),
	).DimDisabled(false)

	restoreFocus := false
	shell.Children(func() {
		ui.Show(isInPlace, func() {
			cur := ui.Untrack(readOpts)
			wantFocus := restoreFocus
			restoreFocus = false
			ui.OnCleanup(func() {
				if shell.Valid() {
					restoreFocus = ui.Untrack(shell.FocusWithin)
				}
			})
			inPlaceRecorder(c, readOpts, true, cur, wantFocus)
		}, func() {
			cur := ui.Untrack(readOpts)
			wantFocus := restoreFocus
			restoreFocus = false
			ui.OnCleanup(func() {
				if shell.Valid() {
					restoreFocus = ui.Untrack(shell.FocusWithin)
				}
			})
			stripRecorder(c, readOpts, true, cur, wantFocus, stripShownSig)
		})
	})
	return shell
}

func stripRecorder(c *ui.Context, readOpts func() Options, optsDyn bool, initOpts Options, focusOnMount bool, hostShownSig *ui.Signal[bool]) ui.Element {
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	winSize := c.Size()
	reduced := mount.OptionsReduced(optsDyn, initOpts.ReduceMotion, func() bool { return readOpts().ReduceMotion })

	var m recorderMotion
	var scopeSlot, anchorSlot, cancelSlot handlepool.Slot

	initCorePhase := recordercore.NormalizePhase(recordercore.Phase(initOpts.Phase))
	root := ui.Row().Role(ui.RoleGroup)
	if optsDyn {
		root.Busy(func() bool {
			return recordercore.NormalizePhase(recordercore.Phase(readOpts().Phase)) == recordercore.PhaseProcessing
		})
	} else {
		root.Busy(initCorePhase == recordercore.PhaseProcessing)
	}
	scopeSlot.Bind(root)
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

	alive := true
	ui.OnCleanup(func() { alive = false })

	anchorBoundsSig := ui.NewSignal(ui.Rect{}).OwnedWrite()
	committedWidthSig := ui.NewSignal(float32(0)).OwnedWrite()
	var cancelMeasure func()
	ui.OnCleanup(func() {
		if cancelMeasure != nil {
			cancelMeasure()
			cancelMeasure = nil
		}
	})

	var (
		ringStopFn func()
		expandAnim *ui.Animated
		curTarget  float32
		curMetrics recorderMetrics
		curSliding bool
		curShowStr bool
		curSigW    float32
	)

	var probe *disabledProbe
	probe = attachDisabledProbe(root, true, ownDisFn, func(dis bool) {
		if dis && ringStopFn != nil {
			ringStopFn()
		}
		o := initOpts
		if optsDyn {
			o = ui.Untrack(readOpts)
		}
		ph := recordercore.NormalizePhase(recordercore.Phase(o.Phase))
		m.Refresh(recordercore.ActionAvailability{
			Phase:       ph,
			Unavailable: o.Disabled || dis || winHidden.Peek(),
			HasStart:    o.OnStart != nil,
			HasConfirm:  o.OnConfirm != nil,
			HasCancel:   o.OnCancel != nil,
		}, o.OnStart, o.OnConfirm, o.OnCancel)
	}, func(dis bool) {
		if dis && expandAnim != nil {
			expandAnim.Stop()
		}
	}, func(_ *ui.Painter, r ui.Rect) {
		if !alive {
			return
		}
		if curSliding {
			if r != anchorBoundsSig.Peek() && r.W > 0 {
				nextR := r
				c.Post(func() {
					if alive {
						anchorBoundsSig.Set(nextR)
					}
				})
			}
		} else if curShowStr && r.W > 0 && recordercore.CrossedStripThresholds(curSigW, r.W, curMetrics.Metrics) {
			nextW := r.W
			c.Post(func() {
				if alive {
					committedWidthSig.Set(nextW)
				}
			})
		}
	}, func() bool { return curSliding })
	tokens := probe.Tokens()

	readEffectiveDisabled := func() bool {
		o := initOpts
		if optsDyn {
			o = readOpts()
		}
		return o.Disabled || probe.Get()
	}
	readLiveDisabled := func() bool {
		o := initOpts
		if optsDyn {
			o = ui.Untrack(readOpts)
		}
		return o.Disabled || probe.DisabledNow()
	}
	readCorePhase := func() recordercore.Phase {
		o := initOpts
		if optsDyn {
			o = readOpts()
		}
		return recordercore.NormalizePhase(recordercore.Phase(o.Phase))
	}
	readMetrics := func() recorderMetrics {
		o := initOpts
		if optsDyn {
			o = readOpts()
		}
		return metricsFor(o.Size, tokens.Get().Typography)
	}

	initMetrics := metricsFor(initOpts.Size, tokens.Peek().Typography)
	curMetrics = initMetrics
	initSliding := recordercore.IsSliding(recordercore.Expansion(initOpts.Expansion))
	curSliding = initSliding
	initDisabled := initOpts.Disabled
	initFrame := m.core.BeginFrame(initCorePhase, c.Now(), initDisabled, winHidden.Peek(), reduced.Peek())
	curTarget = initFrame.TargetAmount
	m.Refresh(recordercore.ActionAvailability{
		Phase:       initCorePhase,
		Unavailable: initFrame.Unavailable,
		HasStart:    initOpts.OnStart != nil,
		HasConfirm:  initOpts.OnConfirm != nil,
		HasCancel:   initOpts.OnCancel != nil,
	}, initOpts.OnStart, initOpts.OnConfirm, initOpts.OnCancel)

	initAmount := initFrame.TargetAmount
	expandAnim = ui.NewAnimated(initAmount, recorderExpandAnim)
	visPhase0, visElapsed0, visSamples0, showStrip0 := m.core.ResolveContent(initCorePhase, initOpts.Elapsed, initOpts.Samples, initAmount)
	curShowStr = showStrip0
	m.core.CommitPhase(initCorePhase)

	normInitSamples, normInitCount := recordercore.NormalizeSamples(visSamples0)
	wantInitCancelFocus := focusOnMount && !initDisabled && !probe.DisabledNow() && initCorePhase != recordercore.PhaseIdle && initOpts.OnCancel != nil
	wantInitAnchorFocus := focusOnMount && !initDisabled && !probe.DisabledNow() && !wantInitCancelFocus && recordercore.HasAnchorAction(initCorePhase, initOpts.OnStart != nil, initOpts.OnConfirm != nil)
	var (
		resetSeq         uint64
		processingAt     = initFrame.ProcessingAt
		anchorHovered    bool
		anchorFocusSuppr = wantInitAnchorFocus
		showAnchorTip    = ui.NewSignal(!wantInitAnchorFocus).OwnedWrite()
		showCancelTip    = ui.NewSignal(!wantInitCancelFocus).OwnedWrite()
		showStripSig     = ui.NewSignal(showStrip0).OwnedWrite()
		visPhaseSig      = ui.NewSignal(visPhase0).OwnedWrite()
		visElapsedSig    = ui.NewSignal(visElapsed0).OwnedWrite()
		waveInputSig     = ui.NewSignal(waveformInput{
			samples:  normInitSamples,
			count:    normInitCount,
			resetSeq: 0,
			reduced:  reduced.Peek(),
			paused:   winHidden.Peek() || !winActive.Peek() || initFrame.Unavailable,
		}).OwnedWrite()
	)

	scheduleOneShotMeasure := func() {
		if !alive {
			return
		}
		probe.Repaint()
		if cancelMeasure != nil {
			return
		}
		cancelMeasure = c.After(0, func() {
			cancelMeasure = nil
			if !alive {
				return
			}
			if b := root.Bounds(); b.W > 0 && b != anchorBoundsSig.Peek() {
				anchorBoundsSig.Set(b)
			}
		})
	}

	type placementSnap struct {
		right          bool
		extent         float32
		hideUnmeasured bool
	}
	computePlacement := func(o Options, ph recordercore.Phase, amt float32, met recorderMetrics, winW float32, anchorR ui.Rect) placementSnap {
		width := recordercore.NormalizeWidth(o.Width, met.Metrics)
		if !recordercore.IsSliding(recordercore.Expansion(o.Expansion)) {
			return placementSnap{right: false, extent: width}
		}
		res := resolveSlidePlacement(&m, winW, o.SlideBounds, anchorR, o.Expansion, ph, width, amt, met)
		if res.NeedsMeasure {
			scheduleOneShotMeasure()
		}
		return placementSnap{
			right:          res.Right,
			extent:         res.Extent,
			hideUnmeasured: res.HideUnmeasured,
		}
	}
	initPlace := computePlacement(initOpts, initCorePhase, initAmount, initMetrics, winSize.Peek().Width, ui.Rect{})
	placeSig := ui.NewSignal(initPlace).OwnedWrite()

	curSigW = initPlace.extent

	// Register the primary phase & state watcher BEFORE binding child button
	// Disabled properties so FocusWithin is inspected while the old control still
	// holds focus across Recording -> Processing and active -> Idle transitions.
	type stripWatchSnap struct {
		opts      Options
		tok       *theme.Tokens
		reduced   bool
		winHidden bool
		winActive bool
		ancDis    bool
		winW      float32
		anchorR   ui.Rect
		commW     float32
	}
	firstStripWatch := true
	ui.WatchFunc(func() stripWatchSnap {
		o := initOpts
		if optsDyn {
			o = readOpts()
		}
		return stripWatchSnap{
			opts:      o,
			tok:       tokens.Get(),
			reduced:   reduced.Get(),
			winHidden: winHidden.Get(),
			winActive: winActive.Get(),
			ancDis:    probe.Get(),
			winW:      winSize.Get().Width,
			anchorR:   anchorBoundsSig.Get(),
			commW:     committedWidthSig.Get(),
		}
	}, func(next, _ stripWatchSnap) {
		if firstStripWatch {
			firstStripWatch = false
			return
		}
		o := next.opts
		ph := recordercore.NormalizePhase(recordercore.Phase(o.Phase))
		met := metricsFor(o.Size, next.tok.Typography)
		curMetrics = met
		sliding := recordercore.IsSliding(recordercore.Expansion(o.Expansion))
		curSliding = sliding
		dis := o.Disabled || next.ancDis

		frame := m.core.BeginFrame(ph, c.Now(), dis, next.winHidden, next.reduced)
		moveFocus := frame.PhaseChanged && ui.Untrack(scopeSlot.FocusWithin)
		paused := next.winHidden || !next.winActive || frame.Unavailable
		processingAt = frame.ProcessingAt
		curTarget = frame.TargetAmount

		m.Refresh(recordercore.ActionAvailability{
			Phase:       ph,
			Unavailable: frame.Unavailable,
			HasStart:    o.OnStart != nil,
			HasConfirm:  o.OnConfirm != nil,
			HasCancel:   o.OnCancel != nil,
		}, o.OnStart, o.OnConfirm, o.OnCancel)

		if frame.SuppressMotion {
			expandAnim.Jump(frame.TargetAmount)
		} else if expandAnim.Target() != frame.TargetAmount {
			expandAnim.Set(frame.TargetAmount)
		}

		amt := expandAnim.Peek()
		placeAmt := amt
		if ph == recordercore.PhaseIdle {
			m.core.CommitPhase(ph)
		} else if frame.PrevPhase == recordercore.PhaseIdle {
			// Let SlideAuto re-evaluate the reveal side on a fresh opening even
			// under ReduceMotion where expandAnim already jumped to 1.
			placeAmt = 0
		}
		pl := computePlacement(o, ph, placeAmt, met, next.winW, next.anchorR)
		placeSig.Set(pl)

		visPhase, visElapsed, visSamples, showStrip := m.core.ResolveContent(ph, o.Elapsed, o.Samples, amt)
		curShowStr = showStrip
		showStripSig.Set(showStrip)
		if hostShownSig != nil {
			hostShownSig.Set(showStrip)
		}
		visPhaseSig.Set(visPhase)
		visElapsedSig.Set(visElapsed)

		if frame.ResetWaveform {
			resetSeq++
		}
		ns, nc := recordercore.NormalizeSamples(visSamples)
		waveInputSig.Set(waveformInput{
			samples:  ns,
			count:    nc,
			resetSeq: resetSeq,
			reduced:  next.reduced,
			paused:   paused,
		})

		if frame.PhaseChanged {
			allowHoverTip := m.core.SyncAnchorTooltip(true, anchorSlot.Bounds().W > 0, anchorHovered)
			cancelEnabled := !dis && ph != recordercore.PhaseIdle && o.OnCancel != nil
			anchorEnabled := !dis && recordercore.HasAnchorAction(ph, o.OnStart != nil, o.OnConfirm != nil)
			focusTarget := recordercore.ResolveStripFocus(moveFocus, frame.PrevPhase, ph, o.OnCancel != nil, cancelEnabled, anchorEnabled)
			switch focusTarget {
			case recordercore.FocusCancel:
				showCancelTip.Set(false)
				anchorFocusSuppr = false
				showAnchorTip.Set(allowHoverTip)
				anchorSlot.CancelFocus()
				cancelSlot.RequestFocus()
			case recordercore.FocusAnchor:
				anchorFocusSuppr = true
				showAnchorTip.Set(false)
				cancelSlot.CancelFocus()
				anchorSlot.RequestFocus()
			default:
				anchorFocusSuppr = false
				showAnchorTip.Set(allowHoverTip)
				cancelSlot.CancelFocus()
				anchorSlot.CancelFocus()
			}
		}

		m.core.CommitPhase(ph)
	}, nil)

	// Mirror expandAnim settlement into showStripSig and exit snapshot cleanup
	// via ui.Watch (never reading Settled() inside Draw).
	readers.WatchSnapshot(func() struct {
		amt     float32
		settled bool
	} {
		return struct {
			amt     float32
			settled bool
		}{
			amt:     expandAnim.Get(),
			settled: expandAnim.Settled(),
		}
	}, func(next, _ struct {
		amt     float32
		settled bool
	}) {
		o := initOpts
		if optsDyn {
			o = ui.Untrack(readOpts)
		}
		ph := recordercore.NormalizePhase(recordercore.Phase(o.Phase))
		visPhase, visElapsed, visSamples, showStrip := m.core.ResolveContent(ph, o.Elapsed, o.Samples, next.amt)
		curShowStr = showStrip
		if showStripSig.Peek() != showStrip {
			showStripSig.Set(showStrip)
		}
		if hostShownSig != nil && hostShownSig.Peek() != showStrip {
			hostShownSig.Set(showStrip)
		}
		if visPhaseSig.Peek() != visPhase {
			visPhaseSig.Set(visPhase)
		}
		if visElapsedSig.Peek() != visElapsed {
			visElapsedSig.Set(visElapsed)
		}
		if !showStrip && next.settled {
			ns, nc := recordercore.NormalizeSamples(visSamples)
			cur := waveInputSig.Peek()
			if cur.count != nc || cur.samples != ns {
				cur.samples = ns
				cur.count = nc
				waveInputSig.Set(cur)
			}
		}
	})

	readLayout := func() (recordercore.StripLayout, placementSnap, recorderMetrics, float32, bool) {
		o := initOpts
		if optsDyn {
			o = readOpts()
		}
		met := readMetrics()
		sliding := recordercore.IsSliding(recordercore.Expansion(o.Expansion))
		pl := placeSig.Get()
		amt := expandAnim.Get()
		ph := recordercore.NormalizePhase(recordercore.Phase(o.Phase))
		sigW := pl.extent
		if !sliding {
			if cw := committedWidthSig.Get(); cw > 0 {
				sigW = min(pl.extent, cw)
			}
		}
		curSigW = sigW
		layout := recordercore.ResolveStripLayout(ph != recordercore.PhaseIdle, visPhaseSig.Get(), sigW, amt, met.Metrics)
		return layout, pl, met, amt, sliding
	}

	root.Value(func() string {
		if readCorePhase() == recordercore.PhaseIdle {
			return ""
		}
		return m.core.FormatElapsed(visElapsedSig.Get())
	})

	root.Style(
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Dynamic(func() s.Attr {
			_, pl, met, amt, sliding := readLayout()
			span := recordercore.StripSpan(met.Slot, pl.extent, amt)
			if sliding {
				z := 1
				if showStripSig.Get() {
					z = 2
				}
				return s.Of(
					s.Height(met.Slot),
					s.MinWidth(met.Slot),
					s.Width(met.Slot),
					s.MaxWidth(met.Slot),
					s.NoShrink(true),
					s.ZIndex(z),
				)
			}
			return s.Of(
				s.Height(met.Slot),
				s.MinWidth(met.Slot),
				s.Width(span),
				s.MaxWidth(pl.extent),
				s.Shrink(1),
			)
		}),
	)

	root.Children(func() {
		pane := ui.Row()
		if optsDyn {
			pane.Disabled(func() bool { return readOpts().Disabled })
		}
		pane.DimDisabled(false)

		// Handle Escape only while active and cancelable so unavailable or idle
		// strips never swallow Escape meant for an enclosing dialog or popover.
		pane.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 || ev.Key != ui.KeyEscape {
				return false
			}
			if readLiveDisabled() || winHidden.Peek() || !m.CanDispatch(recordercore.ActionCancel) {
				return false
			}
			if !ev.Repeat {
				m.TriggerCancel()
			}
			return true
		})

		pane.Style(s.Dynamic(func() s.Attr {
			o := initOpts
			if optsDyn {
				o = readOpts()
			}
			tok := tokens.Get()
			layout, pl, met, amt, sliding := readLayout()
			span := recordercore.StripSpan(met.Slot, pl.extent, amt)

			fill := paintutil.Color(tok.Native, tok.Surface.Base)
			edge := paintutil.Color(tok.Native, tok.Border.Subtle)
			if o.Appearance == Soft {
				fill, edge = paintutil.Color(tok.Native, tok.Surface.Subtle), s.Transparent
				if tok.Traits.StrokeElevation {
					edge = paintutil.Color(tok.Native, tok.Border.Subtle)
				}
			}
			fill = fill.Mix(paintutil.Color(tok.Native, tok.Surface.Raised), amt)
			if o.Appearance == Quiet {
				if layout.QuietReveal <= 0 {
					fill, edge = s.Transparent, s.Transparent
				} else {
					fill, edge = fill.Alpha(layout.QuietReveal), edge.Alpha(layout.QuietReveal)
				}
			}
			shadow := tok.Shadow.Subtle
			shadow.Color = paintutil.Color(tok.Native, shadow.Color).Alpha(amt)

			op := float32(1)
			if pl.hideUnmeasured {
				op = 0
			} else if o.Disabled {
				op = 0.45
			}

			attrs := []s.Attr{
				s.MinWidth(0),
				s.Height(met.Slot),
				s.Radius(met.Slot / 2),
				s.Background(fill),
				s.BorderWidth(1),
				s.BorderColor(edge),
				s.Opacity(op),
				shadow.Attr(),
			}
			if sliding {
				attrs = append(attrs, s.Position(s.Absolute), s.Top(0), s.Width(span))
				if pl.right {
					attrs = append(attrs, s.Left(0))
				} else {
					attrs = append(attrs, s.Right(0))
				}
			} else {
				attrs = append(attrs, s.Grow(1))
			}
			return s.Of(attrs...)
		}))

		pane.Children(func() {
			ui.Show(showStripSig, func() {
				// The clipped signal stays opaque through most of its travel.
				// Its actions become inert immediately when the host closes it.
				strip := ui.Row().Direction(ui.LeftToRight)
				if optsDyn {
					strip.Disabled(func() bool { return readCorePhase() == recordercore.PhaseIdle }).
						AccessHidden(func() bool { return readCorePhase() == recordercore.PhaseIdle })
				} else {
					strip.Disabled(initCorePhase == recordercore.PhaseIdle).
						AccessHidden(initCorePhase == recordercore.PhaseIdle)
				}

				strip.Style(
					s.Position(s.Absolute),
					s.Top(0),
					s.MinWidth(0),
					s.Align(s.Center),
					s.Overflow(s.ClipX),
					s.Dynamic(func() s.Attr {
						layout, pl, met, _, _ := readLayout()
						pos := s.Of(s.Left(0), s.Right(met.Inner), s.Justify(s.Start))
						if pl.right {
							pos = s.Of(s.Left(met.Inner), s.Right(0), s.Justify(s.End))
						}
						return s.Of(
							s.Height(met.Inner),
							s.Padding(0, met.StripPadX),
							s.Gap(met.StripGap),
							s.Opacity(layout.StripOpacity),
							pos,
						)
					}),
				)

				showSignalMemo := ui.NewMemo(func() bool {
					layout, _, _, _, _ := readLayout()
					return layout.ShowSignal
				})
				showTimeMemo := ui.NewMemo(func() bool {
					layout, _, _, _, _ := readLayout()
					return layout.ShowTime
				})
				isRightMemo := ui.NewMemo(func() bool {
					return placeSig.Get().right
				})
				isVisProcessingMemo := ui.NewMemo(func() bool {
					return visPhaseSig.Get() == recordercore.PhaseProcessing
				})

				renderCancel := func() {
					b := recorderButton(
						c,
						optsDyn,
						initOpts.CancelLabel,
						func() string { return readOpts().CancelLabel },
						"recorderCancel",
						icons.X(),
						initOpts.OnCancel != nil,
						func() bool {
							o := initOpts
							if optsDyn {
								o = readOpts()
							}
							return o.OnCancel != nil
						},
						func() bool { return readEffectiveDisabled() || winHidden.Get() },
						func() bool { return readLiveDisabled() || winHidden.Peek() },
						func() {
							if m.CanDispatch(recordercore.ActionCancel) {
								m.TriggerCancel()
							}
						},
						showCancelTip,
						reduced,
						readMetrics,
					)
					cancelSlot.Bind(b)
				}

				renderSignal := func() {
					ui.Show(showSignalMemo, func() {
						ui.Show(isVisProcessingMemo, func() {
							processingLabel(
								c,
								func() string {
									o := initOpts
									if optsDyn {
										o = readOpts()
									}
									return o.BusyLabel
								},
								reduced,
								func() bool {
									return !winHidden.Get() && winActive.Get() && !readEffectiveDisabled()
								},
								processingAt,
								func() bool { return placeSig.Get().right },
								readMetrics,
								tokens,
							)
						}, func() {
							waveform(
								c,
								waveInputSig.Get,
								readMetrics,
								tokens,
							)
						})
					})
				}

				renderTime := func() {
					ui.Show(showTimeMemo, func() {
						readingFn := func() string {
							return m.core.FormatElapsed(visElapsedSig.Get())
						}
						ui.Text(readingFn).
							Tooltip(readingFn).
							AccessHidden(true).
							Style(
								s.FontFeatures("tnum"),
								s.NoShrink(true),
								s.TextAlign(s.End),
								s.SingleLine(true),
								s.Ellipsis("…"),
								s.Dynamic(func() s.Attr {
									met := readMetrics()
									tok := tokens.Get()
									return s.Of(
										s.FontSize(met.timeFontSize),
										s.TextColor(tok.Text.Muted),
										s.MinWidth(met.TimeMinWidth),
										s.MaxWidth(met.TimeMaxWidth),
									)
								}),
							)
					})
				}

				strip.Children(func() {
					ui.Show(isRightMemo, func() {
						renderTime()
						renderSignal()
						renderCancel()
					}, func() {
						renderCancel()
						renderSignal()
						renderTime()
					})
				})
			})

			mountAnchor := func(activeTarget bool) {
				anchor := recorderAnchor(anchorDeps{
					c:                c,
					m:                &m,
					optsDyn:          optsDyn,
					initOpts:         initOpts,
					activeTarget:     activeTarget,
					readOpts:         readOpts,
					readPhase:        readCorePhase,
					readVisiblePhase: visPhaseSig.Get,
					readDisabled:     readEffectiveDisabled,
					readLiveDisabled: readLiveDisabled,
					readPaused: func() bool {
						return winHidden.Get() || !winActive.Get() || readEffectiveDisabled()
					},
					readRight:        func() bool { return placeSig.Get().right },
					readMetrics:      readMetrics,
					readProcessingAt: func() time.Time { return processingAt },
					expandAnim:       expandAnim,
					reduced:          reduced,
					tokens:           tokens,
					showTooltip:      showAnchorTip,
					onHoverChanged: func(in bool) {
						anchorHovered = in
						allow := m.core.SyncAnchorTooltip(false, anchorSlot.Bounds().W > 0, in)
						if in && !anchorFocusSuppr {
							showAnchorTip.Set(allow)
						} else if !in {
							anchorFocusSuppr = false
							showAnchorTip.Set(allow)
						} else {
							anchorFocusSuppr = false
							showAnchorTip.Set(allow)
						}
					},
					onFocusChanged: func(focused bool) {
						if !focused && anchorFocusSuppr {
							anchorFocusSuppr = false
							showAnchorTip.Set(m.core.SyncAnchorTooltip(false, anchorSlot.Bounds().W > 0, anchorHovered))
						}
					},
					onRingPacerRegister: func(stop func()) { ringStopFn = stop },
				})
				anchorSlot.Bind(anchor)
			}
			if optsDyn {
				isActiveAnchor := ui.NewMemo(func() bool {
					return readCorePhase() != recordercore.PhaseIdle
				})
				ui.Show(isActiveAnchor, func() {
					mountAnchor(true)
				}, func() {
					mountAnchor(false)
				})
			} else {
				mountAnchor(initCorePhase != recordercore.PhaseIdle)
			}
		})
	})

	if wantInitCancelFocus {
		if el := cancelSlot.Element(); el.Valid() {
			el.Focus(ui.FocusOptions{PreventScroll: true})
		} else {
			cancelSlot.RequestFocus()
		}
	} else if wantInitAnchorFocus {
		if el := anchorSlot.Element(); el.Valid() {
			el.Focus(ui.FocusOptions{PreventScroll: true})
		} else {
			anchorSlot.RequestFocus()
		}
	}

	_ = curTarget
	return root
}

func recorderButton(
	c *ui.Context,
	optsDyn bool,
	staticLabel string,
	readLabelOverride func() string,
	key string,
	icon *ui.SVG,
	initHasHandler bool,
	readHasHandler func() bool,
	readUnavailable func() bool,
	readLiveUnavailable func() bool,
	action func(),
	showTooltip *ui.Signal[bool],
	reduced ui.Reader[bool],
	readMetrics func() recorderMetrics,
) ui.Element {
	initMetrics := ui.Untrack(readMetrics)
	labelFn := func() string {
		val := staticLabel
		if optsDyn && readLabelOverride != nil {
			val = readLabelOverride()
		}
		return recorderLabelFor(i18n.ResolveLocaleIn(c), val, key)
	}
	btnStyle := button.Style{
		Variant:          button.Quiet,
		Size:             initMetrics.buttonSize,
		IconOnly:         true,
		ReduceMotionFunc: reduced.Get,
	}
	if optsDyn {
		btnStyle.DisabledFunc = func() bool { return !readHasHandler() }
	} else {
		btnStyle.Disabled = !initHasHandler
	}
	// Icon-only buttons use the label for their tooltip. Keep the accessible
	// name available while automatic focus handoff suppresses that tooltip.
	b := button.Button(func() string {
		if showTooltip.Get() {
			return labelFn()
		}
		return ""
	}, button.Options{Style: btnStyle, Icon: icon})
	b.Label(labelFn).
		Description(func() string {
			if !showTooltip.Get() {
				return labelFn()
			}
			return ""
		})
	b.OnHover(func(in bool) {
		if in && !showTooltip.Peek() {
			showTooltip.Set(true)
		}
	})
	b.OnFocus(func(focused bool) {
		if !focused && !showTooltip.Peek() {
			showTooltip.Set(true)
		}
	})
	b.Style(s.Dynamic(func() s.Attr {
		m := readMetrics()
		return s.Of(
			s.Width(m.CancelSize),
			s.Height(m.CancelSize),
			s.Radius(m.CancelSize/2),
		)
	}))

	// Guard against press-then-disable, focus loss, and key auto-repeat.
	var (
		pressed         bool
		hadFocusOnPress bool
		rejectRelease   bool
	)
	ui.Watch(func() [2]bool {
		return [2]bool{readHasHandler(), readUnavailable()}
	}, func(next, _ [2]bool) {
		if pressed && (!next[0] || next[1]) {
			pressed = false
		}
	})
	b.OnKey(func(ev ui.KeyEvent) bool {
		rejectRelease = false
		if ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
			if !ev.Repeat && !readLiveUnavailable() && ui.Untrack(readHasHandler) {
				action()
			}
			return true
		}
		return false
	})
	b.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerCancel || (ev.Kind == ui.PointerPress && ev.Button != 0) {
			pressed = false
			hadFocusOnPress = false
			rejectRelease = false
			return
		}
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			pressed = ui.Untrack(readHasHandler) && !readLiveUnavailable()
			hadFocusOnPress = ui.Untrack(b.Focused)
			rejectRelease = false
		case ui.PointerRelease:
			lostFocus := hadFocusOnPress && !ui.Untrack(b.Focused)
			rejectRelease = !pressed || lostFocus || readLiveUnavailable() || !ui.Untrack(readHasHandler)
			pressed = false
			hadFocusOnPress = false
		}
	})
	b.OnClick(func() {
		if rejectRelease {
			rejectRelease = false
			return
		}
		if !readLiveUnavailable() && ui.Untrack(readHasHandler) {
			action()
		}
	})
	return b
}
