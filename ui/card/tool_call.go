package card

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/spinner"
)

// ToolCallOptions describes a single invocation. All displayed strings are
// caller-localized. Detail and Actions build synchronously on this frame.
// Busy enables a small activity marker; Attention tints a pending decision.
// Succeeded presents an idle successful result with a quiet checkmark; Status
// still supplies its accessible description.
// NameWidth sets the preferred tool-name column in DIP (default 92). Supply
// the same width to adjacent calls to align their summaries. Narrow rows cap
// the name column at 30 percent.
// ResultMark optionally provides a 16-DIP decorative mark for a successful
// invocation, such as a segmented plan-progress ring.
// StatusIcon sets the idle status symbol. Without one, a failure gets an alert,
// a pending decision gets a clock, and an ordinary record gets a small solid dot.
// StatusColor optionally tints the status text and idle status symbol.
// Attention and failure retain their theme colors.
// Elapsed is formatted by the caller and can be omitted while unknown.
type ToolCallOptions struct {
	Name, Summary, Status, Elapsed     string
	NameWidth                          float32
	Icon, StatusIcon                   *ui.SVG
	StatusColor                        ui.Color
	Busy, Attention, Failed, Succeeded bool
	Detail, Actions, ResultMark        func()
}

// ToolCall renders one disclosure row. Keep expanded with the invocation so
// streaming content and result updates preserve the reader's choice. Actions
// stay visible while folded. The caller owns execution, timing and approvals.
func ToolCall(c *ui.Context, expanded *bool, o ToolCallOptions) ui.Element {
	t := c.Theme()
	fill, edge, ink := ui.Color{}, t.Border.Alpha(.68), t.TextMuted
	if o.StatusColor.A != 0 {
		ink = o.StatusColor
	}
	if o.Attention {
		fill = t.Warning.Alpha(.06)
		edge = t.Border.Mix(t.Warning, .32)
		ink = t.Warning.Mix(t.Text, .32)
	}
	if o.Failed {
		ink = t.Danger.Mix(t.Text, .22)
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Radius(6).Background(fill).Border(1, edge).Role(ui.RoleGroup)
	if o.Busy {
		toolCallActivity(c, root)
	}
	return root.Children(func() {
		c.Key("head")
		var head ui.Element
		disclose := expanded != nil && o.Detail != nil
		if disclose {
			head = ui.CollapsibleBase(c, expanded).Trigger.Cursor(ui.CursorPointer)
		} else {
			head = ui.Row(c)
		}
		head.Label(strings.TrimSpace(strings.Join([]string{o.Name, o.Summary, o.Status, o.Elapsed}, " "))).FillWidth().MinWidth(0).MinHeight(28).Padding(3, 8).Gap(6).Radius(5).AlignItems(ui.Center)
		if disclose && head.Hovered() {
			head.Background(t.Text.Alpha(.032))
		}
		head.Children(func() {
			nameWidth := o.NameWidth
			if nameWidth <= 0 {
				nameWidth = 92
			}
			if o.Icon != nil {
				ui.Icon(c, o.Icon).Size(14, 14).Shrink(0).TextColor(t.TextMuted).AccessHidden(true)
			} else {
				ui.Box(c).Size(14, 14).Shrink(0).AccessHidden(true)
			}
			ui.Text(c, o.Name).FontSize(13).FontWeight(600).Width(nameWidth).MaxWidthPercent(30).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(o.Name)
			ui.Text(c, o.Summary).FontSize(12).TextColor(t.TextMuted).MinWidth(0).Basis(0).Grow(1).SingleLine().Ellipsis("…").Tooltip(o.Summary)
			success := o.Succeeded && !o.Busy && !o.Attention && !o.Failed
			if !success && o.Status != "" {
				ui.Text(c, o.Status).FontSize(11).TextColor(ink).MaxWidthPercent(28).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(o.Status)
			}
			if o.Elapsed != "" {
				// Keep eight clock characters available across live updates. Longer
				// values grow toward the summary, leaving the trailing icons anchored.
				ui.Text(c, o.Elapsed).Font("monospace").FontSize(11).TextColor(t.TextMuted).
					MinWidth(56).MaxWidthPercent(35).TextAlign(ui.End).SingleLine().Ellipsis("…").Tooltip(o.Elapsed).Shrink(0)
			}
			if success && o.ResultMark != nil {
				ui.Box(c).Size(16, 16).Shrink(0).Center().AccessHidden(true).Children(o.ResultMark)
			} else if success {
				ui.Icon(c, icons.CircleCheck()).Size(16, 16).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
			} else if o.Busy {
				spinner.Spinner(c, spinner.Options{Size: spinner.Small, Color: t.Focus}).AccessHidden(true)
			} else {
				mark := o.StatusIcon
				if mark == nil {
					switch {
					case o.Failed:
						mark = icons.CircleAlert()
					case o.Attention:
						mark = icons.Clock()
					}
				}
				if mark != nil {
					ui.Icon(c, mark).Size(16, 16).Shrink(0).TextColor(ink).AccessHidden(true)
				} else {
					ui.Box(c).Size(16, 16).Shrink(0).Center().AccessHidden(true).Children(func() {
						ui.Box(c).Size(6, 6).Radius(3).Background(ink)
					})
				}
			}
			if disclose {
				arrow := icons.ChevronRight()
				if *expanded {
					arrow = icons.ChevronDown()
				}
				ui.Icon(c, arrow).Size(13, 13).Shrink(0).TextColor(t.TextMuted).AccessHidden(true)
			} else {
				ui.Box(c).Size(13, 13).Shrink(0).AccessHidden(true)
			}
		})
		if o.Detail != nil && (expanded == nil || *expanded) {
			c.Key("detail")
			ui.Column(c).FillWidth().MinWidth(0).Padding(10, 14).Gap(6).Children(o.Detail)
		}
		if o.Actions != nil {
			c.Key("actions")
			ui.Row(c).FillWidth().Wrap().Padding(2, 10, 8).Gap(6).Children(o.Actions)
		}
	})
}
