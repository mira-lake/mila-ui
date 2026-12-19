// Package descriptionsexamples contains canonical, compilable Mila UI descriptions usage examples.
package descriptionsexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/link"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Model holds host-owned state for interactive description examples.
type Model struct {
	Selected *ui.Signal[string]
}

// Descriptions01 demonstrates a basic read-only key-value description list.
//
//mila:example Descriptions-01
func Descriptions01() {
	descriptions.Descriptions([]descriptions.DescriptionItem{
		{ID: "name", Label: prop.Str("Application name"), Value: prop.Str("Editor")},
		{ID: "model", Label: prop.Str("Current model"), Value: prop.Str("Sol")},
		{ID: "mode", Label: prop.Str("Mode"), Value: prop.Str("Build")},
		{ID: "region", Label: prop.Str("Region"), Value: prop.Str("US West")},
	}, descriptions.Options{
		Label: prop.Str("Application profile"),
	})
}

// Descriptions02 demonstrates compact descriptions with end-aligned values.
//
//mila:example Descriptions-02
func Descriptions02() {
	descriptions.Descriptions([]descriptions.DescriptionItem{
		{ID: "time", Label: prop.Str("Elapsed time"), Value: prop.Str("84 s")},
		{ID: "tokens", Label: prop.Str("Total tokens"), Value: prop.Str("24,800 Token")},
		{ID: "speed", Label: prop.Str("Output speed"), Value: prop.Str("≈ 42.2 Token/s")},
		{ID: "cache", Label: prop.Str("Cache writes"), Value: prop.Str("0 Token")},
		{ID: "cost", Label: prop.Str("Cost"), Value: prop.Str("Unknown")},
	}, descriptions.Options{
		Label:      prop.Str("Session measurements"),
		LabelWidth: 128,
		Compact:    true,
		ValueEnd:   true,
	})
}

// Descriptions03 demonstrates a bordered description grid.
//
//mila:example Descriptions-03
func Descriptions03() {
	descriptions.Descriptions([]descriptions.DescriptionItem{
		{ID: "name", Label: prop.Str("Application name"), Value: prop.Str("Editor")},
		{ID: "model", Label: prop.Str("Current model"), Value: prop.Str("Sol")},
		{ID: "mode", Label: prop.Str("Mode"), Value: prop.Str("Build")},
		{ID: "region", Label: prop.Str("Region"), Value: prop.Str("US West")},
	}, descriptions.Options{
		Label:      prop.Str("Application profile"),
		Bordered:   true,
		LabelWidth: 164,
	})
}

// Descriptions04 demonstrates a compact bordered description grid bounded in width.
//
//mila:example Descriptions-04
func Descriptions04() {
	ui.Column().Style(style.Width(style.Fill), style.MaxWidth(520), style.MinWidth(0)).Children(func() {
		descriptions.Descriptions([]descriptions.DescriptionItem{
			{ID: "name", Label: prop.Str("Name"), Value: prop.Str("Editor")},
			{ID: "model", Label: prop.Str("Model"), Value: prop.Str("Sol")},
			{ID: "mode", Label: prop.Str("Mode"), Value: prop.Str("Build")},
			{ID: "region", Label: prop.Str("Region"), Value: prop.Str("US West")},
		}, descriptions.Options{
			Label:    prop.Str("Application"),
			Compact:  true,
			Bordered: true,
		})
	})
}

// Descriptions05 demonstrates responsive multi-column flow with a full-width note row.
//
//mila:example Descriptions-05
func Descriptions05() {
	descriptions.Descriptions([]descriptions.DescriptionItem{
		{ID: "name", Label: prop.Str("Application name"), Value: prop.Str("Editor")},
		{ID: "model", Label: prop.Str("Current model"), Value: prop.Str("Sol")},
		{ID: "mode", Label: prop.Str("Mode"), Value: prop.Str("Build")},
		{ID: "region", Label: prop.Str("Region"), Value: prop.Str("US West")},
		{ID: "version", Label: prop.Str("SDK version"), Value: prop.Str("v0.10.0")},
		{ID: "updated", Label: prop.Str("Last updated"), Value: prop.Str("2026-11-12 19:00")},
		{
			ID:        "note",
			Label:     prop.Str("Notes"),
			Value:     prop.Str("The workspace runs on the desktop and in the browser. Both environments use the same project files and settings."),
			FullWidth: true,
		},
	}, descriptions.Options{
		Label:          prop.Str("Application profile"),
		MinColumnWidth: 240,
	})
}

// Descriptions06 demonstrates vertically stacked label-above-value description items.
//
//mila:example Descriptions-06
func Descriptions06() {
	descriptions.Descriptions([]descriptions.DescriptionItem{
		{ID: "name", Label: prop.Str("Application name"), Value: prop.Str("Editor")},
		{ID: "model", Label: prop.Str("Current model"), Value: prop.Str("Sol")},
		{ID: "mode", Label: prop.Str("Mode"), Value: prop.Str("Build")},
		{ID: "region", Label: prop.Str("Region"), Value: prop.Str("US West")},
	}, descriptions.Options{
		Label:          prop.Str("Application profile"),
		Vertical:       true,
		MinColumnWidth: 100,
	})
}

// Descriptions07 demonstrates grouped description sections with custom status content and detail text.
//
//mila:example Descriptions-07
func Descriptions07() {
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(560), style.AlignSelf(style.Center), style.Gap(24)).Children(func() {
		ui.Text("Connection").Style(style.FontWeight(600))
		descriptions.Descriptions([]descriptions.DescriptionItem{
			{ID: "status", Label: prop.Str("Status"), Content: func() {
				ui.Row().Children(func() {
					tag.Tag("Connected", tag.Options{Tone: func() tag.Tone { return tag.Success }})
				})
			}},
			{ID: "endpoint", Label: prop.Str("Execution node"), Value: prop.Str("local-worker")},
		}, descriptions.Options{Label: prop.Str("Connection")})

		ui.Text("Environment").Style(style.FontWeight(600))
		descriptions.Descriptions([]descriptions.DescriptionItem{
			{ID: "platform", Label: prop.Str("Platform"), Value: prop.Str("Linux · amd64")},
			{ID: "workspace", Label: prop.Str("Workspace"), Value: prop.Str("/workspace/editor/examples/components/read-only-description-list")},
			{
				ID:        "note",
				Label:     prop.Str("Notes"),
				Value:     prop.Str("The workspace runs on the desktop and in the browser. Both environments use the same project files and settings."),
				Detail:    prop.Str("Values update when the session state changes."),
				FullWidth: true,
			},
		}, descriptions.Options{
			Label: prop.Str("Environment"),
		})
	})
}

// Descriptions08 demonstrates compact icon-labeled descriptions with path elision.
//
//mila:example Descriptions-08
func Descriptions08() {
	ui.Column().Style(style.Width(style.Fill), style.MaxWidth(520), style.MinWidth(0)).Children(func() {
		descriptions.Descriptions([]descriptions.DescriptionItem{
			{ID: "object", Label: prop.Str("Object"), Icon: icons.Box, Value: prop.Str("Northstar Archive"), SingleLine: true},
			{ID: "collection", Label: prop.Str("Collection"), Icon: icons.BookOpen, Value: prop.Str("Field notebooks"), SingleLine: true},
			{ID: "edition", Label: prop.Str("Edition"), Icon: icons.Tag, Value: prop.Str("2026.11"), SingleLine: true},
			{ID: "path", Label: prop.Str("Path"), Icon: icons.FolderOpen, SingleLine: true, Content: func() {
				descriptions.PathValue("/collections/northstar/research/field-notes/seasonal-observations/reference-index.md", descriptions.PathValueOptions{Compact: true})
			}},
			{ID: "notes", Label: prop.Str("Notes"), Icon: icons.FileText, Value: prop.Str("Seasonal notes and reference material.")},
		}, descriptions.Options{
			Label:      prop.Str("Collection details"),
			Compact:    true,
			LabelWidth: 108,
		})
	})
}

// Descriptions09 demonstrates compact icon descriptions with interactive link, tag, copyable path, and inline select values.
//
//mila:example Descriptions-09
func Descriptions09(model *Model, onChannelChange func()) {
	// Initialize model.Selected with ui.NewSignal("stable") on the owning model.
	path := "/collections/northstar/research/field-notes/seasonal-observations/reference-index.md"
	choices := []picker.SelectOption{
		{ID: "stable", Label: "Stable release", Group: "Published"},
		{ID: "preview", Label: "Preview — extended seasonal observations and reference appendices", Group: "Drafts", Description: "A fictional option demonstrating long labels and grouping"},
		{ID: "archived", Label: "Archived edition (unavailable)", Group: "Drafts", Disabled: true},
	}
	ui.Column().Style(style.Width(style.Fill), style.MaxWidth(520), style.MinWidth(0)).Children(func() {
		descriptions.Descriptions([]descriptions.DescriptionItem{
			{ID: "object", Label: prop.Str("Object"), Icon: icons.Box, SingleLine: true, Content: func() {
				link.Link("Northstar Archive", "https://example.com/collections/northstar", link.Options{}).Style(style.SingleLine(true), style.FontSize(13))
			}},
			{ID: "availability", Label: prop.Str("Availability"), Icon: icons.Shield, SingleLine: true, Content: func() {
				ui.Row().Children(func() {
					tag.Tag("Available", tag.Options{Tone: func() tag.Tone { return tag.Success }}).Role(ui.RoleStatus).Label("Available")
				})
			}},
			{ID: "path", Label: prop.Str("Path"), Icon: icons.FolderOpen, SingleLine: true, Content: func() {
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6), style.Align(style.Center)).Children(func() {
					descriptions.PathValue(path, descriptions.PathValueOptions{Compact: true}).Style(style.Grow(1))
					button.CopyButton("Copy full path", path, button.CopyButtonOptions{
						Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
					}).Style(
						style.Width(24), style.Height(24), style.NoShrink(true),
						style.TextColor(style.Palette.TextMuted),
						style.Hover(style.TextColor(style.Palette.Text)),
						style.Focused(style.TextColor(style.Palette.Text)),
					)
				})
			}},
			{ID: "channel", Label: prop.Str("Channel"), Icon: icons.GitBranch, SingleLine: true, Content: func() {
				picker.Select(model.Selected, choices, picker.SelectOptions{
					Label:        prop.Str("Channel"),
					Variant:      picker.SelectMinimal,
					FlushLeading: true,
					OnChange:     onChannelChange,
				})
			}},
			{ID: "notes", Label: prop.Str("Notes"), Icon: icons.FileText, Value: prop.Str("Seasonal notes and reference material.")},
		}, descriptions.Options{
			Label:      prop.Str("Collection details"),
			Compact:    true,
			LabelWidth: 108,
		})
	})
}

// Statistic01 shows stacked and inline-label readings with supporting detail text.
//
//mila:example Statistic-01
func Statistic01() {
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(410), style.Gap(theme.SpaceGroup)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceGroup), style.Align(style.Start)).Children(func() {
			descriptions.Statistic("24,800", descriptions.StatisticOptions{
				Label: prop.Str("Requests"), Detail: prop.Str("Last 24h"),
				Color: theme.Color(func(tok *theme.Tokens) style.Color { return tok.Accent.Blue.Text }),
			}).Style(style.Grow(1))
			descriptions.Statistic("96.8%", descriptions.StatisticOptions{
				Label: prop.Str("Cache hit rate"), Detail: prop.Str("24,006 hits"), ValueEnd: true,
			}).Style(style.Grow(1))
		})
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceGroup), style.Align(style.Start)).Children(func() {
			descriptions.Statistic("14.2×", descriptions.StatisticOptions{
				Label: prop.Str("Actual"), Detail: prop.Str("$412.00"), Compact: true, InlineLabel: true,
			}).Style(style.Grow(1))
			descriptions.Statistic("22.8×", descriptions.StatisticOptions{
				Label: prop.Str("Projected"), Detail: prop.Str("$661.20"), Compact: true, InlineLabel: true, ValueEnd: true,
			}).Style(style.Grow(1))
		})
	})
}
