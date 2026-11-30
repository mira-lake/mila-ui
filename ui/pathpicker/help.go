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
	locale := c.Locale()
	if s.helpLocale == locale && len(s.helpSections) == 2 {
		return
	}
	s.helpLocale = locale
	s.helpTitle = i18n.Text(c, "pathPickerHelpTitle", nil)
	s.helpSummary = i18n.Text(c, "pathPickerHelpSummary", nil)
	if len(s.helpSections) != 2 {
		s.helpSections = []helptip.Section{
			{Shortcuts: make([]helptip.ShortcutItem, 3)},
			{Shortcuts: make([]helptip.ShortcutItem, 3)},
		}
	}
	s.helpSections[0].Heading = i18n.Text(c, "pathPickerHelpGroupNav", nil)
	s.helpSections[0].Shortcuts[0] = helptip.ShortcutItem{Label: i18n.Text(c, "pathPickerHelpMove", nil), Keys: helpKeysMove}
	s.helpSections[0].Shortcuts[1] = helptip.ShortcutItem{Label: i18n.Text(c, "pathPickerHelpDrill", nil), Keys: helpKeysDrill}
	s.helpSections[0].Shortcuts[2] = helptip.ShortcutItem{Label: i18n.Text(c, "pathPickerHelpUp", nil), Keys: helpKeysUp}

	s.helpSections[1].Heading = i18n.Text(c, "pathPickerHelpGroupConfirm", nil)
	s.helpSections[1].Shortcuts[0] = helptip.ShortcutItem{Label: i18n.Text(c, "pathPickerHelpConfirm", nil), Keys: helpKeysConfirm}
	s.helpSections[1].Shortcuts[1] = helptip.ShortcutItem{Label: i18n.Text(c, "pathPickerHelpHidden", nil), Note: i18n.Text(c, "pathPickerHelpHiddenKey", nil)}
	s.helpSections[1].Shortcuts[2] = helptip.ShortcutItem{Label: i18n.Text(c, "pathPickerHelpCancel", nil), Keys: helpKeysCancel}
}
