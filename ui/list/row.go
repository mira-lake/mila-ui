package list

import (
	"strings"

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
	Leading           func()
	Disabled          bool
	Trailing, Actions func()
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
// context; both elide on one line and attach tooltips only when truncated or
// when auxiliary context is clipped from view.
// Use a stable c.Key before construction when composing standalone rows.
// Action controls retain their slots. RevealActions optionally hides their ink
// until row hover or focus; the default keeps them visible.
func Row(c *ui.Context, item Item, o RowOptions) ui.Element {
	return renderRow(c, item, o, false)
}

type textMeasureKey struct {
	text     string
	font     string
	size     float32
	weight   int
	features string
	lang     string
	zoom     float32
}

type rowMeasureCache struct {
	titleKey   textMeasureKey
	titleW     float32
	titleReady bool

	contextKey   textMeasureKey
	contextW     float32
	contextReady bool

	timeKey   textMeasureKey
	timeW     float32
	timeReady bool
}

func measureCached(c *ui.Context, key *textMeasureKey, width *float32, ready *bool, next textMeasureKey) float32 {
	if *ready && *key == next {
		return *width
	}
	w, _ := c.MeasureText(0, ui.Span{
		Text:     next.text,
		Font:     next.font,
		Size:     next.size,
		Weight:   next.weight,
		Features: next.features,
		Lang:     next.lang,
	})
	*key = next
	*width = w
	*ready = true
	return w
}

func hasEmbeddedNewline(s string) bool {
	return strings.IndexAny(s, "\r\n") >= 0
}

func textTruncated(text string, intrinsicWidth, layoutWidth float32) bool {
	if text == "" {
		return false
	}
	if hasEmbeddedNewline(text) {
		return true
	}
	return layoutWidth > 0 && intrinsicWidth > layoutWidth+0.5
}

func renderRow(c *ui.Context, item Item, o RowOptions, hostOwnsKeyboard bool) ui.Element {
	tok := theme.TokensOf(c)
	detail := item.Context
	if item.Time != "" && item.Trailing == nil {
		if detail != "" {
			detail += " · " + item.Time
		} else {
			detail = item.Time
		}
	}
	row := ui.Row(c).FillWidth().MinWidth(0).Height(rowHeight).Padding(0, 6).
		Gap(6).Radius(tok.Radius.Control).AlignItems(ui.Center).Disabled(o.Disabled)
	if o.Flush {
		row.Padding(0)
	}
	metrics := ui.Local(row, "list-row-metrics", func() rowMeasureCache { return rowMeasureCache{} })
	locale := c.Locale()
	zoom := c.Zoom()
	// Explicit intrinsic widths preserve name priority even when a native
	// button's child text is measured under a narrow flex constraint.
	titleWidth := measureCached(c, &metrics.titleKey, &metrics.titleW, &metrics.titleReady, textMeasureKey{
		text:   item.Title,
		font:   tok.Typography.UIFont,
		size:   tok.Typography.Label,
		weight: 500,
		lang:   locale,
		zoom:   zoom,
	})
	childDisabled := item.Disabled && !row.IsDisabled()
	interactive := !row.IsDisabled() && !childDisabled
	// The native List owns presses on the row; only observe hover here.
	hovered := interactive && row.Hovered()
	if o.Selected {
		fill := tok.Selection.Surface
		if hovered && !tok.Traits.FlatRestingSurfaces {
			fill = tok.Selection.SurfaceHover
		}
		row.Background(fill).Border(0, ui.Transparent).Radius(tok.Radius.Control)
		if !o.Timeline && !o.Flush {
			mark := tok.Selection.Mark
			if !interactive {
				mark = tok.Disabled.Icon
			}
			rtl := c.Direction() == ui.RightToLeft
			row.Draw(func(painter *ui.Painter, r ui.Rect) {
				if r.W <= 0 || r.H <= 0 {
					return
				}
				const inset, width = float32(1.5), float32(2.5)
				x := r.X + inset
				if rtl {
					x = r.X + r.W - inset - width
				}
				vPad := min(float32(4), r.H*0.22)
				painter.Fill(ui.Rect{X: x, Y: r.Y + vPad, W: width, H: r.H - 2*vPad}, mark, width/2)
			})
		}
	} else if tok.Traits.StrokeElevation && hovered {
		edge := tok.Border.Strong
		radius := tok.Radius.Control
		row.Background(tok.Surface.Canvas).Border(0, ui.Transparent).Radius(radius).DrawOver(func(painter *ui.Painter, r ui.Rect) {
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
			rail := tok.Border.Control
			marker := iconColor
			if !interactive {
				marker = tok.Disabled.Icon
			}
			strokeMarker := tok.Traits.StrokeElevation
			halo := tok.Selection.SurfacePressed
			if !interactive {
				halo = tok.Disabled.Border
			}
			ui.Box(c).Size(leadingWidth, rowHeight).Shrink(0).AccessHidden(true).Draw(func(painter *ui.Painter, r ui.Rect) {
				x, y := r.X+r.W/2, r.Y+r.H/2
				const railW = float32(1.5)
				gap := float32(3.5)
				if o.Selected {
					if strokeMarker {
						gap = 5
					} else {
						gap = 4.5
					}
				}
				if !o.First {
					if h := r.H/2 - gap; h > 0 {
						painter.Fill(ui.Rect{X: x - railW/2, Y: r.Y, W: railW, H: h}, rail, 0)
					}
				}
				if !o.Last {
					if h := r.H/2 - gap; h > 0 {
						painter.Fill(ui.Rect{X: x - railW/2, Y: y + gap, W: railW, H: h}, rail, 0)
					}
				}
				if o.Selected {
					if strokeMarker {
						painter.Stroke(ui.Rect{X: x - 5, Y: y - 5, W: 10, H: 10}, marker, 5, 1)
						painter.Fill(ui.Rect{X: x - 2.75, Y: y - 2.75, W: 5.5, H: 5.5}, marker, 2.75)
					} else {
						painter.Fill(ui.Rect{X: x - 5.5, Y: y - 5.5, W: 11, H: 11}, halo, 5.5)
						painter.Fill(ui.Rect{X: x - 3.25, Y: y - 3.25, W: 6.5, H: 6.5}, marker, 3.25)
					}
				} else {
					painter.Stroke(ui.Rect{X: x - 3.5, Y: y - 3.5, W: 7, H: 7}, marker, 3.5, 1.5)
				}
			})
		} else if item.Leading != nil {
			ui.Row(c).Size(leadingWidth, leadingWidth).Shrink(0).Justify(ui.Center).AlignItems(ui.Center).Disabled(childDisabled).Children(func() {
				item.Leading()
			})
		} else if item.Icon != nil {
			ui.Icon(c, item.Icon).Size(leadingWidth, leadingWidth).Shrink(0).TextColor(iconColor).Disabled(childDisabled).AccessHidden(true)
		} else if o.ReserveLeading {
			ui.Box(c).Size(leadingWidth, leadingWidth).Shrink(0).AccessHidden(true)
		}
		c.Key("content")
		content := ui.Row(c).Grow(1).MinWidth(0).Gap(6).AlignItems(ui.Center).Disabled(childDisabled)
		contentW := content.LayoutBounds().W
		content.Children(func() {
			c.Key("title")
			attachTitleTooltip := func(el ui.Element) {
				w := el.LayoutBounds().W
				titleTruncated := textTruncated(item.Title, titleWidth, w)
				contextHidden := item.Context != "" && contentW > 0 && w > 0 && contentW-w-6 <= 12
				switch {
				case titleTruncated && contextHidden:
					if detail != "" {
						el.Tooltip(item.Title + "\n" + detail)
					} else {
						el.Tooltip(item.Title)
					}
				case titleTruncated:
					el.Tooltip(item.Title)
				case contextHidden:
					el.Tooltip(detail)
				}
			}
			if o.OnActivate != nil {
				// The row summary owns activation independently of its trailing actions.
				name := ui.ButtonBase(c).Label(item.Title).Description(detail).Height(rowHeight).
					Width(titleWidth).MinWidth(0).Shrink(1).Radius(tok.Radius.Control).FontWeight(500).TextColor(tok.Text.Primary).
					OnClick(o.OnActivate).OnShortcut(0, ui.KeyEnter, o.OnActivate)
				attachTitleTooltip(name)
				tok.ConfigureFocusRing(name, false).FocusRingOffset(0)
				if !name.IsDisabled() && name.Pressed() {
					name.TextColor(tok.Text.Secondary)
				}
				name.Children(func() {
					ui.Text(c, item.Title).FontSize(tok.Typography.Label).FontWeight(500).SingleLine().Ellipsis("…").MinWidth(0)
				})
			} else {
				titleEl := ui.Text(c, item.Title).FontSize(tok.Typography.Label).FontWeight(500).TextColor(tok.Text.Primary).
					SingleLine().Ellipsis("…").Description(detail).Width(titleWidth).MinWidth(0).Shrink(1)
				attachTitleTooltip(titleEl)
			}
			if item.Context != "" {
				c.Key("context")
				// A zero flex basis gives context only the space left after the
				// name. Weighted shrinking would still shave a fraction from a
				// short name and trigger an unnecessary native ellipsis.
				ui.Row(c).Basis(0).Grow(1).MinWidth(0).Gap(5).AlignItems(ui.Center).Clip().Children(func() {
					ui.Text(c, "·").FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
					ctxEl := ui.Text(c, item.Context).FontSize(tok.Typography.Caption).TextColor(contextColor).
						SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
					if hasEmbeddedNewline(item.Context) {
						ctxEl.Tooltip(item.Context)
					} else if w := ctxEl.LayoutBounds().W; w > 0 {
						ctxW := measureCached(c, &metrics.contextKey, &metrics.contextW, &metrics.contextReady, textMeasureKey{
							text: item.Context,
							font: tok.Typography.UIFont,
							size: tok.Typography.Caption,
							lang: locale,
							zoom: zoom,
						})
						if ctxW > w+0.5 {
							ctxEl.Tooltip(item.Context)
						}
					}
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
					item.Trailing()
				} else {
					timeEl := ui.Text(c, item.Time).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextColor(timeColor).
						SingleLine().Ellipsis("…").MinWidth(0)
					if hasEmbeddedNewline(item.Time) {
						timeEl.Tooltip(item.Time)
					} else if w := timeEl.LayoutBounds().W; w > 0 {
						timeW := measureCached(c, &metrics.timeKey, &metrics.timeW, &metrics.timeReady, textMeasureKey{
							text:     item.Time,
							font:     tok.Typography.UIFont,
							size:     tok.Typography.Caption,
							features: "tnum",
							lang:     locale,
							zoom:     zoom,
						})
						if timeW > w+0.5 {
							timeEl.Tooltip(item.Time)
						}
					}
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
				Children(func() { item.Actions() })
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
