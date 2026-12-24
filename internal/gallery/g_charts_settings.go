package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Each surface owns its controls. Snapshot changes, presentation settings and
// the empty example have separate bindings so inspection survives refreshes.
type chartSettings struct {
	Missing, Reduced, Disabled *ui.Signal[bool]
	Mode, Update               *ui.Signal[int]
	previewHeight              *ui.Signal[float32]
}

func newChartSettings() chartSettings {
	return chartSettings{
		Missing: ui.NewSignal(false), Reduced: ui.NewSignal(false), Disabled: ui.NewSignal(false),
		Mode: ui.NewSignal(0), Update: ui.NewSignal(0),
		previewHeight: ui.NewSignal(float32(0)),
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

// A detail stage owns its vertical insets. Short feedback uses the space
// below the chart, and longer content can grow past the minimum. Module
// previews have no settings to anchor and keep their own natural layout.
type chartPreview struct {
	maxWidth float32
	complete func() bool
	flow     func(c *ui.Context, width float32, typ theme.TypographyTokens) chartPreviewFlow
	build    func()
}

type chartPreviewFlow struct {
	height  float32
	wrapped bool
}

func (d *chartSettings) preview(s *State, p chartPreview) func(float32) {
	module := s.Browser.ModuleStageOnly
	return func(float32) {
		stage := ui.Column().Key("preview").Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center))
		var content ui.Element
		stage.Children(func() {
			content = ui.Column().Key("preview-body").Style(style.Width(style.Fill), style.MaxWidth(p.maxWidth), style.MinWidth(0), style.Gap(theme.SpaceTight)).Children(p.build)
		})
		if module {
			return
		}
		if probe := s.Browser.documentStageProbe; probe != nil {
			probe("usage", stage)
		}
		c, tokens := ui.Current(), theme.TokensOf()
		size := content.Size()
		// Text and tracks may wrap while hidden. Measure only on width,
		// locale and type changes, independently of the padded stage.
		width := ui.NewMemo(func() float32 { return size.Get().Width })
		flow := ui.NewMemo(func() chartPreviewFlow {
			if w := width.Get(); w > 0 && p.flow != nil {
				return p.flow(c, w, tokens.Get().Typography)
			}
			return chartPreviewFlow{}
		})
		// A new full layout replaces the old measurement in either direction.
		// Short states and temporary readouts do not become the new baseline.
		ui.Watch(size.Get, func(next, _ ui.Size) {
			if next.Height <= 0 || d.empty() || d.Disabled.Get() || !p.complete() {
				return
			}
			h := next.Height - flow.Get().height
			// A resize can wrap the legend during a refresh. Exclude the
			// chart's caption and its row gap from the measured height.
			if d.Mode.Get() != 0 {
				text := d.failure(c.Locale())
				if d.loading() {
					text = i18n.TextFor(c.Locale(), "lineLoading", nil)
				}
				typ := tokens.Get().Typography
				caption := style.Of(style.Font(typ.UIFont), style.FontSize(typ.Caption))
				h -= c.ShapeText(text, caption, next.Width).Height + 10
			}
			d.previewHeight.Set(h)
		})
		stage.Style(style.Dynamic(func() style.Attr {
			top, bottom := theme.SpacePage+theme.SpaceMicro, theme.SpacePage+theme.SpaceMicro
			f := flow.Get()
			if f.wrapped {
				top, bottom = theme.SpaceTight, theme.SpacePage
			} else if c.Size().Get().Width < 600 {
				top = theme.SpacePanel
			}
			return style.Of(style.Padding(top, documentExampleInset, 0, documentExampleInset),
				style.MinHeight(top+bottom+d.previewHeight.Get()+f.height))
		}))
	}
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
				button.Button(lineCopy(lang, fmt.Sprintf("Mode%d", mode)), button.Options{Style: button.Style{
					Size: button.Small, Variant: button.Quiet, Selected: func() bool { return d.Mode.Get() == mode },
				}}).OnClick(func() { d.Mode.Set(mode) })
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
