package segmented

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SegmentOption is one exclusive choice. IDs must be nonempty and unique;
// Label is required, including for icon-only choices.
type SegmentOption struct {
	ID, Label, Description string
	Icon                   *ui.SVG
	Disabled               bool
}

// SegmentedOptions configures a short, finite single-choice control.
// Block distributes horizontal items equally across the actual parent width.
// Vertical stacks them; IconOnly hides labels only where an Icon is available.
// OnChange observes the updated caller-owned ID after native input.
type SegmentedOptions struct {
	Label        string
	Size         button.Size
	Block        bool
	Vertical     bool
	Round        bool
	IconOnly     bool
	Disabled     bool
	ReduceMotion bool
	OnChange     func(id string)
}

// Segmented selects an original ID using the same native radio primitives as
// MyGo SegmentedBase. Keep selected non-nil on the window model, and key the
// group before calling. Unknown, removed and disabled values are preserved;
// neither rendering nor reordering invents a replacement selection.
// Long labels wrap within items; natural-width horizontal tracks can wrap.
func Segmented[T ~string](c *ui.Context, selected *T, options []SegmentOption, o SegmentedOptions) ui.Element {
	t := c.Theme()
	tok := theme.TokensFor(t)
	innerRadius := t.Radius
	if o.Round {
		innerRadius = o.Size.Height() / 2
	}
	group := ui.RadioGroup(c, func() {}).Label(o.Label).Column().MinWidth(0).MaxWidthPercent(100).
		Gap(0).Padding(theme.SpaceMicro).Radius(innerRadius + theme.SpaceMicro).
		Background(tok.Surface.Base).Disabled(o.Disabled).DimDisabled(false)
	black := tok.Mode == theme.AppearanceBlack
	if black || tok.HighContrast {
		group.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Stroke(r, tok.Border.Control, innerRadius+theme.SpaceMicro, 1)
		})
	}
	orientation := ui.Horizontal
	if o.Vertical {
		orientation = ui.Vertical
	}
	group.FocusGroup(orientation).Orientation(orientation)
	if o.Block {
		group.FillWidth()
	}
	owner := ui.Local(group, "mila-segmented-motion", func() segmentedMotionOwner { return segmentedMotionOwner{} })
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	group.Children(func() {
		c.Key("choices")
		segmentedTrack(c, o).Children(func() {
			for _, option := range options {
				binding := selected
				if option.Disabled {
					// RadioBase processes queued input before the item's
					// Disabled option is applied. Isolate that input from
					// the host while still showing its current selection.
					snapshot := *selected
					binding = &snapshot
				}
				c.Key(option.ID)
				item := segmentedItemGeometry(ui.RadioBase(c, binding, T(option.ID)), o, innerRadius).
					Label(option.Label).Description(option.Description).Disabled(o.Disabled || option.Disabled).FocusRingOffset(-3)
				if o.IconOnly {
					item.Tooltip(option.Label)
				}
				tok.ConfigureFocusRing(item, false).FocusRingOffset(-3)
				item.TextColor(tok.Text.Muted)
				if string(*selected) == option.ID {
					item.TextColor(tok.Text.Primary)
				} else if !black && !item.IsDisabled() && item.Hovered() {
					item.Background(tok.Surface.Hover)
				}
				if !item.IsDisabled() {
					item.Cursor(ui.CursorPointer)
					if black && (item.Hovered() || item.Pressed()) {
						item.TextColor(tok.Text.Primary).DrawOver(func(p *ui.Painter, r ui.Rect) {
							p.Fill(ui.Rect{X: r.X + 8, Y: r.Y + r.H - 3, W: max(0, r.W-16), H: 1}, tok.Border.Strong, 0)
						})
					} else if item.Pressed() {
						item.TextColor(tok.Text.Primary).Background(tok.Surface.Pressed)
					}
				}
				if o.OnChange != nil {
					item.OnChange(func() { o.OnChange(string(*selected)) })
				}
				item.Children(func() { segmentedContent(c, option, o) })
			}
		})
		// A noninteractive underlay gives the native matched face its target box.
		// The real radios paint above the entire underlay, so a moving opaque
		// face never covers a neighboring label. Both layers share geometry.
		c.Key("underlay")
		track := segmentedTrack(c, o).Absolute().Top(theme.SpaceMicro).Left(theme.SpaceMicro).Right(theme.SpaceMicro).Bottom(theme.SpaceMicro).ZIndex(-1).AccessHidden(true).HitTest(segmentedDecorationHitTest)
		track.Children(func() {
			for _, option := range options {
				c.Key(option.ID)
				slot := segmentedItemGeometry(ui.Box(c), o, innerRadius).Disabled(o.Disabled || option.Disabled)
				slot.Children(func() {
					if string(*selected) == option.ID {
						segmentedThumb(c, owner, innerRadius, reduced, tok)
					}
					segmentedContent(c, option, o).Opacity(0)
				})
			}
		})
	})
	return group
}

func segmentedTrack(c *ui.Context, o SegmentedOptions) ui.Element {
	track := ui.Row(c).Wrap().MinWidth(0).MaxWidthPercent(100).Gap(2).AlignItems(ui.Stretch)
	if o.Vertical {
		track.Column().NoWrap()
	}
	return track
}

func segmentedItemGeometry(item ui.Element, o SegmentedOptions, radius float32) ui.Element {
	padding := theme.SpaceControl
	switch o.Size {
	case button.Small:
		padding = 8
	case button.Large:
		padding = 16
	}
	item.Shrink(0).MinWidth(0).MaxWidthPercent(100).MinHeight(o.Size.Height()).
		Padding(theme.SpaceMicro, padding).Radius(radius).Center().FontSize(theme.FontBody).FontWeight(500)
	if o.Round {
		item.MinWidth(o.Size.Height() + 8)
	}
	if o.Block && !o.Vertical {
		item.Basis(0).Grow(1).Shrink(1)
	}
	if o.IconOnly {
		item.Padding(theme.SpaceMicro).MinWidth(o.Size.Height())
	}
	return item
}

func segmentedContent(c *ui.Context, option SegmentOption, o SegmentedOptions) ui.Element {
	return ui.Row(c).MinWidth(0).MaxWidthPercent(100).Gap(theme.SpaceInline).Center().AccessHidden(true).Children(func() {
		if option.Icon != nil {
			ui.Icon(c, option.Icon).Size(o.Size.IconSize(), o.Size.IconSize()).Shrink(0)
		}
		if !o.IconOnly || option.Icon == nil {
			ui.Text(c, option.Label).MinWidth(0).Shrink(1).TextAlign(ui.Center)
		}
	})
}

type segmentedMotionOwner struct{ marker byte }
type segmentedThumbMatch struct{ owner *segmentedMotionOwner }

var segmentedSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: .08}}

func segmentedThumb(c *ui.Context, owner *segmentedMotionOwner, radius float32, reduced bool, tok theme.Tokens) {
	// The moving thumb is opaque so its face stays legible over the track.
	face := theme.Composite(tok.Selection.Surface, tok.Surface.Base)
	c.Key("selected-face")
	thumb := ui.Box(c).Absolute().Top(0).Right(0).Bottom(0).Left(0).
		Radius(radius).Background(face).Border(1, tok.Selection.Border).
		AccessHidden(true).HitTest(segmentedDecorationHitTest)
	if tok.Mode == theme.AppearanceLight {
		tok.Shadow.Subtle.Apply(thumb)
	}
	transition := ui.ElementTransition{Match: segmentedThumbMatch{owner}, Animation: &segmentedSpring}
	if reduced {
		transition.Animation = nil
		transition.Duration = -1
	}
	thumb.Transition(transition)
}

func segmentedDecorationHitTest(float32, float32, ui.Rect) bool { return false }
