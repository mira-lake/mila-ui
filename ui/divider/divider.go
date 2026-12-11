package divider

import (
	"reflect"
	"slices"

	s "github.com/egoist/mygo/style"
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
	// VariantReader optionally supplies a reactive Variant so presentation
	// changes update in place without remounting Content or Actions slots.
	VariantReader ui.Reader[Variant]
	Align         Alignment
	// AlignReader optionally supplies a reactive Alignment so alignment changes
	// update in place without remounting Content or Actions slots.
	AlignReader ui.Reader[Alignment]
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
	Text string
	// TextReader optionally supplies a reactive compact label. When set, the
	// divider stays populated and updates its text in place.
	TextReader ui.Reader[string]
	// Content builds native children synchronously in a bounded row. When set,
	// it replaces Text and TextReader. Keep interactive state and stable keys
	// with the caller; size custom children to fit the available width.
	Content func()
	// Actions builds a native action slot opposite Start or End content. With
	// Center it follows the trailing rule; content centers in the remaining
	// space. The caller owns action state, availability, sizing and execution.
	Actions func()
	// Label optionally names the separator or content group for accessibility.
	// Interactive children keep their own roles, names and focus behavior.
	Label string
}

func isNilReader[T any](r ui.Reader[T]) bool {
	if r == nil {
		return true
	}
	switch x := any(r).(type) {
	case *ui.Signal[T]:
		return x == nil
	case *ui.Memo[T]:
		return x == nil
	}
	v := reflect.ValueOf(r)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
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

type dividerSlot uint8

const (
	slotStartPad dividerSlot = iota + 1
	slotAction
	slotActionGap
	slotBefore
	slotBeforeGap
	slotContent
	slotAfterGap
	slotAfter
	slotEndPad
)

func dividerSlots(variant Variant, align Alignment, inset, hasActions bool) []dividerSlot {
	slots := make([]dividerSlot, 0, 9)
	if variant != Single {
		slots = append(slots, slotStartPad)
	}
	if hasActions && align == End {
		slots = append(slots, slotAction)
		if variant == Single {
			slots = append(slots, slotActionGap)
		}
	}
	showInset := inset && variant == Single
	if align != Start || showInset {
		slots = append(slots, slotBefore)
		if variant == Single {
			slots = append(slots, slotBeforeGap)
		}
	}
	slots = append(slots, slotContent)
	if align != End || showInset {
		if variant == Single {
			slots = append(slots, slotAfterGap)
		}
		slots = append(slots, slotAfter)
	}
	if hasActions && align != End {
		if variant == Single {
			slots = append(slots, slotActionGap)
		}
		slots = append(slots, slotAction)
	}
	if variant != Single {
		slots = append(slots, slotEndPad)
	}
	return slots
}

// Divider renders a horizontal or vertical section break following the active
// theme reactively. Plain breaks expose a nonfocusable separator unless
// Decorative is set; populated horizontal breaks expose a group so native
// controls in Content and Actions remain accessible.
func Divider(o Options) ui.Element {
	tokens := theme.TokensOf()
	edgeColor := func(t *theme.Tokens) s.Color {
		if t.HighContrast {
			return t.Border.Base
		}
		if o.Hairline {
			return t.Border.Hairline
		}
		return t.Border.Subtle
	}

	if o.Orientation == ui.Vertical {
		height := s.Fill
		if o.Length > 0 {
			height = s.Px(o.Length)
		}
		rule := ui.Box().Style(
			s.Width(theme.BorderWidthBase),
			s.Height(height),
			s.NoShrink(true),
			s.Background(func() s.Color { return edgeColor(tokens.Get()) }),
		)
		if o.Decorative {
			return rule.AccessHidden(true)
		}
		rule.Role(ui.RoleSeparator).Orientation(ui.Vertical)
		if o.Label != "" {
			rule.Label(o.Label)
		}
		return rule
	}

	hasVariantReader := !isNilReader(o.VariantReader)
	hasAlignReader := !isNilReader(o.AlignReader)
	hasTextReader := !isNilReader(o.TextReader)

	staticVariant := normalizeVariant(o.Variant)
	staticAlign := normalizeAlign(o.Align)

	currentVariant := func() Variant {
		if hasVariantReader {
			return normalizeVariant(o.VariantReader.Get())
		}
		return staticVariant
	}
	currentAlign := func() Alignment {
		if hasAlignReader {
			return normalizeAlign(o.AlignReader.Get())
		}
		return staticAlign
	}

	populated := o.Text != "" || hasTextReader || o.Content != nil || o.Actions != nil

	width := s.Fill
	if !populated && o.Length > 0 {
		width = s.Px(o.Length)
	}
	row := ui.Row().Style(
		s.Width(width),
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
	if o.Label != "" && (populated || !o.Decorative) {
		row.Label(o.Label)
	}

	row.Style(s.Dynamic(func() s.Attr {
		t := tokens.Get()
		v := currentVariant()
		edge := edgeColor(t)
		if !populated {
			switch v {
			case Double:
				return s.Of(
					s.Height(8),
					s.Background(s.Transparent),
					s.Radius(0),
					s.BorderWidth(theme.BorderWidthBase, 0),
					s.BorderColor(edge),
				)
			case Filled:
				bw := float32(0)
				bc := s.Transparent
				if t.Traits.StrokeElevation {
					bw = theme.BorderWidthBase
					bc = edge
				}
				return s.Of(
					s.Height(8),
					s.Background(t.Surface.Base),
					s.Radius(t.Radius.Small),
					s.BorderWidth(bw),
					s.BorderColor(bc),
				)
			default:
				return s.Of(
					s.Height(theme.BorderWidthBase),
					s.Background(edge),
					s.Radius(0),
					s.BorderWidth(0),
					s.BorderColor(s.Transparent),
				)
			}
		}
		switch v {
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
			bw := float32(0)
			bc := s.Transparent
			if t.Traits.StrokeElevation {
				bw = theme.BorderWidthBase
				bc = edge
			}
			return s.Of(
				s.MinHeight(32),
				s.Padding(theme.SpaceInline, 0),
				s.Background(t.Surface.Base),
				s.Radius(t.Radius.Small),
				s.BorderWidth(bw),
				s.BorderColor(bc),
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
	}))

	if !populated {
		return row
	}

	buildContent := func() {
		el := ui.Row().Key("content").Style(
			s.MinWidth(0),
			s.Shrink(1),
			s.Gap(theme.SpaceInline),
			s.Align(s.Center),
			s.FontSize(func() float32 { return tokens.Get().Typography.Caption }),
			s.TextColor(func() s.Color { return tokens.Get().Text.Muted }),
		)
		el.Children(func() {
			if o.Content != nil {
				o.Content()
			} else if hasTextReader {
				ui.Text(o.TextReader.Get).Style(
					s.MinWidth(0),
					s.FontSize(func() float32 { return tokens.Get().Typography.Caption }),
					s.SingleLine(true),
					s.Ellipsis("…"),
				)
			} else {
				ui.Text(o.Text).Style(
					s.MinWidth(0),
					s.FontSize(func() float32 { return tokens.Get().Typography.Caption }),
					s.SingleLine(true),
					s.Ellipsis("…"),
				)
			}
		})
	}

	if !hasVariantReader && !hasAlignReader {
		variant := staticVariant
		align := staticAlign
		row.Children(func() {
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
						s.Background(func() s.Color { return edgeColor(tokens.Get()) }),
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
			buildContent()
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

	// Reactive variant/alignment path reorders keyed slots via ui.For so real
	// sibling (Tab) order always matches visual order while keeping Content and
	// Actions mounted with their keyboard focus intact.
	slots := ui.NewMemoFunc(func() []dividerSlot {
		return dividerSlots(currentVariant(), currentAlign(), o.Inset, o.Actions != nil)
	}, slices.Equal)

	row.Children(func() {
		ui.For(slots, func(slot dividerSlot) dividerSlot { return slot }, func(slot dividerSlot) {
			switch slot {
			case slotStartPad:
				ui.Box().Key("start-padding").Style(s.Width(theme.SpaceControl), s.MinWidth(0), s.Shrink(1)).AccessHidden(true)
			case slotAction:
				ui.Row().Key("action").Style(s.MinWidth(0), s.NoShrink(true), s.Align(s.Center)).Children(o.Actions)
			case slotActionGap:
				ui.Box().Key("action-gap").Style(s.Width(theme.SpaceControl), s.MinWidth(0), s.Shrink(1)).AccessHidden(true)
			case slotBefore:
				ui.Box().Key("before").Style(
					s.MinWidth(0),
					s.Dynamic(func() s.Attr {
						t := tokens.Get()
						v, a := currentVariant(), currentAlign()
						var geom s.Attr
						if a == Start {
							geom = s.Of(s.Width(16), s.Basis(16), s.Grow(0), s.Shrink(1))
						} else {
							geom = s.Of(s.Width(0), s.Basis(s.Auto), s.Grow(1), s.Shrink(1))
						}
						if v == Single {
							return s.Of(geom, s.Height(theme.BorderWidthBase), s.Background(edgeColor(t)))
						}
						return s.Of(geom, s.Height(0), s.Background(s.Transparent))
					}),
				).AccessHidden(true)
			case slotBeforeGap:
				ui.Box().Key("before-gap").Style(s.Width(theme.SpaceControl), s.MinWidth(0), s.Shrink(1)).AccessHidden(true)
			case slotContent:
				buildContent()
			case slotAfterGap:
				ui.Box().Key("after-gap").Style(s.Width(theme.SpaceControl), s.MinWidth(0), s.Shrink(1)).AccessHidden(true)
			case slotAfter:
				ui.Box().Key("after").Style(
					s.MinWidth(0),
					s.Dynamic(func() s.Attr {
						t := tokens.Get()
						v, a := currentVariant(), currentAlign()
						var geom s.Attr
						if a == End {
							geom = s.Of(s.Width(16), s.Basis(16), s.Grow(0), s.Shrink(1))
						} else {
							geom = s.Of(s.Width(0), s.Basis(s.Auto), s.Grow(1), s.Shrink(1))
						}
						if v == Single {
							return s.Of(geom, s.Height(theme.BorderWidthBase), s.Background(edgeColor(t)))
						}
						return s.Of(geom, s.Height(0), s.Background(s.Transparent))
					}),
				).AccessHidden(true)
			case slotEndPad:
				ui.Box().Key("end-padding").Style(s.Width(theme.SpaceControl), s.MinWidth(0), s.Shrink(1)).AccessHidden(true)
			}
		})
	})
	return row
}
