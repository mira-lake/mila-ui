package threadpanel

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// GitSyncState describes the caller-reported synchronization state between the
// active branch and its comparison base.
type GitSyncState uint8

const (
	// GitSyncEven indicates the active branch matches its comparison base.
	GitSyncEven GitSyncState = iota
	// GitSyncAheadBehind indicates the active branch diverges from its
	// comparison base by GitData.Ahead and GitData.Behind commits.
	GitSyncAheadBehind
	// GitSyncClean indicates the working tree has no uncommitted changes.
	GitSyncClean
	// GitSyncWarning indicates a non-fatal synchronization warning while
	// retaining the last-known status wording.
	GitSyncWarning
	// GitSyncConflict indicates conflicting changes that require resolution.
	GitSyncConflict
)

// GitBranchOption describes one selectable comparison base branch or ref.
type GitBranchOption struct {
	// ID is the unique, non-empty identifier emitted to GitOptions.OnSelectBase.
	ID string
	// Label is the visible choice label; ID is used when Label is empty.
	Label string
	// Group optionally clusters contiguous options under a nonselectable heading.
	Group string
	// Meta optionally renders quiet trailing text (such as a short revision) in
	// the picker popup.
	Meta string
	// Disabled marks the option unavailable for selection.
	Disabled bool
}

// GitFileSelection describes one uncommitted file shown inside the optional
// "Pick files to commit" disclosure within the GitPanel commit zone.
type GitFileSelection struct {
	// Path is the workspace-relative path of the changed file.
	Path string
	// Staged reports whether this file is currently included in the next commit.
	Staged bool
	// Added is the caller-observed added line count.
	Added uint64
	// Deleted is the caller-observed deleted line count.
	Deleted uint64
}

// GitCommitFile describes one file modified by a commit and its line totals.
// When OldText or NewText is non-empty, commit detail offers an inline diff
// quick-preview toggle for that file.
type GitCommitFile struct {
	// Path is the caller-supplied repository-relative file path.
	Path string
	// Added is the number of added lines observed for Path.
	Added uint64
	// Deleted is the number of deleted lines observed for Path.
	Deleted uint64
	// OldText is optional baseline text for inline quick-preview in commit detail.
	OldText string
	// NewText is optional updated text for inline quick-preview in commit detail.
	NewText string
	// Language is an optional syntax language name; when empty, syntax is inferred from Path.
	Language string
}

// GitCommit holds the read-only metadata and changed files for one commit.
type GitCommit struct {
	// SHA is the full commit object identifier.
	SHA string
	// ShortSHA is the abbreviated commit identifier; when empty, GitPanel
	// derives a 7-character prefix from SHA for display.
	ShortSHA string
	// Subject is the single-line commit summary.
	Subject string
	// Author is the caller-formatted commit author string.
	Author string
	// Timestamp is the commit timestamp in the viewer's preferred location.
	Timestamp time.Time
	// Files lists the files changed in this commit.
	Files []GitCommitFile
}

// GitPrimaryAction configures a contextual action button in the GitPanel
// action zone (used for both PrimaryAction and optional SecondaryAction).
type GitPrimaryAction struct {
	// ID identifies the action emitted to GitOptions.OnPrimaryAction (or
	// OnSecondaryAction) and, for PrimaryAction, is deduplicated against
	// GitData.MenuActions.
	ID string
	// Label is the visible button text. When empty, no button is rendered.
	Label string
	// Disabled disables activation while preserving the button face.
	Disabled bool
	// DisabledReason is an optional inline caption displayed beneath the action
	// row when Disabled is true and Running is false.
	DisabledReason string
	// Running puts the button in a non-interactive busy state with a traveling
	// outline and displays elapsed time when RunningSince and GitData.Now are
	// both non-zero.
	Running bool
	// RunningSince records when the current running action began.
	RunningSince time.Time
}

// GitMenuAction describes one secondary action shown in the ActionMenu overflow.
type GitMenuAction struct {
	// ID identifies the action emitted to GitOptions.OnMenuAction. Any action
	// whose non-empty ID matches GitData.PrimaryAction.ID is omitted.
	ID string
	// Label is the visible menu item text. Empty labels are skipped.
	Label string
	// Command is an optional subtle monospace command subtitle shown in ActionMenu
	// (for example "git push" or "git checkout -- .").
	Command string
	// Reason is an optional inline explanation displayed when Disabled is true.
	Reason string
	// HoldDuration opts this action into continuous hold-to-confirm inside
	// ActionMenu when positive (for example 600 * time.Millisecond for discard).
	HoldDuration time.Duration
	// Section groups related actions inside ActionMenu (0..3; destructive
	// actions typically use section 2 behind a divider).
	Section int
	// Icon is an optional leading SVG glyph displayed beside Label.
	Icon *ui.SVG
	// Danger styles the menu item with destructive text emphasis.
	Danger bool
	// Disabled keeps the menu item readable while blocking activation.
	Disabled bool
}

// GitData is the immutable per-frame snapshot rendered by GitPanel.
// Callers own all Git reads, clocks, and mutations; GitPanel performs no I/O.
type GitData struct {
	// Branch is the checked-out branch name or detached HEAD display label.
	Branch string
	// DetachedHeadDetail is optional tooltip text explaining a detached HEAD
	// state when non-empty.
	DetachedHeadDetail string
	// OnDefaultBranch hides the comparison base picker when true.
	OnDefaultBranch bool
	// BaseBranch is the active comparison base identifier shown in the picker
	// and sync phrasing.
	BaseBranch string
	// BaseOptions supplies selectable comparison base candidates. When empty,
	// the comparison base picker is hidden.
	BaseOptions []GitBranchOption
	// SyncState selects the plain-language synchronization summary.
	SyncState GitSyncState
	// Ahead is the commit count ahead of BaseBranch.
	Ahead int
	// Behind is the commit count behind BaseBranch.
	Behind int
	// SyncWarning is an optional warning or conflict callout rendered beneath
	// the last-known sync summary.
	SyncWarning string
	// ChangedCount is the number of uncommitted changed files. When positive
	// and GitOptions.OnOpenChanges is non-nil, the changes bridge row is shown.
	ChangedCount int
	// AddedLines is the total added line count for uncommitted changes.
	AddedLines uint64
	// DeletedLines is the total deleted line count for uncommitted changes.
	DeletedLines uint64
	// ShowCommitBox displays the commit message editor above the action row.
	ShowCommitBox bool
	// CommitFiles optionally lists uncommitted files for the default-collapsed
	// "Pick files to commit" disclosure inside the commit box.
	CommitFiles []GitFileSelection
	// ExternalPartialStaging indicates partial staging detected outside the UI,
	// expanding the file picker automatically with a calm explanatory note.
	ExternalPartialStaging bool
	// GeneratingCommitMessage puts the optional AI-generate button in a busy state.
	GeneratingCommitMessage bool
	// PrimaryAction describes the single contextual primary button.
	PrimaryAction GitPrimaryAction
	// SecondaryAction optionally renders a neutral secondary CTA beside PrimaryAction.
	SecondaryAction *GitPrimaryAction
	// MenuActions supplies overflow actions; entries sharing PrimaryAction.ID
	// are automatically omitted.
	MenuActions []GitMenuAction
	// Commits is the linear list of commits displayed in the timeline rail.
	// Reuse the immutable slice for working tree updates. Publish a new
	// slice when changing a commit or its files.
	Commits []GitCommit
	// Now is the caller-supplied reference clock used to format relative commit
	// timestamps and running action elapsed duration.
	Now time.Time
}

// GitState holds caller-owned interactive state for one mounted GitPanel
// instance. Its zero value is ready to use.
type GitState struct {
	panelUpdates
	// SelectedSHA identifies the currently inspected commit.
	SelectedSHA string
	// CommitMessage binds the commit message editor when ShowCommitBox is true.
	CommitMessage string
	// BaseQuery binds the search query of the comparison base picker.
	BaseQuery string
	// CommitsExpanded tracks whether a truncated commit list is expanded beyond
	// its preview or viewport-fitted window.
	CommitsExpanded bool
	// PickFilesOpen controls disclosure of the "Pick files to commit" list
	// inside the commit zone (default false unless opened or ExternalPartialStaging is true).
	PickFilesOpen bool
	// List retains native selection and focus state for the commit timeline rail.
	List list.State
	// Scroll retains the vertical scroll offset of the summary and commit pane.
	Scroll *ui.ScrollState
	// DetailScroll retains the vertical scroll offset of the commit detail pane.
	DetailScroll *ui.ScrollState
	// DetailOpen tracks narrow-mode drill-down into the selected commit detail.
	DetailOpen bool

	baseSelected      string
	actionMenu        menu.ActionMenuState
	viewportHandle    ui.Element
	commitsListHandle ui.Element
	autoCommitsLimit  int
	previewSHA        string
	previewFile       string
	previewKey        gitPreviewKey
	previewSynced     bool
	previewDiff       editor.DiffState
	relTimeWidthCache textmeasure.Table
	tnumMetrics       gitTnumMetricsCache
}

// Reset dismisses the Git actions menu and clears preview diff buffers and
// view handles while keeping GitState reusable across remounts. Safe on a nil
// receiver and idempotent.
func (s *GitState) Reset() {
	if s == nil {
		return
	}
	s.actionMenu.Dismiss()
	s.previewDiff = editor.DiffState{}
	s.previewKey = gitPreviewKey{}
	s.previewSynced = false
	s.previewSHA = ""
	s.previewFile = ""
	s.viewportHandle = ui.Element{}
	s.commitsListHandle = ui.Element{}
}

type gitTnumMetricsCache struct {
	valid      bool
	font       string
	size       float32
	locale     string
	zoom       float32
	digitWidth float32
	plusBase   float32
	minusBase  float32
}

// GitAutoCommitLimit returns the viewport-fitted commit row limit computed by
// the most recent GitPanel build when GitOptions.FitViewport is enabled, or 0
// when all commits fit without truncation.
func (s *GitState) GitAutoCommitLimit() int {
	if s == nil {
		return 0
	}
	return s.autoCommitsLimit
}

type gitPreviewKey struct {
	sha      string
	path     string
	oldText  string
	newText  string
	language string
}

// GitOptions configures layout mode, accessibility metadata, and intent
// callbacks for GitPanel. Configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type GitOptions struct {
	// Width is the bounded container width in DIPs. Values at or above
	// WideSplitThreshold enable the side-by-side master-detail layout.
	Width float32
	// Label overrides the panel's accessible group name; defaults to the
	// localized Git title.
	Label prop.Text
	// FitViewport sizes the commit list preview window to fill the remaining
	// panel viewport height before folding overflow behind a Show-more control.
	// When false, lists exceeding six commits fall back to the five-item preview.
	FitViewport bool
	// OnSelectBase fires when the user picks a different comparison base ID.
	OnSelectBase func(id string)
	// ValidateCommitMessage returns the reason that blocks the primary
	// action, or an empty string to allow it. It runs on committed text
	// when ShowCommitBox is true and the action is available.
	ValidateCommitMessage func(string) string
	// OnPrimaryAction fires when the primary button is clicked, supplying
	// PrimaryAction.ID and the current GitState.CommitMessage.
	OnPrimaryAction func(actionID, message string)
	// OnSecondaryAction fires when the optional SecondaryAction button is clicked.
	OnSecondaryAction func(actionID string)
	// OnGenerateCommitMessage renders a compact "AI Generate" button above the
	// commit textarea when non-nil and ShowCommitBox is true.
	OnGenerateCommitMessage func()
	// OnToggleCommitFile fires when a checkbox in "Pick files to commit" toggles.
	OnToggleCommitFile func(path string, included bool)
	// OnMenuAction fires when an enabled ActionMenu overflow action completes.
	OnMenuAction func(actionID string)
	// OnOpenChanges fires when the user activates the changed-files bridge row.
	OnOpenChanges func()
	// OnSelectCommit fires when commit selection changes to sha.
	OnSelectCommit func(sha string)
	// OnOpenCommitFile fires when the user activates a file row inside commit detail.
	OnOpenCommitFile func(sha, path string)
	// OnOpenCommitDiff renders an "Open full diff in Changes" button in commit
	// detail when non-nil and emits the inspected commit's SHA.
	OnOpenCommitDiff func(sha string)
}
