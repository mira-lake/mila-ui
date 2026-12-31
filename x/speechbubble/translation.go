package speechbubble

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TranslationToggleOptions configures a compact footer or side-action toggle
// for switching a message in place between its translated and original text.
// State and text storage belong to the host; the toggle emits OnToggle clicks
// and performs no I/O.
type TranslationToggleOptions struct {
	// ShowingOriginal reports whether the message is currently displaying the
	// original text. The toggle is pressed when ShowingOriginal is false.
	ShowingOriginal prop.Bool
	// ShowOriginalLabel overrides the button label and tooltip when translated text is active.
	ShowOriginalLabel prop.Text
	// ShowTranslatedLabel overrides the button label and tooltip when original text is active.
	ShowTranslatedLabel prop.Text
	// IconOnly renders a non-expanding compact icon button suitable for tight SideAction slots.
	IconOnly bool
	// OnToggle runs when the user clicks the toggle button.
	OnToggle func()
}

// TranslationToggle renders a compact quiet control that switches a message
// bubble or reply between translated and original views using the shared
// languages glyph. Hover and keyboard focus extend the label beside
// the icon without moving adjacent actions. IconOnly keeps a compact
// icon and tooltip for side actions.
func TranslationToggle(o TranslationToggleOptions) ui.Element {
	c := ui.Current()
	locale := func() string { return i18n.ResolveLocaleIn(c) }
	showingTranslated := func() bool { return !prop.ReadBool(o.ShowingOriginal) }

	label := func() string {
		if !showingTranslated() {
			if custom := prop.ReadText(o.ShowTranslatedLabel); custom != "" {
				return custom
			}
			return i18n.TextFor(locale(), "translationShowTranslated", nil)
		}
		if custom := prop.ReadText(o.ShowOriginalLabel); custom != "" {
			return custom
		}
		return i18n.TextFor(locale(), "translationShowOriginal", nil)
	}

	var el ui.Element
	if o.IconOnly {
		el = button.IconButton(label, icons.Languages(), button.Style{Variant: button.Quiet, Size: button.Compact})
	} else {
		buttonface.WithFloatingLabels(func() {
			el = button.ExpandingIconButton(label, icons.Languages(), button.Style{Variant: button.Quiet, Size: button.Small})
		})
	}

	tokens := theme.TokensOf()
	buttonface.BindToggle(el, showingTranslated)
	el.Style(s.Dynamic(func() s.Attr {
		if !showingTranslated() {
			return s.Of()
		}
		tok := tokens.Get()
		tone := tok.Accent.Purple
		bg := tok.RestingSurface(tone.Surface)
		return s.Of(
			s.Background(bg),
			s.TextColor(tone.Text),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(tone.Border),
		)
	}))
	if o.OnToggle != nil {
		bindProtectedClick(el, func() any { return showingTranslated() }, o.OnToggle)
	}
	return el
}
