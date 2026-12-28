// Package settingsexamples contains canonical, compilable Mila UI appearance settings examples.
package settingsexamples

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Model holds host-owned appearance settings and live tint preview signals.
type Model struct {
	State     *appearance.SettingsState
	Value     *ui.Signal[appearance.SettingsValue]
	LiveTheme *ui.Signal[theme.AppearanceOptions]
}

// NewModel initializes host-owned appearance settings with dark defaults.
func NewModel() *Model {
	defaults := appearance.SettingsValue{
		Theme:        theme.AppearanceOptions{Mode: theme.AppearanceDark},
		Zoom:         1,
		ReadingWidth: appearance.ReadingWidthRegular,
	}
	return &Model{
		State:     appearance.NewSettingsState(),
		Value:     ui.NewSignal(defaults),
		LiveTheme: ui.NewSignal(defaults.Theme),
	}
}

// Settings03 demonstrates the full appearance settings panel wired to window theme, zoom, motion, and tint preview.
//
//mila:example Appearance-02
func Settings03(model *Model) {
	// Set up the window once. Retain model.State, model.Value, and model.LiveTheme on the window model.
	c := ui.Current()
	defaults := appearance.SettingsValue{
		Theme:        theme.AppearanceOptions{Mode: theme.AppearanceDark},
		Zoom:         1,
		ReadingWidth: appearance.ReadingWidthRegular,
	}
	edit := func(change func(*appearance.SettingsValue)) {
		v := model.Value.Peek()
		change(&v)
		model.Value.Set(v)
	}

	// Live tint stays separate from the saved value while dragging.
	delay := ui.NewMemo(func() time.Duration { return model.Value.Get().TooltipDelay })
	theme.AdoptAppearance(func() *theme.Appearance {
		app := theme.NewAppearance(model.LiveTheme.Get())
		app.Theme.TooltipDelay = delay.Get()
		return app
	})
	motion.Adopt(func() motion.Policy { return model.Value.Get().Motion })
	ui.Watch(func() float32 { return model.Value.Get().Zoom }, func(z, _ float32) { c.SetZoom(z) })
	zoom := func(z float32) { edit(func(v *appearance.SettingsValue) { v.Zoom = z }) }
	ui.Shortcut(ui.Cmd, ui.KeyEqual, func() { zoom(theme.StepZoom(model.Value.Peek().Zoom, 1)) })
	ui.Shortcut(ui.Cmd, ui.KeyMinus, func() { zoom(theme.StepZoom(model.Value.Peek().Zoom, -1)) })
	ui.Shortcut(ui.Cmd, ui.Key0, func() { zoom(1) })

	appearance.SettingsPanel(model.State, model.Value, appearance.SettingsOptions{
		OnThemeChange: func(next theme.AppearanceOptions) {
			edit(func(v *appearance.SettingsValue) { v.Theme = next })
			model.LiveTheme.Set(next)
		},
		OnTintPreview: func(t theme.Tint) {
			next := model.Value.Peek().Theme
			next.Tint = t
			model.LiveTheme.Set(next)
		},
		OnTintCommit: func(t theme.Tint) {
			edit(func(v *appearance.SettingsValue) { v.Theme.Tint = t })
			model.LiveTheme.Set(model.Value.Peek().Theme)
		},
		OnCodeStyleChange: func(s codeblock.CodeStyle) {
			edit(func(v *appearance.SettingsValue) { v.CodeStyle = s })
		},
		OnZoomChange: zoom,
		OnReadingWidthChange: func(w appearance.ReadingWidth) {
			edit(func(v *appearance.SettingsValue) { v.ReadingWidth = w })
		},
		OnMotionChange: func(p motion.Policy) {
			edit(func(v *appearance.SettingsValue) { v.Motion = p })
		},
		OnTooltipDelayChange: func(d time.Duration) {
			edit(func(v *appearance.SettingsValue) { v.TooltipDelay = d })
		},
		OnResetAll: func() {
			model.Value.Set(defaults)
			model.LiveTheme.Set(defaults.Theme)
		},
	}).Key("appearance")
}
