package button

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// buttonProgress is paint-only: the original label and icon keep their geometry.
func buttonProgress(c *ui.Context, button ui.Element, style Style) {
	tok := theme.TokensOf(c)
	color := tok.Action.InlineText
	switch style.Variant {
	case Primary:
		color = tok.Action.OnPrimary
	case Danger:
		color = tok.Action.DangerText
	}
	disabledColor := tok.Disabled.Icon
	radius := tok.Radius.Control
	reduced := motion.Reduced(c, style.ReduceMotion)
	var pace motion.FramePace
	if !reduced && !style.Disabled {
		pace = motion.PaceOf(c, motion.CadenceAmbient)
	}
	availability := watchButton(c, button)
	button.DrawOver(func(p *ui.Painter, bounds ui.Rect) {
		const stroke = float32(1.5)
		if !paintutil.VisibleOverlap(bounds, p.Visible()) {
			return
		}
		if availability.disabledAtPaint(c) || style.Disabled {
			p.Stroke(bounds, disabledColor, radius, stroke)
			return
		}
		if reduced || c.WindowHidden() || !c.WindowActive() {
			p.Stroke(bounds, color, radius, stroke)
			return
		}
		// Keep the entire stroke on the existing edge, outside the content's layout.
		inset := stroke / 2
		r := ui.Rect{X: bounds.X + inset, Y: bounds.Y + inset, W: bounds.W - stroke, H: bounds.H - stroke}
		if r.W <= 0 || r.H <= 0 {
			return
		}
		rad := min(max(float64(radius-inset), 0), float64(min(r.W, r.H))/2)
		perimeter := 2*(float64(r.W+r.H)-4*rad) + 2*math.Pi*rad
		const period = 2600 * time.Millisecond
		head := paintutil.CyclePhase(p.Now(), period) * perimeter
		const segments = 40
		tail := perimeter * .24
		previous := buttonOutlinePoint(r, rad, head-tail, perimeter)
		for i := 1; i <= segments; i++ {
			fraction := float64(i) / segments
			next := buttonOutlinePoint(r, rad, head-tail+fraction*tail, perimeter)
			points := [2][2]float32{previous, next}
			p.StrokePolyline(points[:], stroke, color.Alpha(float32(fraction*fraction)))
			previous = next
		}
		motion.RequestFrame(p, pace)
	})
}

// buttonOutlinePoint follows the straight edges and circular corners at uniform speed.
func buttonOutlinePoint(r ui.Rect, radius, distance, perimeter float64) [2]float32 {
	distance = math.Mod(distance, perimeter)
	if distance < 0 {
		distance += perimeter
	}
	x, y, w, h := float64(r.X), float64(r.Y), float64(r.W), float64(r.H)
	arc := math.Pi * radius / 2
	lengths := [8]float64{w - 2*radius, arc, h - 2*radius, arc, w - 2*radius, arc, h - 2*radius, arc}
	for side, length := range lengths {
		if distance > length {
			distance -= length
			continue
		}
		switch side {
		case 0:
			return [2]float32{float32(x + radius + distance), float32(y)}
		case 2:
			return [2]float32{float32(x + w), float32(y + radius + distance)}
		case 4:
			return [2]float32{float32(x + w - radius - distance), float32(y + h)}
		case 6:
			return [2]float32{float32(x), float32(y + h - radius - distance)}
		default:
			if radius == 0 {
				continue
			}
			angle := float64(side-3)*math.Pi/4 + distance/radius
			cx, cy := x+radius, y+radius
			if side == 1 || side == 3 {
				cx = x + w - radius
			}
			if side == 3 || side == 5 {
				cy = y + h - radius
			}
			return [2]float32{float32(cx + radius*math.Cos(angle)), float32(cy + radius*math.Sin(angle))}
		}
	}
	return [2]float32{float32(x + radius), float32(y)}
}
