package filetree

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	inputpkg "github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options styles one retained Outline. Read/OnOpen retain the original
// API. OnActivate distinguishes preview (false) from Enter/double-click (true).
// Without OnAction, structural commands are unavailable, including drag/move.
type Options struct {
	Read   func(FileTreeRead)
	OnOpen func(FileRef)
	// OnOpenInTab optionally adds an "Open in tab" entry at the top of file
	// context menus (omitted for directories) and reports the chosen item.
	OnOpenInTab func(Item)
	OnActivate  func(Item, bool)
	OnAction    func(FileTreeActionRequest)
	OnSelection func([]Item)
	CanMove     func([]Item, Item) bool
	Label       string
	// RootPath optionally supplies the literal workspace root path used by the
	// Copy submenu when formatting absolute and relative paths. Empty falls
	// back to each item's literal path.
	RootPath string
	Height   float32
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
	HideHeader   bool
	Disabled     bool
	ReduceMotion bool
	Multiple     bool
	Compact      bool
	Search       bool
	ReadOnly     bool
	// AllowExternalDrag permits dragging rows out of the tree to external drop
	// targets (such as Composer) even when ReadOnly is true or OnAction is nil.
	// Intra-tree moves still require OnAction != nil and !ReadOnly.
	AllowExternalDrag bool
	// Active is the document shown by the host, independently of selection.
	Active     Item
	AutoReveal bool
	// RevealSeq expands loaded collapsed ancestors and scrolls Active into view
	// once whenever RevealSeq advances, preserving Query and triggering zero
	// remote reads. Requests for filtered-out or absent items are skipped.
	RevealSeq uint64
	// RevealHighlight optionally plays a one-shot soft reveal sweep across the
	// Active row when RevealSeq advances (zero value is false). Suppressed when
	// reduced motion, disabled state, or a hidden window applies.
	RevealHighlight bool
	OnRefresh       func(FileRef)
	Refreshing      bool
	Density         FileTreeDensity
	Sort            FileTreeSort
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
	Trailing      func(Item)
	TrailingWidth float32
	// HoverTrailing optionally builds row-level quick actions revealed on row
	// hover or while the current row has outline keyboard focus (or focus inside
	// the action overlay). Return true when content was rendered so modified and
	// status accessories fade in place while keeping link, loading, retry, and
	// read-only indicators visible; return false (for example on directories) to
	// leave all accessories intact. Excluded for docked rename rows, disabled
	// trees, inline rename on the row, and active drag gestures.
	HoverTrailing func(item Item) bool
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
	reduced     bool
}

func fileTreeText(c *ui.Context, key string) string {
	return i18n.Text(c, "fileTree"+key, nil)
}

// FileTree composes a virtualized native Outline and original-object actions.
// Retain State and use Replace/Apply/Invalidate when host snapshots change.
func FileTree(c *ui.Context, s *State, o Options) ui.Element {
	if s == nil {
		panic("filetree: FileTree requires a non-nil *State")
	}
	m, revealedItem, didReveal := s.prepareView(o)
	tok := theme.TokensOf(c)
	root := ui.Column(c).FillWidth().MinWidth(0).MinHeight(0).Clip().Gap(0).Disabled(o.Disabled)
	if !o.Frameless {
		root.Border(1, tok.Border.Base).Radius(tok.Radius.Card)
	}
	reduced := motion.Reduced(c, o.ReduceMotion)
	if !o.RevealHighlight || reduced || root.IsDisabled() || c.WindowHidden() || o.RevealSeq == 0 {
		m.clearRevealSweep()
	} else if didReveal {
		if revealedItem != (Item{}) {
			m.revealSweepKey = revealedItem
			m.revealSweepActive = o.Active
			m.revealSweep.Trigger(revealedItem.ID, c.Now())
		} else {
			m.clearRevealSweep()
		}
	} else if m.revealSweepKey != (Item{}) && (o.Active != m.revealSweepActive || m.aliases[m.revealSweepKey] == (Item{})) {
		m.clearRevealSweep()
	}
	v := treeView{
		s:           s,
		m:           m,
		o:           o,
		tok:         tok,
		iconPalette: icons.NewFileTypePalette(tok, tok.Text.Muted),
		editor:      handlepool.Local(c, root, "editor"),
		reduced:     reduced,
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
			v.header(c.Key(m.partKey("toolbar")), label, actions)
		}
		if o.Search {
			ui.Column(c.Key(m.partKey("search"))).Disabled(!m.available).FillWidth().Padding(0, 10, 8).Children(func() {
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

func (s *State) prepareView(o Options) (*fileTreeModel, Item, bool) {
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
	var revealedItem Item
	didReveal := false
	if o.RevealSeq != 0 && o.RevealSeq != m.lastRevealSeq {
		m.lastRevealSeq = o.RevealSeq
		didReveal = true
		if target := o.Active; target != (Item{}) && m.revealable(target) {
			if m.query == "" {
				expandedAny := false
				for p := m.parent(target); p != (Item{}); p = m.parent(p) {
					if pn := m.index[p]; pn != nil && !pn.Expanded {
						pn.Expanded = true
						expandedAny = true
					}
				}
				if expandedAny {
					m.projectionDirty = true
					m = s.prepare(o.Compact)
				}
			}
			if alias, visible := m.aliases[target]; visible {
				for p := m.Rows[alias].parent; p != (Item{}); p = m.Rows[p].parent {
					m.Outline.Open.Add(p)
				}
				m.scrollReveal = alias
				revealedItem = alias
			}
		}
	}
	m.activeDir = m.directory(o.Active)
	return m, revealedItem, didReveal
}

func (v *treeView) canAct() bool {
	return v.m.available && v.s.view == v.m && v.s.Ref == v.m.ref
}
