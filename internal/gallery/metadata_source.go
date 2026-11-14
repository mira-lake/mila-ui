package gallery

import (
	"fmt"
	"strings"
)

func metadataCode(index int, d *metadataDemo, language string) string {
	key := metadataCodeKey{index, language, d.Narrow, d.Disabled, d.Loading, d.Failed}
	return d.code.get(key, func() string {
		width := 480
		if d.Narrow {
			width = 280
		}
		body := buildMetadataCode(index, d, language)
		return fmt.Sprintf("ui.Column(c).FillWidth().MaxWidth(%d).MinWidth(0).Children(func() {\n    %s\n})", width, strings.ReplaceAll(body, "\n", "\n    "))
	})
}

func buildMetadataCode(index int, d *metadataDemo, language string) string {
	t := func(key string) string { return metadataText(language, key) }
	if index >= 2 {
		query := ""
		if index == 3 {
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
    Label: %q, Variant: picker.SelectMinimal, Clearable: true,%s
    Disabled: %t, Loading: %t, Error: %q,
    OnChange: host.ChannelChanged,
})`, choices[0].ID, choices[0].Label, choices[0].Group, choices[1].ID, choices[1].Label, choices[1].Group, choices[1].Description, choices[2].ID, choices[2].Label, choices[2].Group, t("Channel"), query, d.Disabled, d.Loading, errorText)
	}
	if index == 0 {
		return fmt.Sprintf(`descriptions.Descriptions(c, descriptions.DescriptionsOptions{
    Label: %q, Compact: true, LabelWidth: 116,
    Items: []descriptions.DescriptionItem{
        {ID: "object", Label: %q, Icon: icons.Box(), Value: %q, SingleLine: true},
        {ID: "collection", Label: %q, Icon: icons.BookOpen(), Value: "Northstar Archive", SingleLine: true},
        {ID: "edition", Label: %q, Value: "2026.11", SingleLine: true},
        {ID: "path", Label: %q, Icon: icons.FolderOpen(), SingleLine: true, Content: func() {
            descriptions.PathValue(c, %q, descriptions.PathValueOptions{Compact: true})
        }},
        {ID: "notes", Label: %q, Icon: icons.FileText(), Value: %q},
    },
})`, t("Profile"), t("Object"), t("LongName"), t("Collection"), t("Edition"), t("Directory"), metadataPath, t("Notes"), t("LongNote"))
	}
	// The full composition shows each independent native control; selection
	// and query fields belong to the host, never a rendered element.
	base := buildMetadataCode(2, d, language)
	return fmt.Sprintf(`// Retain model.Selected; host.ChannelChanged handles selection intent.
path := %q
descriptions.Descriptions(c, descriptions.DescriptionsOptions{
    Label: %q, Compact: true, LabelWidth: 116,
    Items: []descriptions.DescriptionItem{
        {ID: "object", Label: %q, Icon: icons.Box(), SingleLine: true, Content: func() {
            link.Link(c, "Northstar Archive", "https://example.com/collections/northstar", link.LinkOptions{}).SingleLine().FontSize(13)
        }},
        {ID: "availability", Label: %q, Icon: icons.CircleCheck(), SingleLine: true, Content: func() {
            status.StatusIndicator(c, status.StatusIndicatorOptions{State: status.StatusDone, Label: %q, ReduceMotion: true})
        }},
        {ID: "path", Label: %q, Icon: icons.FolderOpen(), SingleLine: true, Content: func() {
            ui.Row(c).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
                descriptions.PathValue(c, path, descriptions.PathValueOptions{Compact: true}).Grow(1)
                c.Key("copy-path")
                button.CopyButton(c, %q, path, button.CopyButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: true}}).Shrink(0)
            })
        }},
        {ID: "channel", Label: %q, Icon: icons.GitBranch(), SingleLine: true, Content: func() {
%s
        }},
        {ID: "notes", Label: %q, Value: %q},
    },
})`, metadataPath, t("Profile"), t("Object"), t("Availability"), t("Ready"), t("Directory"), t("CopyPath"), t("Channel"), base, t("Notes"), t("LongNote"))
}
