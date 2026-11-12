package mila

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/icons"
)

// FileTreeOptions styles one retained Outline. Read/Open retain the original
// API. Activate distinguishes preview (false) from Enter/double-click (true).
// Without Action, structural commands are unavailable, including drag/move.
type FileTreeOptions struct {
	Read        func(FileTreeRead)
	Open        func(FileRef)
	Activate    func(FileTreeItem, bool)
	Action      func(FileTreeActionRequest)
	OnSelection func([]FileTreeItem)
	CanMove     func([]FileTreeItem, FileTreeItem) bool
	Label       string
	Height      float32
	Multiple    bool
	Compact     bool
	Search      bool
	ReadOnly    bool
}

type fileTreeDrag struct {
	Owner *FileTreeState
	Ref   FileRef
	Items []FileTreeItem
}

func fileTreeText(c *ui.Context, key string) string {
	return componentText(c, "fileTree"+key, nil)
}

// FileTree composes a virtualized native Outline and original-object actions.
// Retain State and use Replace/Apply/Invalidate when host snapshots change.
func FileTree(c *ui.Context, s *FileTreeState, o FileTreeOptions) ui.Element {
	m := s.prepare(o.Compact)
	height := o.Height
	if height <= 0 {
		height = 340
	}
	label := o.Label
	if label == "" {
		label = fileTreeText(c, "Label")
	}
	t := c.Theme()
	services := c.Services()
	root := ui.Column(c).FillWidth().MinWidth(0).Height(height).Border(1, t.Border).Radius(8).Clip().Gap(0)
	root.Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Height(40).Padding(0, 12).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, icons.FolderTree()).Size(16, 16).TextColor(t.TextMuted).AccessHidden(true)
			ui.Text(c, label).FontSize(FontBody).FontWeight(500).SingleLine().Ellipsis("…").MinWidth(0).Grow(1)
			if o.Action != nil {
				if !m.menuOpen {
					m.menu = m.current()
				}
				key := m.menu
				DropdownMenu(c, &m.menuOpen, s.fileMenu(c, key, o), MenuOptions{
					Label: fileTreeText(c, "Actions"), Title: s.fileName(key),
					Trigger:  ButtonOptions{Style: ButtonStyle{Variant: Quiet, Size: Small, IconOnly: true}, Icon: icons.Ellipsis()},
					OnAction: func(action string) { s.fileAction(services, key, action, o) },
				})
			}
		})
		if o.Search {
			ui.Column(c).FillWidth().Padding(0, 10, 8).Children(func() {
				StyleInput(c, ui.SearchField(c, &s.Query)).Label(fileTreeText(c, "Search")).Placeholder(fileTreeText(c, "Search")).FillWidth()
			})
		}
		if m.edit != (FileTreeItem{}) && m.editAction != FileTreeRename {
			ui.Column(c).FillWidth().Padding(4, 10, 8).Gap(4).Children(func() {
				ui.Text(c, s.fileName(m.edit)).FontSize(FontCaption).TextColor(t.TextMuted)
				s.fileNameEditor(c, o)
			})
		}
		m.outline.List.Selected = &m.cursor
		m.outline.List.Selection = nil
		if o.Multiple {
			m.outline.List.Selection = &m.chosen
		}
		m.outline.List.MenuKeepsSelection = true
		m.outline.List.Label = func(i int) string { return m.rows[m.outline.Item(i)].label }
		m.outline.List.DragRows = nil
		if o.Action != nil && !o.ReadOnly {
			m.outline.List.DragRows = func(rows []int) any {
				var items []FileTreeItem
				for _, i := range rows {
					items = append(items, m.outline.Item(i))
				}
				return fileTreeDrag{Owner: s, Ref: s.Ref, Items: m.topItems(items)}
			}
		}
		m.outline.Prefix = func(r ui.OutlineRow) {
			ui.Box(c).Width(6 + 16*float32(r.Depth)).Shrink(0)
			r.Arrow().Size(20, 32).Shrink(0).Children(func() {
				if r.Branch {
					glyph := icons.ChevronRight()
					if r.Open {
						glyph = icons.ChevronDown()
					}
					ui.Icon(c, glyph).Size(14, 14).TextColor(t.TextMuted).AccessHidden(true)
				}
			}).Center()
		}
		out := ui.Outline(c.Key("outline"), &m.outline, m.roots, func(key FileTreeItem) []FileTreeItem {
			return m.rows[key].children
		}, func(key FileTreeItem) { s.fileRow(c, key, o) }).Grow(1).MinHeight(0).FillWidth().Label(label)
		out.OnChange(func() {
			key := m.current()
			if m.index[key] == nil {
				return
			}
			s.Selected, m.selected = key.ID, key.ID
			if !o.Multiple {
				m.chosen.Clear()
				m.chosen.Add(key)
			}
			if o.OnSelection != nil {
				o.OnSelection(s.Selection())
			}
			s.fileActivate(key, false, o)
		}).OnSubmit(func() { s.fileActivate(m.current(), true, o) })
		out.OnShortcut(0, ui.KeyF2, func() {
			if !o.ReadOnly && o.Action != nil {
				s.Edit(m.current(), FileTreeRename)
			}
		})
		if m.restore != (FileTreeItem{}) {
			for i := range m.outline.Rows() {
				if m.outline.Item(i) == m.restore {
					if m.cursor != i {
						m.cursor = i
						c.Invalidate()
					}
					break
				}
			}
			m.restore = FileTreeItem{}
		}
		if s.Selected != m.selected || m.reveal != (FileTreeItem{}) {
			if s.Selected == "" && m.reveal == (FileTreeItem{}) {
				m.cursor = -1
				m.chosen.Clear()
			}
			for i := range m.outline.Rows() {
				key := m.outline.Item(i)
				if (m.reveal != (FileTreeItem{}) && key == m.aliases[m.reveal]) || (m.reveal == (FileTreeItem{}) && key.ID == s.Selected) {
					m.cursor = i
					m.chosen.Clear()
					m.chosen.Add(key)
					m.outline.List.ScrollIntoView(i)
					c.Invalidate()
					break
				}
			}
			m.selected, m.reveal = s.Selected, FileTreeItem{}
		}
		var reads []FileTreeRead
		if m.query == "" {
			for i := range m.outline.Rows() {
				key := m.outline.Item(i)
				row := m.rows[key]
				n := m.index[key]
				open := m.outline.Open.Has(key)
				wasOpen := m.index[row.chain[0]].Expanded
				for _, member := range row.chain {
					m.index[member].Expanded = open
				}
				if open && !wasOpen && n.Directory && (!n.Loaded || n.Partial) && !n.Loading && o.Read != nil {
					reads = append(reads, s.Begin(n))
				}
			}
		}
		for _, read := range reads {
			o.Read(read)
		}
		if len(m.roots) == 0 {
			ui.Text(c, fileTreeText(c, "Empty")).FontSize(FontCaption).TextColor(t.TextMuted).Padding(10, 12)
		}
		if m.errorText != "" || m.pending != nil {
			message := m.errorText
			color := t.Danger
			if m.pending != nil {
				message, color = fileTreeText(c, "Pending"), t.TextMuted
			}
			ui.Text(c, message).FontSize(FontCaption).TextColor(color).Padding(6, 12).FillWidth()
		}
	})
	return root
}

func (m *fileTreeModel) current() FileTreeItem {
	if m.cursor >= 0 && m.cursor < m.outline.Rows() {
		return m.outline.Item(m.cursor)
	}
	return FileTreeItem{}
}

func (s *FileTreeState) fileName(key FileTreeItem) string {
	if n := s.model().index[key]; n != nil {
		return n.Name
	}
	return ""
}

func (s *FileTreeState) fileActivate(key FileTreeItem, permanent bool, o FileTreeOptions) {
	n := s.model().index[key]
	if n == nil || n.Directory {
		return
	}
	if o.Activate != nil {
		o.Activate(key, permanent)
	} else if o.Open != nil {
		o.Open(key.Ref)
	}
}

func (s *FileTreeState) fileRow(c *ui.Context, key FileTreeItem, o FileTreeOptions) {
	m := s.model()
	n, row := m.index[key], m.rows[key]
	t := c.Theme()
	content := ui.Row(c).Grow(1).MinWidth(0).MinHeight(32).Padding(0, 10, 0, 2).Gap(7).AlignItems(ui.Center).Tooltip(n.Path)
	content.Children(func() {
		glyph := n.Icon
		if glyph == nil {
			glyph = icons.File()
			if n.Directory {
				glyph = icons.Folder()
			} else {
				switch strings.ToLower(filepath.Ext(n.Name)) {
				case ".go", ".rs", ".js", ".ts", ".tsx", ".json", ".css", ".html":
					glyph = icons.FileCode()
				case ".md", ".txt":
					glyph = icons.FileText()
				case ".png", ".jpg", ".svg":
					glyph = icons.FileImage()
				}
			}
		}
		ui.Icon(c, glyph).Size(16, 16).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
		if m.edit == key && m.editAction == FileTreeRename {
			s.fileNameEditor(c, o)
		} else {
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, row.label).FontSize(FontBody).SingleLine().Ellipsis("…").FillWidth()
				if n.Error != "" {
					ui.Text(c, n.Error).FontSize(FontCaption).TextColor(t.Danger).FillWidth()
				}
			})
		}
		if n.Loading {
			ui.Spinner(c).Size(12, 12).Label(fileTreeText(c, "Loading"))
		} else if n.Error != "" && o.Read != nil {
			IconButton(c, fileTreeText(c, "Retry"), icons.RotateCw(), ButtonStyle{Variant: Quiet, Size: Small}).OnClick(func() { o.Read(s.Begin(n)) })
		} else if n.Directory && (!n.Loaded || n.Partial) {
			key := "Partial"
			if !n.Loaded {
				key = "Unloaded"
			}
			ui.Text(c, fileTreeText(c, key)).FontSize(FontCaption).TextColor(t.TextMuted)
		}
		if n.ReadOnly {
			ui.Icon(c, icons.Lock()).Size(12, 12).Label(fileTreeText(c, "ReadOnly"))
		}
		if n.Status != "" {
			tone := BadgeNeutral
			switch n.StatusTone {
			case FileTreeStatusSuccess:
				tone = BadgeSuccess
			case FileTreeStatusWarning:
				tone = BadgeWarning
			case FileTreeStatusDanger:
				tone = BadgeDanger
			}
			Badge(c, BadgeOptions{Text: n.Status, Tone: tone, Size: BadgeSmall}).Tooltip(n.StatusLabel).Label(n.StatusLabel)
		}
	})
	var menuOpen = ui.Local(content, "menu", func() *bool { return new(bool) })
	services := c.Services()
	ContextMenu(c, content, *menuOpen, s.fileMenu(c, key, o), ContextMenuOptions{
		Title: n.Name, Label: fileTreeText(c, "Actions"), OnAction: func(action string) { s.fileAction(services, key, action, o) },
	})
	if o.Action != nil && !o.ReadOnly && n.Directory {
		valid := func(d fileTreeDrag) bool {
			return d.Owner == s && d.Ref == s.Ref && s.canMove(d.Items, key) && (o.CanMove == nil || o.CanMove(d.Items, key))
		}
		if drag, over := ui.DragOver[fileTreeDrag](content); over {
			color := t.Danger
			if valid(drag) {
				color = t.Accent
			}
			content.Border(1, color).Radius(4)
		}
		if drag, dropped := ui.Drop[fileTreeDrag](content); dropped && valid(drag) {
			if q, ok := s.request(FileTreeMove, key, drag.Items, ""); ok {
				o.Action(q)
			}
		}
	}
}

func (s *FileTreeState) fileNameEditor(c *ui.Context, o FileTreeOptions) {
	m := s.model()
	invalidName := fileTreeText(c, "InvalidName")
	n := m.index[m.edit]
	readOnly := o.ReadOnly || n == nil || n.ReadOnly || m.pending != nil
	commit := func() {
		if readOnly || o.Action == nil {
			return
		}
		if strings.TrimSpace(m.name) == "" || m.name == "." || m.name == ".." || strings.ContainsAny(m.name, "/\\\x00") {
			m.errorText = invalidName
			return
		}
		if q, ok := s.request(m.editAction, m.edit, []FileTreeItem{m.edit}, m.name); ok {
			o.Action(q)
		}
	}
	ui.Row(c).Grow(1).MinWidth(0).Gap(4).AlignItems(ui.Center).Children(func() {
		input := StyleInput(c, ui.TextInput(c.Key(m.edit), &m.name)).Height(28).Grow(1).MinWidth(0).ReadOnly(readOnly).Label(fileTreeText(c, "Name"))
		if m.focusEdit {
			input.AutoFocus()
			m.focusEdit = false
		}
		input.OnSubmit(commit).OnShortcut(0, ui.KeyEscape, s.CancelEdit)
		IconButton(c, fileTreeText(c, "Confirm"), icons.Check(), ButtonStyle{Variant: Quiet, Size: Small, Disabled: readOnly || o.Action == nil}).OnClick(commit)
		IconButton(c, fileTreeText(c, "Cancel"), icons.X(), ButtonStyle{Variant: Quiet, Size: Small, Disabled: m.pending != nil}).OnClick(s.CancelEdit)
	})
}

func (s *FileTreeState) fileMenu(c *ui.Context, key FileTreeItem, o FileTreeOptions) []MenuGroup {
	m := s.model()
	n := m.index[key]
	writable := n != nil && !n.ReadOnly && !o.ReadOnly && o.Action != nil && m.pending == nil
	directory := n != nil && n.Directory
	return []MenuGroup{{ID: "files", Items: []MenuEntry{
		{ID: string(FileTreeNewFile), Label: fileTreeText(c, "NewFile"), Icon: icons.FilePlus(), Disabled: !writable || !directory},
		{ID: string(FileTreeNewDirectory), Label: fileTreeText(c, "NewDirectory"), Icon: icons.FolderPlus(), Disabled: !writable || !directory},
		{ID: string(FileTreeRename), Label: fileTreeText(c, "Rename"), Icon: icons.Pencil(), Disabled: !writable},
		{ID: "copy-path", Label: fileTreeText(c, "CopyPath"), Icon: icons.Copy(), Disabled: n == nil},
		{ID: string(FileTreeDelete), Label: fileTreeText(c, "Delete"), Icon: icons.Trash2(), Danger: true, Disabled: !writable},
	}}}
}

func (s *FileTreeState) fileAction(services ui.Services, key FileTreeItem, action string, o FileTreeOptions) {
	if action == "copy-path" {
		services.WriteClipboard(key.Ref.Path)
		return
	}
	if o.ReadOnly || o.Action == nil {
		return
	}
	if FileTreeAction(action) != FileTreeDelete {
		s.Edit(key, FileTreeAction(action))
		return
	}
	items := []FileTreeItem{key}
	if s.model().chosen.Has(key) {
		items = s.model().topItems(s.Selection())
	}
	if q, ok := s.request(FileTreeDelete, key, items, ""); ok {
		o.Action(q)
	}
}
