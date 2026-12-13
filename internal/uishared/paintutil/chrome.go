package paintutil

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SelectionRing paints an inset 1.5-DIP highlight or focus ring via DrawOver on
// a passive overlay child whenever active reports true, avoiding layout shifts
// or border-width jitter.
func SelectionRing(el ui.Element, tokens ui.Reader[*theme.Tokens], active ui.Reader[bool], radius func(*theme.Tokens) float32) {
	if !el.Valid() || readers.IsNil(tokens) || readers.IsNil(active) {
		return
	}
	layer, ok := PassiveCanvas(el, OverlayStyle)
	if !ok {
		return
	}
	const ringWidth float32 = 1.5
	layer.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if p.Disabled() || !active.Peek() || r.W <= 0 || r.H <= 0 {
			return
		}
		tok := PaintTokens(tokens.Peek(), p.Theme())
		rad := tok.Radius.Control
		if radius != nil {
			rad = radius(tok)
		}
		inset := ringWidth / 2
		box := ui.Rect{
			X: r.X + inset,
			Y: r.Y + inset,
			W: max(0, r.W-ringWidth),
			H: max(0, r.H-ringWidth),
		}
		p.Border(box, PainterColor(p, tok, tok.Focus.Ring), ringWidth, max(0, rad-inset))
	})
	var (
		initialized  bool
		lastTokStamp uint64
		lastActive   bool
		lastRad      float32
		rev          uint64
	)
	readers.WatchUint64(func() uint64 {
		tok := tokens.Get()
		tokStamp := TokenStamp(tok)
		on := active.Get()
		rad := float32(0)
		if tok != nil {
			rad = tok.Radius.Control
			if radius != nil {
				rad = radius(tok)
			}
		}
		if !initialized || tokStamp != lastTokStamp || on != lastActive || rad != lastRad {
			lastTokStamp, lastActive, lastRad = tokStamp, on, rad
			rev++
		}
		return rev
	}, func(_, _ uint64) {
		if !initialized {
			initialized = true
			return
		}
		if layer.Valid() {
			layer.Repaint()
		}
	})
}

// SelectionMark configures the leading selection accent bar painted by
// PaintSelectionMark. Zero fields resolve to standard defaults.
type SelectionMark struct {
	InsetX float32 // default 0
	InsetY float32 // default 6
	Width  float32 // default 3
	Radius float32 // default Width / 2
	Color  s.Color // zero => tok.Selection.Mark
}

// PaintSelectionMark paints an RTL-aware inline-start selection accent bar
// inside bounds using cfg and tok.
func PaintSelectionMark(p *ui.Painter, bounds ui.Rect, tok *theme.Tokens, rtl bool, cfg SelectionMark) {
	if p == nil || tok == nil || bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	w := cfg.Width
	if w <= 0 {
		w = 3
	}
	insetY := cfg.InsetY
	if insetY <= 0 {
		insetY = 6
	}
	if bounds.H <= 2*insetY {
		insetY = bounds.H * 0.22
	}
	rad := cfg.Radius
	if rad <= 0 {
		rad = w / 2
	}
	col := cfg.Color
	if col.A == 0 {
		col = tok.Selection.Mark
	}
	if col.A == 0 {
		return
	}
	x := bounds.X + cfg.InsetX
	if rtl {
		x = bounds.X + bounds.W - cfg.InsetX - w
	}
	p.Fill(ui.Rect{X: x, Y: bounds.Y + insetY, W: w, H: max(1, bounds.H-2*insetY)}, PainterColor(p, tok, col), rad)
}

// PaintDisclosureChevron paints an RTL-aware disclosure chevron inside bounds
// rotated smoothly from collapsed (progress=0, pointing toward inline-end) to
// expanded (progress=1, pointing downward).
func PaintDisclosureChevron(p *ui.Painter, bounds ui.Rect, progress float32, rtl bool, ink s.Color) {
	if p == nil || bounds.W <= 0 || bounds.H <= 0 || ink.A == 0 {
		return
	}
	if !finite32(progress) {
		progress = 0
	}
	progress = max(float32(0), min(float32(1), progress))
	size := min(bounds.W, bounds.H)
	cx, cy := bounds.X+bounds.W/2, bounds.Y+bounds.H/2
	arm := size * 0.24
	stroke := max(float32(1.25), size*0.11)
	col := Color(p.Theme(), ink)

	// Base chevron points right in LTR and left in RTL; progress rotates 90 deg
	// clockwise (LTR) or counter-clockwise (RTL) to point down.
	dir := float32(1)
	angle := float64(progress) * (math.Pi / 2)
	if rtl {
		dir = -1
		angle = -angle
	}
	cosA, sinA := float32(math.Cos(angle)), float32(math.Sin(angle))
	rot := func(dx, dy float32) [2]float32 {
		return [2]float32{
			cx + dx*cosA - dy*sinA,
			cy + dx*sinA + dy*cosA,
		}
	}
	pts := [3][2]float32{
		rot(-dir*arm*0.5, -arm),
		rot(dir*arm*0.5, 0),
		rot(-dir*arm*0.5, arm),
	}
	p.StrokePolyline(pts[:], stroke, col)
}

// PaintTreeGuides paints vertical 1-DIP ancestor guide hairlines aligned to
// each ancestor's disclosure column in LTR or RTL.
func PaintTreeGuides(p *ui.Painter, bounds ui.Rect, depth int, indent, baseOffset float32, rtl bool, color s.Color) {
	if p == nil || depth <= 0 || bounds.W <= 0 || bounds.H <= 0 || color.A == 0 || !finite32(indent) || indent <= 0 {
		return
	}
	col := Color(p.Theme(), color)
	for level := range depth {
		offset := baseOffset + float32(level)*indent
		x := bounds.X + offset
		if rtl {
			x = bounds.X + bounds.W - offset
		}
		p.Fill(ui.Rect{X: x - 0.5, Y: bounds.Y, W: 1, H: bounds.H}, col, 0)
	}
}

// SupportingInk returns a contrast-fitted muted ink over rowFill composited
// onto hostFill (defaulting to tok.Surface.Canvas), falling back toward
// tok.Selection.Text when muted text falls below WCAG normal-text contrast.
func SupportingInk(tok *theme.Tokens, rowFill, hostFill s.Color) s.Color {
	if tok == nil {
		return s.Color{}
	}
	if rowFill.A == 0 {
		return tok.Text.Muted
	}
	if hostFill.A == 0 {
		hostFill = tok.Surface.Canvas
	}
	bg := theme.Composite(rowFill, hostFill)
	return FitInk(tok.Text.Muted, bg, theme.ContrastNormalText, tok.Selection.Text)
}

// ScrollEdgeMask applies or clears an edge-fade alpha mask on el based on
// scroll offset and scrollable limit, using a 2-DIP edge threshold.
func ScrollEdgeMask(el ui.Element, ink s.Color, offset, limit, start, end, angle float32) {
	if !el.Valid() || !finite32(offset) || !finite32(limit) || limit <= 2 {
		if el.Valid() {
			el.Mask()
		}
		return
	}
	hasStart := offset > 2
	hasEnd := offset < limit-2
	if !hasStart && !hasEnd {
		el.Mask()
		return
	}
	stops := make([]ui.GradientStop, 0, 4)
	if hasStart {
		stops = append(stops,
			ui.GradientStop{Color: s.Transparent, At: 0},
			ui.GradientStop{Color: ink, At: start},
		)
	} else {
		stops = append(stops, ui.GradientStop{Color: ink, At: 0})
	}
	if hasEnd {
		stops = append(stops,
			ui.GradientStop{Color: ink, At: end},
			ui.GradientStop{Color: s.Transparent, At: 1},
		)
	} else {
		stops = append(stops, ui.GradientStop{Color: ink, At: 1})
	}
	el.Mask(ui.Mask{Image: ui.LinearGradient{Angle: angle, Stops: stops}})
}

// MeterReading describes a single accessible reading for a canvas-backed meter.
type MeterReading struct {
	Known       bool
	Min         float64
	Max         float64
	Value       float64
	Label       string
	Text        string
	Description string
}

// MeterSemantics mounts a passive accessibility child switching cleanly between
// RoleMeter (with Range) when Known is true and RoleGroup (without stale Range)
// when Known is false.
func MeterSemantics(read func() MeterReading) {
	if read == nil {
		return
	}
	known := ui.NewMemo(func() bool { return read().Known })
	alive := true
	ui.OnCleanup(func() { alive = false })

	applyCommon := func(el ui.Element, r MeterReading) {
		el.Label(r.Label)
		el.Value(r.Text)
		el.Description(r.Description)
	}
	mountMeter := func() {
		el := ui.Box().Style(CanvasStyle).PassThrough(true).IgnoreInput(true).DimDisabled(false).Role(ui.RoleMeter)
		ui.Effect(func() {
			r := read()
			if !alive || !el.Valid() || !r.Known {
				return
			}
			applyCommon(el, r)
			el.Range(r.Min, r.Max, r.Value)
		})
	}
	mountGroup := func() {
		el := ui.Box().Style(CanvasStyle).PassThrough(true).IgnoreInput(true).DimDisabled(false).Role(ui.RoleGroup)
		ui.Effect(func() {
			r := read()
			if !alive || !el.Valid() || r.Known {
				return
			}
			applyCommon(el, r)
		})
	}
	ui.Show(known, mountMeter, mountGroup)
}

// LegendMark builds a fixed-size, non-shrinking, accessibility-hidden color
// swatch rounded to the theme's micro radius.
func LegendMark(tokens ui.Reader[*theme.Tokens], w, h float32, color func() s.Color) ui.Element {
	attrs := make([]s.Attr, 0, 5)
	attrs = append(attrs, s.Width(w), s.Height(h), s.NoShrink(true))
	if !readers.IsNil(tokens) {
		attrs = append(attrs, MicroRadius(tokens))
	}
	if color != nil {
		attrs = append(attrs, s.Background(color))
	}
	return ui.Box().Style(attrs...).AccessHidden(true)
}

// TrackStyle returns a clipped, full-width, fixed-height horizontal track style
// whose corner radius clamps to min(tok.Radius.Control, height/2). When fill is
// non-nil, it also binds the track background color.
func TrackStyle(tokens ui.Reader[*theme.Tokens], height float32, fill func() s.Color) s.Attr {
	if !finite32(height) || height < 0 {
		height = 0
	}
	base := s.Of(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Height(height),
		s.Overflow(s.Clip),
	)
	var radAttr s.Attr
	if !readers.IsNil(tokens) {
		radAttr = s.Radius(func() float32 {
			tok := tokens.Get()
			return min(tok.Radius.Control, height/2)
		})
	} else {
		radAttr = s.Radius(height / 2)
	}
	if fill != nil {
		return s.Of(base, radAttr, s.Background(fill))
	}
	return s.Of(base, radAttr)
}
