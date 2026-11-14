package list

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Item describes one information object. ID must be nonempty and unique within
// its list; it must not change when Title, order or other facts change.
// Disabled blocks activation and actions; native selection remains available
// for inspection. Trailing and Actions run synchronously in reserved width
// slots; callbacks must not retain Context or elements. Time is caller-formatted
// text, never a clock or an inferred timestamp.
type Item struct {
	ID, Title, Context, Time string
	Icon                     *ui.SVG
	Disabled                 bool
	Trailing, Actions        func(*ui.Context)
}

// RowOptions configures a row's current-build composition. OnActivate handles
// the title button only; its native parent list handles selection separately.
// TrailingWidth and ActionsWidth reserve stable slots when supplied (defaults
// 48 and 28 DIP). Slots should fit these widths, including at narrow sizes.
// Timeline adds a marker and rail in the leading gutter; First and Last trim
// the rail at the corresponding marker. No chronology or status is inferred.
type RowOptions struct {
	Disabled                    bool
	Timeline, First, Last       bool
	TrailingWidth, ActionsWidth float32
	OnActivate                  func()
}

// Row builds a 32-DIP information row. The title has priority over auxiliary
// context; both elide on one line and expose their full text through tooltips.
// Use a stable c.Key before construction when composing standalone rows.
// Action controls remain visible and retain their slots on hover and focus.
func Row(c *ui.Context, item Item, o RowOptions) ui.Element {
	t := c.Theme()
	disabled := o.Disabled || item.Disabled
	detail := item.Context
	if item.Time != "" {
		if detail != "" {
			detail += " · "
		}
		detail += item.Time
	}
	tooltip := item.Title
	if detail != "" {
		tooltip += "\n" + detail
	}
	// Explicit intrinsic widths preserve name priority even when a native
	// button's child text is measured under a narrow flex constraint.
	titleWidth, _ := c.MeasureText(0, ui.Span{Text: item.Title, Font: t.Font, Size: theme.FontBody})
	row := ui.Row(c).FillWidth().MinWidth(0).Height(32).Padding(0, 6).
		Gap(6).AlignItems(ui.Center).Disabled(disabled)
	row.Children(func() {
		c.Key("leading")
		if o.Timeline {
			ui.Box(c).Size(16, 32).Shrink(0).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
				x, y := r.X+r.W/2, r.Y+r.H/2
				if !o.First {
					p.Fill(ui.Rect{X: x - .5, Y: r.Y, W: 1, H: r.H/2 - 4}, t.Border, 0)
				}
				if !o.Last {
					p.Fill(ui.Rect{X: x - .5, Y: y + 4, W: 1, H: r.H/2 - 4}, t.Border, 0)
				}
				p.Fill(ui.Rect{X: x - 3, Y: y - 3, W: 6, H: 6}, t.TextMuted, 3)
			})
		} else if item.Icon != nil {
			ui.Icon(c, item.Icon).Size(16, 16).Shrink(0).TextColor(t.TextMuted).AccessHidden(true)
		}
		c.Key("content")
		ui.Row(c).Grow(1).MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
			c.Key("title")
			if o.OnActivate != nil {
				ui.ButtonBase(c).Label(item.Title).Description(detail).Tooltip(tooltip).Height(28).
					Width(titleWidth).MinWidth(0).Shrink(1).Radius(t.Radius).TextColor(t.Text).
					OnClick(o.OnActivate).Children(func() {
					ui.Text(c, item.Title).FontSize(theme.FontBody).SingleLine().Ellipsis("…").MinWidth(0)
				})
			} else {
				ui.Text(c, item.Title).FontSize(theme.FontBody).TextColor(t.Text).
					SingleLine().Ellipsis("…").Description(detail).Tooltip(tooltip).Width(titleWidth).MinWidth(0).Shrink(1)
			}
			if item.Context != "" {
				c.Key("context")
				// A zero flex basis gives context only the space left after the
				// name. Weighted shrinking would still shave a fraction from a
				// short name and trigger an unnecessary native ellipsis.
				ui.Box(c).Basis(0).Grow(1).MinWidth(0).MaxWidth(160).Clip().Children(func() {
					ui.Text(c, item.Context).FontSize(theme.FontCaption).TextColor(t.TextMuted).
						SingleLine().Ellipsis("…").Tooltip(item.Context).FillWidth().MinWidth(0)
				})
			}
		})
		if item.Trailing != nil || item.Time != "" {
			width := o.TrailingWidth
			if width <= 0 {
				width = 48
			}
			c.Key("trailing")
			ui.Row(c).Width(width).MinWidth(0).Shrink(0).Justify(ui.End).AlignItems(ui.Center).Children(func() {
				if item.Trailing != nil {
					item.Trailing(c)
				} else {
					ui.Text(c, item.Time).FontSize(theme.FontCaption).TextColor(t.TextMuted).
						SingleLine().Ellipsis("…").MinWidth(0).Tooltip(item.Time)
				}
			})
		}
		if item.Actions != nil {
			width := o.ActionsWidth
			if width <= 0 {
				width = 28
			}
			c.Key("actions")
			ui.Row(c).Width(width).Shrink(0).AlignItems(ui.Center).Children(func() { item.Actions(c) })
		}
	})
	return row
}
