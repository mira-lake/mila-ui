package codechrome

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// HeaderOptions configures a shared code surface header row.
type HeaderOptions struct {
	// Title supplies the primary header label. Nil omits the title slot.
	Title prop.Text
	// Subtitle supplies secondary trailing metadata beside the title.
	Subtitle prop.Text
	// Badge supplies an optional compact label chip (for example a language tag).
	Badge prop.Text
	// Compact selects the denser 30-DIP header geometry instead of 36 DIPs.
	Compact bool
	// NoDivider omits the bottom hairline divider.
	NoDivider bool
	// Leading renders an optional leading icon or disclosure control.
	Leading func()
	// Tools renders optional built-in toolbar controls before caller actions.
	Tools func()
	// Actions renders optional caller-provided trailing header actions.
	Actions func()
}

var headerTruncate = s.Of(
	s.MinWidth(0),
	s.SingleLine(true),
	s.Ellipsis("…"),
	s.Overflow(s.Clip),
)

// Header builds a consistent single-row header for code blocks, code editors,
// diff viewers, and reading surfaces.
func Header(o HeaderOptions) ui.Element {
	tok := theme.TokensOf()
	minH := float32(36)
	padV, padH := float32(4), float32(8)
	gap := float32(6)
	titleSize := paintutil.BodySize(tok)
	if o.Compact {
		minH = 30
		padV, padH = 3, 6
		gap = 4
		titleSize = paintutil.LabelSize(tok)
	}
	row := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(minH),
		s.Padding(padV, padH),
		s.Gap(gap),
		s.Align(s.Center),
	)
	if !o.NoDivider {
		row.Style(paintutil.HeaderDivider(tok))
	}
	row.Children(func() {
		if o.Leading != nil {
			ui.Row().Style(s.Align(s.Center), s.Gap(4), s.Shrink(0)).Children(o.Leading)
		}
		if o.Title != nil {
			titleText := o.Title
			ui.Text(titleText).
				Tooltip(titleText).
				Style(headerTruncate, titleSize, s.FontWeight(s.Medium), s.Grow(1))
		} else if o.Subtitle == nil {
			ui.Box().Style(s.Grow(1), s.MinWidth(0))
		}
		if o.Subtitle != nil {
			subText := o.Subtitle
			el := ui.Text(subText).
				Tooltip(subText).
				Style(headerTruncate, paintutil.CaptionSize(tok), paintutil.MutedText(tok))
			if o.Title == nil {
				el.Style(s.Grow(1))
			} else {
				el.Style(s.MaxWidth(140))
			}
		}
		if o.Badge != nil {
			badgeText := o.Badge
			ui.Show(func() bool { return badgeText() != "" }, func() {
				ui.Text(badgeText).Style(
					s.Shrink(0),
					s.Padding(1, 6),
					paintutil.MicroCaption(tok),
					paintutil.MicroRadius(tok),
					paintutil.SurfaceSubtle(tok),
				)
			})
		}
		if o.Tools != nil {
			ui.Row().Style(s.Gap(2), s.Align(s.Center), s.Shrink(0)).Children(o.Tools)
		}
		if o.Actions != nil {
			ui.Row().Style(s.Gap(2), s.Align(s.Center), s.Shrink(0)).Children(o.Actions)
		}
	})
	return row
}
