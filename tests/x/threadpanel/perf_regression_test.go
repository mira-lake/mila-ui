package threadpanel_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestArtifactsKindFilterPreservesUnchangedPreview(t *testing.T) {
	var state threadpanel.ArtifactsState
	state.SelectedID = "doc-1"
	data := ui.NewSignal(func() *threadpanel.ArtifactsData {
		d := sampleArtifactsData()
		return &d
	}())

	tt := panelTester(t, func() {
		threadpanel.ArtifactsPanel(&state, data, threadpanel.ArtifactsOptions{
			Width:             760,
			OnOpenInWorkspace: func(string, string) {},
			OnJumpToTurn:      func(string, string) {},
		})
	}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Verify preview header keeps its mounted button (focus survives KindFilter changes).
	const openLabel = "Open in main tab"
	if err := tt.Focus(openLabel); err != nil {
		t.Fatalf("focus preview header button: %v", err)
	}
	tt.Frame()
	if !tt.Focused(openLabel) {
		t.Fatalf("expected %q to be focused", openLabel)
	}
	state.KindFilter = threadpanel.ArtifactKindDoc
	state.Refresh()
	tt.Frame()
	if !tt.Focused(openLabel) {
		t.Fatal("changing KindFilter remounted preview header and lost focus")
	}

	// Verify preview body keeps its mounted button (focus survives KindFilter changes).
	const provLabel = "Show in conversation"
	if err := tt.Focus(provLabel); err != nil {
		t.Fatalf("focus preview body button: %v", err)
	}
	tt.Frame()
	if !tt.Focused(provLabel) {
		t.Fatalf("expected %q to be focused", provLabel)
	}
	state.KindFilter = ""
	state.Refresh()
	tt.Frame()
	if !tt.Focused(provLabel) {
		t.Fatal("changing KindFilter remounted preview body and lost focus")
	}

	// Clicking filter pills interactively keeps the selected preview active and usable.
	if err := tt.Click("Docs"); err != nil {
		t.Fatalf("click Docs filter pill: %v", err)
	}
	tt.Frame()
	if err := tt.Click("All"); err != nil {
		t.Fatalf("click All filter pill: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, openLabel); !ok {
		t.Fatalf("missing preview header button %q after filter clicks", openLabel)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, provLabel); !ok {
		t.Fatalf("missing preview body button %q after filter clicks", provLabel)
	}
}

func TestCompanionTogglingCardPreservesSiblingCardMount(t *testing.T) {
	var state threadpanel.CompanionState
	var prefs threadpanel.CompanionPrefs
	var bMounts, bCleanups int

	tt := panelTester(t, func() {
		threadpanel.CompanionPane(&state, threadpanel.CompanionOptions{
			Prefs: &prefs,
			Cards: []threadpanel.CompanionCard{
				{
					ID:    "card-a",
					Title: "Card A",
					Render: func() {
						ui.Text("Card A body")
					},
				},
				{
					ID:    "card-b",
					Title: "Card B",
					Render: func() {
						bMounts++
						ui.OnCleanup(func() { bCleanups++ })
						button.Button("Card B action", button.Options{
							Style: button.Style{Variant: button.Neutral, Size: button.Small},
						})
					},
				},
			},
		})
	}, 960, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	if bMounts != 1 || bCleanups != 0 {
		t.Fatalf("initial mount counts for card-b: mounts=%d cleanups=%d, want 1/0", bMounts, bCleanups)
	}
	if err := tt.Focus("Card B action"); err != nil {
		t.Fatalf("focus Card B action: %v", err)
	}
	tt.Frame()
	if !tt.Focused("Card B action") {
		t.Fatal("expected Card B action to hold focus")
	}

	// Refreshing state must not remount surviving cards.
	state.Refresh()
	tt.Frame()
	if bMounts != 1 || bCleanups != 0 || !tt.Focused("Card B action") {
		t.Fatalf("after Refresh: mounts=%d cleanups=%d focused=%v", bMounts, bCleanups, tt.Focused("Card B action"))
	}

	// Hiding card-a must keep card-b mounted and focused.
	prefs.SetVisible("card-a", false)
	state.Refresh()
	tt.Frame()
	if tt.HasText("Card A body") {
		t.Fatal("expected card-a to be hidden")
	}
	if bMounts != 1 || bCleanups != 0 || !tt.Focused("Card B action") {
		t.Fatalf("after hiding card-a: mounts=%d cleanups=%d focused=%v", bMounts, bCleanups, tt.Focused("Card B action"))
	}

	// Showing card-a again must still keep card-b mounted and focused.
	prefs.SetVisible("card-a", true)
	state.Refresh()
	tt.Frame()
	if !tt.HasText("Card A body") {
		t.Fatal("expected card-a to reappear")
	}
	if bMounts != 1 || bCleanups != 0 || !tt.Focused("Card B action") {
		t.Fatalf("after showing card-a: mounts=%d cleanups=%d focused=%v", bMounts, bCleanups, tt.Focused("Card B action"))
	}
}

func TestGitPanelZeroWidthActivatesWideSplitInWideViewport(t *testing.T) {
	var state threadpanel.GitState
	d := sampleGitData()
	state.SelectedSHA = d.Commits[0].SHA
	data := ui.NewSignal(&d)

	tt := newGitPanelTester(t, theme.AppearanceLight, "en", 860, 520, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			threadpanel.GitPanel(&state, data, threadpanel.GitOptions{})
		})
	})
	tt.Frame()
	tt.Frame()

	// In wide split mode both the master list (branch/commits) and the selected
	// commit's detail pane (files) must render side by side with DetailOpen=false.
	if state.DetailOpen {
		t.Fatal("expected wide split layout without narrow DetailOpen drill-down")
	}
	masterRect, ok := tt.Find("feature/inspector/git-panel")
	if !ok {
		t.Fatal("missing master pane branch label in wide viewport")
	}
	detailRect, ok := tt.Find("ui/threadpanel/git.go")
	if !ok {
		t.Fatal("missing commit detail file list in wide viewport with Width: 0")
	}
	if detailRect.X <= masterRect.X {
		t.Fatalf("expected detail pane to the right of master pane: master.X=%.1f detail.X=%.1f", masterRect.X, detailRect.X)
	}

	// Resizing down below WideSplitThreshold switches to narrow single-column mode.
	tt.Resize(420, 520)
	tt.Frame()
	tt.Frame()
	if tt.HasText("ui/threadpanel/git.go") {
		t.Fatal("expected narrow single-column mode to hide commit detail when DetailOpen=false")
	}

	// Resizing back above WideSplitThreshold reactivates wide split mode.
	tt.Resize(860, 520)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("ui/threadpanel/git.go") {
		t.Fatal("expected wide split mode to reactivate after widening viewport")
	}
}
