package filetree

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type fileTreeSelectionScope struct {
	quietTheme    ui.Theme
	quietApp      theme.Appearance
	fallbackTheme ui.Theme
	fallbackApp   theme.Appearance
}

type dirRowHook struct {
	m   *fileTreeModel
	key Item
}

func (h *dirRowHook) observe(ev ui.InputEvent) {
	if h.key == (Item{}) || ev.Button != 0 {
		return
	}
	switch ev.Kind {
	case ui.InputPointerDown:
		// Native RowClicked covers click 1 and RowDoubleClicked arms click 2.
		// Rapid click 3+ arrives as quietClick with neither flag set, so arm
		// it on press and still require a clean same-row release to toggle.
		h.m.dirPress = &dirClickCandidate{
			key:   h.key,
			mods:  ev.Mods,
			armed: ev.Clicks >= 3 && ev.Mods == 0,
		}
	case ui.InputPointerUp:
		if r := h.m.dirRelease; r != nil && r.key == h.key {
			r.released = true
		}
	}
}

func (v *treeView) outline(c *ui.Context, label string, actions *fileTreeMenu, returnFocus bool) {
	m, o, tok := v.m, v.o, v.tok
	origTheme := c.Theme()
	origApp := theme.AppearanceOf(c)
	// Keep the rename editor under its native keyed Outline row even when
	// filtering/collapse/removal hides the original object. Reparenting the
	// input into a separate dock would discard its native selection and undo.
	docked := m.Edit != (Item{}) && m.editAction == FileTreeRename && !m.inlineEdit()
	roots := m.Roots
	if docked {
		if len(m.dockedRoots) == 0 || m.dockedRoots[0] != m.Edit {
			m.dockedRoots = append(append(m.dockedRoots[:0], m.Edit), roots...)
		}
		roots = m.dockedRoots
	} else {
		m.dockedRoots = nil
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
	m.Outline.List.Label = v.rowLabels(c, docked)
	v.configureDrag()
	var indentHook *dirRowHook
	var indentClicked, indentDouble bool
	arrowInk := tok.Text.Muted
	m.Outline.Prefix = func(r ui.OutlineRow) {
		indent := ui.Box(c).Width(6 + fileTreeIndent*float32(r.Depth)).MinHeight(fileTreeRowHeight(o.Density)).AlignSelf(ui.Stretch).Shrink(0)
		if o.FolderClick != FileTreeFolderClickSelectOnly && r.Branch {
			indentClicked = indent.RowClicked()
			indentDouble = indent.RowDoubleClicked()
			hook := &dirRowHook{m: m}
			indentHook = hook
			indent.ObserveInput(hook.observe)
		} else {
			indentHook, indentClicked, indentDouble = nil, false, false
		}
		r.Arrow().Size(fileTreeArrow, fileTreeRowHeight(o.Density)).Shrink(0).Children(func() {
			if r.Branch {
				glyph := icons.ChevronRight()
				if c.Direction() == ui.RightToLeft {
					glyph = icons.ChevronLeft()
				}
				if r.Open {
					glyph = icons.ChevronDown()
				}
				ui.Icon(c, glyph).Size(14, 14).TextColor(arrowInk).AccessHidden(true)
			}
		}).Center()
	}
	var candKeys []Item
	var candBounds []ui.Rect
	var candHovered, candFocused []bool
	var candMod, candChanged, candStatus []ui.Element
	recordHover := func(key Item, bounds ui.Rect, hovered, focused bool, mod, changed, st ui.Element) {
		candKeys = append(candKeys, key)
		candBounds = append(candBounds, bounds)
		candHovered = append(candHovered, hovered)
		candFocused = append(candFocused, focused)
		candMod = append(candMod, mod)
		candChanged = append(candChanged, changed)
		candStatus = append(candStatus, st)
	}
	var out ui.Element
	var syncOpen bool
	host := ui.Column(c.Key(m.partKey("outline-host"))).Grow(1).MinHeight(0).FillWidth().Clip()
	var scope *fileTreeSelectionScope
	if origTheme != nil {
		// Retain stable Theme/Appearance pointers in ui.Local so theme.WithAppearance
		// reuses one appearance slot across frames without mutating window theme.
		scope = ui.Local(host, "mila-filetree-selection-scope", func() fileTreeSelectionScope {
			return fileTreeSelectionScope{}
		})
		if origApp == nil {
			// Copy the native theme value onto a private pointer so registering
			// fallbackApp in the window pass slot map never aliases the window's
			// unadopted *ui.Theme for deferred sibling builders.
			scope.fallbackTheme = *origTheme
			scope.fallbackApp = theme.Appearance{
				Options: theme.AppearanceOptions{
					Mode:         tok.Mode,
					LightPreset:  tok.Preset,
					DarkPreset:   tok.Preset,
					HighContrast: tok.HighContrast,
				},
				Theme:   &scope.fallbackTheme,
				Overlay: tok.Surface.Overlay,
			}
			origApp = &scope.fallbackApp
		}
		scope.quietTheme = *origTheme
		scope.quietTheme.Accent = fileTreeSelectionFill(tok, true)
		scope.quietTheme.AccentText = tok.Selection.Text
		scope.quietTheme.InactiveAccent = fileTreeSelectionFill(tok, false)
		scope.quietApp = *origApp
		scope.quietApp.Theme = &scope.quietTheme
	}
	host.Children(func() {
		buildOutline := func() {
			// The native outline flattens before its row builders handle disclosure
			// and hover. Synchronize only rows made for this exact set of open items.
			syncOpen = v.canAct() && m.query == "" && m.expansionChanged()
			if syncOpen {
				m.rememberOpen()
			}
			out = ui.Outline(c.Key(m.partKey("outline")), m.Outline, roots, func(key Item) []Item {
				if docked && key == m.Edit {
					return nil
				}
				return m.Rows[key].children
			}, func(key Item) {
				v.fileRow(c, key, docked && key == m.Edit, origApp, indentHook, indentClicked, indentDouble, recordHover)
			}).Grow(1).MinHeight(0).FillWidth().Label(label)
		}
		if scope != nil {
			// Retain native row selection and focus with a locally scoped quiet
			// selection fill that leaves language glyphs, status colors, and
			// surrounding window/sibling themes untouched.
			theme.WithAppearance(c, &scope.quietApp, nil).Background(ui.Transparent).Column().Grow(1).MinHeight(0).FillWidth().Children(buildOutline)
		} else {
			buildOutline()
		}

		if o.HoverTrailing == nil || !m.available {
			m.clearHoverTrailing()
		} else {
			v.buildHoverTrailingOverlays(c, host.LayoutBounds(), candKeys, candBounds, candHovered, candFocused, candMod, candChanged, candStatus)
		}
	})
	m.dirRelease = nil
	if !c.WindowActive() || out.PressedOutside() {
		m.dirPress = nil
		if m.drag != nil {
			m.drag.active = false
		}
	}
	out.ObserveInput(func(ev ui.InputEvent) {
		if m.drag != nil {
			m.drag.observe(ev)
		}
		switch ev.Kind {
		case ui.InputKeyDown:
			m.enterSubmitted = ev.Key == ui.KeyEnter && ev.Mods == 0
			if ev.Key == ui.KeyEscape {
				m.dirPress, m.dirRelease = nil, nil
				if m.drag != nil {
					m.drag.active = false
				}
			}
		case ui.InputPointerDown:
			if ev.Button == 0 {
				m.enterSubmitted = false
				m.dirPress, m.dirRelease = nil, nil
			}
		case ui.InputPointerUp:
			if ev.Button == 0 {
				m.enterSubmitted = false
				prev := m.dirPress
				m.dirPress, m.dirRelease = nil, nil
				if !ev.Canceled && ev.Mods == 0 && prev != nil && prev.mods == 0 && !prev.dragged {
					m.dirRelease = prev
				}
			}
		}
	})
	if returnFocus {
		m.Outline.List.Focus(c)
	}
	if m.available {
		v.outlineCommands(c, out, actions)
	}
	if !v.hoverSeen {
		m.clearHover()
	}
	v.restoreCursor(c, docked, out.InView())
	if syncOpen && v.canAct() && !m.expansionChanged() {
		v.syncExpansion(docked)
	}
}

func (v *treeView) rowLabels(c *ui.Context, docked bool) func(int) string {
	m := v.m
	readOnlyLabel, modifiedLabel, linkLabel, changedLabel := fileTreeText(c, "ReadOnly"), fileTreeText(c, "Modified"), fileTreeText(c, "Link"), fileTreeText(c, "ContainsChanges")
	ignoredLabel := fileTreeText(c, "Ignored")
	return func(i int) string {
		if i < 0 || i >= m.Outline.Rows() {
			return ""
		}
		key := m.Outline.Item(i)
		if docked && key == m.Edit {
			return m.Edit.Ref.Path
		}
		n := m.index[key]
		if n == nil {
			return ""
		}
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
}

func (v *treeView) outlineCommands(c *ui.Context, out ui.Element, actions *fileTreeMenu) {
	m, o := v.m, v.o
	refreshRef := v.s.fileRefreshRef()
	out.OnChange(func() {
		key := m.current()
		v.queueInput(func(live *treeView) { live.selectRow(key) })
	}).OnSubmit(func() {
		enter := m.enterSubmitted
		m.enterSubmitted = false
		if m.Outline.List.Focused(c) {
			key := m.current()
			v.queueInput(func(live *treeView) { live.submitRow(key, enter) })
		}
	})
	out.OnShortcut(0, ui.KeyF2, func() {
		if m.Outline.List.Focused(c) && !o.ReadOnly && o.OnAction != nil {
			key := m.current()
			v.queueInput(func(live *treeView) {
				if !live.o.ReadOnly && live.o.OnAction != nil {
					live.s.Edit(key, FileTreeRename)
				}
			})
		}
	})
	out.OnShortcut(ui.Shift, ui.KeyF10, func() {
		if key := m.current(); v.canAct() && m.Outline.List.Focused(c) && m.index[key] != nil {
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
		v.contextMenu(c, out, &actions.open, actions.target)
	}
	out.OnShortcut(0, ui.KeyF5, func() {
		v.queueInput(func(live *treeView) { live.refresh(refreshRef) })
	})
}

func (v *treeView) restoreCursor(c *ui.Context, docked, inView bool) {
	m, s := v.m, v.s
	if m.resumeTop != (Item{}) {
		for i := range m.Outline.Rows() {
			if m.Outline.Item(i) == m.resumeTop {
				m.Outline.List.ScrollTo(i, ui.Start)
				break
			}
		}
		m.resumeTop = Item{}
	}
	if m.restore != (Item{}) {
		for i := range m.Outline.Rows() {
			if m.Outline.Item(i) == m.restore {
				if m.cursor != i {
					m.cursor = i
					c.Invalidate()
				}
				break
			}
		}
		m.restore = Item{}
	}
	if s.Selected != m.selected || m.reveal != (Item{}) {
		m.selectRequested(c, s, docked)
	}
	if m.scrollReveal != (Item{}) {
		target := m.scrollReveal
		m.scrollReveal = Item{}
		start := 0
		if docked {
			start = 1
		}
		for i := start; i < m.Outline.Rows(); i++ {
			if m.Outline.Item(i) == target {
				m.Outline.List.ScrollIntoView(i)
				c.Invalidate()
				break
			}
		}
	}
	if m.available && inView && m.focusEdit && m.editAction == FileTreeRename && m.scrolledDraft != m.editGen {
		for i := range m.Outline.Rows() {
			if m.Outline.Item(i) == m.Edit {
				m.scrolledDraft = m.editGen
				m.Outline.List.ScrollIntoView(i)
				c.Invalidate()
				break
			}
		}
	}
}

func (v *treeView) selectRow(key Item) {
	m, s := v.m, v.s
	if s.prepare(v.o.Compact).index[key] == nil || m.current() != key {
		return
	}
	s.Selected, m.selected = key.ID, key.ID
	if !v.o.Multiple {
		m.Chosen.Clear()
		m.Chosen.Add(key)
	}
	if v.o.OnSelection != nil {
		v.o.OnSelection(s.Selection())
	}
	v.activate(key, false)
}

func (m *fileTreeModel) current() Item {
	if m.cursor >= 0 && m.cursor < m.Outline.Rows() {
		return m.Outline.Item(m.cursor)
	}
	return Item{}
}

func (v *treeView) submitRow(key Item, enter bool) {
	if !v.canAct() {
		return
	}
	m, o, s := v.m, v.o, v.s
	n := s.prepare(o.Compact).index[key]
	if n == nil {
		return
	}
	if n.Directory {
		if !enter || o.FolderClick == FileTreeFolderClickSelectOnly {
			return
		}
		row, ok := m.Rows[key]
		if !ok || row.children == nil || (m.Edit == key && m.editAction == FileTreeRename) {
			return
		}
		if s.Selected != key.ID || m.selected != key.ID || m.Chosen.Len() != 1 || !m.Chosen.Has(key) {
			s.Selected, m.selected = key.ID, key.ID
			m.Chosen.Clear()
			m.Chosen.Add(key)
			if o.OnSelection != nil {
				o.OnSelection(s.Selection())
			}
		}
		v.toggleDirectory(key)
		return
	}
	v.activate(key, true)
}

func (v *treeView) activate(key Item, permanent bool) {
	if !v.canAct() {
		return
	}
	o := v.o
	// A selection callback may have published a different snapshot.
	n := v.s.prepare(o.Compact).index[key]
	if n == nil || n.Directory {
		return
	}
	if o.OnActivate != nil {
		o.OnActivate(key, permanent)
	} else if o.OnOpen != nil {
		o.OnOpen(key.Ref)
	}
}

func (m *fileTreeModel) selectRequested(c *ui.Context, s *State, docked bool) {
	wasSelected := m.cursor >= 0 || m.Chosen.Len() > 0
	m.cursor = -1
	m.Chosen.Clear()
	start := 0
	if docked {
		start = 1
	}
	target, id := m.aliases[m.reveal], s.Selected
	if m.reveal != (Item{}) {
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
	m.selected, m.reveal = s.Selected, Item{}
	if s.Selected == "" && wasSelected {
		c.Invalidate()
	}
}
