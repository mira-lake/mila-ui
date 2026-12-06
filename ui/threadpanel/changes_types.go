package threadpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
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

const changesEmptyRevisionSentinel = "*"

// ChangeFile describes one caller-supplied changed file entry and its optional diff texts.
type ChangeFile struct {
	// Path is the literal workspace-relative path for the changed file.
	Path string
	// Revision is the content or blob revision tag used to bind Viewed state.
	Revision string
	// Staged reports whether this entry belongs to the staged group when staging is allowed.
	Staged bool
	// IsTest reports whether this entry is a test file hidden when ChangesState.HideTests is true.
	IsTest bool
	// Added is the caller-observed added line count.
	Added uint64
	// Deleted is the caller-observed deleted line count.
	Deleted uint64
	// OldText is the optional baseline text displayed in the diff viewer when selected.
	OldText string
	// NewText is the optional updated text displayed in the diff viewer when selected.
	NewText string
	// Language is an optional syntax language name; when empty, syntax is inferred from Path.
	Language string
}

// ChangeReviewNote describes one caller-supplied review comment attached to a file and optional line.
type ChangeReviewNote struct {
	// ID uniquely identifies the review note within a snapshot.
	ID string
	// Path is the literal workspace-relative file path referenced by the note.
	Path string
	// Line is the optional 1-based line number in the updated text for jump navigation.
	Line int
	// Body is the caller-supplied comment text.
	Body string
}

// ChangesData supplies the read-only snapshot rendered by ChangesPanel.
type ChangesData struct {
	// Scope is the active comparison scope.
	Scope ChangeScope
	// ScopeOptions lists the selectable scopes; when empty, all four standard scopes are offered.
	ScopeOptions []ChangeScope
	// BaseLabel is the optional comparison base reference label shown for branch diffs.
	BaseLabel string
	// Files lists all changed file entries in the current scope.
	Files []ChangeFile
	// Notes lists review notes attached to the current changes snapshot.
	Notes []ChangeReviewNote
	// AllowStaging enables staged/unstaged section grouping and stage/unstage row actions.
	AllowStaging bool
}

// ChangesState retains caller-owned interactive state for one ChangesPanel instance.
// Its zero value is ready to use; keep one instance per mounted panel and window.
type ChangesState struct {
	// SelectedPath is the literal path of the currently selected file.
	SelectedPath string
	// FilterQuery is the case-insensitive path substring query entered in the search bar.
	FilterQuery string
	// ListMode switches the file browser between tree view (false) and flat list view (true).
	ListMode bool
	// TreeCollapsed hides the left file sidebar while in wide side-by-side layout.
	TreeCollapsed bool
	// HideTests hides entries whose ChangeFile.IsTest is true.
	HideTests bool
	// IgnoreWhitespace suppresses horizontal and trailing whitespace-only line differences in the diff view.
	IgnoreWhitespace bool
	// SplitModeOverride overrides wide diff layout: 0 is auto (Unified below 760 DIP, Split at 760 DIP and above), 1 forces Unified, and 2 forces Split in wide mode.
	SplitModeOverride int
	// DetailOpen opens the single-file drill-down diff view when in narrow layout.
	DetailOpen bool
	// NotesOpen controls whether the bottom review notes shelf is expanded.
	NotesOpen bool
	// ActiveNoteIndex tracks the 0-based active review note for header comment navigation.
	ActiveNoteIndex int
	// ViewedRevisions maps each viewed file path to the revision token marked viewed.
	ViewedRevisions map[string]string
	// StagedOpen controls disclosure of the Staged group; lazily initialized to true when nil.
	StagedOpen *bool
	// UnstagedOpen controls disclosure of the Changes (unstaged) group; lazily initialized to true when nil.
	UnstagedOpen *bool
	// DiffState retains the native diff viewer buffers, expansion, and scroll position for the selected file.
	DiffState editor.DiffState
	// Scroll retains scroll position for the diff container when vertical space is constrained.
	Scroll ui.ScrollState
	// ListScroll retains scroll position for the file list or sidebar container.
	ListScroll ui.ScrollState

	selectedStaged    bool
	hasSelectedStaged bool
	viewedEntries     map[changeViewedKey]string
	stagedTree        changesFileTree
	unstagedTree      changesFileTree
	stagedList        list.State
	unstagedList      list.State
	notesScroll       ui.ScrollState
	rootHandle        ui.Handle
	diffViewport      ui.Handle
	diffKey           changesDiffKey
	diffSynced        bool
	pendingScroll     bool
	pendingScrollPath string
	pendingScrollLine int
}

type changeViewedKey struct {
	path   string
	staged bool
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

// IsViewed reports whether path is marked viewed for revision.
// When revision is non-empty, it returns true only when ViewedRevisions[path] equals revision.
// When revision is empty, it returns true only when ViewedRevisions[path] equals the "*" sentinel.
func (s *ChangesState) IsViewed(path, revision string) bool {
	if s == nil || path == "" || s.ViewedRevisions == nil {
		return false
	}
	want := revision
	if want == "" {
		want = changesEmptyRevisionSentinel
	}
	return s.ViewedRevisions[path] == want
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
	token := revision
	if token == "" {
		token = changesEmptyRevisionSentinel
	}
	s.ViewedRevisions[path] = token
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

// ChangesOptions configures layout width, accessible labeling, motion reduction, and host callbacks for ChangesPanel.
type ChangesOptions struct {
	// Width is the panel width in DIPs; values at or above WideSplitThreshold use side-by-side layout.
	Width float32
	// Label overrides the accessible group label for the panel; defaults to the localized Changes title.
	Label string
	// ReduceMotion disables panel button and reveal transitions in addition to system reduced motion.
	ReduceMotion bool
	// OnScopeChange reports a user request to switch the comparison scope.
	OnScopeChange func(scope ChangeScope)
	// OnSelectFile reports when a user selects a file from the tree, list, or review-note navigation.
	OnSelectFile func(path string)
	// OnViewedChange reports when a user toggles a file's revision-bound viewed checkbox.
	OnViewedChange func(path, revision string, viewed bool)
	// OnStageFile reports a user request to stage an unstaged file when staging is allowed.
	OnStageFile func(path string)
	// OnUnstageFile reports a user request to unstage a staged file when staging is allowed.
	OnUnstageFile func(path string)
	// OnRevertFile reports a user request to revert a changed file.
	OnRevertFile func(path string)
	// OnOpenInWorkspace reports a user request to open the selected file in the main workspace tab.
	OnOpenInWorkspace func(path string)
	// OnSendNotes reports a user request to send the current review notes snapshot to chat.
	OnSendNotes func(notes []ChangeReviewNote)
}

type changesTreeSig struct {
	path    string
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

type changesDiffKey struct {
	path             string
	revision         string
	oldText          string
	newText          string
	language         string
	ignoreWhitespace bool
}
