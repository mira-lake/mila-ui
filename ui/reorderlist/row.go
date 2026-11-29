package reorderlist

import (
	"fmt"
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderGroupHeaderRow(
	c *ui.Context,
	tok theme.Tokens,
	selection theme.SelectionTokens,
	item Item,
	hdr *groupHeaderMeta,
	o Options,
	onToggleCollapse func(string, bool),
	targetGroupID, sourceGroupID, disallowedGroupID string,
	first bool,
) ui.Element {
	flatSurface := o.Surface == SurfaceInset || o.Surface == SurfaceFlush
	isTarget := targetGroupID != "" && targetGroupID == hdr.id && targetGroupID != sourceGroupID
	isDisallowed := disallowedGroupID != "" && disallowedGroupID == hdr.id

	wrap := ui.Column(c).FillWidth().MinWidth(0).Gap(4).TransformOrigin(.5, .5)
	padTop := float32(6)
	if !first && flatSurface {
		padTop = 10
	}
	wrap.Padding(padTop, 10, 4, 10).Radius(theme.RadiusPanel - 2)
	if isTarget {
		wrap.Background(selection.SurfaceHover)
	} else if isDisallowed {
		wrap.Background(tok.Status.Danger.Surface)
	} else if flatSurface && !first {
		wrap.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, tok.Border.Hairline, 0)
		})
	}

	wrap.Children(func() {
		topBar := ui.Row(c).FillWidth().MinWidth(0).MinHeight(24).Gap(6).AlignItems(ui.Center)
		topBar.Children(func() {
			if onToggleCollapse != nil {
				gid := hdr.id
				nextCollapsed := !hdr.collapsed
				toggleLabel := i18n.Text(c, "reorderListGroupCollapse", map[string]any{"title": hdr.title})
				if hdr.collapsed {
					toggleLabel = i18n.Text(c, "reorderListGroupExpand", map[string]any{"title": hdr.title})
				}
				c.Key("collapse")
				btn := ui.ButtonBase(c).Size(20, 20).Shrink(0).Radius(theme.RadiusControl).
					AlignItems(ui.Center).Justify(ui.Center).
					Label(toggleLabel).Expanded(!hdr.collapsed).
					Cursor(ui.CursorPointer).TextColor(tok.Text.Muted)
				if btn.Hovered() || btn.FocusVisible() {
					btn.Background(tok.Action.GhostHover).TextColor(tok.Text.Primary)
				}
				tok.ConfigureFocusRing(btn, false).OnClick(func() {
					onToggleCollapse(gid, nextCollapsed)
				})
				btn.Children(func() {
					glyph := icons.ChevronDown()
					if hdr.collapsed {
						glyph = icons.ChevronRight()
						if c.Direction() == ui.RightToLeft {
							glyph = icons.ChevronLeft()
						}
					}
					ui.Icon(c, glyph).Size(12, 12).AccessHidden(true)
				})
			}

			if hdr.icon != nil {
				icColor := tok.Text.Muted
				if isTarget {
					icColor = selection.Mark
				}
				ui.Icon(c, hdr.icon).Size(13, 13).Shrink(0).TextColor(icColor).AccessHidden(true)
			}

			headingTitleColor := tok.Text.Muted
			if isTarget {
				headingTitleColor = selection.Text
			} else if isDisallowed {
				headingTitleColor = tok.Status.Danger.Text
			}

			c.Key("heading")
			headingRow := ui.Row(c).Grow(1).MinWidth(0).Gap(6).AlignItems(ui.Center).
				Role(ui.RoleHeading).Label(item.Title)
			if hdr.rejectIncoming {
				headingRow.Description(i18n.Text(c, "reorderListGroupRejectIncoming", nil))
			}
			headingRow.Children(func() {
				ui.Text(c, hdr.title).
					FontSize(theme.FontCaption).
					FontWeight(600).
					TextColor(headingTitleColor).
					SingleLine().
					MinWidth(0).
					Tooltip(hdr.title)

				pillBg := tok.Surface.Inset
				if isTarget {
					pillBg = selection.SurfacePressed
				}
				ui.Row(c).Shrink(0).Padding(1, 6).Radius(theme.RadiusPill).Background(pillBg).AlignItems(ui.Center).Children(func() {
					ui.Text(c, strconv.Itoa(hdr.count)).
						FontSize(theme.FontMicro).
						FontWeight(500).
						FontFeatures("tnum").
						TextColor(headingTitleColor).
						SingleLine()
				})

				if hdr.rejectIncoming {
					banColor := tok.Text.Secondary
					if isDisallowed {
						banColor = tok.Status.Danger.Mark
					}
					ui.Icon(c, icons.Ban()).
						Size(12, 12).
						Shrink(0).
						TextColor(banColor).
						Tooltip(i18n.Text(c, "reorderListGroupRejectIncoming", nil)).
						AccessHidden(true)
				}

				if hdr.description != "" {
					ui.Text(c, hdr.description).
						FontSize(theme.FontMicro).
						TextColor(tok.Text.Muted).
						SingleLine().
						MinWidth(0).
						Tooltip(hdr.description)
				}
			})

			if hdr.headerActions != nil {
				c.Key("header-actions")
				ui.Row(c).Shrink(0).Gap(4).AlignItems(ui.Center).Children(func() {
					hdr.headerActions(c)
				})
			}
		})

		if hdr.count == 0 && !hdr.collapsed && hdr.emptyMessage != "" {
			c.Key("empty-drop-hint")
			dropBorder, dropBg, dropText := tok.Border.Subtle, tok.Surface.Inset, tok.Text.Muted
			if isTarget {
				dropBorder, dropBg, dropText = selection.Border, selection.SurfaceHover, selection.Text
			} else if isDisallowed {
				dropBorder = tok.Status.Danger.Border
			}
			ui.Row(c).FillWidth().MinWidth(0).MinHeight(38).
				Padding(8, 12).Radius(theme.RadiusPanel-2).
				Border(1, dropBorder).Background(dropBg).
				AlignItems(ui.Center).Justify(ui.Center).
				Children(func() {
					ui.Text(c, hdr.emptyMessage).
						FontSize(theme.FontCaption).
						TextColor(dropText).
						SingleLine().
						Tooltip(hdr.emptyMessage)
				})
		}
	})

	return wrap
}

func formatOrdinal(pos int) string {
	if pos < 100 {
		return fmt.Sprintf("%02d", max(1, pos))
	}
	return strconv.Itoa(pos)
}

func finitePositive(v float32) bool {
	return v > 0 && !math.IsInf(float64(v), 0) && !math.IsNaN(float64(v))
}

func reorderSelection(tok theme.Tokens, accent ui.Color) theme.SelectionTokens {
	selection := tok.Selection
	if accent.A == 0 {
		return selection
	}
	tone := theme.ToneFromSeed(accent, tok.Mode, tok.HighContrast)
	selection.Border, selection.Mark, selection.Text = tone.Border, tone.Mark, tone.Text
	selection.SurfaceHover, selection.SurfacePressed = tone.SurfaceHover, tone.SurfacePressed
	if tok.Mode != theme.AppearanceBlack {
		selection.Surface = tone.Surface
	}
	return selection
}

func styleSelectedRow(c *ui.Context, row ui.Element, selection theme.SelectionTokens, hovered, flat, outline bool) {
	fill := selection.Surface
	if hovered {
		fill = selection.SurfaceHover
	}
	row.Background(fill)
	var edge ui.Color
	if !flat {
		row.BorderColor(selection.Border)
	} else if outline {
		row.Radius(theme.RadiusControl)
		edge = selection.Border
	}
	styleRowOverlay(row, edge, theme.RadiusControl, selection.Mark, !flat || outline, c.Direction() == ui.RightToLeft)
}

func styleRowOverlay(row ui.Element, edge ui.Color, radius float32, mark ui.Color, inset, rtl bool) {
	// Paint the perimeter first so the selection mark stays visible inside
	// it. An overlay stroke leaves flat rows' layout width intact on lift.
	row.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if edge.A != 0 {
			p.Stroke(r, edge, radius, 1)
		}
		if mark.A == 0 {
			return
		}
		const width = 2
		offset := float32(0)
		if inset {
			offset = 2
		}
		x := r.X + offset
		if rtl {
			x = r.X + r.W - offset - width
		}
		p.Fill(ui.Rect{X: x, Y: r.Y + 4, W: width, H: max(4, r.H-8)}, mark, 1)
	})
}

func renderRowLeading(c *ui.Context, item Item, o Options, tok *theme.Tokens, narrow bool) {
	if item.Leading == nil && item.Icon == nil {
		return
	}
	c.Key("leading")
	lead := ui.Row(c).Shrink(0).AlignItems(ui.Center)
	lead.Children(func() {
		if item.Leading != nil {
			item.Leading(c)
			return
		}
		iconInk := tok.Text.Secondary
		if o.Disabled {
			iconInk = tok.Disabled.Icon
		}
		if o.Compact {
			ui.Row(c).Size(20, 20).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Icon(c, item.Icon).
					Size(15, 15).
					Shrink(0).
					TextColor(iconInk).
					AccessHidden(true)
			})
			return
		}
		chipSz := float32(32)
		chipRad := float32(8)
		if narrow {
			chipSz = 28
			chipRad = 7
		}
		iconChip := ui.Row(c).
			Size(chipSz, chipSz).
			Radius(chipRad).
			AlignItems(ui.Center).
			Justify(ui.Center).
			Background(tok.Surface.Inset).
			Border(1, tok.Border.Hairline)
		iconChip.Children(func() {
			ui.Icon(c, item.Icon).
				Size(theme.IconDefault, theme.IconDefault).
				Shrink(0).
				TextColor(iconInk).
				AccessHidden(true)
		})
	})
}

func renderRowCopy(c *ui.Context, item Item, o Options, tok *theme.Tokens, allowTextSelect bool) {
	c.Key("copy")
	copyCol := ui.Column(c).Grow(1).MinWidth(0).Gap(3)
	copyCol.Children(func() {
		if item.Body != nil {
			item.Body(c)
			return
		}
		c.Key("title")
		titleColor := tok.Text.Primary
		if o.Disabled {
			titleColor = tok.Disabled.Text
		}
		titleEl := ui.Text(c, item.Title).
			FontSize(theme.FontBody).
			FontWeight(500).
			TextColor(titleColor).
			MinWidth(0).
			Hidden(item.Title == "")
		if allowTextSelect {
			titleEl.Selectable()
		}
		if o.Wrap && !o.Compact {
			titleEl.LineHeight(theme.LineHeightHeading)
		} else {
			titleEl.SingleLine().Tooltip(item.Title)
		}

		c.Key("detail")
		detailColor := tok.Text.Muted
		if o.Disabled {
			detailColor = tok.Disabled.Text
		}
		detailEl := ui.Text(c, item.Detail).
			FontSize(theme.FontCaption).
			TextColor(detailColor).
			MinWidth(0).
			Hidden(item.Detail == "" || o.Compact)
		if allowTextSelect {
			detailEl.Selectable()
		}
		if o.Wrap && !o.Compact {
			detailEl.LineHeight(theme.LineHeightCaption)
		} else {
			detailEl.SingleLine().Tooltip(item.Detail)
		}
	})
}
