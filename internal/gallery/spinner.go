package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type spinnerDemo struct{ hideTrack, reduced bool }

func renderSpinnerSizes(c *ui.Context, d *spinnerDemo) {
	ui.Row(c).Wrap().Gap(28).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		for _, size := range []spinner.Size{spinner.XSmall, spinner.Small, spinner.Medium, spinner.Large, spinner.XLarge} {
			c.Key(size)
			ui.Column(c).Width(52).AlignItems(ui.Center).Gap(16).Children(func() {
				ui.Box(c).Size(float32(spinner.XLarge), float32(spinner.XLarge)).Center().Children(func() {
					spinner.Spinner(c, spinner.Options{Size: size, Color: c.Theme().Text, HideTrack: d.hideTrack, ReduceMotion: d.reduced})
				})
				ui.Text(c, fmt.Sprintf("%d", size)).FontSize(theme.TokensOf(c).Typography.Caption).FontFeatures("tnum").TextColor(c.Theme().TextMuted)
			})
		}
	})
}

func (s *State) spinnerSections() documentDetail {
	d := &s.Spinner
	code := fmt.Sprintf("spinner.Spinner(c, spinner.Options{\n    Size: spinner.Small, Color: c.Theme().Text,\n    HideTrack: %t, ReduceMotion: %t,\n})", d.hideTrack, d.reduced)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "sizes",
			Title: galleryText(s.locale, "spinnerExample"),
			Preview: func(c *ui.Context, _ float32) {
				ui.Column(c).AlignItems(ui.Center).Padding(20).Gap(32).Children(func() {
					renderSpinnerSizes(c, d)
					ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
						spinner.Spinner(c, spinner.Options{Size: spinner.Small, Color: c.Theme().Text, HideTrack: d.hideTrack, ReduceMotion: d.reduced}).AccessHidden(true)
						ui.Text(c, galleryText(c.Locale(), "spinnerSaving")).FontSize(theme.TokensOf(c).Typography.Body)
					})
				})
			},
			Settings: func(c *ui.Context) {
				ui.Row(c).Wrap().Gap(16).Children(func() {
					checkbox.Checkbox(c, &d.hideTrack, checkbox.Options{Label: galleryText(c.Locale(), "spinnerHideTrack")})
					checkbox.Checkbox(c, &d.reduced, checkbox.Options{Label: galleryText(c.Locale(), "spinnerReduced")})
				})
			},
		}},
		Code: code,
	}
}

func spinnerCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 731, ID: "spinner-arc", Name: galleryText("zh-Hans", "catalog_spinner_arc_name"), ShortName: galleryText("zh-Hans", "catalog_spinner_arc_name"), Purpose: galleryText("zh-Hans", "catalog_spinner_arc_purpose"),
		NavigationGroup: "基础控件", NavigationModule: "加载圈", Topic: "spinner", Guide: "spinner", sourceFile: "spinner.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.spinnerSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.spinnerSections(), d.ContentWidth)
		},
	}
}
