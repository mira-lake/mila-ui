package threadpanel_test

import (
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func sampleArtifactsData() threadpanel.ArtifactsData {
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	return threadpanel.ArtifactsData{
		Now: now,
		Items: []threadpanel.Artifact{
			{
				ID:           "data-1",
				Title:        "Metrics snapshot",
				Kind:         threadpanel.ArtifactKindData,
				SourceAgent:  "Bench runner",
				SourceTurnID: "turn-42",
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "reports/metrics.json",
						SizeLabel: "4 KB",
						UpdatedAt: now.Add(-25 * time.Minute),
						Language:  "json",
						Content:   "{\n  \"passed\": 18,\n  \"failed\": 0\n}\n",
					},
				},
				SiblingIDs: []string{"doc-1"},
			},
			{
				ID:           "doc-1",
				Title:        "Verification report",
				Kind:         threadpanel.ArtifactKindDoc,
				SourceAgent:  "Review agent",
				SourceTurnID: "turn-42",
				TurnExcerpt:  "Summarize final checks and attach metrics",
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "docs/verification-v1.md",
						SizeLabel: "9 KB",
						UpdatedAt: now.Add(-40 * time.Minute),
						Content:   "# Draft Report\n\nInitial draft text from first revision.\n",
					},
					{
						ID:        "2",
						Path:      "docs/verification-v2.md",
						SizeLabel: "14 KB",
						UpdatedAt: now.Add(-12 * time.Minute),
						Content:   "# Final Report\n\nAll checks passed in latest revision.\n",
					},
				},
				SiblingIDs: []string{"data-1", "missing-id", "doc-1"},
			},
			{
				ID:           "img-1",
				Title:        "Layout capture",
				Kind:         threadpanel.ArtifactKindImage,
				SourceTurnID: "turn-18",
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "captures/layout.png",
						SizeLabel: "128 KB",
						UpdatedAt: now.Add(-2 * time.Hour),
						Summary:   "Captured at default desktop density.",
					},
				},
			},
			{
				ID:    "page-1",
				Title: "Trace preview",
				Kind:  threadpanel.ArtifactKindPage,
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "out/trace.html",
						SizeLabel: "52 KB",
						UpdatedAt: now.Add(-3 * time.Hour),
						Summary:   "Standalone HTML trace summary.",
					},
				},
			},
			{
				ID:    "bin-1",
				Title: "Archive bundle",
				Kind:  threadpanel.ArtifactKindOther,
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "dist/bundle.tar.gz",
						SizeLabel: "2.1 MB",
						UpdatedAt: now.Add(-4 * time.Hour),
					},
				},
			},
		},
	}
}

func newArtifactsTester(t testing.TB,
	state *threadpanel.ArtifactsState,
	data *threadpanel.ArtifactsData,
	opts *threadpanel.ArtifactsOptions,
	mode theme.AppearanceMode,
	width, height int,
	locale string,
) *ui.Tester {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
	dataSig := ui.NewSignal(data)
	tt := panelTester(t, func() {
		theme.AdoptAppearance(app)
		threadpanel.ArtifactsPanel(state, dataSig, *opts)
	}, float32(width), float32(height), ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale(locale)
	tt.Frame()
	return tt
}

func TestArtifactsPanelActiveRevisionHelper(t *testing.T) {
	var nilState *threadpanel.ArtifactsState
	empty := threadpanel.Artifact{ID: "empty"}
	if rev, latest := nilState.ActiveRevision(empty); rev.ID != "" || latest {
		t.Fatalf("empty revisions = (%+v, %v), want zero and false", rev, latest)
	}

	item := sampleArtifactsData().Items[1] // doc-1 with revisions 1, 2
	if rev, latest := nilState.ActiveRevision(item); rev.ID != "2" || !latest {
		t.Fatalf("nil state ActiveRevision = (%q, %v), want (\"2\", true)", rev.ID, latest)
	}

	state := &threadpanel.ArtifactsState{}
	if rev, latest := state.ActiveRevision(item); rev.ID != "2" || !latest {
		t.Fatalf("default ActiveRevision = (%q, %v), want (\"2\", true)", rev.ID, latest)
	}

	state.SelectedVersions = map[string]string{"doc-1": "1"}
	if rev, latest := state.ActiveRevision(item); rev.ID != "1" || latest {
		t.Fatalf("older ActiveRevision = (%q, %v), want (\"1\", false)", rev.ID, latest)
	}

	state.SelectedVersions["doc-1"] = "does-not-exist"
	if rev, latest := state.ActiveRevision(item); rev.ID != "2" || !latest {
		t.Fatalf("unknown fallback ActiveRevision = (%q, %v), want (\"2\", true)", rev.ID, latest)
	}
}

func TestArtifactsPanelNarrowDrillDownAndWideSplit(t *testing.T) {
	data := sampleArtifactsData()
	state := &threadpanel.ArtifactsState{}
	var selected []string
	opts := threadpanel.ArtifactsOptions{
		Width: 340,
		OnSelect: func(id string) {
			selected = append(selected, id)
		},
	}

	tt := newArtifactsTester(t, state, &data, &opts, theme.AppearanceDark, 340, 680, "en")
	if !tt.HasText("Verification report") || !tt.HasText("Metrics snapshot") {
		t.Fatalf("expected deliverable list in narrow mode, texts=%v", tt.Texts())
	}
	if state.ProvenanceOpen == nil || *state.ProvenanceOpen {
		t.Fatalf("expected narrow ProvenanceOpen initialized to false, got %v", state.ProvenanceOpen)
	}

	// Verify newest-first ordering (doc-1 is 12m ago, data-1 is 25m ago).
	docRect, okDoc := tt.Find("Verification report")
	dataRect, okData := tt.Find("Metrics snapshot")
	if !okDoc || !okData || docRect.Y >= dataRect.Y {
		t.Fatalf("expected newest-first ordering doc-1 before data-1: doc=%+v data=%+v", docRect, dataRect)
	}

	// Verify filter chips stay within narrow 340 DIP width without horizontal clipping.
	for _, chip := range []string{"All", "Docs", "Images", "Data", "Pages"} {
		info, ok := tt.AccessByRole(ui.RoleButton, chip)
		if !ok {
			t.Fatalf("missing filter button %q", chip)
		}
		if info.Bounds.X+info.Bounds.W > 340.5 {
			t.Fatalf("filter button %q clipped past 340 DIP: %+v", chip, info.Bounds)
		}
	}

	// Clicking an artifact title drills into the preview pane.
	titleBtn, found := tt.AccessByRole(ui.RoleButton, "Verification report")
	if !found {
		t.Fatal("missing Verification report title button")
	}
	tt.ClickAt(ui.Point{X: titleBtn.Bounds.X + titleBtn.Bounds.W/2, Y: titleBtn.Bounds.Y + titleBtn.Bounds.H/2})
	tt.Frame()
	if !state.DetailOpen || state.SelectedID != "doc-1" {
		t.Fatalf("expected DetailOpen=true SelectedID=doc-1, got detail=%v id=%q", state.DetailOpen, state.SelectedID)
	}
	if len(selected) != 1 || selected[0] != "doc-1" {
		t.Fatalf("OnSelect = %v, want [doc-1]", selected)
	}
	if !tt.HasText("Final Report") {
		t.Fatalf("expected markdown preview content after drill-down, texts=%v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Back"); !ok {
		t.Fatalf("expected Back button in narrow drill-down")
	}

	// Verify Back returns to list while retaining SelectedID.
	if err := tt.Click("Back"); err != nil {
		t.Fatalf("click Back: %v", err)
	}
	tt.Frame()
	if state.DetailOpen {
		t.Fatalf("expected DetailOpen=false after clicking Back")
	}
	if !tt.HasText("Metrics snapshot") {
		t.Fatalf("expected list restored after Back, texts=%v", tt.Texts())
	}

	// Re-activating the already-selected artifact title re-opens preview.
	titleBtn, ok := tt.AccessByRole(ui.RoleButton, "Verification report")
	if !ok {
		t.Fatalf("missing title activation button for Verification report")
	}
	tt.ClickAt(ui.Point{X: titleBtn.Bounds.X + titleBtn.Bounds.W/2, Y: titleBtn.Bounds.Y + titleBtn.Bounds.H/2})
	tt.Frame()
	if !state.DetailOpen || state.SelectedID != "doc-1" {
		t.Fatalf("expected re-opening selected artifact via title button, got detail=%v id=%q", state.DetailOpen, state.SelectedID)
	}
	if err := tt.Click("Back"); err != nil {
		t.Fatalf("second click Back: %v", err)
	}
	tt.Frame()

	// Narrow provenance starts collapsed and expands on clicking Source disclosure.
	metricsBtn, foundMetrics := tt.AccessByRole(ui.RoleButton, "Metrics snapshot")
	if !foundMetrics {
		t.Fatal("missing Metrics snapshot title button")
	}
	tt.ClickAt(ui.Point{X: metricsBtn.Bounds.X + metricsBtn.Bounds.W/2, Y: metricsBtn.Bounds.Y + metricsBtn.Bounds.H/2})
	tt.Frame()
	if !state.DetailOpen || state.SelectedID != "data-1" {
		t.Fatalf("expected drill-down into data-1, got detail=%v id=%q", state.DetailOpen, state.SelectedID)
	}
	if err := tt.Click("Source"); err != nil {
		t.Fatalf("expand narrow provenance: %v", err)
	}
	tt.Frame()
	if !*state.ProvenanceOpen {
		t.Fatalf("expected narrow ProvenanceOpen=true after clicking disclosure")
	}

	// Wide split (760 DIP) shows empty selection prompt beside list when SelectedID is empty.
	wideState := &threadpanel.ArtifactsState{}
	wideOpts := threadpanel.ArtifactsOptions{Width: 760}
	wtt := newArtifactsTester(t, wideState, &data, &wideOpts, theme.AppearanceLight, 760, 680, "en")
	if wideState.ProvenanceOpen == nil || !*wideState.ProvenanceOpen {
		t.Fatalf("expected wide ProvenanceOpen initialized to true, got %v", wideState.ProvenanceOpen)
	}
	if !wtt.HasText("Select an artifact to preview") {
		t.Fatalf("expected empty selection prompt in wide mode, texts=%v", wtt.Texts())
	}

	// Clicking an item displays list and preview side-by-side (list <= 240, preview >= 240).
	if err := wtt.Click("Verification report"); err != nil {
		t.Fatalf("wide click Verification report: %v", err)
	}
	wtt.Frame()
	if !wtt.HasText("Metrics snapshot") || !wtt.HasText("Final Report") {
		t.Fatalf("expected both list and preview visible in wide split, texts=%v", wtt.Texts())
	}
	listRect, okList := wtt.Find("Metrics snapshot")
	previewRect, okPreview := wtt.Find("Final Report")
	if !okList || !okPreview || listRect.X >= 240 || previewRect.X < 240 {
		t.Fatalf("expected side-by-side split around 240 DIP: list=%+v preview=%+v", listRect, previewRect)
	}
}

func TestArtifactsPanelKindFilterSearchAndDeduplication(t *testing.T) {
	data := sampleArtifactsData()
	// Append an older duplicate of doc-1; prepareArtifacts must keep the newer snapshot.
	olderDup := data.Items[1]
	olderDup.Title = "Stale duplicate report"
	olderDup.Revisions = []threadpanel.ArtifactRevision{
		{ID: "0", Path: "docs/old.md", UpdatedAt: data.Now.Add(-5 * time.Hour)},
	}
	data.Items = append(data.Items, olderDup)

	state := &threadpanel.ArtifactsState{}
	opts := threadpanel.ArtifactsOptions{Width: 340}
	tt := newArtifactsTester(t, state, &data, &opts, theme.AppearanceDark, 340, 680, "en")

	if tt.HasText("Stale duplicate report") {
		t.Fatalf("expected duplicate Artifact.ID to be deduplicated in favor of newer revision")
	}

	// Filter: Docs
	if err := tt.Click("Docs"); err != nil {
		t.Fatalf("click Docs: %v", err)
	}
	tt.Frame()
	if state.KindFilter != threadpanel.ArtifactKindDoc {
		t.Fatalf("KindFilter = %q, want doc", state.KindFilter)
	}
	if !tt.HasText("Verification report") || tt.HasText("Metrics snapshot") || tt.HasText("Layout capture") {
		t.Fatalf("Docs filter mismatch, texts=%v", tt.Texts())
	}

	// Filter: Data
	if err := tt.Click("Data"); err != nil {
		t.Fatalf("click Data: %v", err)
	}
	tt.Frame()
	if state.KindFilter != threadpanel.ArtifactKindData {
		t.Fatalf("KindFilter = %q, want data", state.KindFilter)
	}
	if !tt.HasText("Metrics snapshot") || tt.HasText("Verification report") || tt.HasText("Layout capture") {
		t.Fatalf("Data filter mismatch, texts=%v", tt.Texts())
	}

	// Filter: Images
	if err := tt.Click("Images"); err != nil {
		t.Fatalf("click Images: %v", err)
	}
	tt.Frame()
	if state.KindFilter != threadpanel.ArtifactKindImage {
		t.Fatalf("KindFilter = %q, want image", state.KindFilter)
	}
	if !tt.HasText("Layout capture") || tt.HasText("Metrics snapshot") || tt.HasText("Verification report") {
		t.Fatalf("Images filter mismatch, texts=%v", tt.Texts())
	}

	// Reset to All and search by path substring and source agent.
	if err := tt.Click("All"); err != nil {
		t.Fatalf("click All: %v", err)
	}
	tt.Frame()

	state.Query = "metrics.json"
	state.Refresh()
	tt.Frame()
	if !tt.HasText("Metrics snapshot") || tt.HasText("Verification report") {
		t.Fatalf("search by path mismatch, texts=%v", tt.Texts())
	}

	state.Query = "review agent"
	state.Refresh()
	tt.Frame()
	if !tt.HasText("Verification report") || tt.HasText("Metrics snapshot") {
		t.Fatalf("search by agent mismatch, texts=%v", tt.Texts())
	}

	state.Query = "no-such-deliverable-xyz"
	state.Refresh()
	tt.Frame()
	if !tt.HasText("No matching artifacts") {
		t.Fatalf("expected no-match message on unmatched query, texts=%v", tt.Texts())
	}
}

func TestArtifactsPanelVersionSwitcherAndOlderBanner(t *testing.T) {
	data := sampleArtifactsData()
	state := &threadpanel.ArtifactsState{SelectedID: "doc-1"}
	type versionEvent struct{ artifactID, revisionID string }
	var events []versionEvent
	opts := threadpanel.ArtifactsOptions{
		Width: 760,
		OnSelectVersion: func(artifactID, revisionID string) {
			events = append(events, versionEvent{artifactID, revisionID})
		},
	}

	tt := newArtifactsTester(t, state, &data, &opts, theme.AppearanceDark, 760, 680, "en")
	if !tt.HasText("Final Report") || tt.HasText("Viewing v1 of 2") {
		t.Fatalf("expected latest revision without older banner initially, texts=%v", tt.Texts())
	}

	// Open version picker and choose v1.
	trigger, ok := tt.AccessNamed("Version")
	if !ok {
		t.Fatalf("missing Version select trigger")
	}
	tt.ClickAt(ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
	tt.Frame()
	if err := tt.Click("v1"); err != nil {
		t.Fatalf("click v1 option: %v (texts=%v)", err, tt.Texts())
	}
	tt.Frame()

	if state.SelectedVersions["doc-1"] != "1" {
		t.Fatalf("SelectedVersions[doc-1] = %q, want \"1\"", state.SelectedVersions["doc-1"])
	}
	if len(events) != 1 || events[0] != (versionEvent{"doc-1", "1"}) {
		t.Fatalf("OnSelectVersion events = %+v, want [{doc-1 1}]", events)
	}
	if !tt.HasText("Viewing v1 of 2") {
		t.Fatalf("expected older-version banner \"Viewing v1 of 2\", texts=%v", tt.Texts())
	}
	if !tt.HasText("Draft Report") {
		t.Fatalf("expected v1 markdown content after version switch, texts=%v", tt.Texts())
	}

	// Verify localized zh-Hans older-version banner renders properly.
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("正在查看 v1 / 共 2 版") {
		t.Fatalf("expected zh-Hans older-version banner, texts=%v", tt.Texts())
	}
	tt.SetLocale("en")
	tt.Frame()

	// Click "Latest" in the banner to restore v2 and fire OnSelectVersion.
	if err := tt.Click("Latest"); err != nil {
		t.Fatalf("click Latest: %v", err)
	}
	tt.Frame()
	if state.SelectedVersions["doc-1"] != "2" {
		t.Fatalf("SelectedVersions[doc-1] = %q, want \"2\"", state.SelectedVersions["doc-1"])
	}
	if len(events) != 2 || events[1] != (versionEvent{"doc-1", "2"}) {
		t.Fatalf("OnSelectVersion events = %+v, want restore [{doc-1 2}]", events)
	}
	if tt.HasText("Viewing v1 of 2") || !tt.HasText("Final Report") {
		t.Fatalf("expected older banner dismissed and latest content restored, texts=%v", tt.Texts())
	}
}

func TestArtifactsPanelProvenanceActionsAndSiblingChips(t *testing.T) {
	data := sampleArtifactsData()
	// Filter list to Docs so Metrics snapshot only exists as a sibling chip in provenance.
	state := &threadpanel.ArtifactsState{
		SelectedID: "doc-1",
		KindFilter: threadpanel.ArtifactKindDoc,
	}
	var (
		openedArtifact, openedPath string
		jumpArtifact, jumpTurn     string
		selectedIDs                []string
	)
	opts := threadpanel.ArtifactsOptions{
		Width: 760,
		OnSelect: func(id string) {
			selectedIDs = append(selectedIDs, id)
		},
		OnOpenInWorkspace: func(artifactID, path string) {
			openedArtifact, openedPath = artifactID, path
		},
		OnJumpToTurn: func(artifactID, turnID string) {
			jumpArtifact, jumpTurn = artifactID, turnID
		},
	}

	tt := newArtifactsTester(t, state, &data, &opts, theme.AppearanceLight, 760, 760, "en")

	// Copy path via preview header CopyButton.
	if err := tt.Click("Copy path"); err != nil {
		t.Fatalf("click Copy path: %v", err)
	}
	tt.Frame()
	if tt.Clipboard() != "docs/verification-v2.md" {
		t.Fatalf("clipboard = %q, want docs/verification-v2.md", tt.Clipboard())
	}

	// Open in main tab via preview header button.
	if err := tt.Click("Open in main tab"); err != nil {
		t.Fatalf("click Open in main tab: %v", err)
	}
	if openedArtifact != "doc-1" || openedPath != "docs/verification-v2.md" {
		t.Fatalf("OnOpenInWorkspace = (%q, %q), want (doc-1, docs/verification-v2.md)", openedArtifact, openedPath)
	}

	// Show in conversation via provenance card.
	if err := tt.Click("Show in conversation"); err != nil {
		t.Fatalf("click Show in conversation: %v", err)
	}
	if jumpArtifact != "doc-1" || jumpTurn != "turn-42" {
		t.Fatalf("OnJumpToTurn = (%q, %q), want (doc-1, turn-42)", jumpArtifact, jumpTurn)
	}

	// Click "Metrics snapshot" sibling chip (not present in Docs-filtered list).
	chip, ok := tt.AccessByRole(ui.RoleButton, "Metrics snapshot")
	if !ok {
		t.Fatalf("missing sibling chip \"Metrics snapshot\"")
	}
	if chip.Bounds.X < 240 {
		t.Fatalf("expected sibling chip in right preview pane, got %+v", chip.Bounds)
	}
	tt.ClickAt(ui.Point{X: chip.Bounds.X + chip.Bounds.W/2, Y: chip.Bounds.Y + chip.Bounds.H/2})
	tt.Frame()

	if state.SelectedID != "data-1" {
		t.Fatalf("SelectedID after sibling click = %q, want data-1", state.SelectedID)
	}
	if len(selectedIDs) != 1 || selectedIDs[0] != "data-1" {
		t.Fatalf("OnSelect after sibling click = %v, want [data-1]", selectedIDs)
	}
	if !tt.HasText("metrics.json") {
		t.Fatalf("expected switched data artifact preview, texts=%v", tt.Texts())
	}

	// Verify image media preview card CTA invokes OnOpenInWorkspace.
	state.SelectedID = "img-1"
	state.Refresh()
	tt.Frame()
	openedArtifact, openedPath = "", ""
	if err := tt.Click("Open in main tab"); err != nil {
		t.Fatalf("click image Open in main tab: %v", err)
	}
	if openedArtifact != "img-1" || openedPath != "captures/layout.png" {
		t.Fatalf("image OnOpenInWorkspace = (%q, %q), want (img-1, captures/layout.png)", openedArtifact, openedPath)
	}
}

func TestArtifactsPanelAppearancesEmptyUnsupportedAndLargeContent(t *testing.T) {
	modes := []theme.AppearanceMode{
		theme.AppearanceLight,
		theme.AppearanceDark,
		theme.AppearanceBlack,
	}

	// Large multi-byte UTF-8 content where a 3-byte rune straddles the exact 32 KiB boundary.
	prefix := strings.Repeat("a", 32*1024-1)
	largeContent := prefix + "界" + strings.Repeat("z", 2048)
	wantTruncated := prefix + "\n…"
	const longTitle = "Very long deliverable title that should gracefully ellipsize while keeping at least eighty DIPs in the sticky preview header"

	for _, mode := range modes {
		for _, width := range []int{340, 760} {
			t.Run(fmt.Sprintf("%s-%d", mode, width), func(t *testing.T) {
				// Empty dataset
				emptyState := &threadpanel.ArtifactsState{}
				emptyData := threadpanel.ArtifactsData{}
				emptyOpts := threadpanel.ArtifactsOptions{Width: float32(width)}
				ett := newArtifactsTester(t, emptyState, &emptyData, &emptyOpts, mode, width, 640, "en")
				if !ett.HasText("No artifacts yet") {
					t.Fatalf("expected empty panel message for %s-%d", mode, width)
				}

				// Full dataset cycling through doc, data (large UTF-8), image, page, other, empty doc, and zero revisions.
				data := sampleArtifactsData()
				data.Items = append(data.Items,
					threadpanel.Artifact{
						ID:    "large-data",
						Title: longTitle,
						Kind:  threadpanel.ArtifactKindData,
						Revisions: []threadpanel.ArtifactRevision{
							{ID: "1", Path: "logs/large.txt", SizeLabel: "64 KB", UpdatedAt: data.Now, Content: largeContent},
							{ID: "2", Path: "logs/large-v2.txt", SizeLabel: "68 KB", UpdatedAt: data.Now, Content: largeContent},
						},
					},
					threadpanel.Artifact{
						ID:    "empty-doc",
						Title: "Empty note",
						Kind:  threadpanel.ArtifactKindDoc,
						Revisions: []threadpanel.ArtifactRevision{
							{ID: "1", Path: "docs/empty.md", UpdatedAt: data.Now, Content: "   "},
						},
					},
					threadpanel.Artifact{
						ID:    "no-rev",
						Title: "Pending artifact",
						Kind:  threadpanel.ArtifactKindDoc,
					},
				)
				state := &threadpanel.ArtifactsState{DetailOpen: true}
				opts := threadpanel.ArtifactsOptions{
					Width:             float32(width),
					OnOpenInWorkspace: func(string, string) {},
					OnJumpToTurn:      func(string, string) {},
				}
				tt := newArtifactsTester(t, state, &data, &opts, mode, width, 680, "en")

				for _, id := range []string{"doc-1", "data-1", "img-1", "page-1", "bin-1", "large-data", "empty-doc", "no-rev"} {
					state.SelectedID = id
					state.DetailOpen = true
					state.Refresh()
					tt.Frame()
					if id == "bin-1" || id == "empty-doc" || id == "no-rev" {
						if !tt.HasText("Preview unavailable for this file type") {
							t.Fatalf("expected unsupported message for %s in %s-%d, texts=%v", id, mode, width, tt.Texts())
						}
					}
					if id == "img-1" && !tt.HasText("Captured at default desktop density.") {
						t.Fatalf("expected image summary card caption in %s-%d", mode, width)
					}
					if id == "page-1" && !tt.HasText("Standalone HTML trace summary.") {
						t.Fatalf("expected page summary card caption in %s-%d", mode, width)
					}
					if id == "large-data" {
						headerTitle, ok := tt.Find(longTitle)
						if width >= int(threadpanel.WideSplitThreshold) {
							// Both panes expose the same title as text. Inspect the rightmost one.
							ok = false
							for _, acc := range tt.AccessAll() {
								if acc.Role == ui.RoleText && acc.Name == longTitle && (!ok || acc.Bounds.X > headerTitle.X) {
									headerTitle, ok = acc.Bounds, true
								}
							}
						}
						if !ok || headerTitle.W < 80 {
							t.Fatalf("expected sticky header title width floor >= 80 DIP in %s-%d, found=%v bounds=%+v", mode, width, ok, headerTitle)
						}
						if width >= int(threadpanel.WideSplitThreshold) && headerTitle.X < 240 {
							t.Fatalf("expected wide header title inside preview pane, got %+v", headerTitle)
						}
						gotSrc := state.CodeState.Source()
						if !utf8.ValidString(gotSrc) {
							t.Fatalf("truncated preview content produced invalid UTF-8")
						}
						if gotSrc != wantTruncated {
							t.Fatalf("truncated preview mismatch: got len=%d, want len=%d", len(gotSrc), len(wantTruncated))
						}
						for _, item := range data.Items {
							if item.ID == "large-data" && item.Revisions[0].Content != largeContent {
								t.Fatalf("caller data.Items Content mutated")
							}
						}
					}
				}
			})
		}
	}

	// Narrow keyboard arrow selection moves cursor without opening detail; Enter opens detail.
	narrowData := sampleArtifactsData()
	narrowState := &threadpanel.ArtifactsState{}
	narrowOpts := threadpanel.ArtifactsOptions{Width: 340}
	narrowTT := newArtifactsTester(t, narrowState, &narrowData, &narrowOpts, theme.AppearanceDark, 340, 680, "en")
	narrowState.List.Focus()
	narrowTT.Frame()
	narrowTT.Key(0, ui.KeyDown)
	if narrowState.DetailOpen {
		t.Fatal("narrow ArrowDown must move selection without opening detail")
	}
	narrowTT.Key(0, ui.KeyEnter)
	if !narrowState.DetailOpen {
		t.Fatal("narrow Enter must open selected artifact detail")
	}

	// RTL wide split renders cleanly with leading divider on the inner seam.
	rtlData := sampleArtifactsData()
	rtlState := &threadpanel.ArtifactsState{SelectedID: "doc-1", DetailOpen: true}
	rtlOpts := threadpanel.ArtifactsOptions{Width: 760}
	rtlTT := newArtifactsTester(t, rtlState, &rtlData, &rtlOpts, theme.AppearanceDark, 760, 640, "en")
	rtlTT.SetDirection(ui.RightToLeft)
	rtlTT.Frame()
	if !rtlTT.HasText("Verification report") {
		t.Fatal("RTL wide artifacts panel failed to render")
	}

	// Nil state must panic with the standard contract message.
	var panicked any
	tt := panelTester(t, func() {
		defer func() { panicked = recover() }()
		d := sampleArtifactsData()
		threadpanel.ArtifactsPanel(nil, ui.NewSignal(&d), threadpanel.ArtifactsOptions{Width: 760})
	}, 760, 400)
	tt.Frame()
	if panicked != "threadpanel: ArtifactsPanel requires a non-nil *ArtifactsState" {
		t.Fatalf("expected standard nil-state panic, got %v", panicked)
	}
}

func TestArtifactsPanelNarrowHidesOrphanedSeparatorDot(t *testing.T) {
	now := time.Date(2026, 11, 14, 18, 0, 0, 0, time.UTC)
	buildGalleryLikeData := func() threadpanel.ArtifactsData {
		return threadpanel.ArtifactsData{
			Now: now,
			Items: []threadpanel.Artifact{
				{
					ID:          "verification",
					Title:       "Regression results",
					Kind:        threadpanel.ArtifactKindData,
					SourceAgent: "Validate focus and keyboard shortcuts",
					Revisions: []threadpanel.ArtifactRevision{
						{ID: "1", Path: "/workspace/atlas/deliverables/review-verification.json", UpdatedAt: now.Add(-3 * time.Minute)},
					},
				},
				{
					ID:    "preview",
					Title: "Review marker preview",
					Kind:  threadpanel.ArtifactKindPage,
					Revisions: []threadpanel.ArtifactRevision{
						{ID: "1", Path: "/workspace/atlas/deliverables/review-markers.html", UpdatedAt: now.Add(-8 * time.Minute)},
					},
				},
				{
					ID:          "specification",
					Title:       "Review specification",
					Kind:        threadpanel.ArtifactKindDoc,
					SourceAgent: "Review revision ownership of read markers",
					Revisions: []threadpanel.ArtifactRevision{
						{ID: "1", Path: "/workspace/atlas/deliverables/review-spec-v1.md", UpdatedAt: now.Add(-52 * time.Minute)},
						{ID: "2", Path: "/workspace/atlas/deliverables/review-spec-v2.md", UpdatedAt: now.Add(-12 * time.Minute)},
					},
				},
				{
					ID:          "keyboard-report",
					Title:       "Keyboard navigation report",
					Kind:        threadpanel.ArtifactKindDoc,
					SourceAgent: "Check keyboard controls and focus order",
					Revisions: []threadpanel.ArtifactRevision{
						{ID: "1", Path: "/workspace/atlas/deliverables/keyboard-checklist.md", UpdatedAt: now.Add(-18 * time.Minute)},
					},
				},
				{
					ID:          "screenshots",
					Title:       "Review screenshots",
					Kind:        threadpanel.ArtifactKindImage,
					SourceAgent: "Check review marker states",
					Revisions: []threadpanel.ArtifactRevision{
						{ID: "1", Path: "/workspace/atlas/deliverables/review-screenshots.png", UpdatedAt: now.Add(-24 * time.Minute)},
					},
				},
			},
		}
	}

	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	}
	for _, m := range modes {
		t.Run(m.name, func(t *testing.T) {
			data := buildGalleryLikeData()
			state := &threadpanel.ArtifactsState{SelectedID: "specification"}
			opts := threadpanel.ArtifactsOptions{
				Width:             360,
				OnOpenInWorkspace: func(string, string) {},
			}
			tt := newArtifactsTester(t, state, &data, &opts, m.mode, 360, 620, "en")
			tt.Frame()
			tt.MoveTo(ui.Point{X: 356, Y: 615})
			tt.Frame()

			checkOrphanFree := func(view string, wantReadableRows int) {
				t.Helper()
				kbTitle, ok := tt.AccessByRole(ui.RoleButton, "Keyboard navigation report")
				if !ok {
					t.Fatalf("%s: missing Keyboard navigation report row", view)
				}
				if !strings.Contains(kbTitle.Description, "Check keyboard controls and focus order") {
					t.Fatalf("%s: Keyboard navigation report lost accessible Description: %q", view, kbTitle.Description)
				}
				kbTime, ok := tt.Find("18m")
				if !ok {
					t.Fatalf("%s: missing 18m timestamp", view)
				}
				img := tt.Image()
				canvas := theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode}).Tokens().Surface.Canvas
				xStart := int(kbTitle.Bounds.X + kbTitle.Bounds.W + 2)
				xEnd := int(kbTime.X - 2)
				y0 := int(kbTitle.Bounds.Y + 4)
				y1 := int(kbTitle.Bounds.Y + kbTitle.Bounds.H - 4)
				for y := y0; y < y1; y++ {
					for x := xStart; x < xEnd; x++ {
						px := img.RGBAAt(x, y)
						if px.R != canvas.R || px.G != canvas.G || px.B != canvas.B {
							t.Fatalf("%s: orphaned separator ink painted on Keyboard navigation report at (%d,%d): got %+v want canvas %+v (titleEnd=%d timeX=%d)",
								view, x, y, px, canvas, xStart, xEnd)
						}
					}
				}
				dotCount := 0
				for _, txt := range tt.Texts() {
					if txt == "·" {
						dotCount++
					}
				}
				if dotCount != wantReadableRows {
					t.Fatalf("%s: visible separator dot count = %d, want %d; texts=%v", view, dotCount, wantReadableRows, tt.Texts())
				}
			}

			// All filter: unreadable rows hide their separator dot while readable rows keep theirs.
			checkOrphanFree("All", 3)

			// Docs filter: Review specification keeps readable context; Keyboard navigation report hides its orphaned dot.
			if err := tt.Click("Docs"); err != nil {
				t.Fatalf("click Docs: %v", err)
			}
			tt.Frame()
			tt.Frame()
			tt.MoveTo(ui.Point{X: 356, Y: 615})
			tt.Frame()
			checkOrphanFree("Docs", 1)

			// Hovering Keyboard navigation report under Docs still reveals Copy/Open actions cleanly.
			kbRow, ok := tt.AccessByRole(ui.RoleButton, "Keyboard navigation report")
			if !ok {
				t.Fatal("missing Keyboard navigation report under Docs")
			}
			tt.MoveTo(ui.Point{X: kbRow.Bounds.X + 20, Y: kbRow.Bounds.Y + kbRow.Bounds.H/2})
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleButton, "Open in main tab: Keyboard navigation report"); !ok {
				t.Fatal("hovering Keyboard navigation report did not reveal open-in-main-tab action")
			}
		})
	}
}

func TestArtifactsPanelRevisionTimezoneChangeUpdatesProvenanceAndVersionPicker(t *testing.T) {
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	// Same instant in UTC vs UTC+8 crossing midnight (>35d before now so both
	// absolute provenance timestamp and relative date label change day).
	utcRevTime := time.Date(2026, 10, 1, 20, 30, 0, 0, time.UTC)
	cstRevTime := utcRevTime.In(time.FixedZone("UTC+8", 8*3600))
	if !utcRevTime.Equal(cstRevTime) {
		t.Fatal("test setup error: timestamps must represent the same instant")
	}

	makeData := func(revTime time.Time) *threadpanel.ArtifactsData {
		return &threadpanel.ArtifactsData{
			Now: now,
			Items: []threadpanel.Artifact{
				{
					ID:           "doc-tz",
					Title:        "Timezone report",
					Kind:         threadpanel.ArtifactKindDoc,
					SourceAgent:  "Review agent",
					SourceTurnID: "turn-9",
					Revisions: []threadpanel.ArtifactRevision{
						{
							ID:        "1",
							Path:      "docs/tz-v1.md",
							SizeLabel: "4 KB",
							UpdatedAt: revTime.Add(-24 * time.Hour),
							Content:   "# Draft\n",
						},
						{
							ID:        "2",
							Path:      "docs/tz-v2.md",
							SizeLabel: "8 KB",
							UpdatedAt: revTime,
							Content:   "# Final\n",
						},
					},
				},
			},
		}
	}

	openProv := true
	state := &threadpanel.ArtifactsState{
		SelectedID:     "doc-tz",
		ProvenanceOpen: &openProv,
	}
	defer state.Reset()

	dataSig := ui.NewSignal(makeData(utcRevTime))
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := panelTester(t, func() {
		theme.AdoptAppearance(app)
		threadpanel.ArtifactsPanel(state, dataSig, threadpanel.ArtifactsOptions{Width: 760})
	}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	if !tt.HasText("2026-10-01 20:30") {
		t.Fatalf("expected UTC provenance timestamp 2026-10-01 20:30, texts=%v", tt.Texts())
	}

	openVersionPickerTexts := func() []string {
		t.Helper()
		verBtn, ok := tt.AccessNamed("Version")
		if !ok {
			t.Fatalf("missing Version select trigger")
		}
		tt.ClickAt(verBtn.Bounds.Center())
		tt.Frame()
		tt.Frame()
		texts := tt.Texts()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		tt.Frame()
		return texts
	}

	utcPickerTexts := strings.Join(openVersionPickerTexts(), " | ")
	if !strings.Contains(utcPickerTexts, "10/1") {
		t.Fatalf("expected UTC revision picker to show 10/1, got %q", utcPickerTexts)
	}

	// Swap immutable snapshot to same instant in UTC+8.
	dataSig.Set(makeData(cstRevTime))
	tt.Frame()
	tt.Frame()

	if !tt.HasText("2026-10-02 04:30") || tt.HasText("2026-10-01 20:30") {
		t.Fatalf("provenance timestamp did not update for UTC+8 location; texts=%v", tt.Texts())
	}

	cstPickerTexts := strings.Join(openVersionPickerTexts(), " | ")
	if !strings.Contains(cstPickerTexts, "10/2") {
		t.Fatalf("revision picker did not update for UTC+8 location; got %q", cstPickerTexts)
	}
}
