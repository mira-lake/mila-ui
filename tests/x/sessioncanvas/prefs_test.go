package sessioncanvas_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
)

func TestCompanionPrefsZeroValueMarshalsToEmptyJSONObject(t *testing.T) {
	raw, err := json.Marshal(sessioncanvas.CompanionPrefs{})
	if err != nil {
		t.Fatalf("marshal zero CompanionPrefs: %v", err)
	}
	if string(raw) != "{}" {
		t.Fatalf("zero CompanionPrefs marshaled to %s, want {}", raw)
	}

	var comp sessioncanvas.CompanionPrefs
	if !comp.IsUserOpen() || !comp.IsVisible("any") {
		t.Fatal("zero CompanionPrefs must default open and visible")
	}
	var nilComp *sessioncanvas.CompanionPrefs
	if !nilComp.IsUserOpen() || !nilComp.IsVisible("any") {
		t.Fatal("nil CompanionPrefs must default open and visible")
	}
}

func TestCompanionPrefsJSONRoundTrip(t *testing.T) {
	cards := []sessioncanvas.CompanionCard{
		{ID: "env", Title: "Environment"},
		{ID: "collab", Title: "Collaboration"},
		{ID: "plan", Title: "Plan", DefaultHidden: true},
	}
	var saved sessioncanvas.CompanionPrefs
	saved.Normalize(cards)
	saved.SetUserOpen(false)
	saved.GlobalDisabled = true
	saved.Order = []string{"plan", "collab", "env"}
	saved.SetVisible("plan", true)
	saved.SetVisible("env", false)

	cloned := saved.Clone()
	cloned.Order[0] = "mutated"
	cloned.Hidden["env"] = false
	if saved.Order[0] != "plan" || saved.IsVisible("env") {
		t.Fatal("CompanionPrefs.Clone must deep-clone Order and Hidden")
	}

	raw, err := json.Marshal(saved)
	if err != nil {
		t.Fatalf("marshal CompanionPrefs: %v", err)
	}
	var restored sessioncanvas.CompanionPrefs
	if err := json.Unmarshal(raw, &restored); err != nil {
		t.Fatalf("unmarshal CompanionPrefs: %v", err)
	}
	// Include a brand-new DefaultHidden card after restore to verify discovery without an unexported seen map.
	cardsWithNew := append(slices.Clone(cards), sessioncanvas.CompanionCard{
		ID:            "metrics",
		Title:         "Metrics",
		DefaultHidden: true,
	})
	restored.Normalize(cardsWithNew)

	if restored.IsUserOpen() || !restored.UserClosed {
		t.Fatal("restored CompanionPrefs lost UserClosed=true")
	}
	if !restored.GlobalDisabled {
		t.Fatal("restored CompanionPrefs lost GlobalDisabled=true")
	}
	if !slices.Equal(restored.Order, []string{"plan", "collab", "env", "metrics"}) {
		t.Fatalf("restored order = %v, want [plan collab env metrics]", restored.Order)
	}
	if !restored.IsVisible("plan") || restored.IsVisible("env") || !restored.IsVisible("collab") || restored.IsVisible("metrics") {
		t.Fatalf("restored visibility mismatch: plan=%v env=%v collab=%v metrics=%v",
			restored.IsVisible("plan"), restored.IsVisible("env"), restored.IsVisible("collab"), restored.IsVisible("metrics"))
	}
}

func TestCompanionPrefsOnPrefsChangeDeliversClonedSnapshots(t *testing.T) {
	var state sessioncanvas.CompanionState
	var prefs sessioncanvas.CompanionPrefs
	envOpen, collabOpen := ui.NewSignal(false), ui.NewSignal(false)
	var history []sessioncanvas.CompanionPrefs

	tt := panelTester(t, func() {
		cards := sampleCompanionCards(envOpen, collabOpen, nil, nil)
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Box().Key("host").Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			sessioncanvas.CompanionPane(&state, sessioncanvas.CompanionOptions{
				Prefs: &prefs,
				Cards: cards,
				OnPrefsChange: func(next sessioncanvas.CompanionPrefs) {
					history = append(history, next)
					// Mutate the callback copy to verify isolation from live prefs.
					if len(next.Order) > 0 {
						next.Order[0] = "tampered"
					}
					if next.Hidden != nil {
						next.Hidden["tampered"] = true
					}
				},
			}).Key("comp")
		})
	}, 960, 680, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	if len(history) != 0 {
		t.Fatalf("initial render must not fire OnPrefsChange, got %d", len(history))
	}

	// Collapse via anchor button.
	if err := tt.Click("Collapse companion panel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(history) != 1 || !history[0].UserClosed {
		t.Fatalf("expected 1 OnPrefsChange with UserClosed=true, got %+v", history)
	}
	if len(prefs.Order) == 0 || prefs.Order[0] == "tampered" {
		t.Fatalf("mutating callback snapshot corrupted live CompanionPrefs.Order: %v", prefs.Order)
	}

	// Expand via anchor button.
	if err := tt.Click("Expand companion panel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(history) != 2 || history[1].UserClosed {
		t.Fatalf("expected 2nd OnPrefsChange with UserClosed=false, got %+v", history)
	}

	// Open config popover, hide Environment, and enable GlobalDisabled.
	if err := tt.RightClick("Collapse companion panel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	envSw, ok := tt.AccessByRole(ui.RoleSwitch, "Environment")
	if !ok {
		t.Fatal("missing Environment switch")
	}
	tt.ClickAt(ui.Point{X: envSw.Bounds.X + envSw.Bounds.W/2, Y: envSw.Bounds.Y + envSw.Bounds.H/2})
	tt.Frame()
	if len(history) != 3 || !history[2].Hidden["env"] {
		t.Fatalf("expected 3rd OnPrefsChange hiding env, got %+v", history)
	}
	if prefs.Hidden["tampered"] {
		t.Fatal("mutating callback snapshot corrupted live CompanionPrefs.Hidden")
	}

	globalSw, ok := tt.AccessByRole(ui.RoleSwitch, "Disable docked panel globally")
	if !ok {
		t.Fatal("missing global disable switch")
	}
	tt.ClickAt(ui.Point{X: globalSw.Bounds.X + globalSw.Bounds.W/2, Y: globalSw.Bounds.Y + globalSw.Bounds.H/2})
	tt.Frame()
	if len(history) != 4 || !history[3].GlobalDisabled {
		t.Fatalf("expected 4th OnPrefsChange with GlobalDisabled=true, got %+v", history)
	}
}

func TestCompanionPrefsLargeCardSetZeroAllocFastPath(t *testing.T) {
	const count = 24
	cards := make([]sessioncanvas.CompanionCard, count)
	for i := range count {
		cards[i] = sessioncanvas.CompanionCard{
			ID:            fmt.Sprintf("card-%02d", i),
			Title:         fmt.Sprintf("Card %d", i),
			DefaultHidden: i%6 == 0,
		}
	}

	var prefs sessioncanvas.CompanionPrefs
	prefs.Normalize(cards)
	if len(prefs.Order) != count {
		t.Fatalf("normalized order len = %d, want %d", len(prefs.Order), count)
	}
	for i := range count {
		if prefs.Order[i] != cards[i].ID {
			t.Fatalf("Order[%d] = %q, want %q", i, prefs.Order[i], cards[i].ID)
		}
		wantVisible := i%6 != 0
		if prefs.IsVisible(cards[i].ID) != wantVisible {
			t.Fatalf("initial visibility(%s) = %v, want %v", cards[i].ID, prefs.IsVisible(cards[i].ID), wantVisible)
		}
	}

	// Explicit Hidden[id] == false must stay preserved on subsequent Normalize calls.
	prefs.SetVisible("card-00", true)
	prefs.Normalize(cards)
	if !prefs.IsVisible("card-00") {
		t.Fatal("Normalize overwrote explicit Hidden[card-00]=false")
	}

	// Steady-state declaration-order Normalize and OrderedCards allocate 0 bytes even for >16 cards.
	if allocs := testing.AllocsPerRun(100, func() {
		prefs.Normalize(cards)
	}); allocs != 0 {
		t.Fatalf("steady-state Normalize(%d cards) allocs = %v, want 0", count, allocs)
	}

	var ordered []sessioncanvas.CompanionCard
	if allocs := testing.AllocsPerRun(100, func() {
		ordered = prefs.OrderedCards(cards)
	}); allocs != 0 {
		t.Fatalf("steady-state OrderedCards(%d cards) allocs = %v, want 0", count, allocs)
	}
	if len(ordered) != count || ordered[0].ID != "card-00" || ordered[count-1].ID != "card-23" {
		t.Fatalf("unexpected ordered cards: len=%d first=%q last=%q", len(ordered), ordered[0].ID, ordered[len(ordered)-1].ID)
	}

	var emptyPrefs sessioncanvas.CompanionPrefs
	if allocs := testing.AllocsPerRun(100, func() {
		ordered = emptyPrefs.OrderedCards(cards)
	}); allocs != 0 {
		t.Fatalf("empty-order OrderedCards(%d cards) allocs = %v, want 0", count, allocs)
	}

	// Duplicate and empty IDs must still bypass the fast path and clean up properly.
	dirtyCards := append(slices.Clone(cards), sessioncanvas.CompanionCard{ID: ""}, sessioncanvas.CompanionCard{ID: "card-03"})
	dirtyPrefs := sessioncanvas.CompanionPrefs{Order: append(slices.Clone(prefs.Order), "", "card-03")}
	dirtyPrefs.Normalize(dirtyCards)
	if len(dirtyPrefs.Order) != count {
		t.Fatalf("duplicate/empty Normalize did not compact: len=%d", len(dirtyPrefs.Order))
	}
	dedup := dirtyPrefs.OrderedCards(dirtyCards)
	if len(dedup) != count {
		t.Fatalf("duplicate/empty OrderedCards did not deduplicate: len=%d", len(dedup))
	}
}
