package treetable

import (
	"slices"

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
	n := s.nodes[key.id]
	if s.closed || o.Disabled || n == nil || n.disabled {
		return
	}
	if key.notice {
		if s.LoadState(key.id) != TreeTableLoading {
			treeTableRequest(s, key.id, o)
		}
		return
	}
	if s.branch(key.id) {
		open := !s.IsExpanded(key.id)
		s.SetExpanded(key.id, open)
		if open && s.LoadState(key.id) == TreeTableUnloaded {
			treeTableRequest(s, key.id, o)
		}
	} else if o.OnActivate != nil {
		o.OnActivate(key.id)
	}
}

func treeTableClick(c *ui.Context, s *State, key treeTableKey, o Options) {
	n := s.nodes[key.id]
	if s.closed || o.Disabled || n == nil {
		return
	}
	for i := range s.outline.Rows() {
		if s.outline.Item(i) == key {
			s.cursor = i
			break
		}
	}
	s.outline.List.Focus(c)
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

func treeTableLoadButton(c *ui.Context, s *State, id, label string, o Options) {
	n := s.nodes[id]
	disabled := o.OnLoad == nil || o.Disabled || s.closed || n == nil || n.disabled
	request := func() {
		if !disabled {
			treeTableRequest(s, id, o)
		}
	}
	// The focused button takes Enter ahead of OutlineTable's row submission.
	button.StyleButton(c, ui.Button(c, label), button.Style{Size: button.Small, Disabled: disabled}).
		Shrink(0).OnClick(request).OnShortcut(0, ui.KeyEnter, request)
}

func treeTableCheckbox(c *ui.Context, s *State, id string, o Options) {
	value := s.CheckState(id)
	label := i18n.Text(c, "treeTableSelectRow", map[string]any{"name": s.Label(id)})
	control := checkbox.CheckboxState(c, &value, checkbox.Options{Label: label, HideLabel: true, Disabled: o.Disabled || !s.CanSelect(id)})
	control.OnClick(func() {
		if !s.CanSelect(id) {
			return
		}
		s.SetChecked(id, value == ui.CheckOn)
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
	restore := s.prepareRows(o.Compare)
	s.outline.List.Selected = &s.cursor
	s.outline.List.Sort = &s.Sort
	s.outline.List.KeepOffset = true
	s.outline.Indent = 20
	headerStart := c.Theme().Space(2.5) + c.Theme().Space(4) + theme.SpaceInline
	if o.Selectable {
		headerStart += 28 + 8
	}
	s.outline.List.HeaderCell = func(cell ui.Element, col int) {
		if col == 0 {
			cell.PaddingStart(headerStart)
		}
	}
	loadingLabel, loadLabel := i18n.Text(c, "treeTableLoading", nil), i18n.Text(c, "treeTableLoad", nil)
	s.outline.List.Label = func(row int) string {
		key := s.outline.Item(row)
		if key.notice {
			prefix := s.Label(key.id) + " · "
			switch s.LoadState(key.id) {
			case TreeTableLoading:
				return prefix + loadingLabel
			case TreeTableLoadFailed:
				return prefix + s.LoadError(key.id)
			default:
				return prefix + loadLabel
			}
		}
		return s.Label(key.id)
	}
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion || s.closed
	motion.SetRowMotion(&s.outline.List, reduced)
	tok := theme.TokensFor(c.Theme())
	motion.SetTableSurfaces(&s.outline.List, tok.Surface.Canvas, tok.Surface.Base)
	subtleCurrent := tablepkg.ApplySelectionStyle(&s.outline.List, tok, true)
	nativeClick := configureTreeClick(s, o)
	s.disabledOpen = s.disabledOpen[:0]
	if s.hasDisabled {
		for key := range s.outline.Open.All() {
			if n := s.nodes[key.id]; n != nil && n.disabled {
				s.disabledOpen = append(s.disabledOpen, key)
			}
		}
	}
	onExpansion := func(key treeTableKey, open bool) {
		n := s.nodes[key.id]
		if o.Disabled || s.closed || n == nil || n.disabled {
			if open {
				s.outline.Open.Remove(key)
			} else if n != nil && slices.Contains(s.disabledOpen, key) {
				s.outline.Open.Add(key)
			}
			return
		}
		if !key.notice && open && s.LoadState(key.id) == TreeTableUnloaded {
			treeTableRequest(s, key.id, o)
		}
	}
	if s.closed {
		clearTreeExpansionHook(&s.outline)
	} else {
		configureTreeExpansion(&s.outline, onExpansion, reduced)
	}
	cleanColumns := tablecolumns.Sanitize(&s.outline.List, columns)
	table := ui.OutlineTable(c, &s.outline, cleanColumns, s.rootOrder, s.children, func(key treeTableKey, col int) {
		n := s.nodes[key.id]
		if n == nil {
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
					state := s.LoadState(key.id)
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
						ui.Text(c, s.LoadError(key.id)).MinWidth(0).Grow(1).FontSize(theme.FontCaption).TextColor(ink).SingleLine().Ellipsis("…").Tooltip(s.LoadError(key.id)).MaxWidth(180)
						c.Key("retry")
						treeTableLoadButton(c, s, key.id, i18n.Text(c, "treeTableRetry", nil), o)
					default:
						c.Key("load")
						treeTableLoadButton(c, s, key.id, loadLabel, o)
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
			body.OnClick(func() { treeTableClick(c, s, key, o) })
		}
		body.Children(func() {
			if col == 0 && o.Selectable {
				c.Key("selection")
				treeTableCheckbox(c, s, key.id, o)
			}
			if cell != nil {
				cell(key.id, col)
			} else if col == 0 {
				ui.Text(c, s.Label(key.id)).SingleLine().Ellipsis("…")
			}
		})
	}).Disabled(o.Disabled || s.closed)
	if s.hasDisabled {
		reverted := false
		for key := range s.outline.Open.All() {
			if n := s.nodes[key.id]; n != nil && n.disabled && !slices.Contains(s.disabledOpen, key) {
				s.outline.Open.Remove(key)
				reverted = true
			}
		}
		for _, key := range s.disabledOpen {
			if !s.outline.Open.Has(key) {
				s.outline.Open.Add(key)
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
		if key, ok := s.currentKey(); ok && s.outline.List.Focused(c) {
			treeTableSubmit(s, key, o)
		}
	})
	if o.Selectable && !o.Disabled && !s.closed && s.outline.List.Focused(c) {
		s.outline.List.OnShortcut(c, 0, ui.KeySpace, func() {
			id := s.CurrentID()
			if s.CanSelect(id) {
				s.SetChecked(id, s.CheckState(id) != ui.CheckOn)
				if o.OnSelectionChange != nil {
					o.OnSelectionChange()
				}
			}
		})
		s.outline.List.OnShortcut(c, ui.Cmd, ui.KeyA, func() {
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
