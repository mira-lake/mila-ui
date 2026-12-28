package gallery

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestThreadInfoCollaborationNativeHierarchyAndSearch(t *testing.T) {
	d := threadInfoModel{}
	tt := threadInfoTester(t, &d, 420, true, "en")
	if tt.HasText(threadInfoText("en", "TreeRegression")) || threadInfoDescendants("revision") != 3 || threadInfoDescendants("keyboard") != 1 {
		t.Fatal("initial tree lost hidden descendants or stable totals")
	}
	mustClick(t, tt, threadInfoText("en", "ChildKeyboard"))
	if d.CollaborationSelected != "keyboard" || *d.CollaborationOpen["keyboard"] {
		t.Fatal("selecting a parent changed its disclosure")
	}
	tt.Key(0, ui.KeyRight)
	if !*d.CollaborationOpen["keyboard"] || !tt.HasText(threadInfoText("en", "TreeRegression")) {
		t.Fatal("native Right did not expose the grandchild")
	}
	tt.Key(0, ui.KeyDown)
	if d.CollaborationSelected != "regression" {
		t.Fatal("native keyboard selection did not reach the original grandchild")
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	if *d.CollaborationOpen["keyboard"] || !*d.CollaborationOpen["revision"] {
		t.Fatal("native Left changed an unrelated branch")
	}
	visual := threadInfoText("en", "TreeVisual")
	if !tt.HasText(visual) {
		t.Fatal("visual check missing before search")
	}
	threadInfoClick(t, tt, "Search collaboration")
	field, ok := tt.AccessByRole(ui.RoleTextField, "Search collaboration")
	if !ok {
		t.Fatal("no native search editor")
	}
	tt.ClickAt(ui.Point{X: field.Bounds.X + 20, Y: field.Bounds.Y + field.Bounds.H/2})
	tt.Type("shortcuts")
	if d.CollaborationQuery != "shortcuts" || tt.HasText(visual) || !tt.HasText(threadInfoText("en", "TreeRegression")) {
		t.Fatal("search did not include matching ancestry")
	}
	if *d.CollaborationOpen["keyboard"] {
		t.Fatal("search overwrote the original disclosure state")
	}
	saveNativeEvidence(t, tt, os.Getenv("MILA_THREAD_INFO_EVIDENCE"), "collaboration-search.png")
	mustClick(t, tt, "Close collaboration search")
	if d.CollaborationQuery != "" || *d.CollaborationOpen["keyboard"] || tt.HasText(threadInfoText("en", "TreeRegression")) {
		t.Fatal("closing search failed to restore the original tree")
	}
	mustClick(t, tt, "Collaboration")
	tt.Advance(time.Second)
	mustClick(t, tt, "Collaboration")
	tt.Advance(time.Second)
	if !*d.CollaborationOpen["revision"] || *d.CollaborationOpen["keyboard"] {
		t.Fatal("section collapse discarded nested disclosure")
	}
}

func TestThreadInfoCollaborationEmptyFilterAndOwnerIsolation(t *testing.T) {
	a, b := threadInfoModel{}, threadInfoModel{}
	tt := threadInfoTester(t, &a, 300, false, "zh-Hans")
	b.init()
	a.CollaborationSearch = true
	a.CollaborationQuery = "not-present"
	a.Refresh()
	tt.Frame()
	if !tt.HasText(threadInfoText("zh-Hans", "NoCollaborators")) {
		t.Fatal("empty search did not describe its result")
	}
	*a.CollaborationOpen["revision"] = false
	if !*b.CollaborationOpen["revision"] || b.CollaborationQuery != "" {
		t.Fatal("instances share mutable tree state")
	}
	a.CollaborationQuery = ""
	a.Refresh()
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	saveNativeEvidence(t, tt, os.Getenv("MILA_THREAD_INFO_EVIDENCE"), "collaboration-rtl.png")
}

func TestThreadInfoSessionNavigationSeparatesFocusDisclosureAndActivation(t *testing.T) {
	var requests []string
	d := threadInfoModel{OpenSession: func(id string) { requests = append(requests, id) }}
	tt := threadInfoTester(t, &d, 380, true, "en")
	parent := threadInfoText("en", "ChildKeyboard")
	row, ok := tt.AccessByRole(ui.RoleTreeItem, parent)
	if !ok {
		t.Fatal("missing navigable parent")
	}
	// The nested parent's arrow occupies its own leading slot.
	tt.ClickAt(ui.Point{X: row.Bounds.X + 16 + 7, Y: row.Bounds.Y + 14})
	if !*d.CollaborationOpen["keyboard"] || len(requests) != 0 {
		t.Fatal("disclosure navigated or failed to expose children")
	}
	mustClick(t, tt, parent)
	if len(requests) != 1 || requests[0] != "keyboard" || !*d.CollaborationOpen["keyboard"] {
		t.Fatalf("parent row did not request its original session independently: %v", requests)
	}
	if d.CurrentID != "" {
		t.Fatal("a navigation request asserted a host-confirmed current session")
	}
	tt.Key(0, ui.KeyDown)
	if d.CollaborationSelected != "regression" || len(requests) != 1 {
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
	if d.CollaborationSelected != "keyboard" || len(requests) != 3 {
		t.Fatal("returning from the action broke native tree navigation")
	}
	d.RevealCollaborator(threadInfoOverviewData("en", d.Now, false).Collaborators, "visual")
	tt.Frame()
	if d.CollaborationSelected != "visual" || len(requests) != 3 {
		t.Fatal("source location also requested navigation")
	}
	threadInfoClick(t, tt, "Search collaboration")
	if !tt.Focused("Search collaboration") {
		t.Fatal("opening search did not focus the query")
	}
	tt.Type("shortcuts")
	tt.Key(0, ui.KeyEscape)
	if d.CollaborationQuery != "" || !d.CollaborationSearch {
		t.Fatal("native search Escape did not clear the query first")
	}
	tt.Key(0, ui.KeyEscape)
	if d.CollaborationSearch || d.CollaborationQuery != "" || !*d.Open["collaboration"] || !tt.Focused("Search collaboration") {
		a, _ := tt.AccessByRole(ui.RoleButton, "Search collaboration")
		t.Fatalf("Escape failed to restore search action: search=%v query=%q section=%v button=%+v", d.CollaborationSearch, d.CollaborationQuery, *d.Open["collaboration"], a)
	}
}

func TestThreadInfo01And06ActiveCollaboratorElapsedTicks(t *testing.T) {
	t.Run("ThreadPanel-01", func(t *testing.T) {
		d := threadInfoModel{}
		tt := threadInfoTester(t, &d, 420, true, "zh-Hans")
		for _, want := range []string{"1m 12s", "54s", "38s"} {
			if !tt.HasText(want) {
				t.Fatalf("ThreadPanel-01 missing initial elapsed %q: texts=%v", want, tt.Texts())
			}
		}

		tt.Advance(3100 * time.Millisecond)
		tt.Frame()
		for _, want := range []string{"1m 15s", "57s", "41s"} {
			if !tt.HasText(want) {
				t.Fatalf("ThreadPanel-01 active elapsed did not advance to %q after 3s: texts=%v", want, tt.Texts())
			}
		}

		// Inactive window pauses the clock with zero timers and no catch-up.
		tt.SetWindowActive(false)
		tt.Frame()
		tt.Advance(3 * time.Second)
		tt.Frame()
		if tt.Timers() != 0 || !tt.HasText("1m 15s") {
			t.Fatalf("inactive ThreadPanel-01 kept ticking: timers=%d texts=%v", tt.Timers(), tt.Texts())
		}
		tt.SetWindowActive(true)
		tt.Frame()
		if !tt.HasText("1m 15s") {
			t.Fatalf("reactivating ThreadPanel-01 caught up hidden seconds: texts=%v", tt.Texts())
		}
	})

	t.Run("ThreadPanel-04", func(t *testing.T) {
		var m threadInfoCollaborationModel
		t.Cleanup(m.close)
		tt := newGalleryTester(t, func() {
			renderThreadInfoCollaborationPanel(&m, 420, 580)
		}, 420, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("zh-Hans")
		tt.Frame()

		if !tt.HasText("38s") {
			t.Fatalf("ThreadPanel-04 missing initial sub-focus elapsed 38s: texts=%v", tt.Texts())
		}
		tt.Advance(3100 * time.Millisecond)
		tt.Frame()
		if !tt.HasText("41s") {
			t.Fatalf("ThreadPanel-04 active elapsed did not advance to 41s after 3s: texts=%v", tt.Texts())
		}

		tt.SetWindowHidden(true)
		tt.Frame()
		tt.Advance(3 * time.Second)
		tt.Frame()
		if tt.Timers() != 0 || !tt.HasText("41s") {
			t.Fatalf("hidden ThreadPanel-04 kept ticking: timers=%d texts=%v", tt.Timers(), tt.Texts())
		}
	})
}

func threadInfoChildren(id string) []string {
	var children []string
	for _, item := range threadInfoCollaborators {
		if item.Parent == id {
			children = append(children, item.ID)
		}
	}
	return children
}

func threadInfoDescendants(id string) int {
	total := 0
	for _, child := range threadInfoChildren(id) {
		total += 1 + threadInfoDescendants(child)
	}
	return total
}

func TestThreadInfoCollaborationStopReceipt(t *testing.T) {
	var m threadInfoCollaborationModel
	tt, _ := threadInfoStageTester(t, m.detail("en"))
	mustClick(t, tt, "Simulate collapsed waiting approval")
	if err := tt.Hover("files-and-tabs"); err != nil {
		t.Fatal(err)
	}
	stop, ok := tt.Find("Hold to stop: files-and-tabs")
	if !ok {
		t.Fatal("missing stop action")
	}
	tt.ClickAt(stop.Center())
	if len(m.Stopped) != 0 {
		t.Fatal("click stopped a member")
	}
	tt.Press(stop.Center(), 0)
	tt.Advance(650 * time.Millisecond)
	tt.Release(stop.Center())
	tt.Frame()
	if len(m.Stopped) != 1 || m.Stopped["wt-files"].IsZero() || !tt.HasText("stopped only files-and-tabs in this sample") || !tt.HasText(threadInfoText("en", "CollabSubArchTitle")) {
		t.Fatalf("unexpected stop receipt or remaining members: %v, %v", m.Stopped, tt.Texts())
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("示例仅停止了「files-and-tabs」") {
		t.Fatal(tt.Texts())
	}
}

func TestThreadInfoCollaborationNamedReceipts(t *testing.T) {
	var m threadInfoCollaborationModel
	tt, _ := threadInfoStageTester(t, m.detail("en"))
	title := threadInfoText("en", "CollabVerifyTitle")
	for _, action := range []struct{ button, key string }{
		{"", "CollabFeedbackOpen"},
		{"Open in tab: ", "CollabFeedbackTab"},
		{"Unsubscribe: ", "CollabFeedbackUnwatched"},
		{"Subscribe: ", "CollabFeedbackSubscribed"},
		{"Hold to stop: ", "CollabFeedbackStopped"},
	} {
		if err := tt.Hover(title); err != nil {
			t.Fatal(err)
		}
		if action.key == "CollabFeedbackStopped" {
			r, ok := tt.Find(action.button + title)
			if !ok {
				t.Fatal("missing stop action")
			}
			tt.Press(r.Center(), 0)
			tt.Advance(650 * time.Millisecond)
			tt.Release(r.Center())
		} else {
			mustClick(t, tt, action.button+title)
		}
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		for _, locale := range []string{"en", "zh-Hans"} {
			tt.SetLocale(locale)
			tt.Frame()
			receipt := fmt.Sprintf(threadInfoText(locale, action.key), threadInfoText(locale, "CollabVerifyTitle"))
			if !tt.HasExactText(fmt.Sprintf(threadInfoText(locale, "CollabFeedback"), receipt)) {
				t.Errorf("%s: missing %q in %v", locale, receipt, tt.Texts())
			}
		}
		tt.SetLocale("en")
		tt.Frame()
	}
}
