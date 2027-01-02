package paintutil

import (
	"math"
	"sync/atomic"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
	if p == nil || tok == nil || bounds.W <= 0 || bounds.H <= 0 ||
		!finite32(bounds.X) || !finite32(bounds.Y) || !finite32(bounds.W) || !finite32(bounds.H) ||
		!finite32(bounds.X+bounds.W) || !finite32(bounds.Y+bounds.H) {
		return
	}
	w := cfg.Width
	if !finite32(w) || w <= 0 {
		w = 3
	}
	insetY := cfg.InsetY
	if !finite32(insetY) || insetY <= 0 {
		insetY = 6
	}
	if bounds.H <= 2*insetY {
		insetY = bounds.H * 0.22
	}
	rad := cfg.Radius
	if !finite32(rad) || rad <= 0 {
		rad = w / 2
	}
	col := cfg.Color
	if !col.IsSet() {
		col = tok.Selection.Mark
	}
	if col.A == 0 {
		return
	}
	insetX := cfg.InsetX
	if !finite32(insetX) {
		insetX = 0
	}
	x := bounds.X + insetX
	if rtl {
		x = bounds.X + bounds.W - insetX - w
	}
	left, right := max(bounds.X, x), min(bounds.X+bounds.W, x+w)
	if !finite32(left) || !finite32(right) || right <= left {
		return
	}
	p.Fill(ui.Rect{X: left, Y: bounds.Y + insetY, W: right - left, H: bounds.H - 2*insetY}, PainterColor(p, tok, col), min(rad, (right-left)/2))
}

// PaintDisclosureChevron paints an RTL-aware disclosure chevron inside bounds
// rotated smoothly from collapsed (progress=0, pointing toward inline-end) to
// expanded (progress=1, pointing downward).
func PaintDisclosureChevron(p *ui.Painter, bounds ui.Rect, progress float32, rtl bool, ink s.Color) {
	if p == nil || bounds.W <= 0 || bounds.H <= 0 || ink.A == 0 ||
		!finite32(bounds.X) || !finite32(bounds.Y) || !finite32(bounds.W) || !finite32(bounds.H) ||
		!finite32(bounds.X+bounds.W) || !finite32(bounds.Y+bounds.H) {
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
	if p == nil || depth <= 0 || bounds.W <= 0 || bounds.H <= 0 || color.A == 0 ||
		!finite32(bounds.X) || !finite32(bounds.Y) || !finite32(bounds.W) || !finite32(bounds.H) ||
		!finite32(indent) || !finite32(baseOffset) || indent <= 0 {
		return
	}
	col := Color(p.Theme(), color)
	first := max(0, math.Ceil((-0.5-float64(baseOffset))/float64(indent)))
	if first >= float64(depth) {
		return
	}
	// Skip coincident levels when columns are narrower than a stroke.
	stride := math.Ceil(1 / float64(indent))
	for level := first; level < float64(depth) && level+stride > level; level += stride {
		offset := float32(float64(baseOffset) + level*float64(indent))
		if offset >= bounds.W+0.5 {
			break
		}
		x := bounds.X + offset
		if rtl {
			x = bounds.X + bounds.W - offset
		}
		left, right := max(bounds.X, x-0.5), min(bounds.X+bounds.W, x+0.5)
		if right > left {
			p.Fill(ui.Rect{X: left, Y: bounds.Y, W: right - left, H: bounds.H}, col, 0)
		}
	}
}

// SupportingInk returns a contrast-fitted muted ink over rowFill composited
// onto hostFill (defaulting to tok.Surface.Canvas), falling back toward
// tok.Selection.Text when muted text falls below WCAG normal-text contrast.
func SupportingInk(tok *theme.Tokens, rowFill, hostFill s.Color) s.Color {
	if tok == nil {
		return s.Color{}
	}
	hostFill = TokenColor(tok, hostFill)
	if hostFill.A == 0 {
		hostFill = TokenColor(tok, tok.Surface.Canvas)
	}
	bg := theme.Composite(TokenColor(tok, rowFill), hostFill)
	return FitInk(TokenColor(tok, tok.Text.Muted), bg, theme.ContrastNormalText, TokenColor(tok, tok.Selection.Text))
}

type edgeGradient struct {
	ink               s.Color
	start, end, angle float32
	hasStart, hasEnd  bool
	mask              ui.Mask
}

// Only the immutable gradient is shared. The caller can replace an
// element's mask at any time, so always submit the requested layer.
var lastGradient atomic.Pointer[edgeGradient]

// ScrollEdgeMask applies or clears an edge-fade alpha mask on el based on
// scroll offset and scrollable limit, using a 2-DIP edge threshold.
func ScrollEdgeMask(el ui.Element, ink s.Color, offset, limit, start, end, angle float32) {
	if !el.Valid() || !finite32(offset) || !finite32(limit) || limit <= 2 ||
		!finite32(start) || !finite32(end) || !finite32(angle) {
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
	start = max(float32(0), min(float32(1), start))
	end = max(float32(0), min(float32(1), end))
	if g := lastGradient.Load(); g != nil && g.ink == ink && g.start == start && g.end == end && g.angle == angle && g.hasStart == hasStart && g.hasEnd == hasEnd {
		el.Mask(g.mask)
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
	stops = stops[:len(stops):len(stops)]
	mask := ui.Mask{Image: ui.LinearGradient{Angle: angle, Stops: stops}}
	lastGradient.Store(&edgeGradient{ink, start, end, angle, hasStart, hasEnd, mask})
	el.Mask(mask)
}

func meterReadingKnown(r MeterReading) bool {
	return r.Known && finite64(r.Min) && finite64(r.Max) && finite64(r.Value) && r.Max >= r.Min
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
	known := ui.NewMemo(func() bool { return meterReadingKnown(read()) })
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
			if !alive || !el.Valid() || !meterReadingKnown(r) {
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
			if !alive || !el.Valid() || meterReadingKnown(r) {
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
