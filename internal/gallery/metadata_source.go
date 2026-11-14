package gallery

import (
	"fmt"
	"strings"
)

func metadataCode(index int, d *metadataDemo, language string) string {
	key := metadataCodeKey{index: index, language: language, narrow: d.Narrow, longText: d.LongText, disabled: d.Disabled, loading: d.Loading, failed: d.Failed}
	return d.code.get(key, func() string {
		width := 520
		if d.Narrow {
			width = 280
		}
		body := buildMetadataCode(index, d, language)
		return fmt.Sprintf("ui.Column(c).FillWidth().MaxWidth(%d).MinWidth(0).Children(func() {\n    %s\n})", width, strings.ReplaceAll(body, "\n", "\n    "))
	})
}

func metadataSelectSource(d *metadataDemo, search, clearable bool, language string) string {
	t := func(key string) string { return metadataText(language, key) }
	query := ""
	if search {
		query = " Query: &model.Query,"
	}
	errorText := ""
	if d.Failed {
		errorText = t("Failure")
	}
	choices := metadataChoices(language)
	return fmt.Sprintf(`// Retain model.Selected and model.Query outside rendering.
c.Key("channel")
choices := []picker.SelectOption{
    {ID: %q, Label: %q, Group: %q},
    {ID: %q, Label: %q, Group: %q, Description: %q},
    {ID: %q, Label: %q, Group: %q, Disabled: true},
}
picker.Select(c, &model.Selected, choices, picker.SelectOptions{
    Label: %q, Variant: picker.SelectMinimal, Clearable: %t,%s
    Disabled: %t, Loading: %t, Error: %q,
    OnChange: host.ChannelChanged,
})`, choices[0].ID, choices[0].Label, choices[0].Group, choices[1].ID, choices[1].Label, choices[1].Group, choices[1].Description, choices[2].ID, choices[2].Label, choices[2].Group, t("Channel"), clearable, query, d.Disabled, d.Loading, errorText)
}

func buildMetadataCode(index int, d *metadataDemo, language string) string {
	t := func(key string) string { return metadataText(language, key) }
	labelWidth := metadataLabelWidth(language)
	if index >= 2 {
		return fmt.Sprintf(`descriptions.Descriptions(c, descriptions.DescriptionsOptions{
    Label: %q, Compact: true, LabelWidth: %g,
    Items: []descriptions.DescriptionItem{
        {ID: "channel", Label: %q, Icon: icons.GitBranch(), SingleLine: true, Content: func() {
            %s
        }},
    },
})`, t("Profile"), labelWidth, t("Channel"), strings.ReplaceAll(metadataSelectSource(d, index == 3, true, language), "\n", "\n            "))
	}
	name, note := metadataContent(d, language)
	if index == 0 {
		return fmt.Sprintf(`descriptions.Descriptions(c, descriptions.DescriptionsOptions{
    Label: %q, Compact: true, LabelWidth: %g,
    Items: []descriptions.DescriptionItem{
        {ID: "object", Label: %q, Icon: icons.Box(), Value: %q, SingleLine: true},
        {ID: "collection", Label: %q, Icon: icons.BookOpen(), Value: %q, SingleLine: true},
        {ID: "edition", Label: %q, Icon: icons.Tag(), Value: "2026.11", SingleLine: true},
        {ID: "path", Label: %q, Icon: icons.FolderOpen(), SingleLine: true, Content: func() {
            descriptions.PathValue(c, %q, descriptions.PathValueOptions{Compact: true})
        }},
        {ID: "notes", Label: %q, Icon: icons.FileText(), Value: %q},
    },
})`, t("Profile"), labelWidth, t("Object"), name, t("Collection"), t("CollectionName"), t("Edition"), t("Directory"), metadataPath, t("Notes"), note)
	}
	return fmt.Sprintf(`// Retain model.Selected; host.ChannelChanged handles selection intent.
path := %q
descriptions.Descriptions(c, descriptions.DescriptionsOptions{
    Label: %q, Compact: true, LabelWidth: %g,
    Items: []descriptions.DescriptionItem{
        {ID: "object", Label: %q, Icon: icons.Box(), SingleLine: true, Content: func() {
            link.Link(c, "Northstar Archive", "https://example.com/collections/northstar", link.LinkOptions{}).SingleLine().FontSize(13)
        }},
        {ID: "availability", Label: %q, Icon: icons.Shield(), SingleLine: true, Content: func() {
            ui.Row(c).Children(func() {
                tag.Tag(c, %q, tag.TagOptions{Tone: tag.TagSuccess}).Role(ui.RoleStatus).Label(%q)
            })
        }},
        {ID: "path", Label: %q, Icon: icons.FolderOpen(), SingleLine: true, Content: func() {
            ui.Row(c).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
                descriptions.PathValue(c, path, descriptions.PathValueOptions{Compact: true}).Grow(1)
                c.Key("copy-path")
                copy := button.CopyButton(c, %q, path, button.CopyButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: true}}).Size(24, 24).Shrink(0)
                if !copy.Hovered() && !copy.Focused() {
                    copy.TextColor(c.Theme().TextMuted)
                }
            })
        }},
        {ID: "channel", Label: %q, Icon: icons.GitBranch(), SingleLine: true, Content: func() {
            %s
        }},
        {ID: "notes", Label: %q, Icon: icons.FileText(), Value: %q},
    },
})`, metadataPath, t("Profile"), labelWidth, t("Object"), t("Availability"), t("Ready"), t("Ready"), t("Directory"), t("CopyPath"), t("Channel"), strings.ReplaceAll(metadataSelectSource(d, false, false, language), "\n", "\n            "), t("Notes"), note)
}
