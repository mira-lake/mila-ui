package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/link"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var metadataIDs = []string{"descriptions-icons", "descriptions-interactive", "select-minimal", "select-minimal-search"}
var metadataCodes = []string{"Descriptions-08", "Descriptions-09", "Select-09", "Select-10"}

const metadataPath = "/collections/northstar/research/field-notes/seasonal-observations/reference-index.md"

type metadataDemo struct {
	Selected, Query                             *ui.Signal[string]
	Changes                                     *ui.Signal[int]
	Narrow, LongText, Disabled, Loading, Failed *ui.Signal[bool]
}

type metadataFamily struct{ Forms, Modules, Previews [4]metadataDemo }

func newMetadataDemo() metadataDemo {
	return metadataDemo{
		Selected: ui.NewSignal("stable"), Query: ui.NewSignal(""), Changes: ui.NewSignal(0),
		Narrow: ui.NewSignal(false), LongText: ui.NewSignal(false), Disabled: ui.NewSignal(false), Loading: ui.NewSignal(false), Failed: ui.NewSignal(false),
	}
}

func newMetadataFamily() metadataFamily {
	var f metadataFamily
	for i := range f.Forms {
		f.Forms[i] = newMetadataDemo()
		f.Modules[i] = newMetadataDemo()
		f.Previews[i] = newMetadataDemo()
	}
	return f
}

func metadataIndex(id string) int              { return stringIndex(metadataIDs, id) }
func metadataText(language, key string) string { return galleryText(language, "metadata"+key) }

func metadataLabelWidth(language string) float32 {
	if strings.HasPrefix(language, "en") {
		return 108
	}
	return 88
}

func metadataContent(d *metadataDemo, language string) (name, note string) {
	name, note = metadataText(language, "Name"), metadataText(language, "ShortNote")
	if d.LongText.Get() {
		name, note = metadataText(language, "LongName"), metadataText(language, "LongNote")
	}
	return name, note
}

func metadataChoice(language, id string) picker.SelectOption {
	t := func(key string) string { return metadataText(language, key) }
	switch id {
	case "stable":
		return picker.SelectOption{ID: id, Label: t("Stable"), Group: t("Published")}
	case "preview":
		return picker.SelectOption{ID: id, Label: t("Preview"), Group: t("Drafts"), Description: t("PreviewDetail")}
	case "archived":
		return picker.SelectOption{ID: id, Label: t("Archived"), Group: t("Drafts"), Disabled: true}
	}
	return picker.SelectOption{}
}

func metadataChoices(language string) []picker.SelectOption {
	return []picker.SelectOption{
		metadataChoice(language, "stable"),
		metadataChoice(language, "preview"),
		metadataChoice(language, "archived"),
	}
}

func metadataSelectOptions(d *metadataDemo, search bool) picker.SelectOptions {
	c := ui.Current()
	o := picker.SelectOptions{
		Label:   func() string { return metadataText(c.Locale(), "Channel") },
		Variant: picker.SelectMinimal, FlushLeading: true, Clearable: true,
		Loading: d.Loading.Get,
		Error: func() string {
			if d.Failed.Get() {
				return metadataText(c.Locale(), "Failure")
			}
			return ""
		},
		OnChange: func() { d.Changes.Update(func(v int) int { return v + 1 }) },
	}
	if search {
		o.Query = d.Query
	}
	return o
}

const descriptionsNarrowWidth = 280

func metadataNarrowLabel(language string, width float32) string {
	return galleryText(language, "metadataNarrow", map[string]any{"width": width})
}

func metadataWidth(index int, narrow bool, language string) float32 {
	if index >= 2 {
		if narrow {
			return 180
		}
		if strings.HasPrefix(language, "en") {
			return 300
		}
		return 220
	}
	if narrow {
		return descriptionsNarrowWidth
	}
	return 520
}

func renderMetadata(index int, d *metadataDemo) {
	c := ui.Current()
	t := func(key string) string { return metadataText(c.Locale(), key) }
	width := func() float32 { return metadataWidth(index, d.Narrow.Get(), c.Locale()) }
	ui.Column().Style(style.Width(style.Fill), style.MaxWidth(width), style.MinWidth(0)).Children(func() {
		if index >= 2 {
			language := ui.Untrack(c.Locale)
			descriptions.Descriptions([]descriptions.DescriptionItem{
				{ID: "channel", Label: func() string { return t("Channel") }, Icon: icons.GitBranch, SingleLine: true, Content: func() {
					picker.Select(d.Selected, func() []picker.SelectOption { return metadataChoices(c.Locale()) }, metadataSelectOptions(d, index == 3)).Disabled(d.Disabled.Get)
				}},
			}, descriptions.Options{Compact: true, LabelWidth: metadataLabelWidth(language)}).Label(func() string { return t("Profile") })
			return
		}
		name := ui.NewMemo(func() string { v, _ := metadataContent(d, c.Locale()); return v })
		note := ui.NewMemo(func() string { _, v := metadataContent(d, c.Locale()); return v })
		items := []descriptions.DescriptionItem{
			{ID: "object", Label: prop.Str(t("Object")), Icon: icons.Box, Value: name.Get, SingleLine: true},
			{ID: "collection", Label: prop.Str(t("Collection")), Icon: icons.BookOpen, Value: prop.Str(t("CollectionName")), SingleLine: true},
			{ID: "edition", Label: prop.Str(t("Edition")), Icon: icons.Tag, Value: prop.Str("2026.11"), SingleLine: true},
			{ID: "path", Label: prop.Str(t("Directory")), Icon: icons.FolderOpen, SingleLine: true, Content: func() {
				descriptions.PathValue(metadataPath, descriptions.PathValueOptions{Compact: true})
			}},
			{ID: "notes", Label: prop.Str(t("Notes")), Icon: icons.FileText, Value: note.Get},
		}
		if index == 1 {
			items = []descriptions.DescriptionItem{
				{ID: "object", Label: prop.Str(t("Object")), Icon: icons.Box, SingleLine: true, Content: func() {
					link.Link("Northstar Archive", "https://example.com/collections/northstar", link.Options{}).Style(style.SingleLine(true), style.FontSize(13))
				}},
				{ID: "availability", Label: prop.Str(t("Availability")), Icon: icons.Shield, SingleLine: true, Content: func() {
					ui.Row().Children(func() {
						tag.Tag(t("Ready"), tag.Options{Tone: func() tag.Tone { return tag.Success }}).Role(ui.RoleStatus).Label(t("Ready"))
					})
				}},
				{ID: "path", Label: prop.Str(t("Directory")), Icon: icons.FolderOpen, SingleLine: true, Content: func() {
					ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6), style.Align(style.Center)).Children(func() {
						descriptions.PathValue(metadataPath, descriptions.PathValueOptions{Compact: true}).Style(style.Grow(1))

						button.CopyButton(t("CopyPath"), metadataPath, button.CopyButtonOptions{Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true}}).Style(
							style.Width(24), style.Height(24), style.NoShrink(true), style.TextColor(style.Palette.TextMuted),
							style.Hover(style.TextColor(style.Palette.Text)), style.Focused(style.TextColor(style.Palette.Text)))
					})
				}},
				{ID: "channel", Label: func() string { return t("Channel") }, Icon: icons.GitBranch, SingleLine: true, Content: func() {
					o := metadataSelectOptions(d, false)
					o.Clearable = false
					picker.Select(d.Selected, metadataChoices(c.Locale()), o)
				}},
				{ID: "notes", Label: prop.Str(t("Notes")), Icon: icons.FileText, Value: note.Get},
			}
		}
		descriptions.Descriptions(items, descriptions.Options{Label: prop.Str(t("Profile")), Compact: true, LabelWidth: metadataLabelWidth(c.Locale())})
	})
}

func (s *State) metadataSections(index int) documentDetail {
	d := &s.Metadata.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Metadata.Modules[index]
	}
	detail := documentDetail{
		Stages: []documentStage{{
			ID:      "usage",
			Title:   metadataText(s.locale, "Usage"),
			Preview: func(_ float32) { renderMetadata(index, d) },
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
					checkbox.Checkbox(d.Narrow, checkbox.Options{Label: func() string {
						language := c.Locale()
						return metadataNarrowLabel(language, metadataWidth(index, true, language))
					}})
					if index < 2 {
						checkbox.Checkbox(d.LongText, checkbox.Options{Label: func() string { return metadataText(c.Locale(), "LongText") }})
					}
					if index >= 2 {
						checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return galleryText(c.Locale(), "selectDisabled") }})
						checkbox.Checkbox(d.Loading, checkbox.Options{Label: func() string { return galleryText(c.Locale(), "selectLoading") }})
						checkbox.Checkbox(d.Failed, checkbox.Options{Label: func() string { return galleryText(c.Locale(), "selectFailed") }})
					}
				})
				if index > 0 {
					tokens := theme.TokensOf()
					ui.Show(func() bool { return d.Changes.Get() > 0 }, func() {
						s.renderStageControls("", "", nil, func() {
							ui.Text(func() string {
								if index == 1 {
									if choice := metadataChoice(c.Locale(), d.Selected.Get()); choice.ID != "" {
										return choice.Label
									}
								}
								return metadataText(c.Locale(), "Changed")
							}).Role(ui.RoleStatus).Style(paintutil.CaptionSize(tokens), style.TextColor(style.Palette.TextMuted))
						})
					})
				}
			},
		}},
		Code: compiledExample(metadataCodes[index]),
	}
	if index == 0 && !s.Browser.ModuleStageOnly {
		// Keep both comparison controls above the variable-height notes.
		stage := &detail.Stages[0]
		controls := stage.Settings
		stage.Settings = nil
		stage.Preview = func(_ float32) {
			ui.Column().Style(
				style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(metadataWidth(index, false, s.locale)),
				style.Align(style.Center), style.Gap(theme.SpaceGroup),
			).Children(func() {
				controls()
				renderMetadata(index, d)
			})
		}
	}
	return detail
}

func metadataCatalogEntry(index int) CatalogEntry {
	module, topic, category := "描述列表", "descriptions", "数据展示"
	if index >= 2 {
		module, topic, category = "选择器", "picker", "输入与选择"
	}
	return CatalogEntry{Index: 540 + index, ID: metadataIDs[index], Name: metadataText("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: metadataText("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: metadataText("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "基础控件", NavigationModule: module, Category: category, Topic: topic, Guide: topic, sourceFile: "metadata.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.metadataSections(index) },
	}
}
