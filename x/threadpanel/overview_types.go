package threadpanel

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/x/session"
)

// OverviewSelectOption describes one selectable choice in an Overview metadata
// picker such as parent session, notification preference, or comparison base.
type OverviewSelectOption struct {
	// ID is the stable option identifier stored on OverviewState.
	ID string
	// Label is the display text shown in the trigger and popup; ID is used when empty.
	Label string
}

// OverviewAutomation describes one scheduled or recurring automation attached
// to the session.
type OverviewAutomation struct {
	// ID uniquely identifies the automation row.
	ID string
	// Title is the primary automation label.
	Title string
	// Schedule is secondary context such as the next run time.
	Schedule string
}

// OverviewFork describes one forked session related to the current session.
type OverviewFork struct {
	// ID uniquely identifies the forked session row.
	ID string
	// Title is the forked session display title.
	Title string
	// UpdatedAt records when the fork was last updated.
	UpdatedAt time.Time
}

// OverviewCollaborator describes one node in the session collaboration tree.
// Rows follow the shared slim collaboration grammar: leading provider/fallback
// icon, title (plus optional worktree badge and collapsed descendant count),
// active-only elapsed duration, trailing quiet completion check or status dot
// (zero unread state), and a slow left-opening hover card when secondary
// metadata is supplied.
type OverviewCollaborator struct {
	// ID uniquely identifies the collaborating session.
	ID string
	// ParentID references the parent collaborator ID, or empty for root nodes.
	ParentID string
	// Title is the collaborator display title.
	Title string
	// ProviderIcon optionally supplies a brand/provider glyph shown at the row
	// leading slot. When nil, Overview chooses a fallback icon from Relation and Runtime.
	ProviderIcon *ui.SVG
	// Tone selects the shared session status dot tone (session.Unread is normalized to idle).
	Tone session.Tone
	// QueuePaused indicates queued follow-ups are paused while active work runs.
	QueuePaused bool
	// Completed marks a settled collaborator; non-error completed rows render a
	// quiet trailing CircleCheck and omit inline Duration.
	Completed bool
	// Duration is an optional active-only elapsed time readout (for example "1m 12s").
	Duration string
	// TotalDuration is an optional total execution duration surfaced in the hover card.
	TotalDuration string
	// Relation classifies this collaborator (child session, subagent, sibling, etc.).
	Relation session.CollabRelation
	// Subscription reports whether the host session subscribes to updates.
	Subscription session.CollabSubscription
	// DeliveryMode reports how subscribed updates are delivered.
	DeliveryMode session.CollabDeliveryMode
	// Origin records whether the session was freshly started or forked.
	Origin session.CollabOrigin
	// Runtime records the underlying execution runtime for hover-card metadata.
	Runtime session.RuntimeKind
	// Worktree optionally shows a compact branch/worktree badge on the main row
	// and inside the hover card.
	Worktree string
	// Summary is an optional brief status snippet shown inside the hover card.
	Summary string
	// UpdatedText is an optional formatted timestamp footer shown inside the hover card.
	UpdatedText string
	// DefaultOpen expands this collaborator's children on initial mount when true.
	DefaultOpen bool
}

// OverviewData holds the immutable per-frame snapshot rendered by Overview.
// Callers own all session, Git, and artifact reads; Overview performs no I/O.
type OverviewData struct {
	// Metadata adds host-supplied rows after the standard fields. Use unique
	// IDs distinct from the standard rows. The slice is read-only.
	Metadata []descriptions.DescriptionItem
	// ParentOptions lists selectable parent session choices. When empty, the
	// parent row is omitted. An option with ID "none" renders muted and hides
	// parent notification settings when selected.
	ParentOptions []OverviewSelectOption
	// NotifyOptions lists parent notification choices shown when a non-empty,
	// non-"none" parent is selected. When empty, localized default options
	// ("changes" and "off") are offered.
	NotifyOptions []OverviewSelectOption
	// Project is the project or workspace display name.
	Project string
	// Environment describes the execution environment (for example, "Worktree").
	Environment string
	// Machine identifies the host or runner name.
	Machine string
	// Directory is the full working directory path shown with a copy action.
	Directory string
	// RootPath optionally supplies the file-tree root path; Directory is used when empty.
	RootPath string
	// Branch is the checked-out branch name shown with a copy action.
	Branch string
	// BaseOptions lists selectable comparison base references. When empty, the
	// comparison base picker is omitted.
	BaseOptions []OverviewSelectOption
	// BaseRevision is an optional short commit hash shown in the Git status tooltip.
	BaseRevision string
	// Ahead is the number of commits ahead of the comparison base.
	Ahead int
	// Behind is the number of commits behind the comparison base.
	Behind int
	// PullRequest optionally displays pull request summary text when non-empty.
	PullRequest string
	// Automations lists optional scheduled automations attached to the session.
	Automations []OverviewAutomation
	// Collaborators lists the session collaboration hierarchy.
	Collaborators []OverviewCollaborator
	// CurrentCollaboratorID highlights the host-confirmed active session row when non-empty.
	CurrentCollaboratorID string
	// Forks lists optional forked sessions shown under the Git group.
	Forks []OverviewFork
	// Commits lists recent commits ahead of the comparison base. When both
	// Commits and CommittedFiles are empty and either Ahead > 0 or neither
	// BaseRevision nor BaseOptions is set, Overview treats commits as
	// unavailable and omits the count.
	Commits []GitCommit
	// CommittedFiles lists files changed across the comparison range.
	CommittedFiles []GitCommitFile
	// UncommittedFiles lists optional working-tree changed files.
	UncommittedFiles []GitCommitFile
	// Artifacts lists deliverables produced during the session.
	Artifacts []Artifact
	// Now is the caller-owned reference clock for relative timestamps and dates.
	Now time.Time
}

// OverviewState holds caller-owned interactive state for one mounted Overview
// panel. Its zero value is ready to use; keep one instance per panel and window.
type OverviewState struct {
	pendingSearch *ui.Element
	panelUpdates
	// Parent holds the selected parent option ID.
	Parent string
	// ParentQuery holds the live search query inside the parent picker.
	ParentQuery string
	// Notify holds the selected parent notification option ID.
	Notify string
	// Base holds the selected comparison base reference ID.
	Base string
	// BaseQuery holds the live search query inside the comparison base picker.
	BaseQuery string
	// Scroll retains the panel vertical scroll state.
	Scroll *ui.ScrollState
	// Open maps section IDs ("collaboration", "commits", "files", "artifacts",
	// "automations", "forks", "uncommitted") to disclosure flags.
	Open map[string]*bool
	// Expanded tracks whether bounded list sections ("commits", "artifacts", etc.)
	// are expanded past their preview limit.
	Expanded map[string]bool
	// FilesExpanded tracks whether the committed file tree is expanded past its
	// viewport-fit item quota.
	FilesExpanded map[string]bool
	// Selected maps section IDs to the selected item ID or tree cursor path, including directories.
	Selected map[string]string
	// CollaborationOpen maps collaborator IDs to unfiltered tree disclosure flags.
	CollaborationOpen map[string]*bool
	// CollaborationFilterOpen maps collaborator IDs to search-filtered disclosure flags.
	CollaborationFilterOpen map[string]*bool
	// CollaborationSearch toggles the inline collaboration search bar.
	CollaborationSearch bool
	// CollaborationQuery holds the inline collaboration search text.
	CollaborationQuery string
	// CollaborationSelected tracks the focused collaborator ID in the tree.
	CollaborationSelected string
	// CollaborationRequested records the most recently requested collaborator ID.
	CollaborationRequested string
	// ArtifactVersions maps Artifact.ID to the chosen ArtifactRevision.ID.
	ArtifactVersions map[string]string
	// ArtifactSearch toggles the inline artifact search bar.
	ArtifactSearch bool
	// ArtifactQuery holds the inline artifact search text.
	ArtifactQuery string
	// ArtifactSelected tracks the selected artifact ID in the overview list.
	ArtifactSelected string

	lists                 map[string]*list.State
	fileTrees             map[string]*overviewFileTree
	fileTreeRoot          string
	hasFileTreeRoot       bool
	fileTreeGen           uint64
	artifactList          list.State
	artifactVersionRev    uint64
	artifactPopovers      map[string]*overviewArtifactPopover
	collabFilterKey       string
	collabReveal          string
	collabQueryField      ui.Element
	collabSearchButton    ui.Element
	artQueryField         ui.Element
	artSearchButton       ui.Element
	userToggled           map[string]bool
	lastOpen              map[string]bool
	autoCommitsLimit      int
	autoFilesLimit        int
	autoArtifactsLimit    int
	viewportHandle        ui.Element
	metaLabelWidthCache   textmeasure.Table
	collabTitleWidthCache textmeasure.Table
	timestampWidthCache   textmeasure.Table
}

// OverviewOptions configures presentation and callbacks for Overview.
// Its zero value is safe for standalone card rendering. Configure reduced
// motion via theme.WithReducedMotion or motion.Adopt.
type OverviewOptions struct {
	// FitViewport adapts Commits, Files changed, and Artifacts in sync to fit
	// within the container height on initial load until the user explicitly
	// toggles or expands a section.
	FitViewport bool
	// OnParentChange is called after the user selects a new parent option.
	OnParentChange func(id string)
	// OnNotifyChange is called after the user changes parent notification mode.
	OnNotifyChange func(id string)
	// OnBaseChange is called after the user selects a new comparison base ref.
	OnBaseChange func(ref string)
	// OnOpenSession is called when the user activates a collaborator row.
	OnOpenSession func(id string)
	// OnSelectCommit is called when the user selects a commit row.
	OnSelectCommit func(sha string)
	// OnSelectFile is called when the user selects a changed file row.
	OnSelectFile func(path string)
	// OnOpenArtifact is called when the user activates an artifact row and a
	// dedicated artifact reader is available; when nil, activating a row opens
	// the inline artifact version popover instead.
	OnOpenArtifact func(id, version string)
	// OnOpenCollaboration replaces inline collaboration search with a drill-down
	// button that opens a dedicated collaboration view when non-nil.
	OnOpenCollaboration func()
	// OnOpenGit adds a drill-down button on the Commits section header when non-nil.
	OnOpenGit func()
	// OnOpenChanges adds a drill-down button on the Files changed section header when non-nil.
	OnOpenChanges func()
	// OnOpenArtifacts replaces inline artifact search with a drill-down button
	// that opens ArtifactsPanel when non-nil.
	OnOpenArtifacts func()
}

type overviewFileTree struct {
	rootPath   string
	gen        uint64
	state      filetree.State
	files      map[string]GitCommitFile
	counts     map[string]int
	snapshot   []GitCommitFile
	synced     bool
	syncedPath string
}

func (tree *overviewFileTree) selectedPath() string {
	if file, ok := tree.files[tree.state.Selected]; ok {
		return file.Path
	}
	if _, ok := tree.counts[tree.state.Selected]; ok {
		return strings.TrimPrefix(tree.state.Selected, overviewDirIDPrefix)
	}
	return ""
}

func (tree *overviewFileTree) syncSelection(state *OverviewState, id string) {
	want := state.Selected[id]
	if !tree.synced || want != tree.syncedPath {
		tree.setSelectedPath(want)
	}
	got := tree.selectedPath()
	if got == "" && tree.state.Selected != "" {
		tree.state.SetSelected("")
	}
	tree.synced = true
	tree.syncedPath = got
	state.selectItem(id, got)
}

func (tree *overviewFileTree) setSelectedPath(path string) {
	selected := ""
	if path != "" {
		if _, ok := tree.files[overviewFileIDPrefix+path]; ok {
			selected = overviewFileIDPrefix + path
		} else if _, ok := tree.counts[overviewDirIDPrefix+path]; ok {
			selected = overviewDirIDPrefix + path
		}
	}
	if tree.state.Selected != selected {
		tree.state.SetSelected(selected)
	}
}

type overviewArtifactPopover struct {
	open    bool
	focus   bool
	anchor  ui.Element
	version overviewArtifactVersion
	active  bool
}

// EnsureInitialized prepares internal maps on s and applies defaults from data
// without overwriting caller-set selections. Overview calls this automatically.
func (s *OverviewState) EnsureInitialized(data OverviewData) {
	if s.Open == nil {
		s.Open = make(map[string]*bool)
	}
	if s.Expanded == nil {
		s.Expanded = make(map[string]bool)
	}
	if s.FilesExpanded == nil {
		s.FilesExpanded = make(map[string]bool)
	}
	if s.Selected == nil {
		s.Selected = make(map[string]string)
	}
	if s.CollaborationOpen == nil {
		s.CollaborationOpen = make(map[string]*bool)
	}
	if s.CollaborationFilterOpen == nil {
		s.CollaborationFilterOpen = make(map[string]*bool)
	}
	if s.ArtifactVersions == nil {
		s.ArtifactVersions = make(map[string]string)
	}
	if s.lists == nil {
		s.lists = make(map[string]*list.State)
	}
	if s.fileTrees == nil {
		s.fileTrees = make(map[string]*overviewFileTree)
	}
	if s.artifactPopovers == nil {
		s.artifactPopovers = make(map[string]*overviewArtifactPopover)
	}
	if s.userToggled == nil {
		s.userToggled = make(map[string]bool)
	}
	if s.lastOpen == nil {
		s.lastOpen = make(map[string]bool)
	}
	if s.Parent == "" && len(data.ParentOptions) > 0 {
		s.Parent = data.ParentOptions[0].ID
	}
	if s.Notify == "" && s.Parent != "" && s.Parent != "none" {
		if len(data.NotifyOptions) > 0 {
			s.Notify = data.NotifyOptions[0].ID
		} else {
			s.Notify = "changes"
		}
	}
	if s.Base == "" && len(data.BaseOptions) > 0 {
		s.Base = data.BaseOptions[0].ID
	}
	for _, collab := range data.Collaborators {
		if collab.ID != "" && collab.DefaultOpen && s.CollaborationOpen[collab.ID] == nil {
			v := true
			s.CollaborationOpen[collab.ID] = &v
		}
	}
	for _, pop := range s.artifactPopovers {
		pop.active = false
	}
	for _, art := range data.Artifacts {
		if art.ID == "" {
			continue
		}
		pop := s.popoverFor(art.ID)
		pop.active = true
		version := overviewVersion(art, s.ArtifactVersions, pop.version.verIdx)
		if pop.version != version {
			pop.version = version
			s.artifactVersionRev++
		}
		if version.ver == "" {
			delete(s.ArtifactVersions, art.ID)
			pop.open, pop.focus = false, false
		} else if s.ArtifactVersions[art.ID] != version.ver {
			s.ArtifactVersions[art.ID] = version.ver
		}
	}
	for id, pop := range s.artifactPopovers {
		if !pop.active {
			pop.open, pop.focus = false, false
			delete(s.artifactPopovers, id)
		}
	}
}

func (s *OverviewState) selectItem(id, key string) {
	if s.Selected == nil {
		s.Selected = make(map[string]string)
	}
	s.Selected[id] = key
}

// RevealCollaborator expands the collaboration section and all ancestor branches
// of id, clears any active collaboration search filter, and focuses id on the
// next build without triggering OnOpenSession.
func (s *OverviewState) RevealCollaborator(collaborators []OverviewCollaborator, id string) {
	if s == nil || id == "" {
		return
	}
	defer s.Refresh()
	if s.Open == nil {
		s.Open = make(map[string]*bool)
	}
	if s.CollaborationOpen == nil {
		s.CollaborationOpen = make(map[string]*bool)
	}
	s.CollaborationQuery = ""
	s.CollaborationSearch = false
	s.collabReveal = id
	ancestors := threadcore.OverviewCollabAncestors(len(collaborators), func(i int) threadcore.OverviewCollabMeta {
		c := collaborators[i]
		return threadcore.OverviewCollabMeta{ID: c.ID, ParentID: c.ParentID, Title: c.Title}
	}, id)
	for _, parent := range ancestors {
		*s.collabDisclosure(parent, false) = true
	}
	if s.Open["collaboration"] == nil {
		v := true
		s.Open["collaboration"] = &v
	} else {
		*s.Open["collaboration"] = true
	}
}

// OpenArtifactDetails opens the inline version-details popover for artifact id
// and closes any other open artifact popovers on s.
func (s *OverviewState) OpenArtifactDetails(id string) {
	if s == nil {
		return
	}
	defer s.Refresh()
	if s.artifactPopovers == nil {
		s.artifactPopovers = make(map[string]*overviewArtifactPopover)
	}
	if id != "" && s.artifactPopovers[id] == nil {
		s.artifactPopovers[id] = &overviewArtifactPopover{}
	}
	for key, pop := range s.artifactPopovers {
		pop.open = key == id
		pop.focus = pop.open
	}
}

// ArtifactDetailsOpen reports whether the inline version-details popover for
// artifact id is currently open.
func (s *OverviewState) ArtifactDetailsOpen(id string) bool {
	if s == nil || s.artifactPopovers == nil {
		return false
	}
	pop := s.artifactPopovers[id]
	return pop != nil && pop.open
}

func (s *OverviewState) collabDisclosure(id string, filtered bool) *bool {
	slot := &s.CollaborationOpen
	if filtered {
		slot = &s.CollaborationFilterOpen
	}
	if *slot == nil {
		*slot = make(map[string]*bool)
	}
	flags := *slot
	if flags[id] == nil {
		flags[id] = new(filtered)
	}
	return flags[id]
}

func (s *OverviewState) ensureOpenFlag(id string, defaultOpen bool) *bool {
	if s.Open == nil {
		s.Open = make(map[string]*bool)
	}
	open := s.Open[id]
	if open == nil {
		v := defaultOpen
		s.Open[id] = &v
		open = &v
		s.lastOpen[id] = v
	}
	return open
}

func (s *OverviewState) popoverFor(id string) *overviewArtifactPopover {
	if s.artifactPopovers == nil {
		s.artifactPopovers = make(map[string]*overviewArtifactPopover)
	}
	pop := s.artifactPopovers[id]
	if pop == nil {
		pop = &overviewArtifactPopover{}
		s.artifactPopovers[id] = pop
	}
	return pop
}

// OverviewAutoLimits returns the current viewport-fit preview limits applied to
// Commits, Files changed, and Artifacts when OverviewOptions.FitViewport is set.
// A zero limit means no viewport-fit cap is active for that section.
func (s *OverviewState) OverviewAutoLimits() (commits, files, artifacts int) {
	if s == nil {
		return 0, 0, 0
	}
	return s.autoCommitsLimit, s.autoFilesLimit, s.autoArtifactsLimit
}

// UserToggledSection reports a manual override retained on this state.
// Expanding a preview records an override even without FitViewport. With
// FitViewport, changes to Open between updates also count, including host edits.
func (s *OverviewState) UserToggledSection(id string) bool {
	if s == nil {
		return false
	}
	return s.userToggled[id]
}

// Project the same path set for totals, viewport quotas and retained trees.
// Diff bodies belong to the commit reader and must not outlive its snapshot.
func overviewFiles(files, previous []GitCommitFile) []GitCommitFile {
	if len(files) == 0 {
		return nil
	}
	if len(files) == len(previous) {
		same := true
		for i, f := range files {
			p := previous[i]
			if p.Path != f.Path || p.Added != f.Added || p.Deleted != f.Deleted {
				same = false
				break
			}
		}
		if same {
			return previous
		}
	}
	seen := make(map[string]bool, len(files))
	out := make([]GitCommitFile, 0, len(files))
	for _, f := range files {
		if f.Path == "" || seen[f.Path] {
			continue
		}
		seen[f.Path] = true
		out = append(out, GitCommitFile{Path: f.Path, Added: f.Added, Deleted: f.Deleted})
	}
	return out
}
