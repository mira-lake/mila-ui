package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CompareDividerPlan holds the resolved colors and focus metrics for the
// comparison divider rail, center handle, and edge-peek tab.
type CompareDividerPlan struct {
	// LineCore is the center divider line color.
	LineCore s.Color
	// LineCase is the contrasting collar around the divider and handle.
	LineCase s.Color
	// HandleFill is the center handle surface color.
	HandleFill s.Color
	// HandleEdge is the center handle perimeter border color.
	HandleEdge s.Color
	// HandleInk is the chevron glyph color inside the center handle.
	HandleInk s.Color
	// PeekFill is the edge-peek tab surface color.
	PeekFill s.Color
	// PeekEdge is the edge-peek tab perimeter border color.
	PeekEdge s.Color
	// PeekMark is the grip bar ink inside the edge-peek tab.
	PeekMark s.Color
	// Focus holds focus ring colors and metrics with Halo cleared when the
	// appearance omits the outer high-contrast halo.
	Focus theme.FocusTokens
}

// CompareDivider resolves divider colors and focus-halo eligibility for tok.
func CompareDivider(tok *theme.Tokens, disabled bool) CompareDividerPlan {
	if tok == nil {
		return CompareDividerPlan{}
	}
	focus := tok.Focus
	if !tok.HighContrast {
		focus.Halo = s.Color{}
	}
	if disabled {
		return CompareDividerPlan{
			LineCore:   tok.Disabled.Border,
			LineCase:   tok.Disabled.Surface,
			HandleFill: tok.Disabled.Surface,
			HandleEdge: tok.Disabled.Border,
			HandleInk:  tok.Disabled.Icon,
			PeekFill:   tok.Disabled.Surface,
			PeekEdge:   tok.Disabled.Border,
			PeekMark:   tok.Disabled.Icon,
			Focus:      focus,
		}
	}

	lineCase := tok.Surface.OverlayOpaque
	handleEdge := tok.Border.Floating
	if tok.Mode == theme.AppearanceDark {
		lineCase = tok.Surface.Scrim
	} else if tok.Traits.FlatRestingSurfaces {
		lineCase = tok.Surface.Canvas
	}
	if tok.Traits.StrongBorders {
		handleEdge = tok.Border.Strong
	}

	return CompareDividerPlan{
		LineCore:   tok.Text.Primary,
		LineCase:   lineCase,
		HandleFill: tok.Surface.Overlay,
		HandleEdge: handleEdge,
		HandleInk:  tok.Text.Primary,
		PeekFill:   tok.Surface.Overlay,
		PeekEdge:   handleEdge,
		PeekMark:   tok.Text.Secondary,
		Focus:      focus,
	}
}
