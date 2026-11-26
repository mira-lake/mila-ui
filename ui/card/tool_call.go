package card

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/status"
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

// ToolCallAction describes a permanently mounted compact icon button placed at
// the trailing edge of a ToolCall header behind a subtle divider (for example,
// opening a file diff or jumping to a destination workspace view).
type ToolCallAction struct {
	Icon        *ui.SVG
	Label       string
	Description string
	Tooltip     string
	OnClick     func()
}

// ToolIconTone selects an opt-in category accent for resting tool-card icons.
// Pass ToolIconTint(c.Theme(), tone, intensity) or ToolIconColor(c.Theme(), tone)
// to ToolCallOptions.IconColor when the host enables icon tinting, or leave
// IconColor zero for monochrome resting icons.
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

// ToolIconColor returns a theme-aware vivid (100%) base tint for a ToolIconTone.
// ToolCall renders resting IconColor directly so ToolIconTint controls the
// final strength from quiet (20%) through balanced (60%) to vivid (100%)
// without double damping, while running, attention and failed states retain
// their semantic colors.
func ToolIconColor(t *ui.Theme, tone ToolIconTone) ui.Color {
	if t == nil {
		return ui.Color{}
	}
	accent := theme.TokensFor(t).Accent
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

// ToolIconTint scales a curated semantic tone by intensity in [0, 1], blending
// from Theme.TextMuted toward ToolIconColor(t, tone). Values <= 0 return the
// zero monochrome color; values >= 1 return ToolIconColor(t, tone).
func ToolIconTint(t *ui.Theme, tone ToolIconTone, intensity float32) ui.Color {
	if t == nil || !(intensity > 0) {
		return ui.Color{}
	}
	base := ToolIconColor(t, tone)
	if base.A == 0 {
		return ui.Color{}
	}
	if intensity >= 1 {
		return base
	}
	return t.TextMuted.Mix(base, intensity)
}

var (
	toolCallHoverMotion   = ui.Animation{Duration: 120 * time.Millisecond}
	toolCallChevronMotion = ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.CubicBezier(.22, .68, .28, 1)}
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
	// TrailingAction optionally mounts a permanent compact icon button at the
	// trailing edge of the header behind a subtle divider, without shifting
	// layout on hover.
	TrailingAction         *ToolCallAction
	NameWidth              float32
	Icon, StatusIcon       *ui.SVG
	IconColor, StatusColor ui.Color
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
	// PixelOutline selects RetryField for callers using the earlier preview.
	// Deprecated: use RetryField.
	PixelOutline bool
	// Style controls resting framing for settled rows (ToolCallQuiet default).
	Style                       ToolCallStyle
	Detail, Actions, ResultMark func()
}

// ToolCall renders one disclosure row. Keep expanded with the invocation so
// streaming content and result updates preserve the reader's choice. Actions
// stay visible while folded. The caller owns execution, timing and approvals.
func ToolCall(c *ui.Context, expanded *bool, o ToolCallOptions) ui.Element {
	tok := theme.TokensFor(c.Theme())
	showingDetail := o.Detail != nil && (expanded == nil || *expanded)
	root := ui.Column(c).FillWidth().MinWidth(0).Radius(theme.RadiusCard).Role(ui.RoleGroup)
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
	divider := tok.Border.Hairline
	switch {
	case o.Attention:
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
	if tok.Mode == theme.AppearanceBlack {
		fill = tok.Surface.Canvas
	}
	root.Background(fill).Border(theme.BorderWidthBase, edge)
	if showingDetail {
		tok.Shadow.Subtle.Apply(root)
	}
	activeOutline := o.Busy && !o.ActivityMarkerOnly && !o.RecapBeam && !o.CompactionField && !o.RetryField && !o.PixelOutline
	if activeOutline && !showingDetail {
		toolCallActivity(c, root, tok, false, o.ReduceMotion)
	} else if tok.Mode == theme.AppearanceBlack && edge.A > 0 && !o.Attention && !o.Failed {
		state := theme.CornerBracketRest
		if showingDetail && !root.IsDisabled() {
			state = theme.CornerBracketFocus
		} else if root.Hovered() && !root.IsDisabled() {
			state = theme.CornerBracketHover
		}
		spec := tok.OLEDCornerSpec(false, state)
		root.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, spec.MidBorder).Radius(theme.RadiusCard).NoShadow()
	}
	local := ui.Local(root, "tool-call-local", func() toolCallLocal { return toolCallLocal{} })
	trigger := handlepool.Local(c, root, "trigger-handle")
	animateDetail := local.initialized && !o.ReduceMotion && !c.Preferences().ReduceMotion && !c.WindowHidden() && c.WindowActive()
	local.initialized = true
	return root.Children(func() {
		var disclosure *bool
		if o.Detail != nil {
			disclosure = expanded
		}
		_, triggerEl := toolCallHeaderWithTrailing(c.Key("head"), root, disclosure, o, -1, "", nil, toolHeadCall, true, false, tok)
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
					inner := max(float32(0), theme.RadiusCard-1)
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
			inner := max(float32(0), theme.RadiusCard-1)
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

// ToolCallHeader builds the shared single-line tool heading for hosts that
// compose their own body or adjacent action. A non-nil expanded value enables
// disclosure. The returned element can be bound for keyboard focus when
// TrailingAction is nil.
func ToolCallHeader(c *ui.Context, expanded *bool, o ToolCallOptions) ui.Element {
	openness := float32(-1)
	if expanded == nil {
		openness = 0
	}
	box, _ := toolCallHeaderWithTrailing(c, ui.Element{}, expanded, o, openness, "", nil, toolHeadCall, false, false, theme.TokensFor(c.Theme()))
	return box
}

func toolCallHeaderWithTrailing(c *ui.Context, stateOwner ui.Element, expanded *bool, o ToolCallOptions, openness float32, failureText string, filters func(), mode toolHeadMode, alwaysWrap, suppressBusyVisual bool, tok theme.Tokens) (ui.Element, ui.Element) {
	hasTrailing := mode == toolHeadCall && o.TrailingAction != nil && o.TrailingAction.OnClick != nil && o.TrailingAction.Icon != nil
	if !hasTrailing && !alwaysWrap {
		return toolCallHeader(c, stateOwner, ui.Element{}, expanded, o, openness, failureText, filters, mode, false, false, suppressBusyVisual, tok)
	}
	visualBusy := o.Busy && !suppressBusyVisual
	showingDetail := (expanded == nil && o.Detail != nil) || (expanded != nil && *expanded)
	retry := o.RetryField || o.PixelOutline
	row := ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center)
	if stateOwner == (ui.Element{}) {
		stateOwner = row
	}
	if visualBusy && showingDetail && !o.ActivityMarkerOnly && !o.RecapBeam && !o.CompactionField && !retry {
		toolCallActivity(c, row, tok, true, o.ReduceMotion)
	}
	var trigger ui.Element
	row.Children(func() {
		var mainBox ui.Element
		mainBox, trigger = toolCallHeader(c.Key("main"), stateOwner, row, expanded, o, openness, failureText, filters, mode, hasTrailing, true, suppressBusyVisual, tok)
		mainBox.Basis(0).Grow(1).MinWidth(0)
		if !hasTrailing {
			return
		}
		ui.Box(c.Key("tail-divider")).Width(1).Height(12).Shrink(0).Background(tok.Border.Hairline)
		ui.Row(c.Key("tail-wrap")).Padding(0, 4, 0, 2).Shrink(0).AlignItems(ui.Center).Children(func() {
			a := o.TrailingAction
			tip := a.Tooltip
			if tip == "" {
				tip = a.Label
			}
			act := ui.ButtonBase(c.Key("trailing-action")).Size(26, 26).Shrink(0).Center().Cursor(ui.CursorPointer).
				Label(a.Label).Description(a.Description).Tooltip(tip)
			tok.ConfigureFocusRing(act, false).FocusRingOffset(-2)
			ink := tok.Text.Tertiary
			if !act.IsDisabled() && (act.Hovered() || act.Pressed()) {
				tok.ApplyInteractive(act, false, act.Hovered(), act.Pressed()).BorderWidth(0)
				ink = tok.Action.OnGhost
			}
			act.Radius(5)
			act.Children(func() { ui.Icon(c, a.Icon).Size(14, 14).TextColor(ink).AccessHidden(true) })
			act.OnClick(a.OnClick)
		})
	})
	return row, trigger
}

func toolCallHeader(c *ui.Context, stateOwner, viewOwner ui.Element, expanded *bool, o ToolCallOptions, openness float32, failureText string, filters func(), mode toolHeadMode, hasTrailing, activityOnParent, suppressBusyVisual bool, tok theme.Tokens) (ui.Element, ui.Element) {
	isGroup := mode != toolHeadCall
	visualBusy := o.Busy && !suppressBusyVisual
	black := tok.Mode == theme.AppearanceBlack
	showingDetail := (expanded == nil && o.Detail != nil) || (expanded != nil && *expanded)
	tone := tok.Status.Neutral
	switch {
	case o.Failed:
		tone = tok.Status.Danger
	case o.Attention:
		tone = tok.Status.Warning
	case o.StatusColor.A != 0:
		tone = theme.ToneFromSeed(o.StatusColor, tok.Mode, tok.HighContrast)
	}
	useExternalOpenness := openness >= 0
	expandedView := (useExternalOpenness && openness > .5) || (!useExternalOpenness && showingDetail)
	summary := o.Summary
	if o.ExpandedSummary != "" && expandedView {
		summary = o.ExpandedSummary
	}
	interactiveSummary := !isGroup && filters == nil && o.OnOpenSummary != nil && summary != ""
	disclose := expanded != nil
	splitLayer := filters != nil || (disclose && interactiveSummary)
	var box, face, head ui.Element
	if splitLayer {
		// Interactive children (group filters or clickable summary target) and the
		// disclosure are keyboard siblings. Passive header text and spare space
		// pass through to the full-row disclosure underneath.
		box = ui.Grid(c).Columns(1).FillWidth().MinWidth(0).Children(func() {
			head = ui.CollapsibleBase(c.Key("disclose"), expanded).Trigger.ColumnStart(1).RowStart(1)
			face = ui.Row(c.Key("content")).ColumnStart(1).RowStart(1).HitTest(filterStripHitTest)
		})
	} else if disclose {
		head = ui.CollapsibleBase(c, expanded).Trigger
		face = head
		box = head
	} else {
		head = ui.Row(c)
		face = head
		box = head
	}
	if disclose {
		openTarget := float32(0)
		if *expanded {
			openTarget = 1
		}
		head.Jump("open", openTarget)
		head.Cursor(ui.CursorPointer)
		tok.ConfigureFocusRing(head, false).FocusRingOffset(-max(tok.Focus.Width, 2) - 2)
		if !o.ReduceMotion && !c.Preferences().ReduceMotion {
			head.Transition(ui.ElementTransition{Colors: true, Animation: &toolCallHoverMotion})
		}
	}
	// When the caller did not supply an external disclosure progress (e.g.
	// single ToolCall), animate only chevron rotation after the initial build so
	// resting cards never request extra frames.
	if !useExternalOpenness {
		target := float32(0)
		if expanded != nil && *expanded {
			target = 1
		}
		st := ui.Local(head, "chevron-motion", func() toolCallChevronState { return toolCallChevronState{} })
		if !st.initialized || o.ReduceMotion || c.Preferences().ReduceMotion || c.WindowHidden() || !c.WindowActive() {
			st.initialized = true
			openness = head.Jump("chevron", target)
		} else {
			openness = head.AnimateTo("chevron", target, toolCallChevronMotion)
		}
	}
	statusLabel := o.Status
	if statusLabel == "" && !visualBusy && !o.Attention && !o.SoftAttention && !o.Succeeded && !o.Failed && o.StatusIcon == nil && o.StatusColor.A == 0 {
		statusLabel = status.SessionStatusText(c, status.SessionUnknown)
	}
	hovered := disclose && !head.IsDisabled() && head.Hovered()
	accessibleSummary := o.Summary
	if !disclose && summary != "" {
		accessibleSummary = summary
	}
	fullSummary := accessibleSummary
	if failureText != "" {
		if fullSummary != "" {
			fullSummary += " · " + failureText
		} else {
			fullSummary = failureText
		}
	}
	head.Label(strings.TrimSpace(strings.Join([]string{o.Name, fullSummary, statusLabel, o.Elapsed}, " ")))
	innerRadius := theme.RadiusCard - 1
	switch {
	case mode == toolHeadGroupContained && openness > 0:
		head.Radius(innerRadius, innerRadius, 0, 0)
		face.Radius(innerRadius, innerRadius, 0, 0)
	case mode == toolHeadGroupContained:
		head.Radius(innerRadius)
		face.Radius(innerRadius)
	case mode == toolHeadCall && hasTrailing && showingDetail:
		head.Radius(innerRadius, 0, 0, 0)
		face.Radius(innerRadius, 0, 0, 0)
	case mode == toolHeadCall && hasTrailing:
		head.Radius(innerRadius, 0, 0, innerRadius)
		face.Radius(innerRadius, 0, 0, innerRadius)
	case mode == toolHeadCall && showingDetail:
		head.Radius(innerRadius, innerRadius, 0, 0)
		face.Radius(innerRadius, innerRadius, 0, 0)
	default:
		head.Radius(innerRadius)
		face.Radius(innerRadius)
	}
	face.FillWidth().MinWidth(0).MinHeight(30).Padding(4, 8).PaddingStart(10).Gap(6).AlignItems(ui.Center)
	if black && disclose {
		// Mark the active heading, including when its card encloses an open detail.
		// A short leading stroke stays distinct from the perimeter of the whole card.
		head.FocusRing(false)
		if hovered || head.FocusVisible() {
			ink, width := tok.Border.Strong, theme.BorderWidthBase
			if head.FocusVisible() {
				ink, width = tok.Focus.Ring, max(theme.BorderWidthStrong, tok.Focus.Width)
			}
			head.Children(func() {
				ui.Box(c.Key("heading-mark")).Absolute().Start(4).Top(5).Bottom(5).Width(width).
					Background(ink).Radius(1).PassThrough().AccessHidden(true)
			})
		}
	} else if hovered {
		head.Background(tok.Surface.Hover)
	}
	retry := o.RetryField || o.PixelOutline
	switch {
	case o.RecapBeam && visualBusy:
		toolCallRecapBeam(c, head, tok, o.ReduceMotion)
	case retry && visualBusy:
		button.RetryFieldWithMotion(c, head, o.ReduceMotion)
	case o.CompactionField && !retry:
		button.SummaryFieldWithMotion(c, head, visualBusy, o.ReduceMotion)
	case visualBusy && showingDetail && !o.ActivityMarkerOnly && !hasTrailing && !activityOnParent:
		toolCallActivity(c, head, tok, true, o.ReduceMotion)
	}
	iconInk, nameInk, chevronInk := tok.Text.Tertiary, tok.Text.Secondary, tok.Text.Muted
	if hovered || showingDetail {
		iconInk, nameInk, chevronInk = tok.Text.Secondary, tok.Text.Primary, tok.Text.Secondary
	}
	if o.IconColor.A != 0 && !(visualBusy && retry) {
		iconInk = o.IconColor
		if hovered || showingDetail || visualBusy {
			iconInk = iconInk.Mix(tok.Text.Primary, .14)
		}
	}
	switch {
	case o.Attention:
		iconInk = tok.Status.Warning.Mark
	case o.Failed:
		iconInk = tok.Status.Danger.Mark
	case visualBusy && !retry && (o.BusyIconAccent || o.IconColor.A == 0):
		iconInk = tok.Status.Info.Mark
	}
	summaryInk := tok.Text.Tertiary
	success := o.Succeeded && !o.Busy && !o.Attention && !o.SoftAttention && !o.Failed
	showStatusPill := !success && !o.HideStatusText && o.Status != ""
	showFailure := failureText != "" && (!expandedView || o.ExpandedSummary == "")
	hasDiffStats := !isGroup && filters == nil && o.DiffStats != nil && (o.DiffStats.Added > 0 || o.DiffStats.Deleted > 0)
	availW, fromBoxBounds := resolveAvailableWidth(c, box)
	compactGroup := isGroup && availW > 0 && availW < toolGroupNarrowWidth
	var rowPlan toolCallRowPlan
	if !isGroup && filters == nil {
		rowPlan = planToolCallRowLayout(c, availW, fromBoxBounds, o, summary, showStatusPill, hasDiffStats, showFailure, failureText, hasTrailing)
		face.Padding(rowPlan.padTop, rowPlan.padEnd).PaddingStart(rowPlan.padStart).Gap(rowPlan.gap)
	} else if compactGroup {
		face.Padding(4, 6).PaddingStart(8).Gap(4)
	}
	displayStatus := o.Status
	if !isGroup && filters == nil && rowPlan.displayStatus != "" {
		displayStatus = rowPlan.displayStatus
	}
	busyInk := tok.Status.Info.Mark
	if retry {
		busyInk = tok.Text.Muted
	}
	if stateOwner == (ui.Element{}) {
		stateOwner = box
	}
	if viewOwner == (ui.Element{}) {
		viewOwner = box
	}
	outcome := classifyToolCallOutcome(o, failureText, o.Busy)
	reduceMotion := o.ReduceMotion || c.Preferences().ReduceMotion
	windowLive := !c.WindowHidden() && c.WindowActive()
	iconHovered := !head.IsDisabled() && (head.Hovered() || box.Hovered())
	instantMotion := reduceMotion || !windowLive || !viewOwner.InView()
	statusHandoff := ui.Local(stateOwner, "tool-call-status-handoff", func() toolCallStatusHandoff { return toolCallStatusHandoff{} })
	handoffActive, handoffProgress, completedNow, reclassified := statusHandoff.step(c, stateOwner, o.Busy, visualBusy, outcome, o.ResultMark != nil, instantMotion, busyInk)

	expandTrack := ui.Local(stateOwner, "tool-call-summary-expand", func() toolCallSummaryExpandState { return toolCallSummaryExpandState{} })
	effectiveExpandedSummary := ""
	if expandedView {
		effectiveExpandedSummary = o.ExpandedSummary
	}
	expandSummaryChanged := expandTrack.initialized &&
		((expandTrack.expandedView != expandedView && (o.ExpandedSummary != "" || expandTrack.lastExpandedSummary != "")) ||
			(expandedView && expandTrack.lastExpandedSummary != effectiveExpandedSummary))
	expandTrack.initialized = true
	expandTrack.expandedView = expandedView
	expandTrack.lastExpandedSummary = effectiveExpandedSummary
	suppressSummaryRoll := !completedNow || expandSummaryChanged

	summaryRollInk := summaryInk
	if interactiveSummary {
		summaryRollInk = tok.Action.InlineText
	}
	summaryRollState := ui.Local(stateOwner, "tool-call-summary-roll", func() motion.TextSwapState { return motion.TextSwapState{} })
	var summaryRoll motion.TextSwapFrame
	if !isGroup && filters == nil {
		summaryRoll = summaryRollState.Step(c, stateOwner, "summary-roll", summary, motion.TextSwapStepOptions{
			Color:        summaryRollInk,
			Visible:      summary != "",
			Suppress:     suppressSummaryRoll,
			Cancel:       instantMotion || o.Busy || expandSummaryChanged || reclassified,
			ReduceMotion: reduceMotion,
		})
	}
	statusRollState := ui.Local(stateOwner, "tool-call-status-roll", func() motion.TextSwapState { return motion.TextSwapState{} })
	statusRoll := statusRollState.Step(c, stateOwner, "status-roll", displayStatus, motion.TextSwapStepOptions{
		Color:                tone.Text,
		Visible:              showStatusPill,
		Suppress:             !completedNow,
		AllowEnterFromHidden: completedNow,
		Cancel:               instantMotion || o.Busy || reclassified,
		ReduceMotion:         reduceMotion,
	})

	face.Children(func() {
		nameWidth := o.NameWidth
		if !expandableCardWidth(nameWidth) {
			nameWidth = 92
		}
		if !isGroup && filters == nil && rowPlan.hideName && o.Name != "" {
			iconWrap := ui.Box(c.Key("tool-icon-tip")).Size(14, 14).IgnoreInput(splitLayer).Shrink(0).Center().Tooltip(o.Name)
			iconWrap.Children(func() {
				renderToolCallIcon(c, stateOwner, viewOwner, o.Icon, iconInk, visualBusy, iconHovered, splitLayer, reduceMotion, windowLive)
			})
		} else {
			renderToolCallIcon(c, stateOwner, viewOwner, o.Icon, iconInk, visualBusy, iconHovered, splitLayer, reduceMotion, windowLive)
		}
		var name ui.Element
		if isGroup || filters != nil || !rowPlan.hideName {
			name = ui.Text(c, o.Name).IgnoreInput(splitLayer).FontSize(theme.FontLabel).FontWeight(600).TextColor(nameInk).
				MinWidth(0).SingleLine().Ellipsis("…").Tooltip(o.Name)
			if !isGroup && filters == nil {
				switch {
				case rowPlan.nameShrink:
					name.Shrink(1).MaxWidth(rowPlan.nameMaxWidth)
				case rowPlan.nameWidth > 0:
					name.Width(rowPlan.nameWidth).Shrink(0)
				default:
					name.Width(nameWidth).MaxWidthPercent(30)
				}
			} else {
				name.Width(nameWidth).MaxWidthPercent(30)
			}
		}
		dangerInk := tok.Status.Danger.Text
		if !isGroup && filters == nil {
			if rowPlan.hideSummary {
				// Summary has zero remaining budget; omit the slot to avoid a
				// phantom inter-item gap while head.Label retains full summary.
			} else if !interactiveSummary && !hasDiffStats && !showFailure {
				renderToolCallRollText(c.Key("summary-roll"), summaryRoll, summary, summaryInk, true, summary, func(text string, ink ui.Color, ghost bool) ui.Element {
					return ui.Text(c, text).FontSize(theme.FontCaption).TextColor(ink).MinWidth(0).SingleLine().Ellipsis("…")
				})
			} else {
				summaryRow := ui.Row(c.Key("summary-row")).Basis(0).Grow(1).MinWidth(0).Gap(6).AlignItems(ui.Center)
				if splitLayer {
					summaryRow.HitTest(filterStripHitTest)
				}
				if !interactiveSummary {
					tip := summary
					if showFailure {
						tip = fullSummary
					}
					summaryRow.Tooltip(tip)
				}
				summaryRow.Children(func() {
					if summary != "" {
						if interactiveSummary {
							summaryLabel := o.OpenSummaryLabel
							if summaryLabel == "" {
								summaryLabel = summary
							}
							btn := ui.ButtonBase(c.Key("summary-target")).MinWidth(0).Shrink(1).MinHeight(20).Padding(0).
								AlignItems(ui.Center).Radius(3).Cursor(ui.CursorPointer).
								Label(summaryLabel).Tooltip(summaryLabel).OnClick(o.OnOpenSummary)
							tok.ConfigureFocusRing(btn, false).FocusRingOffset(1)
							ink := tok.Action.InlineText
							if btn.Pressed() || btn.Hovered() || btn.FocusVisible() {
								ink = tok.Action.InlineHover
							}
							btn.Children(func() {
								renderToolCallRollText(c.Key("summary-roll"), summaryRoll, summary, ink, false, "", func(text string, col ui.Color, ghost bool) ui.Element {
									txt := ui.Text(c, text).FontSize(theme.FontCaption).TextColor(col).MinWidth(0).SingleLine().Ellipsis("…")
									if !ghost && (btn.Hovered() || btn.FocusVisible()) {
										txt.Underline()
									}
									return txt
								})
							})
						} else {
							renderToolCallRollText(c.Key("summary-roll"), summaryRoll, summary, summaryInk, false, "", func(text string, col ui.Color, ghost bool) ui.Element {
								return ui.Text(c, text).IgnoreInput(splitLayer).FontSize(theme.FontCaption).TextColor(col).MinWidth(0).SingleLine().Ellipsis("…")
							})
						}
					}
					if hasDiffStats {
						ui.Row(c.Key("diff-stats")).IgnoreInput(splitLayer).Shrink(0).Gap(4).AlignItems(ui.Center).Children(func() {
							if o.DiffStats.Added > 0 {
								ui.Text(c, "+"+strconv.Itoa(o.DiffStats.Added)).FontSize(theme.FontCaption).FontWeight(500).FontFeatures("tnum").
									TextColor(tok.Diff.AddedText).Shrink(0).SingleLine()
							}
							if o.DiffStats.Deleted > 0 {
								ui.Text(c, "−"+strconv.Itoa(o.DiffStats.Deleted)).FontSize(theme.FontCaption).FontWeight(500).FontFeatures("tnum").
									TextColor(tok.Diff.DeletedText).Shrink(0).SingleLine()
							}
						})
					}
					if showFailure {
						if summary != "" || hasDiffStats {
							ui.Text(c, "·").IgnoreInput(splitLayer).FontSize(theme.FontCaption).TextColor(tok.Text.Muted).Shrink(0)
						}
						ui.Text(c, failureText).IgnoreInput(splitLayer).FontSize(theme.FontCaption).FontWeight(500).TextColor(dangerInk).Shrink(0).SingleLine()
					}
				})
			}
		} else {
			maxNamePct := float32(34)
			if filters != nil {
				if compactGroup {
					face.Padding(0, 6).PaddingStart(8)
				} else {
					face.Padding(0, 8).PaddingStart(10)
				}
				maxNamePct = 23
			}
			measuredName := toolGroupNameWidth(c, o.Name)
			if expandableCardWidth(o.NameWidth) {
				measuredName = min(o.NameWidth, measuredName)
			}
			name.Width(measuredName).MaxWidthPercent(maxNamePct)
			if summary != "" || showFailure {
				tip := summary
				maxPct := float32(36)
				if filters != nil {
					maxPct = 24
				}
				if showFailure {
					tip = fullSummary
					maxPct = 42
					if filters != nil {
						maxPct = 34
					}
				}
				count := ui.Row(c.Key("group-count")).IgnoreInput(splitLayer).Padding(1.5, 6).Radius(4).Background(tok.Surface.Inset)
				if black {
					count.Border(theme.BorderWidthBase, tok.Border.Subtle)
				}
				count.MaxWidthPercent(maxPct).MinWidth(0).Gap(4).AlignItems(ui.Center).Tooltip(tip).Children(func() {
					if summary != "" {
						ui.Text(c, summary).FontSize(theme.FontMicro).FontWeight(500).FontFeatures("tnum").TextColor(summaryInk).MinWidth(0).SingleLine().Ellipsis("…")
					}
					if showFailure {
						if summary != "" {
							ui.Text(c, "·").FontSize(theme.FontMicro).TextColor(tok.Text.Muted).Shrink(0)
						}
						ui.Text(c, failureText).FontSize(theme.FontMicro).FontWeight(600).FontFeatures("tnum").TextColor(dangerInk).Shrink(0).SingleLine()
					}
				})
			}
			if filters != nil {
				filters()
			} else {
				ui.Spacer(c)
			}
		}
		if showStatusPill {
			pillPadX := float32(6)
			if !isGroup && filters == nil && rowPlan.pillPadX > 0 {
				pillPadX = rowPlan.pillPadX
			}
			pill := ui.Row(c.Key("status-pill")).IgnoreInput(splitLayer).Padding(1, pillPadX).Shrink(0)
			theme.ApplyToneSurface(pill, tone, false).Radius(4)
			if black {
				pill.Background(tok.Surface.Canvas)
			}
			if isGroup || filters != nil {
				pill.MaxWidthPercent(28).MinWidth(0)
			} else if rowPlan.statusMaxWidth > 0 {
				pill.MaxWidth(rowPlan.statusMaxWidth).MinWidth(0)
			}
			pill.AlignItems(ui.Center).Tooltip(o.Status).Children(func() {
				renderToolCallRollText(c.Key("status-roll"), statusRoll, displayStatus, tone.Text, false, "", func(text string, col ui.Color, ghost bool) ui.Element {
					return ui.Text(c, text).FontSize(theme.FontMicro).FontWeight(500).TextColor(col).MinWidth(0).SingleLine().Ellipsis("…")
				})
			})
		}
		if o.Elapsed != "" {
			// Reserve space for typical sub-minute clocks ("12.8 s") on wide
			// rows while releasing extra blank padding on narrow rows.
			elapsedMin := toolCallMinElapsedReserve
			if !isGroup && filters == nil {
				elapsedMin = rowPlan.elapsedMinWidth
			}
			elapsedText := ui.Text(c, o.Elapsed).IgnoreInput(splitLayer).Font("monospace").FontSize(theme.FontMicro).FontFeatures("tnum").TextColor(tok.Text.Muted).
				TextAlign(ui.End).SingleLine().Ellipsis("…").Tooltip(o.Elapsed).Shrink(0)
			if elapsedMin > 0 {
				elapsedText.MinWidth(elapsedMin).MaxWidthPercent(35)
			} else {
				elapsedText.MinWidth(0)
			}
		}
		renderSettledMark := func() {
			switch {
			case success && o.ResultMark != nil:
				o.ResultMark()
			case !success && o.StatusIcon != nil:
				ui.Icon(c, o.StatusIcon).Size(13, 13).TextColor(tone.Mark).AccessHidden(true)
			case !success && !o.Failed && !o.Attention && o.SoftAttention && failureText == "":
				// Subdued amber indicator dot for deferrable/optional questions
				// without escalating the card surface or status pill to warning.
				ui.Box(c).Size(7, 7).Radius(3.5).Background(tok.Status.Warning.Mark.Mix(tok.Text.Muted, .32))
			case !success && !o.Failed && !o.Attention && failureText == "" && o.StatusColor.A != 0:
				ui.Box(c).Size(7, 7).Radius(3.5).Background(tone.Mark)
			case !success && !o.Failed && !o.Attention && failureText == "" && o.Status == "":
				ui.Icon(c, icons.CircleDashed()).Size(13, 13).TextColor(tok.Text.Muted).AccessHidden(true)
			default:
				dotTone := status.SessionIdle
				switch {
				case o.Attention:
					dotTone = status.SessionWaiting
				case o.Failed || failureText != "":
					dotTone = status.SessionError
				}
				status.SessionStatusDot(c, status.SessionStatusOptions{Tone: dotTone, Label: o.Status}).AccessHidden(true)
			}
		}
		ui.Box(c.Key("status-slot")).Size(16, 16).IgnoreInput(splitLayer).Shrink(0).Center().AccessHidden(true).Tooltip(statusLabel).Children(func() {
			if visualBusy {
				spinner.Spinner(c, spinner.Options{Size: spinner.Small, Color: busyInk, ReduceMotion: reduceMotion}).AccessHidden(true)
				return
			}
			renderToolCallStatusSlot(c, statusHandoff, handoffActive, handoffProgress, tok, renderSettledMark)
		})
		if disclose {
			arrow := icons.ChevronRight()
			angle := 90 * openness
			if openness == 1 {
				arrow, angle = icons.ChevronDown(), 0
			}
			ui.Icon(c, arrow).IgnoreInput(splitLayer).Size(13, 13).Shrink(0).TextColor(chevronInk).Rotate(angle).AccessHidden(true)
		} else {
			ui.Box(c).Size(13, 13).Shrink(0).AccessHidden(true)
		}
	})
	return box, head
}
