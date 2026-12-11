package calendar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func drawReelLens(stage ui.Element, rowH float32, tok *theme.Tokens) {
	shadow := tok.Shadow.Subtle
	lensRadius := tok.Radius.Control
	insetFill := tok.Surface.Inset
	borderColor := tok.Border.Control
	raisedLine := tok.Surface.Raised
	showHighlight := !tok.Traits.FlatRestingSurfaces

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
	slots                [calendarcore.MaxProjectedReelSlots]reelPaintSlot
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
	paint := reelDrumPaint{rowH: d.rowH, fontSize: d.fontSize, align: reelAlignToUI(d.spec.Align), padL: d.spec.PadL, padR: d.spec.PadR,
		base: tok.Text.Secondary, lens: tok.Text.Primary, disabled: tok.Disabled.Text}
	if d.options.Disabled {
		paint.base, paint.lens = paint.disabled, paint.disabled
	} else if elem.FocusVisible() {
		paint.lens = d.focusInk
		paint.focusVisible = true
		paint.focusRing = tok.Focus.Ring
		paint.focusSurface = tok.Selection.Surface
		if tok.Traits.FlatRestingSurfaces {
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
	var projected [calendarcore.MaxProjectedReelSlots]calendarcore.ReelProjectedSlot
	n := calendarcore.ProjectReelSlots(d.col.Shown, d.radius, d.spec, &projected)
	for i := range n {
		ps := projected[i]
		txt, dimmed := d.entry(c, ps.EntryIdx)
		if txt == "" {
			continue
		}
		alpha := ps.Alpha
		if dimmed {
			alpha *= 0.34
		}
		paint.slots[paint.count] = reelPaintSlot{
			text:   txt,
			yOff:   ps.YOff,
			scaleX: ps.ScaleX,
			scaleY: ps.ScaleY,
			alpha:  alpha,
			dimmed: dimmed,
			inLens: ps.InLens,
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
