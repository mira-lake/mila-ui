package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type spinnerDemo struct {
	hideTrack, reduced *ui.Signal[bool]
	module             *spinnerDemo
}

func (d *spinnerDemo) init() {
	if d.hideTrack == nil {
		d.hideTrack, d.reduced = ui.NewSignal(false), ui.NewSignal(false)
	}
}

func (d *spinnerDemo) source() string {
	body := fmt.Sprintf("spinner.Spinner(spinner.Options{\n    Size: spinner.Small, Color: func() style.Color { return style.Palette.Text },\n    HideTrack: %t,\n})", d.hideTrack.Get())
	if d.reduced.Get() {
		return fmt.Sprintf("theme.WithReducedMotion(ui.NewSignal(true), func() {\n    spinner.Spinner(spinner.Options{\n        Size: spinner.Small, Color: func() style.Color { return style.Palette.Text },\n        HideTrack: %t,\n    })\n})", d.hideTrack.Get())
	}
	return body
}

func renderSpinnerSizes(d *spinnerDemo) {
	d.init()
	galleryWithReduced(d.reduced, func() {
		ui.Row().Style(style.Wrap(true), style.Gap(28), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			for _, size := range []spinner.Size{spinner.XSmall, spinner.Small, spinner.Medium, spinner.Large, spinner.XLarge} {
				ui.Column().Key(size).Style(style.Width(52), style.Align(style.Center), style.Gap(16)).Children(func() {
					ui.Box().Style(style.Width(float32(spinner.XLarge)), style.Height(float32(spinner.XLarge)), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
						ui.DynamicOn(d.hideTrack.Get, func(hide bool) {
							spinner.Spinner(spinner.Options{Size: size, Color: func() style.Color { return style.Palette.Text }, HideTrack: hide})
						})
					})

					ui.Textf("%d", size).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.FontSize(tok.Typography.Caption), style.FontFeatures("tnum"), style.TextColor(style.Palette.TextMuted))
					}))
				})
			}
		})
	})
}

func (s *State) spinnerSections() documentDetail {
	d := &s.Spinner
	if s.Browser.ModuleStageOnly {
		if d.module == nil {
			d.module = &spinnerDemo{}
		}
		d = d.module
	}
	d.init()
	return documentDetail{
		Stages: []documentStage{{
			ID:    "sizes",
			Title: galleryText(s.locale, "spinnerExample"),
			Preview: func(_ float32) {
				locale := ui.Current().Locale()
				ui.Column().Style(style.Align(style.Center), style.Padding(20), style.Gap(32)).Children(func() {
					renderSpinnerSizes(d)
					ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
						galleryWithReduced(d.reduced, func() {
							ui.DynamicOn(d.hideTrack.Get, func(hide bool) {
								spinner.Spinner(spinner.Options{Size: spinner.Small, Color: func() style.Color { return style.Palette.Text }, HideTrack: hide}).AccessHidden(true)
							})
						})

						ui.Text(galleryText(locale, "spinnerSaving")).Style(paintutil.BodySize(theme.TokensOf()))
					})
				})
			},
			Settings: func() {
				locale := ui.Current().Locale()
				ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
					checkbox.Checkbox(d.hideTrack, checkbox.Options{Label: prop.Str(galleryText(locale, "spinnerHideTrack"))})
					checkbox.Checkbox(d.reduced, checkbox.Options{Label: prop.Str(galleryText(locale, "spinnerReduced"))})
				})
			},
		}},
		BuildCode: d.source,
	}
}

func spinnerCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 731, ID: "spinner-arc", Name: galleryText("zh-Hans", "catalog_spinner_arc_name"), ShortName: galleryText("zh-Hans", "catalog_spinner_arc_name"), Purpose: galleryText("zh-Hans", "catalog_spinner_arc_purpose"),
		NavigationGroup: "基础控件", NavigationModule: "加载圈", Topic: "spinner", Guide: "spinner", sourceFile: "spinner.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.spinnerSections() },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.spinnerSections(), d.ContentWidth)
		},
	}
}
