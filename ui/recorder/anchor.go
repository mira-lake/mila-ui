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
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type anchorDeps struct {
	c                   *ui.Context
	m                   *recorderMotion
	o                   Options
	metrics             recorderMetrics
	activeTarget        bool
	readPhase           func() recordercore.Phase
	readVisiblePhase    func() recordercore.Phase
	readDisabled        func() bool
	readLiveDisabled    func() bool
	readPaused          func() bool
	readRight           func() bool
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
	m := d.metrics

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
		if !d.activeTarget {
			return d.readPhase() == recordercore.PhaseIdle && d.o.OnStart != nil
		}
		return d.readPhase() == recordercore.PhaseRecording && d.o.OnConfirm != nil
	}
	readLabel := func() string {
		loc := i18n.ResolveLocaleIn(d.c)
		if d.activeTarget {
			return recorderLabelFor(loc, prop.ReadText(d.o.ConfirmLabel), "recorderConfirm")
		}
		return recorderLabelFor(loc, prop.ReadText(d.o.StartLabel), "recorderStart")
	}

	btnStyle := button.Style{
		Variant:  button.Quiet,
		Size:     m.buttonSize,
		IconOnly: true,
	}
	b := button.StyleButton(ui.ButtonBase(), btnStyle).Disabled(func() bool { return !readHasAction() })
	b.DimDisabled(false)
	b.Busy(func() bool { return d.activeTarget && d.readPhase() == recordercore.PhaseProcessing })
	b.Label(readLabel).
		Tooltip(func() string {
			if d.showTooltip.Get() && d.readPhase() != recordercore.PhaseProcessing {
				return readLabel()
			}
			return ""
		}).
		Description(func() string {
			if d.readPhase() == recordercore.PhaseProcessing {
				return recorderLabelFor(i18n.ResolveLocaleIn(d.c), prop.ReadText(d.o.BusyLabel), "recorderBusy")
			}
			if !d.showTooltip.Get() {
				return readLabel()
			}
			return ""
		})

	b.Style(
		s.Position(s.Absolute),
		s.Top(0),
		s.Width(m.Inner),
		s.Height(m.Inner),
		s.Radius(m.Inner/2),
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
			return s.Of(s.Opacity(op), side)
		}),
	)

	readArmedAction := func() uint8 {
		if d.readDisabled() || winHidden.Get() || !readHasAction() {
			return uint8(recordercore.ActionNone)
		}
		return uint8(readActionKind())
	}
	peekArmedAction := func() uint8 {
		if d.readLiveDisabled() || winHidden.Peek() || !ui.Untrack(readHasAction) {
			return uint8(recordercore.ActionNone)
		}
		var kind recordercore.ActionKind
		readers.Untrack(func() { kind = readActionKind() })
		if !d.m.CanDispatch(kind) {
			return uint8(recordercore.ActionNone)
		}
		return uint8(kind)
	}
	dispatchAction := func(act uint8) {
		switch recordercore.ActionKind(act) {
		case recordercore.ActionStart:
			if fn := d.m.StartAction(); fn != nil {
				fn()
			}
		case recordercore.ActionConfirm:
			if fn := d.m.ConfirmAction(); fn != nil {
				fn()
			}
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
		if ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
			if !ev.Repeat {
				if act := peekArmedAction(); act != 0 {
					dispatchAction(act)
				}
			}
			return true
		}
		return false
	})

	// Paint the animated circular anchor disc directly without rebuilding styles.
	ui.Watch(d.expandAnim.Get, func(_, _ float32) {
		if b.Valid() {
			b.Repaint()
		}
	})
	readers.WatchUint64(func() uint64 {
		return paintutil.TokenStamp(d.tokens.Get())
	}, func(_, _ uint64) {
		if b.Valid() {
			b.Repaint()
		}
	})

	b.Draw(func(p *ui.Painter, r ui.Rect) {
		af := recordercore.ResolveAnchorFrame(d.expandAnim.Peek(), m.Metrics)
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
	initAF := recordercore.ResolveAnchorFrame(d.expandAnim.Peek(), m.Metrics)
	showMicSig := ui.NewSignal(initAF.MicAlpha > 0).OwnedWrite()
	showFinishSig := ui.NewSignal(initAF.FinishAlpha > 0).OwnedWrite()
	readers.WatchUint64(func() uint64 {
		af := recordercore.ResolveAnchorFrame(d.expandAnim.Get(), m.Metrics)
		var bits uint64
		if af.MicAlpha > 0 {
			bits |= 1 << 0
		}
		if af.FinishAlpha > 0 {
			bits |= 1 << 1
		}
		return bits
	}, func(next, _ uint64) {
		showMicSig.Set(next&(1<<0) != 0)
		showFinishSig.Set(next&(1<<1) != 0)
	})

	// The new hit box can still cover the microphone before the check appears.
	bindRecorderPress(b, &d.m.clicks, readArmedAction, func() uint8 {
		if d.activeTarget && !showFinishSig.Peek() {
			return uint8(recordercore.ActionNone)
		}
		return peekArmedAction()
	}, dispatchAction)

	inset := (m.GlyphBox - m.iconSize) / 2
	b.Children(func() {
		ui.Box().Style(s.Width(m.GlyphBox), s.Height(m.GlyphBox)).AccessHidden(true).Children(func() {
			ui.Show(showMicSig, func() {
				ui.Icon(icons.Mic()).Style(
					s.Position(s.Absolute),
					s.Top(inset),
					s.Left(inset),
					s.Width(m.iconSize),
					s.Height(m.iconSize),
					s.Dynamic(func() s.Attr {
						tok := d.tokens.Get()
						af := recordercore.ResolveAnchorFrame(d.expandAnim.Get(), m.Metrics)
						micInk := tok.Text.Primary
						if af.UseInverseMicInk {
							micInk = tok.Text.OnInverse
						}
						return s.Of(
							s.TextColor(micInk),
							s.Opacity(af.MicAlpha),
							s.Scale(af.MicScale),
						)
					}),
				).AccessHidden(true)
			})

			ui.Show(showFinishSig, func() {
				ui.Show(func() bool {
					return d.readVisiblePhase() == recordercore.PhaseProcessing
				}, func() {
					ringBox := ui.Box().Style(
						s.Width(m.GlyphBox),
						s.Height(m.GlyphBox),
						s.Opacity(func() float32 {
							return recordercore.ResolveAnchorFrame(d.expandAnim.Get(), m.Metrics).FinishAlpha
						}),
					).AccessHidden(true)
					ringPacer := mount.NewFramePacer(d.c, ringBox)
					if d.onRingPacerRegister != nil {
						d.onRingPacerRegister(func() { ringPacer.Cancel() })
						ui.OnCleanup(func() { d.onRingPacerRegister(nil) })
					}
					paintutil.RepaintOnWindowState(ringBox)
					readers.WatchUint64(func() uint64 {
						var bits uint64
						if d.reduced.Get() {
							bits |= 1 << 0
						}
						if d.readPaused() {
							bits |= 1 << 1
						}
						return bits
					}, func(next, _ uint64) {
						if next != 0 {
							ringPacer.Cancel()
						}
						if ringBox.Valid() {
							ringBox.Repaint()
						}
					})
					ringBox.Draw(func(p *ui.Painter, r ui.Rect) {
						if !rectVisible(p, r) {
							ringPacer.Cancel()
							return
						}
						tok := paintutil.PaintTokens(d.tokens.Peek(), p.Theme())
						ink := paintutil.Color(p.Theme(), tok.Text.OnInverse)
						track := paintutil.Color(p.Theme(), tok.Border.Control)
						red := d.reduced.Peek() || p.ReduceMotion()
						// The finish button is disabled during processing even when
						// the recorder itself is active.
						paused := d.readPaused()
						var started time.Time
						readers.Untrack(func() { started = d.readProcessingAt() })
						if drawProcessingRing(p, r, ink, track, red, paused, started, m) {
							ringPacer.Request(p, ambientPace.Peek())
						} else {
							ringPacer.Cancel()
						}
					})
				}, func() {
					ui.Icon(icons.Check()).Style(
						s.Position(s.Absolute),
						s.Top(inset),
						s.Left(inset),
						s.Width(m.iconSize),
						s.Height(m.iconSize),
						s.Dynamic(func() s.Attr {
							tok := d.tokens.Get()
							af := recordercore.ResolveAnchorFrame(d.expandAnim.Get(), m.Metrics)
							return s.Of(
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
	inverse := themerecipe.InverseActionSurface(tok, native, hovered, pressed)
	switch {
	case pressed:
		face = paintutil.Color(native, tok.Action.GhostPressed)
	case hovered:
		face = paintutil.Color(native, tok.Action.GhostHover)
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
