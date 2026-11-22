package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type spinnerDemo struct{ hideTrack, reduced, dotMatrixPlaying bool }

func renderSpinnerSizes(c *ui.Context, d *spinnerDemo, variant spinner.Variant, reduced bool) {
	ui.Row(c).Wrap().Gap(28).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		for _, size := range []spinner.Size{spinner.XSmall, spinner.Small, spinner.Medium, spinner.Large, spinner.XLarge} {
			c.Key(size)
			ui.Column(c).Width(52).AlignItems(ui.Center).Gap(16).Children(func() {
				spinner.Spinner(c, spinner.Options{Size: size, Variant: variant, Color: c.Theme().Text, HideTrack: d.hideTrack, ReduceMotion: reduced})
				ui.Text(c, fmt.Sprintf("%d", size)).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(c.Theme().TextMuted)
			})
		}
	})
}

func (s *State) spinnerSections() []documentSection {
	d := &s.Spinner
	return []documentSection{
		{ID: "sizes", Title: galleryText(s.locale, "spinnerExample"), Body: func(c *ui.Context, width float32) {
			code := fmt.Sprintf("spinner.Spinner(c, spinner.Options{\n    Size: spinner.Small, Color: c.Theme().Text,\n    HideTrack: %t, ReduceMotion: %t,\n})", d.hideTrack, d.reduced)
			s.documentExample(c, documentExampleOptions{ID: "spinner-sizes", Label: galleryText(c.Locale(), "spinnerExample"), Code: code, Preview: func() {
				ui.Column(c).AlignItems(ui.Center).Padding(20).Gap(32).Children(func() {
					renderSpinnerSizes(c, d, spinner.Arc, d.reduced)
					ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
						spinner.Spinner(c, spinner.Options{Size: spinner.Small, Color: c.Theme().Text, HideTrack: d.hideTrack, ReduceMotion: d.reduced}).AccessHidden(true)
						ui.Text(c, galleryText(c.Locale(), "spinnerSaving")).FontSize(theme.FontBody)
					})
				})
			}, Settings: func() {
				ui.Row(c).Wrap().Gap(16).Children(func() {
					checkbox.Checkbox(c, &d.hideTrack, checkbox.Options{Label: galleryText(c.Locale(), "spinnerHideTrack")})
					checkbox.Checkbox(c, &d.reduced, checkbox.Options{Label: galleryText(c.Locale(), "spinnerReduced")})
				})
			}})
		}},
		{ID: "dot-matrix", Title: galleryText(s.locale, "spinnerDotMatrix"), Body: func(c *ui.Context, width float32) {
			// Retained opt-in variant stays static at rest (zero scheduled frames)
			// until the reader explicitly enables preview motion.
			dotReduced := !d.dotMatrixPlaying || d.reduced
			code := fmt.Sprintf("spinner.Spinner(c, spinner.Options{\n    Size: spinner.Small, Variant: spinner.DotMatrix,\n    Color: c.Theme().Text, ReduceMotion: %t,\n})", dotReduced)
			s.documentExample(c, documentExampleOptions{ID: "spinner-dot-matrix", Label: galleryText(c.Locale(), "spinnerDotMatrix"), Code: code, Preview: func() {
				ui.Column(c).AlignItems(ui.Center).Padding(20).Gap(28).Children(func() {
					renderSpinnerSizes(c, d, spinner.DotMatrix, dotReduced)
					ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
						spinner.Spinner(c, spinner.Options{Size: spinner.Small, Variant: spinner.DotMatrix, Color: c.Theme().Text, ReduceMotion: dotReduced}).AccessHidden(true)
						ui.Text(c, galleryText(c.Locale(), "spinnerSaving")).FontSize(theme.FontBody)
					})
					ui.Text(c, galleryText(c.Locale(), "spinnerDotMatrixStatic")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				})
			}, Settings: func() {
				ui.Row(c).Wrap().Gap(16).Children(func() {
					checkbox.Checkbox(c, &d.dotMatrixPlaying, checkbox.Options{Label: galleryText(c.Locale(), "spinnerDotMatrixPlay")})
				})
			}})
		}},
	}
}

func spinnerCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 731, ID: "spinner-arc", Name: galleryText("zh-Hans", "catalog_spinner_arc_name"), ShortName: galleryText("zh-Hans", "catalog_spinner_arc_name"), Purpose: galleryText("zh-Hans", "catalog_spinner_arc_purpose"),
		NavigationGroup: "基础控件", NavigationModule: "加载圈", Doc: "docs/components/spinner.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.spinnerSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.spinnerSections() {
				section.Body(c, d.ContentWidth)
			}
		},
	}
}
