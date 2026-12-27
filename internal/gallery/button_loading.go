package gallery

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The deadline belongs to the example. Only a visible mount owns the wake,
// so returning to the stage never restarts work or misses an elapsed result.
func bindButtonDeadline(target ui.Element, due *ui.Signal[time.Time], finish func()) {
	c := ui.Current()
	gate := overlay.TrackAvailability(target, nil, nil)
	// A stationary pointer over the previous label can still own a native
	// tooltip delay. Release hover while the window is out of sight.
	target.PassThrough(c.WindowHidden().Get)
	readers.WatchAny(func() any {
		at := due.Get()
		if at.IsZero() || !stageVisible(gate.Get()) {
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
			if due.Peek() == at && stageVisible(gate.Peek()) {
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
