package workbench

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type localAppearanceReader struct {
	source *ui.Signal[*appearance.SettingsValue]
}

func (r localAppearanceReader) Get() appearance.SettingsValue  { return *r.source.Get() }
func (r localAppearanceReader) Peek() appearance.SettingsValue { return *r.source.Peek() }

func (s *State) renderSettingsAppearancePage(
	_ string,
	availW float32,
	reduced bool,
	host Host,
) {
	innerW := max(0, availW-64)
	ui.ScrollView().Key("settings-page-appearance").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).
		TrackScroll(s.settings.appearanceScroll).Children(func() {
		center := ui.Column().Key("settings-appearance-center").Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Padding(24, 32, 36, 32))
		size := center.Size()
		center.Children(func() {
			width := func() float32 {
				if w := size.Get().Width; w > 0 {
					return max(0, w-64)
				}
				return innerW
			}
			if host.RenderAppearance != nil {
				host.RenderAppearance(width)
				return
			}
			value := s.settings.localAppearanceVal
			update := func(edit func(*appearance.SettingsValue)) {
				next := *value.Peek()
				edit(&next)
				value.Set(&next)
				s.workspaceChanged()
			}
			settings := localAppearanceReader{value}
			wbWithReduced(reduced, func() {
				appearance.SettingsPanel(&s.settings.localAppearanceState, settings, appearance.SettingsOptions{
					OnThemeChange: func(next theme.AppearanceOptions) {
						update(func(v *appearance.SettingsValue) { v.Theme = next })
					},
					OnTintCommit: func(t theme.Tint) {
						update(func(v *appearance.SettingsValue) { v.Theme.Tint = t })
					},
					OnCodeStyleChange: func(style codeblock.CodeStyle) {
						update(func(v *appearance.SettingsValue) { v.CodeStyle = style })
					},
					OnZoomChange: func(z float32) {
						update(func(v *appearance.SettingsValue) { v.Zoom = z })
					},
					OnReadingWidthChange: func(rw appearance.ReadingWidth) {
						update(func(v *appearance.SettingsValue) { v.ReadingWidth = rw })
					},
					OnMotionChange: func(p motion.Policy) {
						update(func(v *appearance.SettingsValue) { v.Motion = p })
					},
					OnTooltipDelayChange: func(d time.Duration) {
						update(func(v *appearance.SettingsValue) { v.TooltipDelay = d })
					},
					OnResetAll: func() {
						value.Set(new(defaultSettingsAppearance()))
						s.settings.localAppearanceState.ResetDrafts()
						s.workspaceChanged()
					},
				}).Key("wb-local-appearance").Style(style.MaxWidth(func() float32 { return min(780, max(360, width())) }))
			}, style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center))
		})
	})
}

func defaultSettingsAppearance() appearance.SettingsValue {
	return appearance.SettingsValue{Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark}}
}
