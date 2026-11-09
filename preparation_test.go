package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestPreparationDirectAvailabilityAndCurrentCopy(t *testing.T) {
	query, selected := "", 0
	search := SearchOptions{Label: "Find", Loading: true, Detail: map[string]string{"private-current": "Studio family"}}
	selectID := func(id string) {
		if id != "private-option" {
			t.Errorf("wrong original target %q", id)
		}
		selected++
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(false))
		PreparationChoice(c, &query, PreparationChoiceOptions{
			Field:   FieldOptions{Label: "Agent", Stacked: true},
			Current: SearchOption{ID: "private-current", Label: "Guide"},
			Direct:  []SearchOption{{ID: "private-option", Label: "Research Guide"}},
			Search:  search, Select: selectID,
		})
	}, 390, 844)
	tt.Click("Research Guide")
	if selected != 0 {
		t.Fatal("direct shortcut bypassed loading availability")
	}
	search.Loading = false
	search.Error = "Catalog unavailable"
	tt.Frame()
	tt.Click("Research Guide")
	if selected != 0 {
		t.Fatal("direct shortcut bypassed failed availability")
	}
	search.RetainOptions = true
	tt.Frame()
	tt.Click("Research Guide")
	if selected != 1 {
		t.Fatal("explicitly retained direct choice unavailable")
	}
	selectID = nil
	tt.Frame()
	tt.Click("Research Guide")
	if selected != 1 {
		t.Fatal("missing capability invoked selection")
	}
	if !tt.HasText("Studio family") || tt.HasText("private-current") {
		t.Fatal("current copy must use caller detail without exposing the internal ID")
	}
}

func TestPreparationChoiceIntentsAndRefresh(t *testing.T) {
	current := SearchOption{ID: "old", Label: "Known default outside catalog"}
	query, body := "", "external business field"
	selected, favorites, managed, refreshed := 0, 0, 0, 0
	options := []SearchOption{{ID: "a", Label: "Guide", Group: "Studio"}, {ID: "b", Label: "Guide", Group: "Research"}, {ID: "blocked", Label: "Unavailable"}}
	search := SearchOptions{Label: "Choose", BlockedReason: map[string]string{"blocked": "Missing key"}, Detail: map[string]string{"a": "a", "b": "b"}, Placeholder: "Search", EmptyText: "No matches"}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(false))
		ui.Column(c).Fill().Padding(12).Children(func() {
			c.Key("target-a")
			PreparationChoice(c, &query, PreparationChoiceOptions{Field: FieldOptions{Label: "Agent", Stacked: true}, Current: current, Candidates: options, Search: search,
				FavoriteLabel: "Favorite", ManageLabel: "Manage", RefreshLabel: "Refresh",
				Select: func(id string) { current = SearchOption{ID: id, Label: "Guide"}; selected++ }, Favorite: func(id string) {
					if id != current.ID {
						t.Error("wrong favorite target")
					}
					favorites++
				}, Manage: func() { managed++ }, Refresh: func() { refreshed++ }})
			StyleInput(c, ui.TextInput(c, &body)).Label("Business field")
		})
	}, 390, 844)
	for _, label := range []string{"Favorite", "Manage", "Refresh"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if current.ID != "old" || favorites != 1 || managed != 1 || refreshed != 1 || selected != 0 {
		t.Fatal("independent action selected")
	}
	if err := tt.Click("Choose"); err != nil {
		t.Fatal(err)
	}
	tt.Type("b")
	tt.Key(0, ui.KeyEnter)
	if current.ID != "b" || selected != 1 {
		t.Fatalf("ID search: %s/%d", current.ID, selected)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("blocked")
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("Missing key") || current.ID != "b" {
		t.Fatal("blocked option chosen or reason hidden")
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Choose") {
		t.Fatal("cancel lost focus")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("a")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if current.ID != "b" || selected != 1 || favorites != 2 {
		t.Fatal("favorite confirmed highlighted candidate")
	}
	if err := tt.Click("Choose"); err != nil {
		t.Fatal(err)
	}
	search.Loading = true
	search.RetainOptions = true
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Studio")
	tt.Key(0, ui.KeyEnter)
	// The retained authoritative catalog remains usable while refreshing.
	if selected < 2 {
		t.Fatal("background refresh blocked known selection")
	}
	kept := current.ID
	options = nil
	search.Loading = false
	search.Error = "Manual failure"
	tt.Frame()
	tt.Click("Choose")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEscape)
	if current.ID != kept || body != "external business field" {
		t.Fatal("refresh changed current or business content")
	}
}
