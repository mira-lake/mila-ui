package threadpanel_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func sampleOverviewData() threadpanel.OverviewData {
	now := time.Date(2026, 11, 14, 18, 0, 0, 0, time.FixedZone("UTC+8", 8*60*60))
	return threadpanel.OverviewData{
		ParentOptions: []threadpanel.OverviewSelectOption{
			{ID: "none", Label: "None"},
			{ID: "review", Label: "Improve the change review workflow"},
		},
		Project:      "atlas-workspace",
		Environment:  "Worktree",
		Machine:      "Dev-01",
		Directory:    "/workspace/atlas/worktrees/review-markers",
		RootPath:     "/workspace/atlas",
		Branch:       "feature/review-markers",
		BaseOptions:  []threadpanel.OverviewSelectOption{{ID: "main", Label: "main"}, {ID: "origin/main", Label: "origin/main"}},
		BaseRevision: "a71c9e2",
		Ahead:        7,
		Behind:       2,
		Now:          now,
		Collaborators: []threadpanel.OverviewCollaborator{
			{ID: "revision", Title: "Review revision ownership of read markers", Tone: session.Agents, DefaultOpen: true},
			{ID: "visual", ParentID: "revision", Title: "Check review marker states", Tone: session.Idle},
			{ID: "keyboard", ParentID: "revision", Title: "Check keyboard controls and focus order", Tone: session.Agents},
			{ID: "regression", ParentID: "keyboard", Title: "Validate focus and keyboard shortcuts", Tone: session.Running},
			{ID: "architecture", Title: "Review state ownership", Tone: session.Waiting},
			{ID: "terminology", Title: "Align review terminology", Tone: session.Idle},
		},
		Commits: []threadpanel.GitCommit{
			{SHA: "b74e91a463197e9cc8f422b32ac083beb62cc841", Subject: "Preserve file review status across layout changes", Timestamp: now.Add(-3 * time.Minute)},
			{SHA: "c31d7f29b70df5015a1cffde3963cb9169ed4d02", Subject: "Add keyboard controls for review markers", Timestamp: now.Add(-12 * time.Minute)},
			{SHA: "a81e965d578adbf7933f6a259c59d98dbe3e6b5e", Subject: "Filter reviewed files by their current revision", Timestamp: now.Add(-28 * time.Minute)},
			{SHA: "8d9f1030ba725b94f9aefed869ca1e3802868f0e", Subject: "Reset review markers when file revisions change", Timestamp: now.Add(-44 * time.Minute)},
			{SHA: "5c4602fe654b54ad3e3a1c1c5c788c24ae80a221", Subject: "Save review progress per worktree", Timestamp: now.Add(-63 * time.Minute)},
			{SHA: "31c92a7b9acb048f36a263dff19a22217c23a730", Subject: "Cover renames and branch switching", Timestamp: now.Add(-98 * time.Minute)},
			{SHA: "f209acd40132ae6ceded123ba90bd91c3fc3c118", Subject: "Define file review state and revision ownership", Timestamp: now.Add(-143 * time.Minute)},
		},
		CommittedFiles: []threadpanel.GitCommitFile{
			{Path: "internal/review/view.go", Added: 88, Deleted: 20},
			{Path: "internal/review/state/store.go", Added: 46, Deleted: 8},
			{Path: "internal/review/state/revision.go", Added: 39, Deleted: 6},
			{Path: "internal/review/state/cache/filter.go", Added: 22, Deleted: 10},
			{Path: "internal/review/tests/review_test.go", Added: 65, Deleted: 0},
			{Path: "internal/review/legacy.go", Added: 0, Deleted: 18},
			{Path: "docs/review.md", Added: 58, Deleted: 12},
		},
		Artifacts: []threadpanel.Artifact{
			{
				ID: "specification", Title: "Review specification", Kind: threadpanel.ArtifactKindDoc, SourceAgent: "revision",
				Revisions: []threadpanel.ArtifactRevision{
					{ID: "1", Path: "/workspace/atlas/deliverables/review-spec-v1.md", UpdatedAt: now.Add(-52 * time.Minute)},
					{ID: "2", Path: "/workspace/atlas/deliverables/review-spec-v2.md", UpdatedAt: now.Add(-12 * time.Minute)},
				},
			},
			{
				ID: "keyboard-report", Title: "Keyboard verification report", Kind: threadpanel.ArtifactKindDoc, SourceAgent: "keyboard",
				Revisions: []threadpanel.ArtifactRevision{
					{ID: "1", Path: "/workspace/atlas/deliverables/keyboard-checklist.md", UpdatedAt: now.Add(-18 * time.Minute)},
				},
			},
			{
				ID: "screenshots", Title: "Review screenshots", Kind: threadpanel.ArtifactKindImage, SourceAgent: "visual",
				Revisions: []threadpanel.ArtifactRevision{
					{ID: "1", Path: "/workspace/atlas/deliverables/review-screenshots.zip", UpdatedAt: now.Add(-24 * time.Minute)},
				},
			},
			{
				ID: "preview", Title: "Review marker preview", Kind: threadpanel.ArtifactKindPage,
				Revisions: []threadpanel.ArtifactRevision{
					{ID: "1", Path: "/workspace/atlas/deliverables/review-markers.html", UpdatedAt: now.Add(-8 * time.Minute)},
				},
			},
			{
				ID: "verification", Title: "Regression results", Kind: threadpanel.ArtifactKindData, SourceAgent: "regression",
				Revisions: []threadpanel.ArtifactRevision{
					{ID: "1", Path: "/workspace/atlas/deliverables/review-verification.json", UpdatedAt: now.Add(-3 * time.Minute)},
				},
			},
		},
	}
}

func TestOverviewThemesAndLocales(t *testing.T) {
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	for _, mode := range modes {
		for _, locale := range []string{"en", "zh-Hans"} {
			t.Run(fmt.Sprintf("mode-%v-%s", mode, locale), func(t *testing.T) {
				var state threadpanel.OverviewState
				data := sampleOverviewData()
				tt := panelTester(t, func() {
					theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
					threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{})
				}, 340, 1400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.SetLocale(locale)
				tt.Frame()

				if !tt.HasText("atlas-workspace") || !tt.HasText("feature/review-markers") {
					t.Fatal("metadata values missing")
				}
				if !tt.HasText("Review specification") || !tt.HasText("review.md") {
					t.Fatal("artifacts or changed files missing")
				}
			})
		}
	}
}

func TestOverviewListButtonsRefreshRows(t *testing.T) {
	for _, section := range []string{"automations", "commits", "artifacts"} {
		t.Run(section, func(t *testing.T) {
			var state threadpanel.OverviewState
			var data threadpanel.OverviewData
			total, height := 5, float32(340)
			if section == "automations" {
				total, height = 7, 650
			}
			for i := range total {
				title := fmt.Sprintf("Entry %d", i+1)
				switch section {
				case "automations":
					data.Automations = append(data.Automations, threadpanel.OverviewAutomation{ID: title, Title: title})
				case "commits":
					data.Commits = append(data.Commits, threadpanel.GitCommit{SHA: fmt.Sprintf("%040x", i+1), Subject: title})
				case "artifacts":
					data.Artifacts = append(data.Artifacts, threadpanel.Artifact{ID: title, Title: title})
				}
			}
			h := testkit.New(t, func() {
				threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{FitViewport: section != "automations"})
			}, testkit.WithSize(420, height), testkit.WithReduceMotion(true))
			h.SetLocale("zh-Hans")
			h.SettleFrames(2)
			scrollToEnd := func() {
				state.Scroll.ScrollTo(0, state.Scroll.MaxY())
				h.Frame()
			}
			scrollToEnd()
			rows := func() int { return h.MustAccessByRole(ui.RoleListItem, "").SetSize }
			limit := rows()
			if limit <= 0 || limit >= total {
				t.Fatalf("expected a limited preview, got %d of %d rows", limit, total)
			}
			more := fmt.Sprintf("展开剩余 %d 项", total-limit)
			// A host can clear the exported map while the button is mounted.
			state.Expanded = nil
			h.MustClick(more)
			if got := rows(); got != total {
				t.Fatalf("after expansion got %d rows, want %d", got, total)
			}
			h.MustFind("收起")
			scrollToEnd()
			h.MustClick("收起")
			if got := rows(); got != limit {
				t.Fatalf("after collapse got %d rows, want %d", got, limit)
			}
			h.MustFind(more)
		})
	}
}

func TestOverviewCollapsingPreviewRestoresSiblingQuotas(t *testing.T) {
	for _, section := range []string{"commits", "artifacts"} {
		t.Run(section, func(t *testing.T) {
			var state threadpanel.OverviewState
			data := sampleOverviewData()
			h := testkit.New(t, func() {
				threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{FitViewport: true})
			}, testkit.WithSize(340, 1010), testkit.WithReduceMotion(true))
			h.SetLocale("zh-Hans")
			h.SettleFrames(2)
			commits, files, artifacts := state.OverviewAutoLimits()
			if commits < 2 || commits != files || files != artifacts {
				t.Fatalf("expected matching previews, got %d, %d, %d", commits, files, artifacts)
			}
			hidden := len(data.Commits) - commits
			if section == "artifacts" {
				hidden = len(data.Artifacts) - artifacts
			}
			h.MustClick(fmt.Sprintf("展开剩余 %d 项", hidden))
			if !state.Expanded[section] {
				t.Fatalf("%s did not expand", section)
			}
			state.Scroll.ScrollTo(0, state.Scroll.MaxY())
			h.Frame()
			h.MustClick("收起")
			if state.Expanded[section] || !*state.Open["commits"] || !*state.Open["files"] || !*state.Open["artifacts"] {
				t.Fatalf("collapsing %s did not restore all three open previews", section)
			}
			c, f, a := state.OverviewAutoLimits()
			if c != commits || f != files || a != artifacts {
				t.Fatalf("collapsing %s changed preview quotas to %d, %d, %d, want %d each", section, c, f, a, commits)
			}
		})
	}
}

func TestOverviewViewportAutoFitAndHandover(t *testing.T) {
	var state threadpanel.OverviewState
	data := sampleOverviewData()
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{
			FitViewport: true,
		})
	}, 340, 830, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	if *state.Open["commits"] || *state.Open["files"] || *state.Open["artifacts"] {
		t.Fatalf("expected secondary sections folded in sync at 830 DIP: commits=%v files=%v artifacts=%v",
			*state.Open["commits"], *state.Open["files"], *state.Open["artifacts"])
	}
	if state.Scroll.MaxY() > 1 {
		t.Fatalf("expected zero scroll overflow at 830 DIP, got MaxY=%.1f", state.Scroll.MaxY())
	}

	tt.Resize(340, 1010)
	tt.Frame()
	tt.Frame()
	cLim, fLim, aLim := state.OverviewAutoLimits()
	if !*state.Open["commits"] || !*state.Open["files"] || !*state.Open["artifacts"] {
		t.Fatalf("expected secondary sections open in sync at 1010 DIP")
	}
	if cLim < 2 || cLim != fLim || fLim != aLim {
		t.Fatalf("expected synchronized equal quotas >=2 at 1010 DIP: commits=%d files=%d artifacts=%d", cLim, fLim, aLim)
	}
	if state.Scroll.MaxY() > 1 {
		t.Fatalf("expected zero scroll overflow at 1010 DIP, got MaxY=%.1f", state.Scroll.MaxY())
	}

	tt.Resize(340, 1360)
	tt.Frame()
	tt.Frame()
	cLim, fLim, aLim = state.OverviewAutoLimits()
	if !*state.Open["commits"] || cLim != 0 || !*state.Open["files"] || fLim != 0 || !*state.Open["artifacts"] || aLim != 0 {
		t.Fatalf("expected full expansion at 1360 DIP: limits=(%d,%d,%d)", cLim, fLim, aLim)
	}
	if state.Scroll.MaxY() > 1 {
		t.Fatalf("expected zero scroll overflow at 1360 DIP, got MaxY=%.1f", state.Scroll.MaxY())
	}

	// Shrink back, then click Files changed -> user takes control and sees all files.
	tt.Resize(340, 830)
	tt.Frame()
	tt.Frame()
	if *state.Open["files"] {
		t.Fatal("expected files folded again before user toggle")
	}
	if err := tt.Click("已提交变更"); err != nil {
		t.Fatalf("click files header: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !*state.Open["files"] || !state.FilesExpanded["files"] || !state.UserToggledSection("files") {
		t.Fatalf("clicking Files changed did not hand full expansion to user")
	}
	if !tt.HasText("review.md") {
		t.Fatal("user-expanded Files changed missing docs/review.md")
	}
}

func TestOverviewDrillDownCallbacksAndAlignment(t *testing.T) {
	var state threadpanel.OverviewState
	data := sampleOverviewData()
	var opened []string
	var openedArtifact string
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{
			OnOpenCollaboration: func() { opened = append(opened, "collaboration") },
			OnOpenGit:           func() { opened = append(opened, "git") },
			OnOpenChanges:       func() { opened = append(opened, "changes") },
			OnOpenArtifacts:     func() { opened = append(opened, "artifacts") },
			OnOpenArtifact:      func(id, ver string) { openedArtifact = id + "@v" + ver },
		})
	}, 360, 1400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	// Inline search triggers are replaced by section drill-down triggers when callbacks are wired.
	if _, ok := tt.AccessByRole(ui.RoleButton, "Search collaboration"); ok {
		t.Fatal("inline collaboration search should be replaced when OnOpenCollaboration is set")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Search artifacts"); ok {
		t.Fatal("inline artifact search should be replaced when OnOpenArtifacts is set")
	}

	// Verify Files changed +318 -74 right edge still aligns with commit timestamps and file row stats.
	deletedTotal, ok := tt.Find("−74")
	if !ok {
		t.Fatal("missing −74 total")
	}
	commitLabel := timer.FormatRelativeTime(data.Commits[0].Timestamp, data.Now, "en")
	commitTime, ok := tt.Find(commitLabel)
	if !ok {
		t.Fatalf("missing commit timestamp %q", commitLabel)
	}
	fileDel, ok := tt.Find("−12")
	if !ok {
		t.Fatal("missing file row deletion count")
	}
	headerRight := deletedTotal.X + deletedTotal.W
	for name, r := range map[string]ui.Rect{
		"Commit timestamp": commitTime,
		"File row stats":   fileDel,
	} {
		if diff := (r.X + r.W) - headerRight; diff < -2 || diff > 2 {
			t.Fatalf("%s right edge %.1f misaligned with Files changed total %.1f when drill button is active",
				name, r.X+r.W, headerRight)
		}
	}

	for _, tc := range []struct{ label, want string }{
		{"Open Collaboration", "collaboration"},
		{"Open Commits", "git"},
		{"Open Committed changes", "changes"},
		{"Open Artifacts", "artifacts"},
	} {
		btn, ok := tt.AccessByRole(ui.RoleButton, tc.label)
		if !ok {
			t.Fatalf("missing drill-down button %q", tc.label)
		}
		tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
	}
	if fmt.Sprint(opened) != "[collaboration git changes artifacts]" {
		t.Fatalf("unexpected drill-down order: %v", opened)
	}

	// Activating an artifact row calls OnOpenArtifact when supplied.
	btn, ok := tt.AccessByRole(ui.RoleButton, "Review specification")
	if !ok {
		t.Fatal("missing artifact row button")
	}
	tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
	if openedArtifact != "specification@v2" {
		t.Fatalf("OnOpenArtifact got %q, want specification@v2", openedArtifact)
	}
}

func TestOverviewArtifactPopoverAndCollaboratorReveal(t *testing.T) {
	var state threadpanel.OverviewState
	data := sampleOverviewData()
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{})
	}, 420, 1400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	btn, ok := tt.AccessByRole(ui.RoleButton, "Regression results")
	if !ok {
		t.Fatal("missing artifact button")
	}
	tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
	if !state.ArtifactDetailsOpen("verification") {
		t.Fatal("clicking artifact did not open inline details popover")
	}
	if err := tt.Click("Locate artifact source"); err != nil {
		t.Fatalf("click Locate artifact source: %v", err)
	}
	tt.Frame()
	if state.ArtifactDetailsOpen("verification") {
		t.Fatal("locating source left popover open")
	}
	if !*state.CollaborationOpen["keyboard"] || state.CollaborationSelected != "regression" {
		t.Fatalf("locating source did not expand ancestor and focus regression: open=%v selected=%q",
			state.CollaborationOpen["keyboard"], state.CollaborationSelected)
	}
}

func TestOverviewStaleArtifactRevisionPopoverPruningCyclesAndOptionalBudget(t *testing.T) {
	var state threadpanel.OverviewState
	data := sampleOverviewData()
	var openedVer string
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{
			OnOpenArtifact: func(id, ver string) {
				if id == "specification" {
					openedVer = ver
				}
			},
		})
	}, 420, 1400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	// Select v1, open popover, then drop v1 from snapshot -> must fall back to v2 everywhere.
	state.ArtifactVersions["specification"] = "1"
	state.OpenArtifactDetails("specification")
	tt.Frame()
	data.Artifacts[0].Revisions = data.Artifacts[0].Revisions[1:] // only v2 remains
	state.Refresh()
	tt.Frame()
	if btn, ok := tt.AccessByRole(ui.RoleButton, "Review specification"); ok {
		tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
	}
	if openedVer != "2" {
		t.Fatalf("stale revision leaked to OnOpenArtifact: got %q, want 2", openedVer)
	}

	// Remove artifact while popover open, then re-add same ID -> must NOT reopen stale popover.
	savedSpec := data.Artifacts[0]
	data.Artifacts = data.Artifacts[1:]
	state.Refresh()
	tt.Frame()
	if state.ArtifactDetailsOpen("specification") {
		t.Fatal("removed artifact retained open popover state")
	}
	data.Artifacts = append([]threadpanel.Artifact{savedSpec}, data.Artifacts...)
	state.Refresh()
	tt.Frame()
	if state.ArtifactDetailsOpen("specification") {
		t.Fatal("re-added artifact reopened stale popover")
	}

	// Cyclic parent chain must not hang RevealCollaborator or rendering.
	cyclic := []threadpanel.OverviewCollaborator{
		{ID: "a", ParentID: "b", Title: "Cycle A", Tone: session.Idle},
		{ID: "b", ParentID: "a", Title: "Cycle B", Tone: session.Idle},
	}
	state.RevealCollaborator(cyclic, "a")
	data.Collaborators = append(data.Collaborators, cyclic...)
	state.Refresh()
	tt.Frame()

	// Optional sections (Automations/Forks/Uncommitted) count toward FitViewport budget.
	var fitState threadpanel.OverviewState
	fitData := sampleOverviewData()
	fitTT := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.Overview(&fitState, ui.NewSignal(&fitData), threadpanel.OverviewOptions{
			FitViewport: true,
		})
	}, 340, 1010, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	fitTT.SetLocale("en")
	fitTT.Frame()
	fitTT.Frame()
	if !*fitState.Open["commits"] {
		t.Fatal("expected secondary sections open at 1010 DIP without optional sections")
	}
	fitData.Automations = []threadpanel.OverviewAutomation{{ID: "a1", Title: "Nightly check", Schedule: "02:00"}}
	fitData.Forks = []threadpanel.OverviewFork{{ID: "f1", Title: "Compare markers", UpdatedAt: fitData.Now.Add(-5 * time.Minute)}}
	fitData.UncommittedFiles = []threadpanel.GitCommitFile{{Path: "docs/review.md", Added: 4, Deleted: 1}}
	fitState.Refresh()
	fitTT.Frame()
	fitTT.Frame()
	if *fitState.Open["commits"] || *fitState.Open["files"] || *fitState.Open["artifacts"] {
		t.Fatalf("adding optional sections should reduce FitViewport budget and fold secondary sections: commits=%v files=%v artifacts=%v",
			*fitState.Open["commits"], *fitState.Open["files"], *fitState.Open["artifacts"])
	}
}

func TestOverviewTrailingGitDividerOnlyWhenArtifactsPresent(t *testing.T) {
	hasBottomDivider := func(t *testing.T, withArtifacts, withOpenArtifacts bool) bool {
		t.Helper()
		var state threadpanel.OverviewState
		data := sampleOverviewData()
		if !withArtifacts {
			data.Artifacts = nil
		}
		var onOpenArtifacts func()
		if withOpenArtifacts {
			onOpenArtifacts = func() {}
		}
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.TokensOf().Peek().Surface.Canvas)).Children(func() {
				threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{
					FitViewport:     true,
					OnOpenArtifacts: onOpenArtifacts,
				})
			})
		}, 340, 830, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		gitGroup, ok := tt.AccessByRole(ui.RoleGroup, "Git")
		if !ok {
			t.Fatal("missing Git group in overview")
		}
		img := tt.Image()
		canvas := img.RGBAAt(2, img.Bounds().Dy()-2)
		bottomY := int(gitGroup.Bounds.Y + gitGroup.Bounds.H)
		x0 := int(gitGroup.Bounds.X) + 16
		x1 := int(gitGroup.Bounds.X+gitGroup.Bounds.W) - 16
		// Verify a continuous horizontal divider line across the section width
		// with an empty canvas row immediately beneath it.
		for y := bottomY - 2; y <= bottomY+1; y++ {
			if y < 0 || y+3 >= img.Bounds().Dy() {
				continue
			}
			lineHits, samples := 0, 0
			for x := x0; x <= x1; x += 8 {
				samples++
				if img.RGBAAt(x, y) != canvas {
					lineHits++
				}
			}
			if samples >= 10 && lineHits == samples && img.RGBAAt((x0+x1)/2, y+3) == canvas {
				return true
			}
		}
		return false
	}

	if hasBottomDivider(t, false, false) {
		t.Fatal("Overview rendered a trailing bottom divider under Git when Artifacts section is absent")
	}
	if !hasBottomDivider(t, false, true) {
		t.Fatal("Overview omitted the divider between Git and Artifacts when OnOpenArtifacts mounts the Artifacts section")
	}
	if !hasBottomDivider(t, true, true) {
		t.Fatal("Overview omitted the divider between Git and Artifacts when Artifacts section is present")
	}
}

func TestOverviewMetadataLabelWidthMeasuredForLocales(t *testing.T) {
	measureCase := func(t *testing.T, locale string) (labelBounds, valueBounds ui.Rect) {
		t.Helper()
		var state threadpanel.OverviewState
		data := sampleOverviewData()
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{})
		}, 380, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale(locale)
		tt.Frame()
		tt.Frame()

		// Find the base metadata listitem and its value control.
		var baseLabel string
		switch locale {
		case "en", "EN-US":
			baseLabel = "Comparison base"
		default:
			// Unbundled locales like "de" fall back to the catalog source locale;
			// the label column must still measure from rendered text without panic
			// or hardcoded "en" prefix branching.
			baseLabel = "比较基准"
		}
		row, ok := tt.AccessByRole(ui.RoleListItem, baseLabel)
		if !ok {
			t.Fatalf("locale %q: missing metadata row %q", locale, baseLabel)
		}
		if row.Bounds.W <= 0 || row.Bounds.H <= 0 {
			t.Fatalf("locale %q: invalid metadata row bounds %+v", locale, row.Bounds)
		}
		val, ok := tt.AccessByRole(ui.RoleComboBox, baseLabel)
		if !ok {
			t.Fatalf("locale %q: missing base selector combobox %q", locale, baseLabel)
		}
		return row.Bounds, val.Bounds
	}

	enRow, enVal := measureCase(t, "en")
	enUSRow, enUSVal := measureCase(t, "EN-US")
	zhRow, zhVal := measureCase(t, "zh-Hans")
	deRow, deVal := measureCase(t, "de")

	enOffset := enVal.X - enRow.X
	enUSOffset := enUSVal.X - enUSRow.X
	zhOffset := zhVal.X - zhRow.X
	deOffset := deVal.X - deRow.X

	// Uppercase "EN-US" must compute the exact same measured label column width
	// as "en" instead of falling back to the narrow 76-DIP floor.
	if enOffset-enUSOffset > 1 || enUSOffset-enOffset > 1 {
		t.Fatalf("EN-US value column offset %.1f diverged from en %.1f", enUSOffset, enOffset)
	}
	if enUSOffset <= zhOffset+20 {
		t.Fatalf("EN-US offset %.1f did not widen over compact zh-Hans offset %.1f", enUSOffset, zhOffset)
	}
	// Unbundled "de" falls back to the catalog source strings and measures the
	// same label width as zh-Hans without hardcoded locale prefix branching.
	if deOffset-zhOffset > 1 || zhOffset-deOffset > 1 {
		t.Fatalf("de value column offset %.1f diverged from source locale %.1f", deOffset, zhOffset)
	}
	if deRow.H > 36 || enUSRow.H > 36 {
		t.Fatalf("expected single-line metadata rows when measured labels fit: enUS.H=%.1f de.H=%.1f", enUSRow.H, deRow.H)
	}
}

func TestOverviewNarrowPanelWrapsLongMetadataLabels(t *testing.T) {
	for _, locale := range []string{"en", "EN-US"} {
		for _, panelW := range []int{200, 240} {
			t.Run(fmt.Sprintf("%s-%d", locale, panelW), func(t *testing.T) {
				var state threadpanel.OverviewState
				data := sampleOverviewData()
				tt := panelTester(t, func() {
					theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
					threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{})
				}, float32(panelW), 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.SetLocale(locale)
				tt.Frame()
				tt.Frame()

				row, ok := tt.AccessByRole(ui.RoleListItem, "Comparison base")
				if !ok {
					t.Fatalf("locale %q width %d: missing Comparison base metadata row", locale, panelW)
				}
				// In 200-240 DIP narrow panels, descriptions caps label column to 42% of row width,
				// so "Comparison base" must wrap onto two lines instead of forcing SingleLine truncation.
				if row.Bounds.H <= 36 {
					t.Fatalf("locale %q width %d: expected wrapped multi-line row height > 36, got %.1f", locale, panelW, row.Bounds.H)
				}
			})
		}
	}
}

func TestOverviewAdditionalMetadataFields(t *testing.T) {
	var state threadpanel.OverviewState
	original := sampleOverviewData()
	original.Metadata = []descriptions.DescriptionItem{{ID: "access", Label: prop.Str("Review policy"), Value: prop.Str("manual")}}
	data := ui.NewSignal(&original)
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{}))
		threadpanel.Overview(&state, data, threadpanel.OverviewOptions{
			FitViewport: true,
		})
	}, 340, 900)
	tt.Frame()
	if !tt.HasText("atlas-workspace") || !tt.HasText("manual") || !tt.HasText("Review revision ownership of read markers") {
		t.Fatalf("unexpected overview contents %v", tt.Texts())
	}
	updated := original
	updated.Metadata = nil
	data.Set(&updated)
	tt.Frame()
	tt.Frame()
	if tt.HasText("manual") || !tt.HasText("atlas-workspace") || !tt.HasText("Review revision ownership of read markers") {
		t.Fatalf("metadata update affected overview sections, texts=%v", tt.Texts())
	}
}
