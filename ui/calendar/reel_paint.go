package calendar

import (
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// reelScaleXSteps quantizes projected drum font sizes to a small bounded bucket
// grid so animated drags never churn platform font caches while keeping the
// residual horizontal scale (scaleX/qScaleX) inside MyGo's unscaled tolerance.
const (
	reelScaleXSteps            = 192
	maxReelShapeCacheEntries   = 256
	maxReelShapeCacheTextBytes = 256
	maxReelShapeCacheFontBytes = 256
)

type reelShapeKey struct {
	text      string
	font      string
	sizeBits  uint32
	weight    s.Weight
	scaleBits uint32
	rtl       bool
	hasSys    bool
	textGen   uint64
}

type reelShapeCache struct {
	entries map[reelShapeKey]*ui.TextLayout
}

func canonicalFloat32Bits(v float32) uint32 {
	if math.IsNaN(float64(v)) {
		return 0x7fc00000
	}
	if v == 0 {
		return 0
	}
	return math.Float32bits(v)
}

func (c *reelShapeCache) shape(p *ui.Painter, text string, key reelShapeKey, fontAttr s.Attr, size float32, weight s.Weight) *ui.TextLayout {
	if c.entries[key] != nil {
		return c.entries[key]
	}
	txtStyle := s.Of(fontAttr, s.FontSize(size), s.FontWeight(weight), s.FontFeatures("tnum"))
	layout := p.ShapeText(text, txtStyle, 0)
	if layout != nil && len(text) <= maxReelShapeCacheTextBytes && len(key.font) <= maxReelShapeCacheFontBytes {
		if c.entries == nil {
			c.entries = make(map[reelShapeKey]*ui.TextLayout, 32)
		} else if len(c.entries) >= maxReelShapeCacheEntries {
			clear(c.entries)
		}
		storeKey := key
		storeKey.text = strings.Clone(text)
		storeKey.font = strings.Clone(key.font)
		c.entries[storeKey] = layout
	}
	return layout
}

func quantizeReelScaleX(scaleX float32) float32 {
	if scaleX >= 1 {
		return 1
	}
	q := float32(math.Round(float64(scaleX)*reelScaleXSteps)) / reelScaleXSteps
	if q < 1.0/reelScaleXSteps {
		return 1.0 / reelScaleXSteps
	}
	return q
}

func resolveReelAccent(native *ui.Theme, accent s.Color) (s.Color, bool) {
	if !accent.IsSet() {
		return s.Color{}, false
	}
	resolved := paintutil.Color(native, accent)
	if resolved.A == 0 {
		return s.Color{}, false
	}
	return resolved, true
}

func attachReelLensDraw(stage ui.Element, tokens ui.Reader[*theme.Tokens], snapMemo ui.Reader[*reelCardSnap]) {
	stage.Draw(func(painter *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 || !paintutil.VisibleOverlap(r, painter.Visible()) {
			return
		}
		sn := snapMemo.Peek()
		if sn == nil || sn.rowH <= 0 {
			return
		}
		tok := calendarPaintTokens(painter, tokens.Peek())
		t := painter.Theme()
		lensRadius := tok.Radius.Control
		insetFill := paintutil.Color(t, tok.Surface.Inset)
		borderColor := paintutil.Color(t, tok.Border.Control)
		raisedLine := paintutil.Color(t, tok.Surface.Raised)

		lens := ui.Rect{
			X: r.X,
			Y: r.Y + (r.H-sn.rowH)/2,
			W: r.W,
			H: sn.rowH,
		}
		tok.Shadow.Subtle.Paint(painter, lens, lensRadius)
		painter.Fill(lens, insetFill, lensRadius)
		painter.Border(lens, borderColor, 1, lensRadius)
		if lens.W > 20 && raisedLine != insetFill {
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
	drum ui.Element,
	colKey string,
	ctrl *reelCardCtrl,
	motion *reelColumnMotion,
) {
	shapeCache := &reelShapeCache{}
	ui.OnCleanup(func() {
		clear(shapeCache.entries)
		shapeCache.entries = nil
	})
	drum.Draw(func(painter *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 || !paintutil.VisibleOverlap(r, painter.Visible()) {
			return
		}
		c := ctrl.ctx.Value()
		sn := ctrl.snapMemo.Peek()
		if c == nil || sn == nil || sn.state == nil {
			return
		}
		idx, spec, ok := sn.columnByKey(colKey)
		if !ok {
			return
		}
		shown := motion.anim.Peek()
		sn.state.core.Cols[idx].Shown = shown

		tok := calendarPaintTokens(painter, ctrl.tokens.Peek())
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
			if accent, ok := resolveReelAccent(t, sn.accent); ok {
				focusInk = tok.ToneFromSeed(accent).Text
			}
			lens = paintutil.Color(t, focusInk)
			focusRing = paintutil.Color(t, tok.Focus.Ring)
			focusSurface = paintutil.Color(t, tok.Selection.Surface)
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

		font := reelFontFamily(tok)
		var fontAttr s.Attr
		if font != "" {
			fontAttr = s.Font(font)
		}
		scaleBits := canonicalFloat32Bits(painter.Scale())
		rtl := sn.rtl
		var hasSys bool
		var textGen uint64
		if sys := c.TextSystem(); sys != nil {
			hasSys = true
			textGen = sys.Generation()
		}

		drawSlot := func(sl *reelPaintSlot, lensPass bool, weight s.Weight, centerY float32, clip ui.Rect) {
			if lensPass && !sl.inLens {
				return
			}
			if sl.scaleX <= 0 {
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
			slotCY := centerY + sl.yOff
			if slotCY+sn.rowH < clip.Y || slotCY-sn.rowH > clip.Y+clip.H {
				return
			}
			// Shape each slot at a bounded quantized horizontal size so animated
			// drags stay well under platform font cache caps while the residual
			// transform Scaling(scaleX/qScaleX, scaleY/qScaleX) stays unscaled
			// for raster-scale settling.
			qScaleX := quantizeReelScaleX(sl.scaleX)
			shapeSize := sn.fontSize * qScaleX
			key := reelShapeKey{
				text:      sl.text,
				font:      font,
				sizeBits:  canonicalFloat32Bits(shapeSize),
				weight:    weight,
				scaleBits: scaleBits,
				rtl:       rtl,
				hasSys:    hasSys,
				textGen:   textGen,
			}
			layout := shapeCache.shape(painter, sl.text, key, fontAttr, shapeSize, weight)
			if layout == nil {
				return
			}
			tw, th := layout.Width, layout.Height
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
			relScaleX := sl.scaleX / qScaleX
			relScaleY := sl.scaleY / qScaleX
			if relScaleX == 1 && relScaleY == 1 {
				painter.Text(layout, tx, ty, clr)
				return
			}
			m := ui.Translation(-originX, -slotCY).
				Then(ui.Scaling(relScaleX, relScaleY)).
				Then(ui.Translation(originX, slotCY))
			painter.Transform(m, func() {
				painter.Text(layout, tx, ty, clr)
			})
		}

		drawPass := func(lensPass bool) {
			centerY := r.Y + r.H/2
			clip := painter.Visible()
			weight := s.Regular
			if lensPass {
				weight = s.Medium
			}
			for i := range count {
				drawSlot(&slots[i], lensPass, weight, centerY, clip)
			}
		}

		centerY := r.Y + r.H/2
		lensTop, lensBot := centerY-sn.rowH/2, centerY+sn.rowH/2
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
