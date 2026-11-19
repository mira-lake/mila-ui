package card

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/status"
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
// StatusColor optionally tints the status text and idle mark, for example
// for an explicit approval or denial.
// Attention and failure retain their theme colors.
// Elapsed is formatted by the caller and can be omitted while unknown.
type ToolCallOptions struct {
	Name, Summary, Status, Elapsed string
	// ExpandedSummary replaces the visible header summary while reading the detail.
	// The disclosure keeps the original summary in its accessible name.
	ExpandedSummary                    string
	NameWidth                          float32
	Icon, StatusIcon                   *ui.SVG
	StatusColor                        ui.Color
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
	PixelOutline                bool
	Detail, Actions, ResultMark func()
}

// ToolCall renders one disclosure row. Keep expanded with the invocation so
// streaming content and result updates preserve the reader's choice. Actions
// stay visible while folded. The caller owns execution, timing and approvals.
func ToolCall(c *ui.Context, expanded *bool, o ToolCallOptions) ui.Element {
	t := c.Theme()
	fill, edge := ui.Color{}, t.Border.Alpha(.68)
	if o.Attention {
		fill = t.Warning.Alpha(.06)
		edge = t.Border.Mix(t.Warning, .32)
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Radius(6).Background(fill).Border(1, edge).Role(ui.RoleGroup)
	showingDetail := o.Detail != nil && (expanded == nil || *expanded)
	activeOutline := o.Busy && !o.ActivityMarkerOnly && !o.RecapBeam && !o.CompactionField && !o.RetryField && !o.PixelOutline
	if activeOutline && !showingDetail {
		toolCallActivity(c, root)
	}
	return root.Children(func() {
		var disclosure *bool
		if o.Detail != nil {
			disclosure = expanded
		}
		ToolCallHeader(c.Key("head"), disclosure, o)

		if showingDetail {
			c.Key("detail")
			ui.Column(c).FillWidth().MinWidth(0).Padding(10, 14).Gap(6).Children(o.Detail)
		}
		if o.Actions != nil {
			c.Key("actions")
			ui.Row(c).FillWidth().Wrap().Justify(ui.End).Padding(2, 10, 8).Gap(6).Children(o.Actions)
		}
	})
}

// ToolCallHeader builds the shared single-line tool heading for hosts that
// compose their own body or adjacent action. A non-nil expanded value enables
// disclosure. The returned element can be bound for keyboard focus.
func ToolCallHeader(c *ui.Context, expanded *bool, o ToolCallOptions) ui.Element {
	openness := float32(0)
	if expanded != nil && *expanded {
		openness = 1
	}
	return toolCallHeader(c, expanded, o, openness, nil)
}

func toolCallHeader(c *ui.Context, expanded *bool, o ToolCallOptions, openness float32, filters func()) ui.Element {
	t := c.Theme()
	showingDetail := (expanded == nil && o.Detail != nil) || (expanded != nil && *expanded)
	ink := t.TextMuted
	if o.StatusColor.A != 0 {
		ink = o.StatusColor
	}
	if o.Attention {
		ink = t.Warning.Mix(t.Text, .32)
	}
	if o.Failed {
		ink = t.Danger.Mix(t.Text, .22)
	}
	var face, head ui.Element
	disclose := expanded != nil
	if filters != nil {
		// The toolbar and the disclosure are keyboard siblings. Passive header
		// text and spare space still belong to the full-row disclosure target.
		face = ui.Row(c)
		face.Children(func() {
			head = ui.CollapsibleBase(c.Key("disclose"), expanded).Trigger.Absolute().Start(0).End(0).Top(0).Bottom(0)
		})
	} else if disclose {
		head = ui.CollapsibleBase(c, expanded).Trigger
		face = head
	} else {
		head = ui.Row(c)
		face = head
	}
	if disclose {
		head.Cursor(ui.CursorPointer).FocusRingOffset(-max(t.FocusRingWidth, 2) - 2)
	}
	statusLabel := o.Status
	if statusLabel == "" && !o.Busy && !o.Attention && !o.Succeeded && !o.Failed && o.StatusIcon == nil && o.StatusColor.A == 0 {
		statusLabel = status.SessionStatusText(c, status.SessionUnknown)
	}
	head.Label(strings.TrimSpace(strings.Join([]string{o.Name, o.Summary, statusLabel, o.Elapsed}, " "))).Radius(5)
	face.FillWidth().MinWidth(0).MinHeight(28).Padding(3, 8).Gap(6).Radius(5).AlignItems(ui.Center)
	if disclose && head.Hovered() {
		head.Background(t.Text.Alpha(.032))
	}
	retry := o.RetryField || o.PixelOutline
	switch {
	case o.RecapBeam && o.Busy:
		toolCallRecapBeam(c, head)
	case retry && o.Busy:
		button.RetryField(c, head)
	case o.CompactionField && !retry:
		button.SummaryField(c, head, o.Busy)
	case o.Busy && showingDetail && !o.ActivityMarkerOnly:
		toolCallActivity(c, head)
	}
	face.Children(func() {
		nameWidth := o.NameWidth
		if nameWidth <= 0 {
			nameWidth = 92
		}
		if o.Icon != nil {
			ui.Icon(c, o.Icon).Size(14, 14).Shrink(0).TextColor(t.TextMuted).AccessHidden(true)
		} else {
			ui.Box(c).Size(14, 14).Shrink(0).AccessHidden(true)
		}
		name := ui.Text(c, o.Name).FontSize(13).FontWeight(600).TextColor(t.Text.Mix(t.TextMuted, .4)).
			Width(nameWidth).MaxWidthPercent(30).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(o.Name)
		summary := o.Summary
		if o.ExpandedSummary != "" && (openness > .5 || (expanded == nil && showingDetail)) {
			summary = o.ExpandedSummary
		}
		caption := ui.Text(c, summary).FontSize(12).TextColor(t.TextMuted).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(summary)
		if filters == nil {
			caption.Basis(0).Grow(1)
		} else {
			face.Padding(0, 8)
			name.Width(min(nameWidth, toolGroupNameWidth(c, o.Name))).MaxWidthPercent(23)
			caption.FontSize(11).FontFeatures("tnum").MaxWidthPercent(24)
			filters()
		}
		success := o.Succeeded && !o.Busy && !o.Attention && !o.Failed
		if !success && !o.HideStatusText && o.Status != "" {
			ui.Text(c, o.Status).FontSize(11).TextColor(ink).MaxWidthPercent(28).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(o.Status)
		}
		if o.Elapsed != "" {
			// Keep eight clock characters available across live updates. Longer
			// values grow toward the summary, leaving the trailing icons anchored.
			ui.Text(c, o.Elapsed).Font("monospace").FontSize(11).TextColor(t.TextMuted).
				MinWidth(56).MaxWidthPercent(35).TextAlign(ui.End).SingleLine().Ellipsis("…").Tooltip(o.Elapsed).Shrink(0)
		}
		ui.Box(c).Size(16, 16).Shrink(0).Center().AccessHidden(true).Tooltip(statusLabel).Children(func() {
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
				ui.Icon(c, o.StatusIcon).Size(16, 16).TextColor(ink).AccessHidden(true)
			case !success && !o.Failed && !o.Attention && o.StatusColor.A != 0:
				ui.Box(c).Size(7, 7).Radius(3.5).Background(ink)
			default:
				tone := status.SessionIdle
				switch {
				case o.Failed:
					tone = status.SessionError
				case o.Attention:
					tone = status.SessionWaiting
				case !success && o.Status == "":
					tone = status.SessionUnknown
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
			ui.Icon(c, arrow).Size(13, 13).Shrink(0).TextColor(t.TextMuted).Rotate(angle).AccessHidden(true)
		} else {
			ui.Box(c).Size(13, 13).Shrink(0).AccessHidden(true)
		}
	})
	return head
}
