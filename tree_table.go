package mila

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/icons"
)

// TreeTableOptions supplies native presentation and host-owned operations.
// Compare sorts siblings only and is reevaluated on Sort/ReplaceRows/replies.
// OnLoad must dispatch this original request outside the UI thread; publish
// ReceiveChildren on the owning Window.Update. No host I/O occurs in rendering.
type TreeTableOptions struct {
	Label                              string
	Selectable, ReduceMotion, Disabled bool
	Compare                            func(column, a, b string) int
	OnLoad                             func(TreeTableRequest)
	OnSelectionChange                  func()
	OnActivate                         func(id string)
}

func treeTableRequest(s *TreeTableState, id string, o TreeTableOptions) {
	if o.OnLoad == nil {
		return
	}
	if req, ok := s.RequestChildren(id); ok {
		o.OnLoad(req)
	}
}

func treeTableCheckbox(c *ui.Context, s *TreeTableState, id string, o TreeTableOptions) {
	value := s.CheckState(id)
	node := s.nodes[id]
	label := componentText(c, "treeTableSelectRow", map[string]any{"name": node.row.Label})
	control := ui.CheckboxStateBase(c, &value).Label(label).Size(28, 36).Shrink(0).
		Disabled(o.Disabled || !s.CanSelect(id)).Radius(c.Theme().Radius).Center()
	control.Children(func() { checkboxSquare(c, control, value, CheckboxOptions{}) })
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
func TreeTable(c *ui.Context, s *TreeTableState, columns []ui.TableColumn, cell func(id string, col int), o TreeTableOptions) ui.Element {
	s.prepareOrder(o.Compare)
	s.outline.List.Selected = &s.cursor
	s.outline.List.Sort = &s.Sort
	s.outline.List.KeepOffset = true
	s.outline.Indent = 20
	loadingLabel, loadLabel := componentText(c, "treeTableLoading", nil), componentText(c, "treeTableLoad", nil)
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
	SetRowMotion(&s.outline.List, reduced)
	setTableSurfaces(&s.outline.List, c.Theme().Background, c.Theme().Surface)
	onExpansion := func(key treeTableKey, open bool) {
		if !key.notice && open && s.LoadState(key.id) == TreeTableUnloaded {
			treeTableRequest(s, key.id, o)
		}
	}
	if s.closed {
		clearTreeExpansionHook(&s.outline)
	} else {
		configureTreeExpansion(&s.outline, onExpansion, reduced)
	}
	table := ui.OutlineTable(c, &s.outline, columns, s.rootOrder, s.children, func(key treeTableKey, col int) {
		if key.notice {
			if col == 0 {
				ui.Row(c).MinHeight(36).MinWidth(0).Grow(1).Margin(0, 0, 0, SpaceInline).Gap(8).AlignItems(ui.Center).Children(func() {
					if o.Selectable {
						ui.Box(c).Width(28).Shrink(0)
					}
					state := s.LoadState(key.id)
					current, focused := s.currentKey()
					selected := focused && current == key
					switch state {
					case TreeTableLoading:
						tag := TagOptions{Tone: TagProcessing, Icon: icons.LoaderCircle(), Spin: !reduced, Borderless: true}
						if selected {
							tag.Color = c.Theme().AccentText
							tag.Variant = TagOutline
						}
						Tag(c, componentText(c, "treeTableLoading", nil), tag)
					case TreeTableLoadFailed:
						ink := c.Theme().Danger
						if selected {
							ink = c.Theme().AccentText
						}
						ui.Text(c, s.LoadError(key.id)).MinWidth(0).Grow(1).FontSize(FontCaption).TextColor(ink).SingleLine().Ellipsis("…").Tooltip(s.LoadError(key.id)).MaxWidth(180)
						c.Key("retry")
						StyleButton(c, ui.Button(c, componentText(c, "treeTableRetry", nil)), ButtonStyle{Size: Small}).Shrink(0).OnClick(func() { treeTableRequest(s, key.id, o) })
					default:
						c.Key("load")
						StyleButton(c, ui.Button(c, componentText(c, "treeTableLoad", nil)), ButtonStyle{Size: Small}).Disabled(o.OnLoad == nil).OnClick(func() { treeTableRequest(s, key.id, o) })
					}
				})
			}
			return
		}
		body := ui.Row(c).MinHeight(36).MinWidth(0).Gap(8).AlignItems(ui.Center)
		if col == 0 {
			body.Grow(1).Margin(0, 0, 0, SpaceInline)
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
	// With official MyGo, arrow expansion keeps loading as an explicit
	// button in the opened notice row. Enhanced native expansion emits OnLoad for
	// pointer, keyboard and accessibility actions without polling rendering state.
	table.OnSubmit(func() {
		key, ok := s.currentKey()
		if !ok || s.closed || s.nodes[key.id] == nil {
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
	return styleTable(c, table, o.Label)
}
