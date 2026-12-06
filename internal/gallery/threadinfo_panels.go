package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

type threadInfoGitModel struct {
	State      threadpanel.GitState
	BaseBranch string
	Wide       bool
	Feedback   string
	Now        time.Time
}

func (m *threadInfoGitModel) init() {
	if m.BaseBranch == "" {
		m.BaseBranch = "main"
	}
	if m.Now.IsZero() {
		m.Now = threadInfoSampleNow()
	}
	if m.State.SelectedSHA == "" && len(threadInfoCommits) > 0 {
		m.State.SelectedSHA = threadInfoCommits[0].SHA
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
			files = append(files, threadpanel.GitCommitFile{Path: f.Path, Added: f.Added, Deleted: f.Deleted})
		}
		if i == 0 {
			files = append(files,
				threadpanel.GitCommitFile{Path: "internal/review/state/store.go", Added: 46, Deleted: 8},
				threadpanel.GitCommitFile{Path: "docs/review.md", Added: 58, Deleted: 12},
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

	msgEmpty := strings.TrimSpace(m.State.CommitMessage) == ""
	primary := threadpanel.GitPrimaryAction{
		ID:       "commit",
		Label:    t("GitActionCommit"),
		Disabled: msgEmpty,
	}
	if msgEmpty {
		primary.DisabledReason = t("GitDisabledHint")
	}

	return threadpanel.GitData{
		Branch:     "feature/review-markers",
		BaseBranch: m.BaseBranch,
		BaseOptions: []threadpanel.GitBranchOption{
			{ID: "main", Label: "main", Meta: threadInfoComparison.Revision},
			{ID: "origin/main", Label: "origin/main", Meta: threadInfoComparison.Revision},
		},
		SyncState:     threadpanel.GitSyncAheadBehind,
		Ahead:         len(commits),
		Behind:        threadInfoComparison.Behind,
		ChangedCount:  len(threadInfoWorkingFiles) + 1,
		AddedLines:    42,
		DeletedLines:  9,
		ShowCommitBox: true,
		PrimaryAction: primary,
		MenuActions: []threadpanel.GitMenuAction{
			{ID: "push", Label: t("GitActionPush")},
			{ID: "fetch", Label: t("GitActionFetch")},
			{ID: "pull", Label: t("GitActionPull")},
			{ID: "stash", Label: t("GitActionStash")},
			{ID: "discard", Label: t("GitActionDiscard"), Danger: true},
		},
		Commits: commits,
		Now:     m.Now,
	}
}

func renderThreadInfoGitPanel(c *ui.Context, m *threadInfoGitModel, width, height float32) ui.Element {
	data := m.data(c.Locale())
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
					m.Feedback = id + ": " + strings.TrimSpace(message)
					m.State.CommitMessage = ""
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
			})
		})
}

type threadInfoChangesModel struct {
	State     threadpanel.ChangesState
	Scope     threadpanel.ChangeScope
	Files     []threadpanel.ChangeFile
	RevisionN int
	Wide      bool
	Feedback  string
	inited    bool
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
			Path: "internal/review/state/store.go", Revision: "rev-1", Staged: false, Added: 9, Deleted: 2, Language: "go",
			OldText: "package state\n\ntype Store struct {\n\tviewed map[string]bool\n}\n\nfunc (s *Store) IsViewed(path string) bool {\n\treturn s.viewed[path]\n}\n",
			NewText: "package state\n\ntype Store struct {\n\tviewed map[string]string\n}\n\n// IsViewed returns true only while the recorded revision still matches.\nfunc (s *Store) IsViewed(path, rev string) bool {\n\tif rev == \"\" {\n\t\treturn false\n\t}\n\treturn s.viewed[path] == rev\n}\n",
		},
		{
			Path: "internal/review/tests/keyboard_test.go", Revision: "rev-1", Staged: false, IsTest: true, Added: 16, Deleted: 0, Language: "go",
			OldText: "package review_test\n\nimport \"testing\"\n\nfunc TestFocusOrder(t *testing.T) {}\n",
			NewText: "package review_test\n\nimport \"testing\"\n\nfunc TestFocusOrder(t *testing.T) {\n\t// Verify Viewed checkbox toggle preserves active tree row focus.\n\tstate := newFixture()\n\tstate.ToggleViewed(\"internal/review/view.go\", \"rev-1\")\n\tif !state.TreeFocused() {\n\t\tt.Fatal(\"tree lost focus after toggle\")\n\t}\n}\n",
		},
		{
			Path: "docs/review.md", Revision: "rev-1", Staged: false, Added: 6, Deleted: 3, Language: "markdown",
			OldText: "# Review Workflow\n\nViewed markers stay checked across edits.\n",
			NewText: "# Review Workflow\n\nViewed markers bind to each file's revision token.\nWhen the working tree updates a file, its marker resets automatically.\n",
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

func (m *threadInfoChangesModel) data(locale string) threadpanel.ChangesData {
	m.init()
	t := func(key string) string { return threadInfoText(locale, key) }
	return threadpanel.ChangesData{
		Scope:        m.Scope,
		BaseLabel:    "main",
		Files:        m.Files,
		AllowStaging: m.Scope == threadpanel.ChangeScopeUncommitted,
		Notes: []threadpanel.ChangeReviewNote{
			{ID: "n1", Path: "internal/review/view.go", Line: 4, Body: t("ChangesNote1")},
			{ID: "n2", Path: "internal/review/tests/keyboard_test.go", Line: 7, Body: t("ChangesNote2")},
		},
	}
}

func renderThreadInfoChangesPanel(c *ui.Context, m *threadInfoChangesModel, width, height float32) ui.Element {
	data := m.data(c.Locale())
	return ui.Column(c).Width(width).Height(height).MinWidth(0).
		Background(theme.TokensOf(c).Surface.Canvas).
		Border(1, c.Theme().Border.Alpha(.5)).Radius(theme.TokensOf(c).Radius.Card).Clip().
		Children(func() {
			threadpanel.ChangesPanel(c, &m.State, data, threadpanel.ChangesOptions{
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
					m.Feedback = "revert " + p
				},
				OnViewedChange: func(p, rev string, viewed bool) {
					m.Feedback = fmt.Sprintf("viewed=%v (%s@%s)", viewed, p, rev)
				},
				OnSendNotes: func(notes []threadpanel.ChangeReviewNote) {
					m.Feedback = fmt.Sprintf("sent %d notes", len(notes))
				},
				OnOpenInWorkspace: func(p string) {
					m.Feedback = "open " + p
				},
			})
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
						Content:   "# Review Markers v2\n\nRevision-bound viewed state for desktop review panels.\n\n## Guarantees\n\n- **Revision binding**: marks reset automatically when file content changes.\n- **Keyboard focus**: toggling `Viewed` retains tree selection.\n- **Adaptive layout**: switches to split diff at `>= 760` DIP.\n",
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
			ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
				checkbox.Checkbox(c, &m.Wide, checkbox.Options{Label: threadInfoText(c.Locale(), "WidePanel")})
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
    OnSelectBase:    selectBase,
    OnPrimaryAction: runGitAction,
    OnMenuAction:    runMenuAction,
    OnOpenChanges:   openChangesPanel,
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
