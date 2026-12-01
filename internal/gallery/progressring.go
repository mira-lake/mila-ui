package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type progressRingDemo struct {
	total, completed int
	inProgress       bool
	reduced          bool
	initialized      bool
}

func (d *progressRingDemo) init() {
	if !d.initialized {
		d.total, d.completed, d.inProgress, d.initialized = 5, 3, true, true
	}
}

func renderProgressRingShowcase(c *ui.Context, d *progressRingDemo) {
	d.init()
	active := 0
	if d.inProgress && d.completed < d.total {
		active = 1
	}
	ui.Column(c).AlignItems(ui.Center).Padding(20).Gap(28).Children(func() {
		ui.Row(c).Wrap().Gap(28).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			for _, size := range []float32{progressring.Small, progressring.Medium, progressring.Large, progressring.XLarge} {
				c.Key(size)
				center := ""
				if size >= 22 {
					center = fmt.Sprint(d.completed)
				}
				ui.Column(c).Width(56).AlignItems(ui.Center).Gap(12).Children(func() {
					progressring.Ring(c, progressring.Options{
						Total:        d.total,
						Completed:    d.completed,
						InProgress:   active,
						Size:         size,
						Center:       center,
						ReduceMotion: d.reduced,
					})
					ui.Text(c, fmt.Sprintf("%d", int(size))).FontSize(theme.TokensOf(c).Typography.Caption).FontFeatures("tnum").TextColor(c.Theme().TextMuted)
				})
			}
		})
		ui.Row(c).Wrap().Gap(24).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			for _, count := range []int{3, 5, 8, 12} {
				c.Key(count)
				done := min(d.completed, count)
				run := 0
				if d.inProgress && done < count {
					run = 1
				}
				ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
					progressring.Ring(c, progressring.Options{
						Total:        count,
						Completed:    done,
						InProgress:   run,
						Size:         progressring.Large,
						Center:       fmt.Sprint(done),
						ReduceMotion: d.reduced,
					}).AccessHidden(true)
					ui.Text(c, fmt.Sprintf("%d / %d", done, count)).FontSize(theme.TokensOf(c).Typography.Caption).FontFeatures("tnum").TextColor(c.Theme().TextMuted)
				})
			}
		})
	})
}

func (s *State) progressRingSections() []documentSection {
	d := &s.ProgressRing
	d.init()
	return []documentSection{{ID: "segments", Title: galleryText(s.locale, "progressRingExample"), Body: func(c *ui.Context, width float32) {
		active := 0
		if d.inProgress && d.completed < d.total {
			active = 1
		}
		code := fmt.Sprintf("progressring.Ring(c, progressring.Options{\n    Total: %d, Completed: %d, InProgress: %d,\n    Size: progressring.Large, Center: %q,\n    ReduceMotion: %t,\n})", d.total, d.completed, active, fmt.Sprint(d.completed), d.reduced)
		s.documentExample(c, documentExampleOptions{
			ID:      "progress-ring",
			Label:   galleryText(c.Locale(), "progressRingExample"),
			Code:    code,
			Preview: func() { renderProgressRingShowcase(c, d) },
			Settings: func() {
				ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
					button.Button(c, galleryText(c.Locale(), "progressRingAdvance"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).OnClick(func() {
						d.completed = (d.completed + 1) % (d.total + 1)
					})
					button.Button(c, galleryText(c.Locale(), "progressRingCycleTotal"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).OnClick(func() {
						switch d.total {
						case 5:
							d.total, d.completed = 8, 5
						case 8:
							d.total, d.completed = 12, 7
						default:
							d.total, d.completed = 5, 3
						}
					})
					checkbox.Checkbox(c, &d.inProgress, checkbox.Options{Label: galleryText(c.Locale(), "progressRingActive")})
					checkbox.Checkbox(c, &d.reduced, checkbox.Options{Label: galleryText(c.Locale(), "progressRingReduced")})
				})
			},
		})
	}}}
}

func progressRingCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index: 738, ID: "progress-ring",
		Name:             galleryText("zh-Hans", "catalog_progress_ring_name"),
		ShortName:        galleryText("zh-Hans", "catalog_progress_ring_name"),
		Purpose:          galleryText("zh-Hans", "catalog_progress_ring_purpose"),
		NavigationGroup:  "基础控件",
		NavigationModule: "进度环",
		Topic:            "progress-ring",
		sourceFile:       "progressring.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.progressRingSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.progressRingSections() {
				section.Body(c, d.ContentWidth)
			}
		},
	}
}
