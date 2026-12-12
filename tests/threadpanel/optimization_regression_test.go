package threadpanel_test

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func TestOverviewRightColumnAlignmentAcrossModesAndNoDrill(t *testing.T) {
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	for _, mode := range modes {
		for _, withDrill := range []bool{false, true} {
			name := fmt.Sprintf("mode-%v-drill-%v", mode, withDrill)
			t.Run(name, func(t *testing.T) {
				var state threadpanel.OverviewState
				data := sampleOverviewData()
				opts := threadpanel.OverviewOptions{ReduceMotion: true}
				if withDrill {
					opts.OnOpenChanges = func() {}
				}
				tt := panelTester(t, func() {
					theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
					threadpanel.Overview(&state, threadpanel.OverviewData{}, threadpanel.OverviewOptions{Snapshot: func() (threadpanel.OverviewData, threadpanel.OverviewOptions) { return data, opts }})
				}, 360, 1400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.SetLocale("en")
				tt.Frame()
				tt.Frame()

				deletedTotal, ok := tt.Find("−74")
				if !ok {
					t.Fatal("missing Files changed −74 total")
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
				for label, r := range map[string]ui.Rect{
					"Commit timestamp": commitTime,
					"File row stats":   fileDel,
				} {
					if diff := (r.X + r.W) - headerRight; diff < -2 || diff > 2 {
						t.Fatalf("%s right edge %.1f misaligned with Files changed total %.1f (diff=%.1f)",
							label, r.X+r.W, headerRight, diff)
					}
				}
			})
		}
	}
}

func TestOverviewFlushLeadingMetadataAlignment(t *testing.T) {
	var state threadpanel.OverviewState
	data := sampleOverviewData()
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.Overview(&state, data, threadpanel.OverviewOptions{ReduceMotion: true})
	}, 380, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	projectVal, ok := tt.Find("atlas-workspace")
	if !ok {
		t.Fatal("missing Project value text")
	}
	baseVal, ok := tt.Find("main")
	if !ok {
		t.Fatal("missing Comparison base value text")
	}
	// With FlushLeading: true, the SelectMinimal trigger text starts flush with
	// the plain-text value column instead of relying on negative margins.
	if diff := baseVal.X - projectVal.X; diff < -2 || diff > 2 {
		t.Fatalf("Comparison base text X=%.1f misaligned with Project value X=%.1f (diff=%.1f)",
			baseVal.X, projectVal.X, diff)
	}
}

func TestChangesPanelLazyMenusOpenAndDispatchActions(t *testing.T) {
	var state threadpanel.ChangesState
	prefs := threadpanel.ChangesPrefs{}
	var selectedScope threadpanel.ChangeScope
	prefsChanges := 0

	data := threadpanel.ChangesData{
		Scope:     threadpanel.ChangeScopeUncommitted,
		BaseLabel: "main",
		Files: []threadpanel.ChangeFile{
			{
				Path:    "pkg/app/main.go",
				Kind:    threadpanel.ChangeFileModified,
				Added:   12,
				Deleted: 4,
				OldText: "package app\nfunc old() {}\n",
				NewText: "package app\nfunc next() {}\n",
			},
			{
				Path:    "pkg/app/main_test.go",
				Kind:    threadpanel.ChangeFileModified,
				IsTest:  true,
				Added:   6,
				Deleted: 1,
				OldText: "package app\n",
				NewText: "package app\n// test\n",
			},
		},
	}
	opts := threadpanel.ChangesOptions{
		Prefs:        &prefs,
		Width:        760,
		ReduceMotion: true,
		OnScopeChange: func(sc threadpanel.ChangeScope) {
			selectedScope = sc
		},
		OnPrefsChange: func(next threadpanel.ChangesPrefs) {
			prefsChanges++
		},
	}

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.ChangesPanel(&state, data, opts)
	}, 760, 640, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Open scope dropdown from closed state and pick Branch scope.
	scopeBtn, ok := tt.AccessByRole(ui.RoleMenuButton, "Uncommitted")
	if !ok {
		t.Fatal("missing scope menu button")
	}
	tt.ClickAt(ui.Point{X: scopeBtn.Bounds.X + scopeBtn.Bounds.W/2, Y: scopeBtn.Bounds.Y + scopeBtn.Bounds.H/2})
	tt.Frame()
	branchItem, ok := tt.AccessByRole(ui.RoleMenuItemRadio, "Branch vs base")
	if !ok {
		t.Fatal("scope menu did not populate Branch vs base item on open")
	}
	tt.ClickAt(ui.Point{X: branchItem.Bounds.X + branchItem.Bounds.W/2, Y: branchItem.Bounds.Y + branchItem.Bounds.H/2})
	tt.Frame()
	if selectedScope != threadpanel.ChangeScopeBranch {
		t.Fatalf("OnScopeChange got %q, want %q", selectedScope, threadpanel.ChangeScopeBranch)
	}

	// Open options dropdown from closed state and toggle Hide tests.
	optBtn, ok := tt.AccessByRole(ui.RoleMenuButton, "Panel options")
	if !ok {
		t.Fatal("missing options menu button")
	}
	tt.ClickAt(ui.Point{X: optBtn.Bounds.X + optBtn.Bounds.W/2, Y: optBtn.Bounds.Y + optBtn.Bounds.H/2})
	tt.Frame()
	hideTestsItem, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Hide tests")
	if !ok {
		t.Fatal("options menu did not populate Hide tests switch on open")
	}
	tt.ClickAt(ui.Point{X: hideTestsItem.Bounds.X + hideTestsItem.Bounds.W/2, Y: hideTestsItem.Bounds.Y + hideTestsItem.Bounds.H/2})
	tt.Frame()
	if !prefs.HideTests || prefsChanges == 0 {
		t.Fatalf("toggling Hide test files failed: HideTests=%v prefsChanges=%d", prefs.HideTests, prefsChanges)
	}
}

func TestArtifactsPanelPreparedCacheDetectsInPlaceUpdates(t *testing.T) {
	now := time.Date(2026, 11, 14, 18, 0, 0, 0, time.UTC)
	var state threadpanel.ArtifactsState
	data := threadpanel.ArtifactsData{
		Now: now,
		Items: []threadpanel.Artifact{
			{
				ID:    "a1",
				Title: "Older Plan",
				Kind:  threadpanel.ArtifactKindDoc,
				Revisions: []threadpanel.ArtifactRevision{
					{ID: "1", Path: "/workspace/a1.md", UpdatedAt: now.Add(-30 * time.Minute), Content: "v1"},
				},
			},
			{
				ID:    "a2",
				Title: "Newer Report",
				Kind:  threadpanel.ArtifactKindDoc,
				Revisions: []threadpanel.ArtifactRevision{
					{ID: "1", Path: "/workspace/a2.md", UpdatedAt: now.Add(-5 * time.Minute), Content: "v1"},
				},
			},
		},
	}

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.ArtifactsPanel(&state, threadpanel.ArtifactsData{}, threadpanel.ArtifactsOptions{Snapshot: func() (threadpanel.ArtifactsData, threadpanel.ArtifactsOptions) {
			return data, threadpanel.ArtifactsOptions{
				Width:        760,
				ReduceMotion: true,
			}
		}})
	}, 760, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	olderRect, ok := tt.Find("Older Plan")
	if !ok {
		t.Fatal("missing Older Plan")
	}
	newerRect, ok := tt.Find("Newer Report")
	if !ok {
		t.Fatal("missing Newer Report")
	}
	if newerRect.Y >= olderRect.Y {
		t.Fatalf("expected Newer Report (Y=%.1f) above Older Plan (Y=%.1f)", newerRect.Y, olderRect.Y)
	}

	// Mutate revision timestamp and title in-place; cache must detect and re-sort.
	data.Items[0].Title = "Promoted Plan"
	data.Items[0].Revisions[0].UpdatedAt = now.Add(-1 * time.Minute)
	state.Refresh()
	tt.Frame()
	tt.Frame()

	promotedRect, ok := tt.Find("Promoted Plan")
	if !ok {
		t.Fatal("missing Promoted Plan after in-place update")
	}
	newerRect, ok = tt.Find("Newer Report")
	if !ok {
		t.Fatal("missing Newer Report after in-place update")
	}
	if promotedRect.Y >= newerRect.Y {
		t.Fatalf("expected Promoted Plan (Y=%.1f) sorted above Newer Report (Y=%.1f)", promotedRect.Y, newerRect.Y)
	}
}

func visibleFileTabAccess(tt *ui.Tester) []ui.AccessInfo {
	var tabs []ui.AccessInfo
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleTab {
			tabs = append(tabs, info)
		}
	}
	return tabs
}

func tabNames(tabs []ui.AccessInfo) []string {
	out := make([]string, len(tabs))
	for i, tab := range tabs {
		out[i] = tab.Name
	}
	return out
}

func findTabAccess(tabs []ui.AccessInfo, name string) (ui.AccessInfo, bool) {
	for _, tab := range tabs {
		if tab.Name == name {
			return tab, true
		}
	}
	return ui.AccessInfo{}, false
}

func TestFilesPanelTabWidthCacheSurvivesLocaleAndClose(t *testing.T) {
	openFiles := []string{
		"pkg/mod/config_00.go",
		"pkg/mod/router_01.go",
		"pkg/mod/worker_02.go",
		"pkg/mod/stream_03.go",
		"pkg/mod/parser_04.go",
		"pkg/mod/schema_05.go",
		"pkg/mod/client_06.go",
		"pkg/mod/server_07.go",
		"pkg/mod/metric_08.go",
		"pkg/mod/logger_09.go",
		"pkg/mod/buffer_10.go",
		"pkg/mod/engine_11.go",
	}
	var state threadpanel.FilesState
	prefs := threadpanel.FilesPrefs{TreeClosed: true}
	baseSize := ui.NewSignal(float32(14))
	data := threadpanel.FilesData{
		RootPath:  "/workspace",
		OpenFiles: openFiles,
		Document: &threadpanel.FileDocument{
			Path:     openFiles[0],
			Revision: "r1",
			Content:  "package mod\n",
		},
	}
	opts := threadpanel.FilesOptions{
		Prefs:        &prefs,
		Width:        440,
		ReduceMotion: true,
		OnSelectFile: func(string) {},
		OnCloseFile:  func(string) {},
	}

	tt := panelTester(t, func() {
		theme.AdoptOptions(ui.NewMemo(func() theme.AppearanceOptions {
			return theme.AppearanceOptions{Mode: theme.AppearanceDark, Typography: theme.TypographyOptions{BaseSize: baseSize.Get()}}
		}))
		threadpanel.FilesPanel(&state, threadpanel.FilesData{}, threadpanel.FilesOptions{Snapshot: func() (threadpanel.FilesData, threadpanel.FilesOptions) { return data, opts }})
	}, 440, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	baseTabs := visibleFileTabAccess(tt)
	if len(baseTabs) < 2 || len(baseTabs) >= len(openFiles) {
		t.Fatalf("expected overflowing subset of tabs at 440 DIP, got %d (%v)", len(baseTabs), tabNames(baseTabs))
	}
	if baseTabs[0].Name != "config_00.go" {
		t.Fatalf("expected leading active tab config_00.go, got %v", tabNames(baseTabs))
	}
	baseFirstW := baseTabs[0].Bounds.W
	baseSecondW := baseTabs[1].Bounds.W

	// Active (weight 600) vs inactive (weight 400) and Preview (italic) must use
	// distinct width cache entries and produce consistent geometry when toggled.
	state.PreviewTab = true
	state.PreviewPath = openFiles[1]
	state.Refresh()
	tt.Frame()
	tt.Frame()
	previewSecond, ok := findTabAccess(visibleFileTabAccess(tt), "router_01.go")
	if !ok {
		t.Fatal("missing preview tab router_01.go")
	}
	data.Document.Path = openFiles[1]
	state.PreviewPath = ""
	state.Refresh()
	tt.Frame()
	tt.Frame()
	activeSecond, ok := findTabAccess(visibleFileTabAccess(tt), "router_01.go")
	if !ok {
		t.Fatal("missing active tab router_01.go")
	}
	if activeSecond.Bounds.W < baseSecondW-0.5 {
		t.Fatalf("active bold tab shrank unexpectedly: inactive=%.2f active=%.2f preview=%.2f",
			baseSecondW, activeSecond.Bounds.W, previewSecond.Bounds.W)
	}
	// Restore active tab to index 0 before font-size invalidation check.
	data.Document.Path = openFiles[0]
	state.PreviewTab = false
	state.Refresh()
	tt.Frame()
	tt.Frame()

	// Enlarging typography size must invalidate tabWidthCache and widen tab geometry / shrink visible count.
	baseSize.Set(20)
	tt.Frame()
	tt.Frame()
	largeTabs := visibleFileTabAccess(tt)
	if len(largeTabs) == 0 {
		t.Fatal("missing tabs after font size increase")
	}
	largeFirstW := largeTabs[0].Bounds.W
	if largeFirstW <= baseFirstW+1 && len(largeTabs) >= len(baseTabs) {
		t.Fatalf("expected wider tabs or fewer visible tabs at BaseSize=20: base=(w=%.2f n=%d) large=(w=%.2f n=%d)",
			baseFirstW, len(baseTabs), largeFirstW, len(largeTabs))
	}

	// Restoring BaseSize=14 must invalidate back to the exact original layout.
	baseSize.Set(14)
	tt.Frame()
	tt.Frame()
	restoredTabs := visibleFileTabAccess(tt)
	if !slices.Equal(tabNames(restoredTabs), tabNames(baseTabs)) {
		t.Fatalf("visible tabs did not restore after BaseSize=14: got %v, want %v", tabNames(restoredTabs), tabNames(baseTabs))
	}
	if math.Abs(float64(restoredTabs[0].Bounds.W-baseFirstW)) > 0.5 {
		t.Fatalf("tab width did not restore after BaseSize=14: got %.2f, want %.2f", restoredTabs[0].Bounds.W, baseFirstW)
	}

	// Zoom change must invalidate cache and update layout, then restore at zoom=1.
	tt.SetZoom(1.5)
	tt.Frame()
	tt.Frame()
	zoomedTabs := visibleFileTabAccess(tt)
	if len(zoomedTabs) == 0 {
		t.Fatal("missing tabs at zoom 1.5")
	}
	tt.SetZoom(1.0)
	tt.Frame()
	tt.Frame()
	afterZoomTabs := visibleFileTabAccess(tt)
	if !slices.Equal(tabNames(afterZoomTabs), tabNames(baseTabs)) {
		t.Fatalf("visible tabs drifted after zoom round-trip: got %v, want %v", tabNames(afterZoomTabs), tabNames(baseTabs))
	}

	// Switch active tab to tail + change locale: window must shift away from config_00.go to anchor engine_11.go.
	data.Document.Path = openFiles[len(openFiles)-1]
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	tailTabs := visibleFileTabAccess(tt)
	if _, foundHead := findTabAccess(tailTabs, "config_00.go"); foundHead {
		t.Fatalf("expected leading tab config_00.go evicted when anchoring tail tab, got %v", tabNames(tailTabs))
	}
	tailActive, foundTail := findTabAccess(tailTabs, "engine_11.go")
	if !foundTail || tailActive.Bounds.W <= 0 {
		t.Fatalf("expected anchored tail tab engine_11.go with positive width, got %v", tabNames(tailTabs))
	}

	// Close() clears cached widths; rebuilding after Close() + typography change must match a fresh state.
	state.Close()
	baseSize.Set(18)
	tt.Frame()
	tt.Frame()
	afterCloseTabs := visibleFileTabAccess(tt)

	var freshState threadpanel.FilesState
	freshTT := panelTester(t, func() {
		theme.AdoptOptions(ui.NewMemo(func() theme.AppearanceOptions {
			return theme.AppearanceOptions{Mode: theme.AppearanceDark, Typography: theme.TypographyOptions{BaseSize: baseSize.Get()}}
		}))
		threadpanel.FilesPanel(&freshState, threadpanel.FilesData{}, threadpanel.FilesOptions{Snapshot: func() (threadpanel.FilesData, threadpanel.FilesOptions) { return data, opts }})
	}, 440, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	freshTT.SetLocale("zh-Hans")
	freshTT.Frame()
	freshTT.Frame()
	freshTabs := visibleFileTabAccess(freshTT)

	if !slices.Equal(tabNames(afterCloseTabs), tabNames(freshTabs)) {
		t.Fatalf("post-Close visible tabs %v diverged from fresh state %v", tabNames(afterCloseTabs), tabNames(freshTabs))
	}
	for i := range afterCloseTabs {
		if math.Abs(float64(afterCloseTabs[i].Bounds.W-freshTabs[i].Bounds.W)) > 0.5 {
			t.Fatalf("post-Close tab[%d] width %.2f diverged from fresh state %.2f",
				i, afterCloseTabs[i].Bounds.W, freshTabs[i].Bounds.W)
		}
	}
}

func collabRowShowsOverflowTooltip(t *testing.T, tt *ui.Tester, title string) bool {
	t.Helper()
	// Reset pointer outside rows so any previous tooltip dismisses cleanly.
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	tt.Advance(time.Second)

	row, ok := tt.AccessByRole(ui.RoleTreeItem, title)
	if !ok {
		t.Fatalf("missing collaborator tree item %q", title)
	}
	// Hover over the title region inside the row (past disclosure arrow + status dot).
	hoverX := row.Bounds.X + min(float32(56), row.Bounds.W*0.45)
	hoverY := row.Bounds.Y + row.Bounds.H/2
	tt.MoveTo(ui.Point{X: hoverX, Y: hoverY})
	tt.Advance(800 * time.Millisecond)

	shown := false
	for _, info := range tt.AccessAll() {
		if info.Role != ui.RoleTooltip {
			continue
		}
		// The native tooltip exposes its label as a child text node.
		for _, child := range tt.AccessAll() {
			if child.Role == ui.RoleText && child.Name == title && info.Bounds.Contains(child.Bounds.Center()) {
				shown = true
			}
		}
	}
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	tt.Advance(time.Second)
	return shown
}

func TestOverviewCollabTitleCacheHandlesLocaleSwitchAndOverflow(t *testing.T) {
	const title = "Review cache invalidation across layout widths"
	var state threadpanel.OverviewState
	data := sampleOverviewData()
	data.Collaborators = []threadpanel.OverviewCollaborator{
		{
			ID:    "overflow-node",
			Title: title,
			Tone:  status.SessionRunning,
		},
	}
	baseSize := ui.NewSignal(float32(14))
	tt := panelTester(t, func() {
		theme.AdoptOptions(ui.NewMemo(func() theme.AppearanceOptions {
			return theme.AppearanceOptions{Mode: theme.AppearanceDark, Typography: theme.TypographyOptions{BaseSize: baseSize.Get()}}
		}))
		threadpanel.Overview(&state, threadpanel.OverviewData{}, threadpanel.OverviewOptions{Snapshot: func() (threadpanel.OverviewData, threadpanel.OverviewOptions) {
			return data, threadpanel.OverviewOptions{ReduceMotion: true}
		}})
	}, 220, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Narrow width: title overflows and must attach its native tooltip.
	if !collabRowShowsOverflowTooltip(t, tt, title) {
		t.Fatalf("expected overflow tooltip at narrow width 220 DIP (BaseSize=14)")
	}

	// Wide width: title fits without truncation and tooltip must disappear.
	tt.Resize(520, 800)
	tt.Frame()
	tt.Frame()
	if collabRowShowsOverflowTooltip(t, tt, title) {
		t.Fatalf("unexpected overflow tooltip at wide width 520 DIP (BaseSize=14)")
	}

	// Borderline width where BaseSize=12 fits cleanly while BaseSize=20 overflows.
	baseSize.Set(12)
	tt.Resize(400, 800)
	tt.Frame()
	tt.Frame()
	if collabRowShowsOverflowTooltip(t, tt, title) {
		t.Fatalf("expected no overflow tooltip at 400 DIP with BaseSize=12")
	}

	// Increase font size at the exact same panel width: cache must invalidate on size,
	// causing the title to overflow and the tooltip to appear.
	baseSize.Set(20)
	tt.Frame()
	tt.Frame()
	if !collabRowShowsOverflowTooltip(t, tt, title) {
		t.Fatalf("expected overflow tooltip after increasing BaseSize 12 -> 20 at 400 DIP (cache must invalidate on size)")
	}

	// Locale switch + zoom round-trip must preserve accurate overflow detection.
	tt.SetLocale("zh-Hans")
	tt.SetZoom(1.25)
	tt.Frame()
	tt.Frame()
	if !collabRowShowsOverflowTooltip(t, tt, title) {
		t.Fatalf("expected overflow tooltip after locale switch and zoom=1.25 at BaseSize=20")
	}

	tt.SetZoom(1.0)
	baseSize.Set(12)
	tt.Frame()
	tt.Frame()
	if collabRowShowsOverflowTooltip(t, tt, title) {
		t.Fatalf("expected overflow tooltip to clear after restoring BaseSize=12 and zoom=1.0")
	}
}

func legacyGitViewportLimit(total int, remaining float32) int {
	const (
		rowH     float32 = 28
		moreRowH float32 = 28
	)
	if total <= 0 || float32(total)*rowH <= remaining {
		return 0
	}
	fit := int((remaining - moreRowH) / rowH)
	if fit < 2 {
		fit = 2
	}
	if fit < total {
		return fit
	}
	return 0
}

func TestViewportFitGitExactBoundaries(t *testing.T) {
	const (
		rowH       float32 = 28
		moreRowH   float32 = 28
		bottomPadH float32 = theme.SpaceControl + theme.SpaceMicro
	)
	now := time.Date(2026, 11, 14, 18, 0, 0, 0, time.UTC)

	makeCommits := func(n int) []threadpanel.GitCommit {
		out := make([]threadpanel.GitCommit, n)
		for i := range n {
			out[i] = threadpanel.GitCommit{
				SHA:       fmt.Sprintf("%040x", i+1),
				Subject:   fmt.Sprintf("Commit %02d", i+1),
				Timestamp: now.Add(-time.Duration(i+1) * time.Minute),
			}
		}
		return out
	}

	measureCommittedListTop := func(t *testing.T, total int) float32 {
		t.Helper()
		var st threadpanel.GitState
		data := threadpanel.GitData{
			Branch:  "feat/fit",
			Commits: makeCommits(total),
			Now:     now,
		}
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			ui.Box().Style(s.Width(360), s.Height(900)).Children(func() {
				threadpanel.GitPanel(&st, data, threadpanel.GitOptions{
					Width:        360,
					FitViewport:  true,
					ReduceMotion: true,
				})
			})
		}, 400, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()
		listNode, ok := tt.AccessByRole(ui.RoleList, "Commits")
		if !ok {
			t.Fatal("missing Commits list for baseline listTop measurement")
		}
		return listNode.Bounds.Y
	}

	// Verify total = 0, 1, 2 never produce a non-zero auto limit across negative, zero, and tight heights.
	for _, total := range []int{0, 1, 2} {
		for _, boxH := range []float32{60, 114, 142, 170, 300} {
			t.Run(fmt.Sprintf("small-total-%d-h-%.0f", total, boxH), func(t *testing.T) {
				var st threadpanel.GitState
				data := threadpanel.GitData{
					Branch:  "feat/fit",
					Commits: makeCommits(total),
					Now:     now,
				}
				tt := panelTester(t, func() {
					theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
					ui.Box().Style(s.Width(360), s.Height(boxH)).Children(func() {
						threadpanel.GitPanel(&st, data, threadpanel.GitOptions{
							Width:        360,
							FitViewport:  true,
							ReduceMotion: true,
						})
					})
				}, 400, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.SetLocale("en")
				tt.Frame()
				tt.Frame()
				if got := st.GitAutoCommitLimit(); got != 0 {
					t.Fatalf("total=%d boxH=%.1f: got autoCommitsLimit=%d, want 0", total, boxH, got)
				}
			})
		}
	}

	// Table-driven exact boundary equivalence against legacyGitViewportLimit
	// across negative, zero, rowH, moreRowH, exact multiples, and 1-ULP/sub-DIP steps.
	for _, total := range []int{3, 6, 10} {
		listTop := measureCommittedListTop(t, total)
		base := listTop + bottomPadH
		fullH := float32(total) * rowH
		cases := []struct {
			name string
			boxH float32
		}{
			{"negative-large", max(float32(20), base-40)},
			{"negative-small", base - 1},
			{"zero", base},
			{"one-row", base + rowH},
			{"two-rows-minus-ulp", math.Nextafter32(base+2*rowH, 0)},
			{"two-rows", base + 2*rowH},
			{"two-rows-plus-more-minus-ulp", math.Nextafter32(base+2*rowH+moreRowH, 0)},
			{"two-rows-plus-more-exact", base + 2*rowH + moreRowH},
			{"three-rows-plus-more-minus-ulp", math.Nextafter32(base+3*rowH+moreRowH, 0)},
			{"three-rows-plus-more-exact", base + 3*rowH + moreRowH},
			{"full-minus-ulp", math.Nextafter32(base+fullH, 0)},
			{"full-minus-eps", base + fullH - 0.05},
			{"full-exact", base + fullH},
			{"full-plus-eps", base + fullH + 0.05},
		}
		for _, tc := range cases {
			boxH := tc.boxH
			effectiveRemaining := boxH - base
			want := legacyGitViewportLimit(total, effectiveRemaining)
			t.Run(fmt.Sprintf("total-%d-%s", total, tc.name), func(t *testing.T) {
				var st threadpanel.GitState
				data := threadpanel.GitData{
					Branch:  "feat/fit",
					Commits: makeCommits(total),
					Now:     now,
				}
				tt := panelTester(t, func() {
					theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
					ui.Box().Style(s.Width(360), s.Height(boxH)).Children(func() {
						threadpanel.GitPanel(&st, data, threadpanel.GitOptions{
							Width:        360,
							FitViewport:  true,
							ReduceMotion: true,
						})
					})
				}, 400, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.SetLocale("en")
				tt.Frame()
				tt.Frame()
				// Recompute actual remaining from committed list top if it shifted by sub-pixel rounding.
				if listNode, ok := tt.AccessByRole(ui.RoleList, "Commits"); ok && listNode.Bounds.H > 0 {
					actualRemaining := boxH - listNode.Bounds.Y - bottomPadH
					want = legacyGitViewportLimit(total, actualRemaining)
				}
				if got := st.GitAutoCommitLimit(); got != want {
					t.Fatalf("total=%d boxH=%.5f remaining=%.5f: got limit=%d, want legacy=%d",
						total, boxH, effectiveRemaining, got, want)
				}
			})
		}
	}
}

func TestViewportFitCollaborationExactBoundaries(t *testing.T) {
	// Two present sections (Context=4, Subagents=4), no ChildSessions, no Completed, no Search:
	// fixedUsed = header(36) + scrollPad(28) + 2*(sectionHeader 22 + hairline 2) + sectionGap(8) = 120.
	// rowStepH = 32, moreRowH = 28.
	// Full (Tier 0): 4*32 + 4*32 = 256.
	// Tier 1 k=3: (3*32 + 28)*2 = 248.
	// Tier 1 k=2: (2*32 + 28)*2 = 184.
	// Tier 2 (< 184): context=2, subagents=1.
	const fixedUsed float32 = 120
	data := threadpanel.CollaborationData{
		CurrentID: "cur",
		Members: []threadpanel.CollabMember{
			{ID: "parent", Title: "Parent", Relation: threadpanel.CollabRelationParent, Tone: status.SessionIdle},
			{ID: "cur", Title: "Current", Relation: threadpanel.CollabRelationCurrent, Tone: status.SessionRunning},
			{ID: "sib-1", Title: "Sibling 1", Relation: threadpanel.CollabRelationSibling, Tone: status.SessionIdle},
			{ID: "sib-2", Title: "Sibling 2", Relation: threadpanel.CollabRelationSibling, Tone: status.SessionIdle},
			{ID: "sub-1", Title: "Subagent 1", ParentID: "cur", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionRunning},
			{ID: "sub-2", Title: "Subagent 2", ParentID: "cur", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionRunning},
			{ID: "sub-3", Title: "Subagent 3", ParentID: "cur", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionIdle},
			{ID: "sub-4", Title: "Subagent 4", ParentID: "cur", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionIdle},
		},
	}

	cases := []struct {
		name    string
		boxH    float32
		wantCtx int
		wantSub int
	}{
		{"negative", fixedUsed - 40, 2, 1},
		{"zero", fixedUsed, 2, 1},
		{"row-28", fixedUsed + 28, 2, 1},
		{"row-56", fixedUsed + 56, 2, 1},
		{"row-84", fixedUsed + 84, 2, 1},
		{"tier1-k2-minus-ulp", math.Nextafter32(fixedUsed+184, 0), 2, 1},
		{"tier1-k2-exact", fixedUsed + 184, 2, 2},
		{"tier1-k3-minus-ulp", math.Nextafter32(fixedUsed+248, 0), 2, 2},
		{"tier1-k3-exact", fixedUsed + 248, 3, 3},
		{"tier0-full-minus-ulp", math.Nextafter32(fixedUsed+256, 0), 3, 3},
		{"tier0-full-exact", fixedUsed + 256, 0, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var st threadpanel.CollaborationState
			boxH := tc.boxH
			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				ui.Box().Style(s.Width(360), s.Height(boxH)).Children(func() {
					threadpanel.CollaborationPanel(&st, data, threadpanel.CollaborationOptions{
						FitViewport:  true,
						ReduceMotion: true,
					})
				})
			}, 400, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()
			gotCtx, gotChild, gotSub := st.CollaborationAutoLimits()
			if gotCtx != tc.wantCtx || gotChild != 0 || gotSub != tc.wantSub {
				t.Fatalf("remaining=%.5f (boxH=%.5f): got limits=(%d,%d,%d), want (%d,0,%d)",
					boxH-fixedUsed, boxH, gotCtx, gotChild, gotSub, tc.wantCtx, tc.wantSub)
			}
		})
	}

	// Small totals (Context=2, Subagents=1) at negative/zero remaining must never set non-zero limits.
	smallData := threadpanel.CollaborationData{
		CurrentID: "cur",
		Members: []threadpanel.CollabMember{
			{ID: "parent", Title: "Parent", Relation: threadpanel.CollabRelationParent, Tone: status.SessionIdle},
			{ID: "cur", Title: "Current", Relation: threadpanel.CollabRelationCurrent, Tone: status.SessionRunning},
			{ID: "sub-1", Title: "Subagent 1", ParentID: "cur", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionRunning},
		},
	}
	for _, remaining := range []float32{-20, 0, 28} {
		var st threadpanel.CollaborationState
		boxH := fixedUsed + remaining
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			ui.Box().Style(s.Width(360), s.Height(boxH)).Children(func() {
				threadpanel.CollaborationPanel(&st, smallData, threadpanel.CollaborationOptions{
					FitViewport:  true,
					ReduceMotion: true,
				})
			})
		}, 400, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()
		gotCtx, gotChild, gotSub := st.CollaborationAutoLimits()
		if gotCtx != 0 || gotChild != 0 || gotSub != 0 {
			t.Fatalf("small totals remaining=%.1f: got limits=(%d,%d,%d), want (0,0,0)",
				remaining, gotCtx, gotChild, gotSub)
		}
	}
}

func TestViewportFitOverviewExactBoundaries(t *testing.T) {
	// Empty metadata, 0 collaborators (open header 42 + pad 10 = 52), git heading (26),
	// 2 secondary headers (commits 42 + files 42 = 84), scrollPad (20) => fixedUsed = 182.
	// 5 commits + 5 flat root files (0 directories):
	// Tier 0 full: commits (5*28 + 10 = 150) + files (5*26 + 10 = 140) = 290.
	// Tier 1 k=3:  commits (3*28 + 10 + 28 = 122) + files (3*26 + 10 + 28 = 116) = 238.
	// Tier 1 k=2:  commits (2*28 + 10 + 28 = 94) + files (2*26 + 10 + 28 = 90) = 184.
	// Tier 2 (< 184): fold both in sync (open=false, limits=0).
	const fixedUsed float32 = 182
	now := time.Date(2026, 11, 14, 18, 0, 0, 0, time.UTC)
	makeData := func(n int) threadpanel.OverviewData {
		commits := make([]threadpanel.GitCommit, n)
		files := make([]threadpanel.GitCommitFile, n)
		for i := range n {
			commits[i] = threadpanel.GitCommit{
				SHA:       fmt.Sprintf("%040x", i+1),
				Subject:   fmt.Sprintf("Commit %d", i+1),
				Timestamp: now.Add(-time.Duration(i+1) * time.Minute),
			}
			files[i] = threadpanel.GitCommitFile{
				Path:    fmt.Sprintf("file_%d.go", i+1),
				Added:   10,
				Deleted: 2,
			}
		}
		return threadpanel.OverviewData{
			Commits:        commits,
			CommittedFiles: files,
			Now:            now,
		}
	}

	data5 := makeData(5)
	cases := []struct {
		name      string
		boxH      float32
		wantOpen  bool
		wantLimit int
	}{
		{"negative", fixedUsed - 40, false, 0},
		{"zero", fixedUsed, false, 0},
		{"row-28", fixedUsed + 28, false, 0},
		{"row-56", fixedUsed + 56, false, 0},
		{"row-84", fixedUsed + 84, false, 0},
		{"tier1-k2-minus-ulp", math.Nextafter32(fixedUsed+184, 0), false, 0},
		{"tier1-k2-exact", fixedUsed + 184, true, 2},
		{"tier1-k3-minus-ulp", math.Nextafter32(fixedUsed+238, 0), true, 2},
		{"tier1-k3-exact", fixedUsed + 238, true, 3},
		{"tier0-full-minus-ulp", math.Nextafter32(fixedUsed+290, 0), true, 3},
		{"tier0-full-exact", fixedUsed + 290, true, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var st threadpanel.OverviewState
			boxH := tc.boxH
			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				ui.Box().Style(s.Width(360), s.Height(boxH)).Children(func() {
					threadpanel.Overview(&st, data5, threadpanel.OverviewOptions{
						FitViewport:  true,
						ReduceMotion: true,
					})
				})
			}, 400, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			cLim, fLim, aLim := st.OverviewAutoLimits()
			if *st.Open["commits"] != tc.wantOpen || *st.Open["files"] != tc.wantOpen {
				t.Fatalf("remaining=%.5f (boxH=%.5f): open=(commits:%v files:%v), want %v",
					boxH-fixedUsed, boxH, *st.Open["commits"], *st.Open["files"], tc.wantOpen)
			}
			if cLim != tc.wantLimit || fLim != tc.wantLimit || aLim != 0 {
				t.Fatalf("remaining=%.5f (boxH=%.5f): limits=(%d,%d,%d), want (%d,%d,0)",
					boxH-fixedUsed, boxH, cLim, fLim, aLim, tc.wantLimit, tc.wantLimit)
			}
		})
	}

	// Small totals (0, 1, 2): when remaining >= full cost they open uncapped; when remaining < full cost they fold in sync.
	for _, n := range []int{0, 1, 2} {
		dataN := makeData(n)
		fullCost := float32(n)*28 + 10 + float32(n)*26 + 10
		for _, tc := range []struct {
			label    string
			boxH     float32
			wantOpen bool
		}{
			{"below-full", math.Nextafter32(fixedUsed+fullCost, 0), false},
			{"exact-full", fixedUsed + fullCost, true},
		} {
			t.Run(fmt.Sprintf("small-total-%d-%s", n, tc.label), func(t *testing.T) {
				var st threadpanel.OverviewState
				boxH := tc.boxH
				tt := panelTester(t, func() {
					theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
					ui.Box().Style(s.Width(360), s.Height(boxH)).Children(func() {
						threadpanel.Overview(&st, dataN, threadpanel.OverviewOptions{
							FitViewport:  true,
							ReduceMotion: true,
						})
					})
				}, 400, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.SetLocale("en")
				tt.Frame()
				tt.Frame()
				cLim, fLim, aLim := st.OverviewAutoLimits()
				if *st.Open["commits"] != tc.wantOpen || *st.Open["files"] != tc.wantOpen || cLim != 0 || fLim != 0 || aLim != 0 {
					t.Fatalf("total=%d remaining=%.5f (boxH=%.5f): open=(%v,%v) limits=(%d,%d,%d), want open=%v limits=(0,0,0)",
						n, boxH-fixedUsed, boxH, *st.Open["commits"], *st.Open["files"], cLim, fLim, aLim, tc.wantOpen)
				}
			})
		}
	}
}
