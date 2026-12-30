package toolcall

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TranslationView selects whether translated or original content is displayed
// inside a reasoning card once translation completes. Its zero value
// (TranslationViewTranslated) displays the translated content when available.
type TranslationView uint8

const (
	// TranslationViewTranslated displays translated content once TranslationReady
	// is true, falling back to the original content until translation finishes.
	TranslationViewTranslated TranslationView = iota
	// TranslationViewOriginal displays the original untranslated content.
	TranslationViewOriginal
)

// ThinkingOptions describes a reasoning tool card with optional post-run
// translation support. The header reports translation progress independently
// of the selected view. Only the expanded footer switches views. Pending
// and failed translations keep the original summary and detail visible.
type ThinkingOptions struct {
	// Name overrides the localized card title (defaults to "Thinking").
	Name prop.Text
	// OriginalSummary supplies the single-line header summary in the source language.
	OriginalSummary prop.Text
	// TranslatedSummary supplies the single-line header summary after translation completes.
	TranslatedSummary prop.Text
	// Status supplies optional status copy shown in the header pill and tooltip.
	Status prop.Text
	// CompactStatus optionally supplies a shorter status label for narrow rows.
	CompactStatus prop.Text
	// Elapsed supplies optional caller-formatted elapsed duration copy.
	Elapsed prop.Text

	// Busy reports whether reasoning or translation is still in progress.
	Busy prop.Bool
	// Failed reports whether the reasoning invocation failed. It does not
	// prevent viewing a translation when one is available.
	Failed prop.Bool
	// Succeeded reports whether the reasoning invocation completed normally.
	Succeeded prop.Bool
	// TranslationReady reports whether the translated summary and detail are ready to display.
	TranslationReady prop.Bool
	// TranslationFailed reports a translation failure independently of the
	// invocation. It defaults to false. While true, the original text remains
	// visible and the view switch is hidden even if TranslationReady is true.
	TranslationFailed prop.Bool
	// HideStatusText hides the visible status pill text while retaining hover and accessible copy.
	HideStatusText prop.Bool

	// View reads the host-owned TranslationView. When nil, Thinking manages
	// its own local signal initialized to TranslationViewTranslated.
	View func() TranslationView
	// OnViewChange runs when the user toggles between translated and original content.
	OnViewChange func(TranslationView)

	// TranslatedBadgeLabel overrides the compact view caption shown in the
	// expanded detail footer once translation is ready.
	TranslatedBadgeLabel prop.Text
	// OriginalBadgeLabel overrides the compact view caption shown in the
	// expanded detail footer while viewing original content.
	OriginalBadgeLabel prop.Text
	// ShowOriginalLabel overrides the toggle button label when translated content is currently shown.
	ShowOriginalLabel prop.Text
	// ShowTranslatedLabel overrides the toggle button label when original content is currently shown.
	ShowTranslatedLabel prop.Text

	// Icon optionally overrides the leading glyph (defaults to icons.Brain()).
	Icon *ui.SVG
	// IconTone optionally overrides the category icon tint (defaults to IconThink when unset).
	IconTone IconTone
	// IconColor optionally sets an explicit icon color override.
	IconColor s.Color
	// IconTint overrides the tint concentration applied to IconTone.
	IconTint theme.Tint
	// NameWidth sets the preferred title column width in DIP; non-positive uses the ToolCall default.
	NameWidth float32
	// Style selects resting framing for settled rows (Quiet default).
	Style Style

	// Detail renders the expanded reasoning body for the active TranslationView.
	// It receives TranslationViewTranslated when a translation is available
	// and selected, and TranslationViewOriginal otherwise.
	Detail func(TranslationView)
	// Actions optionally renders host-owned footer controls below the card.
	Actions func()
}

// Thinking renders a ToolCall variant tailored for reasoning traces with
// optional post-completion translation. Pass a host-owned expanded signal to
// preserve disclosure state across updates; nil keeps details open. The caller
// owns translation execution and storage; Thinking performs no I/O.
func Thinking(expanded *ui.Signal[bool], o ThinkingOptions) ui.Element {
	c := ui.Current()
	locale := func() string { return i18n.ResolveLocaleIn(c) }
	readView := o.View
	var localView *ui.Signal[TranslationView]
	if readView == nil {
		localView = ui.NewSignal(TranslationViewTranslated)
		readView = localView.Get
	}
	toggleView := func() {
		next := TranslationViewOriginal
		if ui.Untrack(readView) == TranslationViewOriginal {
			next = TranslationViewTranslated
		}
		if localView != nil {
			localView.Set(next)
		}
		if o.OnViewChange != nil {
			o.OnViewChange(next)
		}
	}

	translationAvailable := func() bool {
		return !prop.ReadBool(o.Busy) && !prop.ReadBool(o.TranslationFailed) && prop.ReadBool(o.TranslationReady)
	}
	showingTranslated := func() bool {
		return translationAvailable() && readView() == TranslationViewTranslated
	}

	nameProp := o.Name
	if nameProp == nil {
		nameProp = func() string { return i18n.TextFor(locale(), "thinkingCardName", nil) }
	}
	toggleLabel := func() string {
		if showingTranslated() {
			if custom := prop.ReadText(o.ShowOriginalLabel); custom != "" {
				return custom
			}
			return i18n.TextFor(locale(), "thinkingCardShowOriginal", nil)
		}
		if custom := prop.ReadText(o.ShowTranslatedLabel); custom != "" {
			return custom
		}
		return i18n.TextFor(locale(), "thinkingCardShowTranslated", nil)
	}
	badgeLabel := func() string {
		if showingTranslated() {
			if custom := prop.ReadText(o.TranslatedBadgeLabel); custom != "" {
				return custom
			}
			return i18n.TextFor(locale(), "thinkingCardTranslatedBadge", nil)
		}
		if custom := prop.ReadText(o.OriginalBadgeLabel); custom != "" {
			return custom
		}
		return i18n.TextFor(locale(), "thinkingCardOriginalBadge", nil)
	}

	summaryProp := func() string {
		if showingTranslated() {
			if translated := prop.ReadText(o.TranslatedSummary); translated != "" {
				return translated
			}
		}
		return prop.ReadText(o.OriginalSummary)
	}

	icon := o.Icon
	if icon == nil {
		icon = icons.Brain()
	}
	color := o.IconColor
	tone := o.IconTone
	if tone == IconNeutral && o.IconColor.A == 0 {
		tone = IconThink
	}

	var detail func()
	if o.Detail != nil {
		detail = func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
				ui.Show(showingTranslated, func() {
					o.Detail(TranslationViewTranslated)
				}, func() {
					o.Detail(TranslationViewOriginal)
				})

				ui.Show(translationAvailable, func() {
					tokens := theme.TokensOf()
					ui.Row().Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.Align(s.Center),
						s.Justify(s.SpaceBetween),
						s.Gap(theme.SpaceControl),
						s.Padding(theme.SpaceTight, 0, 0, 0),
						s.BorderWidth(theme.BorderWidthBase, 0, 0, 0),
						s.BorderColor(func() s.Color { return tokens.Get().Border.Hairline }),
					).Children(func() {
						ui.Text(badgeLabel).Key("thinking-translated-status").Style(
							s.SingleLine(true),
							s.MinWidth(0),
							s.FontWeight(s.Medium),
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								ink := tok.Text.Muted
								if showingTranslated() {
									ink = tok.Accent.Purple.Text
								}
								return s.Of(
									s.FontSize(tok.Typography.Micro),
									s.TextColor(ink),
								)
							}),
						)
						toggle := button.Button(toggleLabel, button.Options{
							Icon:  icons.Languages,
							Style: button.Style{Variant: button.Quiet, Size: button.Small},
						}).Tooltip(toggleLabel).Key("thinking-translation-toggle")
						mount.BindGuardedToggle(toggle, showingTranslated, toggleView)
						buttonface.BindToggle(toggle, showingTranslated)
						toggle.Style(s.Dynamic(func() s.Attr {
							if showingTranslated() {
								return tokens.Get().Recipes.ButtonQuietSelected
							}
							return s.Attr{}
						}))
					})
				})
			})
		}
	}

	hasTranslation := o.TranslationReady != nil || o.TranslationFailed != nil
	status := func() string {
		text := prop.ReadText(o.Status)
		if !hasTranslation {
			return text
		}
		key := "thinkingCardTranslating"
		if prop.ReadBool(o.TranslationFailed) {
			key = "thinkingCardTranslationFailed"
		} else if translationAvailable() {
			key = "thinkingCardTranslatedBadge"
		}
		phase := i18n.TextFor(locale(), key, nil)
		if text == "" || text == phase {
			return phase
		}
		return text + " · " + phase
	}
	statusIcon := func() *ui.SVG {
		if !hasTranslation {
			return nil
		}
		if prop.ReadBool(o.TranslationFailed) {
			return icons.TriangleAlert()
		}
		if translationAvailable() {
			return icons.Languages()
		}
		return icons.Clock()
	}
	resultMark := func() {
		tokens := theme.TokensOf()
		if !hasTranslation {
			mountSettledStatusDot(func() s.Color { return tokens.Get().Status.Neutral.Mark })
			return
		}
		ui.Icon(statusIcon).Key("thinking-translated-mark").Style(
			s.Size(13),
			s.TextColor(func() s.Color {
				tok := tokens.Get()
				if prop.ReadBool(o.TranslationFailed) {
					return tok.Status.Danger.Mark
				}
				if translationAvailable() {
					return tok.Accent.Purple.Mark
				}
				return tok.Text.Tertiary
			}),
		).AccessHidden(true)
	}

	succeededProp := func() bool {
		return prop.ReadBool(o.Succeeded) || translationAvailable()
	}

	return ToolCall(expanded, Options{
		Name:           nameProp,
		Summary:        summaryProp,
		Status:         status,
		StatusIcon:     statusIcon,
		CompactStatus:  o.CompactStatus,
		Elapsed:        o.Elapsed,
		Busy:           o.Busy,
		Failed:         o.Failed,
		Succeeded:      succeededProp,
		HideStatusText: o.HideStatusText,
		Icon:           icon,
		IconTone:       tone,
		IconColor:      func() s.Color { return color },
		IconTint:       o.IconTint,
		NameWidth:      o.NameWidth,
		Style:          o.Style,
		ResultMark:     resultMark,
		Detail:         detail,
		Actions:        o.Actions,
	})
}
