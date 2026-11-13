package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type loadingButtonDemo struct {
	Busy, Done bool
	Due        time.Time
}

func renderLoadingButton(c *ui.Context, d *buttonExample, icon *ui.SVG, iconOnly bool) {
	// Only the gallery simulates work; LoadingButton never completes a host job.
	now := c.Now()
	if d.Loading.Busy {
		if now.Before(d.Loading.Due) {
			c.After(d.Loading.Due.Sub(now))
		} else {
			d.Loading.Busy, d.Loading.Done = false, true
		}
	}
	label := galleryText(c.Locale(), "loadingSpec01")
	completed := galleryText(c.Locale(), "loadingSpecDone")
	style := buttonStyle(d)
	style.Busy, style.Variant, style.IconOnly = d.Loading.Busy, button.Primary, iconOnly
	o := button.ButtonOptions{Style: style, Icon: icon}
	if d.Loading.Done {
		label = completed
		if icon != nil || iconOnly {
			o.Icon = icons.Check()
		} else {
			o.EndIcon = icons.Check()
		}
	}
	c.Key("submit")
	b := button.LoadingButton(c, label, o).AlignSelf(ui.Start)
	if !iconOnly {
		// Reserve the completed label and check so all three states stay in place.
		w, _ := c.MeasureText(0, ui.Span{Text: completed, Font: c.Theme().Font, Size: c.Theme().FontSize, Weight: 500})
		b.MinWidth(w + style.Size.IconSize() + theme.SpaceInline + 2*c.Theme().Space(3) + 2)
	}
	if d.Loading.Done {
		b.Tooltip(galleryText(c.Locale(), "loadingSpecAgain"))
	}
	b.OnClick(func() {
		d.Loading = loadingButtonDemo{Busy: true, Due: now.Add(1200 * time.Millisecond)}
	})
}

func loadingButtonCode(id string, d *buttonExample, language string) string {
	icon, completeIcon, square := "", "EndIcon", ""
	if id != "loading-text" {
		icon, completeIcon = "icons.Download()", "Icon"
	}
	if id == "loading-icon" {
		icon, square = "icons.RefreshCw()", "IconOnly: true, "
	}
	iconLine := ""
	if icon != "" {
		iconLine = "    Icon: " + icon + ",\n"
	}
	return fmt.Sprintf(`// Retain model { Busy, Done bool; Due time.Time } outside the view.
// This gallery simulates 1.2 s of work; real hosts use their job's result.
now := c.Now()
if model.Busy {
    if now.Before(model.Due) {
        c.After(model.Due.Sub(now))
    } else {
        model.Busy, model.Done = false, true
    }
}
label := %q
options := button.ButtonOptions{
%s    Style: button.ButtonStyle{Variant: button.Primary, %sBusy: model.Busy,
        Disabled: %t, ReduceMotion: %t},
}
if model.Done {
    label, options.%s = %q, icons.Check()
}
c.Key("submit")
b := button.LoadingButton(c, label, options).AlignSelf(ui.Start)
`, galleryText(language, "loadingSpec01"), iconLine, square, d.Disabled, d.Reduced, completeIcon, galleryText(language, "loadingSpecDone")) + loadingButtonWidthCode(square == "", language) + `b.OnClick(func() {
    model.Busy, model.Done = true, false
    model.Due = now.Add(1200 * time.Millisecond)
})`
}

func loadingButtonWidthCode(text bool, language string) string {
	if !text {
		return ""
	}
	return fmt.Sprintf(`w, _ := c.MeasureText(0, ui.Span{Text: %q,
    Font: c.Theme().Font, Size: c.Theme().FontSize, Weight: 500})
b.MinWidth(w + options.Style.Size.IconSize() + theme.SpaceInline + 2*c.Theme().Space(3) + 2)
`, galleryText(language, "loadingSpecDone"))
}
