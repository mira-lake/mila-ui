package helptip

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/surface"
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
type Placement = surface.Placement

const (
	// PlacementAuto opens below the trigger and flips automatically when near
	// a viewport edge.
	PlacementAuto = surface.PlacementAuto
	// PlacementBelowStart aligns the bubble below the trigger's leading edge.
	PlacementBelowStart = surface.PlacementBelowStart
	// PlacementBelowEnd aligns the bubble below the trigger's trailing edge.
	PlacementBelowEnd = surface.PlacementBelowEnd
	// PlacementAboveStart aligns the bubble above the trigger's leading edge.
	PlacementAboveStart = surface.PlacementAboveStart
	// PlacementAboveEnd aligns the bubble above the trigger's trailing edge.
	PlacementAboveEnd = surface.PlacementAboveEnd
)

func toHoverCard(p Placement) hovercard.Placement {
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
	// In read-only [TriggerHover] mode, custom Body slots must contain only
	// static visuals (such as status legends or descriptions); interactive
	// controls belong in [TriggerClick] mode.
	Body func()
}

func (sec Section) empty() bool {
	return strings.TrimSpace(sec.Heading) == "" &&
		strings.TrimSpace(sec.Markdown) == "" &&
		len(sec.Shortcuts) == 0 &&
		sec.Body == nil
}

// Action configures an optional compact link or callback button rendered in the
// footer below a hairline divider. Interactive actions are active in
// [TriggerClick] mode; in read-only [TriggerHover] mode, a non-interactive text
// caption is shown instead.
type Action struct {
	// Label is the visible link or button text.
	Label string
	// URL opens via host URL services when non-empty and OnClick is nil.
	URL string
	// OnClick runs when the action is activated in TriggerClick mode.
	OnClick func()
	// KeepOpen prevents OnClick or URL activation from closing the popover automatically.
	KeepOpen bool
}

func actionHasLabel(act *Action) bool {
	return act != nil && strings.TrimSpace(act.Label) != ""
}

// Options configures a [HelpTip] trigger button and its anchored help bubble.
// Zero values select sensible defaults (circled "?" icon, click popover,
// 264 DIP width, 360 DIP max height or 480 DIP when a footer action is present,
// 24 DIP trigger hit target).
// Optional *Func fields override their static counterparts reactively when non-nil.
type Options struct {
	Variant         Variant
	VariantFunc     func() Variant
	Trigger         TriggerMode
	TriggerFunc     func() TriggerMode
	Placement       Placement
	PlacementFunc   func() Placement
	Icon            *ui.SVG
	IconFunc        func() *ui.SVG
	Label           string
	LabelFunc       func() string
	Tooltip         string
	TooltipFunc     func() string
	Title           string
	TitleFunc       func() string
	Markdown        string
	MarkdownFunc    func() string
	Sections        []Section
	SectionsFunc    func() []Section
	Footer          *Action
	FooterFunc      func() *Action
	Width           float32
	WidthFunc       func() float32
	MaxHeight       float32
	MaxHeightFunc   func() float32
	TriggerSize     float32
	TriggerSizeFunc func() float32
	// KeepFocus prevents pointer activation from stealing keyboard focus from
	// an active editor while preserving keyboard Tab reachability to the trigger.
	KeepFocus     bool
	KeepFocusFunc func() bool
	// Open optionally binds [TriggerClick] open state to a caller-owned signal.
	// Ignored in [TriggerHover] mode (which is coordinated via [Scope]).
	Open     *ui.Signal[bool]
	OpenFunc func() *ui.Signal[bool]
	// OpenDelay sets the pointer dwell for [TriggerHover]. Zero uses
	// [hovercard.DefaultOpenDelay]. A negative duration opens immediately.
	OpenDelay     time.Duration
	OpenDelayFunc func() time.Duration
	// Scope optionally coordinates [TriggerHover] previews across sibling
	// triggers for shared warm handoff and single-open exclusion.
	Scope            *hovercard.Scope
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	// OnOpenChange reports user- or component-initiated open-state transitions
	// (click toggle, Escape/outside dismissal, disable/hide retirement,
	// mode/binding switch, or unmount). Direct host writes to Open sync state
	// silently without emitting OnOpenChange.
	OnOpenChange     func(open bool)
	OnOpenChangeFunc func() func(open bool)
}
