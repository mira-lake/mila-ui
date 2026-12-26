package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var dividerIDs = []string{"divider-single", "divider-double", "divider-filled", "divider-content", "divider-notice", "divider-inset-action"}

type dividerDemo struct {
	Align    *ui.Signal[string]
	Expanded *ui.Signal[bool]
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

func (d *dividerDemo) alignment() *ui.Memo[int] {
	return ui.NewMemo(func() int { return int(dividerAlign(d.Align.Get())) })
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
	tokens := theme.TokensOf()
	body := paintutil.BodySize(tokens)
	ui.Column().Style(style.Width(style.Fill), style.MaxWidth(640), style.MinWidth(0), style.Gap(16)).Children(func() {
		activity := func(text string) ui.Element {
			return ui.Text(liveText(dividerCopy, text)).Style(body, style.TextColor(style.Palette.Text), style.LineHeight(1.6))
		}
		if index >= 4 {
			activity("EventBefore")
			open := ui.NewSignal(false)
			ui.DynamicOn(d.alignment().Get, func(raw int) {
				divider.Divider(dividerEventOptions(d, index == 5, divider.Alignment(raw), open))
			})
			if index == 4 {
				summary := ui.Text(liveText(dividerCopy, "Summary")).Style(body, style.TextColor(style.Palette.TextMuted), style.LineHeight(1.7))
				if preview {
					summary.Hidden(inverted(d.Expanded))
				} else {
					// Keep the wrapped summary's space below the transcript when
					// collapsed so the alignment controls stay in place.
					summary.Style(style.When(inverted(d.Expanded), style.Invisible(true), style.Order(1)))
				}
			}
			if !preview {
				activity("EventAfter")
			}
			return
		}
		align := d.alignment()
		if index == 3 {
			if preview {
				ui.Show(d.Expanded, func() { activity("Earlier") })
			} else {
				// Measure the wrapped activity even while it is absent from
				// search, hit testing and the accessibility tree.
				slot := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
				slot.Children(func() {
					row := activity("Earlier").Hidden(inverted(d.Expanded))
					slot.Measure(row.MeasureWithin)
				})
			}
			ui.DynamicOn(align.Get, func(raw int) {
				divider.Divider(divider.Options{Align: divider.Alignment(raw), Content: func() {
					show, hide := liveText(dividerCopy, "ShowEarlier"), liveText(dividerCopy, "HideEarlier")
					label := func() string {
						if d.Expanded.Get() {
							return hide()
						}
						return show()
					}
					o := button.Options{
						Icon: func() *ui.SVG {
							if d.Expanded.Get() {
								return icons.ChevronDown()
							}
							return icons.ChevronUp()
						},
						Style: button.Style{Size: button.Small, Variant: button.Quiet},
					}
					trigger := button.Button(label, o).Expanded(d.Expanded).OnClick(d.toggle)
					if !preview {
						trigger.Style(buttonLabelMinWidth(show, hide, o))
					}
				}})
			})
			activity("Latest")
			if !preview {
				ui.DynamicOn(align.Get, func(raw int) {
					divider.Divider(divider.Options{Align: divider.Alignment(raw), Content: func() {
						tag.Tag(liveText(dividerCopy, "Unread"), tag.Options{
							Tone: func() tag.Tone { return tag.Brand },
							Size: tag.Micro,
							Pill: true,
							Dot:  true,
						})
					}})
				})
				activity("Review")
			}
			return
		}
		activity("Previous")
		ui.DynamicOn(align.Get, func(raw int) {
			divider.Divider(divider.Options{Variant: dividerVariant(index), Align: divider.Alignment(raw), Text: liveText(dividerCopy, "Today")})
		})
		activity("Latest")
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
				segmented.Segmented(d.Align, func() []segmented.SegmentOption {
					locale := c.Locale()
					return []segmented.SegmentOption{
						{ID: "start", Label: dividerCopy(locale, "Start")},
						{ID: "center", Label: dividerCopy(locale, "Center")},
						{ID: "end", Label: dividerCopy(locale, "End")},
					}
				}, segmented.Options{Label: func() string { return dividerCopy(c.Locale(), "Alignment") }, Size: button.Small}).Style(style.AlignSelf(style.Start))
			},
		}},
		Code: compiledExample(fmt.Sprintf("Divider-%02d", index+1)),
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
	}
}

func dividerIndex(id string) int { return stringIndex(dividerIDs, id) }
