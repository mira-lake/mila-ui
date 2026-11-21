package filetree

import (
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	inputpkg "github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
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
	// FitContent lets the native outline size the tree up to Height (default 340).
	// Taller content keeps its native scrolling and viewport rendering.
	FitContent bool
	// HideHeader omits the built-in toolbar when a host supplies the heading.
	// Row context menus, keyboard commands and Search remain available.
	HideHeader bool
	Multiple   bool
	Compact    bool
	Search     bool
	ReadOnly   bool
	// Active is the document shown by the host, independently of selection.
	Active          FileTreeItem
	AutoReveal      bool
	Refresh         func(FileRef)
	Refreshing      bool
	Density         FileTreeDensity
	Sort            FileTreeSort
	HideGuides      bool
	MonochromeIcons bool
	HideIgnored     bool
	HideDotFiles    bool
	// Trailing builds caller-owned metadata or independent controls for the
	// original item, synchronously during row construction. It must not retain
	// Context or elements. TrailingWidth reserves its slot on every row; zero
	// uses 76 DIP. Built-in status accessories remain before this slot.
	Trailing      func(*ui.Context, FileTreeItem)
	TrailingWidth float32
}

type fileTreeDrag struct {
	Owner *FileTreeState
	Ref   FileRef
	Items []FileTreeItem
}

func fileTreeText(c *ui.Context, key string) string {
	return i18n.Text(c, "fileTree"+key, nil)
}

// FileTree composes a virtualized native Outline and original-object actions.
// Retain State and use Replace/Apply/Invalidate when host snapshots change.
func FileTree(c *ui.Context, s *FileTreeState, o FileTreeOptions) ui.Element {
	m0 := s.model()
	if m0.sort != o.Sort || m0.hideIgnored != o.HideIgnored || m0.hideDotFiles != o.HideDotFiles {
		m0.sort, m0.hideIgnored, m0.hideDotFiles = o.Sort, o.HideIgnored, o.HideDotFiles
		m0.projectionDirty = true
	}
	m := s.prepare(o.Compact)
	if o.AutoReveal && (!m.autoReveal || o.Active != m.lastActive) {
		m.followPending = o.Active
	}
	if !o.AutoReveal {
		m.followPending = FileTreeItem{}
	}
	m.autoReveal, m.lastActive = o.AutoReveal, o.Active
	if target := m.followPending; target != (FileTreeItem{}) && m.revealable(target) {
		if _, visible := m.aliases[target]; m.query != "" && visible {
			s.Selected, m.reveal = target.ID, target
		} else {
			s.Reveal(target)
			m = s.prepare(o.Compact)
		}
		m.followPending = FileTreeItem{}
	}
	m.activeDir = m.directory(o.Active)
	height := o.Height
	if height <= 0 {
		height = 340
	}
	label := o.Label
	if label == "" {
		label = fileTreeText(c, "Label")
	}
	t := c.Theme()
	tok := theme.TokensFor(t)
	refreshRef := s.fileRefreshRef()
	readOnlyLabel, modifiedLabel, linkLabel, changedLabel := fileTreeText(c, "ReadOnly"), fileTreeText(c, "Modified"), fileTreeText(c, "Link"), fileTreeText(c, "ContainsChanges")
	ignoredLabel := fileTreeText(c, "Ignored")
	// Keep the rename editor under its native keyed Outline row even when
	// filtering/collapse/removal hides the original object. Reparenting the
	// input into a separate dock would discard its native selection and undo.
	docked := m.Edit != (FileTreeItem{}) && m.editAction == FileTreeRename && !m.inlineEdit()
	roots := m.Roots
	if docked {
		if len(m.dockedRoots) == 0 || m.dockedRoots[0] != m.Edit {
			m.dockedRoots = append(append(m.dockedRoots[:0], m.Edit), roots...)
		}
		roots = m.dockedRoots
	} else {
		m.dockedRoots = nil
	}
	root := ui.Column(c).FillWidth().MinWidth(0).MinHeight(0).Border(1, tok.Border.Base).Radius(8).Clip().Gap(0)
	hidden := c.WindowHidden()
	actions := ui.Local(root, "actions", func() fileTreeMenu { return fileTreeMenu{} })
	if hidden || actions.model != m || actions.embedded != o.HideHeader ||
		actions.open && m.index[actions.target] == nil {
		*actions = fileTreeMenu{model: m, embedded: o.HideHeader}
	}
	editor := handlepool.Local(c, root, "editor")
	returnFocus := m.Edit == (FileTreeItem{}) && !hidden && editor.FocusWithin(c)
	if o.FitContent {
		root.MaxHeight(height)
	} else {
		root.Height(height)
	}
	if m.Edit != (FileTreeItem{}) && m.pending == nil {
		root.OnShortcut(0, ui.KeyEscape, s.CancelEdit)
	}
	root.Children(func() {
		if !o.HideHeader {
			s.fileTreeHeader(c, label, o, actions, hidden)
		}
		if o.Search {
			ui.Column(c).FillWidth().Padding(0, 10, 8).Children(func() {
				inputpkg.StyleInput(c, ui.SearchField(c, &s.Query)).Label(fileTreeText(c, "Search")).Placeholder(fileTreeText(c, "Search")).FillWidth()
			})
		}
		if m.Edit != (FileTreeItem{}) && m.editAction != FileTreeRename {
			ui.Column(c).FillWidth().Padding(4, 10, 8).Gap(4).Children(func() {
				ui.Text(c, m.Edit.Ref.Path).FontSize(theme.FontCaption).TextColor(tok.Text.Muted).SingleLine().Ellipsis("…")
				if m.index[m.Edit] == nil {
					ui.Text(c, fileTreeText(c, "Missing")).FontSize(theme.FontCaption).TextColor(tok.Status.Danger.Text)
				}
				s.fileNameEditor(c, o, editor)
			})
		}
		m.Outline.List.Selected = &m.cursor
		m.Outline.List.Selection = nil
		if o.Multiple {
			m.Outline.List.Selection = &m.Chosen
		}
		m.Outline.List.MenuKeepsSelection = true
		m.Outline.List.Header = nil
		if docked {
			// Keep the editor's keyed row and native undo while excluding the
			// dock from document selection, typeahead and dragging.
			m.Outline.List.Header = func(i int) bool { return i == 0 }
		}
		m.Outline.List.Label = func(i int) string {
			key := m.Outline.Item(i)
			if docked && key == m.Edit {
				return m.Edit.Ref.Path
			}
			n := m.index[key]
			parts := []string{m.Rows[key].Label}
			if n.Ignored {
				parts = append(parts, ignoredLabel)
			}
			if n.StatusLabel != "" {
				parts = append(parts, n.StatusLabel)
			} else if n.Status != "" {
				parts = append(parts, n.Status)
			}
			if n.ReadOnly {
				parts = append(parts, readOnlyLabel)
			}
			if n.Modified {
				parts = append(parts, modifiedLabel)
			}
			if n.LinkTarget != "" {
				parts = append(parts, linkLabel+": "+n.LinkTarget)
			}
			if n.ContainsChanges {
				parts = append(parts, changedLabel)
			}
			return strings.Join(parts, " · ")
		}
		m.Outline.List.DragRows = nil
		if o.Action != nil && !o.ReadOnly {
			m.Outline.List.DragRows = func(rows []int) any {
				var items []FileTreeItem
				for _, i := range rows {
					items = append(items, m.Outline.Item(i))
				}
				return fileTreeDrag{Owner: s, Ref: s.Ref, Items: m.topItems(items)}
			}
		}
		m.Outline.Prefix = func(r ui.OutlineRow) {
			ui.Box(c).Width(6 + fileTreeIndent*float32(r.Depth)).Shrink(0)
			r.Arrow().Size(fileTreeArrow, fileTreeRowHeight(o.Density)).Shrink(0).Children(func() {
				if r.Branch {
					glyph := icons.ChevronRight()
					if c.Direction() == ui.RightToLeft {
						glyph = icons.ChevronLeft()
					}
					if r.Open {
						glyph = icons.ChevronDown()
					}
					ui.Icon(c, glyph).Size(14, 14).TextColor(tok.Text.Muted).AccessHidden(true)
				}
			}).Center()
		}
		// Retain native row selection and focus, with a quiet selection fill
		// that leaves language glyphs and status colors readable.
		quiet := *t
		quiet.Accent, quiet.AccentText = tok.Selection.Surface.Over(tok.Surface.Canvas), tok.Selection.Text
		quiet.InactiveAccent = tok.Surface.Hover
		if tok.Mode == theme.AppearanceBlack {
			quiet.InactiveAccent = tok.Selection.Surface
		}
		c.SetTheme(&quiet)
		out := ui.Outline(c.Key("outline"), &m.Outline, roots, func(key FileTreeItem) []FileTreeItem {
			if docked && key == m.Edit {
				return nil
			}
			return m.Rows[key].children
		}, func(key FileTreeItem) { s.fileRow(c, key, o, tok, docked && key == m.Edit, hidden, editor) }).Grow(1).MinHeight(0).FillWidth().Label(label)
		c.SetTheme(t)
		if returnFocus {
			m.Outline.List.Focus(c)
		}
		out.OnChange(func() {
			key := m.current()
			if m.index[key] == nil {
				return
			}
			s.Selected, m.selected = key.ID, key.ID
			if !o.Multiple {
				m.Chosen.Clear()
				m.Chosen.Add(key)
			}
			if o.OnSelection != nil {
				o.OnSelection(s.Selection())
			}
			s.fileActivate(key, false, o)
		}).OnSubmit(func() {
			if m.Outline.List.Focused(c) {
				s.fileActivate(m.current(), true, o)
			}
		})
		out.OnShortcut(0, ui.KeyF2, func() {
			if m.Outline.List.Focused(c) && !o.ReadOnly && o.Action != nil {
				s.Edit(m.current(), FileTreeRename)
			}
		})
		out.OnShortcut(ui.Shift, ui.KeyF10, func() {
			if key := m.current(); !hidden && m.Outline.List.Focused(c) && m.index[key] != nil {
				actions.target, actions.open = key, true
			}
		})
		if o.HideHeader {
			// The toolbar normally hosts the keyboard cursor's menu. An embedded
			// tree keeps that menu on the native outline instead of losing it
			// together with the toolbar's trigger.
			if !actions.open {
				actions.target = m.current()
			}
			s.fileContextMenu(c, out, &actions.open, actions.target, o, hidden)
		}
		out.OnShortcut(0, ui.KeyF5, func() {
			if o.Refresh != nil && !o.Refreshing {
				o.Refresh(refreshRef)
			}
		})
		if m.restore != (FileTreeItem{}) {
			for i := range m.Outline.Rows() {
				if m.Outline.Item(i) == m.restore {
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
			m.selectRequested(c, s, docked)
		}
		if !hidden && m.focusEdit && m.editAction == FileTreeRename {
			for i := range m.Outline.Rows() {
				if m.Outline.Item(i) == m.Edit {
					m.Outline.List.ScrollIntoView(i)
					c.Invalidate()
					break
				}
			}
		}
		var reads []FileTreeRead
		if m.query == "" {
			for i := range m.Outline.Rows() {
				key := m.Outline.Item(i)
				if docked && key == m.Edit {
					continue
				}
				row := m.Rows[key]
				n := m.index[key]
				open := m.Outline.Open.Has(key)
				wasOpen := m.index[row.chain[0]].Expanded
				for _, member := range row.chain {
					m.index[member].Expanded = open
				}
				if open && !wasOpen && n.Directory && (!n.Loaded || n.Partial) && !n.Loading && o.Read != nil {
					reads = append(reads, s.beginRead(n))
				}
			}
		}
		for _, read := range reads {
			if s.reads[read.Request] == read && s.Ref == read.Ref {
				o.Read(read)
			}
		}
		if len(m.Roots) == 0 {
			ui.Text(c, fileTreeText(c, "Empty")).FontSize(theme.FontCaption).TextColor(tok.Text.Muted).Padding(10, 12)
		}
		if m.errorText != "" || m.pending != nil {
			message := m.errorText
			color := tok.Status.Danger.Text
			if m.pending != nil {
				message, color = fileTreeText(c, "Pending"), tok.Text.Muted
			}
			ui.Text(c, message).FontSize(theme.FontCaption).TextColor(color).Padding(6, 12).FillWidth()
		}
	})
	return root
}

func (m *fileTreeModel) current() FileTreeItem {
	if m.cursor >= 0 && m.cursor < m.Outline.Rows() {
		return m.Outline.Item(m.cursor)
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

func (m *fileTreeModel) selectRequested(c *ui.Context, s *FileTreeState, docked bool) {
	wasSelected := m.cursor >= 0 || m.Chosen.Len() > 0
	m.cursor = -1
	m.Chosen.Clear()
	start := 0
	if docked {
		start = 1
	}
	target, id := m.aliases[m.reveal], s.Selected
	if m.reveal != (FileTreeItem{}) {
		id = ""
	}
	for i := start; i < m.Outline.Rows(); i++ {
		key := m.Outline.Item(i)
		if key == target || key.ID == id {
			m.cursor = i
			m.Chosen.Add(key)
			m.Outline.List.ScrollIntoView(i)
			c.Invalidate()
			break
		}
	}
	s.Selected = m.current().ID
	m.selected, m.reveal = s.Selected, FileTreeItem{}
	if s.Selected == "" && wasSelected {
		c.Invalidate()
	}
}

type fileTreeRowMenu struct {
	model *fileTreeModel
	open  bool
}

func (s *FileTreeState) fileRow(c *ui.Context, key FileTreeItem, o FileTreeOptions, tok theme.Tokens, docked, hidden bool, editor *ui.Handle) {
	m := s.model()
	n, row := m.index[key], m.Rows[key]
	missing := n == nil
	if missing {
		n = &FileNode{Name: filepath.Base(key.Ref.Path), Path: key.Ref.Path}
	}
	if docked {
		row.depth = 0
	}
	content := ui.Row(c).Grow(1).MinWidth(0).MinHeight(fileTreeRowHeight(o.Density)).
		Padding(0).PaddingStart(2).PaddingEnd(fileTreeEdge).Gap(6).AlignItems(ui.Center).Tooltip(n.Path)
	rtl := c.Direction() == ui.RightToLeft
	if n.Ignored {
		content.Tooltip(n.Path + "\n" + fileTreeText(c, "Ignored"))
	}
	if !o.HideGuides {
		m.drawGuides(content, row, tok.Border, rtl)
	}
	selected := !docked && ((!o.Multiple && m.current() == key) || (o.Multiple && m.Chosen.Has(key)))
	if m.current() == key && m.Outline.List.Focused(c) && c.WindowActive() {
		fileTreeRowRing(content, row.depth, tok.Focus.Ring, rtl)
	} else if selected && (tok.Mode == theme.AppearanceBlack || tok.HighContrast) {
		fileTreeRowRing(content, row.depth, tok.Selection.Border, rtl)
	}
	content.Children(func() {
		fileTreeDrawGlyph(c, n, m.Outline.Open.Has(key), o.MonochromeIcons, tok.Text.Muted)
		if m.Edit == key && m.editAction == FileTreeRename {
			ui.Column(c).Grow(1).MinWidth(0).Children(func() {
				s.fileNameEditor(c, o, editor)
				if docked {
					ui.Text(c, key.Ref.Path).FontSize(theme.FontCaption).TextColor(tok.Text.Muted).SingleLine().Ellipsis("…").FillWidth()
					if missing {
						ui.Text(c, fileTreeText(c, "Missing")).FontSize(theme.FontCaption).TextColor(tok.Status.Danger.Text)
					}
				}
			})
		} else {
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				color := tok.Text.Primary
				if n.Ignored {
					color = tok.Text.Muted
				} else if n.Status != "" && n.StatusTone != FileTreeStatusNormal {
					color = fileTreeTone(tok, n.StatusTone)
				}
				weight := 400
				if n.Directory || key == o.Active {
					weight = 500
				}
				ui.RichText(c, fileTreeSpans(row.Label, m.query, tok.Selection.TextSurface)...).FontSize(theme.FontBody).FontWeight(weight).TextColor(color).SingleLine().Ellipsis("…").FillWidth()
				if m.query != "" && !n.Directory {
					ui.RichText(c, fileTreeSpans(filepath.Dir(n.Path), m.query, tok.Selection.TextSurface)...).FontSize(theme.FontCaption).TextColor(tok.Text.Muted).SingleLine().Ellipsis("…").FillWidth()
				}
				if n.Error != "" {
					ui.Text(c, n.Error).FontSize(theme.FontCaption).TextColor(tok.Status.Danger.Text).FillWidth()
				}
			})
		}
		s.fileTreeAccessories(c, n, o, tok)
		if o.Trailing != nil {
			width := o.TrailingWidth
			if width <= 0 {
				width = 76
			}
			ui.Row(c.Key("host-trailing")).Width(width).MinWidth(0).Shrink(0).AlignItems(ui.Center).Justify(ui.End).
				Children(func() { o.Trailing(c, key) })
		}
	})
	if docked {
		return
	}
	actions := ui.Local(content, "menu", func() fileTreeRowMenu { return fileTreeRowMenu{} })
	if actions.model != m {
		*actions = fileTreeRowMenu{model: m}
	}
	s.fileContextMenu(c, content, &actions.open, key, o, hidden)
	if actions.open {
		fileTreeRowRing(content, row.depth, tok.Focus.Ring, rtl)
	}
	if o.Action != nil && !o.ReadOnly && n.Directory {
		valid := func(d fileTreeDrag) bool {
			return d.Owner == s && d.Ref == s.Ref && s.CanMove(d.Items, key) && (o.CanMove == nil || o.CanMove(d.Items, key))
		}
		if drag, over := ui.DragOver[fileTreeDrag](content); over {
			color := tok.Status.Danger.Text
			if valid(drag) {
				color = tok.Action.Primary
				if !m.Outline.Open.Has(key) {
					if m.hover != key {
						m.hover, m.hoverDue = key, c.Now().Add(600*time.Millisecond)
					}
					if c.Now().Before(m.hoverDue) {
						c.After(m.hoverDue.Sub(c.Now()))
					} else {
						m.Outline.Open.Add(key)
						m.hover = FileTreeItem{}
						c.Invalidate()
					}
				}
			} else {
				content.Cursor(ui.CursorNotAllowed)
				if m.hover == key {
					m.hover = FileTreeItem{}
				}
			}
			fileTreeRowRing(content, row.depth, color, rtl)
		} else if m.hover == key {
			m.hover = FileTreeItem{}
		}
		if drag, dropped := ui.Drop[fileTreeDrag](content); dropped && valid(drag) {
			if q, ok := s.Request(FileTreeMove, key, drag.Items, ""); ok {
				o.Action(q)
			}
		}
	}
}

func (s *FileTreeState) fileTreeAccessories(c *ui.Context, n *FileNode, o FileTreeOptions, tok theme.Tokens) {
	retry := n.Directory && n.Error != "" && o.Read != nil
	readState := n.Loading || retry || n.Directory && (!n.Loaded || n.Partial)
	if n.LinkTarget == "" && !n.Modified && !(n.Directory && n.ContainsChanges) && !readState && !n.ReadOnly && n.Status == "" {
		return
	}
	ui.Row(c).Shrink(0).Gap(0).AlignItems(ui.Center).Children(func() {
		slot := func(draw func()) {
			ui.Box(c).MinWidth(fileTreeSlot).MinHeight(16).Shrink(0).Center().Children(draw)
		}
		if n.LinkTarget != "" {
			slot(func() {
				ui.Icon(c, icons.Link2()).Size(12, 12).TextColor(tok.Text.Muted).Tooltip(n.LinkTarget).Label(fileTreeText(c, "Link") + ": " + n.LinkTarget)
			})
		}
		if n.Modified {
			slot(func() {
				ui.Box(c).Size(6, 6).Radius(3).Background(tok.Text.Muted).Tooltip(fileTreeText(c, "Modified")).Label(fileTreeText(c, "Modified"))
			})
		}
		if n.Directory && n.ContainsChanges {
			slot(func() {
				ui.Box(c).Size(5, 5).Radius(3).Background(tok.Status.Warning.Mark).Tooltip(fileTreeText(c, "ContainsChanges")).Label(fileTreeText(c, "ContainsChanges"))
			})
		}
		if n.Loading {
			slot(func() {
				label := fileTreeText(c, "Loading")
				if c.Preferences().ReduceMotion {
					ui.Icon(c, icons.LoaderCircle()).Size(12, 12).Shrink(0).TextColor(tok.Text.Muted).
						Role(ui.RoleProgress).Range(0, 1, -1).Label(label)
				} else {
					ui.Spinner(c).Size(12, 12).Label(label)
				}
			})
		} else if retry {
			slot(func() {
				readAgain := func() {
					if read := s.Begin(n); read.Request != 0 {
						o.Read(read)
					}
				}
				button.IconButton(c, fileTreeText(c, "Retry"), icons.RotateCw(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).
					Size(fileTreeSlot, fileTreeSlot).OnClick(readAgain).OnShortcut(0, ui.KeyEnter, readAgain)
			})
		} else if n.Directory && (!n.Loaded || n.Partial) {
			key := "Partial"
			if !n.Loaded {
				key = "Unloaded"
			}
			ui.Text(c, fileTreeText(c, key)).FontSize(theme.FontCaption).TextColor(tok.Text.Muted).SingleLine()
		}
		if n.ReadOnly {
			slot(func() { ui.Icon(c, icons.Lock()).Size(12, 12).Label(fileTreeText(c, "ReadOnly")) })
		}
		if n.Status != "" {
			slot(func() {
				ui.Text(c, n.Status).Font("monospace").FontSize(theme.FontCaption).FontWeight(500).
					TextColor(fileTreeTone(tok, n.StatusTone)).SingleLine().Tooltip(n.StatusLabel).Label(n.StatusLabel)
			})
		}
	})
}

func (s *FileTreeState) fileNameEditor(c *ui.Context, o FileTreeOptions, editor *ui.Handle) {
	m := s.model()
	invalidName := fileTreeText(c, "InvalidName")
	n := m.index[m.Edit]
	readOnly := o.ReadOnly || o.Action == nil || n == nil || n.ReadOnly || m.pending != nil
	commit := func() {
		if readOnly {
			return
		}
		if strings.TrimSpace(m.Name) == "" || m.Name == "." || m.Name == ".." || strings.ContainsAny(m.Name, "/\\\x00") {
			m.errorText = invalidName
			return
		}
		if q, ok := s.Request(m.editAction, m.Edit, []FileTreeItem{m.Edit}, m.Name); ok {
			o.Action(q)
		}
	}
	ui.Row(c).Bind(editor).Grow(1).MinWidth(0).Gap(4).AlignItems(ui.Center).Children(func() {
		input := inputpkg.StyleInput(c, ui.TextInput(c.Key(m.Edit), &m.Name)).Height(28).Grow(1).MinWidth(0).ReadOnly(readOnly).Label(fileTreeText(c, "Name"))
		if m.focusEdit {
			input.Focus()
			end := utf8.RuneCountInString(m.Name)
			if m.editAction == FileTreeRename && n != nil && !n.Directory {
				if dot := strings.LastIndex(m.Name, "."); dot > 0 {
					end = utf8.RuneCountInString(m.Name[:dot])
				}
			}
			input.SetTextSelection(0, end)
			m.focusEdit = false
		}
		input.OnSubmit(commit).OnShortcut(0, ui.KeyEscape, s.CancelEdit)
		// The outline also has an Enter shortcut. Let each editor action
		// claim that key when its own button has focus.
		button.IconButton(c, fileTreeText(c, "Confirm"), icons.Check(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: readOnly}).
			OnClick(commit).OnShortcut(0, ui.KeyEnter, commit)
		button.IconButton(c, fileTreeText(c, "Cancel"), icons.X(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: m.pending != nil}).
			OnClick(s.CancelEdit).OnShortcut(0, ui.KeyEnter, s.CancelEdit)
	})
}

func (s *FileTreeState) fileContextMenu(c *ui.Context, target ui.Element, open *bool, key FileTreeItem, o FileTreeOptions, hidden bool) {
	if hidden {
		*open = false
		return
	}
	m := ui.ContextMenuBase(c, target, open)
	if !m.Open() {
		return
	}
	services := c.Services()
	menu.BuildPopup(c, m, s.fileMenu(c, key, o), menu.MenuOptions{
		Title: s.fileName(key), Label: fileTreeText(c, "Actions"),
		OnAction: func(action string) { s.fileAction(services, key, action, o) },
	}, false)
}

func (s *FileTreeState) fileMenu(c *ui.Context, key FileTreeItem, o FileTreeOptions) []menu.MenuGroup {
	m := s.model()
	n := m.index[key]
	writable := n != nil && !n.ReadOnly && !o.ReadOnly && o.Action != nil && m.pending == nil
	parent := m.index[m.directory(key)]
	create := parent != nil && !parent.ReadOnly && !o.ReadOnly && o.Action != nil && m.pending == nil
	return []menu.MenuGroup{{ID: "files", Items: []menu.MenuEntry{
		{ID: string(FileTreeNewFile), Label: fileTreeText(c, "NewFile"), Icon: icons.FilePlus(), Disabled: !create},
		{ID: string(FileTreeNewDirectory), Label: fileTreeText(c, "NewDirectory"), Icon: icons.FolderPlus(), Disabled: !create},
		{ID: string(FileTreeRename), Label: fileTreeText(c, "Rename"), Icon: icons.Pencil(), Shortcut: &menu.MenuShortcut{Hint: "F2", Key: ui.KeyF2}, Disabled: !writable},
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
		if FileTreeAction(action) == FileTreeNewFile || FileTreeAction(action) == FileTreeNewDirectory {
			key = s.model().directory(key)
		}
		s.Edit(key, FileTreeAction(action))
		return
	}
	items := []FileTreeItem{key}
	if s.model().Chosen.Has(key) {
		items = s.model().topItems(s.Selection())
	}
	if q, ok := s.Request(FileTreeDelete, key, items, ""); ok {
		o.Action(q)
	}
}
