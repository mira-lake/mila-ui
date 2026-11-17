package list

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	rowHeight    = float32(28)
	nameSize     = float32(13)
	leadingWidth = float32(14)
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
// 44 and 28 DIP). Slots should fit these widths, including at narrow sizes.
// Timeline adds a marker and rail in the leading gutter; First and Last trim
// the rail at the corresponding marker. No chronology or status is inferred.
type RowOptions struct {
	Disabled              bool
	Timeline, First, Last bool
	// ReserveLeading keeps mixed icon and plain rows on one reading edge.
	ReserveLeading bool
	// Flush leaves horizontal insets to the containing surface.
	Flush bool
	// RevealActions hides action ink at rest, without changing the slot width.
	// ActionsRevealed lets a native host reveal actions for its keyboard row.
	RevealActions, ActionsRevealed bool
	// Selected emphasizes the marker of the caller's inspection selection.
	Selected                    bool
	TrailingWidth, ActionsWidth float32
	OnActivate                  func()
}

// Row builds a 28-DIP information row. The title has priority over auxiliary
// context; both elide on one line and expose their full text through tooltips.
// Use a stable c.Key before construction when composing standalone rows.
// Action controls retain their slots. RevealActions optionally hides their ink
// until row hover or focus; the default keeps them visible.
func Row(c *ui.Context, item Item, o RowOptions) ui.Element {
	t := c.Theme()
	muted := t.TextMuted
	if o.Selected {
		muted = theme.Colors(t.Dark).Secondary
	}
	childDisabled := item.Disabled && !o.Disabled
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
	titleWidth, _ := c.MeasureText(0, ui.Span{Text: item.Title, Font: t.Font, Size: nameSize, Weight: 500})
	row := ui.Row(c).FillWidth().MinWidth(0).Height(rowHeight).Padding(0, 6).
		Gap(6).AlignItems(ui.Center).Disabled(o.Disabled)
	if o.Flush {
		row.Padding(0)
	}
	childDisabled = item.Disabled && !row.IsDisabled()
	row.Children(func() {
		c.Key("leading")
		if o.Timeline {
			marker := t.TextMuted
			if o.Selected {
				marker = theme.EmphasisColor(c, ui.Transparent)
			}
			if childDisabled {
				marker = marker.Alpha(.5)
			}
			ui.Box(c).Size(leadingWidth, rowHeight).Shrink(0).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
				x, y := r.X+r.W/2, r.Y+r.H/2
				if !o.First {
					p.Fill(ui.Rect{X: x - .5, Y: r.Y, W: 1, H: r.H/2 - 5}, t.Border, 0)
				}
				if !o.Last {
					p.Fill(ui.Rect{X: x - .5, Y: y + 5, W: 1, H: r.H/2 - 5}, t.Border, 0)
				}
				p.Stroke(ui.Rect{X: x - 2.75, Y: y - 2.75, W: 5.5, H: 5.5}, marker, 2.75, 1.25)
			})
		} else if item.Icon != nil {
			ui.Icon(c, item.Icon).Size(leadingWidth, leadingWidth).Shrink(0).TextColor(muted).Disabled(childDisabled).AccessHidden(true)
		} else if o.ReserveLeading {
			ui.Box(c).Size(leadingWidth, leadingWidth).Shrink(0).AccessHidden(true)
		}
		c.Key("content")
		ui.Row(c).Grow(1).MinWidth(0).Gap(6).AlignItems(ui.Center).Disabled(childDisabled).Children(func() {
			c.Key("title")
			if o.OnActivate != nil {
				name := ui.ButtonBase(c).Label(item.Title).Description(detail).Tooltip(tooltip).Height(rowHeight).
					Width(titleWidth).MinWidth(0).Shrink(1).Radius(t.Radius).FontWeight(500).TextColor(t.Text).FocusRingOffset(0).
					OnClick(o.OnActivate).OnShortcut(0, ui.KeyEnter, o.OnActivate)
				highlight := !name.IsDisabled() && (name.Hovered() || name.FocusVisible())
				if highlight && !o.Selected {
					name.TextColor(theme.EmphasisColor(c, ui.Transparent))
				}
				name.Children(func() {
					label := ui.Text(c, item.Title).FontSize(nameSize).FontWeight(500).SingleLine().Ellipsis("…").MinWidth(0)
					if highlight {
						label.Underline()
					}
				})
			} else {
				ui.Text(c, item.Title).FontSize(nameSize).FontWeight(500).TextColor(t.Text).
					SingleLine().Ellipsis("…").Description(detail).Tooltip(tooltip).Width(titleWidth).MinWidth(0).Shrink(1)
			}
			if item.Context != "" {
				c.Key("context")
				// A zero flex basis gives context only the space left after the
				// name. Weighted shrinking would still shave a fraction from a
				// short name and trigger an unnecessary native ellipsis.
				ui.Box(c).Basis(0).Grow(1).MinWidth(0).Clip().Children(func() {
					ui.Text(c, item.Context).FontSize(theme.FontCaption).TextColor(muted).
						SingleLine().Ellipsis("…").Tooltip(item.Context).FillWidth().MinWidth(0)
				})
			}
		})
		if item.Trailing != nil || item.Time != "" {
			width := o.TrailingWidth
			if width <= 0 {
				width = 44
			}
			c.Key("trailing")
			ui.Row(c).Width(width).MinWidth(0).Shrink(0).Justify(ui.End).AlignItems(ui.Center).Disabled(childDisabled).Children(func() {
				if item.Trailing != nil {
					item.Trailing(c)
				} else {
					ui.Text(c, item.Time).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(muted).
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
			actions := ui.Row(c).Width(width).Shrink(0).AlignItems(ui.Center).Disabled(childDisabled).
				Children(func() { item.Actions(c) })
			if o.RevealActions && !o.ActionsRevealed && !row.Hovered() && !row.FocusWithin() {
				actions.Opacity(0).IgnoreInput(true)
			}
		}
	})
	return row
}
