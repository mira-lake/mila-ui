package divider

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Variant selects the structural treatment of a Divider.
type Variant uint8

const (
	// Single draws a hairline on the open sides of the content.
	Single Variant = iota
	// Double frames the content between two horizontal hairlines.
	Double
	// Filled places the content on a quiet surface strip.
	Filled
)

// Alignment positions content along the horizontal axis, following layout direction.
type Alignment uint8

const (
	// Center centers the content between equal amounts of free space.
	Center Alignment = iota
	// Start places content at the reading start.
	Start
	// End places content at the reading end.
	End
)

// Options configures a horizontal or vertical Divider. Its zero value draws a
// plain full-width horizontal hairline.
type Options struct {
	Variant Variant
	Align   Alignment
	// Orientation defaults to ui.Horizontal. Setting ui.Vertical renders a
	// plain 1-DIP vertical separator (Text, Content, and Action are ignored).
	Orientation ui.Orientation
	// Hairline selects the lighter tok.Border.Hairline tone instead of
	// tok.Border.Subtle. High contrast promotes both to tok.Border.Base.
	Hairline bool
	// Length optionally fixes the span of a plain rule in DIPs (width when
	// horizontal, height when vertical). Values <= 0 fill available space.
	Length float32
	// Decorative hides a plain rule from accessibility trees instead of
	// exposing ui.RoleSeparator. Ignored on populated dividers.
	Decorative bool
	// Inset adds a short outer hairline beside Start or End content in the
	// Single variant. It can shrink when horizontal space runs out.
	Inset bool
	// Text is an optional compact label. Long text is visually ellipsized;
	// its full value remains in native accessibility metadata.
	Text string
	// Content builds native children synchronously in a bounded row. When set,
	// it replaces Text. Keep interactive state and stable keys with the caller;
	// size custom children to fit the available width.
	Content func()
	// Actions builds a native action slot opposite Start or End content. With
	// Center it follows the trailing rule; content centers in the remaining
	// space. The caller owns action state, availability, sizing and execution.
	Actions func()
	// Label optionally names the separator or content group for accessibility.
	// Interactive children keep their own roles, names and focus behavior.
	Label string
}

// Divider renders a horizontal or vertical section break using the current
// theme. Plain breaks expose a nonfocusable separator unless Decorative is set;
// populated horizontal breaks expose a group so native controls in Content
// remain accessible. It retains no state and returns an element valid only for
// the current build.
func Divider(c *ui.Context, o Options) ui.Element {
	tok := theme.TokensOf(c)
	edge := tok.Border.Subtle
	if o.Hairline {
		edge = tok.Border.Hairline
	}
	if tok.HighContrast {
		edge = tok.Border.Base
	}
	if o.Orientation == ui.Vertical {
		rule := ui.Box(c).Width(theme.BorderWidthBase).Shrink(0).Background(edge)
		if o.Length > 0 {
			rule.Height(o.Length)
		} else {
			rule.FillHeight()
		}
		if o.Decorative {
			return rule.AccessHidden(true)
		}
		rule.Role(ui.RoleSeparator).Orientation(ui.Vertical)
		if o.Label != "" {
			rule.Label(o.Label)
		}
		return rule
	}
	variant := o.Variant
	if variant > Filled {
		variant = Single
	}
	align := o.Align
	if align > End {
		align = Center
	}
	populated := o.Text != "" || o.Content != nil || o.Actions != nil
	row := ui.Row(c).MinWidth(0).Shrink(0).AlignItems(ui.Center)
	if !populated && o.Length > 0 {
		row.Width(o.Length)
	} else {
		row.FillWidth()
	}
	if populated {
		row.Role(ui.RoleGroup)
	} else if o.Decorative {
		row.AccessHidden(true)
	} else {
		row.Role(ui.RoleSeparator).Orientation(ui.Horizontal)
	}
	if o.Label != "" && (populated || !o.Decorative) {
		row.Label(o.Label)
	}
	switch variant {
	case Double:
		row.BorderWidth(theme.BorderWidthBase, 0).BorderColor(edge)
	case Filled:
		row.Background(tok.Surface.Base).Radius(tok.Radius.Small)
		if tok.Mode == theme.AppearanceBlack {
			row.Border(theme.BorderWidthBase, edge)
		}
	}
	if !populated {
		if variant == Single {
			return row.Height(theme.BorderWidthBase).Background(edge)
		}
		return row.Height(8)
	}
	if variant == Single {
		row.MinHeight(24)
	} else {
		row.MinHeight(32).Padding(theme.SpaceInline, 0)
	}
	row.Children(func() {
		action := func() {
			c.Key("action")
			ui.Row(c).MinWidth(0).Shrink(0).AlignItems(ui.Center).Children(o.Actions)
		}
		// Fixed gaps and padding would overflow even when the action itself fits.
		spacing := func(key string) {
			ui.Box(c.Key(key)).Width(theme.SpaceControl).MinWidth(0).Shrink(1).AccessHidden(true)
		}
		space := func(key string, outer bool) {
			c.Key(key)
			e := ui.Box(c).Width(0).MinWidth(0).Grow(1).AccessHidden(true)
			if outer {
				e.Width(16).Basis(16).Grow(0).Shrink(1)
			}
			if variant == Single {
				e.Height(theme.BorderWidthBase).Background(edge)
			}
		}
		if variant != Single {
			spacing("start-padding")
		}
		if o.Actions != nil && align == End {
			action()
			if variant == Single {
				spacing("action-gap")
			}
		}
		inset := o.Inset && variant == Single
		if align != Start || inset {
			space("before", align == Start)
			if variant == Single {
				spacing("before-gap")
			}
		}
		c.Key("content")
		ui.Row(c).MinWidth(0).Shrink(1).Gap(theme.SpaceInline).AlignItems(ui.Center).
			FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Children(func() {
			if o.Content != nil {
				o.Content()
			} else {
				ui.Text(c, o.Text).MinWidth(0).FontSize(tok.Typography.Caption).
					SingleLine().Ellipsis("…")
			}
		})
		if align != End || inset {
			if variant == Single {
				spacing("after-gap")
			}
			space("after", align == End)
		}
		if o.Actions != nil && align != End {
			if variant == Single {
				spacing("action-gap")
			}
			action()
		}
		if variant != Single {
			spacing("end-padding")
		}
	})
	return row
}
