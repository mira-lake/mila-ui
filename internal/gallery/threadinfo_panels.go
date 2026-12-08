package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

type threadInfoGitModel struct {
	State      threadpanel.GitState
	BaseBranch string
	Scenario   string
	Files      []threadpanel.GitFileSelection
	Wide       bool
	Feedback   string
	Now        time.Time
	inited     bool
}

func (m *threadInfoGitModel) init() {
	if m.BaseBranch == "" {
		m.BaseBranch = "main"
	}
	if m.Scenario == "" {
		m.Scenario = "uncommitted"
	}
	if m.Now.IsZero() {
		m.Now = threadInfoSampleNow()
	}
	if !m.inited {
		m.inited = true
		m.Files = []threadpanel.GitFileSelection{
			{Path: "internal/review/view.go", Staged: true, Added: 14, Deleted: 4},
			{Path: "internal/review/scope.go", Staged: false, Added: 11, Deleted: 0},
			{Path: "internal/review/state/store.go", Staged: false, Added: 9, Deleted: 2},
			{Path: "docs/review.md", Staged: false, Added: 8, Deleted: 3},
		}
	}
	if m.State.SelectedSHA == "" && len(threadInfoCommits) > 0 {
		m.State.SelectedSHA = threadInfoCommits[0].SHA
	}
}

func (m *threadInfoGitModel) toggleCommitFile(filePath string, included bool) {
	for i := range m.Files {
		if m.Files[i].Path == filePath {
			m.Files[i].Staged = included
		}
	}
}

func (m *threadInfoGitModel) data(locale string) threadpanel.GitData {
	m.init()
	t := func(key string) string { return threadInfoText(locale, key) }

	commits := make([]threadpanel.GitCommit, 0, len(threadInfoCommits))
	for i, cm := range threadInfoCommits {
		var files []threadpanel.GitCommitFile
		if i < len(threadInfoCommittedFiles) {
			f := threadInfoCommittedFiles[i]
			cf := threadpanel.GitCommitFile{Path: f.Path, Added: f.Added, Deleted: f.Deleted}
			if i == 0 {
				cf.Language = "go"
				cf.OldText = "package review\n\nfunc MarkViewed(path string) bool {\n\tif path == \"\" {\n\t\treturn false\n\t}\n\treturn store.Set(path, true)\n}\n"
				cf.NewText = "package review\n\n// MarkViewed binds viewed status to the file's content revision.\nfunc MarkViewed(path, rev string) bool {\n\tif path == \"\" || rev == \"\" {\n\t\treturn false\n\t}\n\treturn store.SetRevision(path, rev)\n}\n"
			}
			files = append(files, cf)
		}
		if i == 0 {
			files = append(files,
				threadpanel.GitCommitFile{
					Path: "internal/review/state/store.go", Added: 46, Deleted: 8, Language: "go",
					OldText: "package state\n\ntype Store struct {\n\tviewed map[string]bool\n}\n",
					NewText: "package state\n\ntype Store struct {\n\tviewed map[string]string\n}\n",
				},
				threadpanel.GitCommitFile{
					Path: "docs/review.md", Added: 58, Deleted: 12, Language: "markdown",
					OldText: "# Review Workflow\n\nViewed markers stay checked across edits.\n",
					NewText: "# Review Workflow\n\nViewed markers bind to each file's revision token.\n",
				},
			)
		}
		commits = append(commits, threadpanel.GitCommit{
			SHA:       cm.SHA,
			Subject:   t(cm.Title),
			Author:    "Dev-01",
			Timestamp: m.Now.Add(-time.Duration(cm.Minutes) * time.Minute),
			Files:     files,
		})
	}

	var addedTotal, deletedTotal uint64
	for _, f := range m.Files {
		addedTotal += f.Added
		deletedTotal += f.Deleted
	}

	data := threadpanel.GitData{
		Branch:     "feature/review-markers",
		BaseBranch: m.BaseBranch,
		BaseOptions: []threadpanel.GitBranchOption{
			{ID: "main", Label: "main", Meta: threadInfoComparison.Revision},
			{ID: "origin/main", Label: "origin/main", Meta: threadInfoComparison.Revision},
		},
		Commits: commits,
		Now:     m.Now,
	}

	pushAction := threadpanel.GitMenuAction{ID: "push", Label: t("GitActionPush"), Command: "git push", Icon: icons.Upload()}
	fetchAction := threadpanel.GitMenuAction{ID: "fetch", Label: t("GitActionFetch"), Command: "git fetch", Icon: icons.RefreshCw()}
	pullAction := threadpanel.GitMenuAction{ID: "pull", Label: t("GitActionPull"), Command: "git pull", Icon: icons.Download()}
	stashAction := threadpanel.GitMenuAction{ID: "stash", Label: t("GitActionStash"), Command: "git stash", Icon: icons.Archive(), Section: 1}
	discardAction := threadpanel.GitMenuAction{
		ID:           "discard",
		Label:        t("GitActionDiscard"),
		Command:      "git checkout -- .",
		Icon:         icons.Trash2(),
		Danger:       true,
		Section:      2,
		HoldDuration: 600 * time.Millisecond,
	}

	switch m.Scenario {
	case "ahead":
		data.SyncState = threadpanel.GitSyncAheadBehind
		data.Ahead = len(commits)
		data.Behind = 0
		data.PrimaryAction = threadpanel.GitPrimaryAction{ID: "push", Label: t("GitActionPush")}
		data.SecondaryAction = &threadpanel.GitPrimaryAction{ID: "create-pr", Label: t("GitActionCreatePR")}
		pullAction.Disabled = true
		pullAction.Reason = t("GitReasonNoRemoteUpdates")
		stashAction.Disabled = true
		stashAction.Reason = t("GitReasonCleanTree")
		discardAction.Disabled = true
		discardAction.Reason = t("GitReasonCleanTree")
	case "behind":
		data.SyncState = threadpanel.GitSyncAheadBehind
		data.Ahead = 0
		data.Behind = 3
		data.PrimaryAction = threadpanel.GitPrimaryAction{ID: "pull", Label: t("GitActionPull")}
		pushAction.Disabled = true
		pushAction.Reason = t("GitReasonNoLocalCommits")
		stashAction.Disabled = true
		stashAction.Reason = t("GitReasonCleanTree")
		discardAction.Disabled = true
		discardAction.Reason = t("GitReasonCleanTree")
	case "conflict":
		data.SyncState = threadpanel.GitSyncConflict
		data.Ahead = len(commits)
		data.Behind = 2
		data.SyncWarning = t("GitConflictWarning")
		data.PrimaryAction = threadpanel.GitPrimaryAction{
			ID:             "continue-rebase",
			Label:          t("GitActionContinueRebase"),
			Disabled:       true,
			DisabledReason: t("GitConflictReason"),
		}
		data.SecondaryAction = &threadpanel.GitPrimaryAction{ID: "resolve-ai", Label: t("GitActionAskAIResolve")}
		pushAction.Disabled = true
		pushAction.Reason = t("GitReasonResolveConflict")
		pullAction.Disabled = true
		pullAction.Reason = t("GitReasonResolveConflict")
		stashAction.Disabled = true
		stashAction.Reason = t("GitReasonResolveConflict")
	case "synced":
		data.SyncState = threadpanel.GitSyncEven
		data.Ahead = 0
		data.Behind = 0
		data.Commits = nil
		pushAction.Disabled = true
		pushAction.Reason = t("GitReasonNoLocalCommits")
		pullAction.Disabled = true
		pullAction.Reason = t("GitReasonNoRemoteUpdates")
		stashAction.Disabled = true
		stashAction.Reason = t("GitReasonCleanTree")
		discardAction.Disabled = true
		discardAction.Reason = t("GitReasonCleanTree")
	default: // "uncommitted"
		msgEmpty := strings.TrimSpace(m.State.CommitMessage) == ""
		primary := threadpanel.GitPrimaryAction{
			ID:       "commit",
			Label:    t("GitActionCommit"),
			Disabled: msgEmpty,
		}
		if msgEmpty {
			primary.DisabledReason = t("GitDisabledHint")
		}
		data.SyncState = threadpanel.GitSyncAheadBehind
		data.Ahead = len(commits)
		data.Behind = threadInfoComparison.Behind
		data.ChangedCount = len(m.Files)
		data.AddedLines = addedTotal
		data.DeletedLines = deletedTotal
		data.ShowCommitBox = true
		data.CommitFiles = m.Files
		data.PrimaryAction = primary
	}
	data.MenuActions = []threadpanel.GitMenuAction{pushAction, fetchAction, pullAction, stashAction, discardAction}
	return data
}

func renderThreadInfoGitPanel(c *ui.Context, m *threadInfoGitModel, width, height float32) ui.Element {
	locale := c.Locale()
	data := m.data(locale)
	return ui.Column(c).Width(width).Height(height).MinWidth(0).
		Background(theme.TokensOf(c).Surface.Canvas).
		Border(1, c.Theme().Border.Alpha(.5)).Radius(theme.TokensOf(c).Radius.Card).Clip().
		Children(func() {
			threadpanel.GitPanel(c, &m.State, data, threadpanel.GitOptions{
				Width: width,
				OnSelectBase: func(ref string) {
					m.BaseBranch = ref
					m.Feedback = "base -> " + ref
				},
				OnPrimaryAction: func(id, message string) {
					trimmed := strings.TrimSpace(message)
					if trimmed != "" {
						m.Feedback = id + ": " + trimmed
					} else {
						m.Feedback = id
					}
					if id == "commit" {
						m.State.CommitMessage = ""
					}
				},
				OnSecondaryAction: func(id string) {
					m.Feedback = id
				},
				OnGenerateCommitMessage: func() {
					m.State.CommitMessage = threadInfoText(locale, "GitGeneratedMessage")
					m.Feedback = "generate-message"
				},
				OnToggleCommitFile: func(filePath string, included bool) {
					m.toggleCommitFile(filePath, included)
					m.Feedback = fmt.Sprintf("toggle %s=%v", filePath, included)
				},
				OnMenuAction: func(id string) {
					m.Feedback = id
				},
				OnOpenChanges: func() {
					m.Feedback = "open-changes"
				},
				OnOpenCommitFile: func(sha, p string) {
					short := sha
					if len(short) > 7 {
						short = short[:7]
					}
					m.Feedback = short + " · " + p
				},
				OnOpenCommitDiff: func(sha string) {
					short := sha
					if len(short) > 7 {
						short = short[:7]
					}
					m.Feedback = "open-diff · " + short
				},
			})
		})
}

type threadInfoChangesModel struct {
	State               threadpanel.ChangesState
	Prefs               threadpanel.ChangesPrefs
	Scope               threadpanel.ChangeScope
	Files               []threadpanel.ChangeFile
	Notes               []threadpanel.ChangeReviewNote
	NoteSeq             int
	RevisionN           int
	PendingDiscardPath  string
	DiscardDialogOpen   bool
	DiscardDialogScroll ui.ScrollState
	Wide                bool
	Feedback            string
	inited              bool
}

func (m *threadInfoChangesModel) init() {
	if m.inited {
		return
	}
	m.inited = true
	m.Scope = threadpanel.ChangeScopeUncommitted
	m.RevisionN = 1
	m.Files = []threadpanel.ChangeFile{
		{
			Path: "internal/review/view.go", Revision: "rev-1", Staged: true, Added: 14, Deleted: 4, Language: "go",
			OldText: "package review\n\nfunc MarkViewed(path string) bool {\n\tif path == \"\" {\n\t\treturn false\n\t}\n\treturn store.Set(path, true)\n}\n",
			NewText: "package review\n\n// MarkViewed binds viewed status to the file's content revision.\nfunc MarkViewed(path, rev string) bool {\n\tif path == \"\" || rev == \"\" {\n\t\treturn false\n\t}\n\treturn store.SetRevision(path, rev)\n}\n",
		},
		{
			Path: "internal/review/scope.go", Kind: threadpanel.ChangeFileAdded, Revision: "rev-1", Staged: false, Added: 11, Deleted: 0, Language: "go",
			OldText: "",
			NewText: "package review\n\n// ScopeSummary returns a concise comparison header for the active range.\nfunc ScopeSummary(base, head string) string {\n\tif base == \"\" || head == \"\" {\n\t\treturn base + head\n\t}\n\treturn base + \" → \" + head\n}\n",
		},
		{
			Path: "internal/review/state/store.go", Revision: "rev-1", Staged: false, Added: 9, Deleted: 2, Language: "go",
			OldText: "package state\n\ntype Store struct {\n\tviewed map[string]bool\n}\n\nfunc (s *Store) IsViewed(path string) bool {\n\treturn s.viewed[path]\n}\n",
			NewText: "package state\n\ntype Store struct {\n\tviewed map[string]string\n}\n\n// IsViewed returns true only while the recorded revision still matches.\nfunc (s *Store) IsViewed(path, rev string) bool {\n\tif rev == \"\" {\n\t\treturn false\n\t}\n\treturn s.viewed[path] == rev\n}\n",
		},
		{
			Path: "internal/review/tests/keyboard_test.go", Revision: "rev-1", Staged: false, IsTest: true, Added: 16, Deleted: 0, Language: "go",
			OldText: "package review_test\n\nimport \"testing\"\n\nfunc TestFocusOrder(t *testing.T) {}\n",
			NewText: "package review_test\n\nimport \"testing\"\n\nfunc TestFocusOrder(t *testing.T) {\n\t// Verify Viewed toggle preserves focus order.\n\tstate := newFixture()\n\tstate.ToggleViewed(\"internal/review/view.go\", \"rev-1\")\n\tif !state.TreeFocused() {\n\t\tt.Fatal(\"tree lost focus after toggle\")\n\t}\n}\n",
		},
		{
			Path: "docs/review.md", Revision: "rev-1", Staged: false, Added: 8, Deleted: 3, Language: "markdown",
			OldText: "# Review Workflow\n\nViewed markers stay checked across edits.\n",
			NewText: "# Review Workflow\n\nViewed markers bind to each file's revision token.\nWhen the working tree updates a file, its marker resets automatically.\n",
		},
		{
			Path: "go.sum", Revision: "rev-1", Staged: false, IsGenerated: true, Added: 2, Deleted: 1,
			OldText: "example.com/mod v1.0.0 h1:oldhash=\n",
			NewText: "example.com/mod v1.1.0 h1:newhash=\nexample.com/mod v1.1.0/go.mod h1:modhash=\n",
		},
	}
	m.State.SelectedPath = m.Files[0].Path
}

func (m *threadInfoChangesModel) bumpRevision() {
	m.init()
	m.RevisionN++
	rev := fmt.Sprintf("rev-%d", m.RevisionN)
	if len(m.Files) > 0 {
		m.Files[0].Revision = rev
	}
	m.Feedback = "revision -> " + rev
}

func (m *threadInfoChangesModel) setStaged(filePath string, staged bool) {
	for i := range m.Files {
		if m.Files[i].Path == filePath {
			m.Files[i].Staged = staged
		}
	}
}

func (m *threadInfoChangesModel) addNote(note threadpanel.ChangeReviewNote) {
	m.NoteSeq++
	if note.ID == "" {
		note.ID = fmt.Sprintf("note-%d", m.NoteSeq)
	}
	m.Notes = append(m.Notes, note)
	m.Feedback = fmt.Sprintf("added note %s (%s:%d)", note.ID, note.Path, note.Line)
}

func (m *threadInfoChangesModel) deleteNote(id string) {
	kept := m.Notes[:0]
	for _, n := range m.Notes {
		if n.ID != id {
			kept = append(kept, n)
		}
	}
	m.Notes = kept
	m.Feedback = "deleted note " + id
}

func (m *threadInfoChangesModel) discardFile(target string) {
	kept := make([]threadpanel.ChangeFile, 0, len(m.Files))
	for _, f := range m.Files {
		if f.Path != target {
			kept = append(kept, f)
		}
	}
	m.Files = kept
	if m.State.SelectedPath == target {
		if len(kept) > 0 {
			m.State.SelectedPath = kept[0].Path
		} else {
			m.State.SelectedPath = ""
		}
	}
	m.DiscardDialogOpen = false
	m.PendingDiscardPath = ""
	if target != "" {
		m.Feedback = "discarded " + target
	}
}

func (m *threadInfoChangesModel) data(locale string) threadpanel.ChangesData {
	m.init()
	headLabel := ""
	if m.Scope != threadpanel.ChangeScopeCommit {
		headLabel = threadInfoText(locale, "ChangesHeadWorktree")
	}
	return threadpanel.ChangesData{
		Scope:        m.Scope,
		BaseLabel:    "main",
		HeadLabel:    headLabel,
		Files:        m.Files,
		AllowStaging: m.Scope == threadpanel.ChangeScopeUncommitted,
		Notes:        m.Notes,
	}
}

func renderThreadInfoChangesPanel(c *ui.Context, m *threadInfoChangesModel, width, height float32) ui.Element {
	data := m.data(c.Locale())
	return ui.Column(c).Width(width).Height(height).MinWidth(0).
		Background(theme.TokensOf(c).Surface.Canvas).
		Border(1, c.Theme().Border.Alpha(.5)).Radius(theme.TokensOf(c).Radius.Card).Clip().
		Children(func() {
			threadpanel.ChangesPanel(c, &m.State, data, threadpanel.ChangesOptions{
				Prefs: &m.Prefs,
				OnPrefsChange: func(next threadpanel.ChangesPrefs) {
					m.Prefs = next
				},
				Width: width,
				OnScopeChange: func(scope threadpanel.ChangeScope) {
					m.Scope = scope
					m.Feedback = "scope -> " + string(scope)
				},
				OnStageFile: func(p string) {
					m.setStaged(p, true)
					m.Feedback = "stage " + p
				},
				OnUnstageFile: func(p string) {
					m.setStaged(p, false)
					m.Feedback = "unstage " + p
				},
				OnRevertFile: func(p string) {
					m.PendingDiscardPath = p
					m.DiscardDialogOpen = true
				},
				OnViewedChange: func(p, rev string, viewed bool) {
					m.Feedback = fmt.Sprintf("viewed=%v (%s@%s)", viewed, p, rev)
				},
				OnAttachToChat: func(ref threadpanel.ChangeSelectionRef) {
					if ref.StartLine > 0 {
						m.Feedback = fmt.Sprintf("attach %s:L%d-L%d", ref.Path, ref.StartLine, ref.EndLine)
					} else {
						m.Feedback = "attach " + ref.Path
					}
				},
				OnAddNote: m.addNote,
				OnSendNoteNow: func(note threadpanel.ChangeReviewNote) {
					m.Feedback = fmt.Sprintf("sent note (%s:%d): %s", note.Path, note.Line, note.Body)
				},
				OnDeleteNote: m.deleteNote,
				OnSendNotes: func(notes []threadpanel.ChangeReviewNote) {
					m.Feedback = fmt.Sprintf("sent %d notes", len(notes))
					m.Notes = nil
				},
				OnOpenInWorkspace: func(p string) {
					m.Feedback = "open " + p
				},
			})
			c.Key("changes-discard-dialog")
			surface.AlertDialog(c, &m.DiscardDialogOpen, surface.DialogOptions{
				Title:       threadInfoText(c.Locale(), "ChangesDiscardTitle"),
				Description: fmt.Sprintf(threadInfoText(c.Locale(), "ChangesDiscardDesc"), m.PendingDiscardPath),
				Icon:        icons.TriangleAlert(),
				Width:       420,
			}, nil, func() {
				button.ActionGroup(c).Children(func() {
					c.Key("cancel")
					button.Button(c, threadInfoText(c.Locale(), "ChangesDiscardCancel"), button.Options{
						Style: button.Style{Variant: button.Neutral, Size: button.Small},
					}).AutoFocus().OnClick(func() {
						m.DiscardDialogOpen = false
						m.PendingDiscardPath = ""
					})
					c.Key("confirm")
					button.Button(c, threadInfoText(c.Locale(), "ChangesDiscardConfirm"), button.Options{
						Style: button.Style{Variant: button.Danger, Size: button.Small},
					}).OnClick(func() {
						m.discardFile(m.PendingDiscardPath)
					})
				})
			}, &m.DiscardDialogScroll)
		})
}

type threadInfoArtifactsModel struct {
	State    threadpanel.ArtifactsState
	Wide     bool
	Feedback string
	Now      time.Time
}

func (m *threadInfoArtifactsModel) init() {
	if m.Now.IsZero() {
		m.Now = threadInfoSampleNow()
	}
	if m.State.SelectedID == "" {
		m.State.SelectedID = "specification"
	}
}

func (m *threadInfoArtifactsModel) data(locale string) threadpanel.ArtifactsData {
	m.init()
	t := func(key string) string { return threadInfoText(locale, key) }
	return threadpanel.ArtifactsData{
		Now: m.Now,
		Items: []threadpanel.Artifact{
			{
				ID:           "specification",
				Title:        t("ArtifactSpecification"),
				Kind:         threadpanel.ArtifactKindDoc,
				SourceAgent:  t("ChildRevision"),
				SourceTurnID: "turn-14",
				TurnExcerpt:  t("ArtifactsTurnExcerpt"),
				SiblingIDs:   []string{"verification"},
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/review-spec-v1.md",
						SizeLabel: "4.2 KB",
						UpdatedAt: m.Now.Add(-52 * time.Minute),
						Content:   "# Review Markers v1\n\nInitial draft covering per-file checkboxes.\n\n- Stores viewed state by path only.\n- Resets on branch switch.\n",
					},
					{
						ID:        "2",
						Path:      "/workspace/atlas/deliverables/review-spec-v2.md",
						SizeLabel: "6.8 KB",
						UpdatedAt: m.Now.Add(-12 * time.Minute),
						Content:   "# Review Markers v2\n\nRevision-bound viewed state for desktop review panels.\n\n## Guarantees\n\n- **Revision binding**: marks reset automatically when file content changes.\n- **Keyboard focus**: toggling `Viewed` retains tree selection.\n- **Adaptive layout**: switches to split layout at `>= 520` DIP.\n",
					},
				},
			},
			{
				ID:           "keyboard-report",
				Title:        t("ArtifactKeyboard"),
				Kind:         threadpanel.ArtifactKindDoc,
				SourceAgent:  t("ChildKeyboard"),
				SourceTurnID: "turn-13",
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/keyboard-checklist.md",
						SizeLabel: "3.1 KB",
						UpdatedAt: m.Now.Add(-18 * time.Minute),
						Content:   "# Keyboard Checklist\n\n- Arrow keys navigate rows without prematurely opening detail views.\n- `Enter` opens the focused deliverable and `Escape` dismisses popovers.\n",
					},
				},
			},
			{
				ID:           "verification",
				Title:        t("ArtifactVerification"),
				Kind:         threadpanel.ArtifactKindData,
				SourceAgent:  t("TreeRegression"),
				SourceTurnID: "turn-14",
				TurnExcerpt:  t("ArtifactsTurnExcerpt"),
				SiblingIDs:   []string{"specification"},
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/review-verification.json",
						SizeLabel: "1.9 KB",
						UpdatedAt: m.Now.Add(-3 * time.Minute),
						Language:  "json",
						Content:   "{\n  \"suite\": \"threadpanel\",\n  \"themes\": [\"light\", \"dark\", \"black\"],\n  \"widths\": [340, 760],\n  \"passed\": 24,\n  \"failed\": 0\n}\n",
					},
				},
			},
			{
				ID:           "screenshots",
				Title:        t("ArtifactScreenshots"),
				Kind:         threadpanel.ArtifactKindImage,
				SourceAgent:  t("TreeVisual"),
				SourceTurnID: "turn-11",
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/review-screenshots.png",
						SizeLabel: "312 KB",
						UpdatedAt: m.Now.Add(-24 * time.Minute),
						Summary:   t("ArtifactsImageSummary"),
					},
				},
			},
			{
				ID:           "preview",
				Title:        t("ArtifactPreview"),
				Kind:         threadpanel.ArtifactKindPage,
				SourceTurnID: "turn-12",
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/review-markers.html",
						SizeLabel: "48 KB",
						UpdatedAt: m.Now.Add(-8 * time.Minute),
						Summary:   t("ArtifactsPageSummary"),
					},
				},
			},
		},
	}
}

func renderThreadInfoArtifactsPanel(c *ui.Context, m *threadInfoArtifactsModel, width, height float32) ui.Element {
	data := m.data(c.Locale())
	return ui.Column(c).Width(width).Height(height).MinWidth(0).
		Background(theme.TokensOf(c).Surface.Canvas).
		Border(1, c.Theme().Border.Alpha(.5)).Radius(theme.TokensOf(c).Radius.Card).Clip().
		Children(func() {
			threadpanel.ArtifactsPanel(c, &m.State, data, threadpanel.ArtifactsOptions{
				Width: width,
				OnOpenInWorkspace: func(id, filePath string) {
					m.Feedback = fmt.Sprintf("open %s (%s)", id, filePath)
				},
				OnJumpToTurn: func(id, turnID string) {
					m.Feedback = fmt.Sprintf("jump %s -> %s", id, turnID)
				},
				OnSelectVersion: func(id, revID string) {
					m.Feedback = fmt.Sprintf("%s -> v%s", id, revID)
				},
			})
		})
}

func (s *State) threadInfoGitModel() *threadInfoGitModel {
	if s.Browser.ModuleStageOnly {
		return &s.ThreadInfoGits[1]
	}
	return &s.ThreadInfoGits[0]
}

func (s *State) threadInfoChangesModel() *threadInfoChangesModel {
	if s.Browser.ModuleStageOnly {
		return &s.ThreadInfoChanges[1]
	}
	return &s.ThreadInfoChanges[0]
}

func (s *State) threadInfoArtifactsModel() *threadInfoArtifactsModel {
	if s.Browser.ModuleStageOnly {
		return &s.ThreadInfoArtifacts[1]
	}
	return &s.ThreadInfoArtifacts[0]
}

func (s *State) threadInfoGitDetail() documentDetail {
	m := s.threadInfoGitModel()
	stage := documentStage{
		ID:    "git-panel",
		Title: threadInfoText(s.locale, "GitTitle"),
		Preview: func(c *ui.Context, availWidth float32) {
			w := float32(360)
			if m.Wide {
				w = min(float32(780), max(float32(560), availWidth-24))
			}
			renderThreadInfoGitPanel(c, m, w, 620)
		},
		Settings: func(c *ui.Context) {
			m.init()
			locale := c.Locale()
			ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
				checkbox.Checkbox(c, &m.Wide, checkbox.Options{Label: threadInfoText(locale, "WidePanel")})
				c.Key("git-scenario")
				segmented.Segmented(c, &m.Scenario, []segmented.SegmentOption{
					{ID: "uncommitted", Label: threadInfoText(locale, "GitScenarioUncommitted")},
					{ID: "ahead", Label: threadInfoText(locale, "GitScenarioAhead")},
					{ID: "behind", Label: threadInfoText(locale, "GitScenarioBehind")},
					{ID: "conflict", Label: threadInfoText(locale, "GitScenarioConflict")},
					{ID: "synced", Label: threadInfoText(locale, "GitScenarioSynced")},
				}, segmented.Options{
					Label: threadInfoText(locale, "GitScenario"),
					Size:  button.Small,
				})
			})
		},
	}
	if m.Feedback != "" {
		stage.Feedback = func(c *ui.Context) {
			ui.Text(c, fmt.Sprintf(threadInfoText(c.Locale(), "GitFeedback"), m.Feedback)).
				FontSize(12).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus)
		}
	}
	return documentDetail{
		Stages: []documentStage{stage},
		Code: `c.Key("thread-git")
threadpanel.GitPanel(c, &state.Git, data, threadpanel.GitOptions{
    OnSelectBase:            selectBase,
    OnPrimaryAction:         runGitAction,
    OnSecondaryAction:       runSecondaryAction,
    OnGenerateCommitMessage: generateMessage,
    OnToggleCommitFile:      toggleCommitFile,
    OnMenuAction:            runMenuAction,
    OnOpenChanges:           openChangesPanel,
    OnOpenCommitDiff:        openCommitDiff,
})`,
	}
}

func (s *State) threadInfoChangesDetail() documentDetail {
	m := s.threadInfoChangesModel()
	stage := documentStage{
		ID:    "changes-panel",
		Title: threadInfoText(s.locale, "ChangesTitle"),
		Preview: func(c *ui.Context, availWidth float32) {
			w := float32(360)
			if m.Wide {
				w = min(float32(880), max(float32(560), availWidth-24))
			}
			renderThreadInfoChangesPanel(c, m, w, 620)
		},
		Settings: func(c *ui.Context) {
			ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
				checkbox.Checkbox(c, &m.Wide, checkbox.Options{Label: threadInfoText(c.Locale(), "WidePanel")})
				c.Key("bump-rev")
				button.Button(c, threadInfoText(c.Locale(), "ChangesBumpRevision"), button.Options{
					Style: button.Style{Size: button.Small},
				}).OnClick(m.bumpRevision)
			})
		},
	}
	if m.Feedback != "" {
		stage.Feedback = func(c *ui.Context) {
			ui.Text(c, fmt.Sprintf(threadInfoText(c.Locale(), "ChangesFeedback"), m.Feedback)).
				FontSize(12).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus)
		}
	}
	return documentDetail{
		Stages: []documentStage{stage},
		Code: `c.Key("thread-changes")
threadpanel.ChangesPanel(c, &state.Changes, data, threadpanel.ChangesOptions{
    Prefs:          &prefs.Changes,
    OnPrefsChange:  saveChangesPrefs,
    Width:          panelWidth,
    OnScopeChange:  setScope,
    OnStageFile:    stageFile,
    OnUnstageFile:  unstageFile,
    OnViewedChange: markViewed,
    OnSendNotes:    sendNotesToChat,
})`,
	}
}

func (s *State) threadInfoArtifactsDetail() documentDetail {
	m := s.threadInfoArtifactsModel()
	stage := documentStage{
		ID:    "artifacts-panel",
		Title: threadInfoText(s.locale, "ArtifactsTitle"),
		Preview: func(c *ui.Context, availWidth float32) {
			w := float32(360)
			if m.Wide {
				w = min(float32(780), max(float32(560), availWidth-24))
			}
			renderThreadInfoArtifactsPanel(c, m, w, 620)
		},
		Settings: func(c *ui.Context) {
			ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
				checkbox.Checkbox(c, &m.Wide, checkbox.Options{Label: threadInfoText(c.Locale(), "WidePanel")})
			})
		},
	}
	if m.Feedback != "" {
		stage.Feedback = func(c *ui.Context) {
			ui.Text(c, fmt.Sprintf(threadInfoText(c.Locale(), "ArtifactsFeedback"), m.Feedback)).
				FontSize(12).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus)
		}
	}
	return documentDetail{
		Stages: []documentStage{stage},
		Code: `c.Key("thread-artifacts")
threadpanel.ArtifactsPanel(c, &state.Artifacts, data, threadpanel.ArtifactsOptions{
    OnOpenInWorkspace: openArtifactFile,
    OnJumpToTurn:      jumpToTurn,
    OnSelectVersion:   selectArtifactVersion,
})`,
	}
}
