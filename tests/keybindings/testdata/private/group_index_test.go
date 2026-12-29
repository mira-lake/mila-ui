package keybindings

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPanelReusesStateGroupIndexAcrossQueries(t *testing.T) {
	ui.TakeTurn(t)
	st := NewState()
	data := Data{
		Groups: []Group{{ID: "edit", Title: "Edit"}},
		Items: []Item{
			{ID: "copy", Group: "edit", Title: "Copy"},
			{ID: "paste", Group: "edit", Title: "Paste"},
		},
	}

	tt := ui.NewTester(func() {
		Panel(st, data, Options{})
	}, 640, 420)
	t.Cleanup(tt.Close)

	st.SetQuery("copy")
	tt.Frame()
	first := st.grouped.Indices("edit")
	if len(first) != 1 || first[0] != 0 {
		t.Fatalf("first query bucket = %v, want [0]", first)
	}
	firstAddr := &first[0]

	st.SetQuery("paste")
	tt.Frame()
	second := st.grouped.Indices("edit")
	if len(second) != 1 || second[0] != 1 {
		t.Fatalf("second query bucket = %v, want [1]", second)
	}
	if &second[0] != firstAddr {
		t.Fatalf("State.grouped did not reuse bucket backing array: first=%p second=%p", firstAddr, &second[0])
	}

	st.Reset()
	if got := len(st.grouped.Indices("edit")); got != 0 {
		t.Fatalf("Reset did not clear State.grouped, got %d entries", got)
	}
}

func TestReopenAddScopeNotification(t *testing.T) {
	ui.TakeTurn(t)
	st := NewState()
	scopes := []ScopeOption{{ID: "editor"}}
	st.OpenAddDialog("", "terminal")
	var got []string
	h := ui.NewTester(func() {
		ui.Watch(func() string { return st.draftScope(scopes) }, func(scope, _ string) { got = append(got, scope) })
	}, 400, 300)
	defer h.Close()
	h.Frame()
	got = nil
	st.OpenAddDialog("", "")
	h.Frame()
	if len(got) != 1 || got[0] != "editor" {
		t.Errorf("scope changes=%q", got)
	}
}
