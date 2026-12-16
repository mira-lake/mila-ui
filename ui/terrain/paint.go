package terrain

import (
	"fmt"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/terrainnative"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func terrainStyle(tok *theme.Tokens, accent mygostyle.Color) terrainPaintStyle {
	if !accent.IsSet() || accent.A == 0 {
		accent = tok.Status.Neutral.Mark
	}
	return terrainPaintStyle{
		light:    tok.Mode == theme.AppearanceLight,
		accent:   accent,
		floor:    tok.Surface.Subtle,
		shadow:   tok.Shadow.Subtle.Color,
		hover:    tok.Selection.SurfaceHover,
		baseEdge: tok.Border.Base,
		subtle:   tok.Border.Subtle,
		strong:   tok.Border.Strong,
		control:  tok.Border.Control,
		mark:     tok.Selection.Mark,
		outline:  tok.Text.Primary,
		focus:    tok.Focus.Ring,
		tick:     tok.Text.Tertiary,
		caption:  tok.Typography.Caption,
		font:     tok.Typography.UIFont,
	}
}

type terrainPaintStyle struct {
	controls                          ui.Rect
	light                             bool
	accent, floor, shadow, hover      mygostyle.Color
	baseEdge, subtle, strong, control mygostyle.Color
	mark, outline, focus, tick        mygostyle.Color
	caption                           float32
	font                              string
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

func (tc *terrainTickCache) layoutFor(p *ui.Painter, key terrainTickStyleKey, slot int, text string) *ui.TextLayout {
	if tc.style != key {
		tc.style = key
		tc.attr = mygostyle.Of(mygostyle.Font(key.font), mygostyle.FontSize(key.size))
		tc.entries = [15]terrainTickEntry{}
	}
	if tc.entries[slot].layout == nil || tc.entries[slot].text != text {
		tc.entries[slot].layout = p.ShapeText(text, tc.attr, 0)
		tc.entries[slot].text = text
	}
	return tc.entries[slot].layout
}

func paintTerrain(c *ui.Context, p *ui.Painter, r ui.Rect, s *ActivityTerrainState, m *terrainMotion, annotations terrainAnnotations, reduced, unavailable bool, style terrainPaintStyle) {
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
	base, accent := style.floor, style.accent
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
		light := style.light
		for faceIndex, face := range scene.Faces {
			hour := s.adopted.hours[face.Cell]
			value := float32(0)
			if s.summary.Peak.Value > 0 {
				value = float32(hour.Value / s.summary.Peak.Value)
			}
			var fill mygostyle.Color
			if light {
				// Light mode keeps low-value facets separated from the pale floor
				// and shades side faces darker toward Border.Strong instead of
				// washing them lighter toward Surface.Subtle.
				fill = base.Mix(accent, .24+value*.76)
				if value == 0 {
					fill = style.baseEdge
				}
				fill = fill.Mix(style.strong, (1-face.Shade)*.22)
			} else {
				fill = base.Mix(accent, .16+value*.84)
				if value == 0 {
					fill = style.subtle
				}
				fill = fill.Mix(base, (1-face.Shade)*.2)
			}
			selected := hour.ID != "" && s.Selected == hour.ID
			if face.Cell/24 == activeDay || face.Cell%24 == activeHour {
				// Hue distinguishes interaction from the neutral value scale.
				fill = fill.Mix(style.mark, .28)
			}
			if selected {
				fill = fill.Mix(style.mark, .25)
			}
			if unavailable {
				fill = base.Mix(fill, .4)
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
					m.scratchPath.Reset()
					m.scratchPath.MoveTo(face.Points[0].X+ox, face.Points[0].Y+oy)
					m.scratchPath.LineTo(face.Points[2].X+ox, face.Points[2].Y+oy)
					slashWidth, slashColor := float32(.7), style.control
					if light {
						slashWidth, slashColor = 1, style.strong
					}
					p.StrokePath(&m.scratchPath, slashWidth, slashColor)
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
		rtl:   ui.Untrack(c.Direction) == ui.RightToLeft,
	}
	if sys := c.TextSystem(); sys != nil {
		tickKey.hasSys = true
		tickKey.textGen = sys.Generation()
	}
	for i, tick := range annotations.Days {
		if tick.Text != "" && tick.Box.Intersect(style.controls).Empty() {
			p.Text(m.tickCache.layoutFor(p, tickKey, i, tick.Text), r.X+tick.Box.X, r.Y+tick.Box.Y, style.tick)
		}
	}
	for i, tick := range annotations.Hours {
		if tick.Text != "" && tick.Box.Intersect(style.controls).Empty() {
			p.Text(m.tickCache.layoutFor(p, tickKey, len(annotations.Days)+i, tick.Text), r.X+tick.Box.X, r.Y+tick.Box.Y, style.tick)
		}
	}
}

func terrainHourTick(hour int, width float32) string {
	if width >= 560 {
		return fmt.Sprintf("%02d:00", hour)
	}
	return fmt.Sprintf("%02d", hour)
}
