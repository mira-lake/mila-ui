package inputframe

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Appearance selects the resting face of a framed input field while preserving
// focus and invalid-state feedback.
type Appearance uint8

const (
	// Outlined draws an inset surface framed by a hairline border.
	Outlined Appearance = iota
	// Filled draws a tinted surface with a quiet resting edge.
	Filled
	// Underlined draws a bottom rule and underlined focus bar.
	Underlined
	// Borderless removes the outer border, background fill, and frame focus ring.
	Borderless
)

// FieldFontSize returns the typography size paired with a control size.
func FieldFontSize(tok *theme.Tokens, size theme.ControlSize) float32 {
	if size == theme.ControlCompact || size == theme.ControlMini {
		return tok.Typography.Caption
	}
	return tok.Typography.Body
}

// FieldRadius returns the corner radius paired with a control size.
func FieldRadius(tok *theme.Tokens, size theme.ControlSize) float32 {
	if size == theme.ControlCompact || size == theme.ControlMini {
		return tok.Radius.Small
	}
	return tok.Radius.Control
}

// EffectiveControlRadius resolves the outer corner radius for a field frame,
// returning zero for underlined or borderless appearances and the pill radius
// when pill styling is enabled.
func EffectiveControlRadius(tok *theme.Tokens, size theme.ControlSize, app Appearance, pill bool) float32 {
	if app == Underlined || app == Borderless {
		return 0
	}
	if pill {
		return tok.Radius.Pill
	}
	return FieldRadius(tok, size)
}

// FieldEditorHeight returns the inner editor height inside a field frame.
func FieldEditorHeight(size theme.ControlSize, app Appearance) float32 {
	if app == Borderless {
		return size.Height()
	}
	return size.Height() - 2*theme.BorderWidthBase
}

// FieldActionGeometry returns the square side length and outer margin for an
// inline icon action button placed inside a field frame.
func FieldActionGeometry(size theme.ControlSize) (side, margin float32) {
	side, margin = size.Height()-8, 3
	if size.Height() < theme.ControlHeightSmall {
		side, margin = size.Height()-4, 1
	}
	return max(float32(16), side), margin
}

// FieldPadding returns the horizontal outer padding and internal gap for a
// field frame's content and affix rows.
func FieldPadding(size theme.ControlSize, app Appearance) (outer, gap float32) {
	outer, gap = 12, 8
	if size == theme.ControlCompact || size == theme.ControlMini {
		outer, gap = 8, 6
	}
	if app == Borderless {
		outer = 0
	}
	return outer, gap
}

// ResolveTokensColor resolves a themed style color against tok.Native when
// available, returning c unchanged otherwise.
func ResolveTokensColor(tok *theme.Tokens, c s.Color) s.Color {
	if tok != nil && tok.Native != nil && c.Themed() {
		return tok.Native.Resolve(c)
	}
	return c
}

// ResolveFontFamily returns the monospace or UI font family name from tok.
func ResolveFontFamily(tok *theme.Tokens, mono bool) string {
	if mono {
		if tok != nil {
			return tok.Typography.MonoFont
		}
		return ""
	}
	if tok != nil && tok.Native != nil {
		return tok.Native.Font
	}
	return ""
}
