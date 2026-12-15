// Package pickerexamples contains canonical, compilable Mila UI select and tree-select usage examples.
package pickerexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Model holds host-owned state for select and tree-select examples.
type Model struct {
	Selected *ui.Signal[string]
	Multiple *ui.Signal[[]string]
	Query    *ui.Signal[string]
	Tree     picker.TreeSelectState
}

// Select01 demonstrates a basic single-value dropdown select with a disabled option.
//
//mila:example Select-01
func Select01(model *Model) {
	// Initialize model.Selected with ui.NewSignal("claude") on the owning model.
	choices := []picker.SelectOption{
		{ID: "claude", Label: "Claude"},
		{ID: "openai", Label: "OpenAI"},
		{ID: "kimi", Label: "Kimi"},
		{ID: "qwen", Label: "Qwen"},
		{ID: "locked", Label: "Unavailable", Disabled: true},
	}
	picker.Select(model.Selected, choices, picker.SelectOptions{
		Label:       prop.Str("Service provider"),
		Placeholder: prop.Str("Choose a service provider"),
	})
}

// Select02 demonstrates a searchable clearable select bound to a host query signal.
//
//mila:example Select-02
func Select02(model *Model) {
	// Initialize model.Selected ("claude") and model.Query ("") on the owning model.
	choices := []picker.SelectOption{
		{ID: "claude", Label: "Claude"},
		{ID: "openai", Label: "OpenAI"},
		{ID: "kimi", Label: "Kimi"},
		{ID: "qwen", Label: "Qwen"},
		{ID: "locked", Label: "Unavailable", Disabled: true},
	}
	picker.Select(model.Selected, choices, picker.SelectOptions{
		Label:       prop.Str("Service provider"),
		Placeholder: prop.Str("Choose a service provider"),
		Clearable:   true,
		Query:       model.Query,
	})
}

// Select03 demonstrates a multi-value dropdown select bound to a host string-slice signal.
//
//mila:example Select-03
func Select03(model *Model) {
	// Initialize model.Multiple with ui.NewSignalFunc([]string{"claude", "openai"}, nil) on the owning model.
	choices := []picker.SelectOption{
		{ID: "claude", Label: "Claude"},
		{ID: "openai", Label: "OpenAI"},
		{ID: "kimi", Label: "Kimi"},
		{ID: "qwen", Label: "Qwen"},
		{ID: "locked", Label: "Unavailable", Disabled: true},
	}
	picker.MultiSelect(model.Multiple, choices, picker.MultiSelectOptions{
		SelectOptions: picker.SelectOptions{
			Label:       prop.Str("Service provider"),
			Placeholder: prop.Str("Choose a service provider"),
		},
	})
}

// Select04 demonstrates a single select with grouped option sections.
//
//mila:example Select-04
func Select04(model *Model) {
	// Initialize model.Selected with ui.NewSignal("claude") on the owning model.
	choices := []picker.SelectOption{
		{ID: "claude", Label: "Claude", Group: "Hosted"},
		{ID: "openai", Label: "OpenAI", Group: "Hosted"},
		{ID: "kimi", Label: "Kimi", Group: "Hosted"},
		{ID: "qwen", Label: "Qwen", Group: "Local"},
		{ID: "locked", Label: "Unavailable", Group: "Local", Disabled: true},
	}
	picker.Select(model.Selected, choices, picker.SelectOptions{
		Label:       prop.Str("Service provider"),
		Placeholder: prop.Str("Choose a service provider"),
	})
}

// Select05 demonstrates a clearable single-value select.
//
//mila:example Select-05
func Select05(model *Model) {
	// Initialize model.Selected with ui.NewSignal("claude") on the owning model.
	choices := []picker.SelectOption{
		{ID: "claude", Label: "Claude"},
		{ID: "openai", Label: "OpenAI"},
		{ID: "kimi", Label: "Kimi"},
		{ID: "qwen", Label: "Qwen"},
		{ID: "locked", Label: "Unavailable", Disabled: true},
	}
	picker.Select(model.Selected, choices, picker.SelectOptions{
		Label:       prop.Str("Service provider"),
		Placeholder: prop.Str("Choose a service provider"),
		Clearable:   true,
	})
}

// Select06 demonstrates a multi-value select with removable tag chips and clear-all button.
//
//mila:example Select-06
func Select06(model *Model) {
	// Initialize model.Multiple with ui.NewSignalFunc([]string{"claude", "openai"}, nil) on the owning model.
	choices := []picker.SelectOption{
		{ID: "claude", Label: "Claude"},
		{ID: "openai", Label: "OpenAI"},
		{ID: "kimi", Label: "Kimi"},
		{ID: "qwen", Label: "Qwen"},
		{ID: "locked", Label: "Unavailable", Disabled: true},
	}
	picker.MultiSelect(model.Multiple, choices, picker.MultiSelectOptions{
		SelectOptions: picker.SelectOptions{
			Label:       prop.Str("Service provider"),
			Placeholder: prop.Str("Choose a service provider"),
			Clearable:   true,
		},
		Removable: true,
	})
}

// Select07 demonstrates a searchable multi-value select with leading option brand icons and removable tags.
//
//mila:example Select-07
func Select07(model *Model) {
	// Initialize model.Multiple ({"claude", "openai"}) and model.Query ("") on the owning model.
	choices := []picker.SelectOption{
		{ID: "claude", Label: "Claude", Icon: brands.Claude()},
		{ID: "openai", Label: "OpenAI", Icon: brands.OpenAI()},
		{ID: "kimi", Label: "Kimi", Icon: brands.Kimi()},
		{ID: "qwen", Label: "Qwen", Icon: brands.Qwen()},
		{ID: "locked", Label: "Unavailable", Disabled: true},
	}
	picker.MultiSelect(model.Multiple, choices, picker.MultiSelectOptions{
		SelectOptions: picker.SelectOptions{
			Label:       prop.Str("Service provider"),
			Placeholder: prop.Str("Choose a service provider"),
			Clearable:   true,
			Query:       model.Query,
		},
		Removable: true,
	})
}

// Select08 demonstrates a searchable multi-value select without per-tag dismiss buttons.
//
//mila:example Select-08
func Select08(model *Model) {
	// Initialize model.Multiple ({"claude", "openai"}) and model.Query ("") on the owning model.
	choices := []picker.SelectOption{
		{ID: "claude", Label: "Claude"},
		{ID: "openai", Label: "OpenAI"},
		{ID: "kimi", Label: "Kimi"},
		{ID: "qwen", Label: "Qwen"},
		{ID: "locked", Label: "Unavailable", Disabled: true},
	}
	picker.MultiSelect(model.Multiple, choices, picker.MultiSelectOptions{
		SelectOptions: picker.SelectOptions{
			Label:       prop.Str("Service provider"),
			Placeholder: prop.Str("Choose a service provider"),
			Clearable:   true,
			Query:       model.Query,
		},
	})
}

// Select09 demonstrates a minimal inline select aligned inside a compact description row.
//
//mila:example Select-09
func Select09(model *Model, onChannelChange func()) {
	// Initialize model.Selected with ui.NewSignal("stable") on the owning model.
	choices := []picker.SelectOption{
		{ID: "stable", Label: "Stable release", Group: "Published"},
		{ID: "preview", Label: "Preview — extended seasonal observations and reference appendices", Group: "Drafts", Description: "A fictional option demonstrating long labels and grouping"},
		{ID: "archived", Label: "Archived edition (unavailable)", Group: "Drafts", Disabled: true},
	}
	ui.Column().Style(style.Width(style.Fill), style.MaxWidth(220), style.MinWidth(0)).Children(func() {
		descriptions.Descriptions([]descriptions.DescriptionItem{
			{ID: "channel", Label: prop.Str("Channel"), Icon: icons.GitBranch, SingleLine: true, Content: func() {
				picker.Select(model.Selected, choices, picker.SelectOptions{
					Label:        prop.Str("Channel"),
					Variant:      picker.SelectMinimal,
					FlushLeading: true,
					Clearable:    true,
					OnChange:     onChannelChange,
				})
			}},
		}, descriptions.Options{
			Label:      prop.Str("Collection details"),
			Compact:    true,
			LabelWidth: 108,
		})
	})
}

// Select10 demonstrates a minimal searchable select aligned inside a compact description row.
//
//mila:example Select-10
func Select10(model *Model, onChannelChange func()) {
	// Initialize model.Selected ("stable") and model.Query ("") on the owning model.
	choices := []picker.SelectOption{
		{ID: "stable", Label: "Stable release", Group: "Published"},
		{ID: "preview", Label: "Preview — extended seasonal observations and reference appendices", Group: "Drafts", Description: "A fictional option demonstrating long labels and grouping"},
		{ID: "archived", Label: "Archived edition (unavailable)", Group: "Drafts", Disabled: true},
	}
	ui.Column().Style(style.Width(style.Fill), style.MaxWidth(220), style.MinWidth(0)).Children(func() {
		descriptions.Descriptions([]descriptions.DescriptionItem{
			{ID: "channel", Label: prop.Str("Channel"), Icon: icons.GitBranch, SingleLine: true, Content: func() {
				picker.Select(model.Selected, choices, picker.SelectOptions{
					Label:        prop.Str("Channel"),
					Variant:      picker.SelectMinimal,
					FlushLeading: true,
					Clearable:    true,
					Query:        model.Query,
					OnChange:     onChannelChange,
				})
			}},
		}, descriptions.Options{
			Label:      prop.Str("Collection details"),
			Compact:    true,
			LabelWidth: 108,
		})
	})
}
