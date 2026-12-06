package threadpanel_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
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

func newGitPanelTester(mode theme.AppearanceMode, locale string, width, height int, build func(c *ui.Context)) *ui.Tester {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		tok := theme.TokensOf(c)
		ui.Column(c).Fill().Background(tok.Surface.Canvas).Children(func() {
			build(c)
		})
	}, width, height)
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
				tt := newGitPanelTester(m.mode, "en", w.width, 640, func(c *ui.Context) {
					threadpanel.GitPanel(c, &state, data, threadpanel.GitOptions{
						Width:         float32(w.width),
						ReduceMotion:  true,
						OnOpenChanges: func() { openedChanges++ },
					})
				})

				if _, ok := tt.Access("feature/inspector/git-panel"); !ok {
					t.Fatal("missing branch readout")
				}
				if _, ok := tt.Access("2 ahead, 1 behind main"); !ok {
					t.Fatal("missing sync status text")
				}
				if _, ok := tt.AccessByRole(ui.RoleButton, "Commit"); !ok {
					t.Fatal("missing primary Commit button")
				}
				if _, ok := tt.AccessByRole(ui.RoleButton, "Changed files (3)"); !ok {
					t.Fatal("missing changed files bridge row")
				}
				if _, ok := tt.AccessByRole(ui.RoleButton, "Add Git inspector summary rows"); !ok {
					t.Fatal("missing first commit row")
				}

				_, hasSelectPrompt := tt.Access("Select a commit to inspect its files")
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
				tt.ClickAt(copyBranch.Bounds.X+copyBranch.Bounds.W/2, copyBranch.Bounds.Y+copyBranch.Bounds.H/2)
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
		tt := newGitPanelTester(theme.AppearanceLight, "zh-Hans", 720, 640, func(c *ui.Context) {
			threadpanel.GitPanel(c, &state, data, threadpanel.GitOptions{Width: 720, ReduceMotion: true})
		})
		for _, want := range []string{"分支", "比较基准", "同步状态", "提交记录", "选择一条提交查看详情与改动文件"} {
			if _, ok := tt.Access(want); !ok {
				t.Fatalf("missing zh-Hans label %q", want)
			}
		}
	})
}

func TestGitPanelBasePickerVisibilityAndSelection(t *testing.T) {
	t.Run("default-branch-hides-picker", func(t *testing.T) {
		var state threadpanel.GitState
		data := sampleGitData()
		data.Branch = "main"
		data.OnDefaultBranch = true
		data.SyncState = threadpanel.GitSyncClean
		tt := newGitPanelTester(theme.AppearanceLight, "en", 340, 540, func(c *ui.Context) {
			threadpanel.GitPanel(c, &state, data, threadpanel.GitOptions{Width: 340, ReduceMotion: true})
		})
		if _, ok := tt.Access("Compare base"); ok {
			t.Fatal("Compare base picker must be hidden on default branch")
		}
		if _, ok := tt.Access("Working tree clean"); !ok {
			t.Fatal("missing clean sync phrasing")
		}
	})

	t.Run("empty-options-hides-picker", func(t *testing.T) {
		var state threadpanel.GitState
		data := sampleGitData()
		data.BaseOptions = nil
		tt := newGitPanelTester(theme.AppearanceDark, "en", 340, 540, func(c *ui.Context) {
			threadpanel.GitPanel(c, &state, data, threadpanel.GitOptions{Width: 340, ReduceMotion: true})
		})
		if _, ok := tt.Access("Compare base"); ok {
			t.Fatal("Compare base picker must be hidden when BaseOptions is empty")
		}
	})

	t.Run("non-default-branch-fires-OnSelectBase", func(t *testing.T) {
		var state threadpanel.GitState
		data := sampleGitData()
		var picked []string
		tt := newGitPanelTester(theme.AppearanceLight, "en", 400, 540, func(c *ui.Context) {
			threadpanel.GitPanel(c, &state, data, threadpanel.GitOptions{
				Width:        400,
				ReduceMotion: true,
				OnSelectBase: func(id string) {
					picked = append(picked, id)
					data.BaseBranch = id
				},
			})
		})

		combo, ok := tt.AccessByRole(ui.RoleComboBox, "Compare base")
		if !ok {
			t.Fatal("missing Compare base combobox")
		}
		tt.ClickAt(combo.Bounds.X+combo.Bounds.W/2, combo.Bounds.Y+combo.Bounds.H/2)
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

	tt := newGitPanelTester(theme.AppearanceDark, "en", 380, 600, func(c *ui.Context) {
		threadpanel.GitPanel(c, &state, data, threadpanel.GitOptions{
			Width:        380,
			ReduceMotion: true,
			OnPrimaryAction: func(actionID, message string) {
				primaryCalls = append(primaryCalls, struct{ id, msg string }{actionID, message})
			},
			OnMenuAction: func(actionID string) {
				menuCalls = append(menuCalls, actionID)
			},
		})
	})

	// Disabled reason caption is visible and clicking the disabled CTA does nothing.
	if _, ok := tt.Access("Enter a commit message first"); !ok {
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
	tt.Frame()

	if _, ok := tt.Access("Enter a commit message first"); ok {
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
	tt.Frame()
	if _, ok := tt.Access("01:15"); !ok {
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
	tt.Frame()
	if _, ok := tt.Access("Commit message"); ok {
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

		tt := newGitPanelTester(theme.AppearanceLight, "en", 340, 640, func(c *ui.Context) {
			threadpanel.GitPanel(c, &state, data, threadpanel.GitOptions{
				Width:          340,
				ReduceMotion:   true,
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
		if _, ok := tt.Access("Dev A"); !ok {
			t.Fatal("missing commit author in detail view")
		}
		if err := tt.Click("ui/threadpanel/git.go"); err != nil {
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

		tt := newGitPanelTester(theme.AppearanceBlack, "en", 720, 640, func(c *ui.Context) {
			threadpanel.GitPanel(c, &state, data, threadpanel.GitOptions{
				Width:        720,
				ReduceMotion: true,
				OnOpenCommitFile: func(sha, path string) {
					openedFiles = append(openedFiles, sha+":"+path)
				},
			})
		})

		if _, ok := tt.Access("Select a commit to inspect its files"); !ok {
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
		if _, ok := tt.Access("Dev A"); !ok {
			t.Fatal("wide detail pane missing author")
		}
		if err := tt.Click("ui/threadpanel/git_types.go"); err != nil {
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
		if _, ok := tt.Access("Dev B"); !ok {
			t.Fatal("wide detail pane did not update to second commit")
		}

		// Hover-reveal copy path button in commit detail file row.
		fileRow, ok := tt.AccessByRole(ui.RoleButton, "tests/threadpanel/git_test.go")
		if !ok {
			t.Fatal("missing second commit file row")
		}
		tt.Move(fileRow.Bounds.X+fileRow.Bounds.W/2, fileRow.Bounds.Y+fileRow.Bounds.H/2)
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

		tt := newGitPanelTester(theme.AppearanceLight, "en", 360, 720, func(c *ui.Context) {
			threadpanel.GitPanel(c, &state, data, threadpanel.GitOptions{Width: 360, ReduceMotion: true})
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
			tt := newGitPanelTester(theme.AppearanceLight, "en", width, 540, func(c *ui.Context) {
				threadpanel.GitPanel(c, &state, data, threadpanel.GitOptions{
					Width:        float32(width),
					ReduceMotion: true,
				})
			})
			if _, ok := tt.Access("No commits ahead of base"); !ok {
				t.Fatal("missing empty commits state")
			}
			if _, ok := tt.Access("1 ahead, 0 behind main"); !ok {
				t.Fatal("sync warning should retain last-known status wording")
			}
			if _, ok := tt.Access("Remote unreachable; showing cached counts"); !ok {
				t.Fatal("missing sync warning caption")
			}
			if _, ok := tt.Access("Changed files (0)"); ok {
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
		tt := newGitPanelTester(theme.AppearanceLight, "en", 340, 480, func(c *ui.Context) {
			threadpanel.GitPanel(c, &state, data, threadpanel.GitOptions{Width: 340, ReduceMotion: true})
		})
		if _, ok := tt.Access("Even with main"); !ok {
			t.Fatal("missing Even with main phrasing")
		}
		data.SyncState = threadpanel.GitSyncConflict
		data.SyncWarning = "Rebase conflict in git.go"
		tt.Frame()
		if _, ok := tt.Access("Even with main"); !ok {
			t.Fatal("conflict state should retain last-known sync summary")
		}
		if _, ok := tt.Access("Rebase conflict in git.go"); !ok {
			t.Fatal("missing conflict warning caption")
		}
	})

	t.Run("zero-value-data-no-panic", func(t *testing.T) {
		var state threadpanel.GitState
		tt := newGitPanelTester(theme.AppearanceDark, "en", 340, 480, func(c *ui.Context) {
			threadpanel.GitPanel(c, &state, threadpanel.GitData{}, threadpanel.GitOptions{Width: 340, ReduceMotion: true})
		})
		if _, ok := tt.Access("Working tree clean"); !ok {
			t.Fatal("zero-value GitData should render calm clean status")
		}
		if _, ok := tt.Access("No commits ahead of base"); !ok {
			t.Fatal("zero-value GitData should render calm empty commits state")
		}
	})

	t.Run("nil-state-panics", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic on nil GitState")
			}
		}()
		ui.NewTester(func(c *ui.Context) {
			threadpanel.GitPanel(c, nil, threadpanel.GitData{}, threadpanel.GitOptions{Width: 340})
		}, 340, 480)
	})
}
