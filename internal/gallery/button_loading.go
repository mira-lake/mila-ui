package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The deadline belongs to the example. Only a visible mount owns the wake,
// so returning to the stage never restarts work or misses an elapsed result.
func bindButtonDeadline(target ui.Element, due *ui.Signal[time.Time], finish func()) {
	c := ui.Current()
	visible, hidden := target.InView(ui.InViewOptions{}), c.WindowHidden()
	// A stationary pointer over the previous label can still own a native
	// tooltip delay. Release hover while the window is out of sight.
	target.PassThrough(hidden.Get)
	readers.WatchAny(func() any {
		at := due.Get()
		if at.IsZero() || hidden.Get() || !visible.Get() {
			return nil
		}
		return at
	}, func(next, _ any) {
		at, _ := next.(time.Time)
		if at.IsZero() {
			return
		}
		remaining := at.Sub(c.Now())
		if remaining <= 0 {
			finish()
			return
		}
		ui.OnCleanup(c.After(remaining, func() {
			if due.Peek() == at && !hidden.Peek() && visible.Peek() {
				finish()
			}
		}))
	})
}

// PassThrough still lets the busy shield hold hover and its tooltip delay.
// Ignore the whole subtree only while busy, when the button already drops focus.
func releaseHiddenBusyHover(b ui.Element, busy func() bool) {
	hidden := ui.Current().WindowHidden()
	b.IgnoreInput(func() bool { return hidden.Get() && busy() })
}

type loadingButtonDemo struct {
	Due  *ui.Signal[time.Time]
	Done *ui.Signal[bool]
}

func renderLoadingButton(d *buttonExample, icon *ui.SVG, iconOnly bool) {
	c := ui.Current()
	job := d.Loading
	label := func() string {
		if job.Done.Get() {
			return galleryText(c.Locale(), "loadingSpecDone")
		}
		return galleryText(c.Locale(), "loadingSpec01")
	}
	face := buttonStyle(d)
	face.Variant, face.IconOnly = button.Primary, iconOnly
	face.Busy = func() bool { return !job.Due.Get().IsZero() && !job.Done.Get() }
	options := button.Options{Style: face}
	glyph := func() *ui.SVG {
		if job.Done.Get() {
			return icons.Check()
		}
		return icon
	}
	if icon == nil && !iconOnly {
		options.EndIcon = glyph
	} else {
		options.Icon = glyph
	}
	theme.WithReducedMotion(d.Reduced, func() {
		b := button.LoadingButton(label, options).Disabled(d.Disabled.Get).Style(style.AlignSelf(style.Center))
		releaseHiddenBusyHover(b, face.Busy)
		if !iconOnly {
			// Reserve the completed label and check so all three states stay in place.
			b.Style(style.Dynamic(func() style.Attr {
				t := c.Theme()
				w := c.ShapeText(galleryText(c.Locale(), "loadingSpecDone"), style.Of(style.Font(t.Font), style.FontSize(t.FontSize), style.FontWeight(style.Medium)), 0).Width
				return style.MinWidth(w + face.Size.IconSize() + theme.SpaceInline + 2*t.Space(3) + 2)
			}))
		}
		b.Tooltip(func() string {
			if job.Done.Get() {
				return galleryText(c.Locale(), "loadingSpecAgain")
			}
			if iconOnly {
				return label()
			}
			return ""
		})
		b.OnClick(func() {
			job.Done.Set(false)
			job.Due.Set(c.Now().Add(1200 * time.Millisecond))
		})
		bindButtonDeadline(b, job.Due, setFlag(job.Done, true))
	}).Style(style.AlignSelf(style.Center))
}

var loadingCodeFormatObserver func()

type loadingButtonCodeOptions struct {
	disabled, reduced bool
}

func (d *buttonExample) loadingSettings() loadingButtonCodeOptions {
	return loadingButtonCodeOptions{d.Disabled.Get(), d.Reduced.Get()}
}

type loadingButtonDocumentCode struct {
	language            string
	text, replace, icon loadingButtonCodeOptions
}

func (code loadingButtonDocumentCode) build() string {
	if loadingCodeFormatObserver != nil {
		loadingCodeFormatObserver()
	}
	var out strings.Builder
	for _, item := range []struct {
		id, field, title string
		options          loadingButtonCodeOptions
	}{
		{"loading-text", "TextDue", "Text", code.text},
		{"loading-replace", "ReplaceDue", "Leading icon", code.replace},
		{"loading-icon", "IconDue", "Icon only", code.icon},
	} {
		fmt.Fprintf(&out, "// %s\n{\n%s\n}\n", item.title, buildLoadingButtonCode(item.id, item.field, code.language, item.options))
	}
	return out.String()
}

type loadingCodeKey struct {
	id, language      string
	disabled, reduced bool
}

func loadingButtonCode(id string, d *buttonExample, language string) string {
	opts := d.loadingSettings()
	key := loadingCodeKey{id, language, opts.disabled, opts.reduced}
	if d.loadingSource.matches(key) {
		return d.loadingSource.text
	}
	return d.loadingSource.store(key, buildLoadingButtonCode(id, "Due", language, opts))
}

func buildLoadingButtonCode(id, field, language string, opts loadingButtonCodeOptions) string {
	glyph, slot, square := "nil", "EndIcon", ""
	switch id {
	case "loading-replace":
		glyph, slot = "icons.Download()", "Icon"
	case "loading-icon":
		glyph, slot, square = "icons.RefreshCw()", "Icon", "IconOnly: true, "
	}
	code := fmt.Sprintf(`// Keep the deadline in a host signal initialized with ui.NewSignal(time.Time{}).
c := ui.Current()
due := model.%s
done := ui.NewSignal(false)
label := %q
completed := %q
options := button.Options{
    Style: button.Style{Variant: button.Primary, %sBusy: func() bool { return !due.Get().IsZero() && !done.Get() }},
}
options.%s = func() *ui.SVG {
    if done.Get() { return icons.Check() }
    return %s
}
var b ui.Element
theme.WithReducedMotion(ui.NewSignal(%t), func() {
    b = button.LoadingButton(func() string {
        if done.Get() { return completed }
        return label
    }, options).Disabled(%t).Style(style.AlignSelf(style.Center))
})
`, field, galleryText(language, "loadingSpec01"), galleryText(language, "loadingSpecDone"), square, slot, glyph, opts.reduced, opts.disabled)
	if square == "" {
		code += `b.Style(style.Dynamic(func() style.Attr {
    t := c.Theme()
    w := c.ShapeText(completed, style.Of(style.Font(t.Font), style.FontSize(t.FontSize), style.FontWeight(style.Medium)), 0).Width
    return style.MinWidth(w + options.Style.Size.IconSize() + theme.SpaceInline + 2*t.Space(3) + 2)
}))
`
	}
	return code + `// The example simulates a 1.2 s job. In production use the actual result.
b.OnClick(func() {
    done.Set(false)
    due.Set(c.Now().Add(1200 * time.Millisecond))
})
visible, hidden := b.InView(ui.InViewOptions{}), c.WindowHidden()
ui.Watch(func() time.Time {
    if hidden.Get() || !visible.Get() { return time.Time{} }
    return due.Get()
}, func(at, _ time.Time) {
    if at.IsZero() { return }
    remaining := at.Sub(c.Now())
    if remaining <= 0 {
        done.Set(true)
        return
    }
    ui.OnCleanup(c.After(remaining, func() {
        if due.Peek() == at && visible.Peek() && !hidden.Peek() { done.Set(true) }
    }))
})`
}
