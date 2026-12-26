package sessioncanvas_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
)

func TestCompanionTogglingCardPreservesSiblingCardMount(t *testing.T) {
	var state sessioncanvas.CompanionState
	var prefs sessioncanvas.CompanionPrefs
	var bMounts, bCleanups int

	tt := panelTester(t, func() {
		sessioncanvas.CompanionPane(&state, sessioncanvas.CompanionOptions{
			Prefs: &prefs,
			Cards: []sessioncanvas.CompanionCard{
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
