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

// Options supplies native presentation and host-owned operations.
// Compare sorts siblings only and is reevaluated on Sort/ReplaceRows/replies.
// OnLoad must dispatch this original request outside the UI thread; publish
// ReceiveChildren on the owning Window.Update. No host I/O occurs in rendering.
type Options struct {
	Label                              string
	EmptyMessage                       string
	Selectable, ReduceMotion, Disabled bool
	Compare                            func(column, a, b string) int
	OnLoad                             func(TreeTableRequest)
	OnSelectionChange                  func()
	OnActivate                         func(id string)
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
	button.StyleButton(c, ui.Button(c, label), button.Style{Size: button.Small, Disabled: disabled}).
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
	outline.List.Selected = &s.cursor
	outline.List.Sort = &s.Sort
	outline.List.KeepOffset = true
	outline.Indent = 20
	tok := theme.TokensOf(c)
	cleanColumns := tablecolumns.Sanitize(&outline.List, columns)
	lastCol := lastDisplayedTreeColumn(&outline.List, cleanColumns)
	grip := c.Theme().Space(2)
	headerStart := c.Theme().Space(2.5) + c.Theme().Space(4) + theme.SpaceInline
	if o.Selectable {
		headerStart += 28 + 8
	}
	outline.List.HeaderCell = func(cell ui.Element, col int) {
		if col == 0 {
			cell.PaddingStart(headerStart)
		}
		if col == lastCol && treeColumnHasResizeGrip(&outline.List, cleanColumns, col) {
			maskTrailingTreeHeaderDivider(c, cell, tok, grip, cleanColumns[col].Sortable)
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
	reduced := motion.Reduced(c, o.ReduceMotion) || c.WindowHidden() || !c.WindowActive() || c.Instant() || s.closed
	motion.SetRowMotion(&outline.List, reduced)
	motion.SetTableSurfaces(&outline.List, tok.Surface.Canvas, tok.Surface.Base)
	subtleCurrent := tablepkg.ApplySelectionStyle(&outline.List, tok, true)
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
	table := ui.OutlineTable(c, outline, cleanColumns, s.rootOrder, s.order.children, func(key treeTableKey, col int) {
		n := key.row
		if n == nil || n.id == "" {
			return
		}
		if key.notice {
			if col == 0 {
				body := ui.Row(c).MinHeight(36).MinWidth(0).Grow(1).MarginStart(theme.SpaceInline).Gap(8).AlignItems(ui.Center)
				treeTableGuides(c, body, n.depth+1, tok.Border.Hairline)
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
							tag.Color = tok.Text.OnAccent
							tag.Variant = tagpkg.TagOutline
						}
						tagpkg.Tag(c, i18n.Text(c, "treeTableLoading", nil), tag)
					case TreeTableLoadFailed:
						ink := tok.Status.Danger.Text
						if selected && !subtleCurrent {
							ink = tok.Text.OnAccent
						}
						ui.Text(c, n.message).MinWidth(0).Grow(1).FontSize(tok.Typography.Caption).TextColor(ink).SingleLine().Ellipsis("…").Tooltip(n.message).MaxWidth(180)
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
			treeTableGuides(c, body, n.depth, tok.Border.Hairline)
		}
		if !nativeClick {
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
	}).Disabled(o.Disabled || s.closed)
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
	table = tablepkg.ApplyStyle(c, table, o.Label)
	if len(s.roots) == 0 {
		tablepkg.EmptyState(c, table, o.EmptyMessage)
	}
	return table
}

type treeHeaderGripState struct {
	pressed bool
}

func treeColumnID(col *ui.TableColumn) string {
	if col.ID != "" {
		return col.ID
	}
	return col.Title
}

func lastDisplayedTreeColumn(state *ui.ListState, columns []ui.TableColumn) int {
	lastCol := len(columns) - 1
	if state != nil && len(state.Columns.Order) > 0 {
		seen := make(map[int]bool, len(columns))
		last := -1
		for _, id := range state.Columns.Order {
			for i := range columns {
				if !seen[i] && treeColumnID(&columns[i]) == id {
					seen[i] = true
					last = i
					break
				}
			}
		}
		for i := range columns {
			if !seen[i] {
				last = i
			}
		}
		if last >= 0 {
			lastCol = last
		}
	}
	return lastCol
}

func treeColumnHasResizeGrip(state *ui.ListState, columns []ui.TableColumn, col int) bool {
	if col < 0 || col >= len(columns) || columns[col].Fixed {
		return false
	}
	c := &columns[col]
	if c.Width > 0 {
		return true
	}
	if state != nil && state.Columns.Widths != nil {
		if w, ok := state.Columns.Widths[treeColumnID(c)]; ok && w > 0 {
			return true
		}
	}
	return col != lastDisplayedTreeColumn(state, columns)
}

func maskTrailingTreeHeaderDivider(c *ui.Context, el ui.Element, tok theme.Tokens, grip float32, hoverable bool) {
	rtl := c.Direction() == ui.RightToLeft
	gripState := ui.Local(el, "mila-treetable-grip-state", func() treeHeaderGripState { return treeHeaderGripState{} })
	if !el.InView() || c.WindowHidden() || el.IsDisabled() {
		gripState.pressed = false
	}
	w := el.LayoutBounds().W
	inGrip := func(x float32) bool {
		if !(w > 0) {
			return false
		}
		if rtl {
			return x >= 0 && x <= grip
		}
		return x >= w-grip && x <= w
	}
	el.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 && inGrip(ev.X) {
				gripState.pressed = true
			}
		case ui.InputPointerUp:
			gripState.pressed = false
		}
	})
	px, _, over := el.PointerPosition()
	if (over && inGrip(px)) || gripState.pressed {
		return
	}
	fill := tok.Surface.Canvas
	if hoverable && el.Hovered() {
		fill = theme.Composite(tok.Surface.Hover, tok.Surface.Canvas)
	}
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 2 {
			return
		}
		const maskW float32 = 1.5
		x := r.X + r.W - maskW
		if rtl {
			x = r.X
		}
		top := max(r.Y+1, r.Y+r.H/4-1)
		bottom := min(r.Y+r.H-1, r.Y+r.H*3/4+1)
		if bottom > top {
			p.Fill(ui.Rect{X: x, Y: top, W: maskW, H: bottom - top}, fill, 0)
		}
	})
}
