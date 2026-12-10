package appearance

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type swatchCacheKey struct {
	radius       theme.RadiusStyle
	accent       ui.Color
	highContrast bool
}

type presetSwatch struct {
	canvas                ui.Color
	base                  ui.Color
	subtle                ui.Color
	raised                ui.Color
	borderSubtle          ui.Color
	borderBase            ui.Color
	borderHairline        ui.Color
	selectionSurfaceHover ui.Color
	selectionBorder       ui.Color
	textPrimary           ui.Color
	textMuted             ui.Color
	actionPrimary         ui.Color
	brandPrimary          ui.Color
	statusInfoSurface     ui.Color
	statusInfoBorder      ui.Color
	cardRadius            float32
	smallRadius           float32
	microRadius           float32
	strokeElevation       bool
}

// swatch computes and caches non-live candidate tokens without *ui.Context in
// scope. Tint is deliberately excluded from swatchCacheKey so live tint drags
// never invalidate mode or preset miniatures.
func (s *ThemePickerState) swatch(opts theme.AppearanceOptions, mode theme.AppearanceMode, id theme.PresetID) presetSwatch {
	mode = normalizeMode(mode)
	key := swatchCacheKey{
		radius:       opts.Radius,
		accent:       opts.Accent,
		highContrast: opts.HighContrast,
	}
	if !s.swatchCacheReady || s.swatchCacheKey != key || s.swatches == nil {
		s.swatchCacheKey = key
		s.swatchCacheReady = true
		s.swatches = make(map[string]presetSwatch, 9)
	}
	cacheID := string(mode) + ":" + presetOptionID(id)
	if sw, ok := s.swatches[cacheID]; ok {
		return sw
	}
	candidate := theme.AppearanceOptions{
		Mode:         mode,
		Radius:       opts.Radius,
		Accent:       opts.Accent,
		HighContrast: opts.HighContrast,
	}
	switch mode {
	case theme.AppearanceLight:
		candidate.LightPreset = id
	case theme.AppearanceDark:
		candidate.DarkPreset = id
	}
	tok := theme.NewAppearance(candidate).Tokens()
	sw := presetSwatch{
		canvas:                tok.Surface.Canvas,
		base:                  tok.Surface.Base,
		subtle:                tok.Surface.Subtle,
		raised:                tok.Surface.Raised,
		borderSubtle:          tok.Border.Subtle,
		borderBase:            tok.Border.Base,
		borderHairline:        tok.Border.Hairline,
		selectionSurfaceHover: tok.Selection.SurfaceHover,
		selectionBorder:       tok.Selection.Border,
		textPrimary:           tok.Text.Primary,
		textMuted:             tok.Text.Muted,
		actionPrimary:         tok.Action.Primary,
		brandPrimary:          tok.Brand.Primary,
		statusInfoSurface:     tok.Status.Info.Surface,
		statusInfoBorder:      tok.Status.Info.Border,
		cardRadius:            tok.Radius.Card,
		smallRadius:           min(tok.Radius.Small, float32(4)),
		microRadius:           tok.Radius.Micro,
		strokeElevation:       tok.Traits.StrokeElevation,
	}
	s.swatches[cacheID] = sw
	return sw
}

func renderModeMiniature(c *ui.Context, sw presetSwatch) {
	ui.Row(c).FillWidth().Height(92).Radius(sw.cardRadius).Clip().
		Border(theme.BorderWidthBase, sw.borderSubtle).Background(sw.canvas).Children(func() {
		sidebar := ui.Column(c).WidthPercent(28).HeightPercent(100).Padding(8, 6).Gap(5).Background(sw.base)
		if sw.strokeElevation {
			sidebar.Border(theme.BorderWidthBase, sw.borderSubtle).BorderWidth(0, 1, 0, 0)
		} else {
			sidebar.Border(theme.BorderWidthBase, sw.borderHairline).BorderWidth(0, 1, 0, 0)
		}
		sidebar.Children(func() {
			ui.Row(c).FillWidth().Gap(3).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(2, 8).Radius(theme.RadiusPill).Background(sw.brandPrimary).Shrink(0)
				ui.Box(c).WidthPercent(64).Height(4).Radius(sw.microRadius).Background(sw.textMuted)
			})
			active := ui.Row(c).FillWidth().Height(11).Padding(0, 4).Radius(sw.smallRadius).AlignItems(ui.Center)
			if sw.strokeElevation {
				active.Border(theme.BorderWidthBase, sw.selectionBorder)
			} else {
				active.Background(sw.selectionSurfaceHover)
			}
			active.Children(func() {
				ui.Box(c).WidthPercent(70).Height(3).Radius(theme.RadiusPill).Background(sw.textPrimary)
			})
			ui.Box(c).WidthPercent(74).Height(4).Radius(sw.microRadius).Background(sw.borderBase)
			ui.Box(c).WidthPercent(56).Height(4).Radius(sw.microRadius).Background(sw.borderSubtle)
		})

		ui.Column(c).Grow(1).MinWidth(0).Padding(9, 10).Gap(6).Justify(ui.SpaceBetween).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(4).Children(func() {
				ui.Box(c).WidthPercent(54).Height(5).Radius(sw.microRadius).Background(sw.textPrimary)
				ui.Box(c).Size(18, 7).Radius(theme.RadiusPill).Background(sw.statusInfoSurface).
					Border(theme.BorderWidthBase, sw.statusInfoBorder).Shrink(0)
			})
			ui.Column(c).FillWidth().Padding(6, 7).Gap(4).Radius(sw.smallRadius).
				Background(sw.raised).Border(theme.BorderWidthBase, sw.borderHairline).Children(func() {
				ui.Box(c).WidthPercent(86).Height(4).Radius(sw.microRadius).Background(sw.textMuted)
				ui.Box(c).WidthPercent(62).Height(3).Radius(sw.microRadius).Background(sw.borderBase)
			})
			ui.Row(c).FillWidth().Gap(5).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(30, 12).Radius(sw.smallRadius).Background(sw.actionPrimary)
				ui.Box(c).Size(22, 12).Radius(sw.smallRadius).Background(sw.subtle).
					Border(theme.BorderWidthBase, sw.borderSubtle)
			})
		})
	})
}

func renderPresetSwatchTile(c *ui.Context, sw presetSwatch) {
	ui.Box(c).FillWidth().Height(40).Radius(sw.smallRadius).Clip().
		Background(sw.canvas).Border(theme.BorderWidthBase, sw.borderSubtle).
		AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		cy := r.Y + r.H/2
		// Paired tactile color orbs on the left: raised surface, primary action, brand accent dot.
		cx1 := r.X + 18
		cx2 := cx1 + 12
		cx3 := cx2 + 10
		cy3 := cy + 4

		fillCircle(p, cx1, cy, 9, sw.raised)
		strokeCircle(p, cx1, cy, 9, sw.borderBase, theme.BorderWidthBase)

		fillCircle(p, cx2, cy, 10, sw.canvas)
		fillCircle(p, cx2, cy, 9, sw.actionPrimary)

		fillCircle(p, cx3, cy3, 6, sw.canvas)
		fillCircle(p, cx3, cy3, 5, sw.brandPrimary)

		// Subtle contrast bars on the right.
		barX := max(cx3+12, r.X+r.W*0.50)
		avail := r.X + r.W - 10 - barX
		if avail >= 18 {
			p.Fill(ui.Rect{X: barX, Y: cy - 5, W: avail * 0.84, H: 4}, sw.textPrimary, 2)
			p.Fill(ui.Rect{X: barX, Y: cy + 2, W: avail * 0.56, H: 3}, sw.textMuted, 1.5)
		}
	})
}

func fillCircle(p *ui.Painter, cx, cy, rad float32, color ui.Color) {
	if rad <= 0 || color.A == 0 {
		return
	}
	p.Fill(ui.Rect{X: cx - rad, Y: cy - rad, W: rad * 2, H: rad * 2}, color, rad)
}

func strokeCircle(p *ui.Painter, cx, cy, rad float32, color ui.Color, width float32) {
	if rad <= 0 || width <= 0 || color.A == 0 {
		return
	}
	p.Stroke(ui.Rect{X: cx - rad, Y: cy - rad, W: rad * 2, H: rad * 2}, color, rad, width)
}
