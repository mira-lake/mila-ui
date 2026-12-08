package messagenav_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/messagenav"
)

func TestNavigatorPrefsJSONRoundTrip(t *testing.T) {
	var zero messagenav.NavigatorPrefs
	raw, err := json.Marshal(zero)
	if err != nil {
		t.Fatalf("marshal zero NavigatorPrefs: %v", err)
	}
	if string(raw) != "{}" {
		t.Fatalf("zero NavigatorPrefs JSON = %s, want {}", raw)
	}

	in := messagenav.NavigatorPrefs{Pinned: true, IncludeReverted: true}
	raw, err = json.Marshal(in)
	if err != nil {
		t.Fatalf("marshal NavigatorPrefs: %v", err)
	}
	if string(raw) != `{"pinned":true,"include_reverted":true}` {
		t.Fatalf("NavigatorPrefs JSON = %s", raw)
	}
	var out messagenav.NavigatorPrefs
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal NavigatorPrefs: %v", err)
	}
	if out != in {
		t.Fatalf("round-trip mismatch: got %+v, want %+v", out, in)
	}

	var partial messagenav.NavigatorPrefs
	if err := json.Unmarshal([]byte(`{"include_reverted":true}`), &partial); err != nil {
		t.Fatalf("unmarshal partial: %v", err)
	}
	if partial != (messagenav.NavigatorPrefs{IncludeReverted: true}) {
		t.Fatalf("partial = %+v", partial)
	}
}

func TestNavigatorPrefsCallbacksForPinnedAndIncludeReverted(t *testing.T) {
	for _, external := range []bool{true, false} {
		name := "external"
		if !external {
			name = "fallback"
		}
		t.Run(name, func(t *testing.T) {
			state := messagenav.NavigatorState{Open: true}
			var prefs messagenav.NavigatorPrefs
			var got []messagenav.NavigatorPrefs
			entries := []messagenav.Entry{
				{ID: "turn-1", Round: 1, Label: "First prompt"},
				{ID: "rev-1", Round: 1, Label: "Reverted prompt", Reverted: true},
			}
			tt := ui.NewTester(func(c *ui.Context) {
				var ptr *messagenav.NavigatorPrefs
				if external {
					ptr = &prefs
				}
				messagenav.Navigator(c, &state, entries, messagenav.NavigatorOptions{
					Options:       messagenav.Options{Label: "Turns", ReduceMotion: true},
					Prefs:         ptr,
					OnPrefsChange: func(p messagenav.NavigatorPrefs) { got = append(got, p) },
				})
			}, 640, 520)
			tt.SetLocale("en")

			if len(got) != 0 {
				t.Fatalf("initial render fired OnPrefsChange: %+v", got)
			}
			if _, ok := tt.Find("Reverted prompt"); ok {
				t.Fatal("reverted entry visible before opt-in")
			}

			if err := tt.Click("Pin directory"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Include reverted history"); err != nil {
				t.Fatal(err)
			}
			if _, ok := tt.Find("Reverted prompt"); !ok {
				t.Fatal("reverted entry missing after opt-in")
			}
			if err := tt.Click("Pin directory"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Include reverted history"); err != nil {
				t.Fatal(err)
			}

			want := []messagenav.NavigatorPrefs{
				{Pinned: true, IncludeReverted: false},
				{Pinned: true, IncludeReverted: true},
				{Pinned: false, IncludeReverted: true},
				{Pinned: false, IncludeReverted: false},
			}
			if !slices.Equal(got, want) {
				t.Fatalf("OnPrefsChange history = %+v, want %+v", got, want)
			}
			if external && prefs != (messagenav.NavigatorPrefs{}) {
				t.Fatalf("final external prefs = %+v, want zero", prefs)
			}
		})
	}
}
