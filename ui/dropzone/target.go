package dropzone

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/dashpath"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const dashPeriodDIP = 7.0

// strokePerimeterDashed fits uniform ~3.5px dashes around the exact measured rounded-rect
// perimeter so corners and seams never produce runt or double dashes, and smoothly closes
// the gaps into a solid line as dragGlow approaches 1.
func strokePerimeterDashed(pt *ui.Painter, path *ui.Path, r ui.Rect, rad, dragGlow float32, color s.Color) {
	seg := dashpath.RoundedRect(path, r, rad, dashPeriodDIP, ui.ButtCap)
	if seg <= 0 {
		return
	}

	glow := uimath.Clamp[float32](dragGlow, 0, 1)
	onLen := seg * (1 + glow)
	offLen := max(0.01, seg*(1-glow))
	offset := seg * 0.5 * glow
	path.Dash(offset, onLen, offLen)
	pt.StrokePath(path, 1+0.2*glow, color)
}

type targetPaintKey struct {
	tok         *theme.Tokens
	accent      s.Color
	zoneRadius  float32
	dragGlow    float32
	glowX       float32
	glowY       float32
	dragging    bool
	promptHover bool
	disabled    bool
}

func (v *dropzoneView) attachTargetOverlay(zone ui.Element, zoneRadius *ui.Animated) {
	dragGlow := newTrackedAnimated(0, smoothSpring, func() float32 {
		if v.dragging.Get() {
			return 1
		}
		return 0
	}, v.effReduced.Get)

	// Only spring glowX/glowY while actively dragging (or glow visible); jump
	// silently while idle so pointer moves over an idle dropzone emit zero frames.
	glowReduced := ui.NewMemo(func() bool {
		red := v.effReduced.Get()
		drag := v.dragging.Get()
		return red || !drag
	})
	glowX := newTrackedAnimated(0.5, smoothSpring, v.pointerNormX.Get, glowReduced.Get)
	glowY := newTrackedAnimated(0.35, smoothSpring, v.pointerNormY.Get, glowReduced.Get)

	initialized := false
	readers.WatchSnapshot(func() targetPaintKey {
		tok := v.tokReader.Get()
		acc := v.accentRead()
		rad := zoneRadius.Get()
		dg := dragGlow.Get()
		var gx, gy float32
		if dg > 0.01 {
			gx = glowX.Get()
			gy = glowY.Get()
		}
		drag := v.dragging.Get()
		hov := v.promptHovered.Get()
		dis := v.effDisabled.Get()
		return targetPaintKey{
			tok:         tok,
			accent:      acc,
			zoneRadius:  rad,
			dragGlow:    dg,
			glowX:       gx,
			glowY:       gy,
			dragging:    drag,
			promptHover: hov,
			disabled:    dis,
		}
	}, func(_, _ targetPaintKey) {
		if !initialized {
			initialized = true
			return
		}
		zone.Repaint()
	})

	zone.DrawOver(func(pt *ui.Painter, r ui.Rect) {
		if r.W <= 2 || r.H <= 2 {
			return
		}
		tok := paintutil.PaintTokens(v.tokReader.Peek(), pt.Theme())
		dis := v.ownDisabled.Peek() || pt.Disabled()
		dragging := !dis && v.dragging.Peek()
		promptHover := !dis && v.promptHovered.Peek()
		dg := dragGlow.Peek()
		if dis {
			dg = 0
		}

		accent := paintutil.Color(pt.Theme(), resolveAccentColor(ui.Untrack(v.accentRead), tok))
		edgeColor := tok.Border.Control
		if promptHover {
			edgeColor = tok.Border.Strong
		}
		if dis {
			edgeColor = tok.Disabled.Border
		}
		edgeColor = paintutil.Color(pt.Theme(), edgeColor)

		rad := min(zoneRadius.Peek(), min(r.W, r.H)/2)
		if dg > 0.01 {
			washAlpha := float32(0.085) * dg
			if tok.Mode == theme.AppearanceLight {
				washAlpha = float32(0.065) * dg
			}
			stops := [...]ui.GradientStop{
				{Color: accent.Alpha(washAlpha), At: 0},
				{Color: s.Transparent, At: 0.72},
			}
			pt.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: glowX.Peek(), Y: glowY.Peek()},
				Radius: 260,
				Oklab:  true,
				Stops:  stops[:],
			}, rad)
		}

		inset := ui.Rect{X: r.X + 0.5, Y: r.Y + 0.5, W: r.W - 1, H: r.H - 1}
		strokeRad := max(0, min(rad-0.5, min(inset.W, inset.H)/2))
		if dragging || dg >= 0.99 {
			pt.Border(inset, accent, 1.2, strokeRad)
			return
		}
		strokeCol := edgeColor
		if dg > 0.01 {
			strokeCol = edgeColor.Mix(accent, dg)
		}
		strokePerimeterDashed(pt, &v.dashPath, inset, strokeRad, dg, strokeCol)
	})
}
