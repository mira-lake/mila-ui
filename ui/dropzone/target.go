package dropzone

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/dashpath"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const dashPeriodDIP = 7.0

// strokePerimeterDashed fits uniform ~3.5px dashes around the exact measured rounded-rect
// perimeter so corners and seams never produce runt or double dashes, and smoothly closes
// the gaps into a solid line as dragGlow approaches 1.
func strokePerimeterDashed(pt *ui.Painter, path *ui.Path, r ui.Rect, rad, dragGlow float32, color ui.Color) {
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

func (v *view) drawTarget(zone ui.Element, zoneRadius float32, dragging, promptHover bool, tok theme.Tokens) {
	accent := v.accent
	dragGlowTarget := float32(0)
	if dragging {
		dragGlowTarget = 1
	}
	dragGlow := dropzoneMotion(zone, "drag-glow", dragGlowTarget, smoothSpring, v.reduced)
	glowX := dropzoneMotion(zone, "glow-x", v.local.pointerNorm[0], smoothSpring, v.reduced)
	glowY := dropzoneMotion(zone, "glow-y", v.local.pointerNorm[1], smoothSpring, v.reduced)

	surfaceFill, edgeColor := tok.Surface.Base, tok.Border.Control
	if promptHover {
		surfaceFill, edgeColor = tok.Action.SecondaryHover, tok.Border.Strong
	}
	if dragging {
		surfaceFill = tok.Selection.Surface
	}
	if v.options.Disabled {
		surfaceFill, edgeColor = tok.Disabled.Surface, tok.Disabled.Border
	}
	zone.Background(surfaceFill)
	solidEdgeColor := accent
	light := tok.Mode == theme.AppearanceLight

	zone.DrawOver(func(pt *ui.Painter, r ui.Rect) {
		if r.W <= 2 || r.H <= 2 {
			return
		}
		rad := min(zoneRadius, min(r.W, r.H)/2)
		if dragGlow > 0.01 {
			washAlpha := float32(0.085) * dragGlow
			if light {
				washAlpha = float32(0.065) * dragGlow
			}
			stops := [...]ui.GradientStop{
				{Color: accent.Alpha(washAlpha), At: 0},
				{Color: ui.Transparent, At: 0.72},
			}
			pt.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: glowX, Y: glowY},
				Radius: 260,
				Oklab:  true,
				Stops:  stops[:],
			}, rad)
		}
		inset := ui.Rect{X: r.X + 0.5, Y: r.Y + 0.5, W: r.W - 1, H: r.H - 1}
		strokeRad := max(0, min(rad-0.5, min(inset.W, inset.H)/2))
		if dragging || dragGlow >= 0.99 {
			pt.Stroke(inset, solidEdgeColor, strokeRad, 1.2)
			return
		}
		strokeCol := edgeColor
		if dragGlow > 0.01 {
			strokeCol = edgeColor.Mix(solidEdgeColor, dragGlow)
		}
		strokePerimeterDashed(pt, &v.local.dashPath, inset, strokeRad, dragGlow, strokeCol)
	})
}
