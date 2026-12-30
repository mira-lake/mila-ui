package threadpanel_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestOverviewCommittedComparisonVsUncommittedClarity(t *testing.T) {
	for _, tc := range []struct {
		locale            string
		wantCommittedHead string
		wantUncommitted   string
		wantUnavailable   string
		wantCleanEmpty    string
		forbidGenericTree string
	}{
		{
			locale:            "zh-Hans",
			wantCommittedHead: "已提交变更",
			wantUncommitted:   "未提交文件",
			wantUnavailable:   "暂无提交对比数据",
			wantCleanEmpty:    "相对比较基准暂无已提交变更",
			forbidGenericTree: "没有可显示的文件",
		},
		{
			locale:            "en",
			wantCommittedHead: "Committed changes",
			wantUncommitted:   "Uncommitted files",
			wantUnavailable:   "No commit comparison data",
			wantCleanEmpty:    "No committed changes vs base",
			forbidGenericTree: "No files to show",
		},
	} {
		t.Run(tc.locale+"/host-commits-without-committed-files", func(t *testing.T) {
			openTrue := true
			closed := false
			state := threadpanel.OverviewState{
				Open: map[string]*bool{
					"collaboration": &closed,
					"commits":       &openTrue,
					"files":         &openTrue,
					"uncommitted":   &openTrue,
				},
			}
			// Mirrors real workbench OverviewData where HEAD commit and uncommitted
			// files exist, while CommittedFiles comparison list is not populated.
			data := threadpanel.OverviewData{
				RootPath:     "/workspace/repo",
				Branch:       "feat/copy",
				BaseOptions:  []threadpanel.OverviewSelectOption{{ID: "HEAD", Label: "HEAD"}},
				BaseRevision: "HEAD",
				Commits:      []threadpanel.GitCommit{{SHA: "a1b2c3d4e5f60718293a4b5c6d7e8f9012345678", ShortSHA: "a1b2c3d", Subject: "HEAD"}},
				UncommittedFiles: []threadpanel.GitCommitFile{
					{Path: "src/app.go", Added: 12, Deleted: 3},
					{Path: "README.md", Added: 4, Deleted: 0},
				},
			}
			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{})
			}, 340, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			tt.Frame()
			tt.Frame()

			if !tt.HasText(tc.wantCommittedHead) || !tt.HasText(tc.wantUncommitted) {
				t.Fatalf("locale %s: missing distinct section titles (%q, %q); texts=%v", tc.locale, tc.wantCommittedHead, tc.wantUncommitted, tt.Texts())
			}
			if !tt.HasText(tc.wantUnavailable) {
				t.Fatalf("locale %s: missing unavailable committed-comparison empty state %q; texts=%v", tc.locale, tc.wantUnavailable, tt.Texts())
			}
			if tt.HasText(tc.forbidGenericTree) {
				t.Fatalf("locale %s: leaked generic filetree empty caption %q", tc.locale, tc.forbidGenericTree)
			}
			// Unknown committed comparison files must NOT display fake +0 -0 stats.
			if tt.HasText("+0") && tt.HasText("−0") {
				t.Fatalf("locale %s: unknown committed files rendered fake +0 −0 stats; texts=%v", tc.locale, tt.Texts())
			}
			// Uncommitted FileTree must carry its own screen-reader label, never the committed section label.
			if _, ok := tt.AccessByRole(ui.RoleTree, tc.wantUncommitted); !ok {
				t.Fatalf("locale %s: uncommitted file tree missing distinct RoleTree label %q", tc.locale, tc.wantUncommitted)
			}
			// BaseRevision == state.Base ("HEAD") must render once and never duplicate as "HEAD · HEAD".
			wantStatus := "0 ahead, 0 behind · HEAD"
			if tc.locale == "zh-Hans" {
				wantStatus = "领先 0，落后 0 · HEAD"
			}
			foundStatus := false
			for _, node := range tt.AccessAll() {
				if strings.Contains(node.Name, "HEAD · HEAD") || strings.Contains(node.Description, "HEAD · HEAD") {
					t.Fatalf("locale %s: duplicated base ref in status label: %+v", tc.locale, node)
				}
				if node.Name == wantStatus {
					foundStatus = true
				}
			}
			if !foundStatus {
				t.Fatalf("locale %s: missing expected Git status accessible name %q", tc.locale, wantStatus)
			}
		})

		t.Run(tc.locale+"/branch-only-without-base-is-unavailable", func(t *testing.T) {
			openTrue := true
			closed := false
			state := threadpanel.OverviewState{
				Open: map[string]*bool{
					"collaboration": &closed,
					"commits":       &closed,
					"files":         &openTrue,
				},
			}
			data := threadpanel.OverviewData{
				RootPath: "/workspace/repo",
				Branch:   "feat",
			}
			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{})
			}, 340, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			tt.Frame()
			tt.Frame()

			if !tt.HasExactText(tc.wantUnavailable) {
				t.Fatalf("locale %s: branch-only without base missing %q; texts=%v", tc.locale, tc.wantUnavailable, tt.Texts())
			}
			if tt.HasText(tc.wantCleanEmpty) {
				t.Fatalf("locale %s: branch-only without base falsely claimed clean comparison %q", tc.locale, tc.wantCleanEmpty)
			}
			// No fake "0" count should appear next to the unavailable committed section.
			if tt.HasExactText("+0") && tt.HasExactText("−0") {
				t.Fatalf("locale %s: branch-only without base rendered fake +0 −0 stats", tc.locale)
			}
			disc, ok := tt.AccessByRole(ui.RoleDisclosure, tc.wantCommittedHead)
			if !ok {
				t.Fatalf("locale %s: missing committed disclosure %q", tc.locale, tc.wantCommittedHead)
			}
			for _, node := range tt.AccessAll() {
				if node.Role == ui.RoleText && node.Name == "0" &&
					node.Bounds.Y >= disc.Bounds.Y-4 && node.Bounds.Y+node.Bounds.H <= disc.Bounds.Y+disc.Bounds.H+4 {
					t.Fatalf("locale %s: unavailable committed section rendered fake 0 count: %+v", tc.locale, node)
				}
			}
		})

		t.Run(tc.locale+"/same-root-clear-and-reappear-drops-stale-selection", func(t *testing.T) {
			openTrue := true
			closed := false
			state := threadpanel.OverviewState{
				Open: map[string]*bool{
					"collaboration": &closed,
					"commits":       &closed,
					"files":         &openTrue,
					"uncommitted":   &openTrue,
				},
			}
			makeData := func(committed, uncommitted []threadpanel.GitCommitFile) *threadpanel.OverviewData {
				return &threadpanel.OverviewData{
					RootPath:         "/workspace/repo",
					Branch:           "feat/roundtrip",
					BaseOptions:      []threadpanel.OverviewSelectOption{{ID: "main", Label: "main"}},
					CommittedFiles:   committed,
					UncommittedFiles: uncommitted,
				}
			}
			dataSig := ui.NewSignal(makeData(
				[]threadpanel.GitCommitFile{{Path: "pkg/a.go", Added: 5, Deleted: 1}},
				[]threadpanel.GitCommitFile{{Path: "pkg/u.go", Added: 3, Deleted: 0}},
			))
			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				threadpanel.Overview(&state, dataSig, threadpanel.OverviewOptions{})
			}, 340, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			tt.Frame()
			tt.Frame()

			rowA, ok := tt.AccessByRole(ui.RoleTreeItem, "a.go · +5 −1")
			if !ok {
				t.Fatalf("locale %s: missing committed item a.go", tc.locale)
			}
			tt.ClickAt(rowA.Bounds.Center())
			tt.Frame()
			rowU, ok := tt.AccessByRole(ui.RoleTreeItem, "u.go · +3 −0")
			if !ok {
				t.Fatalf("locale %s: missing uncommitted item u.go", tc.locale)
			}
			tt.ClickAt(rowU.Bounds.Center())
			tt.Frame()
			if state.Selected["files"] != "pkg/a.go" || state.Selected["uncommitted"] != "pkg/u.go" {
				t.Fatalf("locale %s: initial selection = %v, want a.go and u.go", tc.locale, state.Selected)
			}

			// Clear both groups under the same root (uncommitted becomes hidden, files shows empty state).
			dataSig.Set(makeData(nil, nil))
			tt.Frame()
			tt.Frame()
			if state.Selected["files"] != "" || state.Selected["uncommitted"] != "" {
				t.Fatalf("locale %s: clear left stale selection: %v", tc.locale, state.Selected)
			}

			// Re-populate the exact same paths under the same root: old selections must NOT resurrect.
			dataSig.Set(makeData(
				[]threadpanel.GitCommitFile{{Path: "pkg/a.go", Added: 5, Deleted: 1}},
				[]threadpanel.GitCommitFile{{Path: "pkg/u.go", Added: 3, Deleted: 0}},
			))
			tt.Frame()
			tt.Frame()
			if state.Selected["files"] != "" || state.Selected["uncommitted"] != "" {
				t.Fatalf("locale %s: same-root reappear resurrected stale selection: %v", tc.locale, state.Selected)
			}
			if row, ok := tt.AccessByRole(ui.RoleTreeItem, "a.go · +5 −1"); !ok || row.Selected {
				t.Fatalf("locale %s: committed tree item a.go should not be selected after empty round-trip: %+v", tc.locale, row)
			}
			if row, ok := tt.AccessByRole(ui.RoleTreeItem, "u.go · +3 −0"); !ok || row.Selected {
				t.Fatalf("locale %s: uncommitted tree item u.go should not be selected after empty round-trip: %+v", tc.locale, row)
			}

			// Also verify clearing while the files section is folded does not preserve stale selection.
			rowA, _ = tt.AccessByRole(ui.RoleTreeItem, "a.go · +5 −1")
			tt.ClickAt(rowA.Bounds.Center())
			tt.Frame()
			if state.Selected["files"] != "pkg/a.go" {
				t.Fatalf("locale %s: failed to re-select a.go", tc.locale)
			}
			*state.Open["files"] = false
			state.Refresh()
			tt.Frame()
			dataSig.Set(makeData(nil, nil))
			tt.Frame()
			dataSig.Set(makeData([]threadpanel.GitCommitFile{{Path: "pkg/a.go", Added: 5, Deleted: 1}}, nil))
			*state.Open["files"] = true
			state.Refresh()
			tt.Frame()
			tt.Frame()
			if state.Selected["files"] != "" {
				t.Fatalf("locale %s: folded clear+reappear resurrected stale selection %q", tc.locale, state.Selected["files"])
			}
			if row, ok := tt.AccessByRole(ui.RoleTreeItem, "a.go · +5 −1"); !ok || row.Selected {
				t.Fatalf("locale %s: folded clear+reappear left tree item selected: %+v", tc.locale, row)
			}
		})

		t.Run(tc.locale+"/clean-comparison-empty-and-populated-trees", func(t *testing.T) {
			openTrue := true
			closed := false
			state := threadpanel.OverviewState{
				Open: map[string]*bool{
					"collaboration": &closed,
					"commits":       &closed,
					"files":         &openTrue,
					"uncommitted":   &openTrue,
				},
			}
			data := threadpanel.OverviewData{
				RootPath:    "/workspace/repo",
				Branch:      "feat/clean",
				BaseOptions: []threadpanel.OverviewSelectOption{{ID: "main", Label: "main"}},
			}
			dataSig := ui.NewSignal(&data)
			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
				threadpanel.Overview(&state, dataSig, threadpanel.OverviewOptions{})
			}, 340, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			tt.Frame()
			tt.Frame()

			if !tt.HasText(tc.wantCleanEmpty) {
				t.Fatalf("locale %s: missing clean comparison empty text %q; texts=%v", tc.locale, tc.wantCleanEmpty, tt.Texts())
			}

			// Populate both trees and verify distinct RoleTree accessible names.
			populated := data
			populated.CommittedFiles = []threadpanel.GitCommitFile{{Path: "pkg/a.go", Added: 5, Deleted: 1}}
			populated.UncommittedFiles = []threadpanel.GitCommitFile{{Path: "pkg/b.go", Added: 2, Deleted: 0}}
			dataSig.Set(&populated)
			tt.Frame()
			tt.Frame()

			if _, ok := tt.AccessByRole(ui.RoleTree, tc.wantCommittedHead); !ok {
				t.Fatalf("locale %s: committed tree missing RoleTree label %q", tc.locale, tc.wantCommittedHead)
			}
			if _, ok := tt.AccessByRole(ui.RoleTree, tc.wantUncommitted); !ok {
				t.Fatalf("locale %s: uncommitted tree missing RoleTree label %q", tc.locale, tc.wantUncommitted)
			}
		})
	}
}

func TestGitPanelCompareBasePrefixSpaciousAndCompact(t *testing.T) {
	for _, tc := range []struct {
		locale      string
		wantFull    string
		wantCompact string
	}{
		{"zh-Hans", "对比", "vs"},
		{"en", "Compare", "vs"},
	} {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			t.Run(fmt.Sprintf("%s-%v", tc.locale, mode), func(t *testing.T) {
				var state threadpanel.GitState
				data := threadpanel.GitData{
					Branch:     "feat/x",
					BaseBranch: "HEAD",
					BaseOptions: []threadpanel.GitBranchOption{
						{ID: "HEAD", Label: "HEAD"},
						{ID: "main", Label: "main"},
					},
					SyncState: threadpanel.GitSyncEven,
				}
				widthSig := ui.NewSignal(float32(400))
				var selectedBase string
				tt := newGitPanelTester(t, mode, tc.locale, 420, 480, func() {
					ui.Box().Style(s.Width(widthSig.Get), s.Height(s.Fill)).Children(func() {
						threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{
							Width: 360,
							OnSelectBase: func(id string) {
								selectedBase = id
								data.BaseBranch = id
								state.Refresh()
							},
						})
					})
				})
				tt.Frame()
				tt.Frame()

				// Spacious width: shows exact comparison prefix ("对比" / "Compare") with target "HEAD", never "vs" or "→".
				if !tt.HasExactText(tc.wantFull) || !tt.HasExactText("HEAD") {
					t.Fatalf("spacious %s: missing exact prefix %q or target HEAD; texts=%v", tc.locale, tc.wantFull, tt.Texts())
				}
				if tt.HasExactText(tc.wantCompact) {
					t.Fatalf("spacious %s: unexpected compact prefix %q; texts=%v", tc.locale, tc.wantCompact, tt.Texts())
				}
				if tt.HasExactText("→") {
					t.Fatalf("spacious %s: cryptic arrow '→' should not render", tc.locale)
				}

				// Compact narrow width with long base ref switches strictly to "vs" without clipping/overflow.
				data.Branch = "feature/long-branch-name-for-compact-test"
				data.BaseBranch = "origin/release/2026"
				data.BaseOptions = []threadpanel.GitBranchOption{
					{ID: "origin/release/2026", Label: "origin/release/2026"},
					{ID: "HEAD", Label: "HEAD"},
				}
				widthSig.Set(220)
				state.Refresh()
				tt.Frame()
				tt.Frame()

				baseLabel := "Compare base"
				if tc.locale == "zh-Hans" {
					baseLabel = "比较基准"
				}
				combo, ok := tt.AccessByRole(ui.RoleComboBox, baseLabel)
				if !ok {
					t.Fatalf("compact %s: missing base combobox %q", tc.locale, baseLabel)
				}
				if combo.Bounds.X+combo.Bounds.W > 221 {
					t.Fatalf("compact %s: base combobox overflowed 220-DIP container: %+v", tc.locale, combo.Bounds)
				}
				if !tt.HasExactText(tc.wantCompact) {
					t.Fatalf("compact %s: missing exact compact prefix %q; texts=%v", tc.locale, tc.wantCompact, tt.Texts())
				}
				if tt.HasExactText(tc.wantFull) {
					t.Fatalf("compact %s: full prefix %q should yield to compact %q; texts=%v", tc.locale, tc.wantFull, tc.wantCompact, tt.Texts())
				}
				// Interactive selection still works in compact layout.
				tt.ClickAt(combo.Bounds.Center())
				tt.Type("HEAD")
				tt.Key(0, ui.KeyDown)
				tt.Key(0, ui.KeyEnter)
				if selectedBase != "HEAD" {
					t.Fatalf("compact %s: base selection = %q, want HEAD", tc.locale, selectedBase)
				}
			})
		}
	}
}

func TestGitPanelZeroSelectedCommitHintAndGuardrails(t *testing.T) {
	for _, tc := range []struct {
		locale   string
		wantHint string
	}{
		{"zh-Hans", "先选择要提交的文件"},
		{"en", "Select files to commit first"},
	} {
		t.Run(tc.locale+"/guidance-expands-and-clears", func(t *testing.T) {
			var state threadpanel.GitState
			data := threadpanel.GitData{
				Branch:        "feat/commit-hint",
				BaseBranch:    "HEAD",
				SyncState:     threadpanel.GitSyncEven,
				ChangedCount:  2,
				ShowCommitBox: true,
				CommitFiles: []threadpanel.GitFileSelection{
					{Path: "src/a.go", Staged: false, Added: 10, Deleted: 2},
					{Path: "src/b.go", Staged: false, Added: 4, Deleted: 0},
				},
				PrimaryAction: threadpanel.GitPrimaryAction{
					ID:       "commit",
					Label:    "Commit changes",
					Disabled: true,
				},
				MenuActions: []threadpanel.GitMenuAction{
					{ID: "fetch", Label: "Fetch"},
				},
				Now: sampleGitNow(),
			}
			commits := 0
			dataSig := ui.NewSignal(&data)
			tt := newGitPanelTester(t, theme.AppearanceDark, tc.locale, 360, 640, func() {
				threadpanel.GitPanel(&state, dataSig, threadpanel.GitOptions{
					Width: 360,
					ValidateCommitMessage: func(msg string) string {
						if msg == "" {
							return "Enter a commit message first"
						}
						return ""
					},
					OnPrimaryAction: func(id, msg string) { commits++ },
					OnToggleCommitFile: func(path string, included bool) {
						next := data
						next.CommitFiles = append([]threadpanel.GitFileSelection(nil), data.CommitFiles...)
						anyStaged := false
						for i := range next.CommitFiles {
							if next.CommitFiles[i].Path == path {
								next.CommitFiles[i].Staged = included
							}
							anyStaged = anyStaged || next.CommitFiles[i].Staged
						}
						next.PrimaryAction.Disabled = !anyStaged
						data = next
						snap := next
						dataSig.Set(&snap)
					},
				})
			})
			tt.Frame()

			// 1. Collapsed with 0 selected: hint button is shown; nothing auto-selected or auto-committed.
			hintBtn, ok := tt.AccessByRole(ui.RoleButton, tc.wantHint)
			if !ok {
				t.Fatalf("locale %s: missing clickable zero-selection hint %q; texts=%v", tc.locale, tc.wantHint, tt.Texts())
			}
			hintRectBefore := hintBtn.Bounds
			if state.PickFilesOpen || data.CommitFiles[0].Staged || commits != 0 {
				t.Fatal("hint unexpectedly mutated selection or triggered commit")
			}
			primaryBtn, ok := tt.AccessByRole(ui.RoleButton, "Commit changes")
			if !ok || !primaryBtn.Disabled || primaryBtn.Description != tc.wantHint {
				t.Fatalf("locale %s: disabled commit button missing accessible hint: %+v", tc.locale, primaryBtn)
			}

			// 2. Activating the hint via keyboard expands the file picker without checking any file.
			if err := tt.Focus(tc.wantHint); err != nil {
				t.Fatalf("locale %s: focus hint button: %v", tc.locale, err)
			}
			tt.Key(0, ui.KeyEnter)
			tt.Advance(time.Second)
			tt.Frame()
			if !state.PickFilesOpen {
				t.Fatalf("locale %s: keyboard Enter on hint did not expand PickFilesOpen", tc.locale)
			}
			if !tt.HasText("a.go") || !tt.HasText("b.go") {
				t.Fatalf("locale %s: expanded file picker missing files", tc.locale)
			}
			if data.CommitFiles[0].Staged || data.CommitFiles[1].Staged || commits != 0 {
				t.Fatal("expanding picker must never auto-select or auto-commit")
			}
			// Hint remains as calm caption while still 0 selected, with matching caption height (no extra stacked placeholder).
			hintTextRect, ok := tt.Find(tc.wantHint)
			if !ok {
				t.Fatalf("locale %s: hint disappeared while still 0 files selected", tc.locale)
			}
			if diff := hintTextRect.H - hintRectBefore.H; diff < -3 || diff > 3 {
				t.Fatalf("locale %s: hint height jumped across button->caption transition: before=%.1f after=%.1f", tc.locale, hintRectBefore.H, hintTextRect.H)
			}

			// 3. Selecting a file clears the select-files hint immediately.
			cb, ok := tt.AccessByRole(ui.RoleCheckBox, "src/a.go")
			if !ok {
				t.Fatal("missing checkbox for src/a.go")
			}
			tt.ClickAt(cb.Bounds.Center())
			tt.Frame()
			if tt.HasText(tc.wantHint) {
				t.Fatalf("locale %s: select-files hint lingered after selecting a file", tc.locale)
			}
			if !tt.HasText("Enter a commit message first") {
				t.Fatalf("locale %s: validation message did not take over once a file was selected", tc.locale)
			}

			// 4. Unchecking the file brings the hint back cleanly; source switch + Reset updates state cleanly.
			cb, _ = tt.AccessByRole(ui.RoleCheckBox, "src/a.go")
			tt.ClickAt(cb.Bounds.Center())
			tt.Frame()
			if !tt.HasText(tc.wantHint) {
				t.Fatalf("locale %s: select-files hint did not return after unselecting all files", tc.locale)
			}
			// Switch source to another branch with a staged file and Reset: hint clears for the new source.
			switched := data
			switched.Branch = "feat/other"
			switched.CommitFiles = []threadpanel.GitFileSelection{{Path: "src/other.go", Staged: true, Added: 2}}
			switched.PrimaryAction.Disabled = false
			state.Reset()
			dataSig.Set(&switched)
			tt.Frame()
			if tt.HasText(tc.wantHint) {
				t.Fatalf("locale %s: select-files hint lingered after source switch + Reset", tc.locale)
			}
			if !tt.HasText("other.go") {
				t.Fatalf("locale %s: switched source files not shown", tc.locale)
			}
		})
	}

	t.Run("hint-hold-swap-across-branches-blocks-dispatch", func(t *testing.T) {
		var state threadpanel.GitState
		makeBranch := func(branch string) *threadpanel.GitData {
			return &threadpanel.GitData{
				Branch:        branch,
				BaseBranch:    "HEAD",
				SyncState:     threadpanel.GitSyncEven,
				ShowCommitBox: true,
				CommitFiles: []threadpanel.GitFileSelection{
					{Path: "src/" + branch + ".go", Staged: false, Added: 3},
				},
				PrimaryAction: threadpanel.GitPrimaryAction{
					ID:       "commit",
					Label:    "Commit changes",
					Disabled: true,
				},
				MenuActions: []threadpanel.GitMenuAction{{ID: "fetch", Label: "Fetch"}},
			}
		}
		dataSig := ui.NewSignal(makeBranch("branch-a"))
		tt := newGitPanelTester(t, theme.AppearanceDark, "en", 360, 640, func() {
			threadpanel.GitPanel(&state, dataSig, threadpanel.GitOptions{
				Width:              360,
				OnPrimaryAction:    func(string, string) {},
				OnToggleCommitFile: func(string, bool) {},
			})
		})
		tt.Frame()

		// Mouse hold A -> B must NOT expand B's file picker.
		btn, ok := tt.AccessByRole(ui.RoleButton, "Select files to commit first")
		if !ok {
			t.Fatal("missing hint button on branch-a")
		}
		center := btn.Bounds.Center()
		tt.Press(center, 0)
		dataSig.Set(makeBranch("branch-b"))
		ui.Flush()
		tt.Release(center)
		tt.Frame()
		if state.PickFilesOpen || tt.HasText("branch-b.go") {
			t.Fatal("mouse hold A->B unexpectedly expanded branch-b file picker")
		}

		// Mouse hold A -> B -> A must NOT expand A's file picker.
		dataSig.Set(makeBranch("branch-a"))
		tt.Frame()
		btn, _ = tt.AccessByRole(ui.RoleButton, "Select files to commit first")
		center = btn.Bounds.Center()
		tt.Press(center, 0)
		dataSig.Set(makeBranch("branch-b"))
		ui.Flush()
		dataSig.Set(makeBranch("branch-a"))
		ui.Flush()
		tt.Release(center)
		tt.Frame()
		if state.PickFilesOpen || tt.HasText("branch-a.go") {
			t.Fatal("mouse hold A->B->A unexpectedly expanded branch-a file picker")
		}

		// Space hold A -> B -> A must NOT expand A's file picker.
		if err := tt.Focus("Select files to commit first"); err != nil {
			t.Fatalf("focus hint button: %v", err)
		}
		tt.KeyPress(0, ui.KeySpace)
		dataSig.Set(makeBranch("branch-b"))
		ui.Flush()
		dataSig.Set(makeBranch("branch-a"))
		ui.Flush()
		tt.KeyRelease(0, ui.KeySpace)
		tt.Frame()
		if state.PickFilesOpen || tt.HasText("branch-a.go") {
			t.Fatal("Space hold A->B->A unexpectedly expanded branch-a file picker")
		}
	})

	t.Run("external-partial-staging-collapse-and-escape-re-enables-hint", func(t *testing.T) {
		var state threadpanel.GitState
		makeData := func(partial bool) *threadpanel.GitData {
			return &threadpanel.GitData{
				Branch:                 "feat/partial",
				BaseBranch:             "HEAD",
				SyncState:              threadpanel.GitSyncEven,
				ShowCommitBox:          true,
				ExternalPartialStaging: partial,
				CommitFiles: []threadpanel.GitFileSelection{
					{Path: "src/a.go", Staged: false, Added: 6, Deleted: 1},
					{Path: "src/b.go", Staged: false, Added: 2, Deleted: 0},
				},
				PrimaryAction: threadpanel.GitPrimaryAction{
					ID:       "commit",
					Label:    "Commit changes",
					Disabled: true,
				},
				MenuActions: []threadpanel.GitMenuAction{{ID: "fetch", Label: "Fetch"}},
			}
		}
		dataSig := ui.NewSignal(makeData(false))
		tt := newGitPanelTester(t, theme.AppearanceDark, "en", 360, 640, func() {
			threadpanel.GitPanel(&state, dataSig, threadpanel.GitOptions{
				Width:              360,
				OnPrimaryAction:    func(string, string) {},
				OnToggleCommitFile: func(string, bool) {},
			})
		})
		tt.Frame()

		// Normal mode starts collapsed with clickable hint.
		if state.PickFilesOpen {
			t.Fatal("normal mode should start collapsed")
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Select files to commit first"); !ok {
			t.Fatal("missing clickable hint in collapsed normal mode")
		}

		// Enter ExternalPartialStaging=true: auto-expands picker, hint is non-clickable text, normal pref stays false.
		dataSig.Set(makeData(true))
		tt.Frame()
		tt.Frame()
		if !tt.HasText("a.go") {
			t.Fatal("ExternalPartialStaging=true did not auto-expand file picker")
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Select files to commit first"); ok {
			t.Fatal("expanded ExternalPartialStaging picker should show non-clickable caption, not button")
		}
		if !tt.HasText("Select files to commit first") {
			t.Fatal("expanded ExternalPartialStaging picker missing calm hint text")
		}
		if state.PickFilesOpen {
			t.Fatal("ExternalPartialStaging must not overwrite normal-mode PickFilesOpen preference")
		}

		// Manually collapse picker by clicking disclosure -> hint becomes clickable button and re-expands picker.
		disc, ok := tt.AccessByRole(ui.RoleDisclosure, "Pick files to commit (0/2)")
		if !ok {
			t.Fatal("missing pick-files disclosure")
		}
		tt.ClickAt(disc.Bounds.Center())
		tt.Advance(time.Second)
		tt.Frame()
		if tt.HasText("a.go") {
			t.Fatal("clicking disclosure did not collapse ExternalPartialStaging picker")
		}
		hintBtn, ok := tt.AccessByRole(ui.RoleButton, "Select files to commit first")
		if !ok {
			t.Fatal("manually collapsing ExternalPartialStaging picker did not turn hint into clickable button")
		}
		tt.ClickAt(hintBtn.Bounds.Center())
		tt.Advance(time.Second)
		tt.Frame()
		if !tt.HasText("a.go") {
			t.Fatal("clicking hint did not re-expand ExternalPartialStaging picker")
		}

		// Collapse via Escape inside picker -> hint becomes clickable again.
		cb, ok := tt.AccessByRole(ui.RoleCheckBox, "src/a.go")
		if !ok {
			t.Fatal("missing checkbox inside expanded picker")
		}
		tt.ClickAt(cb.Bounds.Center())
		tt.Key(0, ui.KeyEscape)
		tt.Advance(time.Second)
		tt.Frame()
		if tt.HasText("a.go") {
			t.Fatal("Escape did not collapse ExternalPartialStaging picker")
		}
		hintBtn, ok = tt.AccessByRole(ui.RoleButton, "Select files to commit first")
		if !ok {
			t.Fatal("Escape-collapsing ExternalPartialStaging picker did not turn hint into clickable button")
		}
		tt.ClickAt(hintBtn.Bounds.Center())
		tt.Advance(time.Second)
		tt.Frame()
		if !tt.HasText("a.go") {
			t.Fatal("clicking hint after Escape did not re-expand picker")
		}

		// Returning to normal mode restores the preserved collapsed preference (state.PickFilesOpen == false).
		dataSig.Set(makeData(false))
		tt.Frame()
		tt.Frame()
		if state.PickFilesOpen || tt.HasText("a.go") {
			t.Fatal("leaving ExternalPartialStaging did not preserve normal-mode collapsed preference")
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Select files to commit first"); !ok {
			t.Fatal("normal mode after leaving ExternalPartialStaging missing clickable hint")
		}
	})

	t.Run("now-ticks-keep-zero-selected-hint-stable-at-scale", func(t *testing.T) {
		var state threadpanel.GitState
		files := make([]threadpanel.GitFileSelection, 1000)
		for i := range files {
			files[i] = threadpanel.GitFileSelection{Path: fmt.Sprintf("pkg/file_%04d.go", i), Staged: false, Added: 1}
		}
		base := threadpanel.GitData{
			Branch:        "feat/scale",
			BaseBranch:    "HEAD",
			SyncState:     threadpanel.GitSyncEven,
			ShowCommitBox: true,
			CommitFiles:   files,
			PrimaryAction: threadpanel.GitPrimaryAction{ID: "commit", Label: "Commit changes", Disabled: true},
			MenuActions:   []threadpanel.GitMenuAction{{ID: "fetch", Label: "Fetch"}},
			Now:           sampleGitNow(),
		}
		dataSig := ui.NewSignal(&base)
		tt := newGitPanelTester(t, theme.AppearanceDark, "en", 360, 640, func() {
			threadpanel.GitPanel(&state, dataSig, threadpanel.GitOptions{
				Width:              360,
				OnPrimaryAction:    func(string, string) {},
				OnToggleCommitFile: func(string, bool) {},
			})
		})
		tt.Frame()
		before, ok := tt.AccessByRole(ui.RoleButton, "Select files to commit first")
		if !ok {
			t.Fatal("missing hint button on large file list")
		}
		for i := 1; i <= 50; i++ {
			next := base
			next.Now = base.Now.Add(time.Duration(i) * time.Second)
			dataSig.Set(&next)
			tt.Frame()
		}
		after, ok := tt.AccessByRole(ui.RoleButton, "Select files to commit first")
		if !ok || after.Bounds != before.Bounds {
			t.Fatalf("Now ticks shifted hint bounds: before=%+v after=%+v", before.Bounds, after.Bounds)
		}
	})

	// Negative controls: hint must NEVER mislead other actions, conflicts, warnings, busy, read-only, or no-source states.
	baseData := func() threadpanel.GitData {
		return threadpanel.GitData{
			Branch:        "feat/x",
			BaseBranch:    "HEAD",
			SyncState:     threadpanel.GitSyncEven,
			ShowCommitBox: true,
			CommitFiles:   []threadpanel.GitFileSelection{{Path: "a.go", Staged: false}},
			PrimaryAction: threadpanel.GitPrimaryAction{ID: "commit", Label: "Commit changes", Disabled: true},
			MenuActions:   []threadpanel.GitMenuAction{{ID: "fetch", Label: "Fetch"}},
		}
	}
	baseOpts := func() threadpanel.GitOptions {
		return threadpanel.GitOptions{
			Width:              360,
			OnPrimaryAction:    func(string, string) {},
			OnToggleCommitFile: func(string, bool) {},
		}
	}

	negCases := []struct {
		name     string
		mutate   func(*threadpanel.GitData, *threadpanel.GitOptions)
		disabled bool
	}{
		{"other-primary-action", func(d *threadpanel.GitData, _ *threadpanel.GitOptions) {
			d.PrimaryAction.ID = "push"
			d.PrimaryAction.Label = "Push"
		}, false},
		{"explicit-disabled-reason", func(d *threadpanel.GitData, _ *threadpanel.GitOptions) {
			d.PrimaryAction.DisabledReason = "Custom block"
		}, false},
		{"primary-running", func(d *threadpanel.GitData, _ *threadpanel.GitOptions) { d.PrimaryAction.Running = true }, false},
		{"generating-message", func(d *threadpanel.GitData, _ *threadpanel.GitOptions) { d.GeneratingCommitMessage = true }, false},
		{"secondary-running", func(d *threadpanel.GitData, _ *threadpanel.GitOptions) {
			d.SecondaryAction = &threadpanel.GitPrimaryAction{ID: "push", Label: "Push", Running: true}
		}, false},
		{"all-menu-silently-busy", func(d *threadpanel.GitData, _ *threadpanel.GitOptions) {
			d.MenuActions = []threadpanel.GitMenuAction{{ID: "fetch", Label: "Fetch", Disabled: true}}
		}, false},
		{"conflict", func(d *threadpanel.GitData, _ *threadpanel.GitOptions) { d.SyncState = threadpanel.GitSyncConflict }, false},
		{"warning-state", func(d *threadpanel.GitData, _ *threadpanel.GitOptions) {
			d.SyncState = threadpanel.GitSyncWarning
			d.SyncWarning = "Refresh failed"
		}, false},
		{"no-branch-source", func(d *threadpanel.GitData, _ *threadpanel.GitOptions) { d.Branch = "" }, false},
		{"no-commit-files", func(d *threadpanel.GitData, _ *threadpanel.GitOptions) { d.CommitFiles = nil }, false},
		{"readonly-toggle-nil", func(_ *threadpanel.GitData, o *threadpanel.GitOptions) { o.OnToggleCommitFile = nil }, false},
		{"readonly-primary-nil", func(_ *threadpanel.GitData, o *threadpanel.GitOptions) { o.OnPrimaryAction = nil }, false},
		{"ancestor-disabled", func(_ *threadpanel.GitData, _ *threadpanel.GitOptions) {}, true},
		{"primary-not-disabled", func(d *threadpanel.GitData, _ *threadpanel.GitOptions) { d.PrimaryAction.Disabled = false }, false},
	}

	for _, tc := range negCases {
		t.Run("negative/"+tc.name, func(t *testing.T) {
			var state threadpanel.GitState
			d := baseData()
			o := baseOpts()
			tc.mutate(&d, &o)
			tt := newGitPanelTester(t, theme.AppearanceLight, "en", 360, 600, func() {
				p := threadpanel.GitPanel(&state, ui.NewSignal(&d), o)
				if tc.disabled {
					p.Disabled(true)
				}
			})
			tt.Frame()
			if tt.HasText("Select files to commit first") {
				t.Fatalf("case %s unexpectedly showed select-files hint; texts=%v", tc.name, tt.Texts())
			}
		})
	}
}

func TestOverviewCommitsUnavailableVsEmptyAndTransitions(t *testing.T) {
	commitsHeaderTexts := func(tt *ui.Tester, disc ui.AccessInfo) []ui.AccessInfo {
		var nodes []ui.AccessInfo
		for _, node := range tt.AccessAll() {
			if node.Bounds.Y >= disc.Bounds.Y-4 && node.Bounds.Y+node.Bounds.H <= disc.Bounds.Y+disc.Bounds.H+4 {
				nodes = append(nodes, node)
			}
		}
		return nodes
	}
	assertCommitsCount := func(t *testing.T, tt *ui.Tester, locale, commitsHead, wantCount string) ui.AccessInfo {
		t.Helper()
		disc, ok := tt.AccessByRole(ui.RoleDisclosure, commitsHead)
		if !ok {
			t.Fatalf("locale %s: missing commits disclosure %q", locale, commitsHead)
		}
		if strings.Contains(disc.Name, "0") || strings.Contains(disc.Description, "0") {
			t.Fatalf("locale %s: commits disclosure accessible name/description leaked 0: %+v", locale, disc)
		}
		foundWant := false
		for _, node := range commitsHeaderTexts(tt, disc) {
			if wantCount == "" {
				if strings.Contains(node.Name, "0") || strings.Contains(node.Description, "0") {
					t.Fatalf("locale %s: unavailable commits header leaked 0 in accessibility tree: %+v", locale, node)
				}
				if node.Role == ui.RoleText && node.Name != commitsHead {
					t.Fatalf("locale %s: unavailable commits header rendered unexpected summary text: %+v", locale, node)
				}
			} else if node.Role == ui.RoleText && node.Name == wantCount {
				foundWant = true
			}
		}
		if wantCount != "" && !foundWant {
			t.Fatalf("locale %s: commits header missing count %q; headerNodes=%+v texts=%v",
				locale, wantCount, commitsHeaderTexts(tt, disc), tt.Texts())
		}
		return disc
	}

	for _, tc := range []struct {
		locale          string
		wantCommitsHead string
		wantOpenGit     string
		wantUnavailable string
	}{
		{
			locale:          "zh-Hans",
			wantCommitsHead: "提交",
			wantOpenGit:     "打开提交",
			wantUnavailable: "暂无提交对比数据",
		},
		{
			locale:          "en",
			wantCommitsHead: "Commits",
			wantOpenGit:     "Open Commits",
			wantUnavailable: "No commit comparison data",
		},
	} {
		t.Run(tc.locale+"/no-base-is-unavailable-and-open-git-works", func(t *testing.T) {
			openTrue := true
			closed := false
			state := threadpanel.OverviewState{
				Open: map[string]*bool{
					"collaboration": &closed,
					"commits":       &openTrue,
					"files":         &closed,
				},
			}
			data := threadpanel.OverviewData{
				RootPath: "/workspace/repo",
			}
			openGitClicks := 0
			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{
					OnOpenGit: func() { openGitClicks++ },
				})
			}, 340, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			tt.Frame()
			tt.Frame()

			disc := assertCommitsCount(t, tt, tc.locale, tc.wantCommitsHead, "")
			if !tt.HasExactText(tc.wantUnavailable) {
				t.Fatalf("locale %s: unavailable commits section missing %q; texts=%v", tc.locale, tc.wantUnavailable, tt.Texts())
			}

			openBtn, ok := tt.AccessByRole(ui.RoleButton, tc.wantOpenGit)
			if !ok {
				t.Fatalf("locale %s: missing open-git button %q", tc.locale, tc.wantOpenGit)
			}
			tt.ClickAt(openBtn.Bounds.Center())
			tt.Frame()
			if openGitClicks != 1 {
				t.Fatalf("locale %s: open-git clicks = %d, want 1", tc.locale, openGitClicks)
			}

			// Disclosure toggle still collapses and re-expands cleanly.
			tt.ClickAt(ui.Point{X: disc.Bounds.X + 24, Y: disc.Bounds.Center().Y})
			tt.Frame()
			if openTrue {
				t.Fatalf("locale %s: clicking commits disclosure did not collapse section", tc.locale)
			}
			tt.ClickAt(ui.Point{X: disc.Bounds.X + 24, Y: disc.Bounds.Center().Y})
			tt.Frame()
			if !openTrue || !tt.HasExactText(tc.wantUnavailable) {
				t.Fatalf("locale %s: re-expanding commits disclosure lost unavailable message; open=%v texts=%v", tc.locale, openTrue, tt.Texts())
			}
		})

		t.Run(tc.locale+"/ahead-without-commits-is-unavailable", func(t *testing.T) {
			openTrue := true
			closed := false
			state := threadpanel.OverviewState{
				Open: map[string]*bool{
					"collaboration": &closed,
					"commits":       &openTrue,
					"files":         &closed,
				},
			}
			data := threadpanel.OverviewData{
				RootPath:     "/workspace/repo",
				Branch:       "feat/ahead",
				BaseOptions:  []threadpanel.OverviewSelectOption{{ID: "main", Label: "main"}},
				BaseRevision: "a1b2c3d",
				Ahead:        3,
			}
			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{})
			}, 340, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			tt.Frame()
			tt.Frame()

			assertCommitsCount(t, tt, tc.locale, tc.wantCommitsHead, "")
			if !tt.HasExactText(tc.wantUnavailable) {
				t.Fatalf("locale %s: Ahead>0 with empty commits missing %q; texts=%v", tc.locale, tc.wantUnavailable, tt.Texts())
			}
		})

		t.Run(tc.locale+"/with-base-and-no-commits-shows-zero", func(t *testing.T) {
			for _, baseKind := range []string{"base-options", "base-revision"} {
				t.Run(baseKind, func(t *testing.T) {
					openTrue := true
					closed := false
					state := threadpanel.OverviewState{
						Open: map[string]*bool{
							"collaboration": &closed,
							"commits":       &openTrue,
							"files":         &closed,
						},
					}
					data := threadpanel.OverviewData{
						RootPath: "/workspace/repo",
						Branch:   "feat/clean",
					}
					if baseKind == "base-options" {
						data.BaseOptions = []threadpanel.OverviewSelectOption{{ID: "main", Label: "main"}}
					} else {
						data.BaseRevision = "a1b2c3d"
					}
					tt := panelTester(t, func() {
						theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
						threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{})
					}, 340, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
					tt.SetLocale(tc.locale)
					tt.Frame()
					tt.Frame()

					assertCommitsCount(t, tt, tc.locale, tc.wantCommitsHead, "0")
					if tt.HasExactText(tc.wantUnavailable) {
						t.Fatalf("locale %s (%s): clean empty commits rendered unavailable message %q", tc.locale, baseKind, tc.wantUnavailable)
					}
				})
			}
		})

		t.Run(tc.locale+"/committed-files-without-commits-or-base-shows-zero", func(t *testing.T) {
			openTrue := true
			closed := false
			state := threadpanel.OverviewState{
				Open: map[string]*bool{
					"collaboration": &closed,
					"commits":       &openTrue,
					"files":         &closed,
				},
			}
			data := threadpanel.OverviewData{
				RootPath: "/workspace/repo",
				CommittedFiles: []threadpanel.GitCommitFile{
					{Path: "pkg/a.go", Added: 2, Deleted: 1},
				},
			}
			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{})
			}, 340, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			tt.Frame()
			tt.Frame()

			assertCommitsCount(t, tt, tc.locale, tc.wantCommitsHead, "0")
			if tt.HasExactText(tc.wantUnavailable) {
				t.Fatalf("locale %s: committed-files-only snapshot rendered unavailable message %q", tc.locale, tc.wantUnavailable)
			}
		})

		t.Run(tc.locale+"/state-transitions-update-immediately", func(t *testing.T) {
			openTrue := true
			closed := false
			state := threadpanel.OverviewState{
				Open: map[string]*bool{
					"collaboration": &closed,
					"commits":       &openTrue,
					"files":         &closed,
				},
			}
			unavailableNoBase := &threadpanel.OverviewData{
				RootPath: "/workspace/repo",
			}
			cleanEmpty := &threadpanel.OverviewData{
				RootPath:    "/workspace/repo",
				Branch:      "feat/live",
				BaseOptions: []threadpanel.OverviewSelectOption{{ID: "main", Label: "main"}},
			}
			withCommit := &threadpanel.OverviewData{
				RootPath:    "/workspace/repo",
				Branch:      "feat/live",
				BaseOptions: []threadpanel.OverviewSelectOption{{ID: "main", Label: "main"}},
				Ahead:       1,
				Commits: []threadpanel.GitCommit{
					{SHA: "1111111111111111111111111111111111111111", Subject: "Track commit availability"},
				},
			}
			unavailableAhead := &threadpanel.OverviewData{
				RootPath:    "/workspace/repo",
				Branch:      "feat/live",
				BaseOptions: []threadpanel.OverviewSelectOption{{ID: "main", Label: "main"}},
				Ahead:       2,
			}

			dataSig := ui.NewSignal(unavailableNoBase)
			openGitClicks := 0
			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				threadpanel.Overview(&state, dataSig, threadpanel.OverviewOptions{
					OnOpenGit: func() { openGitClicks++ },
				})
			}, 340, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			tt.Frame()
			tt.Frame()

			checkStep := func(stepName string, next *threadpanel.OverviewData, wantCount string, wantUnavailable, wantCommit bool) {
				t.Helper()
				if next != nil {
					dataSig.Set(next)
					tt.Frame()
					tt.Frame()
				}
				assertCommitsCount(t, tt, tc.locale, tc.wantCommitsHead, wantCount)
				if got := tt.HasExactText(tc.wantUnavailable); got != wantUnavailable {
					t.Fatalf("locale %s step %s: HasExactText(%q) = %v, want %v; texts=%v",
						tc.locale, stepName, tc.wantUnavailable, got, wantUnavailable, tt.Texts())
				}
				if got := tt.HasText("Track commit availability"); got != wantCommit {
					t.Fatalf("locale %s step %s: commit row visible = %v, want %v; texts=%v",
						tc.locale, stepName, got, wantCommit, tt.Texts())
				}
				openBtn, ok := tt.AccessByRole(ui.RoleButton, tc.wantOpenGit)
				if !ok {
					t.Fatalf("locale %s step %s: missing open-git button %q", tc.locale, stepName, tc.wantOpenGit)
				}
				before := openGitClicks
				tt.ClickAt(openBtn.Bounds.Center())
				tt.Frame()
				if openGitClicks != before+1 {
					t.Fatalf("locale %s step %s: open-git button click not delivered", tc.locale, stepName)
				}
			}

			// Forward cycle: unavailable -> clean empty -> populated -> unavailable.
			checkStep("initial-unavailable", nil, "", true, false)
			checkStep("unavailable-to-empty", cleanEmpty, "0", false, false)
			checkStep("empty-to-populated", withCommit, "1", false, true)
			checkStep("populated-to-unavailable", unavailableNoBase, "", true, false)

			// Reverse and direct cycles: unavailable -> populated -> empty -> unavailable(ahead) -> empty -> unavailable(no-base).
			checkStep("unavailable-to-populated", withCommit, "1", false, true)
			checkStep("populated-to-empty", cleanEmpty, "0", false, false)
			checkStep("empty-to-unavailable-ahead", unavailableAhead, "", true, false)
			checkStep("unavailable-ahead-to-empty", cleanEmpty, "0", false, false)
			checkStep("empty-to-unavailable-nobase", unavailableNoBase, "", true, false)
		})
	}
}
