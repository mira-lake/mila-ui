package gallery

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
	face := buttonStyle(d)
	face.Variant, face.IconOnly = button.Primary, iconOnly
	face.Busy = func() bool { return !job.Due.Get().IsZero() && !job.Done.Get() }
	label := func() string {
		if job.Done.Get() {
			return galleryText(c.Locale(), "loadingSpecDone")
		}
		if face.Busy() {
			return galleryText(c.Locale(), "loadingSpecBusy")
		}
		return galleryText(c.Locale(), "loadingSpec01")
	}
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
		var b ui.Element
		if iconOnly {
			// Bind the name separately so the default icon tooltip and the
			// state-specific hint don't both write a reactive description.
			b = button.LoadingButton(ui.Untrack(label), options).Label(label)
		} else {
			b = button.LoadingButton(label, options).Style(loadingButtonWidth(c, options))
		}
		b.Disabled(d.Disabled.Get).Style(style.AlignSelf(style.Center))
		releaseHiddenBusyHover(b, face.Busy)
		b.Tooltip(func() string {
			switch {
			case face.Busy():
				return label()
			case job.Done.Get() && d.Disabled.Get():
				return galleryText(c.Locale(), "loadingSpecDoneDisabled")
			case job.Done.Get():
				return galleryText(c.Locale(), "loadingSpecAgain")
			case d.Disabled.Get():
				return galleryText(c.Locale(), "loadingSpecDisabled")
			case iconOnly:
				return label()
			default:
				return ""
			}
		})
		bindLoadingSubmission(b, d)
	}).Style(style.AlignSelf(style.Center))
}

func loadingButtonWidth(c *ui.Context, o button.Options) style.Attr {
	return theme.Style(func(tok *theme.Tokens) style.Attr {
		size := o.Style.Size
		padding, gap := buttonface.SizeSpacing(size, tok)
		font := buttonface.FontSize(tok, buttonface.Style{Size: size})
		width := func(key string) float32 {
			return buttonface.MeasureLabelWidth(c, tok, galleryText(c.Locale(), key), font)
		}
		slot := size.IconSize() + gap
		base := max(width("loadingSpec01"), width("loadingSpecBusy"))
		if o.Icon != nil {
			base += slot
		}
		return style.MinWidth(max(base, width("loadingSpecDone")+slot) + 2*(padding+theme.BorderWidthBase))
	})
}

func bindLoadingSubmission(b ui.Element, d *buttonExample) {
	c := ui.Current()
	job := d.Loading
	// Busy drops button focus. Give its outline a keyboard-only progress
	// role at the same position, outside the locked subtree and Tab order.
	progress := ui.Row().Role(ui.RoleProgress).Range(0, 1, -1.0).
		Label(func() string { return galleryText(c.Locale(), "loadingSpecBusy") }).
		Style(style.Position(style.Absolute), style.Insets(0), theme.Style(func(tok *theme.Tokens) style.Attr {
			return style.Radius(tok.Radius.Control)
		})).TabStop(false).PassThrough(true).Hidden(true)
	paintutil.BindFocusRing(progress, theme.TokensOf(), nil)
	// The progress indicator sits outside the button's lockout. Keep
	// activation keys here so Space cannot page the surrounding view.
	progress.OnKey(func(ev ui.KeyEvent) bool {
		return ev.Mods == 0 && (ev.Key == ui.KeySpace || ev.Key == ui.KeyEnter)
	})
	progress.OnFocus(func(focused bool) {
		if !focused {
			progress.Hidden(true)
		}
	})
	inView := b.InView(ui.InViewOptions{})
	available := func() bool {
		return !d.Disabled.Get() && !c.WindowHidden().Get() && c.WindowActive().Get() && inView.Get()
	}
	readers.WatchBool(func() bool { return progress.Focused() && !available() }, func(cancel, _ bool) {
		if cancel {
			progress.Hidden(true)
		}
	})
	// Returning focus while Enter is held must not start another attempt.
	b.OnKey(func(ev ui.KeyEvent) bool {
		return ev.Mods == 0 && ev.Key == ui.KeyEnter && ev.Repeat
	})
	b.OnClick(func() {
		if b.FocusVisible() && available() {
			progress.Hidden(false).Focus(ui.FocusOptions{PreventScroll: true})
		}
		job.Due.Set(c.Now().Add(1200 * time.Millisecond))
		job.Done.Set(false)
	})
	bindButtonDeadline(b, job.Due, func() {
		job.Done.Set(true)
		if progress.Focused() && available() {
			b.Focus(ui.FocusOptions{PreventScroll: true})
		}
	})
}
