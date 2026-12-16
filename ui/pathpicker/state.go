package pathpicker

import (
	"sync/atomic"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/ui/helptip"
)

// requestSeq supplies strictly monotonic IDs for directory loads and folder
// creations across all picker states, including dialog drafts. Zero is reserved
// for host-preloaded results.
var requestSeq atomic.Uint64

// State retains navigation, asynchronous load/create sequence guards, filter
// input, selection, and transient overlay state for one path picker instance.
// Retain one zero-ready State at a stable address on the window model and call
// [State.Close] when permanently retiring it.
//
// State is single-threaded UI state: mutate it and call [State.ApplyDirectoryResult]
// or [State.ApplyCreateResult] only on the original UI thread (dispatching
// background I/O replies back through Window.Update).
type State struct {
	currentDir      string
	relativeBaseDir string
	inputText       string
	lastInputText   string
	externalValue   string
	hasSyncedValue  bool
	inlineMode      bool
	style           pathcore.Style
	showHidden      bool

	dir           pathcore.DirectoryTracker
	refreshLoader func(LoadRequest)
	entries       []Entry
	cache         pathcore.FilterCache
	ranked        []rankedItem
	rowKeys       []string
	rowIndex      map[string]int
	rankedVer     uint64

	activeRowPath     string
	activeRowManual   bool
	pendingReturnPath string
	pendingReturnDir  string
	lastHoverPath     string
	scrollToActive    bool

	// Inline new-folder draft state.
	create pathcore.CreateTracker

	// Popover, dialog, and contextual help coordination.
	dialogOpen bool
	dialogGen  uint64

	dialogSeeded bool
	dialogDraft  *State
	popupOpen    bool

	popupDismissed  bool
	dismissedText   string
	helpOpen        bool
	helpLocale      string
	helpTitle       string
	helpSummary     string
	helpSections    []helptip.Section
	pendingSelSet   bool
	pendingSelStart int
	pendingSelEnd   int

	// A mount may overlap its replacement during DynamicOn. The generation
	// identifies which cleanup still owns the pending requests.
	generation uint64
	mounted    bool
	revision   *ui.Signal[uint64]
	done       chan struct{}
	closed     bool
}

func (s *State) version() *ui.Signal[uint64] {
	if s.revision == nil {
		s.revision = ui.NewSignal(uint64(0))
	}
	return s.revision
}

func (s *State) changed() {
	if s != nil && s.revision != nil {
		s.revision.Set(s.revision.Peek() + 1)
	}
}

func (s *State) stopRead() {
	if s.done != nil {
		close(s.done)
		s.done = nil
	}
}

func (s *State) retire() {
	s.dismissTransient()
	if s.dir.ActiveLoadReq != 0 {
		s.invalidateLoad()
		if s.dir.Status == pathcore.LoadLoading {
			s.dir.Reset()
		}
	}
	s.refreshLoader = nil
}

// NewState returns a State initialized at initialPath. The initial directory
// load is requested automatically on mount when OnLoadDirectory is
// provided.
func NewState(initialPath string) *State {
	s := &State{}
	s.SetPath(initialPath)
	return s
}

// Close permanently disposes directory snapshots, transient overlays, active
// load cancellation channels, and request guards. Any outstanding non-zero
// LoadRequest or CreateRequest tokens are invalidated so delayed replies are
// rejected, and a closed State cannot be reused; subsequent mutations and
// mounts are ignored. Safe on a nil receiver and idempotent.
func (s *State) Close() {
	if s == nil || s.closed {
		return
	}
	s.closed = true
	s.retire()
	defer s.changed()
	s.popupDismissed = false
	s.dismissedText = ""
	s.relativeBaseDir = ""
	s.pendingReturnPath, s.pendingReturnDir = "", ""
	s.dir.Reset()
	s.refreshLoader = nil
	s.entries = nil
	s.ranked = nil
	s.rowKeys = nil
	s.rowIndex = nil
	s.rankedVer = 0
	s.cache.Reset()
}

// CurrentPath returns the normalized directory currently displayed by the picker.
func (s *State) CurrentPath() string {
	if s == nil {
		return ""
	}
	s.version().Get()
	return s.currentDir
}

// SelectedPath returns the currently highlighted child entry path, or the
// current directory when no child entry is selected.
func (s *State) SelectedPath() string {
	if s == nil {
		return ""
	}
	s.version().Get()
	if s.activeRowPath != "" {
		return s.activeRowPath
	}
	return s.currentDir
}

// ShowHidden reports whether dotfiles are explicitly toggled visible.
func (s *State) ShowHidden() bool {
	if s == nil {
		return false
	}
	s.version().Get()
	return s.showHidden
}

// SetShowHidden sets the explicit dotfile visibility preference.
func (s *State) SetShowHidden(show bool) {
	if s == nil || s.closed {
		return
	}
	if s.showHidden != show {
		s.showHidden = show
		s.changed()
	}
}

// SetPath updates the picker's current directory and omnibar text without
// invoking host callbacks. A mounted picker requests a load if the
// directory has not yet been loaded. Ignored on a nil or closed State.
func (s *State) SetPath(raw string) {
	if s == nil || s.closed {
		return
	}
	style := pathcore.ResolveStyle(s.style, raw)
	norm := pathcore.Normalize(raw, style)
	if norm == "" {
		return
	}
	defer s.changed()
	s.style = style
	s.currentDir = norm
	s.relativeBaseDir = ""
	s.inputText = pathcore.WithTrailingSep(norm, style)
	s.lastInputText = s.inputText
	s.activeRowPath = ""
	s.activeRowManual = false
	s.pendingReturnPath, s.pendingReturnDir = "", ""
	s.invalidateCreate(true)
	if !pathcore.EqualPath(s.dir.LoadedDir, norm, style) || (s.dir.ActiveLoadReq != 0 && !pathcore.EqualPath(s.dir.RequestedDir, norm, style)) {
		s.stopRead()
		s.dir.Reset()
		s.refreshLoader = nil
		s.setEntries(nil, style)
	}
}

// Navigate moves the picker to dir and triggers load when non-nil. Ignored on
// a nil or closed State.
func (s *State) Navigate(dir string, load func(LoadRequest)) {
	if s == nil || s.closed {
		return
	}
	style := pathcore.ResolveStyle(s.style, dir, s.currentDir)
	norm := pathcore.Normalize(dir, style)
	if norm == "" {
		return
	}
	defer s.changed()
	s.navigateTo(norm, style, true, false, load)
}

func (s *State) ensureInitialized(o Options, homePath string, shortcuts []Place, isInlineInput bool) pathcore.Style {
	s.inlineMode = isInlineInput
	requested := o.PathStyle.toCore()
	style := pathcore.ResolveStyle(requested, s.inputText, s.currentDir, homePath)
	if requested == pathcore.StyleAuto && style == pathcore.StylePOSIX {
		for _, p := range shortcuts {
			if pathcore.DetectStyle(p.Path) == pathcore.StyleWindows {
				style = pathcore.StyleWindows
				break
			}
		}
	}
	s.style = style

	if s.currentDir == "" {
		initial := homePath
		if initial == "" && len(shortcuts) > 0 {
			initial = shortcuts[0].Path
		}
		if initial == "" {
			if style == pathcore.StyleWindows {
				initial = `C:\`
			} else {
				initial = "/"
			}
		}
		norm := pathcore.Normalize(initial, style)
		s.currentDir = norm
		if !isInlineInput && s.inputText == "" {
			s.inputText = pathcore.WithTrailingSep(norm, style)
			s.lastInputText = s.inputText
		}
	}
	return style
}

func (s *State) navigateTo(dir string, style pathcore.Style, updateInput bool, forceReload bool, load func(LoadRequest)) {
	norm := pathcore.Normalize(dir, style)
	if norm == "" {
		return
	}
	sameDir := pathcore.EqualPath(s.currentDir, norm, style)
	if !sameDir && s.dir.ActiveLoadReq != 0 && !pathcore.EqualPath(s.dir.RequestedDir, norm, style) {
		s.invalidateLoad()
		if s.dir.Status == pathcore.LoadLoading {
			s.dir.Reset()
		}
	}
	s.style = style
	s.currentDir = norm
	s.relativeBaseDir = ""
	s.activeRowPath = ""
	s.activeRowManual = false
	s.pendingReturnPath, s.pendingReturnDir = "", ""
	s.lastHoverPath = ""
	s.invalidateCreate(true)
	if updateInput {
		next := pathcore.WithTrailingSep(norm, style)
		s.inputText = next
		s.lastInputText = next
		s.setCaretToEnd(next)
	}
	needHidden := s.showHidden
	loadedCovers := s.dir.LoadedCovers(norm, style, needHidden)
	if load != nil && (forceReload || !sameDir || !loadedCovers) {
		s.requestDirectory(norm, style, needHidden, forceReload, load)
	}
}

func (s *State) navigateUp(parentDir, fromDir string, style pathcore.Style, updateInput bool, load func(LoadRequest)) {
	s.navigateTo(parentDir, style, updateInput, false, load)
	if fromDir != "" {
		s.pendingReturnPath = pathcore.Normalize(fromDir, style)
		s.pendingReturnDir = s.currentDir
	}
}

func (s *State) setCaretToEnd(text string) {
	n := utf8.RuneCountInString(text)
	s.pendingSelSet = true
	s.pendingSelStart = n
	s.pendingSelEnd = n
}

func (s *State) applyPendingSelection(ed *ui.TextInputElement) {
	if s.pendingSelSet {
		ed.SetTextSelection(s.pendingSelStart, s.pendingSelEnd)
		s.pendingSelSet = false
	}
}

func (s *State) dismissTransient() {
	if s.dialogOpen || s.dialogDraft != nil {
		s.dialogGen++
	}
	s.pendingSelSet = false
	s.popupOpen = false

	s.dialogOpen = false

	s.dialogSeeded = false
	s.helpOpen = false
	s.invalidateCreate(true)
	if s.dialogDraft != nil {
		s.dialogDraft.retire()
		s.dialogDraft = nil
	}
}
