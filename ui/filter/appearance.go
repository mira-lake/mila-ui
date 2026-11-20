package filter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	filterControlHeight float32 = 28
	filterChipRadius    float32 = 6
	filterRemoveRadius  float32 = 4
	filterRowHeight     float32 = 30
	filterRowRadius     float32 = 6
	filterPopoverPad    float32 = 6
)

type filterPalette struct {
	black            bool
	light            bool
	dark             bool
	barBg            ui.Color
	barBorder        ui.Color
	chipBg           ui.Color
	chipBorder       ui.Color
	chipHoverBorder  ui.Color
	chipShadow       ui.Color
	chipSheen        ui.Color
	chipDangerBg     ui.Color
	chipDangerBorder ui.Color
	addBg            ui.Color
	addQuietBorder   ui.Color
	addHoverBg       ui.Color
	addPressBg       ui.Color
	addOpenBg        ui.Color
	addBorder        ui.Color
	addHoverBorder   ui.Color
	addOpenBorder    ui.Color
	menuHeaderInk    ui.Color
	menuDivider      ui.Color
	rowHighlightBg   ui.Color
	checkInk         ui.Color
	hintBg           ui.Color
	hintBorder       ui.Color
	hintInk          ui.Color
	activeIconInk    ui.Color
}

func resolveFilterPalette(t *ui.Theme) filterPalette {
	black := theme.ModeOf(t) == theme.AppearanceBlack
	if black {
		return filterPalette{
			black:            true,
			barBg:            t.Background,
			barBorder:        t.Border,
			chipBg:           t.Background,
			chipBorder:       t.Border,
			chipHoverBorder:  t.TextMuted,
			chipDangerBg:     t.Background,
			chipDangerBorder: t.Danger,
			addBg:            t.Background,
			addQuietBorder:   t.Border,
			addHoverBg:       t.Background,
			addPressBg:       t.Background,
			addOpenBg:        t.Background,
			addBorder:        t.Border,
			addHoverBorder:   t.TextMuted,
			addOpenBorder:    t.Text,
			menuHeaderInk:    t.TextMuted,
			menuDivider:      t.Border.Alpha(.55),
			rowHighlightBg:   ui.Transparent,
			checkInk:         t.Text,
			hintBg:           ui.Transparent,
			hintBorder:       ui.Transparent,
			hintInk:          t.TextMuted,
			activeIconInk:    t.Text,
		}
	}
	if t.Dark {
		colors := theme.Colors(true)
		return filterPalette{
			dark:             true,
			barBg:            t.Surface,
			barBorder:        t.Border.Alpha(.65),
			chipBg:           t.Surface.Mix(t.SurfaceHover, .58),
			chipBorder:       t.Border.Alpha(.78),
			chipHoverBorder:  t.Border.Mix(t.Text, .18),
			chipSheen:        ui.RGBA(255, 255, 255, .03),
			chipDangerBg:     t.Danger.Alpha(.10),
			chipDangerBorder: t.Danger.Alpha(.45),
			addBg:            t.Surface.Mix(t.SurfaceHover, .42),
			addQuietBorder:   t.Border.Alpha(.58),
			addHoverBg:       t.SurfaceHover,
			addPressBg:       t.SurfacePressed,
			addOpenBg:        t.SurfaceHover,
			addBorder:        t.Border.Alpha(.75),
			addHoverBorder:   t.Border.Mix(t.Text, .16),
			addOpenBorder:    t.Border.Mix(t.Text, .24),
			menuHeaderInk:    t.TextMuted,
			menuDivider:      t.Border.Alpha(.45),
			rowHighlightBg:   t.SurfaceHover,
			checkInk:         t.Focus,
			hintBg:           t.Background.Alpha(.52),
			hintBorder:       t.Border.Alpha(.48),
			hintInk:          colors.Secondary,
			activeIconInk:    t.Text.Mix(t.TextMuted, .32),
		}
	}
	overlay := theme.OverlaySurfaceColor(t)
	colors := theme.Colors(false)
	return filterPalette{
		light:            true,
		barBg:            t.Surface.Alpha(.62),
		barBorder:        t.Border.Alpha(.72),
		chipBg:           overlay,
		chipBorder:       t.Border.Alpha(.82),
		chipHoverBorder:  t.Border.Mix(t.Text, .18),
		chipShadow:       ui.RGBA(0, 0, 0, .05),
		chipDangerBg:     t.Danger.Alpha(.06),
		chipDangerBorder: t.Danger.Alpha(.42),
		addBg:            overlay,
		addQuietBorder:   t.Border.Alpha(.68),
		addHoverBg:       t.SurfaceHover.Mix(overlay, .35),
		addPressBg:       t.SurfacePressed.Mix(overlay, .20),
		addOpenBg:        t.SurfaceHover,
		addBorder:        t.Border.Alpha(.82),
		addHoverBorder:   t.Border.Mix(t.Text, .18),
		addOpenBorder:    t.Border.Mix(t.Text, .24),
		menuHeaderInk:    t.TextMuted,
		menuDivider:      t.Border.Alpha(.50),
		rowHighlightBg:   t.SurfaceHover,
		checkInk:         t.Accent,
		hintBg:           t.Background,
		hintBorder:       t.Border.Alpha(.52),
		hintInk:          colors.Secondary,
		activeIconInk:    t.Text.Mix(t.TextMuted, .32),
	}
}

func styleFilterRowHighlight(t *ui.Theme, pal filterPalette, row ui.Element, active bool) {
	if !active {
		return
	}
	if pal.black {
		radius, ink := filterRowRadius, t.TextMuted
		row.Background(ui.Transparent).DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Stroke(r, ink, radius, 1)
		})
		return
	}
	row.Background(pal.rowHighlightBg)
}
