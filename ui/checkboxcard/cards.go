package checkboxcard

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Option describes one independent choice. IDs must be nonempty and unique
// among siblings. Labels may repeat. Checked points to the host's persistent
// value; nil displays an unchecked, unavailable choice. DisabledReason also
// disables the option and remains visible.
type Option struct {
	ID, Label, Description, Meta string
	Icon                         *ui.SVG
	Checked                      *bool
	Disabled                     bool
	DisabledReason               string
}

// Layout controls arrangement without changing checkbox semantics.
type Layout uint8

const (
	// Grid wraps flexible cards within their actual parent width.
	Grid Layout = iota
	// List stacks full-width cards with metadata after their text.
	List
)

// Options configures a named group of independent checkbox cards.
// MinCardWidth defaults to 160 DIPs; narrow parents shrink to one column.
// OnChange receives the original item ID and updated value once per native edit.
// Rendering, external value updates and changes to availability do not emit it.
type Options struct {
	Label                  string
	Layout                 Layout
	MinCardWidth           float32
	Disabled, ReduceMotion bool
	OnChange               func(id string, checked bool)
}

// CheckboxCards edits zero or more caller-owned values through CheckboxBase.
// Key the group before calling and retain each item's original ID and bool
// storage across reorder, translation and availability changes. Rendering never
// initializes, clears or normalizes host values. Every enabled card is a Tab
// stop; Space or a click anywhere on the card toggles only that card. Observe
// Options.OnChange instead of the returned layout element's Changed notice.
func CheckboxCards(c *ui.Context, options []Option, o Options) ui.Element {
	tok := theme.TokensFor(c.Theme())
	minWidth := o.MinCardWidth
	if !(minWidth > 0) || math.IsInf(float64(minWidth), 1) {
		minWidth = 160
	}
	group := ui.Column(c).Role(ui.RoleGroup).Label(o.Label).FillWidth().MinWidth(0).Gap(theme.SpaceControl)
	if o.Layout == Grid {
		group.Row().Wrap().AlignItems(ui.Stretch)
	}
	// Once a hidden layout commits, its box is empty. Settle the feedback
	// on the next build so the hidden tree stops requesting frames.
	snap := o.ReduceMotion || c.Preferences().ReduceMotion || group.LayoutBounds().W <= 0
	groupDisabled := o.Disabled || group.IsDisabled()
	return group.Children(func() {
		for _, option := range options {
			checked := option.Checked != nil && *option.Checked
			disabled := groupDisabled || option.Disabled || option.DisabledReason != "" || option.Checked == nil
			value := option.Checked
			if disabled {
				// CheckboxBase may apply input from the previous frame before
				// Disabled is set. Protect the host value on this build.
				snapshot := checked
				value = &snapshot
			}
			// IgnoreInput also releases focus if the card just became disabled.
			c.Key(option.ID)
			card := ui.CheckboxBase(c, value).Label(option.Label).
				Description(strings.Join(details(option.Description, option.Meta, option.DisabledReason), "; ")).
				Disabled(disabled).IgnoreInput(disabled).DimDisabled(false).
				Column().Gap(theme.SpaceControl).Padding(16).MinWidth(0).MaxWidthPercent(100).
				Radius(theme.RadiusCard)
			tok.ConfigureFocusRing(card, false)
			if o.Layout == List {
				card.FillWidth()
			} else {
				card.Basis(minWidth).Grow(1).Shrink(1)
			}
			if !disabled {
				card.Cursor(ui.CursorPointer)
			}
			target := float32(0)
			// Use the pre-input value. The rebuilt view sees the host's
			// decision after OnChange, including a declined edit.
			if checked {
				target = 1
			}
			progress := target
			if snap {
				card.Jump("checked", target)
			} else {
				progress = card.AnimateTo("checked", target, ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut})
			}
			base, edge := tok.Surface.Canvas, tok.Border.Control
			selectedFace, selectedEdge := tok.Selection.Surface, tok.Selection.Border
			boxFill, boxInk := tok.Action.Primary, tok.Action.OnPrimary
			mark := tok.Selection.Mark
			switch {
			case disabled:
				base, edge = tok.Disabled.Surface, tok.Disabled.Border
				selectedFace, selectedEdge = base, edge
				boxFill, boxInk = tok.Disabled.Icon, tok.Surface.Canvas
				mark = tok.Disabled.Icon
				card.TextColor(tok.Disabled.Text)
			case card.Pressed():
				base, selectedFace = tok.Surface.Pressed, tok.Selection.SurfacePressed
			case card.Hovered():
				base, selectedFace = tok.Surface.Hover, tok.Selection.SurfaceHover
			}
			card.Border(1, edge.Mix(selectedEdge, progress)).Background(base.Mix(selectedFace, progress))
			if !disabled && o.OnChange != nil {
				card.OnChange(func() { o.OnChange(option.ID, *value) })
			}
			card.Children(func() {
				c.Key("content")
				ui.Row(c).FillWidth().Grow(1).MinWidth(0).Gap(theme.SpaceControl).AlignItems(ui.Stretch).AccessHidden(true).Children(func() {
					// The mark is decoration inside the one native input. It
					// never becomes a second checkbox or another click target.
					ui.Box(c).Size(18, 18).Margin(2, 0, 0, 0).AlignSelf(ui.Start).Shrink(0).Radius(4).
						Border(1, edge.Mix(selectedEdge, progress)).
						Background(tok.Surface.Canvas.Mix(boxFill, progress)).Center().Children(func() {
						ui.Icon(c, icons.Check()).Size(14, 14).TextColor(boxInk).Opacity(progress)
					})
					if option.Icon != nil {
						ui.Icon(c, option.Icon).Size(theme.IconLarge, theme.IconLarge).Shrink(0).TextColor(tok.Text.Muted.Mix(mark, progress))
					}
					ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
						ui.Text(c, option.Label).FontSize(theme.FontBody).FontWeight(600)
						if option.Description != "" {
							ui.Text(c, option.Description).FontSize(theme.FontCaption).LineHeight(1.6).TextColor(tok.Text.Secondary)
						}
						if option.DisabledReason != "" {
							ui.Row(c).Gap(theme.SpaceMicro).AlignItems(ui.Start).Children(func() {
								ui.Icon(c, icons.Lock()).Size(12, 12).Margin(3, 0, 0, 0).Shrink(0).TextColor(tok.Text.Secondary)
								ui.Text(c, option.DisabledReason).MinWidth(0).Shrink(1).FontSize(theme.FontCaption).LineHeight(1.6).TextColor(tok.Text.Secondary)
							})
						}
						if option.Meta != "" && o.Layout != List {
							ui.Spacer(c)
							ui.Text(c, option.Meta).FontSize(theme.FontCaption).TextColor(tok.Text.Secondary).Padding(4, 0, 0, 0)
						}
					})
					if option.Meta != "" && o.Layout == List {
						ui.Text(c, option.Meta).MaxWidthPercent(30).FontSize(theme.FontCaption).TextColor(tok.Text.Secondary)
					}
				})
			})
		}
	})
}

func details(values ...string) []string {
	var result []string
	for _, value := range values {
		if value != "" {
			result = append(result, value)
		}
	}
	return result
}
