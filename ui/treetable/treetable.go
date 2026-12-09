package treetable

import (
	"strings"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/tablecolumns"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	tablepkg "github.com/mira-lake/mila-ui/ui/table"
	tagpkg "github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// RowExpandMode selects how pointer clicks on a branch row toggle expansion.
// Zero value is ExpandOnRowClick for compatibility.
type RowExpandMode uint8

const (
	// ExpandOnRowClick toggles branch expansion when single-clicking anywhere on
	// a branch row (in addition to the disclosure arrow, double-click, and keyboard).
	ExpandOnRowClick RowExpandMode = iota
	// ExpandOnChevronOrDoubleClick restricts branch expansion to the disclosure
	// arrow, double-click, and keyboard (Enter / Left / Right); single-clicking a
	// row selects it without toggling expansion.
	ExpandOnChevronOrDoubleClick
)

// Options supplies native presentation and host-owned operations.
// Compare sorts siblings only and is reevaluated on Sort/ReplaceRows/replies.
// OnLoad must dispatch this original request outside the UI thread; publish
// ReceiveChildren on the owning Window.Update. No host I/O occurs in rendering.
type Options struct {
	Label                              string
	EmptyMessage                       string
	Selectable, ReduceMotion, Disabled bool
	// Borderless omits the outer table box border and frame so full-page
	// directory trees sit directly on the surrounding canvas.
	Borderless bool
	// HideSortColumnSurface omits the sorted column's vertical background tint
	// while keeping the native sort indicator on the header.
	HideSortColumnSurface bool
	// ExpandMode controls whether single-clicking a branch row toggles expansion
	// (ExpandOnRowClick, default) or only moves selection while chevron clicks,
	// double-click, and keyboard toggle expansion (ExpandOnChevronOrDoubleClick).
	ExpandMode        RowExpandMode
	Compare           func(column, a, b string) int
	OnLoad            func(TreeTableRequest)
	OnSelectionChange func()
	OnActivate        func(id string)
}

type subtleTreeScope struct {
	subtleTheme ui.Theme
	subtleApp   theme.Appearance
	fallbackApp theme.Appearance
}

func treeTableSubmit(s *State, key treeTableKey, o Options) {
	n := key.row
	if s.closed || o.Disabled || n == nil || n.id == "" || n.disabled {
		return
	}
	if key.notice {
		if n.status != TreeTableLoading {
			treeTableRequest(s, n.id, o)
		}
		return
	}
	if s.branch(n.id) {
		open := !s.IsExpanded(n.id)
		s.SetExpanded(n.id, open)
		if open {
			s.markInteractiveExpand(key)
			if n.status == TreeTableUnloaded {
				treeTableRequest(s, n.id, o)
			}
		}
	} else if o.OnActivate != nil {
		o.OnActivate(n.id)
	}
}

func treeTableClick(c *ui.Context, outline *ui.OutlineState[treeTableKey], s *State, key treeTableKey, o Options) {
	n := key.row
	if s.closed || o.Disabled || n == nil || n.id == "" {
		return
	}
	for i := range outline.Rows() {
		if outline.Item(i) == key {
			s.cursor = i
			break
		}
	}
	outline.List.Focus(c)
	if n.disabled {
		return
	}
	treeTableSubmit(s, key, o)
}

func treeTableGuides(c *ui.Context, body ui.Element, depth int, color ui.Color) {
	if depth == 0 {
		return
	}
	arrowWidth := c.Theme().Space(4)
	rtl := c.Direction() == ui.RightToLeft
	body.Draw(func(p *ui.Painter, r ui.Rect) {
		// Draw into the native first-cell indentation; its cell clip keeps
		// guides inside the name column when columns move or scroll.
		left := r.X - theme.SpaceInline - arrowWidth/2 - float32(depth)*20
		for level := range depth {
			x := left + float32(level)*20
			if rtl {
				x = r.X + r.W + theme.SpaceInline + arrowWidth/2 + float32(depth-level)*20
			}
			p.Line(x, r.Y-6, x, r.Y+r.H+6, 1, color)
		}
	})
}

func treeTableRequest(s *State, id string, o Options) {
	n := s.nodes[id]
	if o.OnLoad == nil || o.Disabled || s.closed || n == nil || n.disabled {
		return
	}
	if req, ok := s.RequestChildren(id); ok {
		o.OnLoad(req)
	}
}

func treeTableLoadButton(c *ui.Context, s *State, n *treeTableNode, label string, o Options) {
	disabled := o.OnLoad == nil || o.Disabled || s.closed || n.disabled
	request := func() {
		if !disabled {
			treeTableRequest(s, n.id, o)
		}
	}
	// The focused button takes Enter ahead of OutlineTable's row submission.
	button.Button(c, label, button.Options{Style: button.Style{Size: button.Small, Disabled: disabled}}).
		Shrink(0).OnClick(request).OnShortcut(0, ui.KeyEnter, request)
}

// Text stored by the native window can outlive a row. Detach only labels
// actually displayed, including IDs used as fallback labels.
func (n *treeTableNode) displayLabel() string {
	if !n.labelDetached {
		n.label = strings.Clone(n.label)
		n.labelDetached = true
	}
	return n.label
}

func treeTableCheckbox(c *ui.Context, s *State, n *treeTableNode, o Options) {
	value := n.check
	label := i18n.Text(c, "treeTableSelectRow", map[string]any{"name": n.displayLabel()})
	control := checkbox.CheckboxState(c, &value, checkbox.Options{Label: label, HideLabel: true, Disabled: o.Disabled || !s.CanSelect(n.id)})
	control.OnClick(func() {
		if !s.CanSelect(n.id) {
			return
		}
		s.SetChecked(n.id, value == ui.CheckOn)
		if o.OnSelectionChange != nil {
			o.OnSelectionChange()
		}
	})
}

// TreeTable builds native OutlineTable rows. The first column is the tree:
// its native arrow/indent is followed by an optional checkbox and host-built
// content. The host cell callback receives original row IDs and column indexes.
// Internal load notices never reach it. Bound Height/Grow on the result.
// Passing a nil state returns an empty element.
func TreeTable(c *ui.Context, s *State, columns []ui.TableColumn, cell func(id string, col int), o Options) ui.Element {
	if s == nil {
		return ui.Element{}
	}
	restore := s.prepareRows(o.Compare)
	if previous := s.previousOutline.Value(); previous != nil {
		// Reuse the live viewport at the same address. Its flattened rows
		// belong to the previous hierarchy and can now be discarded.
		*previous = ui.OutlineState[treeTableKey]{
			List: previous.List, Open: previous.Open, Generation: s.outline.Generation,
		}
		s.outline = previous
	}
	s.previousOutline = weak.Pointer[ui.OutlineState[treeTableKey]]{}
	s.pendingCursor = treeTableKey{}
	outline := s.outline
	if !s.selectableInit {
		s.selectableInit = true
		s.lastSelectable = o.Selectable
	} else if s.lastSelectable != o.Selectable {
		s.lastSelectable = o.Selectable
		outline.Generation = max(1, outline.Generation+1)
	}
	outline.List.Selected = &s.cursor
	outline.List.Sort = &s.Sort
	outline.List.KeepOffset = true
	outline.Indent = 20
	tok := theme.TokensOf(c)
	origTheme := c.Theme()
	origApp := theme.AppearanceOf(c)
	cleanColumns := tablecolumns.Sanitize(&outline.List, columns)
	lastCol := tablecolumns.LastDisplayedColumn(&outline.List, cleanColumns)
	grip := float32(8)
	gripAccent := tok.Action.Primary
	if origTheme != nil {
		grip = origTheme.Space(2)
		gripAccent = origTheme.Accent
	}
	headerStart := c.Theme().Space(2.5) + c.Theme().Space(4) + theme.SpaceInline
	if o.Selectable {
		headerStart += 28 + 8
	}
	reduced := motion.Reduced(c, o.ReduceMotion) || c.WindowHidden() || !c.WindowActive() || c.Instant() || s.closed
	motion.SetRowMotion(&outline.List, reduced)
	sortedSurface := tok.Surface.Base
	if o.HideSortColumnSurface {
		sortedSurface = ui.Transparent
	}
	motion.SetTableSurfaces(&outline.List, tok.Surface.Canvas, sortedSurface)
	subtleEnhanced := tablepkg.ApplySelectionStyle(&outline.List, tok, true)
	subtleOfficial := !subtleEnhanced && origTheme != nil
	subtleCurrent := subtleEnhanced || subtleOfficial
	if subtleOfficial {
		scope := &s.subtleScope
		if origApp == nil {
			scope.fallbackApp = theme.Appearance{
				Options: theme.AppearanceOptions{
					Mode:         tok.Mode,
					LightPreset:  tok.Preset,
					DarkPreset:   tok.Preset,
					HighContrast: tok.HighContrast,
				},
				Theme:   origTheme,
				Overlay: tok.Surface.Overlay,
			}
			origApp = &scope.fallbackApp
		}
		scope.subtleTheme = *origTheme
		selFill := theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
		scope.subtleTheme.Accent = selFill
		scope.subtleTheme.InactiveAccent = selFill
		scope.subtleTheme.AccentText = tok.Selection.Text
		scope.subtleApp = *origApp
		scope.subtleApp.Theme = &scope.subtleTheme
	}
	headerRestFill := tok.Surface.Canvas
	headerHoverFill := theme.Composite(tok.Surface.Hover, tok.Surface.Canvas)
	outline.List.HeaderCell = func(cell ui.Element, col int) {
		if col == 0 {
			cell.PaddingStart(headerStart)
		}
		if col == lastCol && tablecolumns.HasResizeGrip(&outline.List, cleanColumns, col, lastCol) {
			tablecolumns.StyleHeaderResizeGrip(c, cell, tablecolumns.HeaderResizeGripStyle{
				GripWidth:      grip,
				Accent:         gripAccent,
				RestFill:       headerRestFill,
				HoverFill:      headerHoverFill,
				MaskTrailing:   true,
				PreserveAccent: subtleOfficial,
				Hoverable:      cleanColumns[col].Sortable,
			})
		}
	}
	loadingLabel, loadLabel := i18n.Text(c, "treeTableLoading", nil), i18n.Text(c, "treeTableLoad", nil)
	outline.List.Label = func(row int) string {
		key := outline.Item(row)
		if key.notice {
			prefix := key.row.displayLabel() + " · "
			switch key.row.status {
			case TreeTableLoading:
				return prefix + loadingLabel
			case TreeTableLoadFailed:
				return prefix + key.row.message
			default:
				return prefix + loadLabel
			}
		}
		return key.row.displayLabel()
	}
	nativeClick := configureTreeClick(s, o)
	s.lockDisclosures(outline, o.Disabled || s.closed)
	onExpansion := func(key treeTableKey, open bool) {
		n := key.row
		if o.Disabled || s.closed || n == nil || n.id == "" || n.disabled {
			if s.lockedOpen.Has(key) {
				outline.Open.Add(key)
			} else {
				outline.Open.Remove(key)
			}
			return
		}
		if !key.notice {
			if open {
				s.markInteractiveExpand(key)
				if n.status == TreeTableUnloaded {
					treeTableRequest(s, n.id, o)
				}
			} else if s.revealChildOf == key {
				s.revealChildOf = treeTableKey{}
			}
		}
	}
	if s.closed {
		clearTreeExpansionHook(outline)
	} else {
		configureTreeExpansion(outline, onExpansion, reduced)
	}
	if !reportsTreeExpansion {
		if !o.Disabled && !s.closed && s.revealChildOf.row == nil {
			if key := s.firstNewlyExpanded(outline.Open); key.row != nil {
				s.revealChildOf = key
			}
		}
		s.syncKnownOpen(outline.Open)
	}
	if key := s.revealChildOf; key.row != nil && !o.Disabled && !s.closed {
		if outline.Open.Has(key) {
			if parentIdx := s.visibleIndex(key); parentIdx >= 0 && len(s.order.children(key)) > 0 {
				outline.List.ScrollIntoView(parentIdx + 1)
			}
		}
		s.revealChildOf = treeTableKey{}
	}
	guideColor := tok.Border.Hairline
	onAccent := tok.Text.OnAccent
	dangerText := tok.Status.Danger.Text
	captionSize := tok.Typography.Caption
	renderCell := func(key treeTableKey, col int) {
		n := key.row
		if n == nil || n.id == "" {
			return
		}
		if key.notice {
			if col == 0 {
				body := ui.Row(c).MinHeight(36).MinWidth(0).Grow(1).MarginStart(theme.SpaceInline).Gap(8).AlignItems(ui.Center)
				treeTableGuides(c, body, n.depth+1, guideColor)
				body.Children(func() {
					if o.Selectable {
						ui.Box(c).Width(28).Shrink(0)
					}
					state := n.status
					current, focused := s.currentKey()
					selected := focused && current == key
					switch state {
					case TreeTableLoading:
						tag := tagpkg.Options{Tone: tagpkg.TagProcessing, Icon: icons.LoaderCircle(), Spin: !reduced, Borderless: true}
						if selected && !subtleCurrent {
							tag.Color = onAccent
							tag.Variant = tagpkg.Outline
						}
						tagpkg.Tag(c, i18n.Text(c, "treeTableLoading", nil), tag)
					case TreeTableLoadFailed:
						ink := dangerText
						if selected && !subtleCurrent {
							ink = onAccent
						}
						ui.Text(c, n.message).MinWidth(0).Grow(1).FontSize(captionSize).TextColor(ink).SingleLine().Ellipsis("…").Tooltip(n.message).MaxWidth(180)
						c.Key("retry")
						treeTableLoadButton(c, s, n, i18n.Text(c, "treeTableRetry", nil), o)
					default:
						c.Key("load")
						treeTableLoadButton(c, s, n, loadLabel, o)
					}
				})
			}
			return
		}
		body := ui.Row(c).MinHeight(36).MinWidth(0).Grow(1).Gap(8).Justify(cleanColumns[col].Align).AlignItems(ui.Center)
		if col == 0 {
			body.MarginStart(theme.SpaceInline)
			treeTableGuides(c, body, n.depth, guideColor)
		}
		if !nativeClick && o.ExpandMode == ExpandOnRowClick {
			body.OnClick(func() { treeTableClick(c, outline, s, key, o) })
		}
		body.Children(func() {
			if col == 0 && o.Selectable {
				c.Key("selection")
				treeTableCheckbox(c, s, n, o)
			}
			if cell != nil {
				cell(n.id, col)
			} else if col == 0 {
				ui.Text(c, n.displayLabel()).SingleLine().Ellipsis("…")
			}
		})
	}
	outlineCell := renderCell
	if subtleOfficial && origApp != nil {
		outlineCell = func(key treeTableKey, col int) {
			theme.WithAppearance(c, origApp, nil).Background(ui.Transparent).Row().Grow(1).MinWidth(0).AlignItems(ui.Center).Children(func() {
				renderCell(key, col)
			})
		}
	}
	var table ui.Element
	if subtleOfficial {
		theme.WithAppearance(c, &s.subtleScope.subtleApp, nil).Background(ui.Transparent).FillWidth().MinWidth(0).Grow(1).MinHeight(0).Children(func() {
			table = ui.OutlineTable(c, outline, cleanColumns, s.rootOrder, s.order.children, outlineCell).Disabled(o.Disabled || s.closed)
		})
	} else {
		table = ui.OutlineTable(c, outline, cleanColumns, s.rootOrder, s.order.children, outlineCell).Disabled(o.Disabled || s.closed)
	}
	if (s.hasDisabled || s.lockAll) && (!reportsTreeExpansion || s.closed) {
		reverted := false
		for key := range outline.Open.All() {
			if n := key.row; n != nil && (s.lockAll || n.disabled) && !s.lockedOpen.Has(key) {
				outline.Open.Remove(key)
				reverted = true
			}
		}
		for key := range s.lockedOpen.All() {
			if !outline.Open.Has(key) {
				outline.Open.Add(key)
				reverted = true
			}
		}
		if reverted {
			c.Invalidate()
		}
	}
	if restore >= 0 {
		s.cursor = restore
		c.Invalidate()
	}
	// With official MyGo, arrow expansion keeps loading as an explicit
	// button in the opened notice row. Enhanced native expansion emits OnLoad for
	// pointer, keyboard and accessibility actions without polling rendering state.
	table.OnSubmit(func() {
		if key, ok := s.currentKey(); ok && outline.List.Focused(c) {
			treeTableSubmit(s, key, o)
		}
	})
	if o.Selectable && !o.Disabled && !s.closed && outline.List.Focused(c) {
		outline.List.OnShortcut(c, 0, ui.KeySpace, func() {
			id := s.CurrentID()
			if s.CanSelect(id) {
				s.SetChecked(id, s.CheckState(id) != ui.CheckOn)
				if o.OnSelectionChange != nil {
					o.OnSelectionChange()
				}
			}
		})
		outline.List.OnShortcut(c, ui.Cmd, ui.KeyA, func() {
			if !s.HasSelectableRows() {
				return
			}
			s.SetAllChecked(s.AllCheckState() != ui.CheckOn)
			if o.OnSelectionChange != nil {
				o.OnSelectionChange()
			}
		})
	}
	if o.Borderless {
		table = tablepkg.ApplyBorderlessStyle(c, table, o.Label)
	} else {
		table = tablepkg.ApplyStyle(c, table, o.Label)
	}
	if len(s.roots) == 0 {
		tablepkg.EmptyState(c, table, o.EmptyMessage)
	}
	return table
}
