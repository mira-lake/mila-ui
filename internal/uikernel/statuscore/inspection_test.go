package statuscore

import "testing"

func TestInspectionOwnersAndFocusPriority(t *testing.T) {
	var s Inspection
	check := func(want string, filter bool) {
		t.Helper()
		id, active := s.Highlight()
		if id != want || active != filter {
			t.Fatalf("highlight = (%q,%t), want (%q,%t)", id, active, want, filter)
		}
	}
	check("", false)
	s.SetBarFocus(1, "normal")
	check("normal", false)
	s.SetBarHover(1, "offline")
	check("offline", false)
	s.SetPinned("degraded")
	check("degraded", true)
	s.SetLegendFocus(2, "maintenance")
	if s.SetLegendFocus(2, "maintenance") {
		t.Fatal("unchanged focus requested redraw")
	}
	check("maintenance", true)
	s.SetLegendHover(3, "unknown")
	check("unknown", true)
	if s.SetLegendHover(4, "") {
		t.Fatal("unrelated owner cleared hover")
	}
	if !s.ReleaseOwner(3) {
		t.Fatal("missing hover redraw")
	}
	check("maintenance", true)
	if !s.Dismissible() || !s.Dismiss() || s.Dismiss() || s.Pinned() != "" {
		t.Fatal("escape did not dismiss focus and pin once")
	}
	check("offline", false)
	s.SetLegendFocus(4, "maintenance")
	check("offline", false)
	s.SetLegendFocus(2, "")
	check("offline", false)
	s.SetLegendFocus(4, "normal")
	check("normal", true)
	s.Dismiss()
	s.ReleaseOwner(4)
	s.SetLegendFocus(4, "normal")
	check("normal", true)
	s.ReleaseOwner(4)
	if !s.ReleaseOwner(1) || s.ReleaseOwner(1) || s.ReleaseOwner(0) {
		t.Fatal("owner cleanup was not idempotent")
	}
	check("", false)
}

func TestInspectionPinAndDictionary(t *testing.T) {
	var s Inspection
	s.TogglePin("")
	if s.Dismissible() {
		t.Fatal("empty id created pin")
	}
	s.TogglePin("new")
	s.Reconcile(func(id string) bool { return id == "new" })
	if s.Pinned() != "new" {
		t.Fatal("lost known pin")
	}
	s.TogglePin("new")
	if s.Pinned() != "" {
		t.Fatal("pin did not toggle off")
	}
	s.SetPinned("new")
	s.Reconcile(nil)
	if s.Pinned() != "" {
		t.Fatal("kept absent pin")
	}
	s.SetLegendFocus(1, "old")
	s.Dismiss()
	s.SetPinned("new")
	if s.Active() != "old" {
		t.Fatal("pin did not restore focus spotlight")
	}
	s.SetPinned("")
	if s.Active() != "old" || s.Pinned() != "" {
		t.Fatal("clearing pin disturbed transient focus")
	}
}
