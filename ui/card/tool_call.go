package card

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"strings"
)

// ToolCallOptions describes a single invocation. All displayed strings are
// caller-localized. Detail and Actions build synchronously on this frame.
// Busy enables a small activity marker; Attention tints a pending decision.
// Elapsed is formatted by the caller and can be omitted while unknown.
type ToolCallOptions struct {
	Name, Summary, Status, Elapsed string
	Icon, StatusIcon               *ui.SVG
	Busy, Attention, Failed        bool
	Detail, Actions                func()
}

// ToolCall renders one disclosure row. Keep expanded with the invocation so
// streaming content and result updates preserve the reader's choice. Actions
// stay visible while folded. The caller owns execution, timing and approvals.
func ToolCall(c *ui.Context, expanded *bool, o ToolCallOptions) ui.Element {
	t := c.Theme()
	fill, edge, ink := t.Surface, t.Border.Mix(t.Surface, .32), t.TextMuted
	if o.Attention {
		fill = fill.Mix(t.Warning, .055)
		edge = edge.Mix(t.Warning, .32)
		ink = t.Warning.Mix(t.Text, .32)
	}
	if o.Failed {
		ink = t.Danger.Mix(t.Text, .22)
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Radius(9).Background(fill).Border(1, edge).Role(ui.RoleGroup)
	return root.Children(func() {
		c.Key("head")
		var head ui.Element
		disclose := expanded != nil && o.Detail != nil
		if disclose {
			head = ui.CollapsibleBase(c, expanded).Trigger.Cursor(ui.CursorPointer)
		} else {
			head = ui.Row(c)
		}
		head.Label(strings.TrimSpace(strings.Join([]string{o.Name, o.Summary, o.Status, o.Elapsed}, " "))).FillWidth().MinWidth(0).MinHeight(42).Padding(6, 10).Gap(8).Radius(8).AlignItems(ui.Center)
		if disclose && head.Hovered() {
			head.Background(t.Text.Alpha(.032))
		}
		head.Children(func() {
			if o.Icon != nil {
				ui.Box(c).Size(24, 24).Radius(6).Background(t.Text.Alpha(.045)).Center().Shrink(0).Children(func() { ui.Icon(c, o.Icon).Size(14, 14).TextColor(t.TextMuted).AccessHidden(true) })
			}
			ui.Text(c, o.Name).FontSize(13).FontWeight(600).MinWidth(0).SingleLine()
			ui.Text(c, o.Summary).FontSize(12).TextColor(t.TextMuted).MinWidth(0).Grow(1).SingleLine()
			if o.Busy && !c.Preferences().ReduceMotion {
				ui.Spinner(c).Size(12, 12).TextColor(ink).AccessHidden(true)
			} else if o.StatusIcon != nil {
				ui.Icon(c, o.StatusIcon).Size(13, 13).TextColor(ink).AccessHidden(true)
			}
			ui.Text(c, o.Status).FontSize(11).TextColor(ink).Shrink(0).SingleLine()
			if o.Elapsed != "" {
				ui.Text(c, o.Elapsed).FontSize(11).TextColor(t.TextMuted).Shrink(0)
			}
			if disclose {
				arrow := icons.ChevronRight()
				if *expanded {
					arrow = icons.ChevronDown()
				}
				ui.Icon(c, arrow).Size(13, 13).Shrink(0).TextColor(t.TextMuted).AccessHidden(true)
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
