package buttonface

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

// DrawPacedCanvas keeps a paint scheduled on canvas only while draw reports active motion.
func DrawPacedCanvas(canvas ui.Element, pace ui.Reader[motion.FramePace], draw func(*ui.Painter, ui.Rect) bool) {
	timer := paintutil.NewRepaintTimer(canvas)
	canvas.Draw(func(p *ui.Painter, bounds ui.Rect) {
		if draw(p, bounds) {
			timer.Request(p, motion.BoundedFrameDelay(pace.Peek().EffectiveFPS(p.Accelerated()), 0))
		} else {
			timer.Cancel()
		}
	})
}

// AttachProgress paints a busy outline sweep on an internal child canvas
// without touching b's Draw or DrawOver slots or changing layout geometry.
func AttachProgress(b ui.Element, busy prop.Bool, style Style, variantRead func() Variant, radiiFn func(*theme.Tokens) [4]float32) {
	if !b.Valid() || busy == nil {
		return
	}
	c := ui.Current()
	tokens := theme.TokensOf()
	reduced := motion.Reduced()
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

	type progressSnap struct {
		tokStamp uint64
		busy     bool
		variant  Variant
		reduced  bool
		pace     motion.FramePace
	}
	paintutil.RepaintOn(func() any {
		v := style.Variant
		if variantRead != nil {
			v = variantRead()
		}
		return progressSnap{
			tokStamp: paintutil.TokenStamp(tokens.Get()),
			busy:     busy(),
			variant:  v,
			reduced:  reduced.Get(),
			pace:     pace.Get(),
		}
	}, canvas)

	DrawPacedCanvas(canvas, pace, func(p *ui.Painter, bounds ui.Rect) bool {
		const stroke = float32(1.5)
		if !ui.Untrack(busy) || !paintutil.VisibleOverlap(bounds, p.Visible()) {
			return false
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		var radii [4]float32
		if radiiFn != nil {
			radii = radiiFn(tok)
		} else {
			r := Radius(tok, style)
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
			if theme.ContrastRatio(color, tok.Surface.Canvas) < theme.ContrastNonText &&
				theme.RelativeLuminance(color) < theme.RelativeLuminance(tok.Action.Primary) {
				color = tok.Border.Base
			}
		case Danger:
			color = tok.Action.DangerText
		}
		color = paintutil.Color(p.Theme(), color)
		if reduced.Peek() || winHidden.Peek() || !winActive.Peek() {
			strokeDashedOutlineRadii(p, bounds, radii, stroke, color)
			return false
		}
		// Keep the entire stroke on the existing edge, outside the content's layout.
		r, rad, lengths, perim, ok := outlineInfo(bounds, radii, stroke)
		if !ok {
			return false
		}
		const period = 2600 * time.Millisecond
		head := paintutil.CyclePhase(p.Now(), period) * perim
		const segments = 40
		tail := perim * .24
		var ptsBuf [40][2]float32
		segStart := head - tail
		for i := 1; i <= segments; i++ {
			fraction := float64(i) / segments
			segEnd := head - tail + fraction*tail
			if pts := appendOutlineSpan(ptsBuf[:0], r, rad, lengths, perim, segStart, segEnd); len(pts) >= 2 {
				p.StrokePolyline(pts, stroke, color.Alpha(float32(fraction*fraction)))
			}
			segStart = segEnd
		}
		return true
	})
}

func outlineInfo(bounds ui.Rect, radii [4]float32, stroke float32) (r ui.Rect, rad [4]float64, lengths [8]float64, perim float64, ok bool) {
	inset := stroke / 2
	r = ui.Rect{X: bounds.X + inset, Y: bounds.Y + inset, W: bounds.W - stroke, H: bounds.H - stroke}
	w, h := float64(r.W), float64(r.H)
	if !(w > 0 && h > 0) || (float64(r.X)+w)-(float64(r.X)+w) != 0 || (float64(r.Y)+h)-(float64(r.Y)+h) != 0 {
		return
	}
	rad = clampedProgressRadii(r, radii, inset)
	tl, tr, br, bl := rad[0], rad[1], rad[2], rad[3]
	lengths = [8]float64{
		max(w-tl-tr, 0), math.Pi * tr / 2,
		max(h-tr-br, 0), math.Pi * br / 2,
		max(w-br-bl, 0), math.Pi * bl / 2,
		max(h-bl-tl, 0), math.Pi * tl / 2,
	}
	for _, l := range lengths {
		perim += l
	}
	ok = perim > 0 && perim-perim == 0
	return
}

func appendOutlineSpan(dst [][2]float32, r ui.Rect, rad [4]float64, lengths [8]float64, perim, d0, d1 float64) [][2]float32 {
	rem := min(d1-d0, perim)
	if !(rem > 0) || !(perim > 0) {
		return dst
	}
	cur := math.Mod(d0, perim)
	if cur < 0 {
		cur += perim
	}
	x, y, w, h := float64(r.X), float64(r.Y), float64(r.W), float64(r.H)
	for pass := 0; pass < 2 && rem > 1e-9; pass++ {
		var s0 float64
		for side, length := range lengths {
			s1 := s0 + length
			if length > 0 && cur < s1 {
				cur = max(cur, s0)
				local0 := cur - s0
				take := min(rem, s1-cur)
				j0 := 0
				if len(dst) > 0 {
					j0 = 1
				}
				if side%2 == 0 {
					for j := j0; j < 2; j++ {
						d := local0 + float64(j)*take
						var px, py float64
						switch side {
						case 0:
							px, py = x+rad[0]+d, y
						case 2:
							px, py = x+w, y+rad[1]+d
						case 4:
							px, py = x+w-rad[2]-d, y+h
						default:
							px, py = x, y+h-rad[3]-d
						}
						pt := [2]float32{float32(px), float32(py)}
						if n := len(dst); n == 0 || dst[n-1] != pt {
							dst = append(dst, pt)
						}
					}
				} else if cr := rad[(side/2+1)&3]; cr > 0 {
					cx, cy := x+cr, y+cr
					if side == 1 || side == 3 {
						cx = x + w - cr
					}
					if side == 3 || side == 5 {
						cy = y + h - cr
					}
					a0 := float64(side-3)*math.Pi/4 + local0/cr
					dTheta := take / cr
					steps := max(1, min(32, int(take/math.Sqrt(1.6*cr))+1))
					for j := j0; j <= steps; j++ {
						a := a0 + dTheta*float64(j)/float64(steps)
						pt := [2]float32{float32(cx + cr*math.Cos(a)), float32(cy + cr*math.Sin(a))}
						if n := len(dst); n == 0 || dst[n-1] != pt {
							dst = append(dst, pt)
						}
					}
				}
				cur += take
				rem -= take
				if rem <= 1e-9 {
					break
				}
			}
			s0 = s1
		}
		cur = 0
	}
	return dst
}

func strokeDashedOutlineRadii(p *ui.Painter, bounds ui.Rect, radii [4]float32, stroke float32, color s.Color) {
	if radii[0] == radii[1] && radii[1] == radii[2] && radii[2] == radii[3] {
		p.StrokeDashed(bounds, color, radii[0], stroke)
		return
	}
	r, rad, lengths, perim, ok := outlineInfo(bounds, radii, stroke)
	if !ok {
		return
	}
	if perim > 1e12 {
		strokeOutlineRadii(p, bounds, radii, stroke, color)
		return
	}
	vis := p.Visible()
	pad := float64(stroke)/2 + 1
	vx0, vy0 := float64(vis.X)-pad, float64(vis.Y)-pad
	vx1, vy1 := float64(vis.X)+float64(vis.W)+pad, float64(vis.Y)+float64(vis.H)+pad
	if (vx1-vx0)-(vx1-vx0) != 0 || (vy1-vy0)-(vy1-vy0) != 0 || vx1 <= vx0 || vy1 <= vy0 {
		return
	}
	if (vx1-vx0)+(vy1-vy0) > 20000 {
		strokeOutlineRadii(p, bounds, radii, stroke, color)
		return
	}

	const dashLen, step = 6.0, 10.0
	x, y, w, h := float64(r.X), float64(r.Y), float64(r.W), float64(r.H)
	var ptsBuf [40][2]float32
	var nextK int64
	var s0 float64
	drawn := 0
	for side, length := range lengths {
		if length > 0 {
			var a, b float64
			switch side {
			case 0:
				if y >= vy0 && y <= vy1 {
					a, b = vx0-(x+rad[0]), vx1-(x+rad[0])
				}
			case 2:
				if x+w >= vx0 && x+w <= vx1 {
					a, b = vy0-(y+rad[1]), vy1-(y+rad[1])
				}
			case 4:
				if y+h >= vy0 && y+h <= vy1 {
					a, b = (x+w-rad[2])-vx1, (x+w-rad[2])-vx0
				}
			case 6:
				if x >= vx0 && x <= vx1 {
					a, b = (y+h-rad[3])-vy1, (y+h-rad[3])-vy0
				}
			default:
				cr := rad[(side/2+1)&3]
				cx0, cy0 := x, y
				if side == 1 || side == 3 {
					cx0 = x + w - cr
				}
				if side == 3 || side == 5 {
					cy0 = y + h - cr
				}
				if cr > 0 && cx0+cr >= vx0 && cx0 <= vx1 && cy0+cr >= vy0 && cy0 <= vy1 {
					b = length
				}
			}
			a, b = max(0.0, a), min(length, b)
			if b > a {
				glo, ghi := s0+a, s0+b
				k := max(nextK, int64(glo/step))
				for d := float64(k) * step; d < ghi && d < perim; k, d = k+1, float64(k+1)*step {
					if end := min(d+dashLen, perim); end > glo {
						if drawn++; drawn > 4096 {
							strokeOutlineRadii(p, bounds, radii, stroke, color)
							return
						}
						if pts := appendOutlineSpan(ptsBuf[:0], r, rad, lengths, perim, d, end); len(pts) >= 2 {
							p.StrokePolyline(pts, stroke, color)
						}
					}
				}
				nextK = k
			}
		}
		s0 += length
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
	r, rad, _, _, ok := outlineInfo(bounds, radii, stroke)
	const maxPathSpan = 1 << 20
	if !ok || r.W > maxPathSpan || r.H > maxPathSpan {
		return
	}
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
