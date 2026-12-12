package calendar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func attachReelLensDraw(stage ui.Element, tokens ui.Reader[*theme.Tokens], snapMemo ui.Reader[*reelCardSnap]) {
	stage.Draw(func(painter *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 || !paintutil.VisibleOverlap(r, painter.Visible()) {
			return
		}
		sn := snapMemo.Peek()
		if sn == nil || sn.rowH <= 0 {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), painter.Theme())
		t := painter.Theme()
		lensRadius := tok.Radius.Control
		insetFill := paintutil.Color(t, tok.Surface.Inset)
		borderColor := paintutil.Color(t, tok.Border.Control)
		raisedLine := paintutil.Color(t, tok.Surface.Raised)
		showHighlight := !tok.Traits.FlatRestingSurfaces

		lens := ui.Rect{
			X: r.X,
			Y: r.Y + (r.H-sn.rowH)/2,
			W: r.W,
			H: sn.rowH,
		}
		tok.Shadow.Subtle.Paint(painter, lens, lensRadius)
		painter.Fill(lens, insetFill, lensRadius)
		painter.Border(lens, borderColor, 1, lensRadius)
		if lens.W > 20 && showHighlight {
			painter.Line(lens.X+lensRadius, lens.Y+1, lens.X+lens.W-lensRadius, lens.Y+1, 1, raisedLine)
		}
	})
}

type reelPaintSlot struct {
	text   string
	yOff   float32
	scaleX float32
	scaleY float32
	alpha  float32
	dimmed bool
	inLens bool
}

func attachReelDrumDraw(
	c *ui.Context,
	drum ui.Element,
	colKey string,
	ctrl *reelCardCtrl,
	motion *reelColumnMotion,
) {
	drum.Draw(func(painter *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 || !paintutil.VisibleOverlap(r, painter.Visible()) {
			return
		}
		sn := ctrl.snapMemo.Peek()
		if sn == nil || sn.state == nil {
			return
		}
		idx, spec, ok := sn.columnByKey(colKey)
		if !ok {
			return
		}
		shown := motion.anim.Peek()
		sn.state.core.Cols[idx].Shown = shown

		tok := paintutil.PaintTokens(ctrl.tokens.Peek(), painter.Theme())
		t := painter.Theme()
		disabled := sn.disabled || painter.Disabled()
		focusVis := !disabled && ui.Untrack(drum.FocusVisible)

		base := paintutil.Color(t, tok.Text.Secondary)
		lens := paintutil.Color(t, tok.Text.Primary)
		disInk := paintutil.Color(t, tok.Disabled.Text)
		var focusRing, focusSurface s.Color
		var focusRadius, focusWidth float32

		if disabled {
			base, lens = disInk, disInk
		} else if focusVis {
			focusInk := tok.Selection.Mark
			if sn.accent != (s.Color{}) {
				focusInk = tok.ToneFromSeed(paintutil.Color(t, sn.accent)).Text
			}
			lens = paintutil.Color(t, focusInk)
			focusRing = paintutil.Color(t, tok.Focus.Ring)
			focusSurface = paintutil.Color(t, tok.Selection.Surface)
			if tok.Traits.FlatRestingSurfaces {
				focusSurface = paintutil.Color(t, tok.Surface.Canvas).Mix(focusRing, 0.14)
			}
			focusRadius = max(2, tok.Radius.Control-2)
			focusWidth = max(1, min(tok.Focus.Width, 1.5))
		}

		align := reelAlignToStyle(spec.Align)
		if sn.rtl {
			switch align {
			case s.Start:
				align = s.End
			case s.End:
				align = s.Start
			}
		}

		var projected [calendarcore.MaxProjectedReelSlots]calendarcore.ReelProjectedSlot
		n := calendarcore.ProjectReelSlots(shown, sn.radius, spec, &projected)
		var slots [calendarcore.MaxProjectedReelSlots]reelPaintSlot
		count := 0
		for i := range n {
			ps := projected[i]
			txt, dimmed := reelEntry(c, sn.domain, spec, &sn.state.metrics, sn.draft, ps.EntryIdx)
			if txt == "" {
				continue
			}
			alpha := ps.Alpha
			if dimmed {
				alpha *= 0.34
			}
			slots[count] = reelPaintSlot{
				text:   txt,
				yOff:   ps.YOff,
				scaleX: ps.ScaleX,
				scaleY: ps.ScaleY,
				alpha:  alpha,
				dimmed: dimmed,
				inLens: ps.InLens,
			}
			count++
		}

		font := ""
		if tok.Native != nil && tok.Native.Font != "" {
			font = tok.Native.Font
		} else {
			font = tok.Typography.UIFont
		}
		var fontAttr s.Attr
		if font != "" {
			fontAttr = s.Font(font)
		}
		bandTextStyle := s.Of(fontAttr, s.FontSize(sn.fontSize), s.FontWeight(s.Regular), s.FontFeatures("tnum"))
		lensTextStyle := s.Of(fontAttr, s.FontSize(sn.fontSize), s.FontWeight(s.Medium), s.FontFeatures("tnum"))

		drawSlot := func(sl *reelPaintSlot, lensPass bool, txtStyle s.Attr, centerY float32, clip ui.Rect) {
			if lensPass && !sl.inLens {
				return
			}
			var clr s.Color
			if lensPass {
				clr = lens
				if sl.dimmed {
					clr = disInk
				}
			} else {
				clr = base.Alpha(sl.alpha * (float32(base.A) / 255.0))
			}
			if clr.A == 0 {
				return
			}
			layout := painter.ShapeText(sl.text, txtStyle, 0)
			if layout == nil {
				return
			}
			tw, th := layout.Width, layout.Height
			slotCY := centerY + sl.yOff
			if slotCY+th < clip.Y || slotCY-th > clip.Y+clip.H {
				return
			}
			var tx, originX float32
			switch align {
			case s.Start:
				tx = r.X + spec.PadL
				originX = tx
			case s.End:
				tx = r.X + r.W - spec.PadR - tw
				originX = r.X + r.W - spec.PadR
			default:
				tx = r.X + (r.W-tw)/2
				originX = r.X + r.W/2
			}
			ty := slotCY - th/2
			m := ui.Translation(-originX, -slotCY).
				Then(ui.Scaling(sl.scaleX, sl.scaleY)).
				Then(ui.Translation(originX, slotCY))
			painter.Transform(m, func() {
				painter.Text(layout, tx, ty, clr)
			})
		}

		drawPass := func(lensPass bool) {
			centerY := r.Y + r.H/2
			clip := painter.Visible()
			txtStyle := bandTextStyle
			if lensPass {
				txtStyle = lensTextStyle
			}
			// In the lens pass, draw the center-most slot first so its unscaled
			// transform (1.0 at rest) is recorded before neighboring curved slots.
			firstIdx := -1
			if lensPass {
				bestDist := float32(1e9)
				for i := range count {
					if !slots[i].inLens {
						continue
					}
					d := slots[i].yOff
					if d < 0 {
						d = -d
					}
					if d < bestDist {
						bestDist = d
						firstIdx = i
					}
				}
				if firstIdx >= 0 {
					drawSlot(&slots[firstIdx], true, txtStyle, centerY, clip)
				}
			}
			for i := range count {
				if i == firstIdx {
					continue
				}
				drawSlot(&slots[i], lensPass, txtStyle, centerY, clip)
			}
		}

		centerY := r.Y + r.H/2
		lensTop, lensBot := centerY-sn.rowH/2, centerY+sn.rowH/2
		// Paint the center lens first so rest-frame text scale is unscaled (1.0)
		// before curved outer slots, avoiding spurious post-settle raster-scale repaints.
		painter.Clip(ui.Rect{X: r.X, Y: lensTop, W: r.W, H: sn.rowH}, 0, func() {
			if focusVis && r.W > 6 && sn.rowH > 6 {
				const inset = float32(2)
				lensFocus := ui.Rect{X: r.X + inset, Y: lensTop + inset, W: r.W - 2*inset, H: sn.rowH - 2*inset}
				if focusSurface.A > 0 {
					painter.Fill(lensFocus, focusSurface, focusRadius)
				}
				painter.Border(lensFocus, focusRing, focusWidth, focusRadius)
			}
			drawPass(true)
		})
		if lensTop > r.Y {
			painter.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: lensTop - r.Y}, 0, func() { drawPass(false) })
		}
		if r.Y+r.H > lensBot {
			painter.Clip(ui.Rect{X: r.X, Y: lensBot, W: r.W, H: r.Y + r.H - lensBot}, 0, func() { drawPass(false) })
		}
	})
}
