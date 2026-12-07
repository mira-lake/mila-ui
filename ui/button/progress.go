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
	r := buttonRadius(theme.TokensOf(c), style)
	buttonProgressRadii(c, button, style, [4]float32{r, r, r, r})
}

func buttonProgressRadii(c *ui.Context, button ui.Element, style Style, radii [4]float32) {
	tok := theme.TokensOf(c)
	color := tok.Action.InlineText
	trackColor := tok.Surface.Canvas.Mix(color, 0.24)
	switch style.Variant {
	case Primary:
		color = tok.Action.OnPrimary
		trackColor = tok.Action.Primary.Mix(color, 0.28)
	case Danger:
		color = tok.Action.DangerText
		trackColor = tok.Action.DangerSurface.Mix(color, 0.28)
	}
	disabledColor := tok.Disabled.Icon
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
			strokeOutlineRadii(p, bounds, radii, stroke, disabledColor)
			return
		}
		if reduced || c.WindowHidden() || !c.WindowActive() {
			strokeDashedOutlineRadii(p, bounds, radii, stroke, color)
			paintButtonBusyCue(p, bounds, radii, trackColor, color, 0.32, true)
			return
		}
		// Keep the entire stroke on the existing edge, outside the content's layout.
		inset := stroke / 2
		r := ui.Rect{X: bounds.X + inset, Y: bounds.Y + inset, W: bounds.W - stroke, H: bounds.H - stroke}
		if r.W <= 0 || r.H <= 0 {
			return
		}
		rad := clampedProgressRadii(r, radii, inset)
		perimeter := 2*float64(r.W+r.H) + (math.Pi/2-2)*(rad[0]+rad[1]+rad[2]+rad[3])
		if perimeter <= 0 {
			return
		}
		const period = 2600 * time.Millisecond
		phase := paintutil.CyclePhase(p.Now(), period)
		head := phase * perimeter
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
		paintButtonBusyCue(p, bounds, radii, trackColor, color, float32(phase), false)
		motion.RequestFrame(p, pace)
	})
}

// paintButtonBusyCue draws a restrained bottom progress rail inside the button
// without altering layout or dimming the label/icon, keeping Busy visually
// distinct from focused and disabled states even under ReduceMotion.
func paintButtonBusyCue(p *ui.Painter, bounds ui.Rect, radii [4]float32, trackColor, color ui.Color, phase float32, static bool) {
	if bounds.W < 12 || bounds.H < 12 || color.A == 0 {
		return
	}
	barH := float32(2)
	sideInset := max(float32(4), min(bounds.W*0.18, max(radii[2], radii[3])*0.65))
	trackW := bounds.W - 2*sideInset
	if trackW < 8 {
		sideInset = 3
		trackW = bounds.W - 2*sideInset
	}
	if trackW <= 2 {
		return
	}
	barY := bounds.Y + bounds.H - barH - 2.5
	trackRect := ui.Rect{X: bounds.X + sideInset, Y: barY, W: trackW, H: barH}
	p.Fill(trackRect, trackColor, barH/2)

	segW := max(float32(6), trackW*0.36)
	if segW > trackW {
		segW = trackW
	}
	var segX float32
	if static {
		segX = trackRect.X + (trackW-segW)*phase
	} else {
		// Smooth ping-pong glide along the bottom rail in sync with the comet.
		t := 0.5 - 0.5*float32(math.Cos(float64(phase)*2*math.Pi))
		segX = trackRect.X + (trackW-segW)*t
	}
	segRect := ui.Rect{X: segX, Y: barY, W: segW, H: barH}
	p.Fill(segRect, color, barH/2)
}

func strokeDashedOutlineRadii(p *ui.Painter, bounds ui.Rect, radii [4]float32, stroke float32, color ui.Color) {
	if radii[0] == radii[1] && radii[1] == radii[2] && radii[2] == radii[3] {
		p.StrokeDashed(bounds, color, radii[0], stroke)
		return
	}
	inset := stroke / 2
	r := ui.Rect{X: bounds.X + inset, Y: bounds.Y + inset, W: bounds.W - stroke, H: bounds.H - stroke}
	if r.W <= 0 || r.H <= 0 {
		return
	}
	rad := clampedProgressRadii(r, radii, inset)
	perimeter := 2*float64(r.W+r.H) + (math.Pi/2-2)*(rad[0]+rad[1]+rad[2]+rad[3])
	if perimeter <= 0 {
		return
	}
	const dashLen = 6.0
	const gapLen = 4.0
	step := dashLen + gapLen
	for d := 0.0; d < perimeter; d += step {
		end := min(d+dashLen, perimeter)
		prev := buttonOutlinePoint(r, rad, d, perimeter)
		const sub = 4
		for i := 1; i <= sub; i++ {
			next := buttonOutlinePoint(r, rad, d+(end-d)*float64(i)/sub, perimeter)
			pts := [2][2]float32{prev, next}
			p.StrokePolyline(pts[:], stroke, color)
			prev = next
		}
	}
}

func clampedProgressRadii(r ui.Rect, radii [4]float32, inset float32) [4]float64 {
	w, h := float64(r.W), float64(r.H)
	var out [4]float64
	for i, raw := range radii {
		out[i] = max(float64(raw-inset), 0)
	}
	scale := 1.0
	if s := out[0] + out[1]; s > w && s > 0 {
		scale = min(scale, w/s)
	}
	if s := out[3] + out[2]; s > w && s > 0 {
		scale = min(scale, w/s)
	}
	if s := out[0] + out[3]; s > h && s > 0 {
		scale = min(scale, h/s)
	}
	if s := out[1] + out[2]; s > h && s > 0 {
		scale = min(scale, h/s)
	}
	if scale < 1 {
		for i := range out {
			out[i] *= scale
		}
	}
	return out
}

func strokeOutlineRadii(p *ui.Painter, bounds ui.Rect, radii [4]float32, stroke float32, color ui.Color) {
	if radii[0] == radii[1] && radii[1] == radii[2] && radii[2] == radii[3] {
		p.Stroke(bounds, color, radii[0], stroke)
		return
	}
	inset := stroke / 2
	r := ui.Rect{X: bounds.X + inset, Y: bounds.Y + inset, W: bounds.W - stroke, H: bounds.H - stroke}
	if r.W <= 0 || r.H <= 0 {
		return
	}
	rad := clampedProgressRadii(r, radii, inset)
	tl, tr, br, bl := float32(rad[0]), float32(rad[1]), float32(rad[2]), float32(rad[3])
	const k = float32(0.55228475)
	x, y, w, h := r.X, r.Y, r.W, r.H
	var path ui.Path
	path.MoveTo(x+tl, y)
	path.LineTo(x+w-tr, y)
	if tr > 0 {
		path.CubeTo(x+w-tr+tr*k, y, x+w, y+tr-tr*k, x+w, y+tr)
	}
	path.LineTo(x+w, y+h-br)
	if br > 0 {
		path.CubeTo(x+w, y+h-br+br*k, x+w-br+br*k, y+h, x+w-br, y+h)
	}
	path.LineTo(x+bl, y+h)
	if bl > 0 {
		path.CubeTo(x+bl-bl*k, y+h, x, y+h-bl+bl*k, x, y+h-bl)
	}
	path.LineTo(x, y+tl)
	if tl > 0 {
		path.CubeTo(x, y+tl-tl*k, x+tl-tl*k, y, x+tl, y)
	}
	path.Close()
	p.StrokePath(&path, stroke, color)
}

// buttonOutlinePoint follows the straight edges and circular corners at uniform speed.
func buttonOutlinePoint(r ui.Rect, radii [4]float64, distance, perimeter float64) [2]float32 {
	distance = math.Mod(distance, perimeter)
	if distance < 0 {
		distance += perimeter
	}
	x, y, w, h := float64(r.X), float64(r.Y), float64(r.W), float64(r.H)
	tl, tr, br, bl := radii[0], radii[1], radii[2], radii[3]
	lengths := [8]float64{
		w - tl - tr,
		math.Pi * tr / 2,
		h - tr - br,
		math.Pi * br / 2,
		w - br - bl,
		math.Pi * bl / 2,
		h - bl - tl,
		math.Pi * tl / 2,
	}
	for side, length := range lengths {
		if length <= 0 {
			continue
		}
		if distance > length {
			distance -= length
			continue
		}
		switch side {
		case 0:
			return [2]float32{float32(x + tl + distance), float32(y)}
		case 2:
			return [2]float32{float32(x + w), float32(y + tr + distance)}
		case 4:
			return [2]float32{float32(x + w - br - distance), float32(y + h)}
		case 6:
			return [2]float32{float32(x), float32(y + h - bl - distance)}
		default:
			var rad, cx, cy float64
			switch side {
			case 1:
				rad, cx, cy = tr, x+w-tr, y+tr
			case 3:
				rad, cx, cy = br, x+w-br, y+h-br
			case 5:
				rad, cx, cy = bl, x+bl, y+h-bl
			case 7:
				rad, cx, cy = tl, x+tl, y+tl
			}
			if rad == 0 {
				continue
			}
			angle := float64(side-3)*math.Pi/4 + distance/rad
			return [2]float32{float32(cx + rad*math.Cos(angle)), float32(cy + rad*math.Sin(angle))}
		}
	}
	return [2]float32{float32(x + tl), float32(y)}
}
