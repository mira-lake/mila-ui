package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var dividerIDs = []string{"divider-single", "divider-double", "divider-filled", "divider-content", "divider-notice", "divider-inset-action"}

type dividerDemo struct {
	Align    *ui.Signal[string]
	Expanded *ui.Signal[bool]
	code     exampleCodeCache
}

type dividerCodeKey struct {
	Index         int
	Align, Locale string
}

type dividerFamily struct{ Forms, Modules, Previews [6]dividerDemo }

func (f *dividerFamily) demo(index int, preview, module bool) *dividerDemo {
	d := &f.Forms[index]
	if preview {
		d = &f.Previews[index]
	} else if module {
		d = &f.Modules[index]
	}
	d.init(index)
	return d
}

func (d *dividerDemo) init(index int) {
	if d.Align != nil {
		return
	}
	align := "center"
	if index == 5 {
		align = "start"
	}
	d.Align = ui.NewSignal(align)
	d.Expanded = ui.NewSignal(false)
}

func (d *dividerDemo) toggle() { d.Expanded.Set(!d.Expanded.Peek()) }

func (d *dividerDemo) alignment() ui.Reader[divider.Alignment] {
	return readers.Memo(func() divider.Alignment { return dividerAlign(d.Align.Get()) })
}

func dividerCopy(locale, key string) string { return galleryText(locale, "divider"+key) }

func dividerAlign(value string) divider.Alignment {
	switch value {
	case "start":
		return divider.Start
	case "end":
		return divider.End
	default:
		return divider.Center
	}
}

func dividerVariant(index int) divider.Variant {
	if index == 1 {
		return divider.Double
	}
	if index == 2 {
		return divider.Filled
	}
	return divider.Single
}

func renderDivider(index int, d *dividerDemo, preview bool) {
	locale := ui.Current().Locale()
	tokens := theme.TokensOf()
	body := paintutil.BodySize(tokens)
	ui.Column().Style(style.Width(style.Fill), style.MaxWidth(640), style.MinWidth(0), style.Gap(16)).Children(func() {
		activity := func(text string) {
			ui.Text(dividerCopy(locale, text)).Style(body, style.TextColor(style.Palette.Text), style.LineHeight(1.6))
		}
		if index >= 4 {
			activity("EventBefore")
			open := ui.NewSignal(false)
			ui.DynamicOn(d.alignment().Get, func(a divider.Alignment) {
				divider.Divider(dividerEventOptions(d, index == 5, a, open))
			})
			if index == 4 {
				ui.Show(d.Expanded, func() {
					ui.Text(dividerCopy(locale, "Summary")).Style(body, style.TextColor(style.Palette.TextMuted), style.LineHeight(1.7))
				})
			}
			if !preview {
				activity("EventAfter")
			}
			return
		}
		align := d.alignment()
		if index == 3 {
			ui.Show(d.Expanded, func() { activity("Earlier") })
			ui.DynamicOn(align.Get, func(a divider.Alignment) {
				divider.Divider(divider.Options{Align: a, Content: func() {
					label := func() string {
						if d.Expanded.Get() {
							return dividerCopy(locale, "HideEarlier")
						}
						return dividerCopy(locale, "ShowEarlier")
					}
					button.Button(label, button.Options{
						Icon: func() *ui.SVG {
							if d.Expanded.Get() {
								return icons.ChevronDown()
							}
							return icons.ChevronUp()
						},
						Style: button.Style{Size: button.Small, Variant: button.Quiet},
					}).Expanded(d.Expanded).OnClick(d.toggle)
				}})
			})
			activity("Latest")
			if !preview {
				ui.DynamicOn(align.Get, func(a divider.Alignment) {
					divider.Divider(divider.Options{Align: a, Content: func() {
						tag.Tag(dividerCopy(locale, "Unread"), tag.Options{Tone: func() tag.Tone { return tag.TagNeutral }, Borderless: true})
					}})
				})
				activity("Review")
			}
			return
		}
		activity("Previous")
		ui.DynamicOn(align.Get, func(a divider.Alignment) {
			divider.Divider(divider.Options{Variant: dividerVariant(index), Align: a, Text: prop.Str(dividerCopy(locale, "Today"))})
		})
		activity("Latest")
	})
}

func dividerUsage(index int, d *dividerDemo, locale string) string {
	d.init(index)
	cacheKey := dividerCodeKey{index, d.Align.Get(), locale}
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	return d.code.build(cacheKey, func() string {
		align := map[divider.Alignment]string{divider.Start: "Start", divider.Center: "Center", divider.End: "End"}[dividerAlign(d.Align.Get())]
		if index >= 4 {
			return dividerEventUsage(index, locale, align)
		}
		if index == 3 {
			return fmt.Sprintf(`// Keep model.Expanded as a *ui.Signal[bool] for this window.
ui.Show(model.Expanded, func() { ui.Text(%q) })
divider.Divider(divider.Options{
    Align: divider.%s,
    Content: func() {
        label := func() string {
            if !model.Expanded.Get() { return %q }
            return %q
        }
        button.Button(label, button.Options{
            Icon: func() *ui.SVG {
                if model.Expanded.Get() { return icons.ChevronDown() }
                return icons.ChevronUp()
            },
            Style: button.Style{Size: button.Small, Variant: button.Quiet},
        }).Expanded(model.Expanded).OnClick(func() { model.Expanded.Set(!model.Expanded.Peek()) })
    },
})

divider.Divider(divider.Options{
    Align: divider.%s,
    Content: func() {
        tag.Tag(%q, tag.Options{Tone: func() tag.Tone { return tag.TagNeutral }, Borderless: true})
    },
})`, dividerCopy(locale, "Earlier"), align, dividerCopy(locale, "ShowEarlier"), dividerCopy(locale, "HideEarlier"), align, dividerCopy(locale, "Unread"))
		}
		variant := []string{"Single", "Double", "Filled"}[index]
		return fmt.Sprintf(`divider.Divider(divider.Options{
    Variant: divider.%s,
    Align: divider.%s,
    Text: prop.Str(%q),
})`, variant, align, dividerCopy(locale, "Today"))
	})
}

func (s *State) dividerSections(index int) documentDetail {
	d := s.Dividers.demo(index, false, s.Browser.ModuleStageOnly)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: dividerCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				renderDivider(index, d, false)
			},
			Settings: func() {
				c := ui.Current()
				segmented.Segmented(d.Align, []segmented.SegmentOption{
					{ID: "start", Label: dividerCopy(c.Locale(), "Start")},
					{ID: "center", Label: dividerCopy(c.Locale(), "Center")},
					{ID: "end", Label: dividerCopy(c.Locale(), "End")},
				}, segmented.Options{Label: func() string { return dividerCopy(c.Locale(), "Alignment") }, Size: button.Small}).Style(style.AlignSelf(style.Start))
			},
		}},
		BuildCode: func() string { return dividerUsage(index, d, s.locale) },
	}
}

func dividerCatalogEntry(index int) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(dividerIDs[index], "-", "_")
	return CatalogEntry{
		Index: 722 + index, ID: dividerIDs[index],
		Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"),
		Purpose:         galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup: "基础控件", NavigationModule: "分隔线", Category: "布局与容器",
		Topic: "divider", Guide: "divider",
		sourceFile: "divider.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.dividerSections(index) },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.dividerSections(index), d.ContentWidth)
		},
	}
}

func dividerIndex(id string) int { return slices.Index(dividerIDs, id) }
