package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/link"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var metadataIDs = []string{"descriptions-icons", "descriptions-interactive", "select-minimal", "select-minimal-search"}

const (
	metadataPath = "/collections/northstar/research/field-notes/seasonal-observations/reference-index.md"
	// selectMinimalLeadingInset offsets picker.SelectMinimal's 8-DIP leading
	// trigger padding so minimal dropdown values align flush with plain text
	// values in Descriptions rows.
	selectMinimalLeadingInset float32 = -8
)

type metadataCodeKey struct {
	index                                       int
	language                                    string
	narrow, longText, disabled, loading, failed bool
}

type metadataDemo struct {
	Selected, Query                             string
	Changes                                     int
	Narrow, LongText, Disabled, Loading, Failed bool
	code                                        exampleCodeCache[metadataCodeKey]
}

type metadataFamily struct{ Forms, Previews [4]metadataDemo }

func newMetadataFamily() metadataFamily {
	var f metadataFamily
	for i := range f.Forms {
		f.Forms[i].Selected = "stable"
		f.Previews[i].Selected = "stable"
	}
	return f
}

func metadataIndex(id string) int              { return slices.Index(metadataIDs, id) }
func metadataText(language, key string) string { return galleryText(language, "metadata"+key) }

func metadataLabelWidth(language string) float32 {
	if strings.HasPrefix(language, "en") {
		return 108
	}
	return 88
}

func metadataContent(d *metadataDemo, language string) (name, note string) {
	name, note = metadataText(language, "Name"), metadataText(language, "ShortNote")
	if d.LongText {
		name, note = metadataText(language, "LongName"), metadataText(language, "LongNote")
	}
	return name, note
}

func metadataChoices(language string) []picker.SelectOption {
	t := func(key string) string { return metadataText(language, key) }
	return []picker.SelectOption{
		{ID: "stable", Label: t("Stable"), Group: t("Published")},
		{ID: "preview", Label: t("Preview"), Group: t("Drafts"), Description: t("PreviewDetail")},
		{ID: "archived", Label: t("Archived"), Group: t("Drafts"), Disabled: true},
	}
}

func metadataSelectOptions(d *metadataDemo, search bool, language string) picker.SelectOptions {
	o := picker.SelectOptions{Label: metadataText(language, "Channel"), Variant: picker.SelectMinimal, Clearable: true, Disabled: d.Disabled, Loading: d.Loading, OnChange: func() { d.Changes++ }}
	if search {
		o.Query = &d.Query
	}
	if d.Failed {
		o.Error = metadataText(language, "Failure")
	}
	return o
}

func renderMetadata(c *ui.Context, index int, d *metadataDemo) {
	t := func(key string) string { return metadataText(c.Locale(), key) }
	width := float32(520)
	if index >= 2 {
		width = 220
	}
	if d.Narrow {
		width = 280
		if index >= 2 {
			width = 180
		}
	}
	ui.Column(c).FillWidth().MaxWidth(width).MinWidth(0).Children(func() {
		if index >= 2 {
			descriptions.Descriptions(c, descriptions.Options{Label: t("Profile"), Compact: true, LabelWidth: metadataLabelWidth(c.Locale()), Items: []descriptions.DescriptionItem{
				{ID: "channel", Label: t("Channel"), Icon: icons.GitBranch(), SingleLine: true, Content: func() {
					picker.Select(c, &d.Selected, metadataChoices(c.Locale()), metadataSelectOptions(d, index == 3, c.Locale())).MarginStart(selectMinimalLeadingInset)
				}},
			}})
			return
		}
		name, note := metadataContent(d, c.Locale())
		items := []descriptions.DescriptionItem{
			{ID: "object", Label: t("Object"), Icon: icons.Box(), Value: name, SingleLine: true},
			{ID: "collection", Label: t("Collection"), Icon: icons.BookOpen(), Value: t("CollectionName"), SingleLine: true},
			{ID: "edition", Label: t("Edition"), Icon: icons.Tag(), Value: "2026.11", SingleLine: true},
			{ID: "path", Label: t("Directory"), Icon: icons.FolderOpen(), SingleLine: true, Content: func() {
				descriptions.PathValue(c, metadataPath, descriptions.PathValueOptions{Compact: true})
			}},
			{ID: "notes", Label: t("Notes"), Icon: icons.FileText(), Value: note},
		}
		if index == 1 {
			items = []descriptions.DescriptionItem{
				{ID: "object", Label: t("Object"), Icon: icons.Box(), SingleLine: true, Content: func() {
					link.Link(c, "Northstar Archive", "https://example.com/collections/northstar", link.Options{}).SingleLine().FontSize(13)
				}},
				{ID: "availability", Label: t("Availability"), Icon: icons.Shield(), SingleLine: true, Content: func() {
					ui.Row(c).Children(func() {
						tag.Tag(c, t("Ready"), tag.Options{Tone: tag.TagSuccess}).Role(ui.RoleStatus).Label(t("Ready"))
					})
				}},
				{ID: "path", Label: t("Directory"), Icon: icons.FolderOpen(), SingleLine: true, Content: func() {
					ui.Row(c).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
						descriptions.PathValue(c, metadataPath, descriptions.PathValueOptions{Compact: true}).Grow(1)
						c.Key("copy-path")
						copy := button.CopyButton(c, t("CopyPath"), metadataPath, button.CopyButtonOptions{Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: true}}).Size(24, 24).Shrink(0)
						if !copy.Hovered() && !copy.Focused() {
							copy.TextColor(c.Theme().TextMuted)
						}
					})
				}},
				{ID: "channel", Label: t("Channel"), Icon: icons.GitBranch(), SingleLine: true, Content: func() {
					o := metadataSelectOptions(d, false, c.Locale())
					o.Clearable = false
					picker.Select(c, &d.Selected, metadataChoices(c.Locale()), o).MarginStart(selectMinimalLeadingInset)
				}},
				{ID: "notes", Label: t("Notes"), Icon: icons.FileText(), Value: note},
			}
		}
		descriptions.Descriptions(c, descriptions.Options{Label: t("Profile"), Compact: true, LabelWidth: metadataLabelWidth(c.Locale()), Items: items})
	})
}

func (s *State) metadataSections(index int) []documentSection {
	d := &s.Metadata.Forms[index]
	return []documentSection{{ID: "usage", Title: metadataText(s.locale, "Usage"), Body: func(c *ui.Context, _ float32) {
		var feedback func()
		if index > 0 && d.Changes > 0 {
			feedback = func() {
				ui.Text(c, metadataText(c.Locale(), "Changed")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
			}
		}
		s.documentExample(c, documentExampleOptions{ID: metadataIDs[index], Label: metadataText(c.Locale(), "Usage"), Code: metadataCode(index, d, c.Locale()), Preview: func() { renderMetadata(c, index, d) }, Settings: func() {
			ui.Row(c).Wrap().Gap(16).Children(func() {
				checkbox.Checkbox(c, &d.Narrow, checkbox.Options{Label: metadataText(c.Locale(), "Narrow")})
				if index < 2 {
					checkbox.Checkbox(c, &d.LongText, checkbox.Options{Label: metadataText(c.Locale(), "LongText")})
				}
				if index >= 2 {
					checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: galleryText(c.Locale(), "selectDisabled")})
					checkbox.Checkbox(c, &d.Loading, checkbox.Options{Label: galleryText(c.Locale(), "selectLoading")})
					checkbox.Checkbox(c, &d.Failed, checkbox.Options{Label: galleryText(c.Locale(), "selectFailed")})
				}
			})
		}, Feedback: feedback})
	}}, {ID: "contract", Title: metadataText(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
		ui.Text(c, metadataText(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
	}}}
}

func metadataCatalogEntry(index int) CatalogEntry {
	module, topic, category := "描述列表", "descriptions", "数据展示"
	if index >= 2 {
		module, topic, category = "选择器", "picker", "输入与选择"
	}
	return CatalogEntry{Index: 540 + index, ID: metadataIDs[index], Name: metadataText("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: metadataText("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: metadataText("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "基础控件", NavigationModule: module, Category: category, Topic: topic, sourceFile: "metadata.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.metadataSections(index) },
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.metadataSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() { ui.Text(c, section.Title).FontWeight(600); section.Body(c, size.ContentWidth) })
			}
		},
	}
}
