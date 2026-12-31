package threadpanel_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func sampleGitNow() time.Time {
	return time.Date(2026, 11, 14, 18, 0, 0, 0, time.UTC)
}

func sampleGitData() threadpanel.GitData {
	now := sampleGitNow()
	return threadpanel.GitData{
		Branch:     "feature/inspector/git-panel",
		BaseBranch: "main",
		BaseOptions: []threadpanel.GitBranchOption{
			{ID: "main", Label: "main"},
			{ID: "origin/main", Label: "origin/main"},
			{ID: "release/1.2", Label: "release/1.2"},
		},
		SyncState:     threadpanel.GitSyncAheadBehind,
		Ahead:         2,
		Behind:        1,
		ChangedCount:  3,
		AddedLines:    48,
		DeletedLines:  12,
		ShowCommitBox: true,
		PrimaryAction: threadpanel.GitPrimaryAction{
			ID:    "commit",
			Label: "Commit",
		},
		MenuActions: []threadpanel.GitMenuAction{
			{ID: "commit", Label: "Commit"},
			{ID: "amend", Label: "Amend last commit"},
			{ID: "fetch", Label: "Fetch origin"},
			{ID: "push-force", Label: "Force push", Danger: true, Disabled: true},
		},
		Commits: []threadpanel.GitCommit{
			{
				SHA:       "a1b2c3d4e5f60718293a4b5c6d7e8f9012345678",
				ShortSHA:  "a1b2c3d",
				Subject:   "Add Git inspector summary rows",
				Author:    "Dev A",
				Timestamp: now.Add(-12 * time.Minute),
				Files: []threadpanel.GitCommitFile{
					{Path: "ui/threadpanel/git.go", Added: 140, Deleted: 10},
					{Path: "ui/threadpanel/git_types.go", Added: 85, Deleted: 0},
				},
			},
			{
				SHA:       "b2c3d4e5f60718293a4b5c6d7e8f901234567890",
				ShortSHA:  "b2c3d4e",
				Subject:   "Wire commit timeline copy action",
				Author:    "Dev B",
				Timestamp: now.Add(-2 * time.Hour),
				Files: []threadpanel.GitCommitFile{
					{Path: "tests/threadpanel/git_test.go", Added: 92, Deleted: 4},
				},
			},
		},
		Now: now,
	}
}

func newGitPanelTester(t testing.TB, mode theme.AppearanceMode, locale string, width, height int, build func()) *ui.Tester {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
	tt := panelTester(t, func() {
		theme.AdoptAppearance(app)
		tok := *theme.TokensOf().Peek()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas)).Children(func() {
			build()
		})
	}, float32(width), float32(height), ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale(locale)
	return tt
}

func TestGitPanelNarrowAndWideAppearances(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{name: "light", mode: theme.AppearanceLight},
		{name: "dark", mode: theme.AppearanceDark},
		{name: "oled", mode: theme.AppearanceBlack},
	}
	widths := []struct {
		name  string
		width int
		wide  bool
	}{
		{name: "narrow-340", width: 340, wide: false},
		{name: "wide-720", width: 720, wide: true},
	}

	for _, m := range modes {
		for _, w := range widths {
			t.Run(m.name+"/"+w.name, func(t *testing.T) {
				var state threadpanel.GitState
				data := sampleGitData()
				openedChanges := 0
				tt := newGitPanelTester(t, m.mode, "en", w.width, 640, func() {
					threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{
						Width:         float32(w.width),
						OnOpenChanges: func() { openedChanges++ },
					})
				})

				if _, ok := tt.AccessNamed("feature/inspector/git-panel"); !ok {
					t.Fatal("missing branch readout")
				}
				if _, ok := tt.AccessNamed("2 ahead, 1 behind main"); !ok {
					t.Fatal("missing sync status text")
				}
				if _, ok := tt.AccessByRole(ui.RoleButton, "Commit"); !ok {
					t.Fatal("missing primary Commit button")
				}
				if _, ok := tt.AccessByRole(ui.RoleButton, "Changed files (3)"); !ok {
					t.Fatal("missing changed files bridge row")
				}
				commitRole := ui.RoleButton
				if w.wide {
					commitRole = ui.RoleListItem
				}
				if _, ok := tt.AccessByRole(commitRole, "Add Git inspector summary rows"); !ok {
					t.Fatal("missing first commit row")
				}

				_, hasSelectPrompt := tt.AccessNamed("Select a commit to inspect its files")
				if w.wide && !hasSelectPrompt {
					t.Fatal("wide mode without selection should show empty detail prompt")
				}
				if !w.wide && hasSelectPrompt {
					t.Fatal("narrow mode master view should not show wide empty detail prompt")
				}

				// Click-to-copy branch writes full branch name to clipboard.
				copyBranch, ok := tt.AccessByRole(ui.RoleButton, "Branch")
				if !ok {
					t.Fatal("missing branch copy button")
				}
				tt.ClickAt(ui.Point{X: copyBranch.Bounds.X + copyBranch.Bounds.W/2, Y: copyBranch.Bounds.Y + copyBranch.Bounds.H/2})
				if tt.Clipboard() != data.Branch {
					t.Fatalf("clipboard = %q, want %q", tt.Clipboard(), data.Branch)
				}

				// Changes bridge row invokes OnOpenChanges.
				if err := tt.Click("Changed files (3)"); err != nil {
					t.Fatalf("click changes bridge: %v", err)
				}
				if openedChanges != 1 {
					t.Fatalf("openedChanges = %d, want 1", openedChanges)
				}
			})
		}
	}

	// Verify Chinese locale resolves pre-registered translations without hardcoded text.
	t.Run("zh-Hans", func(t *testing.T) {
		var state threadpanel.GitState
		data := sampleGitData()
		tt := newGitPanelTester(t, theme.AppearanceLight, "zh-Hans", 720, 640, func() {
			threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{Width: 720})
		})
		for _, want := range []string{"分支", "比较基准", "领先 2、落后 1（相对 main）", "提交记录", "选择一条提交查看详情与改动文件"} {
			if _, ok := tt.AccessNamed(want); !ok {
				t.Fatalf("missing zh-Hans label %q", want)
			}
		}
		if syncNode, ok := tt.AccessNamed("领先 2、落后 1（相对 main）"); !ok || syncNode.Description != "同步状态" {
			t.Fatalf("sync summary description = %q, want %q", syncNode.Description, "同步状态")
		}
	})
}

func TestGitPanelBranchTooltip(t *testing.T) {
	const branch = "feature/improve-standalone-editor-navigation-and-selection"
	for _, tc := range []struct {
		name                    string
		width                   int
		branch, detail, wantTip string
	}{
		{"fits", 720, "main", "", ""},
		{"truncated", 340, branch, "", branch},
		{"detached", 720, "HEAD", "Detached at a1b2c3d", "Detached at a1b2c3d"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state threadpanel.GitState
			data := threadpanel.GitData{Branch: tc.branch, DetachedHeadDetail: tc.detail}
			tt := newGitPanelTester(t, theme.AppearanceLight, "en", tc.width, 540, func() {
				threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{Width: float32(tc.width)})
			})
			info, ok := tt.AccessNamed(tc.branch)
			if !ok {
				t.Fatalf("missing branch %q", tc.branch)
			}
			if info.Description != tc.detail {
				t.Errorf("branch description = %q, want %q", info.Description, tc.detail)
			}
			tt.MoveTo(info.Bounds.Center())
			tt.Advance(time.Second)
			if tip, shown := tt.AccessByRole(ui.RoleTooltip, ""); shown != (tc.wantTip != "") || tip.Name != tc.wantTip {
				t.Errorf("branch tooltip shown=%v text=%q, want %q", shown, tip.Name, tc.wantTip)
			}
		})
	}
}

func TestGitPanelBasePickerVisibilityAndSelection(t *testing.T) {
	t.Run("default-branch-hides-picker", func(t *testing.T) {
		var state threadpanel.GitState
		data := sampleGitData()
		data.Branch = "main"
		data.OnDefaultBranch = true
		data.SyncState = threadpanel.GitSyncClean
		tt := newGitPanelTester(t, theme.AppearanceLight, "en", 340, 540, func() {
			threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{Width: 340})
		})
		if _, ok := tt.AccessNamed("Compare base"); ok {
			t.Fatal("Compare base picker must be hidden on default branch")
		}
		if _, ok := tt.AccessNamed("Working tree clean"); !ok {
			t.Fatal("missing clean sync phrasing")
		}
	})

	t.Run("empty-options-hides-picker", func(t *testing.T) {
		var state threadpanel.GitState
		data := sampleGitData()
		data.BaseOptions = nil
		tt := newGitPanelTester(t, theme.AppearanceDark, "en", 340, 540, func() {
			threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{Width: 340})
		})
		if _, ok := tt.AccessNamed("Compare base"); ok {
			t.Fatal("Compare base picker must be hidden when BaseOptions is empty")
		}
	})

	t.Run("non-default-branch-fires-OnSelectBase", func(t *testing.T) {
		var state threadpanel.GitState
		data := sampleGitData()
		var picked []string
		tt := newGitPanelTester(t, theme.AppearanceLight, "en", 400, 540, func() {
			threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{
				Width: 400,
				OnSelectBase: func(id string) {
					picked = append(picked, id)
					data.BaseBranch = id
					state.Refresh()
				},
			})
		})

		combo, ok := tt.AccessByRole(ui.RoleComboBox, "Compare base")
		if !ok {
			t.Fatal("missing Compare base combobox")
		}
		tt.ClickAt(ui.Point{X: combo.Bounds.X + combo.Bounds.W/2, Y: combo.Bounds.Y + combo.Bounds.H/2})
		tt.Type("release")
		if state.BaseQuery != "release" {
			t.Fatalf("BaseQuery = %q, want %q", state.BaseQuery, "release")
		}
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyEnter)

		if len(picked) != 1 || picked[0] != "release/1.2" {
			t.Fatalf("picked = %v, want [release/1.2]", picked)
		}
		if data.BaseBranch != "release/1.2" {
			t.Fatalf("BaseBranch = %q, want release/1.2", data.BaseBranch)
		}
	})
}

func TestGitPanelPrimaryActionDisabledReasonAndDeduplicatedMenu(t *testing.T) {
	var state threadpanel.GitState
	data := sampleGitData()
	data.PrimaryAction = threadpanel.GitPrimaryAction{
		ID:             "commit",
		Label:          "Commit",
		Disabled:       true,
		DisabledReason: "Enter a commit message first",
	}

	var primaryCalls []struct{ id, msg string }
	var menuCalls []string

	tt := newGitPanelTester(t, theme.AppearanceDark, "en", 380, 600, func() {
		threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{
			Width: 380,
			OnPrimaryAction: func(actionID, message string) {
				primaryCalls = append(primaryCalls, struct{ id, msg string }{actionID, message})
			},
			OnMenuAction: func(actionID string) {
				menuCalls = append(menuCalls, actionID)
			},
		})
	})

	// Disabled reason caption is visible and clicking the disabled CTA does nothing.
	if _, ok := tt.AccessNamed("Enter a commit message first"); !ok {
		t.Fatal("missing disabled reason caption")
	}
	if err := tt.Click("Commit"); err != nil {
		t.Fatalf("click disabled Commit: %v", err)
	}
	if len(primaryCalls) != 0 {
		t.Fatalf("disabled primary action fired: %v", primaryCalls)
	}

	// Open overflow menu: duplicate ID ("commit") must be omitted, enabled items fire.
	if err := tt.Click("More Git actions"); err != nil {
		t.Fatalf("open overflow menu: %v", err)
	}
	if _, dup := tt.AccessByRole(ui.RoleMenuItem, "Commit"); dup {
		t.Fatal("overflow menu must omit action sharing PrimaryAction.ID")
	}
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Amend last commit"); !ok {
		t.Fatal("missing non-duplicate menu action Amend last commit")
	}
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Force push"); !ok {
		t.Fatal("missing disabled danger menu action Force push")
	}
	// Clicking disabled menu action must not fire callback.
	_ = tt.Click("Force push")
	if len(menuCalls) != 0 {
		t.Fatalf("disabled menu item fired: %v", menuCalls)
	}
	if err := tt.Click("Amend last commit"); err != nil {
		t.Fatalf("click Amend last commit: %v", err)
	}
	if len(menuCalls) != 1 || menuCalls[0] != "amend" {
		t.Fatalf("menuCalls = %v, want [amend]", menuCalls)
	}

	// Type a commit message, enable primary CTA, and click it.
	if err := tt.Click("Commit message"); err != nil {
		t.Fatalf("focus commit message: %v", err)
	}
	tt.Type("Fix timeline spacing")
	data.PrimaryAction.Disabled = false
	data.PrimaryAction.DisabledReason = ""
	state.Refresh()
	tt.Frame()

	if _, ok := tt.AccessNamed("Enter a commit message first"); ok {
		t.Fatal("disabled reason should hide once enabled")
	}
	if err := tt.Click("Commit"); err != nil {
		t.Fatalf("click enabled Commit: %v", err)
	}
	if len(primaryCalls) != 1 || primaryCalls[0].id != "commit" || primaryCalls[0].msg != "Fix timeline spacing" {
		t.Fatalf("primaryCalls = %v, want [{commit Fix timeline spacing}]", primaryCalls)
	}

	// Running state shows elapsed duration and suppresses activation.
	data.PrimaryAction.Running = true
	data.PrimaryAction.RunningSince = data.Now.Add(-75 * time.Second)
	state.Refresh()
	tt.Frame()
	if _, ok := tt.AccessNamed("01:15"); !ok {
		t.Fatal("missing inline elapsed duration 01:15 while running")
	}
	_ = tt.Click("Commit")
	if len(primaryCalls) != 1 {
		t.Fatalf("running primary action fired again: %v", primaryCalls)
	}

	// ShowCommitBox false omits commit message editor while retaining primary button.
	data.ShowCommitBox = false
	data.PrimaryAction.Running = false
	data.PrimaryAction.Label = "Push"
	data.PrimaryAction.ID = "push"
	state.Refresh()
	tt.Frame()
	if _, ok := tt.AccessNamed("Commit message"); ok {
		t.Fatal("commit box should be hidden when ShowCommitBox is false")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Push"); !ok {
		t.Fatal("primary CTA should remain visible when ShowCommitBox is false")
	}
}

func TestGitPanelCommitSelectionNarrowDrillDownAndWideFileClick(t *testing.T) {
	t.Run("narrow-drill-down-and-back", func(t *testing.T) {
		var state threadpanel.GitState
		data := sampleGitData()
		var selectedSHAs []string
		var openedFiles []string

		tt := newGitPanelTester(t, theme.AppearanceLight, "en", 340, 640, func() {
			threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{
				Width:          340,
				OnSelectCommit: func(sha string) { selectedSHAs = append(selectedSHAs, sha) },
				OnOpenCommitFile: func(sha, path string) {
					openedFiles = append(openedFiles, sha+":"+path)
				},
			})
		})

		if err := tt.Click("Add Git inspector summary rows"); err != nil {
			t.Fatalf("activate commit: %v", err)
		}
		if !state.DetailOpen {
			t.Fatal("activating a commit in narrow mode must open detail view")
		}
		if state.SelectedSHA != data.Commits[0].SHA {
			t.Fatalf("SelectedSHA = %q, want %q", state.SelectedSHA, data.Commits[0].SHA)
		}
		if len(selectedSHAs) != 1 || selectedSHAs[0] != data.Commits[0].SHA {
			t.Fatalf("selectedSHAs = %v, want [%s]", selectedSHAs, data.Commits[0].SHA)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Back"); !ok {
			t.Fatal("missing Back button in narrow drill-down bar")
		}
		if _, ok := tt.AccessNamed("Dev A"); !ok {
			t.Fatal("missing commit author in detail view")
		}
		if !tt.HasText("ui/threadpanel") {
			t.Fatal("missing relative directory context in narrow commit detail")
		}
		if err := tt.Click("git.go"); err != nil {
			t.Fatalf("click commit file in narrow detail: %v", err)
		}
		wantFile := data.Commits[0].SHA + ":ui/threadpanel/git.go"
		if len(openedFiles) != 1 || openedFiles[0] != wantFile {
			t.Fatalf("openedFiles = %v, want [%s]", openedFiles, wantFile)
		}

		// Copy full SHA inside detail view.
		if err := tt.Click("Copy commit SHA"); err != nil {
			t.Fatalf("copy SHA in detail: %v", err)
		}
		if tt.Clipboard() != data.Commits[0].SHA {
			t.Fatalf("clipboard = %q, want %q", tt.Clipboard(), data.Commits[0].SHA)
		}

		// Back returns to list while keeping SelectedSHA.
		if err := tt.Click("Back"); err != nil {
			t.Fatalf("click Back: %v", err)
		}
		if state.DetailOpen {
			t.Fatal("Back must close narrow detail view")
		}
		if state.SelectedSHA != data.Commits[0].SHA {
			t.Fatalf("Back cleared SelectedSHA: got %q", state.SelectedSHA)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Wire commit timeline copy action"); !ok {
			t.Fatal("expected commit list after returning via Back")
		}
	})

	t.Run("wide-master-detail-and-file-click", func(t *testing.T) {
		var state threadpanel.GitState
		data := sampleGitData()
		var openedFiles []string

		tt := newGitPanelTester(t, theme.AppearanceBlack, "en", 720, 640, func() {
			threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{
				Width: 720,
				OnOpenCommitFile: func(sha, path string) {
					openedFiles = append(openedFiles, sha+":"+path)
				},
			})
		})

		if _, ok := tt.AccessNamed("Select a commit to inspect its files"); !ok {
			t.Fatal("missing unselected wide detail placeholder")
		}
		if err := tt.Click("Add Git inspector summary rows"); err != nil {
			t.Fatalf("select first commit: %v", err)
		}
		if state.DetailOpen {
			t.Fatal("wide mode commit selection must not flip narrow DetailOpen")
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Back"); ok {
			t.Fatal("wide mode must not render narrow drill-back bar")
		}
		if _, ok := tt.AccessNamed("Dev A"); !ok {
			t.Fatal("wide detail pane missing author")
		}
		if err := tt.Click("git_types.go"); err != nil {
			t.Fatalf("click commit file in wide detail: %v", err)
		}
		want := data.Commits[0].SHA + ":ui/threadpanel/git_types.go"
		if len(openedFiles) != 1 || openedFiles[0] != want {
			t.Fatalf("openedFiles = %v, want [%s]", openedFiles, want)
		}

		// Switch selection to the second commit.
		if err := tt.Click("Wire commit timeline copy action"); err != nil {
			t.Fatalf("select second commit: %v", err)
		}
		if _, ok := tt.AccessNamed("Dev B"); !ok {
			t.Fatal("wide detail pane did not update to second commit")
		}

		// Hover-reveal copy path button in commit detail file row.
		if !tt.HasText("tests/threadpanel") {
			t.Fatal("missing directory context for second commit file row")
		}
		fileRow, ok := tt.AccessByRole(ui.RoleButton, "git_test.go")
		if !ok {
			t.Fatal("missing second commit file row")
		}
		tt.MoveTo(ui.Point{X: fileRow.Bounds.X + fileRow.Bounds.W/2, Y: fileRow.Bounds.Y + fileRow.Bounds.H/2})
		if err := tt.Click("Copy path"); err != nil {
			t.Fatalf("click hover copy path: %v", err)
		}
		if tt.Clipboard() != "tests/threadpanel/git_test.go" {
			t.Fatalf("clipboard = %q, want tests/threadpanel/git_test.go", tt.Clipboard())
		}
	})

	t.Run("commit-preview-limit-expands-and-collapses", func(t *testing.T) {
		var state threadpanel.GitState
		now := sampleGitNow()
		data := sampleGitData()
		data.Commits = nil
		for i := range 8 {
			data.Commits = append(data.Commits, threadpanel.GitCommit{
				SHA:       fmt.Sprintf("%040x", i+1),
				Subject:   fmt.Sprintf("Commit item %d", i+1),
				Author:    "Dev",
				Timestamp: now.Add(-time.Duration(i+1) * time.Minute),
			})
		}

		tt := newGitPanelTester(t, theme.AppearanceLight, "en", 360, 720, func() {
			threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{Width: 360})
		})
		if _, ok := tt.AccessByRole(ui.RoleButton, "Commit item 6"); ok {
			t.Fatal("commit list > 6 must collapse to 5 visible commits by default")
		}
		if err := tt.Click("Show 3 more"); err != nil {
			t.Fatalf("expand commits: %v", err)
		}
		if !state.CommitsExpanded {
			t.Fatal("CommitsExpanded should be true after clicking Show 3 more")
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Commit item 8"); !ok {
			t.Fatal("missing 8th commit after expanding")
		}
		if err := tt.Click("Show less"); err != nil {
			t.Fatalf("collapse commits: %v", err)
		}
		if state.CommitsExpanded {
			t.Fatal("CommitsExpanded should be false after clicking Show less")
		}
	})
}

func TestGitPanelEmptyAndWarningStates(t *testing.T) {
	for _, width := range []int{340, 720} {
		t.Run(fmt.Sprintf("empty-%d", width), func(t *testing.T) {
			state := threadpanel.GitState{
				SelectedSHA: "stale-sha",
				DetailOpen:  true,
			}
			data := threadpanel.GitData{
				Branch:             "HEAD",
				DetachedHeadDetail: "Detached at a1b2c3d",
				BaseBranch:         "main",
				SyncState:          threadpanel.GitSyncWarning,
				SyncWarning:        "Remote unreachable; showing cached counts",
				Ahead:              1,
				Behind:             0,
				Now:                sampleGitNow(),
			}
			tt := newGitPanelTester(t, theme.AppearanceLight, "en", width, 540, func() {
				threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{
					Width: float32(width),
				})
			})
			if info, ok := tt.AccessNamed(data.Branch); !ok || info.Description != data.DetachedHeadDetail {
				t.Errorf("branch description = %q, want %q", info.Description, data.DetachedHeadDetail)
			}
			if _, ok := tt.AccessNamed("No commits ahead of base"); !ok {
				t.Fatal("missing empty commits state")
			}
			if _, ok := tt.AccessNamed("1 ahead, 0 behind main"); !ok {
				t.Fatal("sync warning should retain last-known status wording")
			}
			if _, ok := tt.AccessNamed("Remote unreachable; showing cached counts"); !ok {
				t.Fatal("missing sync warning caption")
			}
			if _, ok := tt.AccessNamed("Changed files (0)"); ok {
				t.Fatal("changes bridge row must be hidden when ChangedCount is 0")
			}
		})
	}

	t.Run("even-and-conflict-sync-states", func(t *testing.T) {
		var state threadpanel.GitState
		data := threadpanel.GitData{
			Branch:     "feature/clean",
			BaseBranch: "main",
			SyncState:  threadpanel.GitSyncEven,
		}
		tt := newGitPanelTester(t, theme.AppearanceLight, "en", 340, 480, func() {
			threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{Width: 340})
		})
		if _, ok := tt.AccessNamed("Even with main"); !ok {
			t.Fatal("missing Even with main phrasing")
		}
		data.SyncState = threadpanel.GitSyncConflict
		data.SyncWarning = "Rebase conflict in git.go"
		state.Refresh()
		tt.Frame()
		if _, ok := tt.AccessNamed("Even with main"); !ok {
			t.Fatal("conflict state should retain last-known sync summary")
		}
		if _, ok := tt.AccessNamed("Rebase conflict in git.go"); !ok {
			t.Fatal("missing conflict warning caption")
		}
	})

	t.Run("zero-value-data-no-panic", func(t *testing.T) {
		var state threadpanel.GitState
		tt := newGitPanelTester(t, theme.AppearanceDark, "en", 340, 480, func() {
			threadpanel.GitPanel(&state, ui.NewSignal(&threadpanel.GitData{}), threadpanel.GitOptions{Width: 340})
		})
		if _, ok := tt.AccessNamed("Working tree clean"); !ok {
			t.Fatal("zero-value GitData should render calm clean status")
		}
		if _, ok := tt.AccessNamed("No commits ahead of base"); !ok {
			t.Fatal("zero-value GitData should render calm empty commits state")
		}
	})

	t.Run("nil-state-panics", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic on nil GitState")
			}
		}()
		panelTester(t, func() {
			threadpanel.GitPanel(nil, ui.NewSignal(&threadpanel.GitData{}), threadpanel.GitOptions{Width: 340})
		}, 340, 480)
	})
}

func TestGitPanelStageAwareAIGenerateAndSecondaryAction(t *testing.T) {
	var state threadpanel.GitState
	data := sampleGitData()
	genCalls := 0
	var secondaryCalls []string

	tt := newGitPanelTester(t, theme.AppearanceLight, "en", 380, 620, func() {
		threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{
			Width: 380,
			OnGenerateCommitMessage: func() {
				genCalls++
				state.CommitMessage = "Refine Git panel action zone"
				state.Refresh()
			},
			OnSecondaryAction: func(actionID string) {
				secondaryCalls = append(secondaryCalls, actionID)
			},
		})
	})

	if err := tt.Click("AI Generate"); err != nil {
		t.Fatalf("click AI Generate: %v", err)
	}
	if genCalls != 1 || state.CommitMessage != "Refine Git panel action zone" {
		t.Fatalf("after AI Generate: calls=%d msg=%q", genCalls, state.CommitMessage)
	}

	// Busy state suppresses additional AI generate calls.
	data.GeneratingCommitMessage = true
	state.Refresh()
	tt.Frame()
	_ = tt.Click("AI Generate")
	if genCalls != 1 {
		t.Fatalf("busy AI Generate fired again: calls=%d", genCalls)
	}

	// Clean & ahead stage hides commit box + AI Generate and renders SecondaryAction beside PrimaryAction.
	data.GeneratingCommitMessage = false
	data.ShowCommitBox = false
	data.ChangedCount = 0
	data.PrimaryAction = threadpanel.GitPrimaryAction{ID: "push", Label: "Push branch"}
	data.SecondaryAction = &threadpanel.GitPrimaryAction{ID: "create-pr", Label: "Create PR"}
	state.Refresh()
	tt.Frame()

	if _, ok := tt.AccessNamed("AI Generate"); ok {
		t.Fatal("AI Generate must hide when ShowCommitBox is false")
	}
	if err := tt.Click("Create PR"); err != nil {
		t.Fatalf("click secondary action Create PR: %v", err)
	}
	if len(secondaryCalls) != 1 || secondaryCalls[0] != "create-pr" {
		t.Fatalf("secondaryCalls = %v, want [create-pr]", secondaryCalls)
	}

	// Disabled secondary action does not fire.
	data.SecondaryAction.Disabled = true
	state.Refresh()
	tt.Frame()
	_ = tt.Click("Create PR")
	if len(secondaryCalls) != 1 {
		t.Fatalf("disabled secondary action fired: %v", secondaryCalls)
	}
}

func TestGitPanelPickFilesDisclosureAndPartialStaging(t *testing.T) {
	t.Run("collapsed-by-default-and-toggles", func(t *testing.T) {
		var state threadpanel.GitState
		data := sampleGitData()
		data.CommitFiles = []threadpanel.GitFileSelection{
			{Path: "internal/review/view.go", Staged: true, Added: 14, Deleted: 4},
			{Path: "internal/review/scope.go", Staged: false, Added: 11, Deleted: 0},
		}
		var toggled []string
		tt := newGitPanelTester(t, theme.AppearanceDark, "en", 380, 680, func() {
			threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{
				Width: 380,
				OnToggleCommitFile: func(path string, included bool) {
					toggled = append(toggled, fmt.Sprintf("%s=%v", path, included))
					for i := range data.CommitFiles {
						if data.CommitFiles[i].Path == path {
							data.CommitFiles[i].Staged = included
						}
					}
					state.Refresh()
				},
			})
		})

		if tt.HasText("scope.go") {
			t.Fatal("Pick files to commit should be collapsed by default")
		}
		if err := tt.Click("Pick files to commit (1/2)"); err != nil {
			t.Fatalf("expand file picker: %v", err)
		}
		tt.Advance(time.Second)
		tt.Frame()
		if !state.PickFilesOpen {
			t.Fatal("PickFilesOpen should be true after clicking header")
		}
		if !tt.HasText("view.go") || !tt.HasText("scope.go") {
			t.Fatal("expanded picker missing commit file basenames")
		}
		cb, ok := tt.AccessByRole(ui.RoleCheckBox, "internal/review/scope.go")
		if !ok {
			t.Fatal("missing checkbox for internal/review/scope.go")
		}
		tt.ClickAt(ui.Point{X: cb.Bounds.X + cb.Bounds.W/2, Y: cb.Bounds.Y + cb.Bounds.H/2})
		if len(toggled) != 1 || toggled[0] != "internal/review/scope.go=true" {
			t.Fatalf("toggled = %v, want [internal/review/scope.go=true]", toggled)
		}
		if !tt.HasText("Pick files to commit (2/2)") {
			t.Fatal("picker count did not update to (2/2)")
		}
		// Keyboard Space on the focused checkbox also triggers OnToggleCommitFile.
		tt.Key(0, ui.KeySpace)
		if len(toggled) != 2 || toggled[1] != "internal/review/scope.go=false" {
			t.Fatalf("after Space toggle: toggled = %v, want [..., internal/review/scope.go=false]", toggled)
		}
	})

	t.Run("external-partial-staging-auto-expands-with-note", func(t *testing.T) {
		var state threadpanel.GitState
		data := sampleGitData()
		data.ExternalPartialStaging = true
		data.CommitFiles = []threadpanel.GitFileSelection{
			{Path: "internal/review/view.go", Staged: true, Added: 14, Deleted: 4},
			{Path: "internal/review/scope.go", Staged: false, Added: 11, Deleted: 0},
		}
		tt := newGitPanelTester(t, theme.AppearanceLight, "en", 380, 680, func() {
			threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{Width: 380})
		})
		if !tt.HasText("Partial staging detected from terminal") {
			t.Fatal("missing external partial staging note")
		}
		if !tt.HasText("view.go") || !tt.HasText("scope.go") {
			t.Fatal("ExternalPartialStaging should expand commit file picker automatically")
		}
	})
}

func TestGitPanelActionMenuCommandReasonAndHoldConfirm(t *testing.T) {
	var state threadpanel.GitState
	data := sampleGitData()
	data.MenuActions = []threadpanel.GitMenuAction{
		{ID: "fetch", Label: "Fetch remote", Command: "git fetch", Icon: icons.RefreshCw(), Section: 0},
		{ID: "push", Label: "Push branch", Command: "git push", Disabled: true, Reason: "No local commits", Section: 1},
		{ID: "discard", Label: "Discard all changes", Command: "git checkout -- .", Icon: icons.Trash2(), Danger: true, Section: 2, HoldDuration: 600 * time.Millisecond},
	}
	var calls []string
	tt := newGitPanelTester(t, theme.AppearanceDark, "en", 420, 640, func() {
		threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{
			Width:        420,
			OnMenuAction: func(id string) { calls = append(calls, id) },
		})
	})

	if err := tt.Click("More Git actions"); err != nil {
		t.Fatalf("open ActionMenu: %v", err)
	}
	for _, want := range []string{"git fetch", "git checkout -- .", "No local commits"} {
		if !tt.HasText(want) {
			t.Fatalf("ActionMenu missing %q", want)
		}
	}

	discardItem, ok := tt.AccessByRole(ui.RoleMenuItem, "Discard all changes")
	if !ok {
		t.Fatal("missing Discard all changes menu item")
	}
	dx, dy := discardItem.Bounds.X+discardItem.Bounds.W/2, discardItem.Bounds.Y+discardItem.Bounds.H/2

	// Releasing past the midpoint must still cancel the discard.
	tt.MoveTo(ui.Point{X: dx, Y: dy})
	tt.Press(ui.Point{X: dx, Y: dy}, 0)
	tt.Advance(400 * time.Millisecond)
	tt.Release(ui.Point{X: dx, Y: dy})
	tt.Frame()
	if len(calls) != 0 {
		t.Fatalf("short press fired hold action prematurely: %v", calls)
	}

	// Continuous hold >= 600ms fires discard once.
	if item, stillOpen := tt.AccessByRole(ui.RoleMenuItem, "Discard all changes"); stillOpen {
		dx, dy = item.Bounds.X+item.Bounds.W/2, item.Bounds.Y+item.Bounds.H/2
	} else {
		if err := tt.Click("More Git actions"); err != nil {
			t.Fatalf("reopen ActionMenu: %v", err)
		}
		item, ok = tt.AccessByRole(ui.RoleMenuItem, "Discard all changes")
		if !ok {
			t.Fatal("missing Discard all changes after reopen")
		}
		dx, dy = item.Bounds.X+item.Bounds.W/2, item.Bounds.Y+item.Bounds.H/2
	}
	tt.MoveTo(ui.Point{X: dx, Y: dy})
	tt.Press(ui.Point{X: dx, Y: dy}, 0)
	for range 8 {
		tt.Advance(100 * time.Millisecond)
	}
	tt.Release(ui.Point{X: dx, Y: dy})
	tt.Frame()
	if len(calls) != 1 || calls[0] != "discard" {
		t.Fatalf("after 600ms hold: calls = %v, want [discard]", calls)
	}
}

func TestGitPanelCommitDetailOpenDiffAndInlineQuickPreview(t *testing.T) {
	var state threadpanel.GitState
	data := sampleGitData()
	data.Commits[0].Files[0].Language = "go"
	data.Commits[0].Files[0].OldText = "package threadpanel\n\nfunc oldSummary() string { return \"old\" }\n"
	data.Commits[0].Files[0].NewText = "package threadpanel\n\nfunc newSummary() string { return \"updated\" }\n"
	state.SelectedSHA = data.Commits[0].SHA

	var openDiffSHAs []string
	tt := newGitPanelTester(t, theme.AppearanceBlack, "en", 760, 680, func() {
		threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{
			Width:            760,
			OnOpenCommitDiff: func(sha string) { openDiffSHAs = append(openDiffSHAs, sha) },
			OnOpenCommitFile: func(string, string) {},
		})
	})

	if err := tt.Click("Open full diff in Changes"); err != nil {
		t.Fatalf("click Open full diff in Changes: %v", err)
	}
	if len(openDiffSHAs) != 1 || openDiffSHAs[0] != data.Commits[0].SHA {
		t.Fatalf("openDiffSHAs = %v, want [%s]", openDiffSHAs, data.Commits[0].SHA)
	}

	// Verify basename title, muted dir context, and painted FileTypePalette leading glyph.
	fileBtn, ok := tt.AccessByRole(ui.RoleButton, "git.go")
	if !ok {
		t.Fatal("missing basename file row button git.go")
	}
	if !tt.HasText("ui/threadpanel") {
		t.Fatal("missing relative directory context ui/threadpanel")
	}
	img := tt.Image()
	paintedLeading := false
	scanLeft := max(0, int(fileBtn.Bounds.X)-24)
	scanRight := max(scanLeft+1, int(fileBtn.Bounds.X)-2)
	scanTop := max(0, int(fileBtn.Bounds.Y))
	scanBot := min(img.Bounds().Max.Y, int(fileBtn.Bounds.Y+fileBtn.Bounds.H))
	for y := scanTop; y < scanBot && !paintedLeading; y++ {
		for x := scanLeft; x < scanRight; x++ {
			px := img.RGBAAt(x, y)
			if px.R > 25 || px.G > 25 || px.B > 25 {
				paintedLeading = true
				break
			}
		}
	}
	if !paintedLeading {
		t.Fatal("expected painted FileTypePalette leading icon to the left of git.go in OLED mode")
	}

	// Hover file row to reveal inline quick-preview toggle, open it, then close it.
	hasAccessSubstr := func(substr string) bool {
		for _, n := range tt.AccessAll() {
			if strings.Contains(n.Name, substr) || strings.Contains(n.Value, substr) {
				return true
			}
		}
		return false
	}
	tt.MoveTo(ui.Point{X: fileBtn.Bounds.X + fileBtn.Bounds.W/2, Y: fileBtn.Bounds.Y + fileBtn.Bounds.H/2})
	if err := tt.Click("Quick preview diff: ui/threadpanel/git.go"); err != nil {
		t.Fatalf("open inline diff preview: %v", err)
	}
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Hide diff preview: ui/threadpanel/git.go"); !ok {
		t.Fatal("inline diff quick preview did not toggle to open state")
	}
	if !hasAccessSubstr("newSummary") {
		t.Fatal("inline quick preview did not render updated diff line")
	}
	if err := tt.Click("Hide diff preview: ui/threadpanel/git.go"); err != nil {
		t.Fatalf("close inline diff preview: %v", err)
	}
	tt.Frame()
	if hasAccessSubstr("newSummary") {
		t.Fatal("inline quick preview remained mounted after closing")
	}
}

func TestGitPanelFitViewport(t *testing.T) {
	var state threadpanel.GitState
	data := sampleGitData()
	data.Commits = make([]threadpanel.GitCommit, 40)
	for i := range data.Commits {
		data.Commits[i] = threadpanel.GitCommit{
			SHA:       fmt.Sprintf("%040x", i+1),
			ShortSHA:  fmt.Sprintf("%07x", i+1),
			Subject:   fmt.Sprintf("Commit #%02d", i+1),
			Author:    "Dev-01",
			Timestamp: data.Now.Add(-time.Duration(i+1) * time.Minute),
		}
	}

	tt := newGitPanelTester(t, theme.AppearanceDark, "en", 360, 900, func() {
		threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{
			Width:         360,
			FitViewport:   true,
			OnOpenChanges: func() {},
		})
	})
	tt.Frame()

	lim900 := state.GitAutoCommitLimit()
	if lim900 <= 5 || lim900 >= len(data.Commits) {
		t.Fatalf("expected FitViewport limit > 5 and < %d at 900 DIP, got %d", len(data.Commits), lim900)
	}
	if state.Scroll.MaxY() > 1 {
		t.Fatalf("expected zero scroll overflow at 900 DIP before expanding, got MaxY=%.1f", state.Scroll.MaxY())
	}

	// Growing the viewport height reveals more commits automatically before folding.
	tt.Resize(360, 1200)
	tt.Frame()
	tt.Frame()
	lim1200 := state.GitAutoCommitLimit()
	if lim1200 <= lim900 || lim1200 >= len(data.Commits) {
		t.Fatalf("expected taller viewport to fit more commits while still folding: lim900=%d lim1200=%d", lim900, lim1200)
	}

	// Clicking Show N more expands all commits and preserves quota stability while scrolled.
	moreLabel := fmt.Sprintf("Show %d more", len(data.Commits)-lim1200)
	if err := tt.Click(moreLabel); err != nil {
		t.Fatalf("click %q: %v", moreLabel, err)
	}
	tt.Frame()
	if !state.CommitsExpanded || !tt.HasText("Commit #40") || !tt.HasText("Show less") {
		t.Fatalf("expected expanded commits with Commit #40 and Show less, expanded=%v", state.CommitsExpanded)
	}

	// Scrolling down while expanded must not drift the baseline FitViewport limit.
	state.Scroll.ScrollTo(0, 120)
	tt.Frame()
	if got := state.GitAutoCommitLimit(); got != lim1200 {
		t.Fatalf("scrolling must not drift FitViewport limit: got %d want %d", got, lim1200)
	}
}

func TestGitWideEnterFollowsArrowSelection(t *testing.T) {
	var state threadpanel.GitState
	data := sampleGitData()
	tt := newGitPanelTester(t, theme.AppearanceDark, "en", 760, 640, func() {
		threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{Width: 760})
	})
	row, ok := tt.AccessByRole(ui.RoleListItem, data.Commits[0].Subject)
	if !ok {
		t.Fatal("missing first commit")
	}
	tt.ClickAt(ui.Point{X: row.Bounds.X + 44, Y: row.Bounds.Center().Y})
	if state.SelectedSHA != data.Commits[0].SHA {
		t.Fatal("title click did not select first commit")
	}
	tt.Key(0, ui.KeyDown)
	if state.SelectedSHA != data.Commits[1].SHA {
		t.Fatal("Down did not select second commit")
	}
	tt.Key(0, ui.KeyEnter)
	if state.SelectedSHA != data.Commits[1].SHA {
		t.Fatalf("Enter changed selection to %q", state.SelectedSHA)
	}
}
