package divider

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/prop"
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
// plain full-width horizontal hairline. Chain Label on the returned element to
// name the separator or content group for accessibility.
type Options struct {
	// Variant selects the structural treatment (Single, Double, or Filled).
	Variant Variant
	// Align positions populated horizontal content (Center, Start, or End).
	Align Alignment
	// Orientation defaults to ui.Horizontal. Setting ui.Vertical renders a
	// plain 1-DIP vertical separator (Text, Content, and Actions are ignored).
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
	Text prop.Text
	// Content builds native children synchronously in a bounded row. When set,
	// it replaces Text. Keep interactive state and stable keys with the caller;
	// size custom children to fit the available width.
	Content func()
	// Actions builds a native action slot opposite Start or End content. With
	// Center it follows the trailing rule; content centers in the remaining
	// space. The caller owns action state, availability, sizing and execution.
	Actions func()
}

func normalizeVariant(v Variant) Variant {
	if v > Filled {
		return Single
	}
	return v
}

func normalizeAlign(a Alignment) Alignment {
	if a > End {
		return Center
	}
	return a
}

func dividerEdgeColor(t *theme.Tokens, hairline bool) s.Color {
	if t.HighContrast {
		return t.Border.Base
	}
	if hairline {
		return t.Border.Hairline
	}
	return t.Border.Subtle
}

func filledDividerSurfaceAttr(t *theme.Tokens, hairline bool) s.Attr {
	bw := float32(0)
	bc := s.Transparent
	if t.Traits.StrokeElevation {
		bw = theme.BorderWidthBase
		bc = dividerEdgeColor(t, hairline)
	}
	return s.Of(
		s.Background(t.Surface.Base),
		s.Radius(t.Radius.Small),
		s.BorderWidth(bw),
		s.BorderColor(bc),
	)
}

func dividerRowAttr(variant Variant, t *theme.Tokens, hairline, populated bool) s.Attr {
	edge := dividerEdgeColor(t, hairline)
	if !populated {
		switch variant {
		case Double:
			return s.Of(
				s.Height(8),
				s.Padding(0),
				s.Background(s.Transparent),
				s.Radius(0),
				s.BorderWidth(theme.BorderWidthBase, 0),
				s.BorderColor(edge),
			)
		case Filled:
			return s.Of(
				s.Height(8),
				s.Padding(0),
				filledDividerSurfaceAttr(t, hairline),
			)
		default:
			return s.Of(
				s.Height(theme.BorderWidthBase),
				s.Padding(0),
				s.Background(edge),
				s.Radius(0),
				s.BorderWidth(0),
				s.BorderColor(s.Transparent),
			)
		}
	}
	switch variant {
	case Double:
		return s.Of(
			s.MinHeight(32),
			s.Padding(theme.SpaceInline, 0),
			s.Background(s.Transparent),
			s.Radius(0),
			s.BorderWidth(theme.BorderWidthBase, 0),
			s.BorderColor(edge),
		)
	case Filled:
		return s.Of(
			s.MinHeight(32),
			s.Padding(theme.SpaceInline, 0),
			filledDividerSurfaceAttr(t, hairline),
		)
	default:
		return s.Of(
			s.MinHeight(24),
			s.Padding(0),
			s.Background(s.Transparent),
			s.Radius(0),
			s.BorderWidth(0),
			s.BorderColor(s.Transparent),
		)
	}
}

func finitePositiveLength(v float32) bool {
	return uimath.IsFinite(float64(v)) && v > 0
}

// Divider renders a horizontal or vertical section break following the active
// theme reactively. Plain breaks expose a nonfocusable separator unless
// Decorative is set; populated horizontal breaks expose a group so native
// controls in Content and Actions remain accessible.
func Divider(o Options) ui.Element {
	if o.Orientation == ui.Vertical {
		height := s.Fill
		if finitePositiveLength(o.Length) {
			height = s.Px(o.Length)
		}
		rule := ui.Box()
		tokens := paintutil.ObserveTheme(rule)
		edgeColor := func() s.Color {
			return dividerEdgeColor(tokens.Get(), o.Hairline)
		}
		rule.Style(
			s.Width(theme.BorderWidthBase),
			s.Height(height),
			s.NoShrink(true),
			s.Background(edgeColor),
		)
		if o.Decorative {
			return rule.AccessHidden(true)
		}
		return rule.Role(ui.RoleSeparator).Orientation(ui.Vertical)
	}

	variant := normalizeVariant(o.Variant)
	align := normalizeAlign(o.Align)
	populated := o.Text != nil || o.Content != nil || o.Actions != nil
	dynamicTextOnly := o.Text != nil && o.Content == nil && o.Actions == nil

	var hasText *ui.Memo[bool]
	if dynamicTextOnly {
		hasText = ui.NewMemo(func() bool { return o.Text() != "" })
	}

	row := ui.Row()
	tokens := paintutil.ObserveTheme(row)
	edgeColor := func() s.Color {
		return dividerEdgeColor(tokens.Get(), o.Hairline)
	}

	hasFixedLength := finitePositiveLength(o.Length)
	if dynamicTextOnly && hasFixedLength {
		row.Style(s.Width(func() s.Length {
			if hasText.Get() {
				return s.Fill
			}
			return s.Px(o.Length)
		}))
	} else {
		width := s.Fill
		if !populated && hasFixedLength {
			width = s.Px(o.Length)
		}
		row.Style(s.Width(width))
	}
	row.Style(
		s.MinWidth(0),
		s.NoShrink(true),
		s.Align(s.Center),
	)
	if populated {
		row.Role(ui.RoleGroup)
	} else if o.Decorative {
		row.AccessHidden(true)
	} else {
		row.Role(ui.RoleSeparator).Orientation(ui.Horizontal)
	}

	if !populated {
		row.Style(s.Dynamic(func() s.Attr {
			return dividerRowAttr(variant, tokens.Get(), o.Hairline, false)
		}))
		return row
	}

	if dynamicTextOnly {
		row.Style(s.Dynamic(func() s.Attr {
			return dividerRowAttr(variant, tokens.Get(), o.Hairline, hasText.Get())
		}))
	} else {
		row.Style(s.Dynamic(func() s.Attr {
			return dividerRowAttr(variant, tokens.Get(), o.Hairline, true)
		}))
	}

	mountPopulatedChildren := func() {
		action := func() {
			ui.Row().Key("action").Style(s.MinWidth(0), s.NoShrink(true), s.Align(s.Center)).Children(o.Actions)
		}
		// Fixed gaps and padding would overflow even when the action itself fits.
		spacing := func(key string) {
			ui.Box().Key(key).Style(s.Width(theme.SpaceControl), s.MinWidth(0), s.Shrink(1)).AccessHidden(true)
		}
		space := func(key string, outer bool) {
			e := ui.Box().Key(key).AccessHidden(true)
			if outer {
				e.Style(s.Width(16), s.MinWidth(0), s.Basis(16), s.Grow(0), s.Shrink(1))
			} else {
				e.Style(s.Width(0), s.MinWidth(0), s.Grow(1))
			}
			if variant == Single {
				e.Style(
					s.Height(theme.BorderWidthBase),
					s.Background(edgeColor),
				)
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
		ui.Row().Key("content").Style(
			s.MinWidth(0),
			s.Shrink(1),
			s.Gap(theme.SpaceInline),
			s.Align(s.Center),
			paintutil.Caption(tokens),
		).Children(func() {
			if o.Content != nil {
				o.Content()
			} else if o.Text != nil {
				ui.Text(o.Text).Style(
					s.MinWidth(0),
					paintutil.CaptionSize(tokens),
					s.SingleLine(true),
					s.Ellipsis("…"),
				)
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
	}

	row.Children(func() {
		if dynamicTextOnly {
			ui.Show(hasText, mountPopulatedChildren)
			return
		}
		mountPopulatedChildren()
	})
	return row
}
