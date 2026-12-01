package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var holdButtonIDs = []string{"button-hold-archive", "button-hold-delete", "button-hold-duration"}

func holdCopy(language, key string) string { return galleryText(language, "hold"+key) }

func holdOptions(language string, id string, d *buttonExample) (string, button.HoldButtonOptions) {
	index := slices.Index(holdButtonIDs, id)
	kind := []string{"Archive", "Delete", "Duration"}[index]
	o := button.HoldButtonOptions{Style: buttonStyle(d), Icon: icons.Archive(), ConfirmedLabel: holdCopy(language, kind+"Confirmed")}
	if index == 1 {
		o.Style.Variant, o.Icon = button.Danger, icons.Trash2()
	} else if index == 2 {
		o.Style.Variant, o.Icon = button.Primary, icons.ShieldOff()
		o.Duration = time.Second
		if d.HoldLong {
			o.Duration = 1500 * time.Millisecond
		}
	}
	return holdCopy(language, kind+"Label"), o
}

func renderHoldButton(c *ui.Context, id string, d *buttonExample) {
	label, options := holdOptions(c.Locale(), id, d)
	button.HoldButton(c, &d.Confirmed, label, options).AlignSelf(ui.Center)
}

func (s *State) holdButtonSections(id string) []documentSection {
	index := slices.Index(holdButtonIDs, id)
	kind := []string{"Archive", "Delete", "Duration"}[index]
	return []documentSection{
		{ID: "hold", Title: holdCopy(s.locale, kind+"Title"), Body: func(c *ui.Context, width float32) {
			d := buttonExampleState(&s.ButtonFamily.Examples, id)
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, holdCopy(c.Locale(), kind+"Description")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6).TextColor(theme.TokensOf(c).Text.Secondary)
			}
			s.documentExample(c, documentExampleOptions{ID: id, Label: holdCopy(c.Locale(), kind+"Title"), Code: d.holdCode(id, c.Locale()),
				Preview: func() { renderHoldButton(c, id, d) },
				Settings: func() {
					ui.Row(c).Wrap().AlignItems(ui.Center).Gap(16).Children(func() {
						checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: holdCopy(c.Locale(), "Disabled")})
						checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: holdCopy(c.Locale(), "Reduced")})
						if index == 2 {
							checkbox.Checkbox(c, &d.HoldLong, checkbox.Options{Label: holdCopy(c.Locale(), "Long")})
						}
						button.Button(c, holdCopy(c.Locale(), "Reset"), button.Options{Style: button.Style{Size: button.Small, Disabled: !d.Confirmed}, Icon: icons.RotateCcw()}).OnClick(func() { d.Confirmed = false })
					})
				},
				Feedback: func() {
					message := "Hint"
					if index == 2 {
						message = "DurationHint"
						if d.HoldLong {
							message = "LongHint"
						}
					}
					if d.Confirmed {
						message = "Feedback"
					}
					ui.Text(c, holdCopy(c.Locale(), message)).FontSize(theme.TokensOf(c).Typography.Body).TextColor(theme.TokensOf(c).Text.Secondary).LineHeight(1.6)
				},
			})
		}},
		{ID: "contract", Title: holdCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, holdCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
		{ID: "api", Title: "API", Body: func(c *ui.Context, width float32) {
			ui.Text(c, "HoldButton(c, confirmed *bool, label string, HoldButtonOptions) → ui.Element").Font(theme.TokensOf(c).Typography.MonoFont).FontSize(13).Selectable()
			ui.Text(c, holdCopy(c.Locale(), "API")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

type holdCodeKey struct {
	id, language              string
	disabled, reduced, longer bool
}

func (d *buttonExample) holdCode(id, language string) string {
	key := holdCodeKey{id, language, d.Disabled, d.Reduced, d.HoldLong}
	return d.holdSource.get(key, func() string {
		index := slices.Index(holdButtonIDs, id)
		label, o := holdOptions(language, id, d)
		variant := map[button.Variant]string{button.Neutral: "Neutral", button.Danger: "Danger", button.Primary: "Primary"}[o.Style.Variant]
		action := []string{"requestArchive", "requestDelete", "requestRevoke"}[index]
		duration := ""
		if o.Duration > 0 {
			duration = fmt.Sprintf("    Duration: %d * time.Millisecond,\n", o.Duration.Milliseconds())
		}
		return fmt.Sprintf(`// Keep confirmed with the original object and window.
// Set it back to false after an undo or a failed request.
c.Key("confirm-action")
button.HoldButton(c, &confirmed, %q, button.HoldButtonOptions{
    Style: button.Style{Variant: button.%s, Disabled: %t, ReduceMotion: %t},
    Icon: %s,
%s    ConfirmedLabel: %q,
    OnConfirm: %s, // Send an intent; the host owns the actual result.
})`, label, variant, o.Style.Disabled, o.Style.ReduceMotion, iconSource(o.Icon), duration, o.ConfirmedLabel, action)
	})
}
