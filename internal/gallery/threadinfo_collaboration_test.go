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
	if m.normal.Rows() != 5 || threadInfoDescendants("revision") != 3 || threadInfoDescendants("keyboard") != 1 {
		t.Fatal("initial tree lost hidden descendants or stable totals")
	}
	mustClick(t, tt, threadInfoText("en", "ChildKeyboard"))
	if m.Selected != "keyboard" || m.normal.Open.Has("keyboard") {
		t.Fatal("selecting a parent changed its disclosure")
	}
	tt.Key(0, ui.KeyRight)
	if !m.normal.Open.Has("keyboard") || !tt.HasText(threadInfoText("en", "TreeRegression")) {
		t.Fatal("native Right did not expose the grandchild")
	}
	tt.Key(0, ui.KeyDown)
	if m.Selected != "regression" {
		t.Fatal("native keyboard selection did not reach the original grandchild")
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	if m.normal.Open.Has("keyboard") || !m.normal.Open.Has("revision") {
		t.Fatal("native Left changed an unrelated branch")
	}
	mustClick(t, tt, "Search collaboration")
	field, ok := tt.AccessByRole(ui.RoleTextField, "Search collaboration")
	if !ok {
		t.Fatal("no native search editor")
	}
	tt.ClickAt(field.Bounds.X+20, field.Bounds.Y+field.Bounds.H/2)
	tt.Type("shortcuts")
	if m.Query != "shortcuts" || m.filtered.Rows() != 3 || !tt.HasText(threadInfoText("en", "TreeRegression")) {
		t.Fatal("search did not include matching ancestry")
	}
	if m.normal.Open.Has("keyboard") {
		t.Fatal("search overwrote the original disclosure state")
	}
	saveNativeEvidence(t, tt, os.Getenv("MILA_THREAD_INFO_EVIDENCE"), "collaboration-search.png")
	mustClick(t, tt, "Close collaboration search")
	if m.Query != "" || m.normal.Open.Has("keyboard") || m.normal.Rows() != 5 {
		t.Fatal("closing search failed to restore the original tree")
	}
	mustClick(t, tt, "Collaboration")
	tt.Advance(time.Second)
	mustClick(t, tt, "Collaboration")
	tt.Advance(time.Second)
	if !m.normal.Open.Has("revision") || m.normal.Open.Has("keyboard") {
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
	a.Collaboration.normal.Open.Remove("revision")
	if !b.Collaboration.normal.Open.Has("revision") || b.Collaboration.Query != "" {
		t.Fatal("instances share mutable tree state")
	}
	a.Collaboration.Query = ""
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	saveNativeEvidence(t, tt, os.Getenv("MILA_THREAD_INFO_EVIDENCE"), "collaboration-rtl.png")
}
