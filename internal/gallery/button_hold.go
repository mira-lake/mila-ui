package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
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
		o.DurationFunc = func() time.Duration {
			if d.HoldLong.Get() {
				return 1500 * time.Millisecond
			}
			return time.Second
		}
	}
	return holdCopy(language, kind+"Label"), o
}

func renderHoldButton(id string, d *buttonExample) {
	c := ui.Current()
	label, options := holdOptions(c.Locale(), id, d)
	button.HoldButton(d.Confirmed, label, options).Style(style.AlignSelf(style.Center))
}

func (s *State) holdButtonDetail(id string) documentDetail {
	index := slices.Index(holdButtonIDs, id)
	kind := []string{"Archive", "Delete", "Duration"}[index]
	d := s.buttonExample(id)
	return documentDetail{
		Stages: []documentStage{{
			ID:      "hold",
			Title:   holdCopy(s.locale, kind+"Title"),
			Preview: func(_ float32) { renderHoldButton(id, d) },
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(16)).Children(func() {
					checkbox.Checkbox(d.Disabled, checkbox.Options{Label: holdCopy(c.Locale(), "Disabled")})
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: holdCopy(c.Locale(), "Reduced")})
					if index == 2 {
						checkbox.Checkbox(d.HoldLong, checkbox.Options{Label: holdCopy(c.Locale(), "Long")})
					}
					button.Button(holdCopy(c.Locale(), "Reset"), button.Options{Style: button.Style{Size: button.Small, DisabledFunc: inverted(d.Confirmed)}, Icon: icons.RotateCcw()}).OnClick(setFlag(d.Confirmed, false))
				})
			},
			Feedback: func() {
				c := ui.Current()
				ui.Text(func() string {
					message := "Hint"
					if index == 2 {
						message = "DurationHint"
						if d.HoldLong.Get() {
							message = "LongHint"
						}
					}
					if d.Confirmed.Get() {
						message = "Feedback"
					}

					return holdCopy(c.Locale(), message)
				}).Style(buttonBodySize(), buttonSecondaryInk(), style.LineHeight(1.6))
			},
		}},
		BuildCode: func() string { return d.holdCode(id, s.locale) },
	}
}

type holdCodeKey struct {
	id, language              string
	disabled, reduced, longer bool
}

func (d *buttonExample) holdCode(id, language string) string {
	key := holdCodeKey{id, language, d.Disabled.Get(), d.Reduced.Get(), d.HoldLong.Get()}
	if d.holdSource.matches(key) {
		return d.holdSource.text
	}
	return d.holdSource.build(key, func() string {
		index := slices.Index(holdButtonIDs, id)
		label, o := holdOptions(language, id, d)
		variant := map[button.Variant]string{button.Neutral: "Neutral", button.Danger: "Danger", button.Primary: "Primary"}[o.Style.Variant]
		action := []string{"requestArchive", "requestDelete", "requestRevoke"}[index]
		duration := ""
		if o.DurationFunc != nil {
			duration = fmt.Sprintf("    Duration: %d * time.Millisecond,\n", o.DurationFunc().Milliseconds())
		}
		return fmt.Sprintf(`// Keep confirmed with the original object and window.
// Set it back to false after an undo or a failed request.
confirmed := ui.NewSignal(false)
button.HoldButton(confirmed, %q, button.HoldButtonOptions{
    Style: button.Style{Variant: button.%s, Disabled: %t, ReduceMotion: %t},
    Icon: %s,
%s    ConfirmedLabel: %q,
    OnConfirm: %s, // Send an intent; the host owns the actual result.
})`, label, variant, key.disabled, key.reduced, iconSource(o.Icon), duration, o.ConfirmedLabel, action)
	})
}
