package card

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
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
	switch tone {
	case ToolIconInspect:
		if t.Dark {
			return ui.Hex("#5ca8ff")
		}
		return ui.Hex("#1a6cd1")
	case ToolIconMutate:
		if t.Dark {
			return ui.Hex("#f07448")
		}
		return ui.Hex("#c94a24")
	case ToolIconExecute:
		if t.Dark {
			return ui.Hex("#4fd18b")
		}
		return ui.Hex("#1d8a52")
	case ToolIconThink:
		if t.Dark {
			return ui.Hex("#b884ff")
		}
		return ui.Hex("#7445bd")
	case ToolIconTeal:
		if t.Dark {
			return ui.Hex("#45cdc4")
		}
		return ui.Hex("#11807a")
	case ToolIconSand:
		if t.Dark {
			return ui.Hex("#e5aa56")
		}
		return ui.Hex("#a66a19")
	case ToolIconIndigo:
		if t.Dark {
			return ui.Hex("#7896ff")
		}
		return ui.Hex("#3b55c4")
	case ToolIconMoss:
		if t.Dark {
			return ui.Hex("#98cc52")
		}
		return ui.Hex("#58821d")
	default:
		return ui.Color{}
	}
}

// ToolIconTint scales a curated semantic tone by intensity in [0, 1], blending
// from Theme.TextMuted toward ToolIconColor(t, tone). Values <= 0 return the
// zero monochrome color; values >= 1 return ToolIconColor(t, tone).
func ToolIconTint(t *ui.Theme, tone ToolIconTone, intensity float32) ui.Color {
	if t == nil || intensity <= 0 {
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

type toolHeadMode uint8

const (
	toolHeadCall toolHeadMode = iota
	toolHeadGroupContained
	toolHeadGroupSeparated
)

// ToolCallOptions describes a single invocation. All displayed strings are
// caller-localized. Detail and Actions build synchronously on this frame.
// Busy enables a small activity marker; Attention tints a pending decision.
// Succeeded presents a settled result with a quiet gray session dot. Status
// supplies its accessible description and hover text.
// HideStatusText leaves Status available to hover and assistive technology.
// NameWidth sets the preferred tool-name column in DIP (default 92). Supply
// the same width to adjacent calls to align their summaries. Narrow rows cap
// the name column at 30 percent.
// ResultMark optionally provides a 16-DIP decorative mark for a successful
// invocation, such as a segmented plan-progress ring.
// StatusIcon optionally overrides the symbol for a non-successful idle call.
// The default dots use the session idle, waiting and error appearances.
// IconColor optionally tints the leading tool icon on resting cards.
// Running, attention and failure states retain their theme colors.
// StatusColor optionally tints the status text and idle mark, for example
// for an explicit approval or denial.
// Attention and failure retain their theme colors.
// Elapsed is formatted by the caller and can be omitted while unknown.
type ToolCallOptions struct {
	Name, Summary, Status, Elapsed string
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
	TrailingAction                     *ToolCallAction
	NameWidth                          float32
	Icon, StatusIcon                   *ui.SVG
	IconColor, StatusColor             ui.Color
	Busy, Attention, Failed, Succeeded bool
	HideStatusText                     bool
	// ActivityMarkerOnly suppresses the ordinary animated outline around a
	// running call. The status spinner still identifies the active row.
	ActivityMarkerOnly bool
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
	t := c.Theme()
	black := theme.ModeOf(t) == theme.AppearanceBlack
	showingDetail := o.Detail != nil && (expanded == nil || *expanded)
	var fill, edge ui.Color
	switch o.Style {
	case ToolCallSoft:
		if t.Dark {
			fill, edge = t.Text.Alpha(.024), t.Border.Alpha(.26)
		} else {
			fill, edge = t.Text.Alpha(.022), t.Border.Alpha(.30)
		}
	case ToolCallOutlined:
		if black {
			edge = t.Border.Alpha(.58)
		} else if t.Dark {
			edge = t.Border.Alpha(.42)
		} else {
			edge = t.Border.Alpha(.48)
		}
	}
	if o.Busy || o.Actions != nil || o.CompactionField {
		if black {
			edge = t.Border.Alpha(.72)
		} else if t.Dark {
			edge = t.Border.Alpha(.54)
		} else {
			edge = t.Border.Alpha(.58)
		}
	}
	if o.CompactionField && fill.A == 0 {
		if t.Dark {
			fill = t.Surface.Alpha(.28)
		} else {
			fill = t.Surface.Alpha(.38)
		}
	}
	if showingDetail {
		if t.Dark {
			fill = t.Surface.Alpha(.50)
		} else {
			fill = t.Surface.Alpha(.64)
		}
		edge = t.Border.Alpha(.84)
		if black {
			edge = t.Border
		}
	}
	if o.Failed {
		if showingDetail {
			fill = t.Surface.Mix(t.Danger, .06).Alpha(.68)
			edge = t.Border.Mix(t.Danger, .52)
		} else {
			fill = t.Danger.Alpha(.05)
			edge = t.Border.Mix(t.Danger, .46)
		}
		if black {
			edge = t.Border.Mix(t.Danger, .58)
		}
	}
	if o.Attention {
		if showingDetail {
			fill = t.Surface.Mix(t.Warning, .08).Alpha(.74)
			edge = t.Border.Mix(t.Warning, .58)
		} else {
			fill = t.Warning.Alpha(.08)
			edge = t.Border.Mix(t.Warning, .54)
		}
		if black {
			edge = t.Border.Mix(t.Warning, .64)
		}
	}
	if black {
		fill = t.Background
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Radius(7).Role(ui.RoleGroup)
	if !showingDetail && !o.Failed && !o.Attention && !o.Busy && !o.CompactionField && o.Actions == nil && o.Detail != nil && root.Hovered() {
		switch o.Style {
		case ToolCallQuiet:
			if black {
				edge = t.Border.Alpha(.52)
			} else {
				edge = t.Border.Alpha(.38)
			}
		case ToolCallSoft:
			if black {
				edge = t.Border.Alpha(.68)
			} else {
				edge = t.Border.Alpha(.46)
			}
		case ToolCallOutlined:
			if black {
				edge = t.Border.Alpha(.80)
			} else {
				edge = t.Border.Alpha(.60)
			}
		}
	}
	root.Background(fill).Border(1, edge)
	if showingDetail && !black {
		shade := float32(.055)
		if t.Dark {
			shade = .14
		}
		root.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, shade))
	}
	activeOutline := o.Busy && !o.ActivityMarkerOnly && !o.RecapBeam && !o.CompactionField && !o.RetryField && !o.PixelOutline
	if activeOutline && !showingDetail {
		toolCallActivity(c, root, false)
	}
	divider := t.Border.Alpha(.44)
	if o.Attention {
		divider = t.Border.Mix(t.Warning, .28).Alpha(.55)
	} else if o.Failed {
		divider = t.Border.Mix(t.Danger, .24).Alpha(.52)
	}
	detailBg := t.Background.Alpha(.54)
	if t.Dark {
		detailBg = t.Background.Alpha(.46)
	}
	if black {
		detailBg = t.Background
	}
	local := ui.Local(root, "tool-call-local", func() toolCallLocal { return toolCallLocal{} })
	trigger := handlepool.Local(c, root, "trigger-handle")
	animateDetail := local.initialized && !c.Preferences().ReduceMotion && !c.WindowHidden() && c.WindowActive()
	local.initialized = true
	return root.Children(func() {
		var disclosure *bool
		if o.Detail != nil {
			disclosure = expanded
		}
		_, triggerEl := toolCallHeaderWithTrailing(c.Key("head"), disclosure, o, -1, "", nil, toolHeadCall)
		if disclosure != nil {
			triggerEl.Bind(trigger)
		}

		if o.Detail != nil {
			// Keep the clipped slot mounted across frames so body enters under
			// an existing parent and triggers its 160 ms reveal transition.
			detail := ui.Column(c.Key("detail")).FillWidth().MinWidth(0).Clip()
			if showingDetail {
				detail.BorderWidth(1, 0, 0, 0).BorderColor(divider).Background(detailBg).Padding(10, 12, 12)
				if o.Actions == nil {
					detail.Radius(0, 0, 6, 6)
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
			actions := ui.Row(c).FillWidth().Wrap().Justify(ui.End).Gap(6).Radius(0, 0, 6, 6)
			if showingDetail {
				actions.BorderWidth(1, 0, 0, 0).BorderColor(divider.Alpha(.72)).Padding(8, 12, 10)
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
	box, _ := toolCallHeaderWithTrailing(c, expanded, o, openness, "", nil, toolHeadCall)
	return box
}

func toolCallHeaderWithTrailing(c *ui.Context, expanded *bool, o ToolCallOptions, openness float32, failureText string, filters func(), mode toolHeadMode) (ui.Element, ui.Element) {
	hasTrailing := mode == toolHeadCall && o.TrailingAction != nil && o.TrailingAction.OnClick != nil && o.TrailingAction.Icon != nil
	if !hasTrailing {
		return toolCallHeader(c, expanded, o, openness, failureText, filters, mode, false)
	}
	t := c.Theme()
	black := theme.ModeOf(t) == theme.AppearanceBlack
	showingDetail := (expanded == nil && o.Detail != nil) || (expanded != nil && *expanded)
	retry := o.RetryField || o.PixelOutline
	row := ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center)
	if o.Busy && showingDetail && !o.ActivityMarkerOnly && !o.RecapBeam && !o.CompactionField && !retry {
		toolCallActivity(c, row, true)
	}
	var trigger ui.Element
	row.Children(func() {
		var mainBox ui.Element
		mainBox, trigger = toolCallHeader(c.Key("main"), expanded, o, openness, failureText, filters, mode, true)
		mainBox.Basis(0).Grow(1).MinWidth(0)
		ui.Box(c.Key("tail-divider")).Width(1).Height(12).Shrink(0).Background(t.Border.Alpha(.42))
		ui.Row(c.Key("tail-wrap")).Padding(0, 4, 0, 2).Shrink(0).AlignItems(ui.Center).Children(func() {
			a := o.TrailingAction
			tip := a.Tooltip
			if tip == "" {
				tip = a.Label
			}
			act := ui.ButtonBase(c.Key("trailing-action")).Size(26, 26).Shrink(0).Center().Radius(5).Cursor(ui.CursorPointer).
				FocusRingOffset(-2).Label(a.Label).Description(a.Description).Tooltip(tip)
			ink := t.TextMuted.Mix(t.Text, .18)
			if act.Hovered() || act.FocusVisible() {
				if black {
					act.Border(1, t.Focus)
				} else {
					act.Background(t.Focus.Alpha(.10))
				}
				ink = t.Focus
			}
			act.Children(func() { ui.Icon(c, a.Icon).Size(14, 14).TextColor(ink).AccessHidden(true) })
			act.OnClick(a.OnClick)
		})
	})
	return row, trigger
}

func toolCallHeader(c *ui.Context, expanded *bool, o ToolCallOptions, openness float32, failureText string, filters func(), mode toolHeadMode, hasTrailing bool) (ui.Element, ui.Element) {
	isGroup := mode != toolHeadCall
	t := c.Theme()
	black := theme.ModeOf(t) == theme.AppearanceBlack
	showingDetail := (expanded == nil && o.Detail != nil) || (expanded != nil && *expanded)
	ink := t.TextMuted
	if o.StatusColor.A != 0 {
		ink = o.StatusColor
	}
	if o.Attention {
		ink = t.Warning.Mix(t.Text, .26)
	}
	if o.Failed {
		ink = t.Danger.Mix(t.Text, .20)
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
		head.Cursor(ui.CursorPointer).FocusRingOffset(-max(t.FocusRingWidth, 2) - 2)
		if !c.Preferences().ReduceMotion {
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
		if !st.initialized || c.Preferences().ReduceMotion || c.WindowHidden() || !c.WindowActive() {
			st.initialized = true
			openness = head.Jump("chevron", target)
		} else {
			openness = head.AnimateTo("chevron", target, toolCallChevronMotion)
		}
	}
	statusLabel := o.Status
	if statusLabel == "" && !o.Busy && !o.Attention && !o.Succeeded && !o.Failed && o.StatusIcon == nil && o.StatusColor.A == 0 {
		statusLabel = status.SessionStatusText(c, status.SessionUnknown)
	}
	hovered := disclose && head.Hovered()
	fullSummary := o.Summary
	if failureText != "" {
		if fullSummary != "" {
			fullSummary += " · " + failureText
		} else {
			fullSummary = failureText
		}
	}
	head.Label(strings.TrimSpace(strings.Join([]string{o.Name, fullSummary, statusLabel, o.Elapsed}, " ")))
	switch {
	case mode == toolHeadGroupContained && openness > 0:
		head.Radius(10, 10, 0, 0)
		face.Radius(10, 10, 0, 0)
	case mode == toolHeadGroupContained:
		head.Radius(10)
		face.Radius(10)
	case mode == toolHeadCall && hasTrailing && showingDetail:
		head.Radius(6, 0, 0, 0)
		face.Radius(6, 0, 0, 0)
	case mode == toolHeadCall && hasTrailing:
		head.Radius(6, 0, 0, 6)
		face.Radius(6, 0, 0, 6)
	case mode == toolHeadCall && showingDetail:
		head.Radius(6, 6, 0, 0)
		face.Radius(6, 6, 0, 0)
	default:
		head.Radius(6)
		face.Radius(6)
	}
	face.FillWidth().MinWidth(0).MinHeight(30).Padding(4, 8).PaddingStart(10).Gap(6).AlignItems(ui.Center)
	if black && disclose {
		// Mark the active heading, including when its card encloses an open detail.
		// A short leading stroke stays distinct from the perimeter of the whole card.
		head.FocusRing(false)
		if hovered || head.FocusVisible() {
			ink, width := t.TextMuted, float32(1)
			if head.FocusVisible() {
				ink, width = t.Focus, max(2, t.FocusRingWidth)
			}
			head.Children(func() {
				ui.Box(c.Key("heading-mark")).Absolute().Start(4).Top(5).Bottom(5).Width(width).
					Background(ink).Radius(1).PassThrough().AccessHidden(true)
			})
		}
	} else if hovered {
		wash := float32(.036)
		if t.Dark {
			wash = .044
		}
		head.Background(t.Text.Alpha(wash))
	}
	retry := o.RetryField || o.PixelOutline
	switch {
	case o.RecapBeam && o.Busy:
		toolCallRecapBeam(c, head)
	case retry && o.Busy:
		button.RetryField(c, head)
	case o.CompactionField && !retry:
		button.SummaryField(c, head, o.Busy)
	case o.Busy && showingDetail && !o.ActivityMarkerOnly && !hasTrailing:
		toolCallActivity(c, head, true)
	}
	iconInk := t.TextMuted.Alpha(.88)
	if o.IconColor.A != 0 && !(o.Busy && retry) {
		iconInk = o.IconColor
		if hovered || showingDetail {
			iconInk = o.IconColor.Mix(t.Text, .14)
		}
	} else if hovered || showingDetail {
		iconInk = t.Text.Mix(t.TextMuted, .32)
	}
	if o.Busy && !retry {
		iconInk = t.Focus.Mix(t.TextMuted, .28)
	}
	if o.Failed {
		iconInk = t.Danger.Mix(t.TextMuted, .14)
	}
	if o.Attention {
		iconInk = t.Warning.Mix(t.TextMuted, .12)
	}
	nameInk := t.Text.Mix(t.TextMuted, .20)
	if hovered || showingDetail {
		nameInk = t.Text.Mix(t.TextMuted, .06)
	}
	summaryInk := t.TextMuted.Mix(t.Text, .15)
	chevronInk := t.TextMuted.Alpha(.62)
	if hovered || showingDetail {
		chevronInk = t.Text.Alpha(.84)
	}
	face.Children(func() {
		nameWidth := o.NameWidth
		if nameWidth <= 0 {
			nameWidth = 92
		}
		if o.Icon != nil {
			ui.Icon(c, o.Icon).Size(14, 14).IgnoreInput(splitLayer).Shrink(0).TextColor(iconInk).AccessHidden(true)
		} else {
			ui.Box(c).Size(14, 14).IgnoreInput(splitLayer).Shrink(0).AccessHidden(true)
		}
		name := ui.Text(c, o.Name).IgnoreInput(splitLayer).FontSize(13).FontWeight(600).TextColor(nameInk).
			Width(nameWidth).MaxWidthPercent(30).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(o.Name)
		showFailure := failureText != "" && (!expandedView || o.ExpandedSummary == "")
		hasDiffStats := !isGroup && filters == nil && o.DiffStats != nil && (o.DiffStats.Added > 0 || o.DiffStats.Deleted > 0)
		dangerInk := t.Danger.Mix(t.Text, .14)
		if !isGroup && filters == nil {
			if !interactiveSummary && !hasDiffStats && !showFailure {
				ui.Text(c, summary).FontSize(12.5).TextColor(summaryInk).Basis(0).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(summary)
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
								AlignItems(ui.Center).Radius(3).Cursor(ui.CursorPointer).FocusRingOffset(1).
								Label(summaryLabel).Tooltip(summaryLabel).OnClick(o.OnOpenSummary)
							linkInk, linkHover, linkPressed := t.Accent, t.AccentHover, t.AccentPressed
							if black {
								linkInk = t.Focus.Mix(t.Text, .08)
								linkHover = t.Focus.Mix(t.Text, .24)
								linkPressed = t.Focus
							} else if t.Dark {
								linkInk = t.Focus.Mix(t.TextMuted, .14)
								linkHover = t.Focus.Mix(t.Text, .18)
								linkPressed = t.Focus.Mix(t.Background, .10)
							}
							ink := linkInk
							switch {
							case btn.Pressed():
								ink = linkPressed
							case btn.Hovered() || btn.FocusVisible():
								ink = linkHover
							}
							btn.Children(func() {
								txt := ui.Text(c, summary).FontSize(12.5).TextColor(ink).MinWidth(0).SingleLine().Ellipsis("…")
								if btn.Hovered() || btn.FocusVisible() {
									txt.Underline()
								}
							})
						} else {
							ui.Text(c, summary).IgnoreInput(splitLayer).FontSize(12.5).TextColor(summaryInk).MinWidth(0).Shrink(1).SingleLine().Ellipsis("…")
						}
					}
					if hasDiffStats {
						ui.Row(c.Key("diff-stats")).IgnoreInput(splitLayer).Shrink(0).Gap(4).AlignItems(ui.Center).Children(func() {
							if o.DiffStats.Added > 0 {
								ui.Text(c, "+"+strconv.Itoa(o.DiffStats.Added)).FontSize(12).FontWeight(500).FontFeatures("tnum").
									TextColor(t.Success).Shrink(0).SingleLine()
							}
							if o.DiffStats.Deleted > 0 {
								ui.Text(c, "−"+strconv.Itoa(o.DiffStats.Deleted)).FontSize(12).FontWeight(500).FontFeatures("tnum").
									TextColor(t.Danger).Shrink(0).SingleLine()
							}
						})
					}
					if showFailure {
						if summary != "" || hasDiffStats {
							ui.Text(c, "·").IgnoreInput(splitLayer).FontSize(12.5).TextColor(t.TextMuted.Alpha(.72)).Shrink(0)
						}
						ui.Text(c, failureText).IgnoreInput(splitLayer).FontSize(12.5).FontWeight(500).TextColor(dangerInk).Shrink(0).SingleLine()
					}
				})
			}
		} else {
			maxNamePct := float32(34)
			if filters != nil {
				face.Padding(0, 8).PaddingStart(10)
				maxNamePct = 23
			}
			measuredName := toolGroupNameWidth(c, o.Name)
			if o.NameWidth > 0 {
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
				count := ui.Row(c.Key("group-count")).IgnoreInput(splitLayer).Padding(1.5, 6).Radius(4).Background(t.Text.Alpha(.06))
				if black {
					count.Background(t.Background).Border(1, t.Border)
				}
				count.MaxWidthPercent(maxPct).MinWidth(0).Gap(4).AlignItems(ui.Center).Tooltip(tip).Children(func() {
					if summary != "" {
						ui.Text(c, summary).FontSize(11).FontWeight(500).FontFeatures("tnum").TextColor(summaryInk).MinWidth(0).SingleLine().Ellipsis("…")
					}
					if showFailure {
						if summary != "" {
							ui.Text(c, "·").FontSize(11).TextColor(t.TextMuted.Alpha(.72)).Shrink(0)
						}
						ui.Text(c, failureText).FontSize(11).FontWeight(600).FontFeatures("tnum").TextColor(dangerInk).Shrink(0).SingleLine()
					}
				})
			}
			if filters != nil {
				filters()
			} else {
				ui.Spacer(c)
			}
		}
		success := o.Succeeded && !o.Busy && !o.Attention && !o.Failed
		if !success && !o.HideStatusText && o.Status != "" {
			pillBg := t.Text.Alpha(.06)
			pillEdge := t.Border.Alpha(.52)
			pillInk := ink
			switch {
			case o.Failed:
				pillBg = t.Danger.Alpha(.12)
				pillEdge = t.Danger.Alpha(.24)
			case o.Attention:
				pillBg = t.Warning.Alpha(.14)
				pillEdge = t.Warning.Alpha(.28)
			case o.StatusColor.A != 0:
				pillBg = o.StatusColor.Alpha(.12)
				pillEdge = o.StatusColor.Alpha(.24)
			default:
				pillInk = t.TextMuted.Mix(t.Text, .22)
			}
			if black {
				pillBg = t.Background
			}
			ui.Row(c.Key("status-pill")).IgnoreInput(splitLayer).Padding(1, 6).Radius(4).Background(pillBg).Border(1, pillEdge).
				MaxWidthPercent(28).MinWidth(0).AlignItems(ui.Center).Tooltip(o.Status).Children(func() {
				ui.Text(c, o.Status).FontSize(11).FontWeight(500).TextColor(pillInk).MinWidth(0).SingleLine().Ellipsis("…")
			})
		}
		if o.Elapsed != "" {
			// Reserve space for typical sub-minute clocks ("12.8 s") while
			// right-aligning longer values against the fixed trailing icons.
			ui.Text(c, o.Elapsed).IgnoreInput(splitLayer).Font("monospace").FontSize(11).FontFeatures("tnum").TextColor(t.TextMuted.Alpha(.82)).
				MinWidth(42).MaxWidthPercent(35).TextAlign(ui.End).SingleLine().Ellipsis("…").Tooltip(o.Elapsed).Shrink(0)
		}
		ui.Box(c).Size(16, 16).IgnoreInput(splitLayer).Shrink(0).Center().AccessHidden(true).Tooltip(statusLabel).Children(func() {
			switch {
			case o.Busy:
				ink := t.Focus
				if retry {
					ink = t.TextMuted
				}
				spinner.Spinner(c, spinner.Options{Size: spinner.Small, Color: ink}).AccessHidden(true)
			case success && o.ResultMark != nil:
				o.ResultMark()
			case !success && o.StatusIcon != nil:
				ui.Icon(c, o.StatusIcon).Size(13, 13).TextColor(ink).AccessHidden(true)
			case !success && !o.Failed && !o.Attention && failureText == "" && o.StatusColor.A != 0:
				ui.Box(c).Size(7, 7).Radius(3.5).Background(ink)
			case !success && !o.Failed && !o.Attention && failureText == "" && o.Status == "":
				ui.Icon(c, icons.CircleDashed()).Size(13, 13).TextColor(t.TextMuted.Alpha(.78)).AccessHidden(true)
			default:
				tone := status.SessionIdle
				switch {
				case o.Attention:
					tone = status.SessionWaiting
				case o.Failed || failureText != "":
					tone = status.SessionError
				}
				status.SessionStatusDot(c, status.SessionStatusOptions{Tone: tone, Label: o.Status}).AccessHidden(true)
			}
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
