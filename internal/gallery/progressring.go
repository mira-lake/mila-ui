package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type progressRingDemo struct {
	total, completed    *ui.Signal[int]
	inProgress, reduced *ui.Signal[bool]
	module              *progressRingDemo
}

func (d *progressRingDemo) init() {
	if d.total == nil {
		d.total, d.completed = ui.NewSignal(5), ui.NewSignal(3)
		d.inProgress, d.reduced = ui.NewSignal(true), ui.NewSignal(false)
	}
}

func (d *progressRingDemo) active(total int) int {
	if d.inProgress.Get() && d.completed.Get() < total {
		return 1
	}
	return 0
}

func (d *progressRingDemo) source() string {
	total, done := d.total.Get(), d.completed.Get()
	call := fmt.Sprintf("progressring.Ring(%d, %d, progressring.Options{\n    InProgress: func() int { return %d },\n    Size: progressring.Large, Center: prop.Str(%q),\n})", total, done, d.active(total), fmt.Sprint(done))
	if d.reduced.Get() {
		return "theme.WithReducedMotion(ui.NewSignal(true), func() {\n    " + call + "\n})"
	}
	return call
}

func renderProgressRingShowcase(d *progressRingDemo) {
	d.init()
	galleryWithReduced(d.reduced.Get, func() {
		ui.Column().Style(style.Align(style.Center), style.Padding(20), style.Gap(28)).Children(func() {
			ui.Row().Style(style.Wrap(true), style.Gap(28), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				for _, size := range []float32{progressring.Small, progressring.Medium, progressring.Large, progressring.XLarge} {
					var center func() string
					if size >= 22 {
						center = func() string { return fmt.Sprint(d.completed.Get()) }
					}
					ui.Column().Style(style.Width(56), style.Align(style.Center), style.Gap(12)).Children(func() {
						ui.Box().Style(style.Width(progressring.XLarge), style.Height(progressring.XLarge), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
							progressring.Ring(d.total.Get, d.completed.Get, progressring.Options{
								InProgress: func() int { return d.active(d.total.Get()) },
								Size:       size,
								Center:     center,
							})
						})

						ui.Textf("%d", int(size)).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
							return style.Of(style.FontSize(tok.Typography.Caption), style.FontFeatures("tnum"), style.TextColor(style.Palette.TextMuted))
						}))
					})
				}
			})
			ui.Row().Style(style.Wrap(true), style.Gap(24), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				for _, count := range []int{3, 5, 8, 12} {
					done := ui.NewMemo(func() int { return min(d.completed.Get(), count) })
					ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
						progressring.Ring(count, done.Get, progressring.Options{
							InProgress: func() int { return d.active(count) },
							Size:       progressring.Large,
							Center:     func() string { return fmt.Sprint(done.Get()) },
						}).AccessHidden(true)

						ui.Textf("%d / %d", done, count).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
							return style.Of(style.FontSize(tok.Typography.Caption), style.FontFeatures("tnum"), style.TextColor(style.Palette.TextMuted))
						}))
					})
				}
			})
		})
	})
}

func (s *State) progressRingSections() documentDetail {
	d := &s.ProgressRing
	if s.Browser.ModuleStageOnly {
		if d.module == nil {
			d.module = &progressRingDemo{}
		}
		d = d.module
	}
	d.init()
	return documentDetail{
		Stages: []documentStage{{
			ID:    "segments",
			Title: galleryText(s.locale, "progressRingExample"),
			Preview: func(_ float32) {
				renderProgressRingShowcase(d)
			},
			Settings: func() {
				locale := ui.Current().Locale()
				ui.Row().Style(style.Wrap(true), style.Gap(12), style.Align(style.Center)).Children(func() {
					button.Button(galleryText(locale, "progressRingAdvance"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).OnClick(func() {
						d.completed.Set((d.completed.Peek() + 1) % (d.total.Peek() + 1))
					})
					button.Button(galleryText(locale, "progressRingCycleTotal"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).OnClick(func() {
						switch d.total.Peek() {
						case 5:
							d.total.Set(8)
							d.completed.Set(5)
						case 8:
							d.total.Set(12)
							d.completed.Set(7)
						default:
							d.total.Set(5)
							d.completed.Set(3)
						}
					})
					checkbox.Checkbox(d.inProgress, checkbox.Options{Label: prop.Str(galleryText(locale, "progressRingActive"))})
					checkbox.Checkbox(d.reduced, checkbox.Options{Label: prop.Str(galleryText(locale, "progressRingReduced"))})
				})
			},
		}},
		BuildCode: d.source,
	}
}

func progressRingCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index: 738, ID: "progress-ring",
		Name:             galleryText("zh-Hans", "catalog_progress_ring_name"),
		ShortName:        galleryText("zh-Hans", "catalog_progress_ring_name"),
		Purpose:          galleryText("zh-Hans", "catalog_progress_ring_purpose"),
		NavigationGroup:  "基础控件",
		NavigationModule: "进度环",
		Topic:            "progress-ring", Guide: "progress-ring",
		sourceFile:  "progressring.go",
		Measure:     MeasureReading,
		LivePreview: true,
		frame:       scrollFrame,
		sections:    func(s *State) documentDetail { return s.progressRingSections() },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.progressRingSections(), d.ContentWidth)
		},
	}
}
