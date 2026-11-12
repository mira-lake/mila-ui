package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
)

var holdButtonIDs = []string{"button-hold-archive", "button-hold-delete", "button-hold-duration"}

func holdCopy(language, key string) string { return galleryText(language, "hold"+key) }

func holdOptions(c *ui.Context, id string, d *buttonExample) (string, mila.HoldButtonOptions) {
	index := slices.Index(holdButtonIDs, id)
	kind := []string{"Archive", "Delete", "Duration"}[index]
	o := mila.HoldButtonOptions{Style: buttonStyle(d), Icon: icons.Archive(), ConfirmedLabel: holdCopy(c.Locale(), kind+"Confirmed")}
	if index == 1 {
		o.Style.Variant, o.Icon = mila.Danger, icons.Trash2()
	} else if index == 2 {
		o.Style.Variant, o.Icon = mila.Primary, icons.ShieldOff()
		o.Duration = time.Second
		if d.HoldLong {
			o.Duration = 1500 * time.Millisecond
		}
	}
	return holdCopy(c.Locale(), kind+"Label"), o
}

func renderHoldButton(c *ui.Context, id string, d *buttonExample) {
	label, options := holdOptions(c, id, d)
	mila.HoldButton(c, &d.Confirmed, label, options)
}

func (s *State) holdButtonSections(id string) []documentSection {
	index := slices.Index(holdButtonIDs, id)
	kind := []string{"Archive", "Delete", "Duration"}[index]
	return []documentSection{
		{ID: "hold", Title: holdCopy(s.locale, kind+"Title"), Body: func(c *ui.Context, width float32) {
			d := buttonExampleState(&s.ButtonFamily.Examples, id)
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, holdCopy(c.Locale(), kind+"Description")).FontSize(mila.FontBody).LineHeight(1.6).TextColor(mila.Colors(s.Dark).Secondary)
			}
			s.documentExample(c, documentExampleOptions{ID: id, Label: holdCopy(c.Locale(), kind+"Title"), Code: d.holdCode(id, c.Locale()),
				Preview: func() { renderHoldButton(c, id, d) },
				Settings: func() {
					ui.Row(c).Wrap().AlignItems(ui.Center).Gap(16).Children(func() {
						mila.Checkbox(c, &d.Disabled, mila.CheckboxOptions{Label: holdCopy(c.Locale(), "Disabled")})
						mila.Checkbox(c, &d.Reduced, mila.CheckboxOptions{Label: holdCopy(c.Locale(), "Reduced")})
						if index == 2 {
							mila.Checkbox(c, &d.HoldLong, mila.CheckboxOptions{Label: holdCopy(c.Locale(), "Long")})
						}
						mila.Button(c, holdCopy(c.Locale(), "Reset"), mila.ButtonOptions{Style: mila.ButtonStyle{Size: mila.Small, Disabled: !d.Confirmed}, Icon: icons.RotateCcw()}).OnClick(func() { d.Confirmed = false })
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
					ui.Text(c, holdCopy(c.Locale(), message)).FontSize(mila.FontBody).TextColor(mila.Colors(s.Dark).Secondary).LineHeight(1.6)
				},
			})
		}},
		{ID: "contract", Title: holdCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, holdCopy(c.Locale(), "Contract")).FontSize(mila.FontBody).LineHeight(1.7)
		}},
		{ID: "api", Title: "API", Body: func(c *ui.Context, width float32) {
			ui.Text(c, "HoldButton(c, confirmed *bool, label string, HoldButtonOptions) → ui.Element").Font("monospace").FontSize(13).Selectable()
			ui.Text(c, holdCopy(c.Locale(), "API")).FontSize(mila.FontBody).LineHeight(1.7)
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
		kind := []string{"Archive", "Delete", "Duration"}[index]
		icon, variant, action := "Archive", "Neutral", "requestArchive"
		duration := "600 * time.Millisecond"
		if index == 1 {
			icon, variant, action = "Trash2", "Danger", "requestDelete"
		}
		if index == 2 {
			icon, variant, action = "ShieldOff", "Primary", "requestRevoke"
			duration = "time.Second"
			if d.HoldLong {
				duration = "1500 * time.Millisecond"
			}
		}
		return fmt.Sprintf(`// Keep confirmed with the original object and window.
// Set it back to false after an undo or a failed request.
c.Key("confirm-action")
mila.HoldButton(c, &confirmed, %q, mila.HoldButtonOptions{
    Style: mila.ButtonStyle{Variant: mila.%s, Disabled: %t, ReduceMotion: %t},
    Icon: icons.%s(),
    Duration: %s,
    ConfirmedLabel: %q,
    OnConfirm: %s, // Send an intent; the host owns the actual result.
})`, holdCopy(language, kind+"Label"), variant, d.Disabled, d.Reduced, icon, duration, holdCopy(language, kind+"Confirmed"), action)
	})
}
