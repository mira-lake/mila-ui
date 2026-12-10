package workbench

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (s *State) renderSettingsAppearancePage(
	c *ui.Context,
	locale string,
	availW float32,
	reduced bool,
	host Host,
) {
	_ = locale
	innerW := max(0, availW-64)
	ui.Scroll(c.Key("settings-page-appearance")).Fill().MinWidth(0).MinHeight(0).
		TrackScroll(&s.settings.appearanceScroll).Children(func() {
		ui.Column(c.Key("settings-appearance-center")).FillWidth().MinWidth(0).AlignItems(ui.Center).
			Padding(24, 32, 36, 32).Children(func() {
			if host.RenderAppearance != nil {
				host.RenderAppearance(c, innerW)
				return
			}
			// Standalone fallback when mounted outside the Gallery host (for example in unit tests).
			val := s.settings.localAppearanceVal
			appearance.SettingsPanel(c.Key("wb-local-appearance"), &s.settings.localAppearanceState, val, appearance.SettingsOptions{
				MaxWidth:       min(float32(780), max(float32(360), innerW)),
				AvailableWidth: innerW,
				ViewportHeight: 0,
				FillHeight:     false,
				ReduceMotion:   reduced,
				OnThemeChange: func(next theme.AppearanceOptions) {
					s.settings.localAppearanceVal.Theme = next
				},
				OnTintCommit: func(t theme.Tint) {
					s.settings.localAppearanceVal.Theme.Tint = t
				},
				OnCodeStyleChange: func(style codeblock.CodeStyle) {
					s.settings.localAppearanceVal.CodeStyle = style
				},
				OnZoomChange: func(z float32) {
					s.settings.localAppearanceVal.Zoom = z
				},
				OnReadingWidthChange: func(rw appearance.ReadingWidth) {
					s.settings.localAppearanceVal.ReadingWidth = rw
				},
				OnMotionChange: func(p motion.Policy) {
					s.settings.localAppearanceVal.Motion = p
				},
				OnTooltipDelayChange: func(d time.Duration) {
					s.settings.localAppearanceVal.TooltipDelay = d
				},
				OnResetAll: func() {
					s.settings.localAppearanceVal = appearance.SettingsValue{
						Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark},
					}
					s.settings.localAppearanceState.ResetDrafts()
				},
			})
		})
	})
}
