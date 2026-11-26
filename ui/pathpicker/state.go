package pathpicker

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
)

// State retains navigation, asynchronous load/create sequence guards, filter
// input, selection, and transient overlay state for one path picker instance.
// Retain one zero-ready State at a stable address on the window model and call
// [State.Close] when permanently retiring it.
type State struct {
	currentDir      string
	inputText       string
	lastInputText   string
	externalValue   string
	hasSyncedValue  bool
	style           pathcore.Style
	showHidden      bool
	status          LoadStatus
	loadedDir       string
	requestedDir    string
	entries         []Entry
	errorMessage    string
	loadSeq         uint64
	activeLoadReq   uint64
	activeRowPath   string
	activeRowManual bool
	lastHoverPath   string
	scrollToActive  bool

	// Inline new-folder draft state.
	creatingOpen    bool
	createDraft     string
	createError     string
	createPending   bool
	createSeq       uint64
	activeCreateReq uint64
	createAutoFocus bool

	// Popover and dialog coordination.
	dialogOpen       bool
	dialogWasOpen    bool
	dialogAutoFocus  bool
	popupOpen        bool
	popupWasOpen     bool
	popupDismissed   bool
	dismissedText    string
	compositionEnter bool
	createCompEnter  bool
	pendingSelSet    bool
	pendingSelStart  int
	pendingSelEnd    int

	// Persistent window-scoped handles and scroll state.
	omnibarHandle ui.Handle
	inputHandle   ui.Handle
	createHandle  ui.Handle
	listScroll    ui.ScrollState
	placesScroll  ui.ScrollState
	crumbScroll   ui.ScrollState
	popupScroll   ui.ScrollState

	// Last build context snapshot for slash-expansion on character typing.
	lastActiveFolderPath string
	lastQuery            string
	lastHadManualActive  bool
}

// NewState returns a State initialized at initialPath. The initial directory
// load is requested automatically on the first build when OnLoadDirectory is
// provided.
func NewState(initialPath string) *State {
	s := &State{}
	s.SetPath(initialPath)
	return s
}

// Close resets transient popups, dialogs, and in-flight request guards when
// permanently retiring the picker state. Bound native handles are retained so
// window-scoped handle pools stay bounded if reused.
func (s *State) Close() {
	if s == nil {
		return
	}
	s.dialogOpen = false
	s.dialogWasOpen = false
	s.popupOpen = false
	s.popupWasOpen = false
	s.popupDismissed = false
	s.creatingOpen = false
	s.createPending = false
	s.createDraft = ""
	s.createError = ""
	s.activeLoadReq = 0
	s.activeCreateReq = 0
	s.pendingSelSet = false
	s.compositionEnter = false
	s.createCompEnter = false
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
	s.inputText = pathcore.WithTrailingSep(norm, style)
	s.lastInputText = s.inputText
	s.activeRowPath = ""
	s.activeRowManual = false
	s.creatingOpen = false
	s.createPending = false
	s.createDraft = ""
	s.createError = ""
	if !pathcore.EqualPath(s.loadedDir, norm, style) {
		s.requestedDir = ""
		s.status = LoadIdle
		s.entries = nil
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

// Refresh re-requests the current directory from load.
func (s *State) Refresh(load func(LoadRequest)) {
	if s == nil || s.currentDir == "" {
		return
	}
	style := pathcore.ResolveStyle(s.style, s.currentDir)
	s.requestDirectory(s.currentDir, style, s.showHidden, true, load)
}

// OpenDialog opens the attached browse dialog (for PathInput or managed dialog
// usage) and focuses the omnibar on mount.
func (s *State) OpenDialog() {
	if s == nil {
		return
	}
	s.dialogOpen = true
	s.dialogAutoFocus = true
	s.popupOpen = false
	s.popupWasOpen = false
}

// CloseDialog closes the attached browse dialog and clears transient creation drafts.
func (s *State) CloseDialog() {
	if s == nil {
		return
	}
	s.dialogOpen = false
	s.dialogWasOpen = false
	s.creatingOpen = false
	s.createDraft = ""
	s.createError = ""
	s.createPending = false
}

// BeginCreateFolder opens the inline folder-creation row inside the active directory.
func (s *State) BeginCreateFolder(initialName string) {
	if s == nil {
		return
	}
	s.creatingOpen = true
	s.createDraft = strings.TrimSpace(initialName)
	s.createError = ""
	s.createPending = false
	s.createAutoFocus = true
}

// CancelCreateFolder closes the inline folder-creation row without committing.
func (s *State) CancelCreateFolder() {
	if s == nil {
		return
	}
	s.creatingOpen = false
	s.createDraft = ""
	s.createError = ""
	s.createPending = false
	s.activeCreateReq = 0
}

// ApplyDirectoryResult delivers a host directory response to State. Responses
// with an older non-zero RequestID than the active request are discarded so
// slow-network packets never overwrite newer navigation.
func (s *State) ApplyDirectoryResult(res DirectoryResult) bool {
	if s == nil {
		return false
	}
	if res.RequestID != 0 {
		if s.activeLoadReq != 0 && res.RequestID < s.activeLoadReq {
			return false
		}
		if s.activeLoadReq != 0 && res.RequestID != s.activeLoadReq {
			return false
		}
		if s.loadSeq != 0 && res.RequestID < s.loadSeq {
			return false
		}
	}

	style := pathcore.ResolveStyle(s.style, res.Path, s.currentDir)
	normPath := pathcore.Normalize(res.Path, style)
	if res.RequestID == 0 && s.requestedDir != "" && normPath != "" && !pathcore.EqualPath(normPath, s.requestedDir, style) {
		return false
	}

	if normPath != "" {
		s.loadedDir = normPath
		if s.currentDir == "" {
			s.currentDir = normPath
			if s.inputText == "" {
				s.inputText = pathcore.WithTrailingSep(normPath, style)
				s.lastInputText = s.inputText
			}
		}
	}
	s.style = style
	if res.RequestID != 0 && res.RequestID == s.activeLoadReq {
		s.activeLoadReq = 0
	}

	status := res.Status
	if status == LoadIdle {
		status = LoadReady
	}
	s.status = status
	s.errorMessage = strings.TrimSpace(res.ErrorMessage)

	if status == LoadReady {
		cloned := make([]Entry, len(res.Entries))
		for i, e := range res.Entries {
			if e.Path == "" && normPath != "" && e.Name != "" {
				e.Path = pathcore.Join(normPath, e.Name, style)
			} else if e.Path != "" {
				e.Path = pathcore.Normalize(e.Path, style)
			}
			cloned[i] = e
		}
		s.entries = cloned
	} else {
		s.entries = nil
		s.activeRowPath = ""
		s.activeRowManual = false
	}
	return true
}

// ApplyCreateResult delivers a host folder creation response to State. Stale
// responses whose RequestID does not match the active creation request are
// ignored. On success, the inline draft closes and the new folder becomes
// immediately visible and highlighted.
func (s *State) ApplyCreateResult(res CreateResult) bool {
	if s == nil {
		return false
	}
	if res.RequestID != 0 {
		if s.activeCreateReq == 0 || res.RequestID != s.activeCreateReq {
			return false
		}
	}
	s.createPending = false
	s.activeCreateReq = 0

	if msg := strings.TrimSpace(res.ErrorMessage); msg != "" {
		s.createError = msg
		return true
	}

	style := pathcore.ResolveStyle(s.style, res.CreatedPath, res.ParentPath, s.currentDir)
	createdPath := pathcore.Normalize(res.CreatedPath, style)
	parentPath := pathcore.Normalize(res.ParentPath, style)
	if parentPath == "" && createdPath != "" {
		parentPath, _ = pathcore.Parent(createdPath, style)
	}
	name := pathcore.BaseName(createdPath, style)
	if res.Entry != nil && res.Entry.Name != "" {
		name = res.Entry.Name
		if createdPath == "" && parentPath != "" {
			createdPath = pathcore.Join(parentPath, name, style)
		}
	}

	s.creatingOpen = false
	s.createDraft = ""
	s.createError = ""

	if createdPath != "" && pathcore.EqualPath(parentPath, s.loadedDir, style) && s.status == LoadReady {
		var entry Entry
		if res.Entry != nil {
			entry = *res.Entry
		} else {
			entry = Entry{Name: name, Path: createdPath, IsDir: true}
		}
		if entry.Name == "" {
			entry.Name = name
		}
		if entry.Path == "" {
			entry.Path = createdPath
		}
		entry.IsDir = true

		replaced := false
		for i := range s.entries {
			if pathcore.EqualPath(s.entries[i].Path, entry.Path, style) {
				s.entries[i] = entry
				replaced = true
				break
			}
		}
		if !replaced {
			s.entries = append(s.entries, entry)
		}
		s.activeRowPath = entry.Path
		s.activeRowManual = true
		s.scrollToActive = true
		// Clear any filter query that pointed at the newly created directory name.
		if s.currentDir != "" {
			s.inputText = pathcore.WithTrailingSep(s.currentDir, style)
			s.lastInputText = s.inputText
			s.setCaretToEnd(s.inputText)
		}
	}
	return true
}

func (s *State) ensureInitialized(o Options) pathcore.Style {
	hints := []string{s.inputText, s.currentDir, o.HomePath}
	for _, p := range o.Shortcuts {
		hints = append(hints, p.Path)
	}
	style := pathcore.ResolveStyle(o.PathStyle.toCore(), hints...)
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
		if s.inputText == "" {
			s.inputText = pathcore.WithTrailingSep(norm, style)
			s.lastInputText = s.inputText
		}
	}

	if s.requestedDir == "" && s.status == LoadIdle && o.OnLoadDirectory != nil && s.currentDir != "" {
		s.requestDirectory(s.currentDir, style, s.showHidden, false, o.OnLoadDirectory)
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
	s.activeRowPath = ""
	s.activeRowManual = false
	s.lastHoverPath = ""
	s.creatingOpen = false
	s.createPending = false
	s.createDraft = ""
	s.createError = ""
	s.activeCreateReq = 0
	s.listScroll = ui.ScrollState{}
	s.popupScroll = ui.ScrollState{}
	if updateInput {
		next := pathcore.WithTrailingSep(norm, style)
		s.inputText = next
		s.lastInputText = next
		s.setCaretToEnd(next)
	}
	if load != nil && (forceReload || !sameDir || !pathcore.EqualPath(s.loadedDir, norm, style) || s.status == LoadIdle) {
		s.requestDirectory(norm, style, s.showHidden, forceReload, load)
	}
}

func (s *State) requestDirectory(dir string, style pathcore.Style, includeHidden, refresh bool, load func(LoadRequest)) {
	norm := pathcore.Normalize(dir, style)
	if norm == "" {
		return
	}
	s.loadSeq++
	reqID := s.loadSeq
	s.activeLoadReq = reqID
	s.requestedDir = norm
	s.status = LoadLoading
	s.errorMessage = ""
	if !pathcore.EqualPath(s.loadedDir, norm, style) {
		s.entries = nil
	}
	if load != nil {
		load(LoadRequest{
			RequestID:     reqID,
			Path:          norm,
			IncludeHidden: includeHidden,
			Refresh:       refresh,
		})
	}
}

func (s *State) submitCreate(parentDir, name string, style pathcore.Style, create func(CreateRequest)) {
	trimmed := strings.TrimSpace(name)
	fullPath := pathcore.Join(parentDir, trimmed, style)
	s.createSeq++
	reqID := s.createSeq
	s.activeCreateReq = reqID
	s.createPending = true
	s.createError = ""
	if create != nil {
		create(CreateRequest{
			RequestID:  reqID,
			ParentPath: parentDir,
			Name:       trimmed,
			FullPath:   fullPath,
		})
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

func (s *State) existingEntryNames() []string {
	if len(s.entries) == 0 {
		return nil
	}
	names := make([]string, len(s.entries))
	for i, e := range s.entries {
		names[i] = e.Name
	}
	return names
}

func (s *State) isFavorite(path string, entryFav bool, o Options, style pathcore.Style) bool {
	if entryFav {
		return true
	}
	for _, fav := range o.Favorites {
		if pathcore.EqualPath(fav.Path, path, style) {
			return true
		}
	}
	return false
}

func (s *State) dismissTransient() {
	s.popupOpen = false
	s.popupWasOpen = false
	s.dialogOpen = false
	s.dialogWasOpen = false
	s.creatingOpen = false
	s.createPending = false
}

func (s *State) filterEntries(query string, o Options, style pathcore.Style) ([]rankedItem, int) {
	if len(s.entries) == 0 {
		return nil, 0
	}
	cands := make([]pathcore.EntryCandidate, len(s.entries))
	for i, e := range s.entries {
		p := e.Path
		if p == "" && s.loadedDir != "" {
			p = pathcore.Join(s.loadedDir, e.Name, style)
		}
		cands[i] = pathcore.EntryCandidate{
			Index:    i,
			Name:     e.Name,
			IsDir:    e.IsDir,
			Hidden:   e.Hidden,
			Favorite: s.isFavorite(p, e.Favorite, o, style),
			Disabled: e.Disabled,
		}
	}
	ranked, hiddenCount := pathcore.FilterAndSort(cands, pathcore.FilterOptions{
		Query:                    query,
		ShowHidden:               s.showHidden,
		FileMode:                 o.Mode == ModeFile,
		ShowFilesInDirectoryMode: o.ShowFilesInDirectoryMode,
		AllowedExtensions:        o.AllowedExtensions,
	})
	items := make([]rankedItem, len(ranked))
	for i, r := range ranked {
		entry := s.entries[r.Index]
		if entry.Path == "" && s.loadedDir != "" {
			entry.Path = pathcore.Join(s.loadedDir, entry.Name, style)
		}
		items[i] = rankedItem{
			entry:      entry,
			spans:      r.Spans,
			selectable: r.Selectable,
			contextRow: r.ContextRow,
			favorite:   s.isFavorite(entry.Path, entry.Favorite, o, style),
		}
	}
	return items, hiddenCount
}

type rankedItem struct {
	entry      Entry
	spans      []pathcore.MatchSpan
	selectable bool
	contextRow bool
	favorite   bool
}

func firstSelectableIndex(items []rankedItem) int {
	for i := range items {
		if items[i].selectable {
			return i
		}
	}
	return -1
}

func findItemByPath(items []rankedItem, target string, style pathcore.Style) int {
	if target == "" {
		return -1
	}
	for i := range items {
		if pathcore.EqualPath(items[i].entry.Path, target, style) {
			return i
		}
	}
	return -1
}

func stepSelectableIndex(items []rankedItem, current int, delta int) int {
	if len(items) == 0 {
		return -1
	}
	selectable := make([]int, 0, len(items))
	for i := range items {
		if items[i].selectable {
			selectable = append(selectable, i)
		}
	}
	if len(selectable) == 0 {
		return -1
	}
	if current < 0 {
		if delta > 0 {
			return selectable[0]
		}
		return selectable[len(selectable)-1]
	}
	pos := slices.Index(selectable, current)
	if pos < 0 {
		if delta > 0 {
			return selectable[0]
		}
		return selectable[len(selectable)-1]
	}
	nextPos := (pos + delta + len(selectable)) % len(selectable)
	return selectable[nextPos]
}
