package threadpanel

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/list"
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

// GitCommitFile describes one file modified by a commit and its line totals.
type GitCommitFile struct {
	// Path is the caller-supplied repository-relative file path.
	Path string
	// Added is the number of added lines observed for Path.
	Added uint64
	// Deleted is the number of deleted lines observed for Path.
	Deleted uint64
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

// GitPrimaryAction configures the single contextual primary button in the
// GitPanel action zone.
type GitPrimaryAction struct {
	// ID identifies the action emitted to GitOptions.OnPrimaryAction and is
	// deduplicated against GitData.MenuActions.
	ID string
	// Label is the visible primary button text. When empty, no primary button
	// is rendered.
	Label string
	// Disabled disables activation while preserving the button face.
	Disabled bool
	// DisabledReason is an optional inline caption displayed beneath the action
	// row when Disabled is true and Running is false.
	DisabledReason string
	// Running puts the primary button in a non-interactive busy state with a
	// traveling outline and displays elapsed time when RunningSince and
	// GitData.Now are both non-zero.
	Running bool
	// RunningSince records when the current running action began.
	RunningSince time.Time
}

// GitMenuAction describes one secondary action shown in the overflow menu.
type GitMenuAction struct {
	// ID identifies the action emitted to GitOptions.OnMenuAction. Any action
	// whose non-empty ID matches GitData.PrimaryAction.ID is omitted.
	ID string
	// Label is the visible menu item text. Empty labels are skipped.
	Label string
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
	// SyncWarning is an optional quiet warning note rendered beneath the
	// last-known sync summary.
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
	// PrimaryAction describes the single contextual primary button.
	PrimaryAction GitPrimaryAction
	// MenuActions supplies overflow actions; entries sharing PrimaryAction.ID
	// are automatically omitted.
	MenuActions []GitMenuAction
	// Commits is the linear list of commits displayed in the timeline rail.
	Commits []GitCommit
	// Now is the caller-supplied reference clock used to format relative commit
	// timestamps and running action elapsed duration.
	Now time.Time
}

// GitState holds caller-owned interactive state for one mounted GitPanel
// instance. Its zero value is ready to use and requires no Close call.
type GitState struct {
	// SelectedSHA identifies the currently inspected commit.
	SelectedSHA string
	// CommitMessage binds the commit message editor when ShowCommitBox is true.
	CommitMessage string
	// BaseQuery binds the search query of the comparison base picker.
	BaseQuery string
	// CommitsExpanded tracks whether a commit list exceeding six items is
	// expanded beyond its five-item preview window.
	CommitsExpanded bool
	// List retains native selection and focus state for the commit timeline rail.
	List list.State
	// Scroll retains the vertical scroll offset of the summary and commit pane.
	Scroll ui.ScrollState
	// DetailScroll retains the vertical scroll offset of the commit detail pane.
	DetailScroll ui.ScrollState
	// DetailOpen tracks narrow-mode drill-down into the selected commit detail.
	DetailOpen bool

	baseSelected string
	menuOpen     bool
}

// GitOptions configures layout mode, accessibility metadata, motion preference,
// and intent callbacks for GitPanel.
type GitOptions struct {
	// Width is the bounded container width in DIPs. Values at or above
	// WideSplitThreshold enable the side-by-side master-detail layout.
	Width float32
	// Label overrides the panel's accessible group name; defaults to the
	// localized Git title.
	Label string
	// ReduceMotion additionally disables optional motion for this panel.
	// System and window reduced-motion preferences are always respected.
	ReduceMotion bool
	// OnSelectBase fires when the user picks a different comparison base ID.
	OnSelectBase func(id string)
	// OnPrimaryAction fires when the primary button is clicked, supplying
	// PrimaryAction.ID and the current GitState.CommitMessage.
	OnPrimaryAction func(actionID, message string)
	// OnMenuAction fires when an enabled overflow menu action is chosen.
	OnMenuAction func(actionID string)
	// OnOpenChanges fires when the user activates the changed-files bridge row.
	OnOpenChanges func()
	// OnSelectCommit fires when commit selection changes to sha.
	OnSelectCommit func(sha string)
	// OnOpenCommitFile fires when the user activates a file path inside the
	// commit detail view.
	OnOpenCommitFile func(sha, path string)
}
