package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/holdbutton"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var holdButtonIDs = []string{"button-hold-archive", "button-hold-delete", "button-hold-duration"}

func holdCopy(language, key string) string { return galleryText(language, "hold"+key) }

func holdOptions(language string, id string, d *buttonExample, longer bool) (string, string, holdbutton.Options) {
	index := stringIndex(holdButtonIDs, id)
	kind := []string{"Archive", "Delete", "Duration"}[index]
	confirmed := holdCopy(language, kind+"Confirmed")
	o := holdbutton.Options{
		Style:          buttonStyle(d),
		Icon:           icons.Archive,
		ConfirmedLabel: prop.Str(confirmed),
	}
	if index == 1 {
		o.Style.Variant, o.Icon = button.Danger, icons.Trash2
	} else if index == 2 {
		o.Style.Variant, o.Icon = button.Primary, icons.ShieldOff
		if longer {
			o.Duration = 1500 * time.Millisecond
		} else {
			o.Duration = time.Second
		}
	}
	return holdCopy(language, kind+"Label"), confirmed, o
}

func renderHoldButton(id string, d *buttonExample) {
	c := ui.Current()
	index := stringIndex(holdButtonIDs, id)
	kind := []string{"Archive", "Delete", "Duration"}[index]
	theme.WithReducedMotion(d.Reduced, func() {
		draw := func(longer bool) {
			label, _, options := holdOptions(c.Locale(), id, d, longer)
			options.ConfirmedLabel = func() string { return holdCopy(c.Locale(), kind+"Confirmed") }
			holdbutton.Button(d.Confirmed, label, options).Disabled(d.Disabled.Get).Style(style.AlignSelf(style.Center))
		}
		if index == 2 {
			ui.DynamicOn(d.HoldLong.Get, draw)
			return
		}
		draw(false)
	}).Style(style.AlignSelf(style.Center))
}

func (s *State) holdButtonDetail(id string) documentDetail {
	index := stringIndex(holdButtonIDs, id)
	kind := []string{"Archive", "Delete", "Duration"}[index]
	d := s.buttonExample(id)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "hold",
			Title: holdCopy(s.locale, kind+"Title"),
			Preview: func(_ float32) {
				if index != 2 {
					renderHoldButton(id, d)
					return
				}
				c := ui.Current()
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(10)).Children(func() {
					renderHoldButton(id, d)
					ui.Text(func() string {
						if d.HoldLong.Get() {
							return holdCopy(c.Locale(), "LongHint")
						}
						return holdCopy(c.Locale(), "DurationHint")
					}).Style(buttonCaptionSize(), buttonSecondaryInk(), style.TextAlign(style.Center), style.LineHeight(1.5))
				})
			},
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(16)).Children(func() {
					checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return holdCopy(c.Locale(), "Disabled") }})
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: func() string { return holdCopy(c.Locale(), "Reduced") }})
					if index == 2 {
						checkbox.Checkbox(d.HoldLong, checkbox.Options{Label: func() string { return holdCopy(c.Locale(), "Long") }})
					}
					button.Button(holdCopy(c.Locale(), "Reset"), button.Options{Style: button.Style{Size: button.Small}, Icon: icons.RotateCcw}).Disabled(inverted(d.Confirmed)).OnClick(setFlag(d.Confirmed, false))
				})
			},
			Feedback: func() {
				c := ui.Current()
				ui.Text(func() string {
					if d.Confirmed.Get() {
						return holdCopy(c.Locale(), "Feedback")
					}
					if index == 2 {
						return holdCopy(c.Locale(), "Pending")
					}
					return holdCopy(c.Locale(), "Hint")
				}).Role(ui.RoleStatus).Style(buttonBodySize(), buttonSecondaryInk(), style.LineHeight(1.6))
			},
		}},
		Code: compiledExample(fmt.Sprintf("Button-%d", 10+index)),
	}
}
