package buttonexamples

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/pixelbutton"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// LoadingModel holds independent deadlines and completion flags for Button08.
type LoadingModel struct {
	TextDue     *ui.Signal[time.Time]
	TextDone    *ui.Signal[bool]
	ReplaceDue  *ui.Signal[time.Time]
	ReplaceDone *ui.Signal[bool]
	IconDue     *ui.Signal[time.Time]
	IconDone    *ui.Signal[bool]
}

// PixelModel holds host-owned job state for Button18.
type PixelModel struct {
	Done        *ui.Signal[bool]
	Running     *ui.Signal[bool]
	Unavailable *ui.Signal[bool]
}

// Button08 demonstrates text, leading-icon, and icon-only loading buttons with independent deadlines.
//
//mila:example Button-08
func Button08(model *LoadingModel) {
	// Text
	{
		// Keep each deadline in a host signal initialized with ui.NewSignal(time.Time{}).
		c := ui.Current()
		due, done := model.TextDue, model.TextDone
		const label, completed = "Submit", "Submitted"
		options := button.Options{
			Style: button.Style{
				Variant: button.Primary,
				Busy:    func() bool { return !due.Get().IsZero() && !done.Get() },
			},
			EndIcon: func() *ui.SVG {
				if done.Get() {
					return icons.Check()
				}
				return nil
			},
		}
		b := button.LoadingButton(func() string {
			if done.Get() {
				return completed
			}
			return label
		}, options).Style(style.AlignSelf(style.Center))
		b.Style(style.Dynamic(func() style.Attr {
			t := c.Theme()
			w := c.ShapeText(completed, style.Of(style.Font(t.Font), style.FontSize(t.FontSize), style.FontWeight(style.Medium)), 0).Width
			return style.MinWidth(w + options.Style.Size.IconSize() + theme.SpaceInline + 2*t.Space(3) + 2)
		}))
		// The example simulates a 1.2 s job. In production use the actual result.
		b.OnClick(func() {
			done.Set(false)
			due.Set(c.Now().Add(1200 * time.Millisecond))
		})
		visible, hidden := b.InView(ui.InViewOptions{}), c.WindowHidden()
		ui.Watch(func() time.Time {
			if hidden.Get() || !visible.Get() {
				return time.Time{}
			}
			return due.Get()
		}, func(at, _ time.Time) {
			if at.IsZero() {
				return
			}
			remaining := at.Sub(c.Now())
			if remaining <= 0 {
				done.Set(true)
				return
			}
			ui.OnCleanup(c.After(remaining, func() {
				if due.Peek() == at && visible.Peek() && !hidden.Peek() {
					done.Set(true)
				}
			}))
		})
	}

	// Leading icon
	{
		// Keep each deadline in a host signal initialized with ui.NewSignal(time.Time{}).
		c := ui.Current()
		due, done := model.ReplaceDue, model.ReplaceDone
		const label, completed = "Submit", "Submitted"
		options := button.Options{
			Style: button.Style{
				Variant: button.Primary,
				Busy:    func() bool { return !due.Get().IsZero() && !done.Get() },
			},
			Icon: func() *ui.SVG {
				if done.Get() {
					return icons.Check()
				}
				return icons.Download()
			},
		}
		b := button.LoadingButton(func() string {
			if done.Get() {
				return completed
			}
			return label
		}, options).Style(style.AlignSelf(style.Center))
		b.Style(style.Dynamic(func() style.Attr {
			t := c.Theme()
			w := c.ShapeText(completed, style.Of(style.Font(t.Font), style.FontSize(t.FontSize), style.FontWeight(style.Medium)), 0).Width
			return style.MinWidth(w + options.Style.Size.IconSize() + theme.SpaceInline + 2*t.Space(3) + 2)
		}))
		// The example simulates a 1.2 s job. In production use the actual result.
		b.OnClick(func() {
			done.Set(false)
			due.Set(c.Now().Add(1200 * time.Millisecond))
		})
		visible, hidden := b.InView(ui.InViewOptions{}), c.WindowHidden()
		ui.Watch(func() time.Time {
			if hidden.Get() || !visible.Get() {
				return time.Time{}
			}
			return due.Get()
		}, func(at, _ time.Time) {
			if at.IsZero() {
				return
			}
			remaining := at.Sub(c.Now())
			if remaining <= 0 {
				done.Set(true)
				return
			}
			ui.OnCleanup(c.After(remaining, func() {
				if due.Peek() == at && visible.Peek() && !hidden.Peek() {
					done.Set(true)
				}
			}))
		})
	}

	// Icon only
	{
		// Keep each deadline in a host signal initialized with ui.NewSignal(time.Time{}).
		c := ui.Current()
		due, done := model.IconDue, model.IconDone
		const label, completed = "Submit", "Submitted"
		options := button.Options{
			Style: button.Style{
				Variant:  button.Primary,
				IconOnly: true,
				Busy:     func() bool { return !due.Get().IsZero() && !done.Get() },
			},
			Icon: func() *ui.SVG {
				if done.Get() {
					return icons.Check()
				}
				return icons.RefreshCw()
			},
		}
		b := button.LoadingButton(func() string {
			if done.Get() {
				return completed
			}
			return label
		}, options).Style(style.AlignSelf(style.Center))
		// The example simulates a 1.2 s job. In production use the actual result.
		b.OnClick(func() {
			done.Set(false)
			due.Set(c.Now().Add(1200 * time.Millisecond))
		})
		visible, hidden := b.InView(ui.InViewOptions{}), c.WindowHidden()
		ui.Watch(func() time.Time {
			if hidden.Get() || !visible.Get() {
				return time.Time{}
			}
			return due.Get()
		}, func(at, _ time.Time) {
			if at.IsZero() {
				return
			}
			remaining := at.Sub(c.Now())
			if remaining <= 0 {
				done.Set(true)
				return
			}
			ui.OnCleanup(c.After(remaining, func() {
				if due.Peek() == at && visible.Peek() && !hidden.Peek() {
					done.Set(true)
				}
			}))
		})
	}
}

// Button18 demonstrates a pixel-field action button alongside motion and size variants.
//
//mila:example Button-18
func Button18(model *PixelModel, start func()) {
	// Primary pixel field action; the host owns the job and its result.
	pixelbutton.Button(func() string {
		if model.Done.Get() {
			return "Summary ready"
		}
		return "Generate summary"
	}, pixelbutton.Options{
		Icon: func() *ui.SVG {
			if model.Done.Get() {
				return icons.Check()
			}
			return icons.Sparkles()
		},
		Style: button.Style{
			Size: button.Small,
			Busy: model.Running.Get,
		},
	}).Disabled(model.Unavailable.Get).Style(style.MinWidth(156)).OnClick(start)

	// Motion and size variants
	pixelbutton.Button("Run thread", pixelbutton.Options{
		Motion: pixelbutton.Thread, // Diamond or Stars
		Icon:   icons.Sparkles,
		Style:  button.Style{Size: button.Large}, // Small, Medium, or Large
	}).OnClick(start)
}
