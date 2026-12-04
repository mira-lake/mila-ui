package gallery

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/skeleton"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestBrowserIdleDoesNotRebuild(t *testing.T) {
	routes := []string{"#components/" + holdMenuID, "#components", "#components?q=保持", "#components/textarea-fixed", "#components/status-indicator", "#components/task-checklist", "#components/table-sortable", "#components/table-columns", "#components/module/table", "#components/tree-table-basic", "#components/tree-table-selection", "#components/tree-table-lazy"}
	for _, id := range editableTextIDs {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range append(append(append([]string{}, checkboxIDs...), switchIDs...), selectIDs...) {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range append(append([]string{}, sliderIDs...), menuIDs...) {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range append(append(append([]string{}, linkIDs...), breadcrumbIDs...), tabsIDs...) {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range append(append([]string{}, stepperIDs...), sidebarFormIDs[:]...) {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range append(slices.Clone(resizableIDs), "shell-layout") {
		routes = append(routes, "#components/"+id)
	}
	routes = append(routes, "#components/module/resizable", "#components/module/workbench-layout")
	for _, id := range skeletonIDs {
		routes = append(routes, "#components/"+id)
	}
	routes = append(routes, "#components/module/skeleton")
	for _, id := range pieChartIDs {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range barChartIDs {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range areaChartIDs {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range sparklineIDs {
		routes = append(routes, "#components/"+id)
	}
	routes = append(routes, "#components/module/sparkline")
	for _, id := range holdButtonIDs {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range tagIDs {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range segmentedIDs {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range calendarIDs {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range gaugeIDs {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range notificationIDs {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range heatmapIDs {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range fileTreeIDs {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range markdownReaderIDs {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range diffViewerIDs {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range annotationIDs {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range codeEditorIDs {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range codeBlockIDs {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range append(slices.Clone(badgeIDs), radioCardIDs...) {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range reorderListIDs {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range toolbarIDs {
		routes = append(routes, "#components/"+id)
	}
	for _, id := range []string{"condition-filter", "condition-filter-sidebar", "condition-filter-cascading"} {
		routes = append(routes, "#components/"+id)
	}
	for _, slug := range []string{"button", "tag", "badge", "select", "sidebar", "notification", "radio-cards", "appearance-settings", "segmented", "calendar", "date-picker", "date-range-picker", "file-tree", "code-display", "code-editor", "diff-viewer", "markdown-reader", "gauge", "activity-heatmap", "reorderable-list", "toolbar"} {
		routes = append(routes, "#components/module/"+slug)
	}
	tt, mount := newGalleryRouteTester(1280, 900)
	for _, route := range routes {
		t.Run(route, func(t *testing.T) {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation(route)
			if route == "#components/task-checklist" || slices.Contains(stepperIDs, strings.TrimPrefix(route, "#components/")) {
				// This fixture checks a quiescent presentation. Reduced-motion
				// task arcs still orbit; active/hidden paint is checked separately.
				for i := range s.Steppers.Forms {
					for j := range s.Steppers.Forms[i].Model.Items {
						if s.Steppers.Forms[i].Model.Items[j].State == status.StatusRunning {
							s.Steppers.Forms[i].Model.Items[j].State = status.StatusPending
						}
					}
				}
				for _, d := range []*taskChecklistDemo{&s.TaskChecklist.Standard, &s.TaskChecklist.Narrow} {
					for i, phase := range d.States {
						if phase == status.StatusRunning {
							d.States[i] = status.StatusPending
						}
					}
				}
			}
			if strings.HasPrefix(route, "#components/skeleton-") || route == "#components/module/skeleton" {
				// This fixture checks quiescent presentations. Active skeletons
				// legitimately request paint frames; their separate regression
				// checks that they never rebuild and stop when hidden.
				for i := range s.Skeletons.Forms {
					s.Skeletons.Forms[i].Style.Animation = skeleton.Static
					s.Skeletons.Modules[i].Style.Animation = skeleton.Static
				}
			}
			if route == "#components/project-session-navigation" {
				project := projectNavigationExample(&s.projectNavigation.detail)
				for id, observation := range project.Observations {
					observation.ReduceMotion = true
					project.Observations[id] = observation
				}
			}

			builds := 0
			defer mount(t.Name(), func(c *ui.Context) { builds++; s.View(c) })()
			defer s.Close()
			tt.Advance(time.Second)
			if route == "#components/text-annotation-embedded" {
				// The embedded demo pre-selects a passage so its comment editor
				// starts auto-focused; blur the native blinking caret before
				// checking that the mounted editor stays quiescent.
				tt.ClickAt(2, 2)
				tt.Advance(time.Second)
			}
			before := builds
			tt.Advance(2 * time.Second)
			if builds != before || tt.FramePending() {
				t.Fatalf("idle browser keeps rebuilding: %d -> %d, pending=%v", before, builds, tt.FramePending())
			}
			// The visited detail remains under a hidden native parent. Its
			// spinner/timers must not turn returning to the catalog into a loop.
			s.browserNavigate(-1, "~")
			tt.Frame()
			tt.Advance(time.Second)
			before = builds
			tt.Advance(2 * time.Second)
			if builds != before || tt.FramePending() {
				t.Fatal("hidden detail keeps rebuilding the catalog")
			}
		})
	}
}

func TestBrowserTaskArcPaintsWithoutRebuildAndStopsWhenHidden(t *testing.T) {
	for _, id := range []string{"stepper-basic", "stepper-dots", "task-plan-updates", "task-checklist"} {
		t.Run(id, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + id)
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) { builds++; s.View(c) }, 1280, 900)
			tt.Advance(time.Second)
			before := builds
			pixels := slices.Clone(tt.Image().Pix)
			tt.Advance(300 * time.Millisecond)
			if builds != before || slices.Equal(pixels, tt.Image().Pix) {
				t.Fatal("visible task arc stopped painting or rebuilt its view")
			}
			s.browserNavigate(-1, "~")
			tt.Frame()
			tt.Advance(time.Second)
			before = builds
			tt.Advance(time.Second)
			if builds != before || tt.FramePending() {
				t.Fatal("hidden task arc kept drawing or rebuilding the catalog")
			}
		})
	}
}

func TestCatalogVisibleLoadingPaintsWithoutRebuildAndStopsOffscreen(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components?q=加载")
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) { builds++; s.View(c) }, 800, 420)
	label := galleryText("zh-Hans", "loadingSpec01")
	mustClick(t, tt, label)
	loading, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok || !loading.Busy || loading.Bounds.Y < 0 || loading.Bounds.Y > 420 {
		t.Fatal("loading preview must actually be active and visible")
	}
	// Let press feedback settle, then probe paint before the 1.2 s result.
	tt.Advance(800 * time.Millisecond)
	before := builds
	tt.Advance(200 * time.Millisecond)
	if builds != before || !tt.FramePending() {
		t.Fatal("visible loading must paint without rebuilding")
	}
	s.Browser.CatalogScroll.Y = s.Browser.CatalogScroll.MaxY
	tt.Frame()
	tt.Advance(time.Second)
	before = builds
	tt.Advance(2 * time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("offscreen loading must stop drawing")
	}
}

func TestLocalHistoryBranchReleasesDiscardedRoutes(t *testing.T) {
	s := New()
	defer s.Close()
	for _, page := range []int{111, 112, 113, 114} {
		s.browserNavigate(page, "~")
	}
	storage := s.Browser.History
	s.BrowserBack()
	s.BrowserBack()
	s.browserNavigate(115, "~")
	for _, discarded := range storage[len(s.Browser.History):] {
		if discarded != "" {
			t.Fatal("discarded forward route retained by the history backing array")
		}
	}
	s.BrowserForward()
	if s.Page != 115 {
		t.Fatal("forward entered a discarded branch")
	}
	s.BrowserBack()
	if s.Page != 112 {
		t.Fatal("new branch lost its original back destination")
	}
}

func TestPlatformHistoryDoesNotRetainDuplicateJournal(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.browserRemember(false)
	var published string
	delta := 0
	s.ConfigureBrowserNavigation(func(location string, replace bool) { published = location }, func(d int) { delta = d })
	for i := range 1000 {
		s.Query = fmt.Sprint("query-", i)
		s.browserNavigate(111+i%2, "~")
	}
	tt := ui.NewTester(s.View, 1280, 900)
	tt.Frame()
	if len(s.Browser.History) != 0 || published != s.BrowserLocation() {
		t.Fatal("platform navigation retained a duplicate history or lost its current route")
	}
	s.BrowserBack()
	if delta != -1 {
		t.Fatal("back did not use platform history")
	}
	s.BrowserForward()
	if delta != 1 {
		t.Fatal("forward did not use platform history")
	}
}

func TestCatalogViewportWindowingAndOffscreenUndoRetention(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components")
	tt := ui.NewTesterWith(s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	// Opening #components at top of scroll must not materialize offscreen heavy previews.
	if s.FileTrees.Previews[7] != nil || s.DiffViewers.Previews[0] != nil || s.CodeEditors.Previews[0] != nil || s.MarkdownReaders.Previews[0] != nil {
		t.Fatal("initial catalog viewport eagerly initialized offscreen heavy component fixtures")
	}
	if len(s.Browser.Images) > 12 {
		t.Fatalf("initial catalog viewport eagerly decoded %d static thumbnails", len(s.Browser.Images))
	}

	// Scroll down in unfiltered #components until input-text card is mounted in viewport.
	var inputScrollY float32 = -1
	for y := float32(0); y <= s.Browser.CatalogScroll.MaxY; y += 360 {
		s.Browser.CatalogScroll.Y = y
		tt.Frame()
		if info, ok := tt.AccessByRole(ui.RoleTextField, "项目名称"); ok && info.Bounds.Y >= 80 && info.Bounds.Y+info.Bounds.H <= 860 {
			inputScrollY = y
			break
		}
	}
	if inputScrollY < 0 {
		t.Fatal("scrolling unfiltered catalog never revealed input-text preview")
	}
	mustClick(t, tt, "项目名称")
	tt.Type("windowed undo draft")
	card := inputExampleState(&s.InputFamily.Previews, "input-text")
	if card.Value != "windowed undo draft" {
		t.Fatalf("unexpected draft value: %q", card.Value)
	}

	// Scroll to bottom (card is now >30,000px offscreen) and visit a detail page (catalog hidden).
	s.Browser.CatalogScroll.Y = s.Browser.CatalogScroll.MaxY
	tt.Frame()
	if s.Browser.CatalogScroll.Y < 20000 {
		t.Fatalf("catalog bottom scroll unexpectedly small: %v", s.Browser.CatalogScroll.Y)
	}
	s.RestoreBrowserLocation("#components/button")
	tt.Frame()

	// Return to unfiltered #components, restore scroll to the input card, and verify native Ctrl+Z undo survived.
	s.RestoreBrowserLocation("#components")
	s.Browser.CatalogScroll.Y = inputScrollY
	tt.Frame()
	mustClick(t, tt, "项目名称")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if card.Value != "" {
		t.Fatalf("offscreen/hidden catalog transition lost native editor undo: got %q", card.Value)
	}
}

func TestBrowserFrameBudgetAndPreviewMountBounds(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components")
	tt := ui.NewTesterWith(s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Advance(time.Second)
	tt.Frame()

	// Gate 1: Visible catalog must window card construction around the viewport (never mount all 307+ cards).
	if got := s.Browser.LastFrameVisiblePreviews; got == 0 || got > 36 {
		t.Fatalf("visible catalog mounted %d previews in one frame; want 1..36 (viewport windowing regression)", got)
	}
	if got := s.Browser.LastFrameHiddenPreviews; got != 0 {
		t.Fatalf("initial catalog mounted %d hidden offscreen previews; want 0", got)
	}
	catalogAllocs := testing.AllocsPerRun(10, func() { tt.Frame() })
	if catalogAllocs > 800 {
		t.Fatalf("warm #components frame allocated %.0f objects/frame; budget <= 800 (pre-windowing regression was ~15,177)", catalogAllocs)
	}

	// Gate 2: Sweeping the entire catalog without focusing/editing cards must not accumulate hidden trees.
	for y := float32(0); y <= s.Browser.CatalogScroll.MaxY; y += 600 {
		s.Browser.CatalogScroll.Y = y
		tt.Frame()
		if got := s.Browser.LastFrameVisiblePreviews; got > 36 {
			t.Fatalf("catalog scroll Y=%v mounted %d visible previews; want <= 36", y, got)
		}
		if got := s.Browser.LastFrameHiddenPreviews; got != 0 {
			t.Fatalf("untouched catalog sweep at Y=%v accumulated %d hidden previews; want 0", y, got)
		}
	}

	// Gate 3: Detail and module pages after a full catalog sweep must not rebuild untouched catalog cards.
	s.RestoreBrowserLocation("#components/button")
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if got := s.Browser.LastFrameHiddenPreviews; got != 0 {
		t.Fatalf("detail page after full catalog sweep rebuilt %d hidden catalog previews; want 0 (pre-fix was 146)", got)
	}
	detailAllocs := testing.AllocsPerRun(10, func() { tt.Frame() })
	if detailAllocs > 650 {
		t.Fatalf("warm detail-after-catalog frame allocated %.0f objects/frame; budget <= 650 (pre-fix was ~9,331)", detailAllocs)
	}

	// Gate 4: Filtered search warm frames must reuse cached (query, category) subsections without re-scanning Catalog.
	s.RestoreBrowserLocation("#components?q=保持")
	s.Browser.CatalogScroll.Y = 0
	tt.Frame()
	tt.Advance(time.Second)
	searchAllocs := testing.AllocsPerRun(10, func() { tt.Frame() })
	if searchAllocs > 900 {
		t.Fatalf("warm search frame allocated %.0f objects/frame; budget <= 900", searchAllocs)
	}
}
