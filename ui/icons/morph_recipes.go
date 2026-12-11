package icons

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	morphViewBox     = float32(24)
	morphStrokeWidth = float32(2)
	morphKappa       = float32(0.5522847498)
)

// MorphVariant selects one of the built-in two-state geometric morph recipes.
type MorphVariant uint8

const (
	// MorphSidebar slides a vertical panel divider from the left pane
	// (active=false) to the right pane (active=true).
	MorphSidebar MorphVariant = iota
	// MorphList expands a leading rail bar while indenting three horizontal rows.
	MorphList
	// MorphGrid rounds four rounded-square cells into circular dots.
	MorphGrid
	// MorphCompact pulls three horizontal bars closer together for dense spacing.
	MorphCompact
	// MorphMenu morphs three horizontal menu bars into a diagonal close cross.
	MorphMenu
	// MorphSearch enlarges the search lens and extends its diagonal handle.
	MorphSearch
	// MorphPlay morphs a filled play triangle into a filled stop square.
	MorphPlay
	// MorphCheck fills a rounded checkbox square and draws a contrasting checkmark.
	MorphCheck
)

var morphVariantNames = [...]string{
	MorphSidebar: "sidebar",
	MorphList:    "list",
	MorphGrid:    "grid",
	MorphCompact: "compact",
	MorphMenu:    "menu",
	MorphSearch:  "search",
	MorphPlay:    "play",
	MorphCheck:   "check",
}

// Valid reports whether v identifies one of the built-in morph variants.
func (v MorphVariant) Valid() bool {
	return int(v) < len(morphVariantNames)
}

// String returns the canonical lowercase name of v, or an empty string for an
// unknown variant.
func (v MorphVariant) String() string {
	if !v.Valid() {
		return ""
	}
	return morphVariantNames[v]
}

// MorphVariants allocates and returns a fresh slice containing all built-in
// two-state morph variants in display order, so callers may safely modify or
// reorder the returned slice without affecting package state.
func MorphVariants() []MorphVariant {
	out := make([]MorphVariant, len(morphVariantNames))
	for i := range morphVariantNames {
		out[i] = MorphVariant(i)
	}
	return out
}

func paintMorphRecipe(
	p *ui.Painter,
	r ui.Rect,
	variant MorphVariant,
	progress float32,
	ink s.Color,
	checkInk s.Color,
	strokeUnits float32,
) {
	if p == nil || !variant.Valid() || !validIconRect(r) {
		return
	}
	if t := p.Theme(); t != nil {
		ink = t.Resolve(ink)
	}
	if ink.A == 0 {
		return
	}
	t := float32(0)
	if finiteFloat32(progress) {
		t = clamp01(progress)
	}
	if !finiteFloat32(strokeUnits) || strokeUnits <= 0 {
		strokeUnits = morphStrokeWidth
	}

	scale := min(r.W, r.H) / morphViewBox
	ox := r.X + (r.W-morphViewBox*scale)/2
	oy := r.Y + (r.H-morphViewBox*scale)/2
	sw := strokeUnits * scale

	scratch := scratchPathPool.Get().(*ui.Path)
	defer scratchPathPool.Put(scratch)

	switch variant {
	case MorphSidebar:
		paintMorphSidebar(p, scratch, ox, oy, scale, sw, ink, t)
	case MorphList:
		paintMorphList(p, scratch, ox, oy, scale, sw, ink, t)
	case MorphGrid:
		paintMorphGrid(p, scratch, ox, oy, scale, sw, ink, t)
	case MorphCompact:
		paintMorphCompact(p, scratch, ox, oy, scale, sw, ink, t)
	case MorphMenu:
		paintMorphMenu(p, scratch, ox, oy, scale, sw, ink, t)
	case MorphSearch:
		paintMorphSearch(p, scratch, ox, oy, scale, sw, ink, t)
	case MorphPlay:
		paintMorphPlay(p, scratch, ox, oy, scale, ink, t)
	case MorphCheck:
		paintMorphCheck(p, scratch, ox, oy, scale, sw, ink, checkInk, t)
	}
}

func emitMorphLine(dst *ui.Path, ox, oy, scale, x1, y1, x2, y2 float32) {
	dst.Reset().Cap(ui.RoundCap).Join(ui.RoundJoin).
		MoveTo(ox+x1*scale, oy+y1*scale).
		LineTo(ox+x2*scale, oy+y2*scale)
}

func emitMorphRoundRect(dst *ui.Path, ox, oy, scale, x, y, w, h, rx float32) {
	dst.Reset().Cap(ui.RoundCap).Join(ui.RoundJoin)
	if w <= 0 || h <= 0 {
		return
	}
	maxR := min(w, h) / 2
	if rx < 0 {
		rx = 0
	} else if rx > maxR {
		rx = maxR
	}

	X := ox + x*scale
	Y := oy + y*scale
	W := w * scale
	H := h * scale
	R := rx * scale

	if R <= 1e-4 {
		dst.MoveTo(X, Y).
			LineTo(X+W, Y).
			LineTo(X+W, Y+H).
			LineTo(X, Y+H).
			Close()
		return
	}

	k := R * morphKappa
	flatX := W > 2*R+1e-4
	flatY := H > 2*R+1e-4

	dst.MoveTo(X+R, Y)
	if flatX {
		dst.LineTo(X+W-R, Y)
	}
	dst.CubeTo(X+W-R+k, Y, X+W, Y+R-k, X+W, Y+R)
	if flatY {
		dst.LineTo(X+W, Y+H-R)
	}
	dst.CubeTo(X+W, Y+H-R+k, X+W-R+k, Y+H, X+W-R, Y+H)
	if flatX {
		dst.LineTo(X+R, Y+H)
	}
	dst.CubeTo(X+R-k, Y+H, X, Y+H-R+k, X, Y+H-R)
	if flatY {
		dst.LineTo(X, Y+R)
	}
	dst.CubeTo(X, Y+R-k, X+R-k, Y, X+R, Y)
	dst.Close()
}

func paintMorphSidebar(p *ui.Painter, scratch *ui.Path, ox, oy, scale, sw float32, ink s.Color, t float32) {
	emitMorphRoundRect(scratch, ox, oy, scale, 3, 3, 18, 18, 2)
	p.StrokePath(scratch, sw, ink)

	x := lerp32(9, 15, t)
	emitMorphLine(scratch, ox, oy, scale, x, 3, x, 21)
	p.StrokePath(scratch, sw, ink)
}

func paintMorphList(p *ui.Painter, scratch *ui.Path, ox, oy, scale, sw float32, ink s.Color, t float32) {
	y := lerp32(11, 5, t)
	h := lerp32(2, 14, t)
	emitMorphRoundRect(scratch, ox, oy, scale, 2, y, 2, h, 1)
	p.StrokePath(scratch, sw, ink)

	x1 := lerp32(4, 8, t)
	for _, rowY := range [3]float32{7, 12, 17} {
		emitMorphLine(scratch, ox, oy, scale, x1, rowY, 20, rowY)
		p.StrokePath(scratch, sw, ink)
	}
}

var morphGridCells = [4][2]float32{
	{4, 4},
	{13, 4},
	{4, 13},
	{13, 13},
}

func paintMorphGrid(p *ui.Painter, scratch *ui.Path, ox, oy, scale, sw float32, ink s.Color, t float32) {
	shift := lerp32(0, 0.5, t)
	side := lerp32(7, 6, t)
	rx := lerp32(1, 3, t)
	for _, cell := range morphGridCells {
		emitMorphRoundRect(scratch, ox, oy, scale, cell[0]+shift, cell[1]+shift, side, side, rx)
		p.StrokePath(scratch, sw, ink)
	}
}

var (
	morphCompactSpread = [3]float32{6, 12, 18}
	morphCompactTight  = [3]float32{9, 12, 15}
)

func paintMorphCompact(p *ui.Painter, scratch *ui.Path, ox, oy, scale, sw float32, ink s.Color, t float32) {
	for i := range morphCompactSpread {
		y := lerp32(morphCompactSpread[i], morphCompactTight[i], t)
		emitMorphLine(scratch, ox, oy, scale, 4, y, 20, y)
		p.StrokePath(scratch, sw, ink)
	}
}

func paintMorphMenu(p *ui.Painter, scratch *ui.Path, ox, oy, scale, sw float32, ink s.Color, t float32) {
	topX1 := lerp32(4, 6, t)
	topX2 := lerp32(20, 18, t)
	topY2 := lerp32(6, 18, t)
	emitMorphLine(scratch, ox, oy, scale, topX1, 6, topX2, topY2)
	p.StrokePath(scratch, sw, ink)

	midAlpha := clamp01(1 - t)
	if midAlpha > .01 {
		midInk := ink
		if midAlpha < .999 {
			midInk = ink.Alpha(midAlpha)
		}
		emitMorphLine(scratch, ox, oy, scale, 4, 12, 20, 12)
		p.StrokePath(scratch, sw, midInk)
	}

	botX1 := lerp32(4, 6, t)
	botX2 := lerp32(20, 18, t)
	botY2 := lerp32(18, 6, t)
	emitMorphLine(scratch, ox, oy, scale, botX1, 18, botX2, botY2)
	p.StrokePath(scratch, sw, ink)
}

func paintMorphSearch(p *ui.Painter, scratch *ui.Path, ox, oy, scale, sw float32, ink s.Color, t float32) {
	radius := lerp32(6, 7, t)
	scratch.Reset().Cap(ui.RoundCap).Join(ui.RoundJoin).
		Circle(ox+10*scale, oy+10*scale, radius*scale)
	p.StrokePath(scratch, sw, ink)

	start := lerp32(14.5, 15, t)
	end := lerp32(19, 20.5, t)
	emitMorphLine(scratch, ox, oy, scale, start, start, end, end)
	p.StrokePath(scratch, sw, ink)
}

func paintMorphPlay(p *ui.Painter, scratch *ui.Path, ox, oy, scale float32, ink s.Color, t float32) {
	x0, y0 := lerp32(8, 7, t), lerp32(5, 7, t)
	x1, y1 := lerp32(8, 7, t), lerp32(19, 17, t)
	x2, y2 := float32(17), lerp32(12, 17, t)
	x3, y3 := float32(17), lerp32(12, 7, t)
	scratch.Reset().
		MoveTo(ox+x0*scale, oy+y0*scale).
		LineTo(ox+x1*scale, oy+y1*scale).
		LineTo(ox+x2*scale, oy+y2*scale).
		LineTo(ox+x3*scale, oy+y3*scale).
		Close()
	p.FillPath(scratch, ink)
}

func paintMorphCheck(p *ui.Painter, scratch *ui.Path, ox, oy, scale, sw float32, ink, checkInk s.Color, t float32) {
	emitMorphRoundRect(scratch, ox, oy, scale, 4, 4, 16, 16, 4)
	p.StrokePath(scratch, sw, ink)

	if t <= .01 {
		return
	}

	fillInk := ink
	if t < .999 {
		fillInk = ink.Alpha(t)
	}
	p.FillPath(scratch, fillInk)

	mark := checkInk
	if !mark.IsSet() {
		mark = morphContrastColor(ink, p.Theme())
	} else if th := p.Theme(); th != nil {
		mark = th.Resolve(mark)
	}
	if mark.A == 0 {
		return
	}
	if t < .999 {
		mark = mark.Alpha(t)
	}
	scratch.Reset().Cap(ui.RoundCap).Join(ui.RoundJoin).
		MoveTo(ox+7*scale, oy+12.5*scale).
		LineTo(ox+10.5*scale, oy+16*scale).
		LineTo(ox+17*scale, oy+8*scale)
	if t < .999 {
		scratch.Trim(0, t)
	}
	p.StrokePath(scratch, sw, mark)
}

var (
	morphFallbackLight = s.RGB(255, 255, 255)
	morphFallbackDark  = s.RGB(24, 24, 27)
)

func morphBestContrast(fill [4]uint8, fillLum float64, candidates []s.Color) s.Color {
	var best s.Color
	bestRatio := float64(-1)
	for _, cand := range candidates {
		if cand.A == 0 {
			continue
		}
		over := morphBlendOver(morphRGBA(cand), fill)
		candLum := morphRGBLuminance(over)
		hi, lo := fillLum, candLum
		if hi < lo {
			hi, lo = lo, hi
		}
		ratio := (hi + 0.05) / (lo + 0.05)
		if ratio > bestRatio {
			bestRatio = ratio
			best = cand
		}
	}
	return best
}

func morphContrastColor(ink s.Color, t *ui.Theme) s.Color {
	if t != nil {
		ink = t.Resolve(ink)
	}
	fill := morphRGBA(ink)
	if t != nil {
		bg := t.Resolve(t.Background)
		if bg.A > 0 {
			fill = morphBlendOver(fill, morphRGBA(bg))
		}
	}
	fillLum := morphRGBLuminance(fill)

	if t != nil {
		candidates := [3]s.Color{
			t.Resolve(t.Background),
			t.Resolve(t.Text),
			t.Resolve(t.Surface),
		}
		if best := morphBestContrast(fill, fillLum, candidates[:]); best.A > 0 {
			return best
		}
	}
	fallback := [2]s.Color{morphFallbackLight, morphFallbackDark}
	return morphBestContrast(fill, fillLum, fallback[:])
}

func morphRGBA(c s.Color) [4]uint8 {
	return [4]uint8{c.R, c.G, c.B, c.A}
}

func morphBlendOver(fg, bg [4]uint8) [4]uint8 {
	if fg[3] == 255 || bg[3] == 0 {
		return fg
	}
	if fg[3] == 0 {
		return bg
	}
	fa := float64(fg[3]) / 255.0
	ba := float64(bg[3]) / 255.0
	outA := fa + ba*(1-fa)
	if outA <= 0 {
		return [4]uint8{}
	}
	blend := func(fc, bc uint8) uint8 {
		return uint8(math.Round((float64(fc)*fa + float64(bc)*ba*(1-fa)) / outA))
	}
	return [4]uint8{
		blend(fg[0], bg[0]),
		blend(fg[1], bg[1]),
		blend(fg[2], bg[2]),
		uint8(math.Round(outA * 255.0)),
	}
}

func morphRGBLuminance(rgba [4]uint8) float64 {
	lin := func(v uint8) float64 {
		c := float64(v) / 255.0
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(rgba[0]) + 0.7152*lin(rgba[1]) + 0.0722*lin(rgba[2])
}
