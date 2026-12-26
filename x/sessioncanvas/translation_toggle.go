package sessioncanvas

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TranslationView selects whether a session or reply renders its translated
// reading view or its original language view. Its zero value
// (TranslationViewTranslated) selects the translated view.
type TranslationView uint8

const (
	// TranslationViewTranslated displays translated content where available.
	TranslationViewTranslated TranslationView = iota
	// TranslationViewOriginal displays original untranslated content.
	TranslationViewOriginal
)

// TranslationToggleLabels supplies optional caller-localized labels and
// tooltips for TranslationToggle and Reply translation controls.
// Empty fields fall back to localized defaults.
type TranslationToggleLabels struct {
	// Control is the accessible name of the session-level translation toggle.
	Control prop.Text
	// ShowOriginal is the action label shown when the translated view is active.
	ShowOriginal prop.Text
	// ShowTranslated is the action label shown when the original view is active.
	ShowTranslated prop.Text
	// Translated is the short status word for the translated view.
	Translated prop.Text
	// Original is the short status word for the original view.
	Original prop.Text
}

type resolvedTranslationLabels struct {
	control        string
	showOriginal   string
	showTranslated string
	translated     string
	original       string
}

func (l TranslationToggleLabels) resolve(locale string) resolvedTranslationLabels {
	return resolvedTranslationLabels{
		control:        resolveLocalizedPropText(l.Control, locale, "translationToggleControl"),
		showOriginal:   resolveLocalizedPropText(l.ShowOriginal, locale, "translationShowOriginal"),
		showTranslated: resolveLocalizedPropText(l.ShowTranslated, locale, "translationShowTranslated"),
		translated:     resolveLocalizedPropText(l.Translated, locale, "translationTranslatedShort"),
		original:       resolveLocalizedPropText(l.Original, locale, "translationOriginalShort"),
	}
}

func resolveLocalizedPropText(p prop.Text, locale, key string) string {
	if p != nil {
		if text := prop.ReadText(p); text != "" {
			return text
		}
	}
	return i18n.TextFor(locale, key, nil)
}

// TranslationToggleOptions configures the compact session-level translation
// toggle placed in CompanionOptions.LeadingActions beside CachePolicyControl.
// View is host-owned; OnChange receives requested TranslationView transitions.
type TranslationToggleOptions struct {
	// View supplies the current host-owned session TranslationView.
	View func() TranslationView
	// Labels supplies optional caller-localized labels and tooltips.
	Labels TranslationToggleLabels
	// OnChange runs with the toggled TranslationView when activated.
	OnChange func(TranslationView)
}

// TranslationToggle renders a compact 28-DIP icon pill matching
// CachePolicyControl for switching an entire session between translated and
// original views. When TranslationViewTranslated is active, the pill adopts
// a subtle purple accent tint; switching to TranslationViewOriginal returns
// it to a quiet resting state. It performs no timers, I/O, or background work.
func TranslationToggle(o TranslationToggleOptions) ui.Element {
	c := ui.Current()
	locale := func() string { return i18n.ResolveLocaleIn(c) }
	h := button.Compact.Height()
	radius := h / 2

	readView := func() TranslationView {
		if o.View != nil {
			return o.View()
		}
		return TranslationViewTranslated
	}
	peekView := func() TranslationView {
		if o.View != nil {
			return ui.Untrack(o.View)
		}
		return TranslationViewTranslated
	}
	isTranslated := func() bool { return readView() == TranslationViewTranslated }

	toggleLabel := func() string {
		labels := o.Labels.resolve(locale())
		if isTranslated() {
			return labels.control + ": " + labels.translated
		}
		return labels.control + ": " + labels.original
	}
	toggleTooltip := func() string {
		labels := o.Labels.resolve(locale())
		if isTranslated() {
			return labels.translated + " · " + labels.showOriginal
		}
		return labels.original + " · " + labels.showTranslated
	}

	btn := button.Button(toggleLabel, button.Options{
		Style: button.Style{
			Variant:  button.Quiet,
			Size:     button.Compact,
			IconOnly: true,
			Pill:     true,
		},
		Icon: icons.Languages,
	}).Tooltip(toggleTooltip)
	buttonface.BindToggle(btn, isTranslated)

	tokens := paintutil.ObserveTheme(btn)
	disabled := paintutil.EffectiveDisabled(btn)

	btn.Style(style.Height(h), style.Radius(radius), style.Dynamic(func() style.Attr {
		tok := tokens.Get()
		active := isTranslated()
		dis := disabled.Get()
		if dis {
			return style.Of(
				style.Background(style.Transparent),
				style.BorderWidth(theme.BorderWidthBase),
				style.BorderColor(style.Transparent),
				style.TextColor(tok.Disabled.Icon),
			)
		}
		if active {
			tone := tok.Accent.Purple
			bg := tok.RestingSurface(tone.Surface)
			hover := tok.RestingSurface(tone.SurfaceHover)
			pressed := tok.RestingSurface(tone.SurfacePressed)
			return style.Of(
				style.Background(bg),
				style.BorderWidth(theme.BorderWidthBase),
				style.BorderColor(tone.Border),
				style.TextColor(tone.Text),
				style.Hover(style.Background(hover), style.TextColor(tone.Text)),
				style.Pressed(style.Background(pressed), style.TextColor(tone.Text)),
			)
		}
		hover := tok.RestingSurface(tok.Action.GhostHover)
		pressed := tok.RestingSurface(tok.Action.GhostPressed)
		return style.Of(
			style.Background(style.Transparent),
			style.BorderWidth(theme.BorderWidthBase),
			style.BorderColor(style.Transparent),
			style.TextColor(tok.Text.Faint),
			style.Hover(style.Background(hover), style.TextColor(tok.Text.Primary)),
			style.Focused(style.TextColor(tok.Text.Primary)),
			style.Pressed(style.Background(pressed), style.TextColor(tok.Text.Primary)),
		)
	}))

	panelchrome.BindClick(btn, func() {
		if o.OnChange == nil {
			return
		}
		if peekView() == TranslationViewTranslated {
			o.OnChange(TranslationViewOriginal)
		} else {
			o.OnChange(TranslationViewTranslated)
		}
	})
	return btn
}
