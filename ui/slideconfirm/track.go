package slideconfirm

import (
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (ctrl *slideController) drawTrack(p *ui.Painter, r ui.Rect) {
	if !paintutil.VisibleOverlap(r, p.Visible()) {
		return
	}
	f := ctrl.face(p)
	radius := r.H / 2
	edge := f.Border.Mix(f.Mark, .24*f.heat+.55*f.position)
	p.FillGradient(r, ui.LinearGradient{From: f.base, To: f.light, Angle: 180}, radius)
	start, dir, span := slideRail(r, f.rtl)
	travel := span * f.position
	p.Clip(r, radius, func() {
		if f.position > 0 {
			// The front stays concentric with the grip until it joins the far cap.
			fill := r
			fill.W = min(r.W, r.W-span+travel)
			if f.rtl {
				fill.X += r.W - fill.W
			}
			p.FillGradient(fill, ui.LinearGradient{From: f.FillPressed, To: f.Fill, Angle: dir * 90}, radius)
			if f.danger && !f.reduced && f.detent < 1 {
				f.stripes(p, start, dir, travel, r.Y+radius)
			}
		}
		if span < theme.ControlHeightSmall {
			return
		}
		f.ticks(p, r, start, dir, span, travel)
		if span-travel > 26 && !f.armed && !f.busy && !f.done {
			f.lock(p, start+dir*span, r.Y+radius, dir, edge)
		}
		if f.adjusting && !f.armed && f.position > .18 && travel > r.H {
			pct := int(math.Round(float64(f.position) * 100))
			var font string
			if nt := p.Theme(); nt != nil {
				font = nt.Font
			}
			if font == "" {
				font = f.tok.Typography.UIFont
			}
			var (
				hasSys  bool
				textGen uint64
			)
			if sys := ctrl.c.TextSystem(); sys != nil {
				hasSys = true
				textGen = sys.Generation()
			}
			key := slidePctShapeKey{
				pct:     pct,
				font:    font,
				size:    f.tok.Typography.Label,
				scale:   p.Scale(),
				rtl:     f.rtl,
				hasSys:  hasSys,
				textGen: textGen,
			}
			if ctrl.pctLayout == nil || ctrl.pctKey != key {
				ctrl.pctLayout = p.ShapeText(strconv.Itoa(pct)+"%", s.FontSize(key.size), 0)
				ctrl.pctKey = key
			}
			l := ctrl.pctLayout
			p.Text(l, start-l.Width/2, r.Y+(r.H-l.Height)/2, f.OnFill)
		}
	})
	p.Border(r, edge, theme.BorderWidthBase, radius)
}

// Cap decoration counts before converting to integers. Both patterns retain
// their spacing on ordinary rails, without unbounded work on oversized boxes.
func (f slideFace) stripes(p *ui.Painter, start, dir, travel, cy float32) {
	const maxStripes = 512
	pitch := max(13, travel/maxStripes)
	for i := range maxStripes {
		d := 36 + float32(i)*pitch
		if d >= travel-30 {
			break
		}
		x := start + dir*d
		fade := min(1, (travel-30-d)/26) * (1 - f.detent)
		stripe := [2][2]float32{{x - dir*6, cy + 9}, {x + dir*6, cy - 9}}
		p.StrokePolyline(stripe[:], 4, theme.ScaleAlpha(f.OnFill, .12*fade))
	}
}

func (f slideFace) ticks(p *ui.Painter, r ui.Rect, start, dir, span, travel float32) {
	n := int(min(768, span/8))
	for i := 3; i <= n-3; i++ {
		d := span * (float32(i) / float32(n))
		dist := d - travel
		h := float32(2)
		if i%4 == 0 {
			h = 4
		}
		// Paired ticks rise just ahead of the advancing grip.
		var crest float32
		if !f.reduced {
			crest = max(0, 1-float32(math.Abs(float64(dist-31)))/36) * f.heat
		}
		h += 5 * crest
		ink := theme.ScaleAlpha(f.Mark, .30+.5*crest)
		if dist < 0 {
			ink = theme.ScaleAlpha(f.OnFill, .34-.15*f.detent)
		}
		x := start + dir*d
		p.Fill(ui.Rect{X: x, Y: r.Y + 4, W: 1, H: h}, ink, .5)
		p.Fill(ui.Rect{X: x, Y: r.Y + r.H - 4 - h, W: 1, H: h}, ink, .5)
	}
}

func (f slideFace) lock(p *ui.Painter, x, y, dir float32, edge s.Color) {
	p.StrokeDashed(ui.Rect{X: x - 18, Y: y - 18, W: 36, H: 36}, edge, 18, 1)
	if f.position > 0 {
		var arc [33][2]float32
		for j := range arc {
			a := float64(dir*f.position) * 2 * math.Pi * float64(j) / 32
			sin, cos := math.Sincos(a)
			arc[j] = [2]float32{x + 17*float32(sin), y - 17*float32(cos)}
		}
		p.StrokePolyline(arc[:], 2, f.Mark)
	}
	p.Icon(icons.LockKeyhole(), ui.Rect{X: x - 8, Y: y - 8, W: 16, H: 16}, f.Text)
}
