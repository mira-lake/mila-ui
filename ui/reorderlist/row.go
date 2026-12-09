package reorderlist

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var rowAnimation = ui.Animation{Duration: theme.DurationFast}
var gripAnimation = ui.Animation{Duration: 110 * time.Millisecond}

// rowBuilder holds frame-level styling, geometry, and drag preview state shared
// across every row in one list build.
type rowBuilder struct {
	handleHint string
	state      *State
	pool       *handlepool.Pool
	items      []Item
	o          Options
	config     listConfig
	tok        theme.Tokens
	selection  theme.SelectionTokens
	rowEdge    ui.Color
	trayBg     ui.Color

	available   bool
	idsValid    bool
	canReorder  bool
	reduced     bool
	narrow      bool
	flatSurface bool

	minRowHeight float32
	gripSize     float32

	visActive bool
	visFrom   int
	visTo     int

	sourceGroupID     string
	targetGroupID     string
	disallowedGroupID string

	keyFrom int
	keyDir  keyMoveDir
}

func sanitizeRowKey(s string) string {
	if !strings.ContainsRune(s, 0) && !strings.ContainsRune(s, '%') {
		return s
	}
	s = strings.ReplaceAll(s, "%", "%25")
	return strings.ReplaceAll(s, "\x00", "%00")
}

func (b *rowBuilder) buildRow(c *ui.Context, i int) (row, grip, surface ui.Element) {
	item := b.items[i]
	if b.config.grouped && b.config.headers[i] != nil {
		if b.idsValid {
			c.Key("group:" + sanitizeRowKey(b.config.headers[i].id))
		} else {
			c.Key("group-idx:" + strconv.Itoa(i))
		}
		return b.buildGroupHeaderRow(c, i, item, b.config.headers[i]), ui.Element{}, ui.Element{}
	}
	if b.idsValid {
		if b.config.grouped {
			c.Key("item:" + sanitizeRowKey(item.ID))
		} else {
			c.Key(sanitizeRowKey(item.ID))
		}
	} else {
		c.Key(i)
	}

	ordPos := previewOrdinal(i, b.visActive, b.visFrom, b.visTo)
	if b.config.ordinal != nil {
		ordPos = b.config.ordinal(i)
	}

	rowReorderable := b.canReorder && !item.Disabled && b.config.movableAt(i)
	pinnedRow := item.Disabled && !b.o.Disabled
	selectedRow := b.o.SelectedID != "" && item.ID == b.o.SelectedID
	stackAccessories := !b.o.Compact && b.narrow && (item.Trailing != nil || item.Actions != nil)
	allowTextSelect := b.o.DragHandle == HandleGripOnly && b.o.OnSelect == nil

	row = ui.Row(c).
		FillWidth().
		MinWidth(0).
		MinHeight(b.minRowHeight).
		TransformOrigin(.5, .5).
		Role(ui.RoleListItem)
	if selectedRow {
		row.Selected(true)
	}

	rowHovered := !b.visActive && row.Hovered()
	selectedBg := b.styleRowContainer(c, row, i, selectedRow, rowHovered, stackAccessories)

	needSurface := b.o.DragHandle == HandleRow || b.o.OnSelect != nil
	row.Children(func() {
		grip = b.buildGrip(c, i, item, ordPos, rowReorderable, pinnedRow, rowHovered)

		if stackAccessories {
			c.Key("stack")
			ui.Column(c).Grow(1).MinWidth(0).Gap(6).Children(func() {
				c.Key("primary")
				primary := ui.Row(c).FillWidth().MinWidth(0).MinHeight(b.gripSize).Gap(8).AlignItems(ui.Center)
				if needSurface {
					surface = b.bindSurface(primary, item, rowReorderable)
				}
				primary.Children(func() {
					b.buildLeading(c, item)
					b.buildCopy(c, item, allowTextSelect, selectedBg)
					b.buildOrdinal(c, i, item, ordPos, pinnedRow, false, selectedBg)
				})
				c.Key("accessories")
				ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
					b.buildTrailing(c, item, false)
					b.buildActions(c, item)
				})
			})
			return
		}

		if needSurface {
			c.Key("body-surface")
			bodyGap := float32(10)
			if b.o.Compact || b.narrow {
				bodyGap = 8
			}
			surf := ui.Row(c).Grow(1).MinWidth(0).Gap(bodyGap).AlignItems(ui.Center)
			surface = b.bindSurface(surf, item, rowReorderable)
			surf.Children(func() {
				b.buildLeading(c, item)
				b.buildCopy(c, item, allowTextSelect, selectedBg)
			})
		} else {
			b.buildLeading(c, item)
			b.buildCopy(c, item, allowTextSelect, selectedBg)
		}
		b.buildTrailing(c, item, true)
		b.buildActions(c, item)
		b.buildOrdinal(c, i, item, ordPos, pinnedRow, item.Actions != nil || item.Trailing != nil, selectedBg)
	})

	return row, grip, surface
}

func (b *rowBuilder) styleRowContainer(c *ui.Context, row ui.Element, i int, selectedRow, rowHovered, stackAccessories bool) ui.Color {
	var selectedBg ui.Color
	if b.flatSurface {
		row.Radius(0).Background(ui.Transparent)
		if b.tok.Mode == theme.AppearanceBlack {
			row.Background(b.tok.Surface.Canvas)
		}
		prevIsHeader := i > 0 && b.config.grouped && b.config.headers[i-1] != nil
		showTopDivider := i > 0 && !prevIsHeader && !selectedRow && (!b.visActive || (i != b.visFrom && i != b.visTo))
		if selectedRow {
			selectedBg = b.styleSelectedRow(c, row, rowHovered && !b.o.Disabled, b.tok.Mode == theme.AppearanceBlack)
		} else if rowHovered && !b.o.Disabled {
			row.Background(b.tok.Surface.Hover)
		}
		if showTopDivider {
			insetX := float32(12)
			if b.o.Surface == SurfaceFlush {
				insetX = 0
			}
			hairline := b.tok.Border.Hairline
			row.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if r.W <= insetX*2 {
					return
				}
				p.Fill(ui.Rect{X: r.X + insetX, Y: r.Y, W: r.W - insetX*2, H: 1}, hairline, 0)
			})
		}
	} else {
		row.Radius(b.tok.Radius.Panel).Border(1, b.rowEdge).Background(b.tok.Surface.Raised)
		b.tok.Shadow.Subtle.Apply(row)
		if selectedRow {
			selectedBg = b.styleSelectedRow(c, row, rowHovered && !b.o.Disabled, false)
		} else if rowHovered && !b.o.Disabled {
			row.BorderColor(b.tok.Border.Control)
		}
	}

	switch {
	case b.o.Compact:
		row.Gap(8).Padding(3, 0).PaddingStart(3).PaddingEnd(8).AlignItems(ui.Center)
	case stackAccessories:
		row.Gap(8).Padding(8, 0).PaddingStart(8).PaddingEnd(12).AlignItems(ui.Start)
	case b.narrow:
		row.Gap(8).Padding(7, 0).PaddingStart(7).PaddingEnd(12).AlignItems(ui.Center)
	default:
		row.Gap(10).Padding(7, 0).PaddingStart(7).PaddingEnd(14).AlignItems(ui.Center)
	}
	if !b.reduced {
		row.Transition(ui.ElementTransition{
			Colors:    true,
			Animation: &rowAnimation,
		})
	}
	return selectedBg
}

func (b *rowBuilder) buildGrip(c *ui.Context, i int, item Item, ordPos int, rowReorderable, pinnedRow, rowHovered bool) ui.Element {
	handlePosition, handleTotal := ordPos, len(b.items)
	if b.config.position != nil {
		handlePosition, handleTotal = b.config.position(i)
	}
	titleForLabel := item.Title
	if titleForLabel == "" {
		titleForLabel = i18n.Text(c, "reorderListUntitled", map[string]any{"position": handlePosition})
	}
	handleLabel := i18n.Text(c, "reorderListHandle", map[string]any{
		"title":    titleForLabel,
		"position": handlePosition,
		"total":    handleTotal,
	})
	handleHint := ""
	if rowReorderable {
		handleHint = b.handleHint
	}
	if b.config.grouped {
		if title := b.config.groupTitle(i); title != "" {
			if handleHint != "" {
				handleHint = title + " · " + handleHint
			} else {
				handleHint = title
			}
		}
	}

	c.Key("grip")
	// The grip is a drag surface with its own keyboard reorder actions.
	grip := ui.ButtonBase(c).
		Size(b.gripSize, b.gripSize).
		Shrink(0).
		Radius(b.tok.Radius.Control).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Label(handleLabel).
		Description(handleHint).
		Disabled(!rowReorderable).
		TabStop(rowReorderable).
		DimDisabled(false)
	if b.idsValid && item.ID != "" {
		grip.Bind(b.state.handleFor(b.pool, item.ID))
	}
	b.tok.ConfigureFocusRing(grip, false)
	gripKeyboardFocus := rowReorderable && (grip.FocusVisible() || (grip.Focused() && b.state.keyboardFocusID == item.ID))
	if rowReorderable && grip.Focused() && !grip.FocusVisible() && b.state.keyboardFocusID == item.ID {
		b.tok.ApplyFocusRingRadius(grip, b.tok.Radius.Control, false)
	}
	gripFill, gripInk := ui.Transparent, b.tok.Text.Secondary
	if b.tok.Mode != theme.AppearanceLight && !b.flatSurface {
		gripFill = b.tok.Surface.Inset
	}
	if !rowReorderable {
		gripInk = b.tok.Disabled.Icon
	} else {
		grip.Cursor(ui.CursorGrab)
		if grip.Hovered() || gripKeyboardFocus {
			gripFill = b.tok.Action.GhostHover
			gripInk = b.tok.Text.Primary
		} else if rowHovered {
			gripFill = b.tok.Surface.Subtle
		}
		grip.KeyShortcuts(0, ui.KeyUp).
			KeyShortcuts(0, ui.KeyDown).
			KeyShortcuts(0, ui.KeyHome).
			KeyShortcuts(0, ui.KeyEnd)
	}
	grip.Background(gripFill).TextColor(gripInk)
	if !b.reduced {
		grip.Transition(ui.ElementTransition{
			Colors:    true,
			Animation: &gripAnimation,
		})
	}
	grip.Children(func() {
		if pinnedRow {
			ui.Icon(c, icons.Lock()).
				Size(theme.IconSmall, theme.IconSmall).
				Shrink(0).
				AccessHidden(true)
			return
		}
		ui.Icon(c, icons.GripVertical()).
			Size(theme.IconDefault, theme.IconDefault).
			Shrink(0).
			AccessHidden(true)
	})
	if rowReorderable {
		// Register keyboard reorder shortcuts every active frame so the
		// innermost focused handle claims Up/Down/Home/End before Scroll.
		up := grip.Shortcut(0, ui.KeyUp) || grip.Shortcut(ui.Alt, ui.KeyUp)
		down := grip.Shortcut(0, ui.KeyDown) || grip.Shortcut(ui.Alt, ui.KeyDown)
		home := grip.Shortcut(0, ui.KeyHome)
		end := grip.Shortcut(0, ui.KeyEnd)
		switch {
		case up:
			b.keyFrom, b.keyDir = i, keyMoveUp
		case down:
			b.keyFrom, b.keyDir = i, keyMoveDown
		case home:
			b.keyFrom, b.keyDir = i, keyMoveHome
		case end:
			b.keyFrom, b.keyDir = i, keyMoveEnd
		}
	}
	return grip
}

func (b *rowBuilder) bindSurface(el ui.Element, item Item, rowReorderable bool) ui.Element {
	if !b.available {
		return el
	}
	if b.o.DragHandle == HandleRow && rowReorderable {
		el.Cursor(ui.CursorGrab)
	} else if b.o.OnSelect != nil {
		el.Cursor(ui.CursorPointer)
	}
	// When HandleRow is active on a reorderable row, stepReorderDrag
	// distinguishes a sub-threshold tap (OnSelect) from a drag (>=4 DIP).
	// Otherwise, wire click selection directly on the body surface.
	if b.o.OnSelect != nil && !(b.o.DragHandle == HandleRow && rowReorderable) {
		selID := item.ID
		onSelect := b.o.OnSelect
		el.OnClick(func() {
			onSelect(selID)
		})
	}
	return el
}

func (b *rowBuilder) buildTrailing(c *ui.Context, item Item, inlineDesktop bool) {
	if item.Trailing == nil {
		return
	}
	c.Key("trailing")
	tr := ui.Row(c).Shrink(0).Gap(theme.SpaceInline).AlignItems(ui.Center)
	if inlineDesktop && item.Actions != nil {
		tr.PaddingEnd(2)
	}
	if b.visActive {
		tr.Opacity(.62)
	}
	tr.Children(func() {
		item.Trailing()
	})
}

func (b *rowBuilder) buildActions(c *ui.Context, item Item) {
	if item.Actions == nil {
		return
	}
	c.Key("actions")
	act := ui.Row(c).Shrink(0).Gap(2).AlignItems(ui.Center)
	if b.visActive {
		act.Opacity(.58)
	}
	act.Children(func() {
		item.Actions()
	})
}

func (b *rowBuilder) buildOrdinal(c *ui.Context, i int, item Item, ordPos int, pinnedRow, showDivider bool, selectedBg ui.Color) {
	if b.o.HideNumbers {
		return
	}
	c.Key("ordinal")
	displayOrd := ordPos
	if !b.reduced && !b.visActive {
		if sp, ok := b.state.drag.settles[item.ID]; ok && sp.fromOrd > 0 && (sp.needBreak || !sp.seeded) {
			// Hold the pre-move ordinal while FLIP seeds the row at its
			// prior Y so digits roll on the exact frame the row begins moving.
			displayOrd = sp.fromOrd
		}
	}
	ordText := formatOrdinal(displayOrd)
	ordColor := b.tok.Text.Muted
	if b.visActive && i == b.visFrom {
		ordColor = b.selection.Text
	} else if pinnedRow {
		ordColor = b.tok.Text.Tertiary
	}
	ordColor = selectionSupportingInk(b.selection, ordColor, selectedBg)
	ordWrap := ui.Row(c).Shrink(0).AlignItems(ui.Center).Justify(ui.End)
	if showDivider {
		ordWrap.Gap(10).MinWidth(34)
	} else {
		ordWrap.MinWidth(22)
	}
	ordWrap.Children(func() {
		if showDivider {
			c.Key("sep")
			divider.Divider(c, divider.Options{
				Orientation: ui.Vertical,
				Hairline:    true,
				Length:      14,
				Decorative:  true,
			})
		}
		c.Key("num")
		motion.NumericText(c, ordText, float64(displayOrd), motion.NumericOptions{
			Animation:    &ordinalSpring,
			ReduceMotion: b.reduced,
		}).
			FontSize(b.tok.Typography.Caption).
			FontWeight(500).
			TextColor(ordColor).
			Shrink(0)
	})
}

func (b *rowBuilder) buildGroupHeaderRow(c *ui.Context, i int, item Item, hdr *groupHeaderMeta) ui.Element {
	tok := &b.tok
	selection := b.selection
	first := i == 0
	isTarget := b.targetGroupID != "" && b.targetGroupID == hdr.id && b.targetGroupID != b.sourceGroupID
	isDisallowed := b.disallowedGroupID != "" && b.disallowedGroupID == hdr.id

	wrap := ui.Column(c).FillWidth().MinWidth(0).Gap(4).TransformOrigin(.5, .5)
	padTop := float32(6)
	if !first && b.flatSurface {
		padTop = 10
	}
	wrap.Padding(padTop, 10, 4, 10).Radius(theme.NestedRadius(tok.Radius.Panel, 2))
	var targetBg ui.Color
	if isTarget {
		wrap.Background(selection.SurfaceHover)
		targetBg = theme.Composite(selection.SurfaceHover, b.trayBg)
	} else if isDisallowed {
		wrap.Background(tok.Status.Danger.Surface)
	}

	onToggleCollapse := b.config.onToggleCollapse
	wrap.Children(func() {
		if !isTarget && !isDisallowed && b.flatSurface && !first {
			c.Key("group-divider")
			divider.Divider(c, divider.Options{Hairline: true, Decorative: true}).
				Absolute().Top(0).Left(0).Right(0).IgnoreInput(true)
		}
		topBar := ui.Row(c).FillWidth().MinWidth(0).MinHeight(24).Gap(6).AlignItems(ui.Center)
		topBar.Children(func() {
			supporting := selectionSupportingInk(selection, tok.Text.Muted, targetBg)
			if onToggleCollapse != nil {
				gid := hdr.id
				nextCollapsed := !hdr.collapsed
				toggleLabel := i18n.Text(c, "reorderListGroupCollapse", map[string]any{"title": hdr.title})
				if hdr.collapsed {
					toggleLabel = i18n.Text(c, "reorderListGroupExpand", map[string]any{"title": hdr.title})
				}
				glyph := icons.ChevronDown()
				if hdr.collapsed {
					glyph = icons.ChevronRight()
					if c.Direction() == ui.RightToLeft {
						glyph = icons.ChevronLeft()
					}
				}
				btn := button.IconButton(c.Key("collapse"), toggleLabel, glyph, button.Style{
					Size: button.Mini, Variant: button.Quiet, ReduceMotion: b.reduced,
				}).Expanded(!hdr.collapsed).Cursor(ui.CursorPointer).OnClick(func() {
					onToggleCollapse(gid, nextCollapsed)
				})
				if !btn.IsDisabled() && !btn.Hovered() && !btn.Pressed() && !btn.FocusVisible() {
					btn.TextColor(supporting)
				}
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
				headingTitleColor = selectionSupportingInk(selection, selection.Text, targetBg)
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
					FontSize(tok.Typography.Caption).
					FontWeight(600).
					TextColor(headingTitleColor).
					SingleLine().
					MinWidth(0).
					Tooltip(hdr.title)

				countOpts := tag.Options{
					Size:       tag.TagMicro,
					Pill:       true,
					Borderless: true,
				}
				if isTarget {
					countOpts.Color = selection.Mark
				} else if isDisallowed {
					countOpts.Tone = tag.TagDanger
				}
				countPill := tag.Tag(c, strconv.Itoa(hdr.count), countOpts).FontFeatures("tnum")
				if isTarget {
					countPill.Background(selection.SurfacePressed)
				} else if !isDisallowed {
					countPill.Background(tok.Surface.Inset)
				}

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
						FontSize(tok.Typography.Micro).
						TextColor(supporting).
						SingleLine().
						MinWidth(0).
						Tooltip(hdr.description)
				}
			})

			if hdr.headerActions != nil {
				c.Key("header-actions")
				ui.Row(c).Shrink(0).Gap(4).AlignItems(ui.Center).Children(func() {
					hdr.headerActions()
				})
			}
		})

		if hdr.count == 0 && !hdr.collapsed && hdr.emptyMessage != "" {
			c.Key("empty-drop-hint")
			dropBorder, dropBg, dropText := tok.Border.Subtle, tok.Surface.Inset, tok.Text.Muted
			if isTarget {
				dropBg = selection.SurfaceHover
				bg := theme.Composite(dropBg, targetBg)
				dropText = selectionSupportingInk(selection, selection.Text, bg)
				dropBorder = b.selectionEdge(bg)
			} else if isDisallowed {
				dropBorder = tok.Status.Danger.Border
			}
			ui.Row(c).FillWidth().MinWidth(0).MinHeight(38).
				Padding(8, 12).Radius(theme.NestedRadius(tok.Radius.Panel, 2)).
				Border(1, dropBorder).Background(dropBg).
				AlignItems(ui.Center).Justify(ui.Center).
				Children(func() {
					ui.Text(c, hdr.emptyMessage).
						FontSize(tok.Typography.Caption).
						TextColor(dropText).
						SingleLine().
						Tooltip(hdr.emptyMessage)
				})
		}
	})

	return wrap
}

func (b *rowBuilder) buildLeading(c *ui.Context, item Item) {
	if item.Leading == nil && item.Icon == nil {
		return
	}
	c.Key("leading")
	lead := ui.Row(c).Shrink(0).AlignItems(ui.Center)
	lead.Children(func() {
		if item.Leading != nil {
			item.Leading()
			return
		}
		iconInk := b.tok.Text.Secondary
		if b.o.Disabled {
			iconInk = b.tok.Disabled.Icon
		}
		if b.o.Compact {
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
		chipRad := b.tok.Radius.Control
		if b.narrow {
			chipSz = 28
		}
		iconChip := ui.Row(c).
			Size(chipSz, chipSz).
			Radius(chipRad).
			AlignItems(ui.Center).
			Justify(ui.Center).
			Background(b.tok.Surface.Inset).
			Border(1, b.tok.Border.Hairline)
		iconChip.Children(func() {
			ui.Icon(c, item.Icon).
				Size(theme.IconDefault, theme.IconDefault).
				Shrink(0).
				TextColor(iconInk).
				AccessHidden(true)
		})
	})
}

func (b *rowBuilder) buildCopy(c *ui.Context, item Item, allowTextSelect bool, selectedBg ui.Color) {
	c.Key("copy")
	copyCol := ui.Column(c).Grow(1).MinWidth(0).Gap(3)
	copyCol.Children(func() {
		if item.Body != nil {
			item.Body()
			return
		}
		c.Key("title")
		titleColor := b.tok.Text.Primary
		if b.o.Disabled {
			titleColor = b.tok.Disabled.Text
		}
		titleEl := ui.Text(c, item.Title).
			FontSize(b.tok.Typography.Body).
			FontWeight(500).
			TextColor(titleColor).
			MinWidth(0).
			Hidden(item.Title == "")
		if allowTextSelect {
			titleEl.Selectable()
		}
		if b.o.Wrap && !b.o.Compact {
			titleEl.LineHeight(theme.LineHeightHeading)
		} else {
			titleEl.SingleLine().Tooltip(item.Title)
		}

		c.Key("detail")
		detailColor := b.tok.Text.Muted
		if b.o.Disabled {
			detailColor = b.tok.Disabled.Text
		} else {
			detailColor = selectionSupportingInk(b.selection, detailColor, selectedBg)
		}
		detailEl := ui.Text(c, item.Detail).
			FontSize(b.tok.Typography.Caption).
			TextColor(detailColor).
			MinWidth(0).
			Hidden(item.Detail == "" || b.o.Compact)
		if allowTextSelect {
			detailEl.Selectable()
		}
		if b.o.Wrap && !b.o.Compact {
			detailEl.LineHeight(theme.LineHeightCaption)
		} else {
			detailEl.SingleLine().Tooltip(item.Detail)
		}
	})
}

var ordinals = func() (table [100]string) {
	for i := 1; i < len(table); i++ {
		table[i] = fmt.Sprintf("%02d", i)
	}
	return table
}()

func formatOrdinal(pos int) string {
	if pos < 100 {
		return ordinals[max(1, pos)]
	}
	return strconv.Itoa(pos)
}

func reorderSelection(tok theme.Tokens, accent ui.Color) theme.SelectionTokens {
	selection := tok.Selection
	if accent.A == 0 {
		return selection
	}
	tone := tok.ToneFromSeed(accent)
	selection.Border, selection.Mark, selection.Text = tone.Border, tone.Mark, tone.Text
	selection.SurfaceHover, selection.SurfacePressed = tone.SurfaceHover, tone.SurfacePressed
	if tok.Mode != theme.AppearanceBlack {
		selection.Surface = tone.Surface
	}
	return selection
}

func (b *rowBuilder) styleSelectedRow(c *ui.Context, row ui.Element, hovered, outline bool) ui.Color {
	fill := b.selection.Surface
	if hovered {
		fill = b.selection.SurfaceHover
	}
	bg := theme.Composite(fill, b.trayBg)
	row.Background(fill)
	var edge ui.Color
	radius := b.tok.Radius.Control
	if !b.flatSurface {
		row.BorderColor(b.selectionEdge(bg))
	} else if outline {
		row.Radius(radius)
		edge = b.selectionEdge(bg)
	}
	styleRowOverlay(row, edge, radius, b.selection.Mark, !b.flatSurface || outline, c.Direction() == ui.RightToLeft)
	return bg
}

func selectionSupportingInk(selection theme.SelectionTokens, preferred, bg ui.Color) ui.Color {
	if bg.A == 0 {
		return preferred
	}
	return paintutil.FitInk(preferred, bg, theme.ContrastNormalText, selection.Text)
}

func (b *rowBuilder) selectionEdge(bg ui.Color) ui.Color {
	if b.o.Accent.A == 0 {
		return b.selection.Border
	}
	return paintutil.FitInk(b.selection.Border, bg, theme.ContrastNonText+0.05, b.selection.Mark)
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
