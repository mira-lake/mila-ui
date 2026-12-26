package threadpanel_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestCollaborationPrefsZeroValueMarshalsToEmptyJSONObject(t *testing.T) {
	raw, err := json.Marshal(threadpanel.CollaborationPrefs{})
	if err != nil {
		t.Fatalf("marshal zero CollaborationPrefs: %v", err)
	}
	if string(raw) != "{}" {
		t.Fatalf("zero CollaborationPrefs marshaled to %s, want {}", raw)
	}

	var collab threadpanel.CollaborationPrefs
	if collab.EffectiveFilter() != threadpanel.CollabFilterActive || collab.ShowRuntimeTags {
		t.Fatalf("unexpected zero CollaborationPrefs helpers: %+v", collab)
	}
}

func TestCollaborationPrefsJSONRoundTripAndHumanReadableEnums(t *testing.T) {
	saved := threadpanel.CollaborationPrefs{
		Filter:          threadpanel.CollabFilterAll,
		ShowRuntimeTags: true,
	}
	raw, err := json.Marshal(saved)
	if err != nil {
		t.Fatalf("marshal CollaborationPrefs: %v", err)
	}
	if !strings.Contains(string(raw), `"filter":"all"`) || !strings.Contains(string(raw), `"show_runtime_tags":true`) {
		t.Fatalf("expected human-readable enum in CollaborationPrefs JSON: %s", raw)
	}
	var restored threadpanel.CollaborationPrefs
	if err := json.Unmarshal(raw, &restored); err != nil {
		t.Fatalf("unmarshal CollaborationPrefs: %v", err)
	}
	if restored != saved || restored.Clone() != saved {
		t.Fatalf("CollaborationPrefs round-trip mismatch:\n got: %+v\nwant: %+v", restored, saved)
	}
}

func TestCollaborationPrefsOnPrefsChangeAndCleanZeroJSON(t *testing.T) {
	var state threadpanel.CollaborationState
	var prefs threadpanel.CollaborationPrefs
	var events []threadpanel.CollaborationPrefs
	data := threadpanel.CollaborationData{
		CurrentID: "cur",
		Now:       sampleCollabNow(),
		Members: []threadpanel.CollabMember{
			{ID: "cur", Title: "Current", Relation: session.CollabRelationCurrent, Runtime: session.RuntimeAgent, Tone: session.Running},
			{ID: "done", ParentID: "cur", Title: "Settled", Relation: session.CollabRelationSubagent, Tone: session.Idle, Completed: true},
		},
	}

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.CollaborationPanel(&state, ui.NewSignal(&data), threadpanel.CollaborationOptions{
			Prefs:         &prefs,
			OnPrefsChange: func(next threadpanel.CollaborationPrefs) { events = append(events, next) },
		})
	}, 400, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	// Rendering with default prefs must keep zero-value JSON clean as "{}".
	raw, err := json.Marshal(prefs)
	if err != nil {
		t.Fatalf("marshal CollaborationPrefs after render: %v", err)
	}
	if string(raw) != "{}" {
		t.Fatalf("default CollaborationPrefs after render marshaled to %s, want {}", raw)
	}
	if len(events) != 0 {
		t.Fatalf("initial render must not fire OnPrefsChange, got %d", len(events))
	}

	// Switch Active -> All -> Active.
	allRadio, ok := tt.AccessByRole(ui.RoleRadio, "All 2")
	if !ok {
		t.Fatal("missing All 2 segment")
	}
	tt.ClickAt(ui.Point{X: allRadio.Bounds.X + allRadio.Bounds.W/2, Y: allRadio.Bounds.Y + allRadio.Bounds.H/2})
	tt.Frame()
	if len(events) != 1 || events[0].Filter != threadpanel.CollabFilterAll {
		t.Fatalf("expected Filter=all event, got %+v", events)
	}
	activeRadio, ok := tt.AccessByRole(ui.RoleRadio, "Active 1")
	if !ok {
		t.Fatal("missing Active 1 segment")
	}
	tt.ClickAt(ui.Point{X: activeRadio.Bounds.X + activeRadio.Bounds.W/2, Y: activeRadio.Bounds.Y + activeRadio.Bounds.H/2})
	tt.Frame()
	if len(events) != 2 || events[1].Filter != threadpanel.CollabFilterActive {
		t.Fatalf("expected Filter=active event, got %+v", events)
	}

	// Toggle ShowRuntimeTags ON then OFF.
	tagBtn, ok := tt.AccessByRole(ui.RoleButton, "Show runtime tags")
	if !ok {
		t.Fatal("missing Show runtime tags button")
	}
	tt.ClickAt(ui.Point{X: tagBtn.Bounds.X + tagBtn.Bounds.W/2, Y: tagBtn.Bounds.Y + tagBtn.Bounds.H/2})
	tt.Frame()
	if len(events) != 3 || !events[2].ShowRuntimeTags {
		t.Fatalf("expected ShowRuntimeTags=true event, got %+v", events)
	}
	tt.ClickAt(ui.Point{X: tagBtn.Bounds.X + tagBtn.Bounds.W/2, Y: tagBtn.Bounds.Y + tagBtn.Bounds.H/2})
	tt.Frame()
	if len(events) != 4 || events[3].ShowRuntimeTags {
		t.Fatalf("expected ShowRuntimeTags=false event, got %+v", events)
	}
}
