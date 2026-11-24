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
	Due time.Time
}

func renderLoadingButton(c *ui.Context, d *buttonExample, icon *ui.SVG, iconOnly, active bool) {
	// Only the gallery simulates work; LoadingButton never completes a host job.
	now := c.Now()
	busy := !d.Loading.Due.IsZero() && now.Before(d.Loading.Due)
	done := !d.Loading.Due.IsZero() && !busy
	if busy && active && !c.WindowHidden() {
		c.After(d.Loading.Due.Sub(now))
	}
	label := galleryText(c.Locale(), "loadingSpec01")
	completed := galleryText(c.Locale(), "loadingSpecDone")
	style := buttonStyle(d)
	style.Busy, style.Variant, style.IconOnly = busy, button.Primary, iconOnly
	o := button.Options{Style: style, Icon: icon}
	if done {
		label = completed
		if icon != nil || iconOnly {
			o.Icon = icons.Check()
		} else {
			o.EndIcon = icons.Check()
		}
	}
	c.Key("submit")
	b := button.LoadingButton(c, label, o)
	if !iconOnly {
		// Reserve the completed label and check so all three states stay in place.
		w, _ := c.MeasureText(0, ui.Span{Text: completed, Font: c.Theme().Font, Size: c.Theme().FontSize, Weight: 500})
		b.MinWidth(w + style.Size.IconSize() + theme.SpaceInline + 2*c.Theme().Space(3) + 2)
	}
	if done {
		b.Tooltip(galleryText(c.Locale(), "loadingSpecAgain"))
	}
	b.OnClick(func() {
		d.Loading.Due = now.Add(1200 * time.Millisecond)
	})
}

type loadingCodeKey struct {
	id, language      string
	disabled, reduced bool
}

func loadingButtonCode(id string, d *buttonExample, language string) string {
	key := loadingCodeKey{id, language, d.Disabled, d.Reduced}
	return d.loadingSource.get(key, func() string { return buildLoadingButtonCode(id, d, language) })
}

func buildLoadingButtonCode(id string, d *buttonExample, language string) string {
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
	return fmt.Sprintf(`// Retain model.Due (time.Time) outside the view; zero means idle.
// This gallery simulates 1.2 s of work; real hosts use their job's result.
now := c.Now()
busy := !model.Due.IsZero() && now.Before(model.Due)
done := !model.Due.IsZero() && !busy
if busy {
    c.After(model.Due.Sub(now))
}
label := %q
options := button.Options{
%s    Style: button.Style{Variant: button.Primary, %sBusy: busy,
        Disabled: %t, ReduceMotion: %t},
}
if done {
    label, options.%s = %q, icons.Check()
}
c.Key("submit")
b := button.LoadingButton(c, label, options).AlignSelf(ui.Start)
`, galleryText(language, "loadingSpec01"), iconLine, square, d.Disabled, d.Reduced, completeIcon, galleryText(language, "loadingSpecDone")) + loadingButtonWidthCode(square == "", language) + `b.OnClick(func() {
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
