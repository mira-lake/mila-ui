package recorder

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/recordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type anchorDeps struct {
	c                   *ui.Context
	m                   *recorderMotion
	optsDyn             bool
	initOpts            Options
	activeTarget        bool
	readOpts            func() Options
	readPhase           func() recordercore.Phase
	readVisiblePhase    func() recordercore.Phase
	readDisabled        func() bool
	readLiveDisabled    func() bool
	readPaused          func() bool
	readRight           func() bool
	readMetrics         func() recorderMetrics
	readProcessingAt    func() time.Time
	expandAnim          *ui.Animated
	reduced             ui.Reader[bool]
	tokens              ui.Reader[*theme.Tokens]
	showTooltip         *ui.Signal[bool]
	onHoverChanged      func(bool)
	onFocusChanged      func(bool)
	onRingPacerRegister func(func())
}

func recorderAnchor(d anchorDeps) ui.Element {
	ambientPace := motion.PaceOf(motion.CadenceAmbient)
	winHidden := d.c.WindowHidden()
	winActive := d.c.WindowActive()

	readActionKind := func() recordercore.ActionKind {
		if !d.activeTarget {
			if d.readPhase() == recordercore.PhaseIdle {
				return recordercore.ActionStart
			}
			return recordercore.ActionNone
		}
		if d.readPhase() == recordercore.PhaseRecording {
			return recordercore.ActionConfirm
		}
		return recordercore.ActionNone
	}
	readHasAction := func() bool {
		o := d.readOpts()
		if !d.activeTarget {
			return d.readPhase() == recordercore.PhaseIdle && o.OnStart != nil
		}
		return d.readPhase() == recordercore.PhaseRecording && o.OnConfirm != nil
	}
	readLabel := func() string {
		o := d.readOpts()
		loc := i18n.ResolveLocaleIn(d.c)
		if d.activeTarget {
			return recorderLabelFor(loc, o.ConfirmLabel, "recorderConfirm")
		}
		return recorderLabelFor(loc, o.StartLabel, "recorderStart")
	}

	initMetrics := ui.Untrack(d.readMetrics)
	initPhase := recordercore.NormalizePhase(recordercore.Phase(d.initOpts.Phase))
	initHasAction := (!d.activeTarget && initPhase == recordercore.PhaseIdle && d.initOpts.OnStart != nil) ||
		(d.activeTarget && initPhase == recordercore.PhaseRecording && d.initOpts.OnConfirm != nil)
	btnStyle := button.Style{
		Variant:          button.Quiet,
		Size:             initMetrics.buttonSize,
		IconOnly:         true,
		ReduceMotionFunc: d.reduced.Get,
	}
	if d.optsDyn {
		btnStyle.DisabledFunc = func() bool { return !readHasAction() }
	} else {
		btnStyle.Disabled = !initHasAction
	}
	b := button.StyleButton(ui.ButtonBase(), btnStyle)

	b.DimDisabled(false)
	if d.optsDyn {
		b.Busy(func() bool { return d.activeTarget && d.readPhase() == recordercore.PhaseProcessing })
	} else {
		b.Busy(d.activeTarget && initPhase == recordercore.PhaseProcessing)
	}
	b.Label(readLabel).
		Tooltip(func() string {
			if d.showTooltip.Get() {
				return readLabel()
			}
			return ""
		}).
		Description(func() string {
			if !d.showTooltip.Get() {
				return readLabel()
			}
			return ""
		})

	b.Style(
		s.Position(s.Absolute),
		s.Top(0),
		s.Padding(0),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.BorderColor(s.Transparent),
		s.Hover(s.Background(s.Transparent), s.BorderColor(s.Transparent)),
		s.Pressed(s.Background(s.Transparent), s.BorderColor(s.Transparent)),
		s.Disabled(s.Background(s.Transparent), s.BorderColor(s.Transparent)),
		s.Dynamic(func() s.Attr {
			metrics := d.readMetrics()
			phase := d.readPhase()
			hasAct := readHasAction()
			op := float32(1)
			if phase != recordercore.PhaseProcessing && !hasAct && !d.readDisabled() {
				op = 0.45
			}
			side := s.Right(0)
			if d.readRight() {
				side = s.Left(0)
			}
			return s.Of(
				s.Width(metrics.Inner),
				s.Height(metrics.Inner),
				s.Radius(metrics.Inner/2),
				s.Opacity(op),
				side,
			)
		}),
	)

	// Guard against press-across-phase, press-then-ancestor-disable, and
	// keyboard auto-repeat without writing b.Disabled.
	var (
		pressedKind     recordercore.ActionKind
		hadFocusOnPress bool
		rejectRelease   bool
	)
	ui.Watch(func() [3]int {
		dis := 0
		if d.readDisabled() {
			dis = 1
		}
		has := 0
		if readHasAction() {
			has = 1
		}
		return [3]int{int(readActionKind()), dis, has}
	}, func(next, _ [3]int) {
		if pressedKind != recordercore.ActionNone && (recordercore.ActionKind(next[0]) != pressedKind || next[1] != 0 || next[2] == 0) {
			pressedKind = recordercore.ActionNone
		}
	})

	dispatchCurrent := func() {
		if d.readLiveDisabled() || winHidden.Peek() {
			return
		}
		kind := ui.Untrack(readActionKind)
		if !d.m.CanDispatch(kind) {
			return
		}
		switch kind {
		case recordercore.ActionStart:
			d.m.StartAction()()
		case recordercore.ActionConfirm:
			d.m.ConfirmAction()()
		}
	}

	b.OnHover(func(in bool) {
		if d.onHoverChanged != nil {
			d.onHoverChanged(in)
		}
	})
	b.OnFocus(func(focused bool) {
		if d.onFocusChanged != nil {
			d.onFocusChanged(focused)
		}
	})
	b.OnKey(func(ev ui.KeyEvent) bool {
		rejectRelease = false
		if ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
			if !ev.Repeat {
				dispatchCurrent()
			}
			return true
		}
		return false
	})
	b.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerCancel || (ev.Kind == ui.PointerPress && ev.Button != 0) {
			pressedKind = recordercore.ActionNone
			hadFocusOnPress = false
			rejectRelease = false
			return
		}
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			kind := ui.Untrack(readActionKind)
			if ui.Untrack(readHasAction) && !d.readLiveDisabled() {
				pressedKind = kind
			} else {
				pressedKind = recordercore.ActionNone
			}
			hadFocusOnPress = ui.Untrack(b.Focused)
			rejectRelease = false
		case ui.PointerRelease:
			cur := ui.Untrack(readActionKind)
			lostFocus := hadFocusOnPress && !ui.Untrack(b.Focused)
			rejectRelease = pressedKind == recordercore.ActionNone ||
				pressedKind != cur ||
				lostFocus ||
				d.readLiveDisabled() ||
				!ui.Untrack(readHasAction)
			pressedKind = recordercore.ActionNone
			hadFocusOnPress = false
		}
	})
	b.OnClick(func() {
		if rejectRelease {
			rejectRelease = false
			return
		}
		dispatchCurrent()
	})

	// Paint the animated circular anchor disc directly without rebuilding styles.
	ui.Watch(d.expandAnim.Get, func(_, _ float32) {
		if b.Valid() {
			b.Repaint()
		}
	})
	ui.Watch(d.tokens.Get, func(_, _ *theme.Tokens) {
		if b.Valid() {
			b.Repaint()
		}
	})

	b.Draw(func(p *ui.Painter, r ui.Rect) {
		metrics := ui.Untrack(d.readMetrics)
		af := recordercore.ResolveAnchorFrame(d.expandAnim.Peek(), metrics.Metrics)
		tok := paintutil.PaintTokens(d.tokens.Peek(), p.Theme())
		enabled := !p.Disabled() && !ui.Untrack(d.readDisabled) && ui.Untrack(readHasAction)
		face, edge := recorderAnchorColors(tok, p.Theme(), af.Activation, enabled && p.Hovered(), enabled && p.Pressed())
		disc := fromCoreRect(recordercore.CenteredSquare(toCoreRect(r), af.Diameter))
		if face.A > 0 {
			p.Fill(disc, face, af.Diameter/2)
		}
		if edge.A > 0 {
			p.Border(disc, edge, theme.BorderWidthBase, af.Diameter/2)
		}
	})

	// Mirror glyph mount visibility from expandAnim via ui.Watch so unmounted
	// processing rings cannot keep scheduling repaints.
	initAF := recordercore.ResolveAnchorFrame(d.expandAnim.Peek(), initMetrics.Metrics)
	showMicSig := ui.NewSignal(initAF.MicAlpha > 0).OwnedWrite()
	showFinishSig := ui.NewSignal(initAF.FinishAlpha > 0).OwnedWrite()
	ui.Watch(func() [2]bool {
		af := recordercore.ResolveAnchorFrame(d.expandAnim.Get(), d.readMetrics().Metrics)
		return [2]bool{af.MicAlpha > 0, af.FinishAlpha > 0}
	}, func(next, _ [2]bool) {
		showMicSig.Set(next[0])
		showFinishSig.Set(next[1])
	})

	visibleProcessing := ui.NewMemo(func() bool {
		return d.readVisiblePhase() == recordercore.PhaseProcessing
	})

	b.Children(func() {
		ui.Box().Style(s.Dynamic(func() s.Attr {
			m := d.readMetrics()
			return s.Of(s.Width(m.GlyphBox), s.Height(m.GlyphBox))
		})).AccessHidden(true).Children(func() {
			ui.Show(showMicSig, func() {
				ui.Icon(icons.Mic()).Style(
					s.Position(s.Absolute),
					s.Dynamic(func() s.Attr {
						m := d.readMetrics()
						tok := d.tokens.Get()
						af := recordercore.ResolveAnchorFrame(d.expandAnim.Get(), m.Metrics)
						inset := (m.GlyphBox - m.iconSize) / 2
						micInk := tok.Text.Primary
						if af.UseInverseMicInk {
							micInk = tok.Text.OnInverse
						}
						return s.Of(
							s.Top(inset),
							s.Left(inset),
							s.Width(m.iconSize),
							s.Height(m.iconSize),
							s.TextColor(micInk),
							s.Opacity(af.MicAlpha),
							s.Scale(af.MicScale),
						)
					}),
				).AccessHidden(true)
			})

			ui.Show(showFinishSig, func() {
				ui.Show(visibleProcessing, func() {
					var ringBox ui.Element
					ringPacer := newPaintPacer(d.c, func() ui.Element { return ringBox })
					if d.onRingPacerRegister != nil {
						d.onRingPacerRegister(ringPacer.stop)
						ui.OnCleanup(func() { d.onRingPacerRegister(nil) })
					}
					ringBox = ui.Box().Style(s.Dynamic(func() s.Attr {
						m := d.readMetrics()
						af := recordercore.ResolveAnchorFrame(d.expandAnim.Get(), m.Metrics)
						return s.Of(
							s.Width(m.GlyphBox),
							s.Height(m.GlyphBox),
							s.Opacity(af.FinishAlpha),
						)
					})).AccessHidden(true)
					paintutil.RepaintOnWindowState(ringBox)
					ui.Watch(func() [3]bool {
						return [3]bool{d.reduced.Get(), d.readPaused(), d.readDisabled()}
					}, func(next, _ [3]bool) {
						if next[0] || next[1] || next[2] {
							ringPacer.stop()
						}
						if ringBox.Valid() {
							ringBox.Repaint()
						}
					})
					ringBox.Draw(func(p *ui.Painter, r ui.Rect) {
						if !rectVisible(p, r) {
							ringPacer.stop()
							return
						}
						tok := paintutil.PaintTokens(d.tokens.Peek(), p.Theme())
						ink := paintutil.Color(p.Theme(), tok.Text.OnInverse)
						track := paintutil.Color(p.Theme(), tok.Border.Control)
						red := d.reduced.Peek() || p.ReduceMotion()
						paused := d.readPaused() || ui.Untrack(d.readDisabled) || p.Disabled() || winHidden.Peek() || !winActive.Peek()
						metrics := ui.Untrack(d.readMetrics)
						started := ui.Untrack(d.readProcessingAt)
						if drawProcessingRing(p, r, ink, track, red, paused, started, metrics) {
							ringPacer.request(p, ambientPace.Peek())
						} else {
							ringPacer.stop()
						}
					})
				}, func() {
					ui.Icon(icons.Check()).Style(
						s.Position(s.Absolute),
						s.Dynamic(func() s.Attr {
							m := d.readMetrics()
							tok := d.tokens.Get()
							af := recordercore.ResolveAnchorFrame(d.expandAnim.Get(), m.Metrics)
							inset := (m.GlyphBox - m.iconSize) / 2
							return s.Of(
								s.Top(inset),
								s.Left(inset),
								s.Width(m.iconSize),
								s.Height(m.iconSize),
								s.TextColor(tok.Text.OnInverse),
								s.Opacity(af.FinishAlpha),
								s.Scale(af.FinishScale),
							)
						}),
					).AccessHidden(true)
				})
			})
		})
	})

	return b
}

func recorderAnchorColors(tok *theme.Tokens, native *ui.Theme, activation float32, hovered, pressed bool) (face, edge s.Color) {
	inverse := paintutil.Color(native, tok.Surface.Inverse)
	onInverse := paintutil.Color(native, tok.Text.OnInverse)
	switch {
	case pressed:
		face = paintutil.Color(native, tok.Action.GhostPressed)
		inverse = inverse.Mix(onInverse, .18)
	case hovered:
		face = paintutil.Color(native, tok.Action.GhostHover)
		inverse = inverse.Mix(onInverse, .08)
	}
	if face.A == 0 {
		face = paintutil.TransparentOf(inverse)
	}
	canvas := paintutil.Color(native, tok.Surface.Canvas)
	if activation > 0 && theme.ContrastRatio(paintutil.Color(native, tok.Surface.Inverse), canvas) < theme.ContrastNonText {
		edge = paintutil.Color(native, tok.Border.Floating).Alpha(activation)
	}
	return face.Mix(inverse, activation), edge
}

func drawProcessingRing(p *ui.Painter, r ui.Rect, ink, track s.Color, reduced, paused bool, started time.Time, metrics recorderMetrics) (needsFrame bool) {
	if !rectVisible(p, r) {
		return false
	}
	radius := metrics.RingRadius
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	p.Border(ui.Rect{X: cx - radius, Y: cy - radius, W: 2 * radius, H: 2 * radius}, track, metrics.RingStroke, radius)
	angle := recordercore.ProcessingRingAngle(p.Now(), started, spinnerpaint.ArcPeriod, reduced, paused)
	arc := recordercore.ProcessingArcPoints(metrics.Size)
	p.Transform(ui.Rotation(angle).Then(ui.Translation(cx, cy)), func() {
		p.StrokePolyline(arc[:], metrics.RingStroke, ink)
	})
	return !reduced && !paused
}
