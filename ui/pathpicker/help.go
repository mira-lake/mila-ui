package pathpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlaychrome"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type helpShortcutSpec struct {
	labelKey string
	keys     []string
	noteKey  string
}

var (
	helpNavShortcuts = []helpShortcutSpec{
		{labelKey: "pathPickerHelpMove", keys: []string{"↑", "↓"}},
		{labelKey: "pathPickerHelpDrill", keys: []string{"Tab", "/", ">"}},
		{labelKey: "pathPickerHelpUp", keys: []string{"⌫"}},
	}
	helpConfirmShortcuts = []helpShortcutSpec{
		{labelKey: "pathPickerHelpConfirm", keys: []string{"↵"}},
		{labelKey: "pathPickerHelpHidden", noteKey: "pathPickerHelpHiddenKey"},
		{labelKey: "pathPickerHelpCancel", keys: []string{"Esc"}},
	}
)

func helpTipOptions(c *ui.Context, tokens ui.Reader[*theme.Tokens]) helptip.Options {
	title := i18n.Live(c, "pathPickerHelpTitle")
	return helptip.Options{
		Label:    title,
		Tooltip:  title,
		Title:    title,
		Markdown: i18n.Live(c, "pathPickerHelpSummary"),
		Sections: []helptip.Section{
			{Body: func() { renderHelpShortcutSection(c, tokens, "pathPickerHelpGroupNav", helpNavShortcuts) }},
			{Body: func() { renderHelpShortcutSection(c, tokens, "pathPickerHelpGroupConfirm", helpConfirmShortcuts) }},
		},
	}
}

func renderHelpShortcutSection(c *ui.Context, tokens ui.Reader[*theme.Tokens], headingKey string, specs []helpShortcutSpec) {
	overlaychrome.HelpSectionHeading(tokens, i18n.Live(c, headingKey))
	items := make([]overlaychrome.HelpShortcut, len(specs))
	for i, spec := range specs {
		items[i] = overlaychrome.HelpShortcut{
			Label: i18n.Live(c, spec.labelKey),
			Keys:  spec.keys,
		}
		if spec.noteKey != "" {
			items[i].Note = i18n.Live(c, spec.noteKey)
		}
	}
	overlaychrome.HelpShortcutRows(tokens, items, func(keyLabel string) {
		shortcut.Kbd(keyLabel, shortcut.KbdOptions{
			Size: shortcut.CapSmall,
		}).Style(s.BorderColor(func() s.Color {
			return tokens.Get().Border.Subtle
		}))
	})
}
