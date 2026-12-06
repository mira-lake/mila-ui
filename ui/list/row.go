package list

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	rowHeight    = float32(28)
	leadingWidth = theme.IconSmall
)

// Item describes one information object. ID must be nonempty and unique within
// its list; it must not change when Title, order or other facts change.
// Disabled blocks activation and actions; native selection remains available
// for inspection. Leading, Trailing and Actions run synchronously in reserved
// width slots; callbacks must not retain Context or elements. Leading takes
// precedence over Icon, while RowOptions.Timeline takes precedence over both.
// Time is caller-formatted text, never a clock or an inferred timestamp.
type Item struct {
	ID, Title, Context, Time string
	Icon                     *ui.SVG
	// Leading renders custom content centered inside the 14×14 leading slot
	// when non-nil, taking precedence over Icon. RowOptions.Timeline still
	// occupies the leading gutter when true. Callbacks run synchronously and
	// must not retain Context or elements.
	Leading           func(*ui.Context)
	Disabled          bool
	Trailing, Actions func(*ui.Context)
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
	return renderRow(c, item, o, false)
}

func renderRow(c *ui.Context, item Item, o RowOptions, hostOwnsKeyboard bool) ui.Element {
	t := c.Theme()
	tok := theme.TokensOf(c)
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
	titleWidth, _ := c.MeasureText(0, ui.Span{Text: item.Title, Font: t.Font, Size: tok.Typography.Label, Weight: 500})
	row := ui.Row(c).FillWidth().MinWidth(0).Height(rowHeight).Padding(0, 6).
		Gap(6).Radius(tok.Radius.Control).AlignItems(ui.Center).Disabled(o.Disabled)
	if o.Flush {
		row.Padding(0)
	}
	childDisabled := item.Disabled && !row.IsDisabled()
	interactive := !row.IsDisabled() && !childDisabled
	// The native List owns presses on the row; only observe hover here.
	hovered := interactive && row.Hovered()
	if o.Selected || tok.Mode == theme.AppearanceBlack && hovered {
		fill, edge := tok.Selection.Surface, tok.Selection.Border
		switch {
		case !o.Selected:
			fill, edge = tok.Surface.Canvas, tok.Border.Strong
		case hovered && tok.Mode != theme.AppearanceBlack:
			fill = tok.Selection.SurfaceHover
		case !interactive:
			edge = tok.Disabled.Border
		}
		radius := tok.Radius.Control
		row.Background(fill).DrawOver(func(painter *ui.Painter, r ui.Rect) {
			painter.Stroke(r, edge, radius, theme.BorderWidthBase)
		})
	} else {
		tok.ApplyInteractive(row, false, hovered, false).Border(0, ui.Transparent).Radius(tok.Radius.Control)
	}
	iconColor := tok.Text.Muted
	switch {
	case o.Selected:
		iconColor = tok.Selection.Mark
	case hovered:
		iconColor = tok.Text.Secondary
	}
	contextColor, timeColor := tok.Text.Muted, tok.Text.Tertiary
	if o.Selected || hovered {
		contextColor, timeColor = tok.Text.Secondary, tok.Text.Secondary
	}
	row.Children(func() {
		c.Key("leading")
		if o.Timeline {
			hairline := tok.Border.Hairline
			marker := iconColor
			if !interactive {
				marker = tok.Disabled.Icon
			}
			ui.Box(c).Size(leadingWidth, rowHeight).Shrink(0).AccessHidden(true).Draw(func(painter *ui.Painter, r ui.Rect) {
				x, y := r.X+r.W/2, r.Y+r.H/2
				if !o.First {
					painter.Fill(ui.Rect{X: x - .5, Y: r.Y, W: 1, H: r.H/2 - 5}, hairline, 0)
				}
				if !o.Last {
					painter.Fill(ui.Rect{X: x - .5, Y: y + 5, W: 1, H: r.H/2 - 5}, hairline, 0)
				}
				painter.Stroke(ui.Rect{X: x - 2.75, Y: y - 2.75, W: 5.5, H: 5.5}, marker, 2.75, 1.25)
			})
		} else if item.Leading != nil {
			ui.Row(c).Size(leadingWidth, leadingWidth).Shrink(0).Justify(ui.Center).AlignItems(ui.Center).Disabled(childDisabled).Children(func() {
				item.Leading(c)
			})
		} else if item.Icon != nil {
			ui.Icon(c, item.Icon).Size(leadingWidth, leadingWidth).Shrink(0).TextColor(iconColor).Disabled(childDisabled).AccessHidden(true)
		} else if o.ReserveLeading {
			ui.Box(c).Size(leadingWidth, leadingWidth).Shrink(0).AccessHidden(true)
		}
		c.Key("content")
		ui.Row(c).Grow(1).MinWidth(0).Gap(6).AlignItems(ui.Center).Disabled(childDisabled).Children(func() {
			c.Key("title")
			if o.OnActivate != nil {
				// The row summary owns activation independently of its trailing actions.
				name := ui.ButtonBase(c).Label(item.Title).Description(detail).Tooltip(tooltip).Height(rowHeight).
					Width(titleWidth).MinWidth(0).Shrink(1).Radius(tok.Radius.Control).FontWeight(500).TextColor(tok.Text.Primary).
					OnClick(o.OnActivate).OnShortcut(0, ui.KeyEnter, o.OnActivate)
				tok.ConfigureFocusRing(name, false).FocusRingOffset(0)
				if !name.IsDisabled() && name.Pressed() {
					name.TextColor(tok.Text.Secondary)
				}
				name.Children(func() {
					ui.Text(c, item.Title).FontSize(tok.Typography.Label).FontWeight(500).SingleLine().Ellipsis("…").MinWidth(0)
				})
			} else {
				ui.Text(c, item.Title).FontSize(tok.Typography.Label).FontWeight(500).TextColor(tok.Text.Primary).
					SingleLine().Ellipsis("…").Description(detail).Tooltip(tooltip).Width(titleWidth).MinWidth(0).Shrink(1)
			}
			if item.Context != "" {
				c.Key("context")
				// A zero flex basis gives context only the space left after the
				// name. Weighted shrinking would still shave a fraction from a
				// short name and trigger an unnecessary native ellipsis.
				ui.Row(c).Basis(0).Grow(1).MinWidth(0).Gap(5).AlignItems(ui.Center).Clip().Children(func() {
					ui.Text(c, "·").FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
					ui.Text(c, item.Context).FontSize(tok.Typography.Caption).TextColor(contextColor).
						SingleLine().Ellipsis("…").Tooltip(item.Context).Grow(1).MinWidth(0)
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
					ui.Text(c, item.Time).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextColor(timeColor).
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
			actions := ui.Row(c).Width(width).Shrink(0).Justify(ui.End).AlignItems(ui.Center).Disabled(childDisabled).
				Children(func() { item.Actions(c) })
			if o.RevealActions {
				overlay.ApplyActionReveal(c, row, actions, overlay.ActionRevealOptions{
					Revealed:              o.ActionsRevealed,
					IgnoreInputWhenHidden: hostOwnsKeyboard,
				})
			}
		}
	})
	return row
}
