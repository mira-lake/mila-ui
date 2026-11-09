package mila

import (
	"github.com/egoist/mygo/ui"
	"reflect"
	"slices"
	"testing"
)

func TestStatisticsPreferencesCatalogAndNativeActions(t *testing.T) {
	for _, location := range []string{"working", "round", "session"} {
		t.Run(location, func(t *testing.T) {
			s := NewStatisticsPreferences("shared", location, 7, nil)
			want := 13
			if location == "session" {
				want = 10
			}
			if len(s.items) != want || !slices.Equal(s.IDs(), statisticsDefaults(location)) {
				t.Fatal("catalog/default mismatch", s.Snapshot())
			}
			var events []StatisticsPreferenceChange
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(Theme(false))
				StatisticsPreferences(c, s, StatisticsPreferencesOptions{OnChange: func(change StatisticsPreferenceChange) { events = append(events, change) }})
			}, 600, 1200)
			// Every logical field is toggled twice by native pointer events.
			for _, m := range StatisticsCatalog(location) {
				before := s.Snapshot()
				if err := tt.Click(m.Label); err != nil {
					t.Fatal(err)
				}
				if err := tt.Click(m.Label); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(before.Items, s.Snapshot().Items) {
					t.Fatal("toggle lost order", m.ID)
				}
			}
			if len(events) != want*2 {
				t.Fatalf("events %d want %d", len(events), want*2)
			}
			// Every supported field can move in both directions without acting on an
			// index that changed after the previous frame.
			for i, item := range s.Snapshot().Items {
				label := ""
				for _, m := range StatisticsCatalog(location) {
					if m.ID == item.ID {
						label = m.Label
					}
				}
				a, b := "上移", "下移"
				if i == 0 {
					a, b = b, a
				}
				if err := tt.Click(label + " · " + a); err != nil {
					t.Fatal(err)
				}
				if err := tt.Click(label + " · " + b); err != nil {
					t.Fatal(err)
				}
			}
			last := s.items[len(s.items)-1].ID
			for _, m := range StatisticsCatalog(location) {
				if m.ID == last {
					tt.Click(m.Label + " · 下移")
				}
			}
			first := s.items[0].ID
			label := ""
			for _, m := range StatisticsCatalog(location) {
				if m.ID == first {
					label = m.Label
				}
			}
			before := s.Snapshot()
			// Disabled boundary must not dispatch, including direct pointer activation.
			tt.Click(label + " · 上移")
			if s.version != before.Version {
				t.Fatal("boundary dispatched")
			}
			if err := tt.Click(label + " · 下移"); err != nil {
				t.Fatal(err)
			}
			if !tt.Focused(label + " · 下移") {
				t.Fatal("move lost named control focus")
			}
			tt.Key(0, ui.KeyEnter)
			if s.items[2].ID != first {
				t.Fatal("keyboard move retargeted another field")
			}
			tt.Frame()
			tt.Frame()
			if len(events) != want*4+2 {
				t.Fatal("render dispatched or action lost", len(events))
			}
			if err := tt.Click("恢复此处默认"); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(s.IDs(), statisticsDefaults(location)) {
				t.Fatal("restore defaults mismatch")
			}
		})
	}
}
func TestStatisticsPreferencesSavedAndReceipts(t *testing.T) {
	empty := []StatisticsItem{}
	s := NewStatisticsPreferences("shared", "working", 80, &empty)
	if s.IDs() == nil || len(s.IDs()) != 0 {
		t.Fatal("saved empty became default")
	}
	saved := []StatisticsItem{{"output", true}, {"legacy-host-field", true}, {"elapsed", false}}
	s = NewStatisticsPreferences("shared", "working", 80, &saved)
	saved[0].Enabled = false
	if !s.items[0].Enabled {
		t.Fatal("input snapshot aliased")
	}
	old := s.Snapshot()
	old.Items[0].Enabled = false
	if !s.items[0].Enabled {
		t.Fatal("output snapshot aliased")
	}
	s.SetEnabled("model", true)
	fresh := s.Snapshot()
	if s.Receive(old, Confirmed, "old") || s.feedback != Saving {
		t.Fatal("stale confirmed latest")
	}
	for _, part := range []string{"target", "location", "version"} {
		wrong := fresh
		switch part {
		case "target":
			wrong.Target = "another"
		case "location":
			wrong.Location = "round"
		case "version":
			wrong.Version++
		}
		if s.Receive(wrong, Confirmed, "") {
			t.Fatal("wrong receipt accepted", part)
		}
	}
	if !s.Receive(fresh, SaveFailed, "failure") || !slices.Equal(s.IDs(), []string{"output", "legacy-host-field", "model"}) {
		t.Fatal("failure lost choices")
	}
	s.Receive(fresh, SaveUnknown, "unknown")
	s.Restore()
	if s.Receive(fresh, Confirmed, "") {
		t.Fatal("restore accepted stale receipt")
	}
	if !slices.Contains(s.IDs(), "legacy-host-field") {
		t.Fatal("restore dropped unknown")
	}
}
func TestStatisticsPreferencesAllOffAndUnavailable(t *testing.T) {
	s := NewStatisticsPreferences("shared", "session", 0, nil)
	for _, m := range StatisticsCatalog("session") {
		s.SetEnabled(m.ID, false)
	}
	var events int
	tt := ui.NewTester(func(c *ui.Context) {
		StatisticsPreferences(c, s, StatisticsPreferencesOptions{OnChange: func(StatisticsPreferenceChange) { events++ }})
	}, 390, 1000)
	for range 5 {
		tt.Frame()
	}
	if s.IDs() == nil || len(s.IDs()) != 0 || events != 0 {
		t.Fatal("render reset stored off or dispatched")
	}
	if err := tt.Click("恢复此处默认"); err != nil {
		t.Fatal(err)
	}
	if events != 1 || len(s.IDs()) != 5 {
		t.Fatal("all off lost recovery")
	}
	readonly := ui.NewTester(func(c *ui.Context) { StatisticsPreferences(c, s, StatisticsPreferencesOptions{}) }, 390, 1000)
	before := s.Snapshot()
	readonly.Click("累计Token")
	readonly.Click("恢复此处默认")
	if !reflect.DeepEqual(before, s.Snapshot()) {
		t.Fatal("missing capability executable")
	}
}

// Defaults are compared against the actual renderer output, not a second
// expected list maintained alongside the preference implementation.
func TestStatisticsPreferencesRendererDefaults(t *testing.T) {
	for _, location := range []string{"working", "round", "session"} {
		t.Run(location, func(t *testing.T) {
			build := func(ids []string) func(*ui.Context) {
				ref := MetricsRef{Session: "s", Round: "4", Window: "w"}
				metrics := []Metric{}
				for _, m := range StatisticsCatalog(location) {
					m.Known = true
					m.Value = m.ID
					metrics = append(metrics, m)
				}
				sessionRef := SessionStatisticsRef{Session: "s", Window: "w", Scope: "main", Source: "synthetic"}
				state := NewSessionStatisticsState(sessionRef)
				return func(c *ui.Context) {
					c.SetTheme(Theme(true))
					ui.Column(c).Fill().Children(func() {
						switch location {
						case "working":
							WorkingBar(c, WorkingBarOptions{MetricsOptions: MetricsOptions{Snapshot: MetricsSnapshot{Ref: ref, Metrics: metrics}, Slot: ref, IDs: ids}, Visible: true, Status: "Working"})
						case "round":
							RoundMetrics(c, MetricsOptions{Snapshot: MetricsSnapshot{Ref: ref, Metrics: metrics, Terminal: true}, Slot: ref, IDs: ids})
						case "session":
							SessionStatistics(c, SessionStatisticsOptions{Snapshot: SessionStatisticsSnapshot{Ref: sessionRef, Metrics: metrics}, Slot: sessionRef, State: state, IDs: ids})
						}
					})
				}
			}
			renderer := ui.NewTester(build(nil), 1280, 900)
			preferences := ui.NewTester(build(NewStatisticsPreferences("shared", location, 0, nil).IDs()), 1280, 900)
			if !reflect.DeepEqual(renderer.Image(), preferences.Image()) {
				t.Fatal("preference defaults differ from actual renderer")
			}
		})
	}
}
