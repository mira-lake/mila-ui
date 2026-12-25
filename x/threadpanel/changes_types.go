package threadpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// ChangeScope identifies the comparison range displayed by ChangesPanel.
type ChangeScope string

const (
	// ChangeScopeUncommitted selects uncommitted working-tree and index changes.
	ChangeScopeUncommitted ChangeScope = ChangeScope(threadcore.ChangeScopeUncommitted)
	// ChangeScopeBranch selects changes on the current branch relative to the base reference.
	ChangeScopeBranch ChangeScope = ChangeScope(threadcore.ChangeScopeBranch)
	// ChangeScopeTurn selects changes produced during the current conversation turn.
	ChangeScopeTurn ChangeScope = ChangeScope(threadcore.ChangeScopeTurn)
	// ChangeScopeCommit selects changes introduced by the currently selected commit.
	ChangeScopeCommit ChangeScope = ChangeScope(threadcore.ChangeScopeCommit)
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
	changesDockedIndexThreshold float32 = 620
	changesIndexWidth           float32 = 220
	changesIndexMinWidth        float32 = 180
	changesIndexMaxWidth        float32 = 360
	changesStreamMinWidth       float32 = 220
	changesSplitMinStreamWidth  float32 = 520
	changesTopBarHeight         float32 = 36
	changesFileHeaderHeight     float32 = 34
	changesIndexHeaderHeight    float32 = 32
	changesSelectionBarHeight   float32 = 28
	changesNotesTrayHeight      float32 = 34
	changesNoticeRowHeight      float32 = 40
	changesTreeFitMaxHeight     float32 = 4000
	changesLargeDiffHeight      float32 = 480
	changesJumpListMaxHeight    float32 = 280
	changesNotesMaxHeight       float32 = 160
	changesIndexStatsSlotWidth  float32 = 56
	changesJumpStatsSlotWidth   float32 = 64
	changesSavedNoteAnnHeight   float32 = 64
	changesDraftAnnHeight       float32 = 116
	changesDirIDPrefix                  = "dir:"
)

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
	// IsTest reports whether this entry is a test file hidden when ChangesPrefs.HideTests is true.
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
	panelUpdates
	// SelectedPath is the literal path of the currently focused or navigated file.
	SelectedPath string
	// FilterQuery is the case-insensitive path substring query entered in the file index search box.
	FilterQuery string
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
	Scroll *ui.ScrollState
	// ListScroll retains scroll position for the right-side file index container.
	ListScroll *ui.ScrollState

	fallbackPrefs        ChangesPrefs
	selectedStaged       bool
	hasSelectedStaged    bool
	reviewTracker        threadcore.ChangesReviewTracker
	diffEntries          map[threadcore.ChangeEntryKey]*changeDiffEntry
	diffPoolSeq          uint64
	lastScope            ChangeScope
	hasLastScope         bool
	scopeMenuOpen        bool
	optionsMenuOpen      bool
	fileMenuOpen         map[threadcore.ChangeEntryKey]*bool
	fileCtxMenuOpen      map[threadcore.ChangeEntryKey]*bool
	jumpOpen             bool
	jumpJustOpened       bool
	jumpQuery            string
	jumpSelectedID       string
	jumpList             list.State
	jumpInputHandle      ui.Element
	indexToggleHandle    ui.Element
	indexDividerHandle   ui.Element
	statWidths           textmeasure.Table
	lastPanelW           float32
	stagedTree           changesFileTree
	unstagedTree         changesFileTree
	noiseTree            changesFileTree
	stagedList           list.State
	unstagedList         list.State
	noiseList            list.State
	notesScroll          *ui.ScrollState
	rootHandle           ui.Element
	pendingJumpKey       threadcore.ChangeEntryKey
	pendingScrollFileKey threadcore.ChangeEntryKey
	pendingScrollLine    int
	pendingScrollOld     bool
	draft                *inlineDraft
	draftInputHandle     ui.Element
}

type inlineDraft struct {
	path         string
	fileKey      threadcore.ChangeEntryKey
	revision     string
	scope        ChangeScope
	staged       bool
	hasStaged    bool
	side         editor.DiffSide
	start        int
	end          int
	text         string
	focusPending bool
}

// ChangesOptions configures layout width, persistent preferences, accessible
// labeling, and host callbacks for ChangesPanel.
// Disable the panel by chaining Element.Disabled on the returned element or an
// ancestor, and configure reduced motion via theme.WithReducedMotion or
// motion.Adopt.
type ChangesOptions struct {
	// Prefs optionally supplies caller-owned persistent diff and file-index view
	// preferences. When nil, ChangesPanel uses an internal per-state fallback.
	Prefs *ChangesPrefs
	// OnPrefsChange reports updated persistent ChangesPrefs snapshots after user
	// view toggles and once on index splitter drag commit or reset.
	OnPrefsChange func(ChangesPrefs)
	// Width overrides the measured panel width in DIPs when finite and positive.
	Width float32
	// Label overrides the accessible group label for the panel; defaults to the localized Changes title.
	Label prop.Text
	// Expanded reports whether the enclosing host panel is currently expanded (drives the optional top-bar expand icon).
	Expanded prop.Bool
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

type changesFileTree struct {
	initialized bool
	state       filetree.State
	files       map[string]ChangeFile
	counts      map[string]int
	snapshot    []threadcore.ChangesTreeSig
}

func makeChangesDiffKey(file ChangeFile, ignoreWhitespace bool) threadcore.ChangesDiffKey {
	return threadcore.MakeChangesDiffKey(file.Path, file.Revision, file.Language, ignoreWhitespace, file.OldText, file.NewText)
}

type changeDiffEntry struct {
	key        threadcore.ChangeEntryKey
	diffKey    threadcore.ChangesDiffKey
	synced     bool
	state      editor.DiffState
	savedNotes map[string]ChangeReviewNote
	canComment bool
	uiOwner    *int
	lastUsed   uint64
}

func (e *changeDiffEntry) detachDiffUI(owner *int) {
	if e == nil {
		return
	}
	if owner != nil && e.uiOwner != owner {
		return
	}
	e.uiOwner = nil
	e.savedNotes = nil
	e.canComment = false
	e.state.OnLineSelection = nil
	e.state.RenderAnnotation = nil
	e.state.Annotations = nil
	e.state.OnGutterButton = nil
	e.state.RenderGutterButton = nil
}

// IsViewed reports whether path is marked viewed for revision.
// When revision is non-empty, it returns true only when ViewedRevisions[path] equals revision.
// When revision is empty, it returns true only when ViewedRevisions[path] equals the "*" sentinel.
func (s *ChangesState) IsViewed(path, revision string) bool {
	if s == nil {
		return false
	}
	return threadcore.IsViewed(s.ViewedRevisions, path, revision)
}

// SetViewed updates the revision-bound viewed mark for path.
// Passing viewed=false removes path from ViewedRevisions.
// Passing viewed=true records revision, or "*" when revision is empty.
func (s *ChangesState) SetViewed(path, revision string, viewed bool) {
	if s == nil {
		return
	}
	defer s.Refresh()
	s.reviewTracker.SetViewed(&s.ViewedRevisions, path, revision, viewed)
}

// ReviewedCount returns how many entries in files are currently marked viewed for their revision.
func (s *ChangesState) ReviewedCount(files []ChangeFile) int {
	if s == nil {
		return 0
	}
	return s.reviewTracker.ReviewedCount(s.ViewedRevisions, len(files), func(i int) (string, string, bool) {
		return files[i].Path, files[i].Revision, files[i].Staged
	})
}

// IsExpanded reports the explicit expand/collapse override recorded for path,
// returning false when no override is stored yet. Changed files start collapsed
// by default until expanded by the user, jumped to, or via ExpandAll.
func (s *ChangesState) IsExpanded(path string) bool {
	if s == nil {
		return false
	}
	return threadcore.IsExpanded(s.Expanded, path)
}

// SetExpanded sets an explicit expand/collapse override for path and clears any
// automatic viewed-collapse marker for that path.
func (s *ChangesState) SetExpanded(path string, expanded bool) {
	if s == nil {
		return
	}
	defer s.Refresh()
	s.reviewTracker.SetExpanded(&s.Expanded, path, expanded)
}

// ExpandAll expands every non-empty file path in files.
func (s *ChangesState) ExpandAll(files []ChangeFile) {
	if s == nil {
		return
	}
	defer s.Refresh()
	for i := range files {
		if files[i].Path != "" {
			s.reviewTracker.SetExpanded(&s.Expanded, files[i].Path, true)
		}
	}
}

// CollapseAll collapses every non-empty file path in files.
func (s *ChangesState) CollapseAll(files []ChangeFile) {
	if s == nil {
		return
	}
	defer s.Refresh()
	for i := range files {
		if files[i].Path != "" {
			s.reviewTracker.SetExpanded(&s.Expanded, files[i].Path, false)
		}
	}
}

func (s *ChangesState) ensureDefaults() {
	if s.StagedOpen == nil {
		open := true
		s.StagedOpen = &open
	}
	if s.UnstagedOpen == nil {
		open := true
		s.UnstagedOpen = &open
	}
}

func (s *ChangesState) isFileViewed(file ChangeFile) bool {
	if s == nil {
		return false
	}
	return s.reviewTracker.IsFileViewed(s.ViewedRevisions, file.Path, file.Revision, file.Staged)
}

func (s *ChangesState) setFileViewed(file ChangeFile, viewed bool) {
	if s == nil {
		return
	}
	s.reviewTracker.SetFileViewed(&s.ViewedRevisions, file.Path, file.Revision, file.Staged, viewed)
}

func (s *ChangesState) setEntryExpanded(fileKey threadcore.ChangeEntryKey, expanded, byViewed bool) {
	s.reviewTracker.SetEntryExpanded(&s.Expanded, fileKey, expanded, byViewed)
}

func resolveChangesIndexWidth(prefs *ChangesPrefs, panelWidth float32) (shown, minW, maxW float32) {
	pref := float32(0)
	if prefs != nil {
		pref = prefs.IndexWidth
	}
	return threadcore.ClampPaneWidth(pref, changesIndexWidth, changesIndexMinWidth, changesIndexMaxWidth, panelWidth, changesStreamMinWidth)
}

func (s *ChangesState) resolveEntryExpanded(fileKey threadcore.ChangeEntryKey) bool {
	return s.reviewTracker.ResolveEntryExpanded(s.Expanded, fileKey)
}

func (s *ChangesState) syncRevisions(files []ChangeFile, allowStaging bool, dupPaths map[string]bool) {
	s.reviewTracker.SyncRevisions(s.ViewedRevisions, &s.Expanded, len(files), allowStaging, dupPaths, func(i int) threadcore.ChangeFileMeta {
		f := files[i]
		baseName, _ := pathcore.SplitDisplayPath(f.Path)
		return threadcore.ChangeFileMeta{
			Path:          f.Path,
			BaseName:      baseName,
			Kind:          threadcore.ChangeFileKind(f.Kind),
			Revision:      f.Revision,
			Staged:        f.Staged,
			IsTest:        f.IsTest,
			IsGenerated:   f.IsGenerated,
			Added:         f.Added,
			Deleted:       f.Deleted,
			LineCountHint: f.LineCount,
			ByteSizeHint:  f.ByteSize,
			OldText:       f.OldText,
			NewText:       f.NewText,
		}
	})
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

func (s *ChangesState) fileMenuFlag(key threadcore.ChangeEntryKey) *bool {
	if s.fileMenuOpen == nil {
		s.fileMenuOpen = make(map[threadcore.ChangeEntryKey]*bool)
	}
	flag := s.fileMenuOpen[key]
	if flag == nil {
		b := false
		flag = &b
		s.fileMenuOpen[key] = flag
	}
	return flag
}

func (s *ChangesState) fileCtxMenuFlag(key threadcore.ChangeEntryKey) *bool {
	if s.fileCtxMenuOpen == nil {
		s.fileCtxMenuOpen = make(map[threadcore.ChangeEntryKey]*bool)
	}
	flag := s.fileCtxMenuOpen[key]
	if flag == nil {
		b := false
		flag = &b
		s.fileCtxMenuOpen[key] = flag
	}
	return flag
}

func (s *ChangesState) isEntryLarge(fileKey threadcore.ChangeEntryKey, file ChangeFile) bool {
	if s == nil {
		return (&threadcore.ChangesReviewTracker{}).IsEntryLarge(fileKey, file.Revision, file.LineCount, file.ByteSize, file.OldText, file.NewText)
	}
	return s.reviewTracker.IsEntryLarge(fileKey, file.Revision, file.LineCount, file.ByteSize, file.OldText, file.NewText)
}

func (s *ChangesState) acquireDiffEntry(key threadcore.ChangeEntryKey) *changeDiffEntry {
	s.diffPoolSeq++
	if s.diffEntries == nil {
		s.diffEntries = make(map[threadcore.ChangeEntryKey]*changeDiffEntry)
	}
	if entry, ok := s.diffEntries[key]; ok {
		entry.lastUsed = s.diffPoolSeq
		return entry
	}
	entry := &changeDiffEntry{
		key:      key,
		lastUsed: s.diffPoolSeq,
	}
	s.diffEntries[key] = entry
	return entry
}

// pruneSnapshotState removes stale per-file entries absent from the active
// snapshot and trims collapsed (non-expanded) diff entries to a small warm cap
// without ever evicting currently expanded entries.
func (s *ChangesState) pruneSnapshotState(files []ChangeFile, allowStaging bool, dupPaths map[string]bool, activeExpanded map[threadcore.ChangeEntryKey]bool) {
	if s == nil {
		return
	}
	if len(files) == 0 {
		for _, entry := range s.diffEntries {
			entry.detachDiffUI(nil)
		}
		clear(s.diffEntries)
		clear(s.fileMenuOpen)
		clear(s.fileCtxMenuOpen)
		s.reviewTracker.PruneStale(nil, nil)
		s.pendingScrollFileKey = threadcore.ChangeEntryKey{}
		s.pendingScrollLine = 0
		s.pendingScrollOld = false
		return
	}
	liveKeys := make(map[threadcore.ChangeEntryKey]bool, len(files))
	liveEntryKeys := make(map[threadcore.ChangeEntryKey]bool, len(files))
	for i := range files {
		if files[i].Path == "" {
			continue
		}
		liveKeys[changeFileKey(files[i], allowStaging, dupPaths)] = true
		liveEntryKeys[threadcore.ChangeEntryKey{Path: files[i].Path, Staged: files[i].Staged}] = true
	}
	for k := range s.fileMenuOpen {
		if !liveKeys[k] {
			delete(s.fileMenuOpen, k)
		}
	}
	for k := range s.fileCtxMenuOpen {
		if !liveKeys[k] {
			delete(s.fileCtxMenuOpen, k)
		}
	}
	s.reviewTracker.PruneStale(liveKeys, liveEntryKeys)
	if s.pendingScrollFileKey.Path != "" && !liveKeys[s.pendingScrollFileKey] {
		s.pendingScrollFileKey = threadcore.ChangeEntryKey{}
		s.pendingScrollLine = 0
		s.pendingScrollOld = false
	}

	var collapsed []threadcore.DiffPoolEntryMeta
	for k, entry := range s.diffEntries {
		if !liveKeys[k] {
			entry.detachDiffUI(nil)
			delete(s.diffEntries, k)
			continue
		}
		if activeExpanded[k] {
			continue
		}
		entry.detachDiffUI(nil)
		collapsed = append(collapsed, threadcore.DiffPoolEntryMeta{
			Key:      entry.key,
			LastUsed: entry.lastUsed,
		})
	}
	threadcore.EvictCollapsedPool(collapsed, threadcore.ChangesCollapsedDiffPoolCap, func(k threadcore.ChangeEntryKey) {
		if entry := s.diffEntries[k]; entry != nil {
			entry.detachDiffUI(nil)
		}
		delete(s.diffEntries, k)
	})
}

func dedupeChangeFiles(files []ChangeFile, allowStaging bool) []ChangeFile {
	indices, clean := threadcore.DedupeChangeFileIndices(len(files), allowStaging, func(i int) (string, bool) {
		return files[i].Path, files[i].Staged
	})
	if clean {
		return files
	}
	out := make([]ChangeFile, len(indices))
	for i, idx := range indices {
		out[i] = files[idx]
	}
	return out
}

func duplicateStagedPaths(files []ChangeFile, allowStaging bool) map[string]bool {
	return threadcore.DuplicateStagedPaths(len(files), allowStaging, func(i int) (string, bool) {
		return files[i].Path, files[i].Staged
	})
}

func changeFileKey(file ChangeFile, allowStaging bool, dupPaths map[string]bool) threadcore.ChangeEntryKey {
	return threadcore.ChangeEntryKeyOf(file.Path, file.Staged, allowStaging, dupPaths)
}

func isNoiseChangeFile(file ChangeFile) bool {
	baseName, _ := pathcore.SplitDisplayPath(file.Path)
	return threadcore.IsNoiseChangeName(baseName, file.IsGenerated)
}
