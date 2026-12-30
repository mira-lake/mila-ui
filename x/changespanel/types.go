package changespanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Scope identifies the comparison range displayed by Panel.
type Scope string

const (
	// ScopeUncommitted selects uncommitted working-tree and index changes.
	ScopeUncommitted Scope = Scope(threadcore.ChangeScopeUncommitted)
	// ScopeBranch selects changes on the current branch relative to the base reference.
	ScopeBranch Scope = Scope(threadcore.ChangeScopeBranch)
	// ScopeTurn selects changes produced during the current conversation turn.
	ScopeTurn Scope = Scope(threadcore.ChangeScopeTurn)
	// ScopeCommit selects changes introduced by the currently selected commit.
	ScopeCommit Scope = Scope(threadcore.ChangeScopeCommit)
)

// FileKind classifies the type of modification represented by a File.
type FileKind uint8

const (
	// FileModified indicates an in-place text modification; it is the zero value.
	FileModified FileKind = iota
	// FileAdded indicates a newly created file.
	FileAdded
	// FileDeleted indicates a removed file.
	FileDeleted
	// FileRenamed indicates a moved or renamed file (OldPath holds the prior path).
	FileRenamed
	// FileBinary indicates a non-text binary file whose diff cannot be displayed inline.
	FileBinary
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
	changesInitialNoteHeight    float32 = 64
	changesDraftAnnHeight       float32 = 116
	changesDirIDPrefix                  = "dir:"
)

// File describes one caller-supplied changed file entry and its optional diff texts.
type File struct {
	// Path is the literal workspace-relative path for the changed file.
	Path string
	// OldPath is the previous workspace-relative path for renamed files.
	OldPath string
	// Kind classifies the change kind (modified, added, deleted, renamed, or binary).
	Kind FileKind
	// Revision is the content or blob revision tag used to bind Viewed state and
	// inline diff buffer caching. When non-empty, callers must update Revision
	// whenever OldText or NewText changes (even if byte lengths stay equal).
	Revision string
	// Staged reports whether this entry belongs to the staged group when staging is allowed.
	Staged bool
	// IsTest reports whether this entry is a test file hidden when Prefs.HideTests is true.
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

// SelectionRef identifies a file-level or line-range selection attached to chat.
type SelectionRef struct {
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

// ReviewNote describes one caller-supplied review comment attached to a file and optional line range.
type ReviewNote struct {
	// ID uniquely identifies the review note within a snapshot. Editable notes
	// require stable IDs unique across all scopes of the panel.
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
	// the staged (true) or unstaged (false) entry when Data.AllowStaging
	// is true. An anchored note follows an unchanged file moving between
	// staging groups when the path is unique on both snapshots.
	// A nil pointer preserves backwards-compatible path-only matching.
	Staged *bool
	// Revision is the File.Revision at annotation time. Panel supplies it on
	// add and send. For host notes an empty value uses the first observed
	// matching file, which may itself have no revision.
	Revision string
	// Snippet quotes the original selected lines on the indicated side.
	// Panel supplies up to 4096 UTF-8 bytes on add and send. Empty host
	// values use the first matching snapshot when available. File-level
	// notes and unavailable or blank selections have no excerpt.
	Snippet string
	// Body is the caller-supplied comment text.
	Body string
}

// Data supplies the read-only snapshot rendered by Panel.
type Data struct {
	// Scope is the active comparison scope.
	Scope Scope
	// ScopeOptions lists the selectable scopes; when empty, all four standard scopes are offered.
	ScopeOptions []Scope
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
	Files []File
	// Notes lists review notes attached to the current changes snapshot.
	Notes []ReviewNote
	// AllowStaging enables staged/unstaged section grouping and stage/unstage actions.
	AllowStaging bool
}

// State retains caller-owned interactive state for one Panel instance.
// Its zero value is ready to use. Never share a State between mounted panels or windows.
type State struct {
	updates panelchrome.Updates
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
	// The token "*" is reserved for empty revisions. Do not use it as a revision ID.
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

	fallbackPrefs        Prefs
	selectedStaged       bool
	hasSelectedStaged    bool
	reviewTracker        threadcore.ChangesReviewTracker
	diffEntries          map[threadcore.ChangeEntryKey]*changeDiffEntry
	diffPoolSeq          uint64
	lastScope            Scope
	hasLastScope         bool
	scopeMenuOpen        bool
	optionsMenuOpen      bool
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
	pendingScrollSource  threadcore.ChangeFileIdentity
	pendingScrollLine    int
	pendingScrollOld     bool
	source               *ui.Signal[*Data]
	noteSources          map[Scope]noteAnchors
	edit                 *noteEdit
	staleEdit            string
	pendingNotes         map[Scope]map[noteKey]pendingBody
	draft                *inlineDraft
	draftInputHandle     ui.Element
}

func changeFileMeta(data Data, file File) threadcore.ChangeFileMeta {
	scope := changesActiveScope(data)
	baseName, _ := pathcore.SplitDisplayPath(file.Path)
	return threadcore.ChangeFileMeta{
		RootPath:      data.RootPath,
		Scope:         threadcore.ChangeScope(scope),
		OldPath:       file.OldPath,
		Path:          file.Path,
		BaseName:      baseName,
		Kind:          threadcore.ChangeFileKind(file.Kind),
		Revision:      file.Revision,
		Staged:        file.Staged,
		IsTest:        file.IsTest,
		IsGenerated:   file.IsGenerated,
		Added:         file.Added,
		Deleted:       file.Deleted,
		LineCountHint: file.LineCount,
		ByteSizeHint:  file.ByteSize,
		OldText:       file.OldText,
		NewText:       file.NewText,
	}
}

func buildChangeIdentities(data Data, dupPaths map[string]bool) ([]threadcore.ChangeFileIdentity, map[threadcore.ChangeEntryKey]threadcore.ChangeFileIdentity) {
	if len(data.Files) == 0 {
		return nil, nil
	}
	identities := make([]threadcore.ChangeFileIdentity, len(data.Files))
	idByKey := make(map[threadcore.ChangeEntryKey]threadcore.ChangeFileIdentity, len(data.Files))
	for i, f := range data.Files {
		id := threadcore.MakeChangeFileIdentity(changeFileMeta(data, f), data.AllowStaging)
		identities[i] = id
		idByKey[changeFileKey(f, data.AllowStaging, dupPaths)] = id
	}
	return identities, idByKey
}

func fileMatchesIdentity(data Data, id threadcore.ChangeFileIdentity) bool {
	file, ok := findChangeFile(data.Files, id.Path, id.Staged, data.AllowStaging)
	return ok && threadcore.MakeChangeFileIdentity(changeFileMeta(data, file), data.AllowStaging) == id
}

type inlineDraft struct {
	threadcore.ChangeFileIdentity
	oldText, newText string
	fileKey          threadcore.ChangeEntryKey
	stale            bool
	side             editor.DiffSide
	start            int
	end              int
	text             string
	focusPending     bool
	fullContext      bool
	reveal           bool
	revealContext    bool
}

// Options configures layout width, persistent preferences, accessible
// labeling, and host callbacks for Panel.
// Disable the panel by chaining Element.Disabled on the returned element or an
// ancestor, and configure reduced motion via theme.WithReducedMotion or
// motion.Adopt.
type Options struct {
	// Prefs optionally supplies caller-owned persistent diff and file-index view
	// preferences. When nil, Panel uses an internal per-state fallback.
	Prefs *Prefs
	// OnPrefsChange reports updated persistent Prefs snapshots after user
	// view toggles and once on index splitter drag commit or reset.
	OnPrefsChange func(Prefs)
	// Width overrides the measured panel width in DIPs when finite and positive.
	Width float32
	// Label overrides the accessible group label for the panel; defaults to the localized Changes title.
	Label prop.Text
	// Expanded reports whether the enclosing host panel is currently expanded (drives the optional top-bar expand icon).
	Expanded prop.Bool
	// OnToggleExpand renders the optional top-bar expand/restore toggle button when non-nil.
	OnToggleExpand func()
	// OnScopeChange reports a user request to switch the comparison scope.
	OnScopeChange func(scope Scope)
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
	// a main workspace tab. It takes precedence over OnOpenInWorkspace for
	// sticky header buttons, file menus, file notices and index tree opens.
	OnOpenFileInTab func(path string)
	// OnOpenExternal reports a user request to reveal or open a file externally.
	OnOpenExternal func(path string)
	// OnAttachToChat reports a 1-click file or line-range attachment sent to chat.
	OnAttachToChat func(ref SelectionRef)
	// OnAddNote reports a new inline review note added to the review queue.
	OnAddNote func(note ReviewNote)
	// OnSendNoteNow reports a new inline review note sent directly to chat without queueing.
	OnSendNoteNow func(note ReviewNote)
	// OnEditNote reports a changed, nonblank body at most once per edit,
	// preserving whitespace. A nil callback or empty ID hides the pencil.
	// Done, Escape and Ctrl/Cmd+Enter finish the edit. It also finishes before
	// another edit or draft, hiding or folding the file, switching scopes,
	// unmounting, sending notes or copying all notes.
	//
	// Look up the ID across scopes. A programmatic switch can already have
	// selected another scope. Publish a fresh snapshot changing only Body,
	// preserving the ID, path, line range, side, staging and source metadata.
	// Until then the panel displays and sends the edited text. Repeating the
	// original body cannot signal rejection. To reject an edit, publish a
	// different body or remove the note before publishing it again.
	OnEditNote func(id, body string)
	// OnDeleteNote reports a user request to remove an existing saved review note by ID.
	OnDeleteNote func(id string)
	// OnSendNotes reports a user request to send the current review notes snapshot to chat.
	OnSendNotes func(notes []ReviewNote)
}

type changesFileTree struct {
	initialized bool
	locale      string
	state       filetree.State
	files       map[string]File
	counts      map[string]int
	snapshot    []threadcore.ChangesTreeSig
}

func makeChangesDiffKey(file File, ignoreWhitespace bool) threadcore.ChangesDiffKey {
	key := threadcore.MakeChangesDiffKey(file.Path, file.Revision, file.Language, ignoreWhitespace, file.OldText, file.NewText)
	key.OldText, key.NewText = file.OldText, file.NewText
	return key
}

type changeDiffEntry struct {
	key        threadcore.ChangeEntryKey
	source     threadcore.ChangeFileIdentity
	diffKey    threadcore.ChangesDiffKey
	synced     bool
	state      editor.DiffState
	savedNotes map[string]savedAnnotation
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

// Refresh publishes direct edits to retained State fields. Call Refresh on the
// UI thread.
func (s *State) Refresh() {
	if s == nil {
		return
	}
	s.updates.Refresh()
}

// IsViewed reports whether path is marked viewed for revision.
// When revision is non-empty, it returns true only when ViewedRevisions[path] equals revision.
// When revision is empty, it returns true only when ViewedRevisions[path] equals the "*" sentinel.
// The sentinel is reserved. Do not pass "*" as a literal revision ID.
func (s *State) IsViewed(path, revision string) bool {
	if s == nil {
		return false
	}
	return threadcore.IsViewed(s.ViewedRevisions, path, revision)
}

// SetViewed updates the revision-bound viewed mark for path.
// Passing viewed=false removes path from ViewedRevisions.
// Passing viewed=true records revision, or "*" when revision is empty.
// The token "*" is reserved. Do not pass it as a literal revision ID.
func (s *State) SetViewed(path, revision string, viewed bool) {
	if s == nil {
		return
	}
	defer s.Refresh()
	s.reviewTracker.SetViewed(&s.ViewedRevisions, path, revision, viewed)
}

// ReviewedCount returns how many entries in files are currently marked viewed for their revision.
func (s *State) ReviewedCount(files []File) int {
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
func (s *State) IsExpanded(path string) bool {
	if s == nil {
		return false
	}
	return threadcore.IsExpanded(s.Expanded, path)
}

// SetExpanded sets an explicit expand/collapse override for path and clears any
// automatic viewed-collapse marker for that path.
func (s *State) SetExpanded(path string, expanded bool) {
	if s == nil {
		return
	}
	defer s.Refresh()
	s.reviewTracker.SetExpanded(&s.Expanded, path, expanded)
}

// ExpandAll expands every non-empty file path in files.
func (s *State) ExpandAll(files []File) {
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
func (s *State) CollapseAll(files []File) {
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

func (s *State) ensureDefaults() {
	if s.StagedOpen == nil {
		open := true
		s.StagedOpen = &open
	}
	if s.UnstagedOpen == nil {
		open := true
		s.UnstagedOpen = &open
	}
}

func (s *State) isFileViewed(file File, allowStaging bool) bool {
	if s == nil {
		return false
	}
	return s.reviewTracker.IsFileViewed(s.ViewedRevisions, file.Path, file.Revision, allowStaging && file.Staged)
}

func (s *State) setFileViewed(file File, allowStaging, viewed bool) {
	if s == nil {
		return
	}
	s.reviewTracker.SetFileViewed(&s.ViewedRevisions, file.Path, file.Revision, allowStaging && file.Staged, viewed)
}

func (s *State) setEntryExpanded(fileKey threadcore.ChangeEntryKey, expanded, byViewed bool) {
	s.reviewTracker.SetEntryExpanded(&s.Expanded, fileKey, expanded, byViewed)
}

func resolveChangesIndexWidth(prefs *Prefs, panelWidth float32) (shown, minW, maxW float32) {
	pref := float32(0)
	if prefs != nil {
		pref = prefs.IndexWidth
	}
	return threadcore.ClampPaneWidth(pref, changesIndexWidth, changesIndexMinWidth, changesIndexMaxWidth, panelWidth, changesStreamMinWidth)
}

func (s *State) resolveEntryExpanded(fileKey threadcore.ChangeEntryKey) bool {
	return s.reviewTracker.ResolveEntryExpanded(s.Expanded, fileKey)
}

func (s *State) syncRevisions(data Data, identities []threadcore.ChangeFileIdentity, dupPaths map[string]bool) {
	s.reviewTracker.SyncRevisions(s.ViewedRevisions, &s.Expanded, len(data.Files), data.AllowStaging, dupPaths, func(i int) threadcore.ChangeFileMeta {
		return changeFileMeta(data, data.Files[i])
	}, func(i int) threadcore.ChangeFileIdentity {
		return identities[i]
	})
}

func (s *State) setShowFullFile(path string, full bool) {
	if path == "" {
		return
	}
	if !full {
		delete(s.ShowFullFile, path)
		if s.draft != nil && s.draft.Path == path {
			s.draft.revealContext = false
		}
		return
	}
	if s.ShowFullFile == nil {
		s.ShowFullFile = make(map[string]bool)
	}
	s.ShowFullFile[path] = true
}

func (s *State) isEntryLarge(fileKey threadcore.ChangeEntryKey, file File) bool {
	if s == nil {
		return (&threadcore.ChangesReviewTracker{}).IsEntryLarge(fileKey, file.Revision, file.LineCount, file.ByteSize, file.OldText, file.NewText)
	}
	return s.reviewTracker.IsEntryLarge(fileKey, file.Revision, file.LineCount, file.ByteSize, file.OldText, file.NewText)
}

func (s *State) acquireDiffEntry(key threadcore.ChangeEntryKey) *changeDiffEntry {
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
func (s *State) pruneSnapshotState(files []File, allowStaging bool, dupPaths map[string]bool, activeExpanded map[threadcore.ChangeEntryKey]bool) {
	if s == nil {
		return
	}
	if len(files) == 0 {
		for _, entry := range s.diffEntries {
			entry.detachDiffUI(nil)
		}
		clear(s.diffEntries)
		s.reviewTracker.PruneStale(nil, nil)
		s.cancelJump()
		return
	}
	liveKeys := make(map[threadcore.ChangeEntryKey]bool, len(files))
	liveEntryKeys := make(map[threadcore.ChangeEntryKey]bool, len(files))
	for i := range files {
		if files[i].Path == "" {
			continue
		}
		liveKeys[changeFileKey(files[i], allowStaging, dupPaths)] = true
		liveEntryKeys[threadcore.ChangeEntryKey{Path: files[i].Path, Staged: allowStaging && files[i].Staged}] = true
	}
	s.reviewTracker.PruneStale(liveKeys, liveEntryKeys)
	if (s.pendingJumpKey.Path != "" && !liveKeys[s.pendingJumpKey]) || (s.pendingScrollFileKey.Path != "" && !liveKeys[s.pendingScrollFileKey]) {
		s.cancelJump()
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

func dedupeChangeFiles(files []File, allowStaging bool) []File {
	indices, clean := threadcore.DedupeChangeFileIndices(len(files), allowStaging, func(i int) (string, bool) {
		return files[i].Path, files[i].Staged
	})
	if clean {
		return files
	}
	out := make([]File, len(indices))
	for i, idx := range indices {
		out[i] = files[idx]
	}
	return out
}

func duplicateStagedPaths(files []File, allowStaging bool) map[string]bool {
	return threadcore.DuplicateStagedPaths(len(files), allowStaging, func(i int) (string, bool) {
		return files[i].Path, files[i].Staged
	})
}

func changeFileKey(file File, allowStaging bool, dupPaths map[string]bool) threadcore.ChangeEntryKey {
	return threadcore.ChangeEntryKeyOf(file.Path, file.Staged, allowStaging, dupPaths)
}

func isNoiseChangeFile(file File) bool {
	baseName, _ := pathcore.SplitDisplayPath(file.Path)
	return threadcore.IsNoiseChangeName(baseName, file.IsGenerated)
}
