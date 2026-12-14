package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Each surface owns its controls. Snapshot changes, presentation settings and
// the empty example have separate bindings so inspection survives refreshes.
type chartSettings struct {
	Missing, Reduced, Disabled *ui.Signal[bool]
	Mode, Update               *ui.Signal[int]
}

func newChartSettings() chartSettings {
	return chartSettings{
		Missing: ui.NewSignal(false), Reduced: ui.NewSignal(false), Disabled: ui.NewSignal(false),
		Mode: ui.NewSignal(0), Update: ui.NewSignal(0),
	}
}

func (d *chartSettings) empty() bool   { return d.Mode.Get() == 3 }
func (d *chartSettings) loading() bool { return d.Mode.Get() == 1 }
func (d *chartSettings) failure(language string) string {
	if d.Mode.Get() == 2 {
		return lineCopy(language, "Failure")
	}
	return ""
}

func chartChoice(label string, selected *ui.Signal[int], value int, active button.Variant) {
	chartChoiceButton(label, func() bool { return selected.Get() == value }, active, func() { selected.Set(value) })
}
func chartChoiceButton(label string, selected func() bool, active button.Variant, choose func()) {
	ui.DynamicOn(func() button.Variant {
		if selected() {
			return active
		}
		return button.Quiet
	}, func(v button.Variant) {
		button.Button(label, button.Options{Style: button.Style{
			Size:    button.Small,
			Variant: v,
		}}).OnClick(choose)
	})
}

func (d *chartSettings) controls(extra, actions func()) {
	lang := ui.Current().Locale()
	ui.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
		ui.Row().Style(style.Wrap(true), style.Gap(12)).Children(func() {
			extra()
			checkbox.Checkbox(d.Reduced, checkbox.Options{Label: prop.Str(lineCopy(lang, "Reduced"))})
			checkbox.Checkbox(d.Disabled, checkbox.Options{Label: prop.Str(lineCopy(lang, "Disabled"))})
		})
		ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
			for mode := range 4 {
				chartChoice(lineCopy(lang, fmt.Sprintf("Mode%d", mode)), d.Mode, mode, button.Neutral)
			}
			button.Button(lineCopy(lang, "Update"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() {
				d.Update.Set(d.Update.Peek() + 1)
			})
			if actions != nil {
				actions()
			}
		})
	})
}
