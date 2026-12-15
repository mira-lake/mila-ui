// Package helptipexamples contains canonical, compilable Mila UI help tip usage examples.
package helptipexamples

import (
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// HelpTip01 demonstrates a click-triggered help tip with Markdown content and a footer action.
//
//mila:example HelpTip-01
func HelpTip01(openRules func()) {
	helptip.HelpTip(helptip.Options{
		Variant:   helptip.VariantHelp,
		Trigger:   helptip.TriggerClick,
		Placement: helptip.PlacementBelowStart,
		Title:     prop.Str("Workspace Quota"),
		Markdown:  prop.Str("Tracks **active runs** and `cache` layers.\n\n- Resets daily at 00:00 UTC\n- Paused jobs do not consume quota"),
		Footer:    &helptip.Action{Label: "View quota policy", OnClick: openRules},
	})
}

// HelpTip02 demonstrates grouped keyboard shortcuts rendered as both a help popover and inline anatomy card.
//
//mila:example HelpTip-02
func HelpTip02() {
	options := helptip.Options{
		Variant:   helptip.VariantHelp,
		Placement: helptip.PlacementBelowEnd,
		KeepFocus: true,
		Title:     prop.Str("Navigation & Shortcuts"),
		Markdown:  prop.Str("Filter live or drill straight in. **Left and Right arrows** stay with the text cursor."),
		Sections: []helptip.Section{
			{
				Heading: "Navigation",
				Shortcuts: []helptip.ShortcutItem{
					{Label: "Move selection", Keys: []string{"↑", "↓"}},
					{Label: "Open folder", Keys: []string{"Tab", "/"}},
					{Label: "Go to parent", Keys: []string{"⌫"}},
				},
			},
			{
				Heading: "Selection & Tips",
				Shortcuts: []helptip.ShortcutItem{
					{Label: "Confirm target", Keys: []string{"↵"}},
					{Label: "Reveal dotfiles", Note: "Type leading `.`"},
					{Label: "Close / Cancel", Keys: []string{"Esc"}},
				},
			},
		},
	}
	helptip.HelpTip(options)
	helptip.RenderContent(options)
}

// HelpTip03 demonstrates an info tip combining a custom section body with Markdown concurrency notes.
//
//mila:example HelpTip-03
func HelpTip03(renderStatusLegend func()) {
	helptip.HelpTip(helptip.Options{
		Variant:  helptip.VariantInfo,
		Title:    prop.Str("Directory Sync Status"),
		Markdown: prop.Str("Entries reflect the latest confirmed snapshot from the host."),
		Sections: []helptip.Section{
			{Heading: "Status Legend", Body: renderStatusLegend},
			{Heading: "Concurrency Notes", Markdown: "- Older `RequestID` replies are discarded automatically"},
		},
	})
}
