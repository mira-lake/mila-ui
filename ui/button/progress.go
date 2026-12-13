package button

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var progressCanvasStyle = s.Of(
	s.Position(s.Absolute),
	s.Insets(-theme.BorderWidthBase),
	s.ZIndex(50),
)

// drawPacedButtonCanvas keeps a paint scheduled only while draw reports motion.
func drawPacedButtonCanvas(canvas ui.Element, pace ui.Reader[motion.FramePace], draw func(*ui.Painter, ui.Rect) bool) {
	timer := paintutil.NewRepaintTimer(canvas)
	canvas.Draw(func(p *ui.Painter, bounds ui.Rect) {
		if draw(p, bounds) {
			timer.Request(p, motion.BoundedFrameDelay(pace.Peek().EffectiveFPS(p.Accelerated()), 0))
		} else {
			timer.Cancel()
		}
	})
}

// attachButtonProgress paints a busy outline sweep on an internal child canvas
// without touching button's Draw or DrawOver slots or changing layout geometry.
func attachButtonProgress(b ui.Element, busy prop.Bool, style Style, variantRead func() Variant, radiiFn func(*theme.Tokens) [4]float32) {
	if !b.Valid() || busy == nil {
		return
	}
	c := ui.Current()
	tokens := theme.TokensOf()
	reduced := motion.Reduced(false)
	pace := motion.PaceOf(motion.CadenceAmbient)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	var canvas ui.Element
	b.Children(func() {
		canvas = ui.Box().
			Style(progressCanvasStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false).
			Hidden(func() bool { return !busy() })
	})

	var (
		initialized  bool
		lastTokStamp uint64
		lastBusy     bool
		lastVariant  Variant
		lastReduced  bool
		lastPace     motion.FramePace
		rev          uint64
	)
	readers.WatchUint64(func() uint64 {
		tokStamp := paintutil.TokenStamp(tokens.Get())
		isBusy := busy()
		v := style.Variant
		if variantRead != nil {
			v = variantRead()
		}
		red := reduced.Get()
		fp := pace.Get()
		if !initialized || tokStamp != lastTokStamp || isBusy != lastBusy || v != lastVariant || red != lastReduced || fp != lastPace {
			lastTokStamp, lastBusy, lastVariant, lastReduced, lastPace = tokStamp, isBusy, v, red, fp
			rev++
		}
		return rev
	}, func(_, _ uint64) {
		if !initialized {
			initialized = true
			return
		}
		if canvas.Valid() {
			canvas.Repaint()
		}
	})

	drawPacedButtonCanvas(canvas, pace, func(p *ui.Painter, bounds ui.Rect) bool {
		const stroke = float32(1.5)
		if !ui.Untrack(busy) || !paintutil.VisibleOverlap(bounds, p.Visible()) {
			return false
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		var radii [4]float32
		if radiiFn != nil {
			radii = radiiFn(tok)
		} else {
			r := buttonRadius(tok, style)
			radii = [4]float32{r, r, r, r}
		}
		if p.Disabled() {
			strokeOutlineRadii(p, bounds, radii, stroke, tok.Disabled.Icon)
			return false
		}
		variant := style.Variant
		if variantRead != nil {
			variant = readers.UntrackValue(variantRead)
		}
		color := tok.Action.InlineText
		switch variant {
		case Primary:
			color = tok.Action.OnPrimary
		case Danger:
			color = tok.Action.DangerText
		}
		color = paintutil.Color(p.Theme(), color)
		if reduced.Peek() || winHidden.Peek() || !winActive.Peek() {
			strokeDashedOutlineRadii(p, bounds, radii, stroke, color)
			return false
		}
		// Keep the entire stroke on the existing edge, outside the content's layout.
		inset := stroke / 2
		r := ui.Rect{X: bounds.X + inset, Y: bounds.Y + inset, W: bounds.W - stroke, H: bounds.H - stroke}
		if r.W <= 0 || r.H <= 0 {
			return false
		}
		rad := clampedProgressRadii(r, radii, inset)
		perimeter := 2*float64(r.W+r.H) + (math.Pi/2-2)*(rad[0]+rad[1]+rad[2]+rad[3])
		if perimeter <= 0 {
			return false
		}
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
		return true
	})
}

func strokeDashedOutlineRadii(p *ui.Painter, bounds ui.Rect, radii [4]float32, stroke float32, color s.Color) {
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
	if sum := out[0] + out[1]; sum > w && sum > 0 {
		scale = min(scale, w/sum)
	}
	if sum := out[3] + out[2]; sum > w && sum > 0 {
		scale = min(scale, w/sum)
	}
	if sum := out[0] + out[3]; sum > h && sum > 0 {
		scale = min(scale, h/sum)
	}
	if sum := out[1] + out[2]; sum > h && sum > 0 {
		scale = min(scale, h/sum)
	}
	if scale < 1 {
		for i := range out {
			out[i] *= scale
		}
	}
	return out
}

func strokeOutlineRadii(p *ui.Painter, bounds ui.Rect, radii [4]float32, stroke float32, color s.Color) {
	if radii[0] == radii[1] && radii[1] == radii[2] && radii[2] == radii[3] {
		p.Border(bounds, color, stroke, radii[0])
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
