package pathpicker

import (
	"sync/atomic"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/ui/helptip"
)

// requestSeq supplies IDs for directory loads and folder creations across all
// picker states, including dialog drafts. Zero is reserved for host results.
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

	status                 LoadStatus
	loadedDir              string
	loadedIncludeHidden    bool
	requestedDir           string
	requestedIncludeHidden bool
	retainedListing        bool
	refreshLoader          func(LoadRequest)
	entrySnapshot
	siblingLookup    siblingLookup
	createValidation nameValidation
	errorMessage     string
	activeLoadReq    uint64

	// Cached favorite lookup and ranked entry projection for the current directory snapshot.
	favPaths          []string
	favStyle          pathcore.Style
	favSet            map[string]struct{}
	favVersion        uint64
	hasFilterCache    bool
	cachedFilterKey   filterCacheKey
	cachedExtensions  []string
	cachedItems       []rankedItem
	cachedHiddenCount int
	cachedIndexByPath map[string]int

	activeRowPath       string
	activeRowManual     bool
	pendingReturnPath   string
	pendingReturnDir    string
	pendingTab          directoryShortcut
	lastHoverPath       string
	scrollToActive      bool
	viewportHeight      float32
	popupViewportHeight float32

	// Inline new-folder draft state.
	creatingOpen    bool
	createDraft     string
	createError     string
	createPending   bool
	activeCreateReq uint64
	createParentDir string
	createTargetDir string
	createAutoFocus bool

	// Popover, dialog, and contextual help coordination.
	dialogOpen       bool
	dialogWasOpen    bool
	dialogAutoFocus  bool
	dialogSeeded     bool
	dialogDraft      *State
	popupOpen        bool
	popupWasOpen     bool
	popupDismissed   bool
	dismissedText    string
	helpOpen         bool
	keyboardHelpOpen bool
	helpLocale       string
	helpTitle        string
	helpSummary      string
	helpSections     []helptip.Section
	compositionEnter enterBatch
	createCompEnter  enterBatch
	pendingSelSet    bool
	pendingSelStart  int
	pendingSelEnd    int

	// Persistent window-scoped handles and scroll state.
	omnibarHandle ui.Handle
	dialogOwner   ui.Handle
	inputHandle   ui.Handle
	createHandle  ui.Handle
	listScroll    ui.ScrollState
	placesScroll  ui.ScrollState
	crumbScroll   ui.ScrollState
	popupScroll   ui.ScrollState
}

// NewState returns a State initialized at initialPath. The initial directory
// load is requested automatically on the first build when OnLoadDirectory is
// provided.
func NewState(initialPath string) *State {
	s := &State{}
	s.SetPath(initialPath)
	return s
}

// Close releases directory snapshots, transient overlays and request guards when
// permanently retiring the picker state. Any outstanding non-zero LoadRequest or
// CreateRequest tokens are invalidated so delayed replies cannot mutate a
// closed state. Bound native handles are retained so window-scoped handle pools
// stay bounded if reused.
func (s *State) Close() {
	if s == nil {
		return
	}
	s.dismissTransient()
	s.popupDismissed = false
	s.dismissedText = ""
	s.relativeBaseDir = ""
	s.pendingReturnPath, s.pendingReturnDir = "", ""
	s.invalidateLoad()
	s.loadedDir = ""
	s.loadedIncludeHidden = false
	s.status = LoadIdle
	s.useEntries(entrySnapshot{})
	s.favPaths, s.favSet = nil, nil
}

// CurrentPath returns the normalized directory currently displayed by the picker.
func (s *State) CurrentPath() string {
	if s == nil {
		return ""
	}
	return s.currentDir
}

// SelectedPath returns the currently highlighted child entry path, or the
// current directory when no child entry is selected.
func (s *State) SelectedPath() string {
	if s == nil {
		return ""
	}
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
	return s.showHidden
}

// SetShowHidden sets the explicit dotfile visibility preference.
func (s *State) SetShowHidden(show bool) {
	if s == nil {
		return
	}
	s.showHidden = show
}

// SetPath updates the picker's current directory and omnibar text without
// invoking host callbacks. The next build triggers OnLoadDirectory if the
// directory has not yet been loaded.
func (s *State) SetPath(raw string) {
	if s == nil {
		return
	}
	style := pathcore.ResolveStyle(s.style, raw)
	norm := pathcore.Normalize(raw, style)
	if norm == "" {
		return
	}
	s.style = style
	s.currentDir = norm
	s.relativeBaseDir = ""
	s.inputText = pathcore.WithTrailingSep(norm, style)
	s.lastInputText = s.inputText
	s.activeRowPath = ""
	s.activeRowManual = false
	s.pendingReturnPath, s.pendingReturnDir = "", ""
	s.invalidateCreate(true)
	if !pathcore.EqualPath(s.loadedDir, norm, style) {
		s.loadedDir = ""
		s.invalidateLoad()
		s.loadedIncludeHidden = false
		s.status = LoadIdle
		s.setEntries(nil, style)
		s.errorMessage = ""
	}
}

// Navigate moves the picker to dir and triggers load when non-nil.
func (s *State) Navigate(dir string, load func(LoadRequest)) {
	if s == nil {
		return
	}
	style := pathcore.ResolveStyle(s.style, dir, s.currentDir)
	norm := pathcore.Normalize(dir, style)
	if norm == "" {
		return
	}
	s.navigateTo(norm, style, true, false, load)
}

func (s *State) ensureInitialized(o Options, isInlineInput bool) pathcore.Style {
	s.inlineMode = isInlineInput
	requested := o.PathStyle.toCore()
	style := pathcore.ResolveStyle(requested, s.inputText, s.currentDir, o.HomePath)
	if requested == pathcore.StyleAuto && style == pathcore.StylePOSIX {
		for _, p := range o.Shortcuts {
			if pathcore.DetectStyle(p.Path) == pathcore.StyleWindows {
				style = pathcore.StyleWindows
				break
			}
		}
	}
	s.style = style

	if s.currentDir == "" {
		initial := o.HomePath
		if initial == "" && len(o.Shortcuts) > 0 {
			initial = o.Shortcuts[0].Path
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
	s.style = style
	s.currentDir = norm
	s.relativeBaseDir = ""
	s.activeRowPath = ""
	s.activeRowManual = false
	s.pendingReturnPath, s.pendingReturnDir = "", ""
	s.lastHoverPath = ""
	s.invalidateCreate(true)
	s.listScroll = ui.ScrollState{Handle: s.listScroll.Handle}
	s.popupScroll = ui.ScrollState{Handle: s.popupScroll.Handle}
	if updateInput {
		next := pathcore.WithTrailingSep(norm, style)
		s.inputText = next
		s.lastInputText = next
		s.setCaretToEnd(next)
	}
	needHidden := s.showHidden
	loadedCovers := pathcore.EqualPath(s.loadedDir, norm, style) && s.status != LoadIdle &&
		(s.status != LoadReady || !needHidden || s.loadedIncludeHidden)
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

func (s *State) applyPendingSelection(ed ui.Element) {
	if s.pendingSelSet {
		ed.SetTextSelection(s.pendingSelStart, s.pendingSelEnd)
		s.pendingSelSet = false
	}
}

func (s *State) dismissTransient() {
	s.pendingSelSet = false
	s.pendingTab = directoryShortcut{}
	s.compositionEnter = noEnter
	s.popupOpen = false
	s.popupWasOpen = false
	s.dialogOpen = false
	s.dialogWasOpen = false
	s.dialogSeeded = false
	s.helpOpen = false
	s.keyboardHelpOpen = false
	s.invalidateCreate(true)
	if s.dialogDraft != nil {
		s.dialogDraft.Close()
	}
}
