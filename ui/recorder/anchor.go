package recorder

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func recorderAnchor(c *ui.Context, o Options, m *recorderMotion, phase, visiblePhase Phase, amount float32, reduced, paused bool, metrics recorderMetrics, tok *theme.Tokens) ui.Element {
	ambientPace := motion.PaceOf(c, motion.CadenceAmbient)
	label, action := recorderLabel(c, o.StartLabel, "recorderStart"), o.OnStart
	if phase != Idle {
		label, action = recorderLabel(c, o.ConfirmLabel, "recorderConfirm"), o.OnConfirm
		if phase == Processing {
			action = nil
		}
	}
	b := button.StyleButton(c, ui.ButtonBase(c), button.Style{
		Variant: button.Quiet, Size: metrics.buttonSize, IconOnly: true, Disabled: action == nil, ReduceMotion: reduced,
	}).Size(metrics.inner, metrics.inner).Radius(metrics.inner/2).Padding(0).Center().Label(label).Description(label).
		Background(ui.Transparent).Border(0, ui.Transparent).Busy(phase == Processing).
		DimDisabled(phase != Processing || o.Disabled)
	if action != nil {
		b.OnClick(action)
	}
	if phase != m.phase && m.hovered {
		m.suppressTip = true
	}
	_, _, over := b.PointerPosition()
	// A newly keyed target has no committed rectangle in the first build.
	// Do not mistake that for a pointer leaving the fixed anchor.
	if m.phase == phase && b.Bounds().W > 0 && !over {
		m.suppressTip = false
	}
	if !m.suppressTip {
		b.Tooltip(label)
	}
	if b.Bounds().W > 0 {
		m.hovered = over
	}
	activation := min(1, amount/.35)
	face := ui.Transparent
	if !b.IsDisabled() {
		if b.Pressed() {
			face = tok.Action.GhostPressed
		} else if b.Hovered() {
			face = tok.Action.GhostHover
		}
	}
	inverse := tok.Surface.Inverse
	if !b.IsDisabled() {
		if b.Pressed() {
			inverse = inverse.Mix(tok.Text.OnInverse, .18)
		} else if b.Hovered() {
			inverse = inverse.Mix(tok.Text.OnInverse, .08)
		}
	}
	face = face.Mix(inverse, activation)
	diameter := metrics.inner - (metrics.inner-metrics.activeDiameter)*activation
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		if face == ui.Transparent {
			return
		}
		p.Fill(ui.Rect{X: r.X + (r.W-diameter)/2, Y: r.Y + (r.H-diameter)/2, W: diameter, H: diameter}, face, diameter/2)
	})
	micAlpha := max(0, 1-amount/.45)
	finishAlpha := max(0, (amount-.4)/.6)
	micInk := tok.Text.Primary
	if activation > .5 {
		micInk = tok.Text.OnInverse
	}
	inset := (metrics.glyphBox - metrics.iconSize) / 2
	b.Children(func() {
		ui.Box(c).Size(metrics.glyphBox, metrics.glyphBox).AccessHidden(true).Children(func() {
			if micAlpha > 0 {
				ui.Icon(c, icons.Mic()).Absolute().Top(inset).Left(inset).Size(metrics.iconSize, metrics.iconSize).
					TextColor(micInk).Opacity(micAlpha).Scale(.88+.12*micAlpha, .88+.12*micAlpha)
			}
			if finishAlpha > 0 {
				if visiblePhase == Processing {
					ui.Box(c).Size(metrics.glyphBox, metrics.glyphBox).Opacity(finishAlpha).Draw(func(p *ui.Painter, r ui.Rect) {
						drawProcessingRing(p, ambientPace, r, tok.Text.OnInverse, tok.Border.Control, reduced, paused, m.processingAt, metrics)
					})
				} else {
					ui.Icon(c, icons.Check()).Absolute().Top(inset).Left(inset).Size(metrics.iconSize, metrics.iconSize).
						TextColor(tok.Text.OnInverse).Opacity(finishAlpha).Scale(.88+.12*finishAlpha, .88+.12*finishAlpha)
				}
			}
		})
	})
	return b
}

func makeProcessingArc(radius float32) [25][2]float32 {
	var points [25][2]float32
	for i := range points {
		a := -math.Pi/2 + float64(i)/24*math.Pi*1.1
		points[i] = [2]float32{radius * float32(math.Cos(a)), radius * float32(math.Sin(a))}
	}
	return points
}

var processingArcs = [3][25][2]float32{
	SizeDefault: makeProcessingArc(7),
	SizeMedium:  makeProcessingArc(6.5),
	SizeSmall:   makeProcessingArc(5.5),
}

func drawProcessingRing(p *ui.Painter, pace motion.FramePace, r ui.Rect, ink, track ui.Color, reduced, paused bool, started time.Time, metrics recorderMetrics) {
	if !rectVisible(p, r) {
		return
	}
	radius := metrics.ringRadius
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	p.Stroke(ui.Rect{X: cx - radius, Y: cy - radius, W: 2 * radius, H: 2 * radius}, track, radius, metrics.ringStroke)
	angle := float32(0)
	if !reduced && !paused {
		angle = float32(max(0, p.Now().Sub(started))%(1200*time.Millisecond)) / float32(1200*time.Millisecond) * 360
	}
	p.Transform(ui.Rotation(angle).Then(ui.Translation(cx, cy)), 0, 0, func() {
		p.StrokePolyline(processingArcs[metrics.size][:], metrics.ringStroke, ink)
	})
	if !reduced && !paused {
		motion.RequestFrame(p, pace)
	}
}
