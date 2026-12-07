package card

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ToolCallStyle controls how a settled resting ToolCall row frames itself.
// Running, attention, failed, action-bearing, compaction-field and expanded
// rows always retain their frame.
type ToolCallStyle uint8

const (
	// ToolCallQuiet blends settled rows into surrounding prose without a resting
	// outline. Hover or keyboard focus reveals the disclosure target.
	ToolCallQuiet ToolCallStyle = iota
	// ToolCallSoft adds a subtle surface tint and hairline. OLED keeps the face black.
	ToolCallSoft
	// ToolCallOutlined keeps a crisp resting outline around every card.
	ToolCallOutlined
)

// ToolCallDiffStats supplies read-only line addition and deletion counts
// displayed inline beside the summary text (for example "+24" or "+1 −1").
// Non-positive counts are omitted individually; a nil pointer renders nothing.
type ToolCallDiffStats struct {
	Added, Deleted int
}

// ToolCallAction describes a compact icon button revealed in place over the
// settled status-dot slot when a ToolCall header is hovered or focused (for
// example, opening a file diff or jumping to a destination workspace view).
// At rest the slot renders the normal status indicator so sibling rows keep
// one aligned status column without extra trailing chrome.
type ToolCallAction struct {
	Icon        *ui.SVG
	Label       string
	Description string
	Tooltip     string
	OnClick     func()
}

// ToolIconTone selects an opt-in category accent for resting tool-card icons.
// Set ToolCallOptions.IconTint to override the appearance tint for the category.
type ToolIconTone uint8

const (
	ToolIconNeutral ToolIconTone = iota
	ToolIconInspect
	ToolIconMutate
	ToolIconExecute
	ToolIconThink
	ToolIconTeal
	ToolIconSand
	ToolIconIndigo
	ToolIconMoss
)

// ToolIconTones returns the curated chromatic icon tones in display order.
// Hosts can pair these with ToolIconNeutral ("no tint") in settings pickers.
func ToolIconTones() []ToolIconTone {
	return []ToolIconTone{
		ToolIconInspect,
		ToolIconMutate,
		ToolIconExecute,
		ToolIconThink,
		ToolIconTeal,
		ToolIconSand,
		ToolIconIndigo,
		ToolIconMoss,
	}
}

func toolIconColorFromTokens(tok theme.Tokens, tone ToolIconTone) ui.Color {
	accent := tok.Accent
	switch tone {
	case ToolIconInspect:
		return accent.Blue.Mark
	case ToolIconMutate:
		return accent.Brand.Mark
	case ToolIconExecute:
		return accent.Green.Mark
	case ToolIconThink:
		return accent.Purple.Mark
	case ToolIconTeal:
		return accent.Teal.Mark
	case ToolIconSand:
		return accent.Amber.Mark
	case ToolIconIndigo:
		return accent.Indigo.Mark
	case ToolIconMoss:
		// Keep moss a yellow-green distinct from execution green and sand.
		return accent.Green.Mark.Mix(accent.Amber.Mark, .45)
	default:
		return ui.Color{}
	}
}

// ToolIconColor returns a theme-aware vivid (100%) base tint for a ToolIconTone.
func ToolIconColor(t *ui.Theme, tone ToolIconTone) ui.Color {
	if t == nil {
		return ui.Color{}
	}
	return toolIconColorFromTokens(theme.TokensFor(t), tone)
}

// ToolIconTint resolves the category ink against the current appearance.
func ToolIconTint(c *ui.Context, tone ToolIconTone, tint theme.Tint) ui.Color {
	return toolIconTint(theme.TokensOf(c), tone, tint)
}

func toolIconTint(tok theme.Tokens, tone ToolIconTone, tint theme.Tint) ui.Color {
	base := toolIconColorFromTokens(tok, tone)
	if base.A == 0 {
		return ui.Color{}
	}
	return tok.TintColor(base, tok.Text.Tertiary, tint)
}

var (
	toolCallHoverMotion   = ui.Animation{Duration: theme.DurationFast}
	toolCallChevronMotion = ui.Animation{Duration: theme.DurationNormal, Ease: ui.CubicBezier(.22, .68, .28, 1)}
)

type toolCallChevronState struct {
	initialized bool
}

type toolCallLocal struct {
	initialized bool
}

type toolCallSummaryExpandState struct {
	initialized         bool
	expandedView        bool
	lastExpandedSummary string
}

type toolHeadMode uint8

const (
	toolHeadCall toolHeadMode = iota
	toolHeadGroupContained
	toolHeadGroupSeparated
)

// ToolCallOptions describes a single invocation. All displayed strings are
// caller-localized. Detail and Actions build synchronously on this frame.
// Busy enables a small activity marker; Attention tints a blocking pending
// decision with warning emphasis; SoftAttention marks a deferrable or optional
// pending decision with neutral card framing, a quiet neutral status pill, and
// a subdued amber indicator dot. Succeeded presents a settled result with a
// quiet gray session dot. Status supplies its accessible description and hover
// text; CompactStatus optionally supplies a complete shorter badge label for
// narrow rows before compressing the tool title.
// HideStatusText leaves Status available to hover and assistive technology.
// NameWidth sets the preferred tool-name column in DIP (default 92). Supply
// the same width to adjacent calls to align their summaries. Narrow rows
// compress summary first, then release NameWidth padding or degrade the title
// to icon-only before truncating the status badge or elapsed readout.
// ResultMark optionally provides a 16-DIP decorative mark for a successful
// invocation, such as a segmented plan-progress ring.
// StatusIcon optionally overrides the symbol for a non-successful idle call.
// The default dots use the session idle, waiting and error appearances.
// IconColor optionally tints the leading tool icon on resting and running cards.
// Set BusyIconAccent to switch active running icons to the info accent instead;
// attention and failure states retain their status colors, RetryField keeps its
// neutral wait treatment, and expanded ToolGroup headers yield running visuals
// to their visible child rows.
// StatusColor optionally tints the status text and idle mark, for example
// for an explicit approval or denial.
// Attention and failure retain their theme colors.
// Elapsed is formatted by the caller and can be omitted while unknown.
type ToolCallOptions struct {
	Name, Summary, Status, Elapsed string
	// CompactStatus optionally provides a complete shorter status label used on
	// narrow rows when full Status would clip or crowd the header. Hover text
	// and accessible labels always retain the full Status.
	CompactStatus string
	// ExpandedSummary replaces the visible header summary while reading the detail.
	// The disclosure keeps the original summary in its accessible name.
	ExpandedSummary string
	// OnOpenSummary, when non-nil, renders the visible summary text as an
	// independently clickable, keyboard-focusable link-toned target while
	// keeping the rest of the header row as the disclosure trigger.
	OnOpenSummary func()
	// OpenSummaryLabel optionally supplies the accessible label and hover
	// tooltip for the clickable summary target when OnOpenSummary is set.
	// When empty, the visible summary text is used.
	OpenSummaryLabel string
	// DiffStats optionally displays read-only inline addition and deletion
	// counts immediately beside the summary text.
	DiffStats *ToolCallDiffStats
	// TrailingAction optionally mounts a compact icon button in place over the
	// settled status-dot slot, revealed on header hover or keyboard focus while
	// keeping resting rows aligned as a single quiet column of status dots
	// without shifting layout.
	TrailingAction *ToolCallAction
	// HeaderMetadata renders passive information before the fixed status and disclosure slots.
	HeaderMetadata         func()
	NameWidth              float32
	Icon, StatusIcon       *ui.SVG
	IconColor, StatusColor ui.Color
	IconTone               ToolIconTone
	IconTint               theme.Tint
	// BusyIconAccent switches the leading tool icon to the info running accent
	// whenever the header renders active running visuals (Busy is true, excluding
	// RetryField's neutral wait treatment and expanded ToolGroup headers whose
	// visible child rows own running chrome), overriding IconColor. When false
	// (the default), a non-zero IconColor keeps its category tint while running,
	// while monochrome icons (zero IconColor) still use the info accent.
	// Attention and Failed always retain their status tints.
	BusyIconAccent                                    bool
	Busy, Attention, SoftAttention, Failed, Succeeded bool
	HideStatusText                                    bool
	// AttentionFrame applies warning framing while preserving the header execution status.
	AttentionFrame bool
	// ActivityMarkerOnly suppresses the ordinary animated outline around a
	// running call. The status spinner still identifies the active row.
	ActivityMarkerOnly bool
	// ReduceMotion disables animated transitions on this invocation in
	// addition to the system reduce-motion preference.
	ReduceMotion bool
	// CompactionField gives the disclosure the pixel surface used for context compaction.
	CompactionField bool
	// RecapBeam gives a generating conversation recap a narrow light along the lower header edge.
	RecapBeam bool
	// RetryField paints a continuous neutral pixel sweep across the busy header.
	RetryField bool
	// Style controls resting framing for settled rows (ToolCallQuiet default).
	Style                       ToolCallStyle
	Detail, Actions, ResultMark func()
}

// ToolCall renders one disclosure row. Keep expanded with the invocation so
// streaming content and result updates preserve the reader's choice. Actions
// stay visible while folded. The caller owns execution, timing and approvals.
func ToolCall(c *ui.Context, expanded *bool, o ToolCallOptions) ui.Element {
	tok := theme.TokensOf(c)
	showingDetail := o.Detail != nil && (expanded == nil || *expanded)
	root := ui.Column(c).FillWidth().MinWidth(0).Radius(tok.Radius.Card).Role(ui.RoleGroup)
	activity := watchToolCallMotion(c, root, o.ReduceMotion)
	var fill, edge ui.Color
	switch o.Style {
	case ToolCallSoft:
		fill, edge = tok.Surface.Subtle, tok.Border.Hairline
	case ToolCallOutlined:
		edge = tok.Border.Subtle
	}
	if o.Busy || o.SoftAttention || o.Actions != nil || o.CompactionField {
		edge = tok.Border.Subtle
	}
	if o.CompactionField && fill.A == 0 {
		fill = tok.Surface.Subtle
	}
	if showingDetail {
		fill, edge = tok.Surface.Base, tok.Border.Base
	}
	attentionFrame := o.Attention || o.AttentionFrame && !o.Failed
	divider := tok.Border.Hairline
	switch {
	case attentionFrame:
		fill, edge, divider = tok.Status.Warning.Surface, tok.Status.Warning.Border, tok.Status.Warning.Border
	case o.Failed:
		fill, edge, divider = tok.Status.Danger.Surface, tok.Status.Danger.Border, tok.Status.Danger.Border
	default:
		if !showingDetail && !o.Busy && !o.SoftAttention && !o.CompactionField && o.Actions == nil && o.Detail != nil && root.Hovered() && !root.IsDisabled() {
			switch o.Style {
			case ToolCallQuiet:
				edge = tok.Border.Hairline
			case ToolCallSoft:
				edge = tok.Border.Subtle
			case ToolCallOutlined:
				edge = tok.Border.Base
			}
		}
	}
	if attentionFrame || o.Failed {
		surface := tok.Surface.Canvas
		if showingDetail {
			surface = tok.Surface.Base
		}
		fill = theme.Composite(fill, surface)
	}
	if tok.Mode == theme.AppearanceBlack {
		fill = tok.Surface.Canvas
	}
	root.Background(fill).Border(theme.BorderWidthBase, edge)
	if showingDetail {
		tok.Shadow.Subtle.Apply(root)
	}
	activeOutline := o.Busy && !o.ActivityMarkerOnly && !o.RecapBeam && !o.CompactionField && !o.RetryField
	if activeOutline && !showingDetail {
		toolCallActivity(c, root, tok, false, activity)
	} else if tok.Mode == theme.AppearanceBlack && edge.A > 0 && !attentionFrame && !o.Failed {
		state := theme.CornerBracketRest
		if showingDetail && !root.IsDisabled() {
			state = theme.CornerBracketFocus
		} else if root.Hovered() && !root.IsDisabled() {
			state = theme.CornerBracketHover
		}
		spec := tok.OLEDCornerSpec(false, state)
		root.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, spec.MidBorder).Radius(tok.Radius.Card).NoShadow()
	}
	local := ui.Local(root, "tool-call-local", func() toolCallLocal { return toolCallLocal{} })
	trigger := handlepool.Local(c, root, "trigger-handle")
	animateDetail := local.initialized && !activity.paused()
	local.initialized = true
	return root.Children(func() {
		var disclosure *bool
		if o.Detail != nil {
			disclosure = expanded
		}
		row, triggerEl := toolCallHeader(c.Key("head"), root, ui.Element{}, disclosure, o, -1, toolHeadLayout{}, tok, activity)
		// Keep the pixel field’s paint callback on the header.
		if o.RetryField || o.CompactionField {
			row = ui.Element{}
		}
		activity.observe(c, root, row)
		if disclosure != nil {
			triggerEl.Bind(trigger)
		}

		if o.Detail != nil {
			// Keep the clipped slot mounted across frames so body enters under
			// an existing parent and triggers its 160 ms reveal transition.
			detail := ui.Column(c.Key("detail")).FillWidth().MinWidth(0).Clip()
			if showingDetail {
				detail.BorderWidth(1, 0, 0, 0).BorderColor(divider).Background(tok.Surface.Inset).Padding(10, 12, 12)
				if o.Actions == nil {
					inner := theme.NestedRadius(tok.Radius.Card, theme.BorderWidthBase)
					detail.Radius(0, 0, inner, inner)
				}
				detail.Children(func() {
					body := ui.Column(c.Key("body")).FillWidth().MinWidth(0).Gap(8)
					if animateDetail {
						body.Transition(ui.ElementTransition{
							Duration: 160 * time.Millisecond,
							Ease:     ui.CubicBezier(.22, .68, .28, 1),
							Enter:    &ui.Motion{Y: -3, Opacity: .25},
						})
					}
					body.Children(o.Detail)
				})
				if disclosure != nil {
					c.OnShortcut(0, ui.KeyEscape, func() { *expanded = false; trigger.Focus(c) })
				}
			}
		}
		if o.Actions != nil {
			c.Key("actions")
			inner := theme.NestedRadius(tok.Radius.Card, theme.BorderWidthBase)
			actions := ui.Row(c).FillWidth().Wrap().Justify(ui.End).Gap(6).Radius(0, 0, inner, inner)
			if showingDetail {
				actions.BorderWidth(1, 0, 0, 0).BorderColor(divider).Padding(8, 12, 10)
			} else {
				actions.Padding(4, 10, 8)
			}
			actions.Children(o.Actions)
		}
	})
}
