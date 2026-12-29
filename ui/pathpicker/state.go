package pathpicker

import (
	"strings"
	"sync/atomic"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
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
	initialPath     string
	preloadPath     string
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
	listing       *listing
	rankedVer     uint64

	activeRowPath     string
	activeRowKey      string
	activeListing     *listing
	activeRowManual   bool
	pendingReturnPath string
	pendingReturnDir  string
	lastHoverPath     string
	scrollToActive    bool

	// Inline new-folder draft state.
	createGen         uint64
	createdHiddenPath string
	createInputText   string
	create            pathcore.CreateTracker
	createProblem     pathcore.NameProblem

	// Popover, dialog, and contextual help coordination.
	dialogOpen bool
	dialogGen  uint64

	dialogSeeded bool
	dialogDraft  *State
	popupOpen    bool

	popupDismissed  bool
	dismissedText   string
	helpOpen        bool
	pendingSelSet   bool
	pendingSelStart int
	pendingSelEnd   int

	// A mount may overlap its replacement during DynamicOn. The generation
	// identifies which cleanup still owns the pending requests.
	generation uint64
	mounted    *binding
	revision   *ui.Signal[uint64]
	derived    *ui.Signal[uint64]
	done       chan struct{}
	closed     bool
}

func (s *State) version() *ui.Signal[uint64] {
	if s.revision == nil {
		s.revision = ui.NewSignal(uint64(0))
	}
	return s.revision
}

// Computed directory and selection changes notify observers without
// scheduling another pass through the session that computed them.
func (s *State) observePath() {
	s.version().Get()
	if s.derived == nil {
		s.derived = ui.NewSignal(uint64(0))
	}
	s.derived.Get()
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
	s.lastHoverPath = ""
	if s.dir.ActiveLoadReq != 0 {
		s.invalidateLoad()
		if s.dir.Status == pathcore.LoadLoading {
			s.dir.Reset()
			s.setEntries(nil, s.style)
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
	s.mounted = nil
	s.retire()
	defer s.changed()
	s.popupDismissed = false
	s.dismissedText = ""
	s.relativeBaseDir = ""
	s.activeRowPath, s.activeRowKey = "", ""
	s.activeListing = nil
	s.createInputText = ""
	s.pendingReturnPath, s.pendingReturnDir = "", ""
	s.dir.Reset()
	s.initialPath = ""
	s.preloadPath = ""
	s.entries = nil
	s.listing = nil
	s.rankedVer = 0
	s.cache.Reset()
}

// CurrentPath returns the normalized directory currently displayed by the picker.
func (s *State) CurrentPath() string {
	if s == nil {
		return ""
	}
	s.observePath()
	return s.currentDir
}

// SelectedPath returns the currently highlighted child entry path, or the
// current directory when no child entry is selected.
func (s *State) SelectedPath() string {
	if s == nil {
		return ""
	}
	s.observePath()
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
// publishing an edit. In a mounted [PathInput], the bound signal owns the
// text and this method sets only the base for relative or empty input.
// Absolute bindings keep their current directory and listing.
// A mounted picker requests missing listings. Ignored on a nil or closed State.
func (s *State) SetPath(raw string) {
	s.Navigate(raw, nil)
}

// A pending request can cover the destination even before the first
// listing exists. Drop only reads and snapshots from another directory.
func (s *State) discardOtherDirectory(dir string, style pathcore.Style) {
	current := s.dir.LoadedDir
	if s.dir.ActiveLoadReq != 0 {
		current = s.dir.RequestedDir
	}
	if current != "" && !pathcore.EqualPath(current, dir, style) {
		s.stopRead()
		s.dir.Reset()
		s.refreshLoader = nil
		s.setEntries(nil, style)
	}
}

// Explicit syntax wins. Only an unrooted path without Windows markers
// inherits the style of its base directory.
func navigationStyle(requested, base pathcore.Style, raw string) pathcore.Style {
	if requested != pathcore.StyleAuto {
		return requested
	}
	detected := pathcore.DetectStyle(raw)
	if detected == pathcore.StyleWindows || strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "~") || base == pathcore.StyleAuto {
		return detected
	}
	return base
}

// Navigate moves the picker to dir and triggers load when non-nil.
// Like [State.SetPath], it has no effect when a mounted [PathInput]
// is bound to an absolute path or the state is nil or closed.
func (s *State) Navigate(dir string, load func(LoadRequest)) {
	if s == nil || s.closed {
		return
	}
	requested := pathcore.StyleAuto
	if s.mounted != nil {
		requested = s.mounted.opts.PathStyle.toCore()
	}
	style := navigationStyle(requested, s.style, dir)
	norm := pathcore.Normalize(dir, style)
	if norm == "" {
		return
	}
	defer s.changed()
	if s.mounted == nil {
		s.initialPath = dir
	}
	s.navigateTo(norm, style, load, true)
}

func (s *State) ensureInitialized(o Options, homePath string, shortcuts []Place, isInlineInput bool) pathcore.Style {
	s.inlineMode = isInlineInput
	requested := o.PathStyle.toCore()
	initial := s.initialPath
	if s.currentDir == "" {
		initial = homePath
		if initial == "" && len(shortcuts) > 0 {
			initial = shortcuts[0].Path
		}
	}

	style := s.style
	if initial != "" || s.currentDir == "" {
		style = pathcore.ResolveStyle(requested, homePath)
		if requested == pathcore.StyleAuto && style == pathcore.StylePOSIX {
			for _, p := range shortcuts {
				if pathcore.DetectStyle(p.Path) == pathcore.StyleWindows {
					style = pathcore.StyleWindows
					break
				}
			}
		}
		style = navigationStyle(requested, style, initial)
		if initial == "" {
			initial = "/"
			if style == pathcore.StyleWindows {
				initial = `C:\`
			}
		}
		s.currentDir = pathcore.Normalize(initial, style)
		if !isInlineInput && (s.initialPath != "" || s.inputText == "") {
			s.inputText = pathcore.WithTrailingSep(s.currentDir, style)
			s.lastInputText = s.inputText
		}
	}
	s.initialPath = ""
	s.style = navigationStyle(requested, style, s.inputText)
	s.finishPreload(s.style)
	return s.style
}

func (s *State) navigateTo(norm string, style pathcore.Style, load func(LoadRequest), programmatic bool) {
	bound := programmatic && s.mounted != nil && s.mounted.value != nil
	var value string
	if bound {
		// The host can replace the binding and navigate in one event, before the watcher runs.
		value = s.mounted.value.Peek()
		if pathcore.IsAbsolute(value, s.mounted.opts.PathStyle.toCore()) {
			return
		}
	}
	s.discardOtherDirectory(norm, style)
	s.style = style
	s.currentDir = norm
	s.relativeBaseDir = ""
	s.forgetJump()
	s.resetSelection()
	s.invalidateCreate(true)
	if bound {
		s.inputText, s.lastInputText = value, value
		s.pendingSelSet = false
	} else {
		next := pathcore.WithTrailingSep(norm, style)
		s.inputText = next
		s.lastInputText = next
		if !programmatic {
			s.relativeBaseDir = relativeBaseFor(next, style)
		}
		s.setCaretToEnd(next)
	}
	needHidden := s.showHidden
	if load != nil && s.dir.NeedsLoad(norm, style, needHidden) {
		s.requestDirectory(norm, style, needHidden, false, load)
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
