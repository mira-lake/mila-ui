package gallery

import (
	"fmt"
	"strings"
)

func metadataCode(index int, d *metadataDemo, language string) string {
	key := metadataCodeKey{index: index, language: language, narrow: d.Narrow.Get(), longText: d.LongText.Get(), disabled: d.Disabled.Get(), loading: d.Loading.Get(), failed: d.Failed.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		width := 520
		if d.Narrow.Get() {
			width = 280
		}
		body := buildMetadataCode(index, d, language)
		return fmt.Sprintf("ui.Column().Style(style.Width(style.Fill), style.MaxWidth(%d), style.MinWidth(0)).Children(func() {\n    %s\n})", width, strings.ReplaceAll(body, "\n", "\n    "))
	})
}

func metadataSelectSource(d *metadataDemo, search, clearable bool, language string) string {
	t := func(key string) string { return metadataText(language, key) }
	query := ""
	if search {
		query = " Query: model.Query,"
	}
	errorText := ""
	if d.Failed.Get() {
		errorText = t("Failure")
	}
	choices := metadataChoices(language)
	return fmt.Sprintf(`// Retain model.Selected and model.Query as *ui.Signal[string] on the window model.

choices := []picker.SelectOption{
    {ID: %q, Label: %q, Group: %q},
    {ID: %q, Label: %q, Group: %q, Description: %q},
    {ID: %q, Label: %q, Group: %q, Disabled: true},
}
picker.Select(model.Selected, choices, picker.SelectOptions{
    Label: %q, Variant: picker.SelectMinimal, FlushLeading: true, Clearable: %t,%s
    Disabled: %t, Loading: %t, Error: %q,
    OnChange: host.ChannelChanged,
})`, choices[0].ID, choices[0].Label, choices[0].Group, choices[1].ID, choices[1].Label, choices[1].Group, choices[1].Description, choices[2].ID, choices[2].Label, choices[2].Group, t("Channel"), clearable, query, d.Disabled.Get(), d.Loading.Get(), errorText)
}

func buildMetadataCode(index int, d *metadataDemo, language string) string {
	t := func(key string) string { return metadataText(language, key) }
	labelWidth := metadataLabelWidth(language)
	if index >= 2 {
		return fmt.Sprintf(`descriptions.Descriptions([]descriptions.DescriptionItem{
    {ID: "channel", Label: prop.Str(%q), Icon: icons.GitBranch, SingleLine: true, Content: func() {
        %s
    }},
}, descriptions.Options{
    Label: prop.Str(%q), Compact: true, LabelWidth: %g,
}).Style(style.MaxWidth(%g))`, t("Channel"), strings.ReplaceAll(metadataSelectSource(d, index == 3, true, language), "\n", "\n        "), t("Profile"), labelWidth, metadataWidth(index, d.Narrow.Get()))
	}
	name, note := metadataContent(d, language)
	if index == 0 {
		return fmt.Sprintf(`descriptions.Descriptions([]descriptions.DescriptionItem{
    {ID: "object", Label: prop.Str(%q), Icon: icons.Box, Value: prop.Str(%q), SingleLine: true},
    {ID: "collection", Label: prop.Str(%q), Icon: icons.BookOpen, Value: prop.Str(%q), SingleLine: true},
    {ID: "edition", Label: prop.Str(%q), Icon: icons.Tag, Value: prop.Str("2026.11"), SingleLine: true},
    {ID: "path", Label: prop.Str(%q), Icon: icons.FolderOpen, SingleLine: true, Content: func() {
        descriptions.PathValue(%q, descriptions.PathValueOptions{Compact: true})
    }},
    {ID: "notes", Label: prop.Str(%q), Icon: icons.FileText, Value: prop.Str(%q)},
}, descriptions.Options{
    Label: prop.Str(%q), Compact: true, LabelWidth: %g,
})`, t("Object"), name, t("Collection"), t("CollectionName"), t("Edition"), t("Directory"), metadataPath, t("Notes"), note, t("Profile"), labelWidth)
	}
	return fmt.Sprintf(`// Retain model.Selected; host.ChannelChanged handles selection intent.
path := %q
descriptions.Descriptions([]descriptions.DescriptionItem{
    {ID: "object", Label: prop.Str(%q), Icon: icons.Box, SingleLine: true, Content: func() {
        link.Link("Northstar Archive", "https://example.com/collections/northstar", link.Options{}).Style(style.SingleLine(true), style.FontSize(13))
    }},
    {ID: "availability", Label: prop.Str(%q), Icon: icons.Shield, SingleLine: true, Content: func() {
        ui.Row().Children(func() {
            tag.Tag(%q, tag.Options{Tone: func() tag.Tone { return tag.TagSuccess }}).Role(ui.RoleStatus).Label(%q)
        })
    }},
    {ID: "path", Label: prop.Str(%q), Icon: icons.FolderOpen, SingleLine: true, Content: func() {
        ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6), style.Align(style.Center)).Children(func() {
            descriptions.PathValue(path, descriptions.PathValueOptions{Compact: true}).Style(style.Grow(1))

            theme.WithReducedMotion(ui.NewSignal(true), func() {
                button.CopyButton(%q, path, button.CopyButtonOptions{Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true}}).Style(
                    style.Width(24), style.Height(24), style.NoShrink(true), style.TextColor(style.Palette.TextMuted),
                    style.Hover(style.TextColor(style.Palette.Text)), style.Focused(style.TextColor(style.Palette.Text)))
            })
        })
    }},
    {ID: "channel", Label: prop.Str(%q), Icon: icons.GitBranch, SingleLine: true, Content: func() {
        %s
    }},
    {ID: "notes", Label: prop.Str(%q), Icon: icons.FileText, Value: prop.Str(%q)},
}, descriptions.Options{
    Label: prop.Str(%q), Compact: true, LabelWidth: %g,
})`, metadataPath, t("Object"), t("Availability"), t("Ready"), t("Ready"), t("Directory"), t("CopyPath"), t("Channel"), strings.ReplaceAll(metadataSelectSource(d, false, false, language), "\n", "\n        "), t("Notes"), note, t("Profile"), labelWidth)
}
