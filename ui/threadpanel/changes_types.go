package threadpanel

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/list"
)

// ChangeScope identifies the comparison range displayed by ChangesPanel.
type ChangeScope string

const (
	// ChangeScopeUncommitted selects uncommitted working-tree and index changes.
	ChangeScopeUncommitted ChangeScope = "uncommitted"
	// ChangeScopeBranch selects changes on the current branch relative to the base reference.
	ChangeScopeBranch ChangeScope = "branch"
	// ChangeScopeTurn selects changes produced during the current conversation turn.
	ChangeScopeTurn ChangeScope = "turn"
	// ChangeScopeCommit selects changes introduced by the currently selected commit.
	ChangeScopeCommit ChangeScope = "commit"
)

// ChangeFileKind classifies the type of modification represented by a ChangeFile.
type ChangeFileKind uint8

const (
	// ChangeFileModified indicates an in-place text modification; it is the zero value.
	ChangeFileModified ChangeFileKind = iota
	// ChangeFileAdded indicates a newly created file.
	ChangeFileAdded
	// ChangeFileDeleted indicates a removed file.
	ChangeFileDeleted
	// ChangeFileRenamed indicates a moved or renamed file (OldPath holds the prior path).
	ChangeFileRenamed
	// ChangeFileBinary indicates a non-text binary file whose diff cannot be displayed inline.
	ChangeFileBinary
)

const (
	changesEmptyRevisionSentinel         = "*"
	changesDockedIndexThreshold  float32 = 620
	changesIndexWidth            float32 = 220
	changesIndexMinWidth         float32 = 180
	changesIndexMaxWidth         float32 = 360
	changesStreamMinWidth        float32 = 220
	changesSplitMinStreamWidth   float32 = 520
	changesTopBarHeight          float32 = 36
	changesFileHeaderHeight      float32 = 34
	changesIndexHeaderHeight     float32 = 32
	changesSelectionBarHeight    float32 = 28
	changesNotesTrayHeight       float32 = 34
	changesNoticeRowHeight       float32 = 40
	changesTreeFitMaxHeight      float32 = 4000
	changesLargeDiffHeight       float32 = 480
	changesJumpListMaxHeight     float32 = 280
	changesNotesMaxHeight        float32 = 160
	changesIndexStatsSlotWidth   float32 = 56
	changesJumpStatsSlotWidth    float32 = 64
	changesSavedNoteAnnHeight    float32 = 64
	changesDraftAnnHeight        float32 = 116
	changesLargeFileLines                = 500
	changesLargeFileBytes                = 128 * 1024
	changesCollapsedDiffPoolCap          = 8
	changesDirIDPrefix                   = "dir:"
)

var defaultChangeScopes = []ChangeScope{
	ChangeScopeUncommitted,
	ChangeScopeBranch,
	ChangeScopeTurn,
	ChangeScopeCommit,
}

// ChangeFile describes one caller-supplied changed file entry and its optional diff texts.
type ChangeFile struct {
	// Path is the literal workspace-relative path for the changed file.
	Path string
	// OldPath is the previous workspace-relative path for renamed files.
	OldPath string
	// Kind classifies the change kind (modified, added, deleted, renamed, or binary).
	Kind ChangeFileKind
	// Revision is the content or blob revision tag used to bind Viewed state and
	// inline diff buffer caching. When non-empty, callers must update Revision
	// whenever OldText or NewText changes (even if byte lengths stay equal).
	Revision string
	// Staged reports whether this entry belongs to the staged group when staging is allowed.
	Staged bool
	// IsTest reports whether this entry is a test file hidden when ChangesState.HideTests is true.
	IsTest bool
	// IsGenerated marks generated, lock, or minified noise files grouped separately by default.
	IsGenerated bool
	// Added is the caller-observed added line count.
	Added uint64
	// Deleted is the caller-observed deleted line count.
	Deleted uint64
	// LineCount is an optional line-count hint for large-file collapsing; when <= 0, lines are counted from OldText and NewText.
	LineCount int
	// ByteSize is an optional byte-size hint for large-file collapsing; when <= 0, byte lengths of OldText and NewText are used.
	ByteSize int
	// OldText is the optional baseline text displayed in the diff viewer.
	OldText string
	// NewText is the optional updated text displayed in the diff viewer.
	NewText string
	// Language is an optional syntax language name; when empty, syntax is inferred from Path.
	Language string
}

// ChangeSelectionRef identifies a file-level or line-range selection attached to chat.
type ChangeSelectionRef struct {
	// Path is the workspace-relative path of the referenced file.
	Path string
	// Side identifies whether the referenced lines belong to the baseline (DiffOld) or updated (DiffNew) buffer.
	Side editor.DiffSide
	// StartLine is the 1-based inclusive start line; 0 indicates a file-level attachment.
	StartLine int
	// EndLine is the 1-based inclusive end line; 0 indicates a file-level attachment.
	EndLine int
	// Snippet holds the newline-joined lines covered by the selection, or empty for file-level attachments.
	Snippet string
}

// ChangeReviewNote describes one caller-supplied review comment attached to a file and optional line range.
type ChangeReviewNote struct {
	// ID uniquely identifies the review note within a snapshot.
	ID string
	// Path is the literal workspace-relative file path referenced by the note.
	Path string
	// Line is the optional 1-based inclusive start line number for inline placement and jump navigation.
	Line int
	// EndLine is the optional 1-based inclusive end line number; values <= Line denote a single-line note.
	EndLine int
	// OldSide anchors the note to the deleted/baseline buffer when true, or the updated/new buffer when false.
	OldSide bool
	// Staged optionally restricts inline note placement and jump navigation to
	// the staged (true) or unstaged (false) entry when ChangesData.AllowStaging
	// is true. A nil pointer preserves backwards-compatible path-only matching.
	Staged *bool
	// Body is the caller-supplied comment text.
	Body string
}

// ChangesData supplies the read-only snapshot rendered by ChangesPanel.
type ChangesData struct {
	// Scope is the active comparison scope.
	Scope ChangeScope
	// ScopeOptions lists the selectable scopes; when empty, all four standard scopes are offered.
	ScopeOptions []ChangeScope
	// BaseLabel is the optional comparison base reference label (for example "main").
	BaseLabel string
	// HeadLabel is the optional comparison target reference label (for example "worktree").
	HeadLabel string
	// RootPath optionally records the literal workspace root path used by the
	// Copy submenu when formatting absolute and relative file paths.
	RootPath string
	// Files lists all changed file entries in the current scope. Each (Path, Staged)
	// pair (or each Path when AllowStaging is false) must be unique within a snapshot;
	// empty paths and later duplicate entries in the same group are ignored (first
	// occurrence wins).
	Files []ChangeFile
	// Notes lists review notes attached to the current changes snapshot.
	Notes []ChangeReviewNote
	// AllowStaging enables staged/unstaged section grouping and stage/unstage actions.
	AllowStaging bool
}

// ChangesState retains caller-owned interactive state for one ChangesPanel instance.
// Its zero value is ready to use; keep one instance per mounted panel and window.
type ChangesState struct {
	// SelectedPath is the literal path of the currently focused or navigated file.
	SelectedPath string
	// FilterQuery is the case-insensitive path substring query entered in the file index search box.
	FilterQuery string
	// ListMode switches the file index between tree view (false) and flat list view (true).
	ListMode bool
	// HideTests hides entries whose ChangeFile.IsTest is true.
	HideTests bool
	// SeparateNoiseFiles groups generated and lock files into a collapsed bottom group; lazily initialized to true when nil.
	SeparateNoiseFiles *bool
	// IgnoreWhitespace suppresses horizontal and trailing whitespace-only line differences in embedded diffs.
	IgnoreWhitespace bool
	// WrapLines toggles soft line wrapping on embedded diff viewers.
	WrapLines bool
	// SplitModeOverride selects diff layout: 0 (default) and 1 render Unified
	// regardless of width; 2 renders Split when stream width >= 520 DIP (falling
	// back temporarily to Unified while narrower without overwriting this field).
	SplitModeOverride int
	// IndexDockedClosed hides the docked file index when panel width >= 620 DIP.
	// This preference is preserved across wide and narrow resizes.
	IndexDockedClosed bool
	// IndexWidth stores the preferred docked file index width in DIPs. Zero
	// defaults to 220 DIPs, clamped to [180, min(360, panelWidth-220)].
	IndexWidth float32
	// IndexPosition places the docked file index on FilesTreeRight (default) or
	// FilesTreeLeft.
	IndexPosition FilesTreePosition
	// NoiseGroupOpen controls whether the bottom generated and lock files group is expanded (default false).
	NoiseGroupOpen bool
	// Expanded stores explicit per-file expand/collapse overrides keyed by file path.
	Expanded map[string]bool
	// ShowFullFile stores per-file "Show whole file" context overrides keyed by file path.
	ShowFullFile map[string]bool
	// NotesOpen controls whether the bottom review notes tray list is expanded.
	NotesOpen bool
	// ActiveNoteIndex tracks the 0-based active review note for bottom tray navigation.
	ActiveNoteIndex int
	// ViewedRevisions maps each viewed file path to the revision token marked viewed.
	ViewedRevisions map[string]string
	// StagedOpen controls disclosure of the Staged index group; lazily initialized to true when nil.
	StagedOpen *bool
	// UnstagedOpen controls disclosure of the Changes (unstaged) index group; lazily initialized to true when nil.
	UnstagedOpen *bool
	// DiffState is retained for compatibility with callers inspecting layout state.
	DiffState editor.DiffState
	// Scroll retains scroll position for the continuous multi-file diff stream.
	Scroll ui.ScrollState
	// ListScroll retains scroll position for the right-side file index container.
	ListScroll ui.ScrollState

	selectedStaged        bool
	hasSelectedStaged     bool
	viewedEntries         map[changeViewedKey]string
	lastSeenRev           map[string]string
	autoCollapsedByViewed map[string]bool
	expandedStaged        map[string]bool
	largeCache            map[string]changeLargeCacheEntry
	diffEntries           map[string]*changeDiffEntry
	diffPoolSeq           uint64
	lastScope             ChangeScope
	hasLastScope          bool
	scopeMenuOpen         bool
	optionsMenuOpen       bool
	fileMenuOpen          map[string]*bool
	fileCtxMenuOpen       map[string]*bool
	jumpOpen              bool
	jumpJustOpened        bool
	jumpQuery             string
	jumpSelectedID        string
	jumpList              list.State
	jumpInputHandle       ui.Handle
	indexToggleHandle     ui.Handle
	indexDividerHandle    ui.Handle
	groupByFolderChecked  bool
	lastPanelW            float32
	stagedTree            changesFileTree
	unstagedTree          changesFileTree
	noiseTree             changesFileTree
	stagedList            list.State
	unstagedList          list.State
	noiseList             list.State
	notesScroll           ui.ScrollState
	rootHandle            ui.Handle
	pendingJumpKey        string
	pendingScrollFileKey  string
	pendingScrollLine     int
	pendingScrollOld      bool
	draftActive           bool
	draftPath             string
	draftFileKey          string
	draftRevision         string
	draftScope            ChangeScope
	draftStaged           bool
	draftHasStaged        bool
	draftSide             editor.DiffSide
	draftStart            int
	draftEnd              int
	draftText             string
	draftFocusPending     bool
	draftInputHandle      ui.Handle
}

// ChangesOptions configures layout width, accessible labeling, motion reduction, and host callbacks for ChangesPanel.
type ChangesOptions struct {
	// Width overrides the measured panel width in DIPs when finite and positive.
	Width float32
	// Label overrides the accessible group label for the panel; defaults to the localized Changes title.
	Label string
	// ReduceMotion disables panel button and reveal transitions in addition to system reduced motion.
	ReduceMotion bool
	// Expanded reports whether the enclosing host panel is currently expanded (drives the optional top-bar expand icon).
	Expanded bool
	// OnToggleExpand renders the optional top-bar expand/restore toggle button when non-nil.
	OnToggleExpand func()
	// OnScopeChange reports a user request to switch the comparison scope.
	OnScopeChange func(scope ChangeScope)
	// OnSelectFile reports when a user selects or jumps to a file.
	OnSelectFile func(path string)
	// OnViewedChange reports when a user toggles a file's revision-bound viewed marker.
	OnViewedChange func(path, revision string, viewed bool)
	// OnStageFile reports a user request to stage an unstaged file when staging is allowed.
	OnStageFile func(path string)
	// OnUnstageFile reports a user request to unstage a staged file when staging is allowed.
	OnUnstageFile func(path string)
	// OnRevertFile reports a user request to revert a changed file.
	OnRevertFile func(path string)
	// OnOpenInWorkspace reports a user request to open a file in the main workspace tab.
	OnOpenInWorkspace func(path string)
	// OnOpenFileInTab reports a user request to promote a changed file's diff into
	// a main workspace tab. When non-nil, it renders and handles the compact [↖]
	// button on each sticky file header row (taking precedence over OnOpenInWorkspace
	// for that button).
	OnOpenFileInTab func(path string)
	// OnOpenExternal reports a user request to reveal or open a file externally.
	OnOpenExternal func(path string)
	// OnAttachToChat reports a 1-click file or line-range attachment sent to chat.
	OnAttachToChat func(ref ChangeSelectionRef)
	// OnAddNote reports a new inline review note added to the review queue.
	OnAddNote func(note ChangeReviewNote)
	// OnSendNoteNow reports a new inline review note sent directly to chat without queueing.
	OnSendNoteNow func(note ChangeReviewNote)
	// OnDeleteNote reports a user request to remove an existing saved review note by ID.
	OnDeleteNote func(id string)
	// OnSendNotes reports a user request to send the current review notes snapshot to chat.
	OnSendNotes func(notes []ChangeReviewNote)
}

type changeViewedKey struct {
	path   string
	staged bool
}

type changesTreeSig struct {
	path    string
	kind    ChangeFileKind
	added   uint64
	deleted uint64
}

type changesFileTree struct {
	initialized bool
	state       filetree.State
	files       map[string]ChangeFile
	counts      map[string]int
	snapshot    []changesTreeSig
}

type changeLargeCacheKey struct {
	revision      string
	lineCountHint int
	byteSizeHint  int
	oldLen        int
	newLen        int
}

type changeLargeCacheEntry struct {
	key     changeLargeCacheKey
	isLarge bool
}

type changesDiffKey struct {
	path             string
	revision         string
	language         string
	ignoreWhitespace bool
	oldLen           int
	newLen           int
	oldText          string // populated only when revision == ""
	newText          string // populated only when revision == ""
}

func makeChangesDiffKey(file ChangeFile, ignoreWhitespace bool) changesDiffKey {
	k := changesDiffKey{
		path:             file.Path,
		revision:         file.Revision,
		language:         file.Language,
		ignoreWhitespace: ignoreWhitespace,
		oldLen:           len(file.OldText),
		newLen:           len(file.NewText),
	}
	if file.Revision == "" {
		k.oldText = file.OldText
		k.newText = file.NewText
	}
	return k
}

type changeDiffEntry struct {
	key      string
	diffKey  changesDiffKey
	synced   bool
	expanded bool
	state    editor.DiffState
	lastUsed uint64
}

func revisionToken(revision string) string {
	if revision == "" {
		return changesEmptyRevisionSentinel
	}
	return revision
}

// IsViewed reports whether path is marked viewed for revision.
// When revision is non-empty, it returns true only when ViewedRevisions[path] equals revision.
// When revision is empty, it returns true only when ViewedRevisions[path] equals the "*" sentinel.
func (s *ChangesState) IsViewed(path, revision string) bool {
	if s == nil || path == "" || s.ViewedRevisions == nil {
		return false
	}
	return s.ViewedRevisions[path] == revisionToken(revision)
}

// SetViewed updates the revision-bound viewed mark for path.
// Passing viewed=false removes path from ViewedRevisions.
// Passing viewed=true records revision, or "*" when revision is empty.
func (s *ChangesState) SetViewed(path, revision string, viewed bool) {
	if s == nil || path == "" {
		return
	}
	if !viewed {
		delete(s.ViewedRevisions, path)
		if s.viewedEntries != nil {
			delete(s.viewedEntries, changeViewedKey{path: path, staged: false})
			delete(s.viewedEntries, changeViewedKey{path: path, staged: true})
		}
		return
	}
	if s.ViewedRevisions == nil {
		s.ViewedRevisions = make(map[string]string)
	}
	s.ViewedRevisions[path] = revisionToken(revision)
}

// ReviewedCount returns how many entries in files are currently marked viewed for their revision.
func (s *ChangesState) ReviewedCount(files []ChangeFile) int {
	if s == nil || (len(s.ViewedRevisions) == 0 && len(s.viewedEntries) == 0) {
		return 0
	}
	count := 0
	for i := range files {
		if s.isFileViewed(files[i]) {
			count++
		}
	}
	return count
}

// IsExpanded reports the explicit expand/collapse override recorded for path,
// returning false when no override is stored yet. Changed files start collapsed
// by default until expanded by the user, jumped to, or via ExpandAll.
func (s *ChangesState) IsExpanded(path string) bool {
	if s == nil || path == "" || s.Expanded == nil {
		return false
	}
	return s.Expanded[path]
}

// SetExpanded sets an explicit expand/collapse override for path and clears any
// automatic viewed-collapse marker for that path.
func (s *ChangesState) SetExpanded(path string, expanded bool) {
	if s == nil || path == "" {
		return
	}
	if s.Expanded == nil {
		s.Expanded = make(map[string]bool)
	}
	s.Expanded[path] = expanded
	if s.autoCollapsedByViewed != nil {
		delete(s.autoCollapsedByViewed, path)
		delete(s.autoCollapsedByViewed, path+"\x00staged")
	}
	if s.expandedStaged != nil {
		delete(s.expandedStaged, path+"\x00staged")
	}
}

// ExpandAll expands every non-empty file path in files.
func (s *ChangesState) ExpandAll(files []ChangeFile) {
	if s == nil {
		return
	}
	for i := range files {
		if files[i].Path != "" {
			s.SetExpanded(files[i].Path, true)
		}
	}
}

// CollapseAll collapses every non-empty file path in files.
func (s *ChangesState) CollapseAll(files []ChangeFile) {
	if s == nil {
		return
	}
	for i := range files {
		if files[i].Path != "" {
			s.SetExpanded(files[i].Path, false)
		}
	}
}

func (s *ChangesState) ensureDefaults() {
	if s.SeparateNoiseFiles == nil {
		on := true
		s.SeparateNoiseFiles = &on
	}
	if s.StagedOpen == nil {
		open := true
		s.StagedOpen = &open
	}
	if s.UnstagedOpen == nil {
		open := true
		s.UnstagedOpen = &open
	}
}

func (s *ChangesState) separateNoiseEnabled() bool {
	return s == nil || s.SeparateNoiseFiles == nil || *s.SeparateNoiseFiles
}

// isFileViewed reports whether file is marked viewed for its exact revision and
// staged/unstaged group. Entry-level state takes precedence so a path appearing
// in both Staged and Changes tracks viewed progress independently, while
// caller-populated ViewedRevisions maps continue to work seamlessly.
func (s *ChangesState) isFileViewed(file ChangeFile) bool {
	if s == nil || file.Path == "" {
		return false
	}
	if s.viewedEntries != nil {
		if rev, ok := s.viewedEntries[changeViewedKey{path: file.Path, staged: file.Staged}]; ok {
			return rev == file.Revision
		}
		if _, other := s.viewedEntries[changeViewedKey{path: file.Path, staged: !file.Staged}]; other {
			return false
		}
	}
	return s.IsViewed(file.Path, file.Revision)
}

func (s *ChangesState) wasEntryViewedForToken(file ChangeFile, prevToken string) bool {
	if s == nil || file.Path == "" {
		return false
	}
	if s.viewedEntries != nil {
		if rev, ok := s.viewedEntries[changeViewedKey{path: file.Path, staged: file.Staged}]; ok {
			return revisionToken(rev) == prevToken
		}
		if _, other := s.viewedEntries[changeViewedKey{path: file.Path, staged: !file.Staged}]; other {
			return false
		}
	}
	return s.ViewedRevisions != nil && s.ViewedRevisions[file.Path] == prevToken
}

func (s *ChangesState) setFileViewed(file ChangeFile, viewed bool) {
	if s == nil || file.Path == "" {
		return
	}
	key := changeViewedKey{path: file.Path, staged: file.Staged}
	otherKey := changeViewedKey{path: file.Path, staged: !file.Staged}
	if !viewed {
		if s.viewedEntries != nil {
			delete(s.viewedEntries, key)
		}
		if otherRev, hasOther := s.viewedEntries[otherKey]; hasOther {
			s.SetViewed(file.Path, otherRev, true)
		} else {
			delete(s.ViewedRevisions, file.Path)
		}
		return
	}
	if s.viewedEntries == nil {
		s.viewedEntries = make(map[changeViewedKey]string)
	}
	s.viewedEntries[key] = file.Revision
	s.SetViewed(file.Path, file.Revision, true)
}

func (s *ChangesState) setEntryExpanded(fileKey, filePath string, expanded, byViewed bool) {
	if fileKey != filePath {
		if s.expandedStaged == nil {
			s.expandedStaged = make(map[string]bool)
		}
		s.expandedStaged[fileKey] = expanded
	} else {
		if s.Expanded == nil {
			s.Expanded = make(map[string]bool)
		}
		s.Expanded[filePath] = expanded
	}
	if byViewed {
		if s.autoCollapsedByViewed == nil {
			s.autoCollapsedByViewed = make(map[string]bool)
		}
		s.autoCollapsedByViewed[fileKey] = true
	} else if s.autoCollapsedByViewed != nil {
		delete(s.autoCollapsedByViewed, fileKey)
	}
}

func resolveChangesIndexWidth(state *ChangesState, panelWidth float32) (shown, minW, maxW float32) {
	minW = changesIndexMinWidth
	maxW = min(changesIndexMaxWidth, panelWidth-changesStreamMinWidth)
	if maxW < minW {
		maxW = minW
	}
	pref := state.IndexWidth
	if !isFinitePositive(pref) {
		pref = changesIndexWidth
	}
	shown = min(maxW, max(minW, pref))
	return shown, minW, maxW
}

func (s *ChangesState) resolveEntryExpanded(file ChangeFile, fileKey string) bool {
	if fileKey != file.Path {
		if s.expandedStaged != nil {
			if v, ok := s.expandedStaged[fileKey]; ok {
				return v
			}
		}
	}
	if s.Expanded != nil {
		if v, ok := s.Expanded[file.Path]; ok {
			return v
		}
	}
	return false
}

func (s *ChangesState) syncRevisions(files []ChangeFile, allowStaging bool, dupPaths map[string]bool) {
	if len(files) == 0 {
		return
	}
	if s.lastSeenRev == nil {
		s.lastSeenRev = make(map[string]string, len(files))
	}
	for i := range files {
		f := files[i]
		if f.Path == "" {
			continue
		}
		key := changeFileKey(f, allowStaging, dupPaths)
		tok := revisionToken(f.Revision)
		if prev, ok := s.lastSeenRev[key]; ok && prev != tok {
			wasAuto := s.autoCollapsedByViewed[key]
			wasViewed := s.wasEntryViewedForToken(f, prev)
			if s.autoCollapsedByViewed != nil {
				delete(s.autoCollapsedByViewed, key)
			}
			if (wasAuto || wasViewed) && !s.isEntryLarge(key, f) && !isNoiseChangeFile(f) {
				s.setEntryExpanded(key, f.Path, true, false)
			}
		}
		s.lastSeenRev[key] = tok
	}
}

func (s *ChangesState) setShowFullFile(path string, full bool) {
	if path == "" {
		return
	}
	if !full {
		delete(s.ShowFullFile, path)
		return
	}
	if s.ShowFullFile == nil {
		s.ShowFullFile = make(map[string]bool)
	}
	s.ShowFullFile[path] = true
}

func (s *ChangesState) fileMenuFlag(key string) *bool {
	if s.fileMenuOpen == nil {
		s.fileMenuOpen = make(map[string]*bool)
	}
	flag := s.fileMenuOpen[key]
	if flag == nil {
		b := false
		flag = &b
		s.fileMenuOpen[key] = flag
	}
	return flag
}

func (s *ChangesState) fileCtxMenuFlag(key string) *bool {
	if s.fileCtxMenuOpen == nil {
		s.fileCtxMenuOpen = make(map[string]*bool)
	}
	flag := s.fileCtxMenuOpen[key]
	if flag == nil {
		b := false
		flag = &b
		s.fileCtxMenuOpen[key] = flag
	}
	return flag
}

func (s *ChangesState) isEntryLarge(fileKey string, file ChangeFile) bool {
	byteSize := file.ByteSize
	if byteSize <= 0 {
		byteSize = max(len(file.OldText), len(file.NewText))
	}
	if byteSize > changesLargeFileBytes {
		return true
	}
	if file.LineCount > 0 {
		return file.LineCount > changesLargeFileLines
	}
	cacheKey := changeLargeCacheKey{
		revision:      file.Revision,
		lineCountHint: file.LineCount,
		byteSizeHint:  file.ByteSize,
		oldLen:        len(file.OldText),
		newLen:        len(file.NewText),
	}
	if s != nil && fileKey != "" {
		if cached, ok := s.largeCache[fileKey]; ok && cached.key == cacheKey {
			return cached.isLarge
		}
	}
	large := max(countTextLines(file.OldText), countTextLines(file.NewText)) > changesLargeFileLines
	if s != nil && fileKey != "" {
		if s.largeCache == nil {
			s.largeCache = make(map[string]changeLargeCacheEntry)
		}
		s.largeCache[fileKey] = changeLargeCacheEntry{key: cacheKey, isLarge: large}
	}
	return large
}

func (s *ChangesState) acquireDiffEntry(key string) *changeDiffEntry {
	s.diffPoolSeq++
	if s.diffEntries == nil {
		s.diffEntries = make(map[string]*changeDiffEntry)
	}
	if entry, ok := s.diffEntries[key]; ok {
		entry.lastUsed = s.diffPoolSeq
		entry.expanded = true
		return entry
	}
	entry := &changeDiffEntry{
		key:      key,
		expanded: true,
		lastUsed: s.diffPoolSeq,
	}
	s.diffEntries[key] = entry
	return entry
}

// pruneSnapshotState removes stale per-file entries absent from the active
// snapshot and trims collapsed (non-expanded) diff entries to a small warm cap
// without ever evicting currently expanded entries.
func (s *ChangesState) pruneSnapshotState(files []ChangeFile, allowStaging bool, dupPaths, activeExpanded map[string]bool) {
	if s == nil {
		return
	}
	if len(files) == 0 {
		clear(s.diffEntries)
		clear(s.fileMenuOpen)
		clear(s.lastSeenRev)
		clear(s.autoCollapsedByViewed)
		clear(s.largeCache)
		s.pendingScrollFileKey = ""
		s.pendingScrollLine = 0
		s.pendingScrollOld = false
		return
	}
	liveKeys := make(map[string]bool, len(files))
	for i := range files {
		if files[i].Path == "" {
			continue
		}
		liveKeys[changeFileKey(files[i], allowStaging, dupPaths)] = true
	}
	for k := range s.fileMenuOpen {
		if !liveKeys[k] {
			delete(s.fileMenuOpen, k)
		}
	}
	for k := range s.lastSeenRev {
		if !liveKeys[k] {
			delete(s.lastSeenRev, k)
		}
	}
	for k := range s.autoCollapsedByViewed {
		if !liveKeys[k] {
			delete(s.autoCollapsedByViewed, k)
		}
	}
	for k := range s.largeCache {
		if !liveKeys[k] {
			delete(s.largeCache, k)
		}
	}
	if s.pendingScrollFileKey != "" && !liveKeys[s.pendingScrollFileKey] {
		s.pendingScrollFileKey = ""
		s.pendingScrollLine = 0
		s.pendingScrollOld = false
	}

	var collapsed []*changeDiffEntry
	for k, entry := range s.diffEntries {
		if !liveKeys[k] {
			delete(s.diffEntries, k)
			continue
		}
		if activeExpanded[k] {
			entry.expanded = true
			continue
		}
		entry.expanded = false
		collapsed = append(collapsed, entry)
	}
	for len(collapsed) > changesCollapsedDiffPoolCap {
		oldestIdx := 0
		for i := 1; i < len(collapsed); i++ {
			if collapsed[i].lastUsed < collapsed[oldestIdx].lastUsed {
				oldestIdx = i
			}
		}
		delete(s.diffEntries, collapsed[oldestIdx].key)
		collapsed[oldestIdx] = collapsed[len(collapsed)-1]
		collapsed = collapsed[:len(collapsed)-1]
	}
}

func dedupeChangeFiles(files []ChangeFile, allowStaging bool) []ChangeFile {
	if len(files) == 0 {
		return files
	}
	seen := make(map[changeViewedKey]bool, len(files))
	clean := true
	for i := range files {
		f := files[i]
		if f.Path == "" {
			clean = false
			break
		}
		k := changeViewedKey{path: f.Path, staged: allowStaging && f.Staged}
		if seen[k] {
			clean = false
			break
		}
		seen[k] = true
	}
	if clean {
		return files
	}
	clear(seen)
	out := make([]ChangeFile, 0, len(files))
	for i := range files {
		f := files[i]
		if f.Path == "" {
			continue
		}
		k := changeViewedKey{path: f.Path, staged: allowStaging && f.Staged}
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, f)
	}
	return out
}

func duplicateStagedPaths(files []ChangeFile, allowStaging bool) map[string]bool {
	if !allowStaging || len(files) < 2 {
		return nil
	}
	const (
		seenUnstaged uint8 = 1 << iota
		seenStaged
	)
	flags := make(map[string]uint8, len(files))
	var dups map[string]bool
	for i := range files {
		p := files[i].Path
		if p == "" {
			continue
		}
		bit := seenUnstaged
		if files[i].Staged {
			bit = seenStaged
		}
		flags[p] |= bit
		if flags[p] == (seenUnstaged | seenStaged) {
			if dups == nil {
				dups = make(map[string]bool)
			}
			dups[p] = true
		}
	}
	return dups
}

func changeFileKey(file ChangeFile, allowStaging bool, dupPaths map[string]bool) string {
	if allowStaging && file.Staged && dupPaths[file.Path] {
		return file.Path + "\x00staged"
	}
	return file.Path
}

func isNoiseChangeFile(file ChangeFile) bool {
	if file.IsGenerated {
		return true
	}
	name, _ := pathcore.SplitDisplayPath(file.Path)
	lower := strings.ToLower(name)
	switch lower {
	case "go.sum",
		"package-lock.json",
		"pnpm-lock.yaml",
		"yarn.lock",
		"cargo.lock",
		"poetry.lock",
		"bun.lock",
		"bun.lockb",
		"composer.lock",
		"gemfile.lock":
		return true
	}
	for _, suffix := range [...]string{".pb.go", "_gen.go", ".gen.go", ".min.js", ".min.css"} {
		if strings.HasSuffix(lower, suffix) {
			return true
		}
	}
	return false
}

func countTextLines(text string) int {
	if text == "" {
		return 0
	}
	n := strings.Count(text, "\n")
	if !strings.HasSuffix(text, "\n") {
		n++
	}
	return n
}
