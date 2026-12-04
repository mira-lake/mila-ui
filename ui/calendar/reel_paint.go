package calendar

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Adjacent slots subtend twenty degrees at the cylinder axis.
const reelPitchRad = math.Pi / 9

func drawReelLens(stage ui.Element, rowH float32, tok *theme.Tokens) {
	shadow := tok.Shadow.Subtle
	lensRadius := tok.Radius.Control
	insetFill := tok.Surface.Inset
	borderColor := tok.Border.Control
	raisedLine := tok.Surface.Raised
	showHighlight := tok.Mode != theme.AppearanceBlack

	stage.Draw(func(painter *ui.Painter, r ui.Rect) {
		lens := ui.Rect{
			X: r.X,
			Y: r.Y + (r.H-rowH)/2,
			W: r.W,
			H: rowH,
		}
		shadow.Paint(painter, lens, lensRadius)
		painter.Fill(lens, insetFill, lensRadius)
		painter.Stroke(lens, borderColor, lensRadius, 1)
		if lens.W > 20 && showHighlight {
			painter.Line(lens.X+lensRadius, lens.Y+1, lens.X+lens.W-lensRadius, lens.Y+1, 1, raisedLine)
		}
	})
}

type reelPaintSlot struct {
	text         string
	yOff         float32
	scaleX       float32
	scaleY       float32
	alpha        float32
	dimmed       bool
	inLens       bool
	bandW, bandH float32
}

type reelDrumPaint struct {
	slots                [11]reelPaintSlot
	count                int
	rowH, fontSize       float32
	align                ui.Align
	padL, padR           float32
	base, lens, disabled ui.Color
	focusVisible         bool
	focusRing            ui.Color
	focusSurface         ui.Color
	focusRadius          float32
	focusWidth           float32
}

func (d reelDrum) paint(c *ui.Context, elem ui.Element, tok *theme.Tokens) {
	paint := reelDrumPaint{rowH: d.rowH, fontSize: d.fontSize, align: d.spec.align, padL: d.spec.padL, padR: d.spec.padR,
		base: tok.Text.Secondary, lens: tok.Text.Primary, disabled: tok.Disabled.Text}
	if d.options.Disabled {
		paint.base, paint.lens = paint.disabled, paint.disabled
	} else if elem.FocusVisible() {
		paint.lens = d.focusInk
		paint.focusVisible = true
		paint.focusRing = tok.Focus.Ring
		paint.focusSurface = tok.Selection.Surface
		if tok.Mode == theme.AppearanceBlack {
			paint.focusSurface = tok.Surface.Canvas.Mix(tok.Focus.Ring, 0.14)
		}
		paint.focusRadius = max(2, tok.Radius.Control-2)
		paint.focusWidth = max(1, min(tok.Focus.Width, 1.5))
	}
	if d.rtl {
		switch paint.align {
		case ui.Start:
			paint.align = ui.End
		case ui.End:
			paint.align = ui.Start
		}
	}
	shown := d.col.shown

	centerSlot := int(math.Floor(float64(shown) + 0.5))

	for k := -5; k <= 5; k++ {
		slot := centerSlot + k
		var entryIdx int
		if d.spec.cyclic {
			entryIdx = modFloor(slot, d.spec.count)
		} else {
			if slot < 0 || slot >= d.spec.count {
				continue
			}
			entryIdx = slot
		}
		delta := float32(slot) - shown
		theta := float64(delta) * reelPitchRad
		if math.Abs(theta) >= math.Pi/2-0.02 {
			continue
		}
		txt, dimmed := d.entry(c, entryIdx)
		if txt == "" {
			continue
		}
		sinT, cosT := math.Sin(theta), math.Cos(theta)
		persp := float32(4.0 / (5.0 - cosT))
		yOff := d.radius * float32(sinT)
		scaleX := persp
		scaleY := persp * float32(cosT)
		alpha := float32(math.Pow(cosT, 1.5))
		if dimmed {
			alpha *= 0.34
		}
		paint.slots[paint.count] = reelPaintSlot{
			text:   txt,
			yOff:   yOff,
			scaleX: scaleX,
			scaleY: scaleY,
			alpha:  alpha,
			dimmed: dimmed,
			inLens: math.Abs(float64(delta)) < 1.18,
		}
		paint.count++
	}

	elem.Draw(paint.draw)
}

func (p *reelDrumPaint) draw(painter *ui.Painter, r ui.Rect) {
	centerY := r.Y + r.H/2
	lensTop, lensBot := centerY-p.rowH/2, centerY+p.rowH/2
	// The curved bands and the center lens use separate clips and text weights.
	if lensTop > r.Y {
		painter.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: lensTop - r.Y}, 0, func() { p.drawSlots(painter, r, false) })
	}
	if r.Y+r.H > lensBot {
		painter.Clip(ui.Rect{X: r.X, Y: lensBot, W: r.W, H: r.Y + r.H - lensBot}, 0, func() { p.drawSlots(painter, r, false) })
	}
	painter.Clip(ui.Rect{X: r.X, Y: lensTop, W: r.W, H: p.rowH}, 0, func() {
		if p.focusVisible && r.W > 6 && p.rowH > 6 {
			const inset = float32(2)
			lensFocus := ui.Rect{X: r.X + inset, Y: lensTop + inset, W: r.W - 2*inset, H: p.rowH - 2*inset}
			if p.focusSurface.A > 0 {
				painter.Fill(lensFocus, p.focusSurface, p.focusRadius)
			}
			painter.Stroke(lensFocus, p.focusRing, p.focusRadius, p.focusWidth)
		}
		p.drawSlots(painter, r, true)
	})
}

func (p *reelDrumPaint) drawSlots(painter *ui.Painter, r ui.Rect, lensPass bool) {
	centerY := r.Y + r.H/2
	clip := painter.Visible()

	weight := 400
	if lensPass {
		weight = 500
	}
	for i := range p.count {
		sl := &p.slots[i]
		if lensPass && !sl.inLens {
			continue
		}
		var clr ui.Color
		if lensPass {
			clr = p.lens
			if sl.dimmed {
				clr = p.disabled
			}
		} else {
			clr = p.base.Alpha(sl.alpha * (float32(p.base.A) / 255.0))
		}
		if clr.A == 0 {
			continue
		}
		spn := ui.Span{
			Text:     sl.text,
			Size:     p.fontSize,
			Weight:   weight,
			Color:    clr,
			Features: "tnum",
		}
		tw, th := sl.bandW, sl.bandH
		if lensPass || th == 0 {
			tw, th = painter.MeasureText(0, spn)
			if !lensPass {
				sl.bandW, sl.bandH = tw, th
			}
		}
		slotCY := centerY + sl.yOff
		// Allow a full line height on each side for glyph overhang.
		if slotCY+th < clip.Y || slotCY-th > clip.Y+clip.H {
			continue
		}
		var tx, originX float32

		switch p.align {
		case ui.Start:
			tx = r.X + p.padL
			originX = tx
		case ui.End:
			tx = r.X + r.W - p.padR - tw
			originX = r.X + r.W - p.padR
		default:
			tx = r.X + (r.W-tw)/2
			originX = r.X + r.W/2
		}
		ty := slotCY - th/2
		painter.Transform(ui.Scaling(sl.scaleX, sl.scaleY), originX, slotCY, func() {
			painter.RichText(tx, ty, 0, spn)
		})
	}
}
