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

// Options configures a horizontal Divider. Its zero value draws a plain hairline.
type Options struct {
	Variant Variant
	Align   Alignment
	// Text is an optional compact label. Long text is visually ellipsized;
	// its full value remains in native accessibility metadata.
	Text string
	// Content builds native children synchronously in a bounded row. When set,
	// it replaces Text. Keep interactive state and stable keys with the caller;
	// size custom children to fit the available width.
	Content func()
	// Label optionally names the separator or content group for accessibility.
	// Interactive children keep their own roles, names and focus behavior.
	Label string
}

// Divider renders a horizontal section break using the current theme. Plain
// breaks expose a nonfocusable separator; populated breaks expose a group so
// native controls in Content remain accessible. It retains no state and returns
// an element valid only for the current build. Use ui.Divider for a plain
// orientation-adaptive native rule or a vertical toolbar separator.
func Divider(c *ui.Context, o Options) ui.Element {
	t := c.Theme()
	variant := o.Variant
	if variant > Filled {
		variant = Single
	}
	align := o.Align
	if align > End {
		align = Center
	}
	populated := o.Text != "" || o.Content != nil
	row := ui.Row(c).FillWidth().MinWidth(0).Shrink(0).AlignItems(ui.Center)
	if populated {
		row.Role(ui.RoleGroup)
	} else {
		row.Role(ui.RoleSeparator).Orientation(ui.Horizontal)
	}
	if o.Label != "" {
		row.Label(o.Label)
	}
	switch variant {
	case Double:
		row.BorderWidth(1, 0).BorderColor(t.Border)
	case Filled:
		row.Background(t.Surface).Radius(theme.SpaceMicro)
	}
	if !populated {
		if variant == Single {
			return row.Height(1).Background(t.Border)
		}
		return row.Height(8)
	}
	if variant == Single {
		row.MinHeight(24).Gap(theme.SpaceControl)
	} else {
		row.MinHeight(32).Padding(theme.SpaceInline, theme.SpaceControl)
	}
	row.Children(func() {
		space := func(key string) {
			c.Key(key)
			e := ui.Box(c).Width(0).MinWidth(0).Grow(1).AccessHidden(true)
			if variant == Single {
				e.Height(1).Background(t.Border)
			}
		}
		if align != Start {
			space("before")
		}
		c.Key("content")
		ui.Row(c).MinWidth(0).Shrink(1).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
			if o.Content != nil {
				o.Content()
			} else {
				ui.Text(c, o.Text).MinWidth(0).FontSize(theme.FontCaption).
					FontWeight(500).TextColor(t.TextMuted).SingleLine().Ellipsis("…")
			}
		})
		if align != End {
			space("after")
		}
	})
	return row
}
