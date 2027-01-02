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
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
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

// Options configures a controlled recording strip.
//
// Phase, Elapsed, Samples, and SlideBounds are live getters read reactively;
// nil defaults to Idle, 0, nil, and window bounds respectively. Samples is
// amplitude history ordered oldest to newest, clamped to [0,1] with nonfinite
// values treated as silence.
// Elapsed is supplied by the caller and never advances on its own.
//
// Appearance, Size, Expansion, Width, and action callbacks are mount-stable
// configuration. Size selects 40-DIP (SizeDefault), 36-DIP (SizeMedium) or
// 28-DIP (SizeSmall) geometry. Width defaults to 320 DIPs. Centered shrinks
// to the available parent width; Sliding modes keep a fixed square slot
// matching Size. SlideBounds optionally supplies the allowed horizontal area
// in window DIPs. Provide at least twice the slot width on one side, including
// the anchor; narrow strips omit time, then the waveform. Even a fixed
// direction reverses when only the other side fits both actions. Ancestors
// must allow the capsule to paint within that area without clipping.
//
// OnStart, OnConfirm and OnCancel are deferred native input actions. Set Phase
// in the caller after accepting the action. Nil callbacks disable their
// corresponding actions. All button labels have localized defaults. Chain
// Element.Disabled and Element.Label on the returned element, and configure
// reduced motion via theme.WithReducedMotion or motion.Adopt.
type Options struct {
	// Appearance selects the visual surface style (Outline, Soft, or Quiet).
	Appearance Appearance
	// Size selects the recorder height and anchor slot geometry; zero defaults to SizeDefault (40 DIP).
	Size Size
	// Expansion selects how the capsule opens around the anchor slot (Centered, SlideLeft, SlideRight, SlideAuto, or InPlace).
	Expansion Expansion
	// Width sets the target expanded strip width in DIPs; non-positive values default to 320 DIPs.
	Width float32

	// Phase returns the caller-owned recording phase; nil defaults to Idle.
	Phase func() Phase
	// Elapsed returns the caller-owned elapsed recording duration; nil defaults to 0.
	Elapsed func() time.Duration
	// Samples returns normalized amplitudes, oldest first. The strip shows up to
	// 56 recent samples and treats nil or empty input as silence. InPlace uses
	// the last four samples. With nil or empty input it simulates activity or
	// shows static bars under reduced motion. Supply nonempty zeros for silence.
	Samples func() []float32
	// SlideBounds returns the allowed horizontal area in window DIPs for sliding expansion; nil uses window bounds.
	SlideBounds func() ui.Rect

	// StartLabel overrides the localized accessible label and tooltip for starting a recording.
	StartLabel prop.Text
	// CancelLabel overrides the localized accessible label and tooltip for cancelling a recording.
	CancelLabel prop.Text
	// ConfirmLabel overrides the localized accessible label and tooltip for finishing a recording.
	ConfirmLabel prop.Text
	// BusyLabel overrides the localized accessible label shown while in Processing phase.
	BusyLabel prop.Text

	// OnStart is invoked when the user activates the idle microphone trigger; nil disables starting.
	OnStart func()
	// OnConfirm is invoked when the user finishes an active recording; nil disables finishing.
	OnConfirm func()
	// OnCancel is invoked when the user cancels a recording or processing phase; nil disables cancelling.
	OnCancel func()
}

type recorderMetrics struct {
	recordercore.Metrics
	buttonSize button.Size
	iconSize   float32
}

func metricsFor(size Size) recorderMetrics {
	core := recordercore.MetricsFor(recordercore.Size(size))
	switch core.Size {
	case recordercore.SizeSmall:
		return recorderMetrics{
			Metrics:    core,
			buttonSize: button.Small,
			iconSize:   button.Small.IconSize(),
		}
	default:
		return recorderMetrics{
			Metrics:    core,
			buttonSize: button.Medium,
			iconSize:   button.Medium.IconSize(),
		}
	}
}

type recorderMotion struct {
	clicks recorderClicks
	core   recordercore.StripState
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
// Disable the control with native Element.Disabled on the returned element or an
// ancestor; configure reduced motion via theme.WithReducedMotion or motion.Adopt.
func Recorder(o Options) ui.Element {
	c := ui.Current()
	reduced := motion.Reduced()
	if o.Expansion == InPlace {
		return inPlaceRecorder(c, o, reduced)
	}
	return stripRecorder(c, o, reduced)
}

func stripRecorder(c *ui.Context, o Options, reduced ui.Reader[bool]) ui.Element {
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	winSize := c.Size()

	root, readPhase := recorderRoot(c, &o)
	sliding := recordercore.IsSliding(recordercore.Expansion(o.Expansion))
	// Keep host inputs independent. Only the displayed second affects the
	// strip, and a sample update must not re-read the clock or slide bounds.
	elapsedSeconds := ui.NewMemo(func() uint64 {
		if o.Elapsed == nil || readPhase() == recordercore.PhaseIdle {
			return 0
		}
		return uint64(max(0, recorderInput(root, o.Elapsed)) / time.Second)
	})
	var samples [recordercore.WaveformBars]float32
	var sampleCount int
	sampleRev := readers.VersionMemo(func() bool {
		var raw []float32
		if o.Samples != nil && readPhase() == recordercore.PhaseRecording {
			raw = recorderInput(root, o.Samples)
		}
		next, n := recordercore.NormalizeSamples(raw)
		if sampleCount == n && samples == next {
			return false
		}
		samples, sampleCount = next, n
		return true
	})
	var slideBounds ui.Rect
	var boundsRev *ui.Memo[uint64]
	if sliding && o.SlideBounds != nil {
		boundsRev = readers.VersionMemo(func() bool {
			next := sanitizeSlideBounds(recorderInput(root, o.SlideBounds))
			if slideBounds == next {
				return false
			}
			slideBounds = next
			return true
		})
	}
	readSlideBounds := func() ui.Rect {
		if boundsRev != nil {
			boundsRev.Get()
		}
		return slideBounds
	}

	var m recorderMotion
	var anchorSlot, cancelSlot handlepool.Slot
	alive := true
	tokens := paintutil.ObserveTheme(root)
	effDis := paintutil.EffectiveDisabled(root)
	disProbe := paintutil.DisabledProbe(root)

	isDisabledSync := func() bool {
		if disProbe.Valid() {
			return paintutil.DisabledNow(root, disProbe)
		}
		return effDis.Peek()
	}
	focus := stripFocus{
		c:        c,
		root:     root,
		alive:    &alive,
		disabled: isDisabledSync,
		slots:    [2]*handlepool.Slot{&cancelSlot, &anchorSlot},
	}
	ui.OnCleanup(func() {
		alive = false
		focus.cancel()
	})

	metrics := metricsFor(o.Size)

	var anchorBounds ui.Rect
	anchorBoundsRev := ui.NewSignal[uint64](0).OwnedWrite()
	setAnchorBounds := func(r ui.Rect) {
		if anchorBounds != r {
			anchorBounds = r
			anchorBoundsRev.Set(anchorBoundsRev.Peek() + 1)
		}
	}
	getAnchorBounds := func() ui.Rect {
		_ = anchorBoundsRev.Get()
		return anchorBounds
	}
	committedWidthSig := ui.NewSignal(float32(0)).OwnedWrite()
	var cancelMeasure func()
	ui.OnCleanup(func() {
		if cancelMeasure != nil {
			cancelMeasure()
			cancelMeasure = nil
		}
	})

	type placementSnap struct {
		right          bool
		extent         float32
		hideUnmeasured bool
	}

	var (
		ringStopFn func()
		expandAnim *ui.Animated
		curShowStr bool
		curPlace   placementSnap
		placeRev   *ui.Signal[uint64]
	)
	setPlace := func(pl placementSnap) {
		if curPlace != pl {
			curPlace = pl
			placeRev.Set(placeRev.Peek() + 1)
		}
	}
	getPlace := func() placementSnap {
		_ = placeRev.Get()
		return curPlace
	}

	// A transformed clip keeps the measured bounds current when an ancestor moves.
	measure, _ := paintutil.PassiveCanvas(root, paintutil.ProbeStyle)
	measure.Draw(func(p *ui.Painter, r ui.Rect) {
		if sliding {
			p.Transform(ui.Identity, func() { p.Clip(r, 0, func() {}) })
		}
		if !alive {
			return
		}
		if sliding {
			if r != anchorBounds && r.W > 0 {
				nextR := r
				c.Post(func() {
					if alive {
						setAnchorBounds(nextR)
					}
				})
			}
		} else if curShowStr && r.W > 0 && placeRev != nil {
			sigW := curPlace.extent
			if cw := committedWidthSig.Peek(); cw > 0 {
				sigW = min(sigW, cw)
			}
			if recordercore.CrossedStripThresholds(sigW, r.W, metrics.Metrics) {
				nextW := r.W
				c.Post(func() {
					if alive {
						committedWidthSig.Set(nextW)
					}
				})
			}
		}
	})

	readLiveDisabled := func() bool {
		blocked := isDisabledSync()
		var ph recordercore.Phase
		readers.Untrack(func() { ph = readPhase() })
		refreshActions(&m.ActionSlots, ph, o, blocked || winHidden.Peek())
		return blocked
	}

	var (
		initCorePhase   recordercore.Phase
		initElapsed     time.Duration
		initSamples     []float32
		initSlideBounds ui.Rect
	)
	readers.Untrack(func() {
		initCorePhase = readPhase()
		initElapsed = time.Duration(elapsedSeconds.Get()) * time.Second
		sampleRev.Get()
		initSamples = samples[recordercore.WaveformBars-sampleCount:]
		initSlideBounds = readSlideBounds()
	})
	initFrame := m.core.BeginFrame(initCorePhase, c.Now(), false, winHidden.Peek(), reduced.Peek())
	refreshActions(&m.ActionSlots, initCorePhase, o, initFrame.Unavailable)

	initAmount := initFrame.TargetAmount
	expandAnim = ui.NewAnimated(initAmount, recorderExpandAnim)
	visPhase0, visElapsed0, _, showStrip0 := m.core.ResolveContent(initCorePhase, initElapsed, initSamples, initAmount)
	curShowStr = showStrip0
	m.core.CommitPhase(initCorePhase)

	var (
		resetSeq         uint64
		processingAt     = initFrame.ProcessingAt
		anchorHovered    bool
		anchorFocusSuppr bool
		showAnchorTip    = ui.NewSignal(true).OwnedWrite()
		showCancelTip    = ui.NewSignal(true).OwnedWrite()
		showStripSig     = ui.NewSignal(showStrip0).OwnedWrite()
		visPhaseSig      = ui.NewSignal(visPhase0).OwnedWrite()
		visElapsedSig    = ui.NewSignal(visElapsed0).OwnedWrite()
		curWaveInput     = waveformInput{
			samples:  samples,
			count:    sampleCount,
			resetSeq: 0,
			reduced:  reduced.Peek(),
			paused:   winHidden.Peek() || !winActive.Peek() || initFrame.Unavailable,
		}
		waveRevSig = ui.NewSignal(uint64(0)).OwnedWrite()
	)
	setWaveInput := func(next waveformInput) {
		if curWaveInput != next {
			curWaveInput = next
			waveRevSig.Set(waveRevSig.Peek() + 1)
		}
	}

	scheduleOneShotMeasure := func() {
		if !alive {
			return
		}
		measure.Repaint()
		if cancelMeasure != nil {
			return
		}
		cancelMeasure = c.After(0, func() {
			cancelMeasure = nil
			if !alive {
				return
			}
			if b := root.Bounds(); b.W > 0 && b != anchorBounds {
				setAnchorBounds(b)
			}
		})
	}

	computePlacement := func(ph recordercore.Phase, sb ui.Rect, amt float32, winW float32, anchorR ui.Rect) placementSnap {
		width := recordercore.NormalizeWidth(o.Width, metrics.Metrics)
		if !sliding {
			return placementSnap{right: false, extent: width}
		}
		res := resolveSlidePlacement(&m, winW, sb, anchorR, o.Expansion, ph, width, amt, metrics)
		if res.NeedsMeasure {
			scheduleOneShotMeasure()
		}
		return placementSnap{
			right:          res.Right,
			extent:         res.Extent,
			hideUnmeasured: res.HideUnmeasured,
		}
	}
	curPlace = computePlacement(initCorePhase, initSlideBounds, initAmount, winSize.Peek().Width, ui.Rect{})
	placeRev = ui.NewSignal[uint64](0).OwnedWrite()

	// Register the primary phase & state watcher BEFORE binding child button
	// Disabled properties so FocusWithin is inspected while the old control still
	// holds focus across Recording -> Processing and active -> Idle transitions.
	type stripWatchSnap struct {
		phase       recordercore.Phase
		elapsed     time.Duration
		sampleRev   uint64
		slideBounds ui.Rect
		tokStamp    uint64
		reduced     bool
		winHidden   bool
		winActive   bool
		ancDis      bool
		winW        float32
		anchorR     ui.Rect
		commW       float32
	}
	mounting := true
	stopMotion := func() {
		if ringStopFn != nil {
			ringStopFn()
		}
		expandAnim.Stop()
	}
	watchRecorder(root, stopMotion, func() stripWatchSnap {
		return stripWatchSnap{
			phase:       readPhase(),
			elapsed:     time.Duration(elapsedSeconds.Get()) * time.Second,
			sampleRev:   sampleRev.Get(),
			slideBounds: readSlideBounds(),
			tokStamp:    paintutil.TokenStamp(tokens.Get()),
			reduced:     reduced.Get(),
			winHidden:   winHidden.Get(),
			winActive:   winActive.Get(),
			ancDis:      effDis.Get(),
			winW:        winSize.Get().Width,
			anchorR:     getAnchorBounds(),
			commW:       committedWidthSig.Get(),
		}
	}, func(next stripWatchSnap) {
		if mounting {
			return
		}
		ph := next.phase
		dis := next.ancDis
		if dis {
			stopMotion()
		}

		frame := m.core.BeginFrame(ph, c.Now(), dis, next.winHidden, next.reduced)
		moveFocus := frame.PhaseChanged && ui.Untrack(root.FocusWithin)
		paused := next.winHidden || !next.winActive || frame.Unavailable
		processingAt = frame.ProcessingAt

		refreshActions(&m.ActionSlots, ph, o, frame.Unavailable)

		if frame.SuppressMotion {
			expandAnim.Jump(frame.TargetAmount)
		} else if expandAnim.Target() != frame.TargetAmount {
			expandAnim.Set(frame.TargetAmount)
		}

		amt := expandAnim.Peek()
		pl := computePlacement(ph, next.slideBounds, amt, next.winW, next.anchorR)
		setPlace(pl)

		rawSamples := samples[recordercore.WaveformBars-sampleCount:]
		visPhase, visElapsed, visSamples, showStrip := m.core.ResolveContent(ph, next.elapsed, rawSamples, amt)
		curShowStr = showStrip
		showStripSig.Set(showStrip)
		visPhaseSig.Set(visPhase)
		visElapsedSig.Set(visElapsed)

		if frame.ResetWaveform {
			resetSeq++
		}
		ns, nc := samples, sampleCount
		if ph == recordercore.PhaseIdle && showStrip {
			ns, nc = recordercore.NormalizeSamples(visSamples)
		}
		setWaveInput(waveformInput{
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
				focus.request(&cancelSlot, func() { showCancelTip.Set(true) })
			case recordercore.FocusAnchor:
				anchorFocusSuppr = true
				showAnchorTip.Set(false)
				focus.request(&anchorSlot, func() {
					anchorFocusSuppr = false
					showAnchorTip.Set(m.core.SyncAnchorTooltip(false, anchorSlot.Bounds().W > 0, anchorHovered))
				})
			default:
				anchorFocusSuppr = false
				showAnchorTip.Set(allowHoverTip)
				focus.cancel()
			}
		}

		m.core.CommitPhase(ph)
	})
	mounting = false

	// The exit snapshot is frozen during the closing animation. Release
	// it once the strip leaves the layout without resampling host inputs.
	watchRecorder(root, stopMotion, func() bool {
		return !recordercore.StripVisible(false, expandAnim.Get())
	}, func(closed bool) {
		if !closed || !curShowStr || readPhase() != recordercore.PhaseIdle {
			return
		}
		m.core.ResolveContent(recordercore.PhaseIdle, 0, nil, 0)
		curShowStr = false
		showStripSig.Set(false)
		visPhaseSig.Set(recordercore.PhaseIdle)
		visElapsedSig.Set(0)
		cur := curWaveInput
		cur.count = 0
		clear(cur.samples[:])
		setWaveInput(cur)
	})

	readLayout := func() (recordercore.StripLayout, placementSnap, float32) {
		pl := getPlace()
		amt := expandAnim.Get()
		ph := readPhase()
		sigW := pl.extent
		if !sliding {
			if cw := committedWidthSig.Get(); cw > 0 {
				sigW = min(pl.extent, cw)
			}
		}
		layout := recordercore.ResolveStripLayout(ph != recordercore.PhaseIdle, visPhaseSig.Get(), sigW, amt, metrics.Metrics)
		return layout, pl, amt
	}

	root.Value(func() string {
		if readPhase() == recordercore.PhaseIdle {
			return ""
		}
		return m.core.FormatElapsed(visElapsedSig.Get())
	})

	root.Style(
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Height(metrics.Slot),
		s.MinWidth(metrics.Slot),
		s.Dynamic(func() s.Attr {
			_, pl, amt := readLayout()
			span := recordercore.StripSpan(metrics.Slot, pl.extent, amt)
			if sliding {
				z := 1
				if showStripSig.Get() {
					z = 2
				}
				return s.Of(
					s.Width(metrics.Slot),
					s.MaxWidth(metrics.Slot),
					s.NoShrink(true),
					s.ZIndex(z),
				)
			}
			return s.Of(
				s.Width(span),
				s.MaxWidth(pl.extent),
				s.Shrink(1),
			)
		}),
	)

	root.Children(func() {
		pane := ui.Row().DimDisabled(false)
		m.clicks.observe(pane)

		// Handle Escape only while active and cancelable so unavailable or idle
		// strips never swallow Escape meant for an enclosing dialog or popover.
		var escape mount.EscapePress
		pane.OnKey(func(ev ui.KeyEvent) bool {
			if escape.Handle(ev) {
				return true
			}
			if ev.Mods != 0 || ev.Key != ui.KeyEscape {
				return false
			}
			if readLiveDisabled() || winHidden.Peek() || !m.CanDispatch(recordercore.ActionCancel) {
				return false
			}
			if !ev.Repeat {
				escape.Take()
				m.TriggerCancel()
			}
			return true
		})

		pane.Style(
			s.MinWidth(0),
			s.Height(metrics.Slot),
			s.Radius(metrics.Slot/2),
			s.BorderWidth(1),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				layout, pl, amt := readLayout()
				span := recordercore.StripSpan(metrics.Slot, pl.extent, amt)

				fill := paintutil.Color(tok.Native, tok.Surface.Base)
				edge := paintutil.Color(tok.Native, tok.Border.Subtle)
				if o.Appearance == Soft {
					fill = paintutil.Color(tok.Native, tok.Surface.Subtle)
					edge = paintutil.Color(tok.Native, themerecipe.RecorderSoftEdge(tok, false, false, false))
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
				}

				var geom s.Attr
				if sliding {
					side := s.Right(0)
					if pl.right {
						side = s.Left(0)
					}
					geom = s.Of(s.Position(s.Absolute), s.Top(0), s.Width(span), side)
				} else {
					geom = s.Grow(1)
				}
				return s.Of(
					s.Background(fill),
					s.BorderColor(edge),
					s.Opacity(op),
					shadow.Attr(),
					geom,
				)
			}),
		)

		pane.Children(func() {
			ui.Show(showStripSig.Get, func() {
				// The clipped signal stays opaque through most of its travel.
				// Its actions become inert immediately when the host closes it.
				strip := ui.Row().Direction(ui.LeftToRight)
				idle := func() bool { return readPhase() == recordercore.PhaseIdle }
				strip.Disabled(idle).AccessHidden(idle)

				strip.Style(
					s.Position(s.Absolute),
					s.Top(0),
					s.MinWidth(0),
					s.Height(metrics.Inner),
					s.Padding(0, metrics.StripPadX),
					s.Gap(metrics.StripGap),
					s.Align(s.Center),
					s.Overflow(s.ClipX),
					s.Dynamic(func() s.Attr {
						layout, pl, _ := readLayout()
						pos := s.Of(s.Left(0), s.Right(metrics.Inner), s.Justify(s.Start))
						if pl.right {
							pos = s.Of(s.Left(metrics.Inner), s.Right(0), s.Reverse(true))
						}
						return s.Of(
							s.Opacity(layout.StripOpacity),
							pos,
						)
					}),
				)

				renderCancel := func() {
					b := recorderButton(
						c,
						&m.clicks,
						o.CancelLabel,
						"recorderCancel",
						icons.X(),
						o.OnCancel != nil,
						func() bool { return effDis.Get() || winHidden.Get() || readPhase() == recordercore.PhaseIdle },
						func() bool {
							return readLiveDisabled() || winHidden.Peek() || ui.Untrack(func() bool { return readPhase() == recordercore.PhaseIdle })
						},
						func() {
							if m.CanDispatch(recordercore.ActionCancel) {
								m.TriggerCancel()
							}
						},
						showCancelTip,
						metrics,
					)
					cancelSlot.Bind(b)
				}

				renderSignal := func() {
					ui.Show(func() bool {
						layout, _, _ := readLayout()
						return layout.ShowSignal
					}, func() {
						ui.Show(func() bool {
							return visPhaseSig.Get() == recordercore.PhaseProcessing
						}, func() {
							processingLabel(
								c,
								o.BusyLabel,
								func() bool {
									return !winHidden.Get() && winActive.Get() && !effDis.Get()
								},
								processingAt,
								func() bool { return getPlace().right },
								o.Size,
								tokens,
							)
						}, func() {
							waveform(
								c,
								waveRevSig,
								func() waveformInput { return curWaveInput },
								metrics.Metrics,
								tokens,
							)
						})
					})
				}

				renderTime := func() {
					ui.Show(func() bool {
						layout, _, _ := readLayout()
						return layout.ShowTime
					}, func() {
						readingFn := func() string {
							return m.core.FormatElapsed(visElapsedSig.Get())
						}
						fontAttr := paintutil.CaptionSize(tokens)
						if metrics.Size == recordercore.SizeSmall {
							fontAttr = paintutil.MicroSize(tokens)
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
								fontAttr,
								paintutil.MutedText(tokens),
								s.MinWidth(metrics.TimeMinWidth),
								s.MaxWidth(metrics.TimeMaxWidth),
							)
					})
				}

				// Reverse the row in layout so the focused button stays mounted.
				strip.Children(func() {
					renderCancel()
					ui.Show(func() bool {
						layout, _, _ := readLayout()
						return layout.ShowSignal || layout.ShowTime
					}, func() {
						ui.Row().KeepFocus().Style(
							s.Grow(1), s.MinWidth(0), s.Height(s.Fill),
							s.Align(s.Center), s.Gap(metrics.StripGap),
							s.Reverse(func() bool { return getPlace().right }),
						).Children(func() {
							renderSignal()
							renderTime()
						})
					})
				})
			})

			mountAnchor := func(activeTarget bool) {
				anchor := recorderAnchor(anchorDeps{
					c:                c,
					m:                &m,
					o:                o,
					metrics:          metrics,
					activeTarget:     activeTarget,
					readPhase:        readPhase,
					readVisiblePhase: visPhaseSig.Get,
					readDisabled:     effDis.Get,
					readLiveDisabled: readLiveDisabled,
					readPaused: func() bool {
						return winHidden.Get() || !winActive.Get() || effDis.Get()
					},
					readRight:        func() bool { return getPlace().right },
					readProcessingAt: func() time.Time { return processingAt },
					expandAnim:       expandAnim,
					reduced:          reduced,
					tokens:           tokens,
					showTooltip:      showAnchorTip,
					onHoverChanged: func(in bool) {
						anchorHovered = in
						allow := m.core.SyncAnchorTooltip(false, anchorSlot.Bounds().W > 0, in)
						anchorFocusSuppr = false
						showAnchorTip.Set(allow)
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
			if o.Phase != nil {
				ui.Show(func() bool {
					return readPhase() != recordercore.PhaseIdle
				}, func() {
					mountAnchor(true)
				}, func() {
					mountAnchor(false)
				})
			} else {
				mountAnchor(false)
			}
		})
	})

	return root
}

func recorderButton(
	c *ui.Context,
	clicks *recorderClicks,
	labelOverride prop.Text,
	key string,
	icon *ui.SVG,
	hasHandler bool,
	readUnavailable func() bool,
	readLiveUnavailable func() bool,
	action func(),
	showTooltip *ui.Signal[bool],
	metrics recorderMetrics,
) ui.Element {
	labelFn := func() string {
		return recorderLabelFor(i18n.ResolveLocaleIn(c), prop.ReadText(labelOverride), key)
	}
	btnStyle := button.Style{
		Variant:  button.Quiet,
		Size:     metrics.buttonSize,
		IconOnly: true,
	}
	// Icon-only buttons use the label for their tooltip. Keep the accessible
	// name available while automatic focus handoff suppresses that tooltip.
	b := button.Button(func() string {
		if showTooltip.Get() {
			return labelFn()
		}
		return ""
	}, button.Options{Style: btnStyle, Icon: func() *ui.SVG { return icon }})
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
	b.Style(
		s.Width(metrics.CancelSize),
		s.Height(metrics.CancelSize),
		s.Radius(metrics.CancelSize/2),
	)
	if !hasHandler {
		b.Disabled(true)
		return b
	}

	readArmed := func() uint8 {
		if readUnavailable() {
			return 0
		}
		return uint8(recordercore.ActionCancel)
	}
	peekArmed := func() uint8 {
		if readLiveUnavailable() {
			return 0
		}
		return uint8(recordercore.ActionCancel)
	}
	b.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
			if !ev.Repeat && peekArmed() != 0 {
				action()
			}
			return true
		}
		return false
	})
	bindRecorderPress(b, clicks, readArmed, peekArmed, func(uint8) { action() })
	return b
}
