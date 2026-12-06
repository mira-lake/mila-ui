package workbench

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

type c1Panel uint8

const (
	c1PanelThreadInfo c1Panel = iota
	c1PanelGit
	c1PanelChanges
	c1PanelArtifacts
	c1PanelFiles
)

type c1PanelsState struct {
	initialized       bool
	now               time.Time
	baseBranch        string
	selectedCommitSHA string
	gitBehind         int
	gitSyncNote       string
	changesScope      threadpanel.ChangeScope
	changeFiles       []threadpanel.ChangeFile
	overview          threadpanel.OverviewState
	git               threadpanel.GitState
	changes           threadpanel.ChangesState
	artifacts         threadpanel.ArtifactsState
}

func (p *c1PanelsState) init() {
	if p.initialized {
		return
	}
	p.initialized = true
	p.now = time.Date(2026, 11, 14, 18, 0, 0, 0, time.FixedZone("UTC+8", 8*60*60))
	p.baseBranch = "main"
	p.gitBehind = 2
	p.changesScope = threadpanel.ChangeScopeUncommitted
	p.changeFiles = []threadpanel.ChangeFile{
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
			NewText: "package review_test\n\nimport \"testing\"\n\nfunc TestFocusOrder(t *testing.T) {\n\tstate := newFixture()\n\tstate.ToggleViewed(\"internal/review/view.go\", \"rev-1\")\n\tif !state.TreeFocused() {\n\t\tt.Fatal(\"tree lost focus after toggle\")\n\t}\n}\n",
		},
		{
			Path: "docs/review.md", Revision: "rev-1", Staged: false, Added: 6, Deleted: 3, Language: "markdown",
			OldText: "# Review Workflow\n\nViewed markers stay checked across edits.\n",
			NewText: "# Review Workflow\n\nViewed markers bind to each file's revision token.\nWhen the working tree updates a file, its marker resets automatically.\n",
		},
	}
	p.changes.SelectedPath = p.changeFiles[0].Path
	p.git.SelectedSHA = "b74e91a463197e9cc8f422b32ac083beb62cc841"
	p.selectedCommitSHA = p.git.SelectedSHA
	p.artifacts.SelectedID = "specification"
}

func (p *c1PanelsState) setFileStaged(path string, staged bool) {
	for i := range p.changeFiles {
		if p.changeFiles[i].Path == path {
			p.changeFiles[i].Staged = staged
		}
	}
}

func (p *c1PanelsState) commits(locale string) []threadpanel.GitCommit {
	return []threadpanel.GitCommit{
		{
			SHA:       "b74e91a463197e9cc8f422b32ac083beb62cc841",
			Subject:   wbText(locale, "在布局切换后保留文件审阅状态", "Preserve file review status across layout changes"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-3 * time.Minute),
			Files: []threadpanel.GitCommitFile{
				{Path: "internal/review/view.go", Added: 88, Deleted: 20},
				{Path: "internal/review/state/store.go", Added: 46, Deleted: 8},
				{Path: "docs/review.md", Added: 58, Deleted: 12},
			},
		},
		{
			SHA:       "c31d7f29b70df5015a1cffde3963cb9169ed4d02",
			Subject:   wbText(locale, "为已读标记增加键盘操作", "Add keyboard controls for review markers"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-12 * time.Minute),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/review/tests/keyboard_test.go", Added: 65, Deleted: 0}},
		},
		{
			SHA:       "a81e965d578adbf7933f6a259c59d98dbe3e6b5e",
			Subject:   wbText(locale, "按当前版本筛选已读文件", "Filter reviewed files by their current revision"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-28 * time.Minute),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/review/state/cache/filter.go", Added: 22, Deleted: 10}},
		},
		{
			SHA:       "8d9f1030ba725b94f9aefed869ca1e3802868f0e",
			Subject:   wbText(locale, "文件版本变化时重置已读标记", "Reset review markers when file revisions change"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-44 * time.Minute),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/review/state/revision.go", Added: 39, Deleted: 6}},
		},
		{
			SHA:       "5c4602fe654b54ad3e3a1c1c5c788c24ae80a221",
			Subject:   wbText(locale, "按 Worktree 保存审阅进度", "Save review progress per worktree"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-63 * time.Minute),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/review/state/store.go", Added: 31, Deleted: 4}},
		},
		{
			SHA:       "31c92a7b9acb048f36a263dff19a22217c23a730",
			Subject:   wbText(locale, "覆盖重命名与分支切换的回归场景", "Cover renames and branch switching"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-98 * time.Minute),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/review/tests/review_test.go", Added: 42, Deleted: 0}},
		},
		{
			SHA:       "f209acd40132ae6ceded123ba90bd91c3fc3c118",
			Subject:   wbText(locale, "建立文件审阅状态与版本模型", "Define file review state and revision ownership"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-143 * time.Minute),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/review/legacy.go", Added: 0, Deleted: 18}},
		},
	}
}

func (p *c1PanelsState) artifactsData(locale string) threadpanel.ArtifactsData {
	turnExcerpt := wbText(locale, "同步生成新版审阅规格书与键盘导航说明。", "Generated updated review specification and keyboard navigation notes.")
	return threadpanel.ArtifactsData{
		Now: p.now,
		Items: []threadpanel.Artifact{
			{
				ID:           "specification",
				Title:        wbText(locale, "审阅标记设计", "Review specification"),
				Kind:         threadpanel.ArtifactKindDoc,
				SourceAgent:  "revision",
				SourceTurnID: "turn-14",
				TurnExcerpt:  turnExcerpt,
				SiblingIDs:   []string{"verification"},
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/review-spec-v1.md",
						SizeLabel: "4.2 KB",
						UpdatedAt: p.now.Add(-52 * time.Minute),
						Content:   "# Review Markers v1\n\nInitial draft covering per-file checkboxes.\n\n- Stores viewed state by path only.\n- Resets on branch switch.\n",
					},
					{
						ID:        "2",
						Path:      "/workspace/atlas/deliverables/review-spec-v2.md",
						SizeLabel: "6.8 KB",
						UpdatedAt: p.now.Add(-12 * time.Minute),
						Content:   "# Review Markers v2\n\nRevision-bound viewed state for desktop review panels.\n\n## Guarantees\n\n- **Revision binding**: marks reset automatically when file content changes.\n- **Keyboard focus**: toggling `Viewed` retains tree selection.\n- **Adaptive layout**: switches to split diff at `>= 760` DIP.\n",
					},
				},
			},
			{
				ID:           "keyboard-report",
				Title:        wbText(locale, "键盘导航报告", "Keyboard navigation report"),
				Kind:         threadpanel.ArtifactKindDoc,
				SourceAgent:  "keyboard",
				SourceTurnID: "turn-13",
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/keyboard-checklist.md",
						SizeLabel: "2.4 KB",
						UpdatedAt: p.now.Add(-18 * time.Minute),
						Content:   "# Keyboard Checklist\n\n- `ArrowUp` / `ArrowDown`: traverse file tree\n- `Escape`: close popover before outer disclosure\n- `Tab`: reach copy action cleanly\n",
					},
				},
			},
			{
				ID:           "screenshots",
				Title:        wbText(locale, "审阅界面截图组", "Review screenshots"),
				Kind:         threadpanel.ArtifactKindImage,
				SourceAgent:  "visual",
				SourceTurnID: "turn-11",
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/review-screenshots.png",
						SizeLabel: "312 KB",
						UpdatedAt: p.now.Add(-24 * time.Minute),
						Summary:   wbText(locale, "浅色、深色与纯黑三主题会话面板界面截图。", "Light, Dark, and OLED captures of the session panel suite."),
					},
				},
			},
			{
				ID:           "preview",
				Title:        wbText(locale, "审阅标记交互预览", "Review marker preview"),
				Kind:         threadpanel.ArtifactKindPage,
				SourceTurnID: "turn-12",
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/review-markers.html",
						SizeLabel: "48 KB",
						UpdatedAt: p.now.Add(-8 * time.Minute),
						Summary:   wbText(locale, "审阅标记状态的静态交互预览页面。", "Interactive static preview bundle for review marker states."),
					},
				},
			},
			{
				ID:           "verification",
				Title:        wbText(locale, "回归验证记录", "Regression results"),
				Kind:         threadpanel.ArtifactKindData,
				SourceAgent:  "regression",
				SourceTurnID: "turn-14",
				TurnExcerpt:  turnExcerpt,
				SiblingIDs:   []string{"specification"},
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/review-verification.json",
						SizeLabel: "1.9 KB",
						UpdatedAt: p.now.Add(-3 * time.Minute),
						Language:  "json",
						Content:   "{\n  \"suite\": \"threadpanel\",\n  \"themes\": [\"light\", \"dark\", \"black\"],\n  \"widths\": [340, 760],\n  \"passed\": 24,\n  \"failed\": 0\n}\n",
					},
				},
			},
		},
	}
}

func (p *c1PanelsState) overviewData(locale string) threadpanel.OverviewData {
	commits := p.commits(locale)
	return threadpanel.OverviewData{
		ParentOptions: []threadpanel.OverviewSelectOption{
			{ID: "none", Label: wbText(locale, "无", "None")},
			{ID: "review", Label: wbText(locale, "完善变更审阅工作流", "Improve the change review workflow")},
		},
		Project:      "atlas-workspace",
		Environment:  "Worktree",
		Machine:      "Dev-01",
		Directory:    "/workspace/atlas/worktrees/review-markers",
		RootPath:     "/workspace/atlas",
		Branch:       "feature/review-markers",
		BaseOptions:  []threadpanel.OverviewSelectOption{{ID: "main", Label: "main"}, {ID: "origin/main", Label: "origin/main"}},
		BaseRevision: "a71c9e2",
		Ahead:        len(commits),
		Behind:       2,
		Collaborators: []threadpanel.OverviewCollaborator{
			{ID: "revision", Title: wbText(locale, "审查已读状态的版本归属", "Review revision ownership of read markers"), Tone: status.SessionAgents, DefaultOpen: true},
			{ID: "visual", ParentID: "revision", Title: wbText(locale, "检查审阅标记的视觉状态", "Check review marker states"), Tone: status.SessionIdle},
			{ID: "keyboard", ParentID: "revision", Title: wbText(locale, "检查键盘与焦点顺序", "Check keyboard controls and focus order"), Tone: status.SessionAgents},
			{ID: "regression", ParentID: "keyboard", Title: wbText(locale, "验证焦点与键盘快捷键", "Validate focus and keyboard shortcuts"), Tone: status.SessionRunning},
			{ID: "architecture", Title: wbText(locale, "审查状态保存边界", "Review state ownership"), Tone: status.SessionWaiting},
			{ID: "terminology", Title: wbText(locale, "统一审阅标记术语", "Align review terminology"), Tone: status.SessionIdle},
		},
		Commits: commits,
		CommittedFiles: []threadpanel.GitCommitFile{
			{Path: "internal/review/view.go", Added: 88, Deleted: 20},
			{Path: "internal/review/state/store.go", Added: 46, Deleted: 8},
			{Path: "internal/review/state/revision.go", Added: 39, Deleted: 6},
			{Path: "internal/review/state/cache/filter.go", Added: 22, Deleted: 10},
			{Path: "internal/review/tests/review_test.go", Added: 65, Deleted: 0},
			{Path: "internal/review/legacy.go", Added: 0, Deleted: 18},
			{Path: "docs/review.md", Added: 58, Deleted: 12},
		},
		Artifacts: p.artifactsData(locale).Items,
		Now:       p.now,
	}
}

func (p *c1PanelsState) gitData(locale string) threadpanel.GitData {
	commits := p.commits(locale)
	var added, deleted uint64
	for _, f := range p.changeFiles {
		added += f.Added
		deleted += f.Deleted
	}
	msgEmpty := strings.TrimSpace(p.git.CommitMessage) == ""
	primary := threadpanel.GitPrimaryAction{
		ID:       "commit",
		Label:    wbText(locale, "提交", "Commit"),
		Disabled: msgEmpty,
	}
	if msgEmpty {
		primary.DisabledReason = wbText(locale, "请先输入提交说明", "Enter a commit message first")
	}
	syncState := threadpanel.GitSyncAheadBehind
	if len(commits) == 0 && p.gitBehind == 0 {
		syncState = threadpanel.GitSyncEven
	}
	return threadpanel.GitData{
		Branch:     "feature/review-markers",
		BaseBranch: p.baseBranch,
		BaseOptions: []threadpanel.GitBranchOption{
			{ID: "main", Label: "main", Meta: "a71c9e2"},
			{ID: "origin/main", Label: "origin/main", Meta: "a71c9e2"},
		},
		SyncState:     syncState,
		SyncWarning:   p.gitSyncNote,
		Ahead:         len(commits),
		Behind:        p.gitBehind,
		ChangedCount:  len(p.changeFiles),
		AddedLines:    added,
		DeletedLines:  deleted,
		ShowCommitBox: true,
		PrimaryAction: primary,
		MenuActions: []threadpanel.GitMenuAction{
			{ID: "push", Label: wbText(locale, "推送分支", "Push branch")},
			{ID: "fetch", Label: wbText(locale, "获取远端", "Fetch")},
			{ID: "pull", Label: wbText(locale, "拉取更新", "Pull")},
			{ID: "stash", Label: wbText(locale, "贮藏变更", "Stash changes"), Disabled: len(p.changeFiles) == 0},
			{ID: "discard", Label: wbText(locale, "还原全部变更", "Discard all"), Danger: true, Disabled: len(p.changeFiles) == 0},
		},
		Commits: commits,
		Now:     p.now,
	}
}

func (p *c1PanelsState) commitChangeFiles(locale, sha string) []threadpanel.ChangeFile {
	commits := p.commits(locale)
	var target *threadpanel.GitCommit
	for i := range commits {
		if commits[i].SHA == sha {
			target = &commits[i]
			break
		}
	}
	if target == nil && len(commits) > 0 {
		target = &commits[0]
	}
	if target == nil {
		return nil
	}
	rev := target.SHA
	if len(rev) > 7 {
		rev = rev[:7]
	}
	out := make([]threadpanel.ChangeFile, 0, len(target.Files))
	for _, f := range target.Files {
		oldText, newText := commitFilePreviewText(rev, f.Path)
		out = append(out, threadpanel.ChangeFile{
			Path:     f.Path,
			Revision: "commit-" + rev,
			Staged:   false,
			IsTest:   strings.HasSuffix(f.Path, "_test.go"),
			Added:    f.Added,
			Deleted:  f.Deleted,
			OldText:  oldText,
			NewText:  newText,
		})
	}
	return out
}

func commitFilePreviewText(shortSHA, filePath string) (string, string) {
	switch filePath {
	case "internal/review/view.go":
		return "package review\n\n// Commit " + shortSHA + " baseline\nfunc PreserveLayout(open bool) bool {\n\treturn open\n}\n",
			"package review\n\n// Commit " + shortSHA + " snapshot (historical commit diff)\nfunc PreserveLayout(open bool, width float32) bool {\n\treturn open && width > 0\n}\n"
	case "internal/review/legacy.go":
		return "package review\n\n// Removed in commit " + shortSHA + "\nfunc legacyFlag() bool { return false }\n", ""
	default:
		return "// Baseline before commit " + shortSHA + ": " + filePath + "\n",
			"// Snapshot at commit " + shortSHA + ": " + filePath + "\n"
	}
}

func (p *c1PanelsState) changesData(locale string) threadpanel.ChangesData {
	if p.changesScope == threadpanel.ChangeScopeCommit {
		sha := p.selectedCommitSHA
		if sha == "" {
			sha = p.git.SelectedSHA
		}
		return threadpanel.ChangesData{
			Scope:        threadpanel.ChangeScopeCommit,
			BaseLabel:    p.baseBranch,
			Files:        p.commitChangeFiles(locale, sha),
			AllowStaging: false,
		}
	}
	return threadpanel.ChangesData{
		Scope:        p.changesScope,
		BaseLabel:    p.baseBranch,
		Files:        p.changeFiles,
		AllowStaging: p.changesScope == threadpanel.ChangeScopeUncommitted,
		Notes: []threadpanel.ChangeReviewNote{
			{
				ID:   "n1",
				Path: "internal/review/view.go",
				Line: 4,
				Body: wbText(locale, "核对 Worktree 内容变化后，版本键会自动重置已审阅标记。", "Verify revision key resets viewed markers when worktree content changes."),
			},
			{
				ID:   "n2",
				Path: "internal/review/tests/keyboard_test.go",
				Line: 7,
				Body: wbText(locale, "勾选已审阅后保持文件树键盘焦点不丢失。", "Keep keyboard focus inside the file tree after toggling Viewed."),
			},
		},
	}
}

func (s *State) c1EffectiveWidth(totalW float32) float32 {
	navUsed := float32(0)
	if !s.navClosed {
		navUsed = s.navWidth
	}
	avail := max(shellToolMinWidth, totalW-shellRailWidth-navUsed-shellConversationMin)
	return min(s.toolWidth, avail)
}

func (s *State) renderC1Body(c *ui.Context, locale string, effectiveW float32, reduced bool) {
	s.c1.init()
	switch s.c1Panel {
	case c1PanelGit:
		c.Key("wb-c1-git-panel")
		threadpanel.GitPanel(c, &s.c1.git, s.c1.gitData(locale), threadpanel.GitOptions{
			Width:        effectiveW,
			ReduceMotion: reduced,
			OnSelectBase: func(ref string) {
				s.c1.baseBranch = ref
				s.c1.overview.Base = ref
			},
			OnPrimaryAction: func(_, _ string) {
				s.c1.git.CommitMessage = ""
			},
			OnMenuAction: func(actionID string) {
				switch actionID {
				case "fetch", "pull":
					s.c1.gitBehind = 0
					s.c1.gitSyncNote = ""
				case "push":
					s.c1.gitSyncNote = wbText(locale, "已同步远端分支", "Synced with remote branch")
				case "stash", "discard":
					s.c1.changeFiles = nil
					s.c1.changes.SelectedPath = ""
				}
			},
			OnSelectCommit: func(sha string) {
				s.c1.selectedCommitSHA = sha
			},
			OnOpenChanges: func() {
				s.c1.changesScope = threadpanel.ChangeScopeUncommitted
				s.c1Panel = c1PanelChanges
			},
			OnOpenCommitFile: func(sha, path string) {
				s.c1.selectedCommitSHA = sha
				s.c1.changesScope = threadpanel.ChangeScopeCommit
				s.c1.changes.SelectedPath = path
				s.c1.changes.DetailOpen = true
				s.c1Panel = c1PanelChanges
			},
		})
	case c1PanelChanges:
		c.Key("wb-c1-changes-panel")
		threadpanel.ChangesPanel(c, &s.c1.changes, s.c1.changesData(locale), threadpanel.ChangesOptions{
			Width:        effectiveW,
			ReduceMotion: reduced,
			OnScopeChange: func(scope threadpanel.ChangeScope) {
				s.c1.changesScope = scope
			},
			OnStageFile: func(path string) {
				s.c1.setFileStaged(path, true)
			},
			OnUnstageFile: func(path string) {
				s.c1.setFileStaged(path, false)
			},
		})
	case c1PanelArtifacts:
		// Resolve collaborator IDs into localized display labels for ArtifactsPanel provenance.
		artData := s.c1.artifactsData(locale)
		collabTitles := map[string]string{
			"revision":   wbText(locale, "审查已读状态的版本归属", "Review revision ownership of read markers"),
			"visual":     wbText(locale, "检查审阅标记的视觉状态", "Check review marker states"),
			"keyboard":   wbText(locale, "检查键盘与焦点顺序", "Check keyboard controls and focus order"),
			"regression": wbText(locale, "验证焦点与键盘快捷键", "Validate focus and keyboard shortcuts"),
		}
		for i := range artData.Items {
			if title, ok := collabTitles[artData.Items[i].SourceAgent]; ok {
				artData.Items[i].SourceAgent = title
			}
		}
		c.Key("wb-c1-artifacts-panel")
		threadpanel.ArtifactsPanel(c, &s.c1.artifacts, artData, threadpanel.ArtifactsOptions{
			Width:        effectiveW,
			ReduceMotion: reduced,
		})
	default:
		s.c1.overview.Base = s.c1.baseBranch
		c.Key("wb-c1-overview-panel")
		threadpanel.Overview(c, &s.c1.overview, s.c1.overviewData(locale), threadpanel.OverviewOptions{
			FitViewport:  true,
			ReduceMotion: reduced,
			OnBaseChange: func(ref string) {
				s.c1.baseBranch = ref
			},
			OnOpenGit: func() {
				s.c1Panel = c1PanelGit
			},
			OnOpenChanges: func() {
				s.c1Panel = c1PanelChanges
			},
			OnOpenArtifacts: func() {
				s.c1Panel = c1PanelArtifacts
			},
			OnOpenArtifact: func(id, ver string) {
				s.c1.artifacts.SelectedID = id
				if ver != "" {
					if s.c1.artifacts.SelectedVersions == nil {
						s.c1.artifacts.SelectedVersions = make(map[string]string)
					}
					s.c1.artifacts.SelectedVersions[id] = ver
				}
				s.c1.artifacts.DetailOpen = true
				s.c1Panel = c1PanelArtifacts
			},
		})
	}
}
