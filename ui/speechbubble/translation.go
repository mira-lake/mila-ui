package speechbubble

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
	// original (untranslated) language view. When false, the translated view is active.
	ShowingOriginal prop.Bool
	// ShowOriginalLabel overrides the button label and tooltip when translated text is active.
	ShowOriginalLabel prop.Text
	// ShowTranslatedLabel overrides the button label and tooltip when original text is active.
	ShowTranslatedLabel prop.Text
	// IconOnly renders a compact icon-only button suitable for tight action bars or SideAction slots.
	IconOnly bool
	// OnToggle runs when the user clicks the toggle button.
	OnToggle func()
}

// TranslationToggle renders a compact quiet control that switches a message
// bubble or reply between translated and original views using the shared
// languages glyph. Place it inside Options.Actions or a turn action bar so
// user bubbles and assistant replies follow the same interaction pattern.
func TranslationToggle(o TranslationToggleOptions) ui.Element {
	c := ui.Current()
	locale := func() string { return i18n.ResolveLocaleIn(c) }
	showingOriginal := func() bool { return prop.ReadBool(o.ShowingOriginal) }

	label := func() string {
		if showingOriginal() {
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

	styleOpts := button.Style{
		Variant:  button.Quiet,
		Size:     button.Small,
		Selected: showingOriginal,
	}
	if o.IconOnly {
		styleOpts.Size = button.Compact
		styleOpts.IconOnly = true
	}

	el := button.Button(label, button.Options{
		Icon:  icons.Languages,
		Style: styleOpts,
	})
	if o.IconOnly {
		el.Tooltip(label)
	}

	tokens := theme.TokensOf()
	el.Style(s.Dynamic(func() s.Attr {
		if !showingOriginal() {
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
		el.OnClick(o.OnToggle)
	}
	return el
}
