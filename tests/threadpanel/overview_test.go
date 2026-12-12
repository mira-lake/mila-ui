package threadpanel_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
	"github.com/mira-lake/mila-ui/ui/timer"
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
			{ID: "revision", Title: "Review revision ownership of read markers", Tone: status.SessionAgents, DefaultOpen: true},
			{ID: "visual", ParentID: "revision", Title: "Check review marker states", Tone: status.SessionIdle},
			{ID: "keyboard", ParentID: "revision", Title: "Check keyboard controls and focus order", Tone: status.SessionAgents},
			{ID: "regression", ParentID: "keyboard", Title: "Validate focus and keyboard shortcuts", Tone: status.SessionRunning},
			{ID: "architecture", Title: "Review state ownership", Tone: status.SessionWaiting},
			{ID: "terminology", Title: "Align review terminology", Tone: status.SessionIdle},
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
					threadpanel.Overview(&state, data, threadpanel.OverviewOptions{ReduceMotion: true})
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

func TestOverviewViewportAutoFitAndHandover(t *testing.T) {
	var state threadpanel.OverviewState
	data := sampleOverviewData()
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.Overview(&state, data, threadpanel.OverviewOptions{
			FitViewport:  true,
			ReduceMotion: true,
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
	if err := tt.Click("文件变更"); err != nil {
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
		threadpanel.Overview(&state, data, threadpanel.OverviewOptions{
			ReduceMotion:        true,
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
		{"Open Files changed", "changes"},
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
		threadpanel.Overview(&state, data, threadpanel.OverviewOptions{ReduceMotion: true})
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
		threadpanel.Overview(&state, threadpanel.OverviewData{}, threadpanel.OverviewOptions{Snapshot: func() (threadpanel.OverviewData, threadpanel.OverviewOptions) {
			return data, threadpanel.OverviewOptions{
				ReduceMotion: true,
				OnOpenArtifact: func(id, ver string) {
					if id == "specification" {
						openedVer = ver
					}
				},
			}
		}})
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
		{ID: "a", ParentID: "b", Title: "Cycle A", Tone: status.SessionIdle},
		{ID: "b", ParentID: "a", Title: "Cycle B", Tone: status.SessionIdle},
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
		threadpanel.Overview(&fitState, threadpanel.OverviewData{}, threadpanel.OverviewOptions{Snapshot: func() (threadpanel.OverviewData, threadpanel.OverviewOptions) {
			return fitData, threadpanel.OverviewOptions{
				FitViewport:  true,
				ReduceMotion: true,
			}
		}})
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
				threadpanel.Overview(&state, threadpanel.OverviewData{}, threadpanel.OverviewOptions{Snapshot: func() (threadpanel.OverviewData, threadpanel.OverviewOptions) {
					return data, threadpanel.OverviewOptions{
						FitViewport:     true,
						ReduceMotion:    true,
						OnOpenArtifacts: onOpenArtifacts,
					}
				}})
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
			threadpanel.Overview(&state, data, threadpanel.OverviewOptions{ReduceMotion: true})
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
					threadpanel.Overview(&state, data, threadpanel.OverviewOptions{ReduceMotion: true})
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

func TestOverviewArtifactDetailsPopoverScrollsInShortWindowAndReturnsFocus(t *testing.T) {
	closed := false
	state := threadpanel.OverviewState{
		Open: map[string]*bool{
			"collaboration": &closed,
			"git":           &closed,
		},
	}
	data := threadpanel.OverviewData{
		Collaborators: sampleOverviewData().Collaborators,
		Artifacts:     sampleOverviewData().Artifacts[:1],
	}
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.Overview(&state, data, threadpanel.OverviewOptions{ReduceMotion: true})
	}, 400, 180, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Scroll Overview down in the 180-DIP short window until the artifact trigger is in view.
	tt.Wheel(ui.Point{X: 200, Y: 90}, 0, 400, false, 0)
	tt.Frame()
	tt.Frame()

	triggerName := "Artifact details: Review specification"
	if err := tt.Click(triggerName); err != nil {
		t.Fatalf("click artifact details trigger: %v", err)
	}
	tt.Frame()
	tt.Frame()

	copyBtn, ok := tt.AccessByRole(ui.RoleButton, "Copy artifact path")
	if !ok {
		t.Fatal("missing Copy artifact path button inside popover")
	}
	// Scroll the popover content down so the trailing location/copy row enters the visible viewport.
	if copyBtn.Offscreen || copyBtn.Bounds.Y+copyBtn.Bounds.H > 174 {
		tt.Wheel(ui.Point{X: 200, Y: 80}, 0, 260, false, 0)
		tt.Frame()
		copyBtn, ok = tt.AccessByRole(ui.RoleButton, "Copy artifact path")
		if !ok {
			t.Fatal("Copy artifact path button disappeared after scrolling popover")
		}
	}
	if copyBtn.Bounds.Y < 0 || copyBtn.Bounds.Y+copyBtn.Bounds.H > 180 {
		t.Fatalf("Copy artifact path remains clipped outside short window after scroll: %+v", copyBtn.Bounds)
	}
	tt.ClickAt(copyBtn.Bounds.Center())
	tt.Frame()
	if got := tt.Clipboard(); got != "/workspace/atlas/deliverables/review-spec-v2.md" {
		t.Fatalf("copied artifact path = %q, want /workspace/atlas/deliverables/review-spec-v2.md", got)
	}

	// Escape dismisses the popover and returns focus to the artifact details trigger.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, stillOpen := tt.AccessByRole(ui.RoleButton, "Copy artifact path"); stillOpen {
		t.Fatal("artifact details popover remained open after Escape")
	}
	trigger, ok := tt.AccessByRole(ui.RoleButton, triggerName)
	if !ok || !trigger.Focused {
		t.Fatalf("expected focus returned to %q after Escape, got ok=%v focused=%v", triggerName, ok, trigger.Focused)
	}
}

func TestOverviewGitFileDirReplacementNoPanicAndTrailingIsolated(t *testing.T) {
	orders := []struct {
		name  string
		files []threadpanel.GitCommitFile
	}{
		{
			name: "delete-file-then-add-child",
			files: []threadpanel.GitCommitFile{
				{Path: "docs", Added: 0, Deleted: 12},
				{Path: "docs/start.md", Added: 5, Deleted: 2},
			},
		},
		{
			name: "add-child-then-delete-file",
			files: []threadpanel.GitCommitFile{
				{Path: "docs/start.md", Added: 5, Deleted: 2},
				{Path: "docs", Added: 0, Deleted: 12},
			},
		},
	}

	for _, tc := range orders {
		t.Run(tc.name, func(t *testing.T) {
			openFiles := true
			closed := false
			state := threadpanel.OverviewState{
				Open: map[string]*bool{
					"collaboration": &closed,
					"commits":       &closed,
					"files":         &openFiles,
				},
			}
			data := threadpanel.OverviewData{
				RootPath:       "/workspace/repo",
				CommittedFiles: tc.files,
			}
			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				threadpanel.Overview(&state, data, threadpanel.OverviewOptions{ReduceMotion: true})
			}, 420, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			dirRow, okDir := tt.AccessByRole(ui.RoleTreeItem, "docs · 1")
			fileRow, okFile := tt.AccessByRole(ui.RoleTreeItem, "docs · +0 −12")
			childRow, okChild := tt.AccessByRole(ui.RoleTreeItem, "start.md · +5 −2")
			if !okDir || !okFile || !okChild {
				t.Fatalf("expected directory docs, deleted file docs, and child start.md rows: dir=%v file=%v child=%v",
					okDir, okFile, okChild)
			}
			if dirRow.Bounds == fileRow.Bounds {
				t.Fatalf("directory docs and deleted file docs collapsed onto identical bounds: %+v", dirRow.Bounds)
			}

			// Verify trailing stats match each row type without cross-contamination:
			// deleted file "docs" renders −12 on its row while directory "docs" renders
			// its file count "1" on its row (section totals are +5 −14).
			delStat, okDel := tt.Find("−12")
			if !okDel {
				t.Fatal("missing deleted file trailing stat −12 for docs")
			}
			if delStat.Y+delStat.H/2 < fileRow.Bounds.Y || delStat.Y+delStat.H/2 > fileRow.Bounds.Y+fileRow.Bounds.H {
				t.Fatalf("trailing −12 (%+v) did not render inside deleted file docs row (%+v); directory row is (%+v)",
					delStat, fileRow.Bounds, dirRow.Bounds)
			}
			dirCount, okCount := tt.Find("1")
			if !okCount {
				t.Fatal("missing directory trailing file count 1 for docs")
			}
			if dirCount.Y+dirCount.H/2 < dirRow.Bounds.Y || dirCount.Y+dirCount.H/2 > dirRow.Bounds.Y+dirRow.Bounds.H {
				t.Fatalf("trailing count 1 (%+v) did not render inside directory docs row (%+v)", dirCount, dirRow.Bounds)
			}
			childStat, okChildStat := tt.Find("−2")
			if !okChildStat {
				t.Fatal("missing child trailing stat −2 for docs/start.md")
			}
			if childStat.Y+childStat.H/2 < childRow.Bounds.Y || childStat.Y+childStat.H/2 > childRow.Bounds.Y+childRow.Bounds.H {
				t.Fatalf("trailing −2 (%+v) did not render inside child start.md row (%+v)", childStat, childRow.Bounds)
			}
		})
	}
}

func TestOverviewFileTreeRootPathAndRepoSwitchIsolation(t *testing.T) {
	openFiles := true
	closed := false
	state := threadpanel.OverviewState{
		Open: map[string]*bool{
			"collaboration": &closed,
			"commits":       &closed,
			"files":         &openFiles,
		},
	}
	sameFiles := []threadpanel.GitCommitFile{
		{Path: "src/a.go", Added: 3, Deleted: 1},
	}
	data := threadpanel.OverviewData{
		RootPath:       "/repo-a",
		CommittedFiles: sameFiles,
	}
	var selectedPaths []string
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.Overview(&state, threadpanel.OverviewData{}, threadpanel.OverviewOptions{Snapshot: func() (threadpanel.OverviewData, threadpanel.OverviewOptions) {
			return data, threadpanel.OverviewOptions{
				ReduceMotion: true,
				OnSelectFile: func(p string) { selectedPaths = append(selectedPaths, p) },
			}
		}})
	}, 420, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	rowA, ok := tt.AccessByRole(ui.RoleTreeItem, "a.go · +3 −1")
	if !ok {
		t.Fatal("missing a.go row under /repo-a")
	}
	tt.ClickAt(ui.Point{X: rowA.Bounds.X + 40, Y: rowA.Bounds.Y + rowA.Bounds.H/2})
	tt.Frame()
	if state.Selected["files"] != "src/a.go" {
		t.Fatalf("selected under /repo-a = %q, want src/a.go", state.Selected["files"])
	}

	// Copy absolute path under /repo-a.
	tt.RightClickAt(ui.Point{X: rowA.Bounds.X + 40, Y: rowA.Bounds.Y + rowA.Bounds.H/2})
	tt.Frame()
	if err := tt.Click("Copy"); err != nil {
		t.Fatalf("open Copy submenu under /repo-a: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Absolute Path"); err != nil {
		t.Fatalf("click Absolute Path under /repo-a: %v", err)
	}
	tt.Frame()
	if got := tt.Clipboard(); got != "/repo-a/src/a.go" {
		t.Fatalf("clipboard under /repo-a = %q, want /repo-a/src/a.go", got)
	}

	// Switch the same OverviewState to /repo-b with identical relative paths.
	data.RootPath = "/repo-b"
	state.Refresh()
	tt.Frame()
	tt.Frame()

	if state.Selected["files"] != "" {
		t.Fatalf("old selection leaked after switching root to /repo-b: %q", state.Selected["files"])
	}
	rowB, ok := tt.AccessByRole(ui.RoleTreeItem, "a.go · +3 −1")
	if !ok {
		t.Fatal("missing a.go row under /repo-b")
	}
	if rowB.Selected {
		t.Fatal("old tree selection remained active after switching root to /repo-b")
	}

	// Copy absolute path under /repo-b must use the new RootPath.
	tt.RightClickAt(ui.Point{X: rowB.Bounds.X + 40, Y: rowB.Bounds.Y + rowB.Bounds.H/2})
	tt.Frame()
	if err := tt.Click("Copy"); err != nil {
		t.Fatalf("open Copy submenu under /repo-b: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Absolute Path"); err != nil {
		t.Fatalf("click Absolute Path under /repo-b: %v", err)
	}
	tt.Frame()
	if got := tt.Clipboard(); got != "/repo-b/src/a.go" {
		t.Fatalf("clipboard under /repo-b = %q, want /repo-b/src/a.go", got)
	}
}

func TestOverviewUncommittedTreeRetiredAcrossEmptyRepoRoundTrip(t *testing.T) {
	openTrue := true
	closed := false
	state := threadpanel.OverviewState{
		Open: map[string]*bool{
			"collaboration": &closed,
			"commits":       &closed,
			"files":         &closed,
			"uncommitted":   &openTrue,
		},
	}
	uncommittedA := []threadpanel.GitCommitFile{
		{Path: "src/draft.go", Added: 7, Deleted: 2},
	}
	data := threadpanel.OverviewData{
		RootPath:         "/repo-a",
		CommittedFiles:   []threadpanel.GitCommitFile{{Path: "README.md", Added: 1, Deleted: 0}},
		UncommittedFiles: uncommittedA,
	}
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.Overview(&state, threadpanel.OverviewData{}, threadpanel.OverviewOptions{Snapshot: func() (threadpanel.OverviewData, threadpanel.OverviewOptions) {
			return data, threadpanel.OverviewOptions{ReduceMotion: true}
		}})
	}, 420, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Select the uncommitted file and collapse its parent directory "src" in repo A.
	draftRow, ok := tt.AccessByRole(ui.RoleTreeItem, "draft.go · +7 −2")
	if !ok {
		t.Fatal("missing uncommitted draft.go row under /repo-a")
	}
	tt.ClickAt(ui.Point{X: draftRow.Bounds.X + 40, Y: draftRow.Bounds.Y + draftRow.Bounds.H/2})
	tt.Frame()
	if state.Selected["uncommitted"] != "src/draft.go" {
		t.Fatalf("uncommitted selection under /repo-a = %q, want src/draft.go", state.Selected["uncommitted"])
	}
	srcDir, ok := tt.AccessByRole(ui.RoleTreeItem, "src · 1")
	if !ok {
		t.Fatal("missing uncommitted src directory row under /repo-a")
	}
	tt.ClickAt(ui.Point{X: srcDir.Bounds.X + 40, Y: srcDir.Bounds.Y + srcDir.Bounds.H/2})
	tt.Frame()
	if _, visible := tt.AccessByRole(ui.RoleTreeItem, "draft.go · +7 −2"); visible {
		t.Fatal("expected draft.go to collapse under src in /repo-a")
	}

	// Switch to /repo-b where UncommittedFiles is empty (section omitted).
	data.RootPath = "/repo-b"
	data.UncommittedFiles = nil
	state.Refresh()
	tt.Frame()
	tt.Frame()
	if state.Selected["uncommitted"] != "" {
		t.Fatalf("stale uncommitted selection survived switch to empty /repo-b: %q", state.Selected["uncommitted"])
	}

	// Switch back to /repo-a: old uncommitted selection and collapsed folder state must be gone.
	data.RootPath = "/repo-a"
	data.UncommittedFiles = uncommittedA
	state.Refresh()
	tt.Frame()
	tt.Frame()
	if state.Selected["uncommitted"] != "" {
		t.Fatalf("stale uncommitted selection reappeared after returning to /repo-a: %q", state.Selected["uncommitted"])
	}
	rebuiltDraft, ok := tt.AccessByRole(ui.RoleTreeItem, "draft.go · +7 −2")
	if !ok {
		t.Fatal("old collapsed directory state persisted across A -> B(empty) -> A round trip")
	}
	if rebuiltDraft.Selected {
		t.Fatal("old uncommitted tree selection persisted across A -> B(empty) -> A round trip")
	}
}

func TestOverviewGitPathPreservesLiteralBackslashFilename(t *testing.T) {
	openFiles := true
	closed := false
	state := threadpanel.OverviewState{
		Open: map[string]*bool{
			"collaboration": &closed,
			"commits":       &closed,
			"files":         &openFiles,
		},
	}
	data := threadpanel.OverviewData{
		RootPath: "/workspace/repo",
		CommittedFiles: []threadpanel.GitCommitFile{
			{Path: `a\b.go`, Added: 4, Deleted: 1},
			{Path: "a/b.go", Added: 9, Deleted: 3},
		},
	}
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.Overview(&state, data, threadpanel.OverviewOptions{ReduceMotion: true})
	}, 420, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Directory "a" must contain only "a/b.go" (count 1), while literal `a\b.go`
	// remains a distinct root-level file entry.
	dirA, okDir := tt.AccessByRole(ui.RoleTreeItem, "a · 1")
	childB, okChild := tt.AccessByRole(ui.RoleTreeItem, "b.go · +9 −3")
	backslashFile, okLit := tt.AccessByRole(ui.RoleTreeItem, `a\b.go · +4 −1`)
	if !okDir || !okChild || !okLit {
		t.Fatalf("expected dir a (count 1), child b.go, and root literal a\\b.go: dir=%v child=%v literal=%v",
			okDir, okChild, okLit)
	}
	if dirA.Bounds == backslashFile.Bounds || childB.Bounds == backslashFile.Bounds {
		t.Fatalf("literal backslash file collided with directory or slash child: dir=%+v child=%+v lit=%+v",
			dirA.Bounds, childB.Bounds, backslashFile.Bounds)
	}
}

func TestOverviewExplicitReduceMotionSectionsToggleInstantly(t *testing.T) {
	openFiles := false
	closed := false
	state := threadpanel.OverviewState{
		Open: map[string]*bool{
			"collaboration": &closed,
			"commits":       &closed,
			"files":         &openFiles,
		},
	}
	data := threadpanel.OverviewData{
		RootPath: "/workspace/repo",
		CommittedFiles: []threadpanel.GitCommitFile{
			{Path: "src/app.go", Added: 5, Deleted: 2},
		},
	}
	builds := 0
	tt := panelTester(t, func() {
		builds++
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.Overview(&state, data, threadpanel.OverviewOptions{ReduceMotion: true})
	}, 420, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: false}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	disc, ok := tt.AccessByRole(ui.RoleDisclosure, "Files changed")
	if !ok {
		t.Fatal("missing Files changed disclosure in Overview")
	}
	tt.ClickAt(ui.Point{X: disc.Bounds.X + 40, Y: disc.Bounds.Y + disc.Bounds.H/2})
	tt.Frame()
	if !openFiles {
		t.Fatal("clicking Files changed did not expand section")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "app.go · +5 −2"); !ok {
		t.Fatal("Overview file tree was not immediately visible on toggle under explicit ReduceMotion")
	}
	if tt.FrameRequested() {
		t.Fatal("Overview section toggle scheduled animation frames under explicit ReduceMotion")
	}
	before := builds
	tt.Advance(60 * time.Millisecond)
	if builds != before {
		t.Fatalf("Overview section toggle ran %d intermediate animation rebuilds under explicit ReduceMotion", builds-before)
	}
}

func TestOverviewCollaborationSlimRowsAndHoverCard(t *testing.T) {
	var state threadpanel.OverviewState
	data := threadpanel.OverviewData{
		Collaborators: []threadpanel.OverviewCollaborator{
			{
				ID:           "root-active",
				Title:        "Active child worker",
				ProviderIcon: icons.Terminal(),
				Tone:         status.SessionRunning,
				Duration:     "1m 12s",
				Relation:     threadpanel.CollabRelationChildSession,
				Subscription: threadpanel.CollabSubscriptionSubscribed,
				DeliveryMode: threadpanel.CollabDeliveryQueued,
				Runtime:      status.RuntimeAgent,
				Worktree:     "feat/slim-row",
				Summary:      "Checking trailing alignment across panels.",
				UpdatedText:  "Started · 1m",
				DefaultOpen:  false,
			},
			{
				ID:       "nested-child",
				ParentID: "root-active",
				Title:    "Hidden grandchild",
				Tone:     status.SessionIdle,
			},
			{
				ID:            "done-sub",
				Title:         "Settled subagent",
				ProviderIcon:  icons.Bot(),
				Tone:          status.SessionUnread, // must never render unread; completed shows quiet check
				Completed:     true,
				Duration:      "9m 99s", // must stay hidden inline when completed
				TotalDuration: "46s",
				Relation:      threadpanel.CollabRelationSubagent,
				Subscription:  threadpanel.CollabSubscriptionSubscribed,
				DeliveryMode:  threadpanel.CollabDeliveryImmediate,
				Summary:       "Contrast check finished.",
				UpdatedText:   "Finished · 4m",
			},
		},
	}

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.Overview(&state, data, threadpanel.OverviewOptions{ReduceMotion: true})
	}, 420, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// 1. Active row shows title, worktree badge, collapsed (+1) count, active duration, and trailing status dot to the right of title.
	titleRect, ok := tt.Find("Active child worker")
	if !ok {
		t.Fatal("missing Active child worker title")
	}
	if !tt.HasText("feat/slim-row") {
		t.Fatalf("missing Worktree badge on Overview collaborator; texts=%v", tt.Texts())
	}
	if !tt.HasText("(+1)") {
		t.Fatalf("missing collapsed (+1) descendant badge on Overview collaborator; texts=%v", tt.Texts())
	}
	durRect, ok := tt.Find("1m 12s")
	if !ok {
		t.Fatalf("missing active-only duration on Overview collaborator; texts=%v", tt.Texts())
	}
	statusRect, ok := tt.Find("Running")
	if !ok {
		t.Fatalf("missing trailing Running status dot; texts=%v", tt.Texts())
	}
	if durRect.X <= titleRect.X || statusRect.X <= durRect.X {
		t.Fatalf("expected [title < duration < trailing status dot], got title=%+v dur=%+v status=%+v",
			titleRect, durRect, statusRect)
	}

	// 2. Completed row hides inline Duration and shows trailing quiet Completed status (never unread).
	if tt.HasText("9m 99s") {
		t.Fatal("completed Overview collaborator must not linger inline Duration")
	}
	settledTitleRect, ok := tt.Find("Settled subagent")
	if !ok {
		t.Fatal("missing Settled subagent title")
	}
	completedRect, ok := tt.Find("Completed")
	if !ok {
		t.Fatalf("expected trailing Completed quiet check on settled collaborator; texts=%v", tt.Texts())
	}
	if completedRect.X <= settledTitleRect.X {
		t.Fatalf("expected trailing Completed check right of title: title=%+v completed=%+v", settledTitleRect, completedRect)
	}

	// 3. Slow left-opening hover card surfaces secondary metadata without cluttering the main row.
	tt.MoveTo(ui.Point{X: titleRect.X + 20, Y: titleRect.Y + titleRect.H/2})
	tt.Frame()
	tt.Advance(hovercard.SlowOpenDelay + 40*time.Millisecond)
	tt.Frame()
	if !tt.HasText("Checking trailing alignment across panels.") || !tt.HasText("Started · 1m") {
		t.Fatalf("expected slow hover card summary and footer on Overview collaborator; texts=%v", tt.Texts())
	}
}

func TestOverviewArtifactOutsideClickKeepsTargetFocus(t *testing.T) {
	var state threadpanel.OverviewState
	data := threadpanel.OverviewData{Artifacts: sampleOverviewData().Artifacts[:1]}
	clicks := 0
	tt := panelTester(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			ui.Button("Outside").OnClick(func() { clicks++ })
			threadpanel.Overview(&state, data, threadpanel.OverviewOptions{ReduceMotion: true})
		})
	}, 440, 540)
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Artifact details: Review specification"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !state.ArtifactDetailsOpen("specification") {
		t.Fatal("artifact details did not open")
	}
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if state.ArtifactDetailsOpen("specification") || clicks != 1 || !tt.Focused("Outside") {
		t.Fatalf("outside press left open=%v clicks=%d focus=%v", state.ArtifactDetailsOpen("specification"), clicks, tt.Focused("Outside"))
	}
}

func TestOverviewVisibilityDoesNotReplayExpandedGroups(t *testing.T) {
	state := threadpanel.OverviewState{CollaborationOpen: map[string]*bool{"parent": new(true)}}
	data := threadpanel.OverviewData{Collaborators: []threadpanel.OverviewCollaborator{
		{ID: "parent", Title: "Parent", Tone: status.SessionIdle},
		{ID: "child", Title: "Child", ParentID: "parent", Tone: status.SessionIdle},
	}}
	tt := panelTester(t, func() {
		threadpanel.Overview(&state, data, threadpanel.OverviewOptions{})
	}, 440, 540)
	tt.Advance(time.Second)
	if !tt.HasText("Child") || tt.Animating() {
		t.Fatal("expected an idle expanded group")
	}
	for _, hidden := range []bool{true, false} {
		tt.SetWindowHidden(hidden)
		tt.Frame()
		if tt.Animating() || (!hidden && !tt.HasText("Child")) {
			t.Fatalf("hidden=%v animating=%v child=%v", hidden, tt.Animating(), tt.HasText("Child"))
		}
	}
}
