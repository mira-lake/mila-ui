package speechbubble

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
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
// languages glyph. In Bubble and RoundMetrics action slots, the label opens
// inward on hover or keyboard focus and moves neighboring actions when space
// permits. Standalone toggles overlay their label without changing layout.
// IconOnly keeps the compact icon and shows the label in a tooltip.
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
		el = button.Button(label, button.Options{
			Icon: icons.Languages,
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				IconOnly: true,
			},
		})
	} else if buttonface.CurrentExpansion() != nil {
		// In a managed action row the caption participates in layout, so
		// neighboring controls yield space without losing their hit targets.
		el = button.ExpandingIconButton(label, icons.Languages(), button.Style{
			Variant: button.Quiet,
			Size:    button.Small,
		})
	} else {
		// Only the resting icon participates in the footer's width budget.
		slot := ui.Row().Style(s.Size(button.Small.Height()), s.NoShrink(true), s.ZIndex(1))
		bounds := overlay.WatchAnchorLayout(slot).Bounds()
		towardStart := ui.NewMemo(func() bool {
			r := bounds.Get()
			right := r.X+r.W/2 > c.Size().Get().Width/2
			return right != (mount.Direction(c, slot) == ui.RightToLeft)
		})
		slot.Children(func() {
			el = button.ExpandingIconButton(label, icons.Languages(), button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			}).Style(s.Position(s.Absolute), s.Top(0))
			el.Style(s.Dynamic(func() s.Attr {
				if towardStart.Get() {
					// Move the label's trailing space to its leading edge
					// without moving the icon or widening the hit area.
					return s.Of(s.InsetEnd(0), s.Reverse(true),
						s.PaddingStart(theme.SpaceInline), s.GapX(-theme.SpaceInline))
				}
				return s.InsetStart(0)
			}))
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
		btn := el
		ui.OnCleanup(func() { btn = ui.Element{} })
		bindProtectedClick(el, func() any { return showingTranslated() }, func() {
			if !o.IconOnly && btn.Valid() && btn.Focused() && !btn.FocusVisible() {
				mount.Blur(btn)
				// A blur handler may have removed the message.
				c.Post(func() {
					if btn.Valid() {
						o.OnToggle()
					}
				})
				return
			}
			o.OnToggle()
		})
	}
	return el
}
