package gallery

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestThreadInfoCollaborationNativeHierarchyAndSearch(t *testing.T) {
	d := threadInfoModel{}
	tt := threadInfoTester(&d, 420, true, "en")
	m := &d.Collaboration
	if tt.HasText(threadInfoText("en", "TreeRegression")) || threadInfoDescendants("revision") != 3 || threadInfoDescendants("keyboard") != 1 {
		t.Fatal("initial tree lost hidden descendants or stable totals")
	}
	mustClick(t, tt, threadInfoText("en", "ChildKeyboard"))
	if m.Selected != "keyboard" || *m.Open["keyboard"] {
		t.Fatal("selecting a parent changed its disclosure")
	}
	tt.Key(0, ui.KeyRight)
	if !*m.Open["keyboard"] || !tt.HasText(threadInfoText("en", "TreeRegression")) {
		t.Fatal("native Right did not expose the grandchild")
	}
	tt.Key(0, ui.KeyDown)
	if m.Selected != "regression" {
		t.Fatal("native keyboard selection did not reach the original grandchild")
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	if *m.Open["keyboard"] || !*m.Open["revision"] {
		t.Fatal("native Left changed an unrelated branch")
	}
	threadInfoClick(t, tt, "Search collaboration")
	field, ok := tt.AccessByRole(ui.RoleTextField, "Search collaboration")
	if !ok {
		t.Fatal("no native search editor")
	}
	tt.ClickAt(field.Bounds.X+20, field.Bounds.Y+field.Bounds.H/2)
	tt.Type("shortcuts")
	if m.Query != "shortcuts" || tt.HasText(threadInfoText("en", "ChildVisual")) || !tt.HasText(threadInfoText("en", "TreeRegression")) {
		t.Fatal("search did not include matching ancestry")
	}
	if *m.Open["keyboard"] {
		t.Fatal("search overwrote the original disclosure state")
	}
	saveNativeEvidence(t, tt, os.Getenv("MILA_THREAD_INFO_EVIDENCE"), "collaboration-search.png")
	mustClick(t, tt, "Close collaboration search")
	if m.Query != "" || *m.Open["keyboard"] || tt.HasText(threadInfoText("en", "TreeRegression")) {
		t.Fatal("closing search failed to restore the original tree")
	}
	mustClick(t, tt, "Collaboration")
	tt.Advance(time.Second)
	mustClick(t, tt, "Collaboration")
	tt.Advance(time.Second)
	if !*m.Open["revision"] || *m.Open["keyboard"] {
		t.Fatal("section collapse discarded nested disclosure")
	}
}

func TestThreadInfoCollaborationEmptyFilterAndOwnerIsolation(t *testing.T) {
	a, b := threadInfoModel{}, threadInfoModel{}
	tt := threadInfoTester(&a, 300, false, "zh-Hans")
	b.init()
	a.Collaboration.Search = true
	a.Collaboration.Query = "not-present"
	tt.Frame()
	if !tt.HasText(threadInfoText("zh-Hans", "NoCollaborators")) {
		t.Fatal("empty search did not describe its result")
	}
	*a.Collaboration.Open["revision"] = false
	if !*b.Collaboration.Open["revision"] || b.Collaboration.Query != "" {
		t.Fatal("instances share mutable tree state")
	}
	a.Collaboration.Query = ""
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	saveNativeEvidence(t, tt, os.Getenv("MILA_THREAD_INFO_EVIDENCE"), "collaboration-rtl.png")
}

func TestThreadInfoSessionNavigationSeparatesFocusDisclosureAndActivation(t *testing.T) {
	var requests []string
	d := threadInfoModel{OpenSession: func(id string) { requests = append(requests, id) }}
	tt := threadInfoTester(&d, 380, true, "en")
	parent := threadInfoText("en", "ChildKeyboard")
	row, ok := tt.AccessByRole(ui.RoleTreeItem, parent)
	if !ok {
		t.Fatal("missing navigable parent")
	}
	// The nested parent's arrow occupies its own leading slot.
	tt.ClickAt(row.Bounds.X+16+7, row.Bounds.Y+14)
	if !*d.Collaboration.Open["keyboard"] || len(requests) != 0 {
		t.Fatal("disclosure navigated or failed to expose children")
	}
	mustClick(t, tt, parent)
	if len(requests) != 1 || requests[0] != "keyboard" || !*d.Collaboration.Open["keyboard"] {
		t.Fatalf("parent row did not request its original session independently: %v", requests)
	}
	if d.Collaboration.Current != "" {
		t.Fatal("a navigation request asserted a host-confirmed current session")
	}
	tt.Key(0, ui.KeyDown)
	if d.Collaboration.Selected != "regression" || len(requests) != 1 {
		t.Fatal("keyboard focus navigated")
	}
	tt.Key(0, ui.KeyEnter)
	if len(requests) != 2 || requests[1] != "regression" {
		t.Fatalf("Enter failed to activate original descendant: %v", requests)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if len(requests) != 3 || requests[2] != "regression" {
		t.Fatalf("focused row action failed or activated twice: %v", requests)
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Key(0, ui.KeyUp)
	if d.Collaboration.Selected != "keyboard" || len(requests) != 3 {
		t.Fatal("returning from the action broke native tree navigation")
	}
	d.revealCollaborator("visual")
	tt.Frame()
	if d.Collaboration.Selected != "visual" || len(requests) != 3 {
		t.Fatal("source location also requested navigation")
	}
	threadInfoClick(t, tt, "Search collaboration")
	if !tt.Focused("Search collaboration") {
		t.Fatal("opening search did not focus the query")
	}
	tt.Type("shortcuts")
	tt.Key(0, ui.KeyEscape)
	if d.Collaboration.Query != "" || !d.Collaboration.Search {
		t.Fatal("native search Escape did not clear the query first")
	}
	tt.Key(0, ui.KeyEscape)
	if d.Collaboration.Search || d.Collaboration.Query != "" || !*d.Open["collaboration"] || !tt.Focused("Search collaboration") {
		a, _ := tt.AccessByRole(ui.RoleButton, "Search collaboration")
		t.Fatalf("Escape failed to restore search action: search=%v query=%q section=%v button=%+v", d.Collaboration.Search, d.Collaboration.Query, *d.Open["collaboration"], a)
	}
}
