package filepanel_test

import (
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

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
	var state filepanel.State
	prefs := filepanel.Prefs{TreeClosed: true}
	baseSize := ui.NewSignal(float32(14))
	data := filepanel.Data{
		RootPath:  "/workspace",
		OpenFiles: openFiles,
		Document: &filepanel.Document{
			Path:     openFiles[0],
			Revision: "r1",
			Content:  "package mod\n",
		},
	}
	opts := filepanel.Options{
		Prefs:        &prefs,
		Width:        440,
		OnSelectFile: func(string) {},
		OnCloseFile:  func(string) {},
	}

	dataSig := ui.NewSignal(&data)
	tt := panelTester(t, func() {
		theme.AdoptOptions(ui.NewMemo(func() theme.AppearanceOptions {
			return theme.AppearanceOptions{Mode: theme.AppearanceDark, Typography: theme.TypographyOptions{BaseSize: baseSize.Get()}}
		}))
		filepanel.Panel(&state, dataSig, opts)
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
	state.Refresh()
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
	state.Reset()
	baseSize.Set(18)
	tt.Frame()
	tt.Frame()
	afterCloseTabs := visibleFileTabAccess(tt)

	var freshState filepanel.State
	freshTT := panelTester(t, func() {
		theme.AdoptOptions(ui.NewMemo(func() theme.AppearanceOptions {
			return theme.AppearanceOptions{Mode: theme.AppearanceDark, Typography: theme.TypographyOptions{BaseSize: baseSize.Get()}}
		}))
		filepanel.Panel(&freshState, ui.NewSignal(&data), opts)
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
