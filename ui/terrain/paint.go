package terrain

import (
	"fmt"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/terrainnative"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func terrainStyle(tok *theme.Tokens, accent mygostyle.Color) terrainPaintStyle {
	scale := paintutil.NewValueScale(tok, tok.Native, accent, tok.Status.Neutral.Mark)
	return terrainPaintStyle{
		scale:         scale,
		shadow:        tok.Shadow.Subtle.Color,
		hover:         tok.Selection.SurfaceHover,
		strong:        tok.Border.Strong,
		mark:          tok.Selection.Mark,
		outline:       tok.Text.Primary,
		focus:         tok.Focus.Ring,
		tick:          tok.Text.Tertiary,
		tickFill:      tok.Surface.Canvas,
		tickRadius:    tok.Radius.Small,
		controlRadius: tok.Radius.Control,
		microRadius:   tok.Radius.Micro,
		caption:       tok.Typography.Caption,
		font:          tok.Typography.UIFont,
	}
}

type terrainPaintStyle struct {
	controls                             ui.Rect
	scale                                paintutil.ValueScale
	shadow, hover, strong                mygostyle.Color
	mark, outline, focus, tick, tickFill mygostyle.Color
	caption, tickRadius                  float32
	controlRadius, microRadius           float32
	font                                 string
}

type terrainStyleCache struct {
	rawColor mygostyle.Color

	baseValid bool
	baseStamp uint64
	baseRaw   mygostyle.Color
	baseStyle terrainPaintStyle

	overrideValid bool
	overrideTheme ui.Theme
	overrideRaw   mygostyle.Color
	overrideStyle terrainPaintStyle
}

// update refreshes the primary style branch from the reactively sampled theme
// and raw accent color, returning true when the cached style or raw color changed.
func (c *terrainStyleCache) update(tok *theme.Tokens, raw mygostyle.Color) bool {
	stamp := paintutil.TokenStamp(tok)
	if c.baseValid && c.baseStamp == stamp && c.baseRaw == raw {
		return false
	}
	rawChanged := c.rawColor != raw
	c.rawColor = raw
	c.baseValid = true
	c.baseStamp = stamp
	c.baseRaw = raw
	if tok == nil {
		tok = theme.TokensPtrFor(nil)
	}
	c.baseStyle = terrainStyle(tok, paintutil.Color(tok.Native, raw))
	if rawChanged {
		c.overrideValid = false
	}
	return true
}

// forPainter returns the cached terrainPaintStyle for p without invoking the
// host Color callback. Painter theme overrides use a separate cached branch.
func (c *terrainStyleCache) forPainter(p *ui.Painter, baseTok *theme.Tokens) terrainPaintStyle {
	pt := p.Theme()
	if pt == nil || paintutil.MatchesNativeTheme(pt, baseTok) {
		stamp := paintutil.TokenStamp(baseTok)
		if !c.baseValid || c.baseStamp != stamp || c.baseRaw != c.rawColor {
			tok := baseTok
			if tok == nil {
				tok = paintutil.PainterTokens(pt, baseTok)
			}
			c.baseValid = true
			c.baseStamp = paintutil.TokenStamp(tok)
			c.baseRaw = c.rawColor
			c.baseStyle = terrainStyle(tok, paintutil.Color(tok.Native, c.rawColor))
		}
		return c.baseStyle
	}
	if c.overrideValid && c.overrideRaw == c.rawColor && c.overrideTheme == *pt {
		return c.overrideStyle
	}
	tok := paintutil.PainterTokens(pt, baseTok)
	c.overrideValid = true
	c.overrideTheme = *pt
	c.overrideRaw = c.rawColor
	c.overrideStyle = terrainStyle(tok, paintutil.Color(pt, c.rawColor))
	return c.overrideStyle
}

func (s terrainPaintStyle) drawMissingStroke(p *ui.Painter, path *ui.Path, x1, y1, x2, y2 float32) {
	path.Reset()
	path.MoveTo(x1, y1)
	path.LineTo(x2, y2)
	p.StrokePath(path, 1, s.strong)
}

type terrainTickStyleKey struct {
	font    string
	size    float32
	scale   float32
	rtl     bool
	hasSys  bool
	textGen uint64
}

type terrainTickEntry struct {
	text   string
	layout *ui.TextLayout
}

type terrainTickCache struct {
	style   terrainTickStyleKey
	attr    mygostyle.Attr
	entries [15]terrainTickEntry
}

func (tc *terrainTickCache) layoutFor(c *ui.Context, key terrainTickStyleKey, slot int, text string) *ui.TextLayout {
	if c == nil || c.TextSystem() == nil {
		return nil
	}
	if tc.style != key {
		tc.style = key
		tc.attr = mygostyle.Of(mygostyle.Font(key.font), mygostyle.FontSize(key.size))
		tc.entries = [15]terrainTickEntry{}
	}
	if tc.entries[slot].layout == nil || tc.entries[slot].text != text {
		if key.rtl {
			// ShapeText has no paragraph direction for neutral day and hour labels.
			params := c.ShapeText("", tc.attr, 0).Params
			params.Text, params.RTL = text, true
			tc.entries[slot].layout = c.TextSystem().Layout(params)
		} else {
			tc.entries[slot].layout = c.ShapeText(text, tc.attr, 0)
		}
		tc.entries[slot].text = text
	}
	return tc.entries[slot].layout
}

func paintTerrain(c *ui.Context, p *ui.Painter, r ui.Rect, s *ActivityTerrainState, m *terrainMotion, annotations terrainAnnotations, reduced, unavailable, rtl bool, style terrainPaintStyle) {
	var font string
	if nt := p.Theme(); nt != nil {
		font = nt.Font
	}
	if font == "" {
		font = style.font
	}
	scene := m.scene(r.W, r.H, p.Now(), reduced || unavailable)
	if p.Accelerated() {
		scene.prepareNative()
	}
	projection := scene.Projection
	activeDay, activeHour := -1, -1
	if annotations.Cell >= 0 {
		activeDay, activeHour = annotations.Cell/24, annotations.Cell%24
	}
	base := style.scale.Base
	drawBodies := func(ox, oy float32) {
		if p.Accelerated() {
			p.Transform(scene.floor.Then(ui.Translation(0, 4)), func() { p.Fill(terrainLocalRect, style.shadow, 0) })
			p.Transform(scene.floor, func() { p.Fill(terrainLocalRect, base, 0) })
			if activeDay >= 0 {
				p.Transform(scene.rows[activeDay], func() { p.Fill(terrainLocalRect, style.hover, 0) })
				column := terrainnative.Plane(terrainnative.View(projection), 4, float32(activeHour)-12, 0, -3.5, 1, 7)
				p.Transform(column, func() { p.Fill(terrainLocalRect, style.hover, 0) })
			}
		} else {
			// MyGo's software scan converter is faster for flat polygons than
			// inverse-mapping every rectangle pixel. Keep the same geometry,
			// translated into path coordinates so tiled path masks stay on the
			// pixel grid when the stage origin is fractional.
			floor := terrainFloorPoints(projection, -3.5, 3.5)
			setTerrainPath(&m.scratchPath, floor, ox, oy+4)
			p.FillPath(&m.scratchPath, style.shadow)
			setTerrainPath(&m.scratchPath, floor, ox, oy)
			p.FillPath(&m.scratchPath, base)
			if activeDay >= 0 {
				row := terrainFloorPoints(projection, float64(activeDay)-3.5, float64(activeDay)-2.5)
				setTerrainPath(&m.scratchPath, row, ox, oy)
				p.FillPath(&m.scratchPath, style.hover)
				x := float64(activeHour) - 12
				column := [4]terrainPoint{projection.Point(terrainVec{X: x, Y: 0, Z: -3.5}), projection.Point(terrainVec{X: x + 1, Y: 0, Z: -3.5}), projection.Point(terrainVec{X: x + 1, Y: 0, Z: 3.5}), projection.Point(terrainVec{X: x, Y: 0, Z: 3.5})}
				setTerrainPath(&m.scratchPath, column, ox, oy)
				p.FillPath(&m.scratchPath, style.hover)
			}
		}
		for faceIndex, face := range scene.Faces {
			hour := s.adopted.hours[face.Cell]
			value := float32(0)
			if s.summary.Peak.Value > 0 {
				value = float32(hour.Value / s.summary.Peak.Value)
			}
			fill := style.scale.EmptyFacet
			if value > 0 {
				fill = style.scale.Value(value)
			}
			fill = style.scale.Shade(fill, face.Shade)
			selected := hour.ID != "" && s.Selected == hour.ID
			// Hue distinguishes interaction from the neutral value scale.
			fill = themerecipe.TerrainFacetEmphasis(fill, style.mark, face.Cell/24 == activeDay || face.Cell%24 == activeHour, selected)
			if unavailable {
				fill = theme.DisabledValueColor(base, fill)
			}
			if p.Accelerated() {
				p.Transform(scene.planes[faceIndex], func() {
					p.Fill(terrainLocalRect, fill, 0)
				})
			} else {
				setTerrainPath(&m.scratchPath, face.Points, ox, oy)
				p.FillPath(&m.scratchPath, fill)
			}
			if face.Top {
				if (annotations.Cell == face.Cell || selected) && !unavailable {
					setTerrainPath(&m.scratchPath, face.Points, ox, oy)
					outline := style.outline
					if selected || m.keyboard {
						outline = style.focus
					}
					p.StrokePath(&m.scratchPath, 1.4, outline)
				}
				if hour.ID == "" {
					style.drawMissingStroke(p, &m.scratchPath, face.Points[0].X+ox, face.Points[0].Y+oy, face.Points[2].X+ox, face.Points[2].Y+oy)
				}
			}
		}
	}
	if p.Accelerated() {
		p.Transform(ui.Translation(r.X, r.Y), func() { drawBodies(0, 0) })
	} else {
		drawBodies(r.X, r.Y)
	}
	tickKey := terrainTickStyleKey{
		font:  font,
		size:  style.caption,
		scale: p.Scale(),
		rtl:   rtl,
	}
	if sys := c.TextSystem(); sys != nil {
		tickKey.hasSys = true
		tickKey.textGen = sys.Generation()
	}
	drawTick := func(slot int, tick terrainTick) {
		if tick.Text == "" || !tick.Box.Intersect(style.controls).Empty() {
			return
		}
		x, y := r.X+tick.Box.X, r.Y+tick.Box.Y
		if tick.Inset {
			// Cropped ticks can land on any shade of the value scale.
			p.Fill(ui.Rect{X: x - 2, Y: y, W: tick.Box.W + 4, H: tick.Box.H}, style.tickFill, style.tickRadius)
		}
		p.Text(m.tickCache.layoutFor(c, tickKey, slot, tick.Text), x, y, style.tick)
	}
	for i, tick := range annotations.Days {
		drawTick(i, tick)
	}
	for i, tick := range annotations.Hours {
		drawTick(len(annotations.Days)+i, tick)
	}
}

func terrainHourTick(hour int, width float32) string {
	if width >= 560 {
		return fmt.Sprintf("%02d:00", hour)
	}
	return fmt.Sprintf("%02d", hour)
}
