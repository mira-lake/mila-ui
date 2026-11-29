package segmented

import (
	"math"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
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

// Options configures a short, finite single-choice control.
// Block distributes horizontal items equally across the actual parent width.
// Vertical stacks them; IconOnly hides labels only where an Icon is available.
// OnChange observes the updated caller-owned ID after native input.
type Options struct {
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
func Segmented[T ~string](c *ui.Context, selected *T, options []SegmentOption, o Options) ui.Element {
	t := c.Theme()
	tok := theme.TokensFor(t)
	innerRadius := t.Radius
	if o.Round {
		innerRadius = o.Size.Height() / 2
	}
	group := ui.RadioGroup(c, func() {}).Label(o.Label).Column().MinWidth(0).MaxWidthPercent(100).
		Gap(0).Padding(theme.SpaceMicro).Radius(innerRadius + theme.SpaceMicro).
		Background(tok.Surface.Base).Disabled(o.Disabled).DimDisabled(false)
	groupDisabled := o.Disabled || group.IsDisabled()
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
	minWidths := owner.itemMinWidths(c, t.Font, options, o)
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	group.Children(func() {
		c.Key("choices")
		segmentedTrack(c, o).Children(func() {
			for i, option := range options {
				c.Key(option.ID)
				item := segmentedItemGeometry(choiceinput.Radio(c, selected, T(option.ID), groupDisabled || option.Disabled), o, innerRadius, minWidths[i]).
					Label(option.Label).Description(option.Description).Disabled(groupDisabled || option.Disabled).FocusRingOffset(-3)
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
			for i, option := range options {
				c.Key(option.ID)
				slot := segmentedItemGeometry(ui.Box(c), o, innerRadius, minWidths[i]).Disabled(groupDisabled || option.Disabled)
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

func segmentedTrack(c *ui.Context, o Options) ui.Element {
	track := ui.Row(c).Wrap().MinWidth(0).MaxWidthPercent(100).Gap(2).AlignItems(ui.Stretch)
	if o.Vertical {
		track.Column().NoWrap()
	}
	return track
}

func segmentedItemMetrics(size button.Size) (padding, fontSize float32) {
	switch size {
	case button.Small:
		return 6, theme.FontCaption
	case button.Large:
		return 16, theme.FontBody
	default:
		return theme.SpaceControl, theme.FontBody
	}
}

func segmentedItemGeometry(item ui.Element, o Options, radius, minWidth float32) ui.Element {
	padding, fontSize := segmentedItemMetrics(o.Size)
	item.Shrink(0).MinWidth(minWidth).MaxWidthPercent(100).MinHeight(o.Size.Height()).
		Padding(theme.SpaceMicro, padding).Radius(radius).Center().FontSize(fontSize).FontWeight(500)
	if o.Round {
		item.MinWidth(max(minWidth, o.Size.Height()+8))
	}
	if o.Block && !o.Vertical {
		item.Basis(0).Grow(1).Shrink(1)
	}
	if o.IconOnly {
		item.Padding(theme.SpaceMicro).MinWidth(o.Size.Height())
	}
	return item
}

func segmentedContent(c *ui.Context, option SegmentOption, o Options) ui.Element {
	return ui.Row(c).MinWidth(0).MaxWidthPercent(100).Gap(theme.SpaceInline).Center().AccessHidden(true).Children(func() {
		if option.Icon != nil {
			ui.Icon(c, option.Icon).Size(o.Size.IconSize(), o.Size.IconSize()).Shrink(0)
		}
		if !o.IconOnly || option.Icon == nil {
			ui.Text(c, option.Label).MinWidth(0).Shrink(1).TextAlign(ui.Center)
		}
	})
}

type segmentedMinWidthItem struct {
	label   string
	hasIcon bool
}

type segmentedMotionOwner struct {
	marker   byte
	font     string
	size     button.Size
	iconOnly bool
	vertical bool
	items    []segmentedMinWidthItem
	widths   []float32
}

func (owner *segmentedMotionOwner) itemMinWidths(c *ui.Context, font string, options []SegmentOption, o Options) []float32 {
	if len(options) == 0 {
		return nil
	}
	same := owner.font == font && owner.size == o.Size && owner.iconOnly == o.IconOnly && owner.vertical == o.Vertical && len(owner.items) == len(options) && len(owner.widths) == len(options)
	if same {
		for i, opt := range options {
			if owner.items[i].label != opt.Label || owner.items[i].hasIcon != (opt.Icon != nil) {
				same = false
				break
			}
		}
	}
	if same {
		return owner.widths
	}
	owner.font = font
	owner.size = o.Size
	owner.iconOnly = o.IconOnly
	owner.vertical = o.Vertical
	if cap(owner.items) < len(options) {
		owner.items = make([]segmentedMinWidthItem, len(options))
	} else {
		owner.items = owner.items[:len(options)]
	}
	if cap(owner.widths) < len(options) {
		owner.widths = make([]float32, len(options))
	} else {
		owner.widths = owner.widths[:len(options)]
	}
	padding, fontSize := segmentedItemMetrics(o.Size)
	for i, opt := range options {
		owner.items[i] = segmentedMinWidthItem{label: opt.Label, hasIcon: opt.Icon != nil}
		if o.Vertical || (o.IconOnly && opt.Icon != nil) || opt.Label == "" {
			owner.widths[i] = 0
			continue
		}
		wordW := segmentedWidestUnit(c, font, fontSize, opt.Label)
		if wordW <= 0 {
			owner.widths[i] = 0
			continue
		}
		minW := float32(math.Ceil(float64(wordW))) + 1 + 2*padding
		if opt.Icon != nil {
			minW += o.Size.IconSize() + theme.SpaceInline
		}
		owner.widths[i] = minW
	}
	return owner.widths
}

// segmentedWidestUnit measures the widest indivisible text unit in label so
// Latin words stay intact on wide viewports while CJK phrases still wrap
// naturally across characters in narrow containers.
func segmentedWidestUnit(c *ui.Context, font string, fontSize float32, label string) float32 {
	var widest float32
	measure := func(token string) {
		if token == "" {
			return
		}
		w, _ := c.MeasureText(0, ui.Span{Text: token, Font: font, Size: fontSize, Weight: 500})
		widest = max(widest, w)
	}
	start := -1
	for i, r := range label {
		if unicode.IsSpace(r) {
			if start >= 0 {
				measure(label[start:i])
				start = -1
			}
			continue
		}
		if isBreakableIdeograph(r) {
			if start >= 0 {
				measure(label[start:i])
				start = -1
			}
			measure(label[i : i+len(string(r))])
			continue
		}
		if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		measure(label[start:])
	}
	return widest
}

func isBreakableIdeograph(r rune) bool {
	return unicode.Is(unicode.Han, r) ||
		unicode.Is(unicode.Hiragana, r) ||
		unicode.Is(unicode.Katakana, r) ||
		unicode.Is(unicode.Hangul, r)
}

type segmentedThumbMatch struct{ owner *segmentedMotionOwner }

var segmentedSpring = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSlow, Bounce: .08}}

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
