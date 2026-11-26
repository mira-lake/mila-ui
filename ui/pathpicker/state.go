package pathpicker

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/helptip"
)

type entryIndexMeta struct {
	lowerName string
	pathKey   string
}

type filterCacheKey struct {
	entriesVersion           uint64
	style                    pathcore.Style
	query                    string
	showHidden               bool
	fileMode                 bool
	showFilesInDirectoryMode bool
	allowedExtSig            string
	favVersion               uint64
}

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
	entries                []Entry
	entryMeta              []entryIndexMeta
	entriesVersion         uint64
	errorMessage           string
	loadSeq                uint64
	activeLoadReq          uint64

	// Cached favorite lookup and ranked entry projection keyed by snapshot version.
	favPaths          []string
	favStyle          pathcore.Style
	favSet            map[string]struct{}
	favVersion        uint64
	hasFilterCache    bool
	cachedFilterKey   filterCacheKey
	cachedItems       []rankedItem
	cachedHiddenCount int
	cachedIndexByPath map[string]int

	activeRowPath       string
	activeRowManual     bool
	lastHoverPath       string
	scrollToActive      bool
	viewportHeight      float32
	popupViewportHeight float32

	// Inline new-folder draft state.
	creatingOpen    bool
	createDraft     string
	createError     string
	createPending   bool
	createSeq       uint64
	activeCreateReq uint64
	createParentDir string
	createAutoFocus bool

	// Popover, dialog, and contextual help coordination.
	dialogOpen         bool
	dialogWasOpen      bool
	dialogAutoFocus    bool
	dialogSeeded       bool
	dialogDraft        *State
	parent             *State
	popupOpen          bool
	popupWasOpen       bool
	popupDismissed     bool
	dismissedText      string
	helpOpen         bool
	keyboardHelpOpen bool
	helpLocale       string
	helpTitle        string
	helpSummary      string
	helpSections     []helptip.Section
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

func (s *State) nextLoadSeq() uint64 {
	if s.parent != nil {
		return s.parent.nextLoadSeq()
	}
	s.loadSeq++
	return s.loadSeq
}

func (s *State) nextCreateSeq() uint64 {
	if s.parent != nil {
		return s.parent.nextCreateSeq()
	}
	s.createSeq++
	return s.createSeq
}

func (s *State) invalidateLoad() {
	_ = s.nextLoadSeq()
	s.activeLoadReq = 0
	s.requestedDir = ""
	s.requestedIncludeHidden = false
}

func (s *State) invalidateCreate(closeRow bool) {
	_ = s.nextCreateSeq()
	s.activeCreateReq = 0
	s.createParentDir = ""
	s.createPending = false
	if closeRow {
		s.creatingOpen = false
		s.createDraft = ""
		s.createError = ""
		s.createCompEnter = false
	}
}

func (s *State) setEntries(entries []Entry, style pathcore.Style) {
	s.entries = entries
	s.entriesVersion++
	s.hasFilterCache = false
	s.cachedItems = nil
	s.cachedHiddenCount = 0
	s.cachedIndexByPath = nil
	if len(entries) == 0 {
		s.entryMeta = nil
		return
	}
	meta := make([]entryIndexMeta, len(entries))
	for i, e := range entries {
		meta[i] = entryIndexMeta{
			lowerName: strings.ToLower(e.Name),
			pathKey:   canonicalPathKey(e.Path, style),
		}
	}
	s.entryMeta = meta
}

func canonicalPathKey(path string, style pathcore.Style) string {
	norm := pathcore.Normalize(path, style)
	if style == pathcore.StyleWindows {
		return strings.ToLower(norm)
	}
	return norm
}

// Close resets transient popups, dialogs, and in-flight request guards when
// permanently retiring the picker state. Any outstanding non-zero LoadRequest or
// CreateRequest tokens are invalidated so delayed replies cannot mutate a
// closed state. Bound native handles are retained so window-scoped handle pools
// stay bounded if reused.
func (s *State) Close() {
	if s == nil {
		return
	}
	s.dialogOpen = false
	s.dialogWasOpen = false
	s.dialogSeeded = false
	if s.dialogDraft != nil {
		s.dialogDraft.Close()
	}
	s.popupOpen = false
	s.popupWasOpen = false
	s.popupDismissed = false
	s.dismissedText = ""
	s.helpOpen = false
	s.keyboardHelpOpen = false
	s.relativeBaseDir = ""
	s.invalidateLoad()
	s.invalidateCreate(true)
	s.pendingSelSet = false
	s.compositionEnter = false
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
	s.invalidateCreate(true)
	if !pathcore.EqualPath(s.loadedDir, norm, style) {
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
	s.dialogSeeded = false
	s.popupOpen = false
	s.popupWasOpen = false
	s.helpOpen = false
	s.keyboardHelpOpen = false
}

// CloseDialog closes the attached browse dialog and invalidates transient creation drafts.
func (s *State) CloseDialog() {
	if s == nil {
		return
	}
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

// BeginCreateFolder opens the inline folder-creation row inside the active
// directory, invalidating any earlier in-flight creation request.
func (s *State) BeginCreateFolder(initialName string) {
	if s == nil {
		return
	}
	s.invalidateCreate(false)
	s.creatingOpen = true
	s.createDraft = strings.TrimSpace(initialName)
	s.createError = ""
	s.createAutoFocus = true
}

// CancelCreateFolder closes the inline folder-creation row and invalidates any
// in-flight creation request without committing.
func (s *State) CancelCreateFolder() {
	if s == nil {
		return
	}
	s.invalidateCreate(true)
}

// ApplyDirectoryResult delivers a host directory response to State. Call it
// only on the original UI thread (for example inside Window.Update after a
// background goroutine completes I/O).
//
// Non-zero RequestID replies must match the currently active in-flight load
// token and target directory; once a terminal status is delivered or [State.Close]
// is called, that token is consumed so duplicate or late packets are rejected.
// Replies with RequestID == 0 remain supported for explicit host pre-loading.
func (s *State) ApplyDirectoryResult(res DirectoryResult) bool {
	if s == nil {
		return false
	}
	// Route replies belonging to PathInput's attached modal dialog draft.
	if s.dialogDraft != nil && s.dialogOpen {
		if res.RequestID != 0 && res.RequestID == s.dialogDraft.activeLoadReq {
			return s.dialogDraft.ApplyDirectoryResult(res)
		}
		if res.RequestID == 0 && s.dialogDraft.requestedDir != "" {
			dStyle := pathcore.ResolveStyle(s.dialogDraft.style, res.Path, s.dialogDraft.currentDir)
			dNorm := pathcore.Normalize(res.Path, dStyle)
			if dNorm != "" && pathcore.EqualPath(dNorm, s.dialogDraft.requestedDir, dStyle) {
				return s.dialogDraft.ApplyDirectoryResult(res)
			}
		}
	}

	style := pathcore.ResolveStyle(s.style, res.Path, s.currentDir)
	normPath := pathcore.Normalize(res.Path, style)

	if res.RequestID != 0 {
		if s.activeLoadReq == 0 || res.RequestID != s.activeLoadReq {
			return false
		}
		if s.requestedDir != "" && normPath != "" && !pathcore.EqualPath(normPath, s.requestedDir, style) {
			return false
		}
	} else {
		if s.requestedDir != "" && normPath != "" && !pathcore.EqualPath(normPath, s.requestedDir, style) {
			return false
		}
	}

	status := res.Status
	if status == LoadIdle {
		status = LoadReady
	}

	if normPath != "" {
		s.loadedDir = normPath
		if s.currentDir == "" {
			s.currentDir = normPath
			if !s.inlineMode && s.inputText == "" {
				s.inputText = pathcore.WithTrailingSep(normPath, style)
				s.lastInputText = s.inputText
			}
		}
	}
	s.style = style
	if res.RequestID != 0 {
		s.loadedIncludeHidden = s.requestedIncludeHidden
		if status != LoadLoading {
			s.activeLoadReq = 0
		}
	} else {
		s.loadedIncludeHidden = true
		if status != LoadLoading {
			s.activeLoadReq = 0
		}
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
		s.setEntries(cloned, style)
	} else {
		s.setEntries(nil, style)
		s.activeRowPath = ""
		s.activeRowManual = false
	}
	return true
}

// ApplyCreateResult delivers a host folder creation response to State. Call it
// only on the original UI thread (for example inside Window.Update after a
// background goroutine completes I/O).
//
// Responses whose RequestID does not match the active creation token, or whose
// parent directory no longer matches the active directory, are ignored. On
// success, the inline draft closes and the new folder becomes immediately
// visible and highlighted.
func (s *State) ApplyCreateResult(res CreateResult) bool {
	if s == nil {
		return false
	}
	if s.dialogDraft != nil && s.dialogOpen {
		if (res.RequestID != 0 && res.RequestID == s.dialogDraft.activeCreateReq) ||
			(res.RequestID == 0 && s.dialogDraft.creatingOpen) {
			return s.dialogDraft.ApplyCreateResult(res)
		}
	}

	style := pathcore.ResolveStyle(s.style, res.CreatedPath, res.ParentPath, s.currentDir)
	createdPath := pathcore.Normalize(res.CreatedPath, style)
	parentPath := pathcore.Normalize(res.ParentPath, style)
	if parentPath == "" && createdPath != "" {
		parentPath, _ = pathcore.Parent(createdPath, style)
	}

	if res.RequestID != 0 {
		if s.activeCreateReq == 0 || res.RequestID != s.activeCreateReq {
			return false
		}
		if s.createParentDir != "" && parentPath != "" && !pathcore.EqualPath(parentPath, s.createParentDir, style) {
			return false
		}
		if s.createParentDir != "" && s.currentDir != "" && !pathcore.EqualPath(s.currentDir, s.createParentDir, style) {
			return false
		}
	} else {
		if parentPath != "" && s.currentDir != "" && !pathcore.EqualPath(parentPath, s.currentDir, style) {
			return false
		}
	}

	s.createPending = false
	s.activeCreateReq = 0
	s.createParentDir = ""

	if msg := strings.TrimSpace(res.ErrorMessage); msg != "" {
		s.createError = msg
		return true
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
		} else {
			entry.Path = pathcore.Normalize(entry.Path, style)
		}
		entry.IsDir = true

		updated := make([]Entry, len(s.entries), len(s.entries)+1)
		copy(updated, s.entries)
		replaced := false
		for i := range updated {
			if pathcore.EqualPath(updated[i].Path, entry.Path, style) {
				updated[i] = entry
				replaced = true
				break
			}
		}
		if !replaced {
			updated = append(updated, entry)
		}
		s.setEntries(updated, style)

		s.activeRowPath = entry.Path
		s.activeRowManual = true
		s.scrollToActive = true
		s.relativeBaseDir = ""
		// Clear any filter query that pointed at the newly created directory name.
		if s.currentDir != "" {
			s.inputText = pathcore.WithTrailingSep(s.currentDir, style)
			s.lastInputText = s.inputText
			s.setCaretToEnd(s.inputText)
		}
	}
	return true
}

func (s *State) ensureInitialized(o Options, isInlineInput bool) pathcore.Style {
	s.inlineMode = isInlineInput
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

func (s *State) requestDirectory(dir string, style pathcore.Style, includeHidden, refresh bool, load func(LoadRequest)) {
	norm := pathcore.Normalize(dir, style)
	if norm == "" {
		return
	}
	reqID := s.nextLoadSeq()
	s.activeLoadReq = reqID
	s.requestedDir = norm
	s.requestedIncludeHidden = includeHidden
	s.status = LoadLoading
	s.errorMessage = ""
	if !pathcore.EqualPath(s.loadedDir, norm, style) {
		s.loadedIncludeHidden = false
		s.setEntries(nil, style)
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
	reqID := s.nextCreateSeq()
	s.activeCreateReq = reqID
	s.createParentDir = pathcore.Normalize(parentDir, style)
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

func (s *State) ensureDialogDraft(currentValue string, o Options, style pathcore.Style) *State {
	if s.dialogDraft == nil {
		s.dialogDraft = &State{parent: s}
	}
	d := s.dialogDraft
	if !s.dialogSeeded {
		s.dialogSeeded = true
		d.Close()
		d.parent = s
		d.inlineMode = false
		d.style = style
		d.showHidden = s.showHidden
		d.dialogAutoFocus = true
		d.relativeBaseDir = ""

		startDir := s.currentDir
		draftInput := ""
		if strings.TrimSpace(currentValue) != "" {
			parts := pathcore.SplitInput(currentValue, s.currentDir, style)
			if parts.Dir != "" {
				startDir = parts.Dir
			}
			if parts.HasTrailingSep || parts.Query == "" {
				draftInput = pathcore.WithTrailingSep(startDir, style)
			} else {
				draftInput = parts.FullTarget
			}
		} else if startDir != "" {
			draftInput = pathcore.WithTrailingSep(startDir, style)
		}

		d.currentDir = startDir
		d.inputText = draftInput
		d.lastInputText = draftInput
		d.activeRowPath = ""
		d.activeRowManual = false
		d.listScroll = ui.ScrollState{Handle: d.listScroll.Handle}

		// Reuse ready directory snapshot immediately when it matches the dialog's
		// starting directory so opening the dialog never flickers.
		if startDir != "" && s.status == LoadReady && pathcore.EqualPath(s.loadedDir, startDir, style) &&
			(!d.showHidden || s.loadedIncludeHidden) {
			cloned := make([]Entry, len(s.entries))
			copy(cloned, s.entries)
			d.loadedDir = s.loadedDir
			d.loadedIncludeHidden = s.loadedIncludeHidden
			d.requestedDir = s.loadedDir
			d.requestedIncludeHidden = s.loadedIncludeHidden
			d.status = LoadReady
			d.errorMessage = ""
			d.setEntries(cloned, style)
		} else {
			d.loadedDir = ""
			d.loadedIncludeHidden = false
			d.requestedDir = ""
			d.requestedIncludeHidden = false
			d.status = LoadIdle
			d.errorMessage = ""
			d.setEntries(nil, style)
		}
	}
	return d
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

// findExistingSibling checks the complete unfiltered entries of the loaded
// directory for an exact name match (case-insensitive on Windows, exact on POSIX).
func (s *State) findExistingSibling(name string, dir string, style pathcore.Style) (Entry, bool) {
	if s.status != LoadReady || len(s.entries) == 0 || !pathcore.EqualPath(s.loadedDir, dir, style) {
		return Entry{}, false
	}
	target := name
	if style == pathcore.StyleWindows {
		target = strings.TrimSpace(name)
	}
	if target == "" {
		return Entry{}, false
	}
	for _, e := range s.entries {
		if style == pathcore.StyleWindows {
			if strings.EqualFold(e.Name, target) {
				return e, true
			}
		} else if e.Name == target {
			return e, true
		}
	}
	return Entry{}, false
}

func (s *State) syncFavorites(favs []Place, style pathcore.Style) {
	changed := s.favStyle != style || len(favs) != len(s.favPaths)
	if !changed {
		for i, p := range favs {
			if s.favPaths[i] != p.Path {
				changed = true
				break
			}
		}
	}
	if !changed {
		return
	}
	s.favStyle = style
	s.favVersion++
	if len(favs) == 0 {
		s.favPaths = nil
		s.favSet = nil
		return
	}
	s.favPaths = make([]string, len(favs))
	s.favSet = make(map[string]struct{}, len(favs))
	for i, p := range favs {
		s.favPaths[i] = p.Path
		if key := canonicalPathKey(p.Path, style); key != "" {
			s.favSet[key] = struct{}{}
		}
	}
}

func (s *State) isFavoriteKey(pathKey string, entryFav bool) bool {
	if entryFav {
		return true
	}
	if len(s.favSet) == 0 || pathKey == "" {
		return false
	}
	_, ok := s.favSet[pathKey]
	return ok
}

func (s *State) dismissTransient() {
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

var (
	helpKeysMove    = []string{"↑", "↓"}
	helpKeysDrill   = []string{"Tab", "/"}
	helpKeysUp      = []string{"⌫"}
	helpKeysConfirm = []string{"↵"}
	helpKeysCancel  = []string{"Esc"}
)

func (s *State) ensureHelpContent(c *ui.Context) {
	locale := c.Locale()
	if s.helpLocale == locale && len(s.helpSections) == 2 {
		return
	}
	s.helpLocale = locale
	s.helpTitle = i18n.Text(c, "pathPickerHelpTitle", nil)
	s.helpSummary = i18n.Text(c, "pathPickerHelpSummary", nil)
	if len(s.helpSections) != 2 {
		s.helpSections = []helptip.Section{
			{Shortcuts: make([]helptip.ShortcutItem, 3)},
			{Shortcuts: make([]helptip.ShortcutItem, 3)},
		}
	}
	s.helpSections[0].Heading = i18n.Text(c, "pathPickerHelpGroupNav", nil)
	s.helpSections[0].Shortcuts[0] = helptip.ShortcutItem{Label: i18n.Text(c, "pathPickerHelpMove", nil), Keys: helpKeysMove}
	s.helpSections[0].Shortcuts[1] = helptip.ShortcutItem{Label: i18n.Text(c, "pathPickerHelpDrill", nil), Keys: helpKeysDrill}
	s.helpSections[0].Shortcuts[2] = helptip.ShortcutItem{Label: i18n.Text(c, "pathPickerHelpUp", nil), Keys: helpKeysUp}

	s.helpSections[1].Heading = i18n.Text(c, "pathPickerHelpGroupConfirm", nil)
	s.helpSections[1].Shortcuts[0] = helptip.ShortcutItem{Label: i18n.Text(c, "pathPickerHelpConfirm", nil), Keys: helpKeysConfirm}
	s.helpSections[1].Shortcuts[1] = helptip.ShortcutItem{Label: i18n.Text(c, "pathPickerHelpHidden", nil), Note: i18n.Text(c, "pathPickerHelpHiddenKey", nil)}
	s.helpSections[1].Shortcuts[2] = helptip.ShortcutItem{Label: i18n.Text(c, "pathPickerHelpCancel", nil), Keys: helpKeysCancel}
}

func extensionSignature(exts []string) string {
	switch len(exts) {
	case 0:
		return ""
	case 1:
		return exts[0]
	default:
		return strings.Join(exts, "\x00")
	}
}

func (s *State) filterEntries(query string, o Options, style pathcore.Style) ([]rankedItem, int) {
	if len(s.entries) == 0 {
		return nil, 0
	}
	s.syncFavorites(o.Favorites, style)
	key := filterCacheKey{
		entriesVersion:           s.entriesVersion,
		style:                    style,
		query:                    query,
		showHidden:               s.showHidden,
		fileMode:                 o.Mode == ModeFile,
		showFilesInDirectoryMode: o.ShowFilesInDirectoryMode,
		allowedExtSig:            extensionSignature(o.AllowedExtensions),
		favVersion:               s.favVersion,
	}
	if s.hasFilterCache && s.cachedFilterKey == key {
		return s.cachedItems, s.cachedHiddenCount
	}

	cands := make([]pathcore.EntryCandidate, len(s.entries))
	for i, e := range s.entries {
		var lower, pKey string
		if i < len(s.entryMeta) {
			lower = s.entryMeta[i].lowerName
			pKey = s.entryMeta[i].pathKey
		} else {
			p := e.Path
			if p == "" && s.loadedDir != "" {
				p = pathcore.Join(s.loadedDir, e.Name, style)
			}
			pKey = canonicalPathKey(p, style)
		}
		cands[i] = pathcore.EntryCandidate{
			Index:     i,
			Name:      e.Name,
			LowerName: lower,
			IsDir:     e.IsDir,
			Hidden:    e.Hidden,
			Favorite:  s.isFavoriteKey(pKey, e.Favorite),
			Disabled:  e.Disabled,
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
	indexByPath := make(map[string]int, len(ranked))
	for i, r := range ranked {
		entry := s.entries[r.Index]
		var pKey string
		if r.Index < len(s.entryMeta) {
			pKey = s.entryMeta[r.Index].pathKey
		}
		if entry.Path == "" && s.loadedDir != "" {
			entry.Path = pathcore.Join(s.loadedDir, entry.Name, style)
			pKey = canonicalPathKey(entry.Path, style)
		}
		items[i] = rankedItem{
			entry:      entry,
			spans:      r.Spans,
			selectable: r.Selectable,
			contextRow: r.ContextRow,
			favorite:   s.isFavoriteKey(pKey, entry.Favorite),
		}
		if pKey != "" {
			if _, exists := indexByPath[pKey]; !exists {
				indexByPath[pKey] = i
			}
		}
	}
	s.cachedFilterKey = key
	s.cachedItems = items
	s.cachedHiddenCount = hiddenCount
	s.cachedIndexByPath = indexByPath
	s.hasFilterCache = true
	return items, hiddenCount
}

func (s *State) findCachedItemByPath(items []rankedItem, target string, style pathcore.Style) int {
	if target == "" || len(items) == 0 {
		return -1
	}
	if len(s.cachedIndexByPath) > 0 {
		if idx, ok := s.cachedIndexByPath[canonicalPathKey(target, style)]; ok && idx < len(items) {
			return idx
		}
		return -1
	}
	for i := range items {
		if pathcore.EqualPath(items[i].entry.Path, target, style) {
			return i
		}
	}
	return -1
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

func stepSelectableIndex(items []rankedItem, current int, delta int) int {
	n := len(items)
	if n == 0 || delta == 0 {
		return -1
	}
	step := 1
	if delta < 0 {
		step = -1
	}
	var start int
	if current < 0 || current >= n {
		if step > 0 {
			start = 0
		} else {
			start = n - 1
		}
		for i := 0; i < n; i++ {
			idx := (start + i*step + n) % n
			if items[idx].selectable {
				return idx
			}
		}
		return -1
	}
	for i := 1; i <= n; i++ {
		idx := (current + i*step + n) % n
		if items[idx].selectable {
			return idx
		}
	}
	return -1
}
