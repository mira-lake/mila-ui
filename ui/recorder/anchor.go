package recorder

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/recordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func recorderAnchor(c *ui.Context, o Options, m *recorderMotion, phase, visiblePhase recordercore.Phase, phaseChanged bool, processingAt time.Time, amount float32, reduced, paused bool, metrics recorderMetrics, tok *theme.Tokens) ui.Element {
	ambientPace := motion.PaceOf(c, motion.CadenceAmbient)
	label := recorderLabel(c, o.StartLabel, "recorderStart")
	actionKind := recordercore.ActionStart
	if phase != recordercore.PhaseIdle {
		label = recorderLabel(c, o.ConfirmLabel, "recorderConfirm")
		actionKind = recordercore.ActionConfirm
		if phase == recordercore.PhaseProcessing {
			actionKind = recordercore.ActionNone
		}
	}
	hasAction := recordercore.HasAnchorAction(phase, o.OnStart != nil, o.OnConfirm != nil)
	b := button.StyleButton(c, ui.ButtonBase(c), button.Style{
		Variant: button.Quiet, Size: metrics.buttonSize, IconOnly: true, Disabled: !hasAction, ReduceMotion: reduced,
	}).Size(metrics.Inner, metrics.Inner).Radius(metrics.Inner/2).Padding(0).Center().Label(label).Description(label).
		Background(ui.Transparent).Border(0, ui.Transparent).Busy(phase == recordercore.PhaseProcessing).
		DimDisabled(phase != recordercore.PhaseProcessing || o.Disabled)
	if m.CanDispatch(actionKind) {
		switch actionKind {
		case recordercore.ActionStart:
			b.OnClick(m.StartAction())
		case recordercore.ActionConfirm:
			b.OnClick(m.ConfirmAction())
		}
	}
	_, _, over := b.PointerPosition()
	if m.core.SyncAnchorTooltip(phaseChanged, b.Bounds().W > 0, over) {
		b.Tooltip(label)
	}
	af := recordercore.ResolveAnchorFrame(amount, metrics.Metrics)
	enabled := !b.IsDisabled()
	face, edge := recorderAnchorColors(tok, af.Activation, enabled && b.Hovered(), enabled && b.Pressed())
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		disc := fromCoreRect(recordercore.CenteredSquare(toCoreRect(r), af.Diameter))
		if face.A > 0 {
			p.Fill(disc, face, af.Diameter/2)
		}
		if edge.A > 0 {
			p.Stroke(disc, edge, af.Diameter/2, theme.BorderWidthBase)
		}
	})
	micInk := tok.Text.Primary
	if af.UseInverseMicInk {
		micInk = tok.Text.OnInverse
	}
	inset := (metrics.GlyphBox - metrics.iconSize) / 2
	b.Children(func() {
		ui.Box(c).Size(metrics.GlyphBox, metrics.GlyphBox).AccessHidden(true).Children(func() {
			if af.MicAlpha > 0 {
				ui.Icon(c, icons.Mic()).Absolute().Top(inset).Left(inset).Size(metrics.iconSize, metrics.iconSize).
					TextColor(micInk).Opacity(af.MicAlpha).Scale(af.MicScale, af.MicScale)
			}
			if af.FinishAlpha > 0 {
				if visiblePhase == recordercore.PhaseProcessing {
					ink, track := tok.Text.OnInverse, tok.Border.Control
					ui.Box(c).Size(metrics.GlyphBox, metrics.GlyphBox).Opacity(af.FinishAlpha).Draw(func(p *ui.Painter, r ui.Rect) {
						drawProcessingRing(p, ambientPace, r, ink, track, reduced, paused, processingAt, metrics)
					})
				} else {
					ui.Icon(c, icons.Check()).Absolute().Top(inset).Left(inset).Size(metrics.iconSize, metrics.iconSize).
						TextColor(tok.Text.OnInverse).Opacity(af.FinishAlpha).Scale(af.FinishScale, af.FinishScale)
				}
			}
		})
	})
	return b
}

func recorderAnchorColors(tok *theme.Tokens, activation float32, hovered, pressed bool) (face, edge ui.Color) {
	inverse := tok.Surface.Inverse
	switch {
	case pressed:
		face = tok.Action.GhostPressed
		inverse = inverse.Mix(tok.Text.OnInverse, .18)
	case hovered:
		face = tok.Action.GhostHover
		inverse = inverse.Mix(tok.Text.OnInverse, .08)
	}
	if face.A == 0 {
		face = paintutil.TransparentOf(inverse)
	}
	if activation > 0 && theme.ContrastRatio(tok.Surface.Inverse, tok.Surface.Canvas) < theme.ContrastNonText {
		edge = tok.Border.Floating.Alpha(activation)
	}
	return face.Mix(inverse, activation), edge
}

func drawProcessingRing(p *ui.Painter, pace motion.FramePace, r ui.Rect, ink, track ui.Color, reduced, paused bool, started time.Time, metrics recorderMetrics) {
	if !rectVisible(p, r) {
		return
	}
	radius := metrics.RingRadius
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	p.Stroke(ui.Rect{X: cx - radius, Y: cy - radius, W: 2 * radius, H: 2 * radius}, track, radius, metrics.RingStroke)
	angle := recordercore.ProcessingRingAngle(p.Now(), started, spinnerpaint.ArcPeriod, reduced, paused)
	arc := recordercore.ProcessingArcPoints(metrics.Size)
	p.Transform(ui.Rotation(angle).Then(ui.Translation(cx, cy)), 0, 0, func() {
		p.StrokePolyline(arc[:], metrics.RingStroke, ink)
	})
	if !reduced && !paused {
		motion.RequestFrame(p, pace)
	}
}
