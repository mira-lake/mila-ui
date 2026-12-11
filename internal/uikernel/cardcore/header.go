package cardcore

import "strings"

// CallStyle mirrors the resting framing styles for settled ToolCall rows.
type CallStyle uint8

const (
	// CallQuiet blends settled rows into surrounding prose without a resting outline.
	CallQuiet CallStyle = iota
	// CallSoft adds a subtle surface tint and hairline.
	CallSoft
	// CallOutlined keeps a crisp resting outline around every card.
	CallOutlined
)

// HeadMode identifies whether a header belongs to a standalone ToolCall, a
// contained ToolGroup, or a separated ToolGroup.
type HeadMode uint8

const (
	// HeadCall marks a single ToolCall or standalone ToolCallHeader.
	HeadCall HeadMode = iota
	// HeadGroupContained marks the header of a contained ToolGroup.
	HeadGroupContained
	// HeadGroupSeparated marks the header of a separated ToolGroup.
	HeadGroupSeparated
)

// CallSurfaceRole selects the semantic background token for a ToolCall frame.
type CallSurfaceRole uint8

const (
	// SurfaceNone leaves the resting surface transparent.
	SurfaceNone CallSurfaceRole = iota
	// SurfaceSubtle uses the subtle resting surface.
	SurfaceSubtle
	// SurfaceBase uses the base elevated surface.
	SurfaceBase
	// SurfaceWarning uses the warning status surface.
	SurfaceWarning
	// SurfaceDanger uses the danger status surface.
	SurfaceDanger
)

// CallBorderRole selects the semantic border or divider token for a ToolCall.
type CallBorderRole uint8

const (
	// BorderNone leaves the resting border transparent.
	BorderNone CallBorderRole = iota
	// BorderHairline uses the hairline border token.
	BorderHairline
	// BorderSubtle uses the subtle border token.
	BorderSubtle
	// BorderBase uses the base border token.
	BorderBase
	// BorderWarning uses the warning border token.
	BorderWarning
	// BorderDanger uses the danger border token.
	BorderDanger
)

// CallOLEDState selects the OLED stroke-elevation emphasis for a ToolCall.
type CallOLEDState uint8

const (
	// OLEDNone skips OLED stroke elevation.
	OLEDNone CallOLEDState = iota
	// OLEDRest uses resting OLED stroke elevation.
	OLEDRest
	// OLEDHover uses hover OLED stroke elevation.
	OLEDHover
	// OLEDFocus uses focused/expanded OLED stroke elevation.
	OLEDFocus
)

// CallFrameInput holds all semantic state flags needed to resolve ToolCall
// container framing, activity outline visibility, and OLED stroke emphasis.
type CallFrameInput struct {
	Style              CallStyle
	Busy               bool
	SoftAttention      bool
	Attention          bool
	AttentionFrame     bool
	Failed             bool
	CompactionField    bool
	RecapBeam          bool
	RetryField         bool
	ActivityMarkerOnly bool
	HasDetail          bool
	ShowingDetail      bool
	HasActions         bool
	Hovered            bool
	Disabled           bool
	StrokeElevation    bool
}

// CallFramePlan describes the resolved semantic surface, border, divider,
// compositing, shadow, and OLED state for a ToolCall container.
type CallFramePlan struct {
	Fill                CallSurfaceRole
	Edge                CallBorderRole
	Divider             CallBorderRole
	CompositeOverCanvas bool
	CompositeOverBase   bool
	ShowShadow          bool
	ShowActivityOutline bool
	OLEDState           CallOLEDState
}

// ResolveCallFrame computes the framing roles and outline mode for a ToolCall.
func ResolveCallFrame(in CallFrameInput) CallFramePlan {
	plan := CallFramePlan{
		Divider:    BorderHairline,
		ShowShadow: in.ShowingDetail,
	}
	switch in.Style {
	case CallSoft:
		plan.Fill = SurfaceSubtle
		plan.Edge = BorderHairline
	case CallOutlined:
		plan.Edge = BorderSubtle
	}
	if in.Busy || in.SoftAttention || in.HasActions || in.CompactionField {
		plan.Edge = BorderSubtle
	}
	if in.CompactionField && plan.Fill == SurfaceNone {
		plan.Fill = SurfaceSubtle
	}
	if in.ShowingDetail {
		plan.Fill = SurfaceBase
		plan.Edge = BorderBase
	}
	attentionFrame := in.Attention || (in.AttentionFrame && !in.Failed)
	switch {
	case attentionFrame:
		plan.Fill = SurfaceWarning
		plan.Edge = BorderWarning
		plan.Divider = BorderWarning
	case in.Failed:
		plan.Fill = SurfaceDanger
		plan.Edge = BorderDanger
		plan.Divider = BorderDanger
	default:
		if !in.ShowingDetail && !in.Busy && !in.SoftAttention && !in.CompactionField && !in.HasActions && in.HasDetail && in.Hovered && !in.Disabled {
			switch in.Style {
			case CallQuiet:
				plan.Edge = BorderHairline
			case CallSoft:
				plan.Edge = BorderSubtle
			case CallOutlined:
				plan.Edge = BorderBase
			}
		}
	}
	if attentionFrame || in.Failed {
		if in.ShowingDetail {
			plan.CompositeOverBase = true
		} else {
			plan.CompositeOverCanvas = true
		}
	}
	activeOutline := in.Busy && !in.ActivityMarkerOnly && !in.RecapBeam && !in.CompactionField && !in.RetryField
	if activeOutline && !in.ShowingDetail {
		plan.ShowActivityOutline = true
	} else if in.StrokeElevation && plan.Edge != BorderNone && !attentionFrame && !in.Failed {
		plan.OLEDState = OLEDRest
		if in.ShowingDetail && !in.Disabled {
			plan.OLEDState = OLEDFocus
		} else if in.Hovered && !in.Disabled {
			plan.OLEDState = OLEDHover
		}
	}
	return plan
}

// HeaderStateInput holds the inputs for resolving single-line ToolCallHeader
// visibility, layering, summary selection, and corner rounding.
type HeaderStateInput struct {
	Mode             HeadMode
	SuppressBusy     bool
	Busy             bool
	Attention        bool
	SoftAttention    bool
	Failed           bool
	Succeeded        bool
	HideStatusText   bool
	HasExpanded      bool
	Expanded         bool
	HasDetail        bool
	HasFilters       bool
	HasStateOwner    bool
	HasOnOpenSummary bool
	HasTrailing      bool
	HasResultMark    bool
	HasStatusIcon    bool
	HasStatusColor   bool
	HasDiffStats     bool
	Openness         float32
	Summary          string
	ExpandedSummary  string
	Status           string
	FailureText      string
}

// HeaderState holds the resolved structural decisions for a ToolCallHeader.
type HeaderState struct {
	IsGroup            bool
	VisualBusy         bool
	ShowingDetail      bool
	ExpandedView       bool
	Summary            string
	InteractiveSummary bool
	HasTrailing        bool
	Disclose           bool
	SplitLayer         bool
	NeedsUnknownStatus bool
	FullSummary        string
	Success            bool
	ShowStatusPill     bool
	ShowFailure        bool
	HasDiffStats       bool
}

// ResolveHeaderState computes layering, summary selection, accessibility text
// parts, and feature flags for a ToolCallHeader.
func ResolveHeaderState(in HeaderStateInput) HeaderState {
	isGroup := in.Mode != HeadCall
	visualBusy := in.Busy && !in.SuppressBusy
	showingDetail := (!in.HasExpanded && in.HasDetail) || (in.HasExpanded && in.Expanded)
	useExternalOpenness := !isNaN32(in.Openness) && in.Openness >= 0
	expandedView := (useExternalOpenness && in.Openness > .5) || (!useExternalOpenness && showingDetail)
	summary := in.Summary
	if in.ExpandedSummary != "" && expandedView {
		summary = in.ExpandedSummary
	}
	interactiveSummary := !isGroup && !in.HasFilters && in.HasOnOpenSummary && summary != ""
	hasTrailing := !isGroup && !in.HasFilters && in.HasTrailing
	disclose := in.HasExpanded
	// Inside ToolCall (stateOwner != zero) or whenever a standalone header uses
	// ResultMark, keep disclosable headers split-layered so adding OnOpenSummary
	// or TrailingAction mid-handoff never reparents status-slot or remounts
	// ResultMark. Plain standalone headers stay unsplit so callers can bind focus
	// directly to the returned trigger.
	splitLayer := in.HasFilters || (disclose && (in.HasStateOwner || interactiveSummary || hasTrailing || in.HasResultMark))
	needsUnknownStatus := in.Status == "" && !visualBusy && !in.Attention && !in.SoftAttention && !in.Succeeded && !in.Failed && !in.HasStatusIcon && !in.HasStatusColor
	accessibleSummary := in.Summary
	if !disclose && summary != "" {
		accessibleSummary = summary
	}
	fullSummary := accessibleSummary
	if in.FailureText != "" {
		if fullSummary != "" {
			fullSummary += " · " + in.FailureText
		} else {
			fullSummary = in.FailureText
		}
	}
	success := in.Succeeded && !in.Busy && !in.Attention && !in.SoftAttention && !in.Failed
	showStatusPill := !success && !in.HideStatusText && in.Status != ""
	showFailure := in.FailureText != "" && (!expandedView || in.ExpandedSummary == "")
	hasDiffStats := !isGroup && !in.HasFilters && in.HasDiffStats
	return HeaderState{
		IsGroup:            isGroup,
		VisualBusy:         visualBusy,
		ShowingDetail:      showingDetail,
		ExpandedView:       expandedView,
		Summary:            summary,
		InteractiveSummary: interactiveSummary,
		HasTrailing:        hasTrailing,
		Disclose:           disclose,
		SplitLayer:         splitLayer,
		NeedsUnknownStatus: needsUnknownStatus,
		FullSummary:        fullSummary,
		Success:            success,
		ShowStatusPill:     showStatusPill,
		ShowFailure:        showFailure,
		HasDiffStats:       hasDiffStats,
	}
}

func isNaN32(v float32) bool { return v != v }

// FormatHeaderLabel joins the header's accessible name parts with single
// spaces and trims outer whitespace, preserving internal spacing semantics.
func FormatHeaderLabel(name, fullSummary, statusLabel, elapsed string) string {
	parts := [4]string{name, fullSummary, statusLabel, elapsed}
	return strings.TrimSpace(strings.Join(parts[:], " "))
}

// SquareHeadBottomCorners reports whether a ToolCallHeader's bottom corners
// should be squared off to meet an open detail panel or contained group body.
func SquareHeadBottomCorners(mode HeadMode, openness float32, showingDetail bool) bool {
	switch mode {
	case HeadGroupContained:
		return !isNaN32(openness) && openness > 0
	case HeadCall:
		return showingDetail
	default:
		return false
	}
}

// HeaderToneRole selects the status pill/icon semantic tone for a header.
type HeaderToneRole uint8

const (
	// HeaderToneNeutral uses the neutral status tone.
	HeaderToneNeutral HeaderToneRole = iota
	// HeaderToneDanger uses the danger status tone.
	HeaderToneDanger
	// HeaderToneWarning uses the warning status tone.
	HeaderToneWarning
	// HeaderToneCustom derives the tone from the caller's StatusColor seed.
	HeaderToneCustom
)

// HeaderIconInkRole selects the resolved foreground color rule for the leading
// tool-call icon.
type HeaderIconInkRole uint8

const (
	// IconInkRest uses the resting tertiary text ink.
	IconInkRest HeaderIconInkRole = iota
	// IconInkActive uses the hovered/expanded secondary text ink.
	IconInkActive
	// IconInkCustom uses the resolved category/explicit IconColor.
	IconInkCustom
	// IconInkCustomMixed mixes the category/explicit IconColor slightly toward primary text.
	IconInkCustomMixed
	// IconInkWarning uses the warning status mark color.
	IconInkWarning
	// IconInkDanger uses the danger status mark color.
	IconInkDanger
	// IconInkBusyInfo uses the info running mark color.
	IconInkBusyInfo
)

// HeaderPresentationInput holds the semantic flags governing header tone and
// leading-icon color precedence.
type HeaderPresentationInput struct {
	Failed         bool
	Attention      bool
	HasStatusColor bool
	HasIconColor   bool
	BusyIconAccent bool
	Hovered        bool
	ShowingDetail  bool
	VisualBusy     bool
	Retry          bool
}

// HeaderPresentation holds the resolved semantic tone and icon-ink roles.
type HeaderPresentation struct {
	Tone         HeaderToneRole
	IconInk      HeaderIconInkRole
	ActiveCopy   bool
	RetryBusyInk bool
}

// ResolveHeaderPresentation evaluates header tone and leading-icon color
// precedence rules (Warning/Danger > BusyInfo/IconColor > Active/Rest).
func ResolveHeaderPresentation(in HeaderPresentationInput) HeaderPresentation {
	tone := HeaderToneNeutral
	switch {
	case in.Failed:
		tone = HeaderToneDanger
	case in.Attention:
		tone = HeaderToneWarning
	case in.HasStatusColor:
		tone = HeaderToneCustom
	}
	activeCopy := in.Hovered || in.ShowingDetail
	iconInk := IconInkRest
	if activeCopy {
		iconInk = IconInkActive
	}
	if in.HasIconColor && !(in.VisualBusy && in.Retry) {
		iconInk = IconInkCustom
		if activeCopy || in.VisualBusy {
			iconInk = IconInkCustomMixed
		}
	}
	switch {
	case in.Attention:
		iconInk = IconInkWarning
	case in.Failed:
		iconInk = IconInkDanger
	case in.VisualBusy && !in.Retry && (in.BusyIconAccent || !in.HasIconColor):
		iconInk = IconInkBusyInfo
	}
	return HeaderPresentation{
		Tone:         tone,
		IconInk:      iconInk,
		ActiveCopy:   activeCopy,
		RetryBusyInk: in.Retry,
	}
}

// SettledMarkKind selects which indicator renders inside the settled status slot.
type SettledMarkKind uint8

const (
	// SettledMarkResult renders the caller-provided ResultMark slot.
	SettledMarkResult SettledMarkKind = iota
	// SettledMarkStatusIcon renders the caller-provided StatusIcon glyph.
	SettledMarkStatusIcon
	// SettledMarkSoftAttentionDot renders the subdued amber dot for deferrable prompts.
	SettledMarkSoftAttentionDot
	// SettledMarkStatusColorDot renders a dot in the custom status tone mark.
	SettledMarkStatusColorDot
	// SettledMarkUnknownIcon renders the dashed circle when status is completely unknown.
	SettledMarkUnknownIcon
	// SettledMarkSessionIdle renders the default idle session status dot.
	SettledMarkSessionIdle
	// SettledMarkSessionWaiting renders the waiting session status dot.
	SettledMarkSessionWaiting
	// SettledMarkSessionError renders the error session status dot.
	SettledMarkSessionError
)

// ResolveSettledMark chooses the settled status-slot indicator using the exact
// status precedence contract.
func ResolveSettledMark(success, hasResultMark, hasStatusIcon, failed, attention, softAttention, hasFailure, hasStatusColor, hasStatusText bool) SettledMarkKind {
	switch {
	case success && hasResultMark:
		return SettledMarkResult
	case !success && hasStatusIcon:
		return SettledMarkStatusIcon
	case !success && !failed && !attention && softAttention && !hasFailure:
		return SettledMarkSoftAttentionDot
	case !success && !failed && !attention && !hasFailure && hasStatusColor:
		return SettledMarkStatusColorDot
	case !success && !failed && !attention && !hasFailure && !hasStatusText:
		return SettledMarkUnknownIcon
	case attention:
		return SettledMarkSessionWaiting
	case failed || hasFailure:
		return SettledMarkSessionError
	default:
		return SettledMarkSessionIdle
	}
}

// SummaryExpandState tracks ExpandedSummary transitions so swapping into or
// changing ExpandedSummary cancels an in-flight summary text roll cleanly.
type SummaryExpandState struct {
	initialized         bool
	expandedView        bool
	lastExpandedSummary string
}

// Step updates the tracker for the current frame and reports whether the
// effective expanded summary changed since the previous frame.
func (s *SummaryExpandState) Step(expandedView bool, expandedSummary string) (changed bool) {
	effective := ""
	if expandedView {
		effective = expandedSummary
	}
	changed = s.initialized &&
		((s.expandedView != expandedView && (expandedSummary != "" || s.lastExpandedSummary != "")) ||
			(expandedView && s.lastExpandedSummary != effective))
	s.initialized = true
	s.expandedView = expandedView
	s.lastExpandedSummary = effective
	return changed
}

// ChevronMotionState tracks whether a header disclosure chevron has completed
// its initial mount so resting cards never request animation frames on build 0.
type ChevronMotionState struct {
	initialized bool
}

// Step returns the chevron target openness (0 or 1) and whether the caller
// should Jump instead of AnimateTo.
func (s *ChevronMotionState) Step(expanded, instant bool) (target float32, jump bool) {
	if expanded {
		target = 1
	}
	if !s.initialized || instant {
		s.initialized = true
		return target, true
	}
	return target, false
}

// DisclosureChevron selects the ToolCall header chevron glyph and rotation
// angle from disclosure openness in [0, 1].
func DisclosureChevron(openness float32) (useDownGlyph bool, angle float32) {
	p := clamp01(openness)
	if p == 1 {
		return true, 0
	}
	return false, 90 * p
}

// TrailingRevealState tracks whether the in-place trailing action reveal has
// completed its initial mount.
type TrailingRevealState struct {
	initialized bool
}

// Step returns the trailing-action reveal target opacity (0 or 1) and whether
// the caller should Jump instead of AnimateTo.
func (s *TrailingRevealState) Step(wantReveal, instant, reduceMotion bool) (target float32, jump bool) {
	if wantReveal {
		target = 1
	}
	if !s.initialized || instant || reduceMotion {
		s.initialized = true
		return target, true
	}
	return target, false
}

// MarkLayerTransform computes the status-dot layer opacity and scale when an
// in-place trailing action reveals over it.
func MarkLayerTransform(reveal float32) (opacity, scale float32) {
	r := clamp01(reveal)
	return 1 - r, 1 - .15*r
}

// HeaderActionAvailability captures the latest build pass's eligibility flags
// for ToolCallHeader deferred click actions.
type HeaderActionAvailability struct {
	Unavailable        bool
	InteractiveSummary bool
	HasTrailing        bool
}

// HeaderActionSlots stores the latest live summary-link and trailing-action
// callbacks and clears retired closures immediately when ineligible.
type HeaderActionSlots struct {
	avail      HeaderActionAvailability
	onSummary  func()
	onTrailing func()
}

// Refresh updates live availability and callbacks for the current build pass,
// clearing any handler that is no longer eligible so retired closures are not
// retained.
func (a *HeaderActionSlots) Refresh(avail HeaderActionAvailability, onSummary, onTrailing func()) {
	a.avail = avail
	if !avail.Unavailable && avail.InteractiveSummary && onSummary != nil {
		a.onSummary = onSummary
	} else {
		a.onSummary = nil
	}
	if !avail.Unavailable && avail.HasTrailing && onTrailing != nil {
		a.onTrailing = onTrailing
	} else {
		a.onTrailing = nil
	}
}

// TriggerSummary invokes the latest summary-open handler if still eligible.
func (a *HeaderActionSlots) TriggerSummary() bool {
	if a == nil || a.avail.Unavailable || !a.avail.InteractiveSummary || a.onSummary == nil {
		return false
	}
	a.onSummary()
	return true
}

// TriggerTrailing invokes the latest trailing-action handler if still eligible.
func (a *HeaderActionSlots) TriggerTrailing() bool {
	if a == nil || a.avail.Unavailable || !a.avail.HasTrailing || a.onTrailing == nil {
		return false
	}
	a.onTrailing()
	return true
}
