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
	c := ui.Current()
	tokens := theme.TokensOf()
	const submit, waiting, completed = "Submit", "Submitting", "Submitted"

	// Each button has its own deadline and completion flag.
	render := func(due *ui.Signal[time.Time], done *ui.Signal[bool], options button.Options) {
		busy := func() bool { return !due.Get().IsZero() && !done.Get() }
		options.Style.Variant = button.Primary
		options.Style.Busy = busy
		b := button.LoadingButton(func() string {
			if done.Get() {
				return completed
			}
			if busy() {
				return waiting
			}
			return submit
		}, options).Style(style.AlignSelf(style.Center))
		if !options.Style.IconOnly {
			// Reserve room for the longest label and the check mark.
			b.Style(style.Dynamic(func() style.Attr {
				t := c.Theme()
				font := style.Of(style.Font(t.Font), style.FontSize(tokens.Get().Typography.Body), style.FontWeight(style.Medium), style.SingleLine(true))
				width := func(text string) float32 { return c.ShapeText(text, font, 0).Width }
				slot := options.Style.Size.IconSize() + t.Space(1.5)
				base := max(width(submit), width(waiting))
				if options.Icon != nil {
					base += slot
				}
				return style.MinWidth(max(base, width(completed)+slot) + 2*(t.Space(3)+theme.BorderWidthBase))
			}))
		}
		// The example simulates a 1.2 s job. In production use the actual result.
		b.OnClick(func() {
			due.Set(c.Now().Add(1200 * time.Millisecond))
			done.Set(false)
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

	glyph := func(done *ui.Signal[bool], idle *ui.SVG) func() *ui.SVG {
		return func() *ui.SVG {
			if done.Get() {
				return icons.Check()
			}
			return idle
		}
	}
	render(model.TextDue, model.TextDone, button.Options{
		EndIcon: glyph(model.TextDone, nil),
	})
	render(model.ReplaceDue, model.ReplaceDone, button.Options{
		Icon: glyph(model.ReplaceDone, icons.Download()),
	})
	render(model.IconDue, model.IconDone, button.Options{
		Style: button.Style{IconOnly: true},
		Icon:  glyph(model.IconDone, icons.RefreshCw()),
	})
}

// Button18 demonstrates a pixel-field action button alongside motion and size variants.
//
//mila:example PixelButton-01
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

	// Motion and size variants sharing task availability
	pixelbutton.Button("Run thread", pixelbutton.Options{
		Motion: pixelbutton.Thread, // Diamond or Stars
		Icon:   icons.Sparkles,
		Style: button.Style{
			Size: button.Large, // Small, Medium, or Large
			Busy: model.Running.Get,
		},
	}).Disabled(model.Unavailable.Get).OnClick(start)
}
