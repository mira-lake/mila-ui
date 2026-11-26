package helptip

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Variant selects the semantic trigger glyph and default accessible label.
// Zero value is [VariantHelp] (circled "?").
type Variant uint8

const (
	// VariantHelp renders a circular question-mark icon for general guidance
	// and keyboard shortcut cheat sheets.
	VariantHelp Variant = iota
	// VariantInfo renders a circular information icon for brief metric, field,
	// or policy explanations.
	VariantInfo
)

// TriggerMode controls how a HelpTip bubble opens.
// Zero value is [TriggerClick].
type TriggerMode uint8

const (
	// TriggerClick toggles an anchored popover on click, Enter, or Space,
	// dismissing on Escape or outside press. Recommended for most surfaces and
	// for bubbles with footer links or actions.
	TriggerClick TriggerMode = iota
	// TriggerHover opens a read-only anchored HoverCard on pointer hover or
	// keyboard focus without stealing focus or dismissing an enclosing popover.
	TriggerHover
)

// Placement selects the preferred anchor side and alignment for the help bubble.
// Zero value is [PlacementAuto].
type Placement uint8

const (
	// PlacementAuto opens below the trigger and flips automatically when near
	// a viewport edge.
	PlacementAuto Placement = iota
	// PlacementBelowStart aligns the bubble below the trigger's leading edge.
	PlacementBelowStart
	// PlacementBelowEnd aligns the bubble below the trigger's trailing edge.
	PlacementBelowEnd
	// PlacementAboveStart aligns the bubble above the trigger's leading edge.
	PlacementAboveStart
	// PlacementAboveEnd aligns the bubble above the trigger's trailing edge.
	PlacementAboveEnd
)

func (p Placement) toPopover() surface.PopoverPlacement {
	switch p {
	case PlacementBelowStart:
		return surface.PopoverBelowStart
	case PlacementBelowEnd:
		return surface.PopoverBelowEnd
	case PlacementAboveStart:
		return surface.PopoverAboveStart
	case PlacementAboveEnd:
		return surface.PopoverAboveEnd
	default:
		return surface.PopoverAuto
	}
}

func (p Placement) toHoverCard() hovercard.Placement {
	switch p {
	case PlacementBelowStart:
		return hovercard.BottomStart
	case PlacementBelowEnd:
		return hovercard.BottomEnd
	case PlacementAboveStart:
		return hovercard.TopStart
	case PlacementAboveEnd:
		return hovercard.TopEnd
	default:
		return hovercard.BottomEnd
	}
}

// ShortcutItem describes one aligned action-and-keycap row inside a [Section].
type ShortcutItem struct {
	// Label describes the action on the leading side of the row.
	Label string
	// Keys renders one or more compact keycaps via ui/shortcut.Kbd on the trailing side.
	Keys []string
	// Note optionally renders a compact textual hint on the trailing side when
	// an interaction is described in prose rather than discrete keycaps (for
	// example a leading-dot trigger or double-click hint).
	Note string
}

// Section represents one logical content group inside a HelpTip bubble.
// Consecutive non-empty sections are separated automatically by a hairline divider.
type Section struct {
	// Heading optionally labels the section (for example "Navigation").
	Heading string
	// Markdown renders lightweight inline Markdown (**strong**, *emphasis*,
	// `code`, paragraphs, "- " bullets, and "---" dividers).
	Markdown string
	// Shortcuts renders aligned label + keycap rows inside this section.
	Shortcuts []ShortcutItem
	// Body optionally builds custom MyGo elements inside this section.
	Body func()
}

func (s Section) empty() bool {
	return s.Heading == "" && s.Markdown == "" && len(s.Shortcuts) == 0 && s.Body == nil
}

// Action configures an optional compact link or callback button rendered in the
// footer below a hairline divider. Interactive actions are active in
// [TriggerClick] mode; in read-only [TriggerHover] mode, a non-interactive text
// caption is shown instead.
type Action struct {
	// Label is the visible link or button text.
	Label string
	// URL opens via native ui/link when non-empty and OnClick is nil.
	URL string
	// OnClick runs when the action is activated in TriggerClick mode.
	OnClick func()
	// KeepOpen prevents OnClick from closing the popover automatically.
	KeepOpen bool
}

// Options configures a [HelpTip] trigger button and its anchored help bubble.
// Zero values select sensible defaults (circled "?" icon, click popover,
// 264 DIP width, 360 DIP max height, 24 DIP trigger hit target).
type Options struct {
	Variant      Variant
	Trigger      TriggerMode
	Placement    Placement
	Icon         *ui.SVG
	Label        string
	Tooltip      string
	Title        string
	Markdown     string
	Sections     []Section
	Footer       *Action
	Width        float32
	MaxHeight    float32
	TriggerSize  float32
	KeepFocus    bool
	Open         *bool
	Scope        *hovercard.Scope
	Appearance   *theme.Appearance
	Disabled     bool
	ReduceMotion bool
	OnOpenChange func(open bool)
}
