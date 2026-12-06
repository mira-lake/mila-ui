package filetree

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	inputpkg "github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options styles one retained Outline. Read/Open retain the original
// API. Activate distinguishes preview (false) from Enter/double-click (true).
// Without Action, structural commands are unavailable, including drag/move.
type Options struct {
	Read        func(FileTreeRead)
	Open        func(FileRef)
	Activate    func(Item, bool)
	Action      func(FileTreeActionRequest)
	OnSelection func([]Item)
	CanMove     func([]Item, Item) bool
	Label       string
	Height      float32
	// FitContent lets the native outline size the tree up to Height (default 340).
	// Taller content keeps its native scrolling and viewport rendering.
	FitContent bool
	// Frameless omits the outer border and corner radius while preserving Clip
	// for seamless embedding inside host panels and drawers.
	Frameless bool
	// FillHeight replaces fixed Height sizing with a flexible fill layout when
	// true and FitContent is false, so the virtualized native outline fills its
	// parent container edge-to-edge.
	FillHeight bool
	// HideHeader omits the built-in toolbar when a host supplies the heading.
	// Row context menus, keyboard commands and Search remain available.
	HideHeader bool
	Multiple   bool
	Compact    bool
	Search     bool
	ReadOnly   bool
	// AllowExternalDrag permits dragging rows out of the tree to external drop
	// targets (such as Composer) even when ReadOnly is true or Action is nil.
	// Intra-tree moves still require Action != nil and !ReadOnly.
	AllowExternalDrag bool
	// Active is the document shown by the host, independently of selection.
	Active     Item
	AutoReveal bool
	Refresh    func(FileRef)
	Refreshing bool
	Density    FileTreeDensity
	Sort       FileTreeSort
	// FolderClick controls how plain primary clicks on directory rows behave.
	// The zero value (FileTreeFolderClickToggle) toggles directory expansion on
	// row click; FileTreeFolderClickSelectOnly restricts disclosure to the arrow
	// and keyboard arrows.
	FolderClick FileTreeFolderClick
	HideGuides  bool
	// IconTint scales the semantic color concentration of file and folder icons
	// from 0% neutral monochrome to 100% vivid semantic tint. The zero value
	// inherits the appearance tint (40% by default). Ignored nodes stay neutral.
	IconTint     theme.Tint
	HideIgnored  bool
	HideDotFiles bool
	// Trailing builds caller-owned metadata or independent controls for the
	// original item, synchronously during row construction. It must not retain
	// Context or elements. TrailingWidth reserves its slot on every row; zero
	// uses 76 DIP. Built-in status accessories remain before this slot.
	Trailing      func(*ui.Context, Item)
	TrailingWidth float32
}

type treeView struct {
	s           *State
	m           *fileTreeModel
	o           Options
	tok         theme.Tokens
	iconPalette icons.FileTypePalette
	editor      *ui.Handle
	builtDraft  uint64
	hoverSeen   bool
}

type treePartKey struct {
	model *fileTreeModel
	part  string
}

func fileTreeText(c *ui.Context, key string) string {
	return i18n.Text(c, "fileTree"+key, nil)
}

// FileTree composes a virtualized native Outline and original-object actions.
// Retain State and use Replace/Apply/Invalidate when host snapshots change.
func FileTree(c *ui.Context, s *State, o Options) ui.Element {
	m := s.prepareView(o)
	tok := theme.TokensOf(c)
	root := ui.Column(c).FillWidth().MinWidth(0).MinHeight(0).Clip().Gap(0)
	if !o.Frameless {
		root.Border(1, tok.Border.Base).Radius(tok.Radius.Card)
	}
	v := treeView{
		s:           s,
		m:           m,
		o:           o,
		tok:         tok,
		iconPalette: icons.NewFileTypePalette(tok, tok.Text.Muted),
		editor:      handlepool.Local(c, root, "editor"),
	}
	v.bind(c, root)
	actions := ui.Local(root, "actions", func() fileTreeMenu { return fileTreeMenu{} })
	if !m.available || actions.model != m || actions.embedded != o.HideHeader || actions.open && m.index[actions.target] == nil {
		*actions = fileTreeMenu{model: m, embedded: o.HideHeader}
	}
	height := positiveSize(o.Height, 340)
	if o.FitContent {
		root.MaxHeight(height)
	} else if o.FillHeight {
		root.FillHeight().Grow(1).MinHeight(0)
	} else {
		root.Height(height)
	}
	label := o.Label
	if label == "" {
		label = fileTreeText(c, "Label")
	}
	returnFocus := m.available && m.Edit == (Item{}) && v.editor.FocusWithin(c)
	if m.available && m.Edit != (Item{}) && m.pending == nil {
		root.OnShortcut(0, ui.KeyEscape, v.cancelDraft(m.Edit, m.editGen))
	}
	root.Children(func() {
		if !o.HideHeader {
			v.header(c.Key(treePartKey{m, "toolbar"}), label, actions)
		}
		if o.Search {
			ui.Column(c.Key(treePartKey{m, "search"})).Disabled(!m.available).FillWidth().Padding(0, 10, 8).Children(func() {
				inputpkg.StyleInput(c, ui.SearchField(c, &s.Query)).Label(fileTreeText(c, "Search")).Placeholder(fileTreeText(c, "Search")).FillWidth()
			})
		}
		if m.available && m.Edit != (Item{}) && m.editAction != FileTreeRename {
			ui.Column(c).FillWidth().Padding(4, 10, 8).Gap(4).Children(func() {
				ui.Text(c, m.Edit.Ref.Path).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine().Ellipsis("…")
				if m.index[m.Edit] == nil {
					ui.Text(c, fileTreeText(c, "Missing")).FontSize(tok.Typography.Caption).TextColor(tok.Status.Danger.Text)
				}
				v.nameEditor(c)
			})
		}
		v.outline(c, label, actions, returnFocus)
		if len(m.Roots) == 0 {
			ui.Text(c, fileTreeText(c, "Empty")).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Padding(10, 12)
		}
		if m.errorText != "" || m.pending != nil {
			message := m.errorText
			color := tok.Status.Danger.Text
			if m.pending != nil {
				message, color = fileTreeText(c, "Pending"), tok.Text.Muted
			}
			ui.Text(c, message).FontSize(tok.Typography.Caption).TextColor(color).Padding(6, 12).FillWidth()
		}
	})
	v.deliverInput(c)
	return root
}

func positiveSize(value, fallback float32) float32 {
	if !(value > 0) || math.IsInf(float64(value), 1) {
		return fallback
	}
	return value
}

func (s *State) prepareView(o Options) *fileTreeModel {
	m := s.model()
	if m.sort != o.Sort || m.hideIgnored != o.HideIgnored || m.hideDotFiles != o.HideDotFiles {
		m.sort, m.hideIgnored, m.hideDotFiles = o.Sort, o.HideIgnored, o.HideDotFiles
		m.projectionDirty = true
	}
	m = s.prepare(o.Compact)
	if o.AutoReveal && (!m.autoReveal || o.Active != m.lastActive) {
		m.followPending = o.Active
	}
	if !o.AutoReveal {
		m.followPending = Item{}
	}
	m.autoReveal, m.lastActive = o.AutoReveal, o.Active
	if target := m.followPending; target != (Item{}) && m.revealable(target) {
		if _, visible := m.aliases[target]; m.query != "" && visible {
			s.Selected, m.reveal = target.ID, target
		} else {
			s.Reveal(target)
			m = s.prepare(o.Compact)
		}
		m.followPending = Item{}
	}
	m.activeDir = m.directory(o.Active)
	return m
}

func (v *treeView) canAct() bool {
	return v.m.available && v.s.view == v.m && v.s.Ref == v.m.ref
}
