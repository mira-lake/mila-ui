package pathpicker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/helptip"
)

var (
	helpKeysMove    = []string{"↑", "↓"}
	helpKeysDrill   = []string{"Tab", "/", ">"}
	helpKeysUp      = []string{"⌫"}
	helpKeysConfirm = []string{"↵"}
	helpKeysCancel  = []string{"Esc"}
)

func (s *State) ensureHelpContent(c *ui.Context) {
	locale := i18n.ResolveLocaleIn(c)
	if s.helpLocale == locale && len(s.helpSections) == 2 {
		return
	}
	s.helpLocale = locale
	s.helpTitle = i18n.TextFor(locale, "pathPickerHelpTitle", nil)
	s.helpSummary = i18n.TextFor(locale, "pathPickerHelpSummary", nil)
	if len(s.helpSections) != 2 {
		s.helpSections = []helptip.Section{
			{Shortcuts: make([]helptip.ShortcutItem, 3)},
			{Shortcuts: make([]helptip.ShortcutItem, 3)},
		}
	}
	s.helpSections[0].Heading = i18n.TextFor(locale, "pathPickerHelpGroupNav", nil)
	s.helpSections[0].Shortcuts[0] = helptip.ShortcutItem{Label: i18n.TextFor(locale, "pathPickerHelpMove", nil), Keys: helpKeysMove}
	s.helpSections[0].Shortcuts[1] = helptip.ShortcutItem{Label: i18n.TextFor(locale, "pathPickerHelpDrill", nil), Keys: helpKeysDrill}
	s.helpSections[0].Shortcuts[2] = helptip.ShortcutItem{Label: i18n.TextFor(locale, "pathPickerHelpUp", nil), Keys: helpKeysUp}

	s.helpSections[1].Heading = i18n.TextFor(locale, "pathPickerHelpGroupConfirm", nil)
	s.helpSections[1].Shortcuts[0] = helptip.ShortcutItem{Label: i18n.TextFor(locale, "pathPickerHelpConfirm", nil), Keys: helpKeysConfirm}
	s.helpSections[1].Shortcuts[1] = helptip.ShortcutItem{Label: i18n.TextFor(locale, "pathPickerHelpHidden", nil), Note: i18n.TextFor(locale, "pathPickerHelpHiddenKey", nil)}
	s.helpSections[1].Shortcuts[2] = helptip.ShortcutItem{Label: i18n.TextFor(locale, "pathPickerHelpCancel", nil), Keys: helpKeysCancel}
}
