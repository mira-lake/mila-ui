package actioncluster_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestClusterSameKeyReplacementDuringPress(t *testing.T) {
	open := ui.NewSignal(true)
	var calls []string
	var hostKeys int
	items := ui.NewSignalFunc([]actioncluster.Item{{
		ID: "note", Label: "Original", Shortcut: "n",
		OnAction: func() { calls = append(calls, "original") },
	}}, nil)
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyN, func() { hostKeys++ })
		ui.Box().Style(fillCenter()).Children(func() {
			actioncluster.Cluster(open, items, actioncluster.Options{
				OnSelect: func(id string) { calls = append(calls, id) },
			})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	h.Frame()
	original, ok := h.AccessByRole(ui.RoleMenuItem, "Original")
	if !ok {
		t.Fatal("missing original item")
	}
	at := original.Bounds.Center()
	h.Press(at, 0)
	items.Set([]actioncluster.Item{{
		ID: "note", Label: "Current", Shortcut: "c", KeepOpen: true, Active: true,
		OnAction: func() { calls = append(calls, "current") },
	}})
	h.Release(at)
	cur, ok := h.AccessByRole(ui.RoleMenuItemCheckBox, "Current")
	if !ok || !cur.Checked || !cur.Focused || !open.Peek() || !slices.Equal(calls, []string{"note", "current"}) {
		t.Fatalf("release after replacement: current=%+v, open=%v, calls=%v", cur, open.Peek(), calls)
	}
	h.Key(0, ui.KeyN)
	if len(calls) != 2 {
		t.Fatalf("retired shortcut fired: %v", calls)
	}
	if hostKeys != 1 {
		t.Fatalf("window received retired shortcut %d times, want once", hostKeys)
	}
	h.Key(0, ui.KeyC)
	if !slices.Equal(calls, []string{"note", "current", "note", "current"}) {
		t.Fatalf("replacement shortcut: %v", calls)
	}
}

func TestClusterExplicitReopenAfterHover(t *testing.T) {
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			actioncluster.Cluster(open, []actioncluster.Item{{ID: "note", Label: "Note"}}, actioncluster.Options{
				Label: prop.Str("Open"), HoverOpen: true,
			})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	h.MoveTo(h.MustAccessNamed("Open").Bounds.Center())
	h.Advance(220 * time.Millisecond)
	h.MustAccessNamed("Note")
	outside := ui.Point{X: 8, Y: 8}
	h.MoveTo(outside)
	h.Advance(40 * time.Millisecond)
	if !open.Peek() || h.Timers() == 0 {
		t.Fatal("expected a hover leave grace period")
	}
	open.Set(false)
	h.Frame()
	if h.Timers() != 0 {
		t.Errorf("host close left %d timers", h.Timers())
	}
	open.Set(true)
	h.Frame()
	h.Advance(200 * time.Millisecond)
	if !open.Peek() {
		t.Fatal("hover timeout closed a later explicit opening")
	}
	h.ClickAt(outside)
	if open.Peek() {
		t.Fatal("explicit reopening did not restore outside-click dismissal")
	}
}

func TestClusterActionReopensAfterSelection(t *testing.T) {
	open := ui.NewSignal(true)
	var calls []string
	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			actioncluster.Cluster(open, []actioncluster.Item{{
				ID: "note", Label: "Note",
				OnAction: func() {
					if open.Peek() {
						t.Error("open during OnAction")
					}
					calls = append(calls, "action")
					open.Set(true)
				},
			}}, actioncluster.Options{
				Label: prop.Str("Open"), CloseLabel: prop.Str("Close"),
				OnSelect: func(id string) {
					if open.Peek() {
						t.Error("open during OnSelect")
					}
					calls = append(calls, id)
				},
			})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	h.Frame()
	if err := h.Focus("Note"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(calls, []string{"note", "action"}) || !open.Peek() || !h.Focused("Note") {
		t.Fatalf("reopen: calls=%v, open=%v, item focused=%v", calls, open.Peek(), h.Focused("Note"))
	}
	trigger, ok := h.AccessByRole(ui.RoleMenuButton, "Close")
	if !ok || !trigger.Expanded || trigger.HasPopup != ui.PopupMenu {
		t.Fatalf("reopened trigger: %+v", trigger)
	}
	note := h.MustFindAccess("Note")
	h.ClickOutside(unionRect(trigger.Bounds, note.Bounds))
	if open.Peek() || h.Focused("Open") {
		t.Fatalf("outside click after reopen: open=%v, trigger focused=%v", open.Peek(), h.Focused("Open"))
	}
}

func TestClusterHoverLeaveCanceledByReentry(t *testing.T) {
	open := ui.NewSignal(false)
	var calls []string
	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			actioncluster.Cluster(open, sampleItems(&calls), actioncluster.Options{
				Label: prop.Str("Open"), HoverOpen: true,
			})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	trigger, ok := h.AccessNamed("Open")
	if !ok {
		t.Fatal("missing trigger")
	}
	h.MoveTo(trigger.Bounds.Center())
	h.Advance(220 * time.Millisecond)
	item, ok := h.AccessNamed("Quick note")
	if !ok {
		t.Fatal("hover did not open")
	}
	outside := ui.Point{X: 8, Y: 8}
	h.MoveTo(outside)
	h.Advance(100 * time.Millisecond)
	h.MoveTo(item.Bounds.Center())
	h.MoveTo(outside)
	h.Advance(80 * time.Millisecond)
	if !open.Peek() {
		t.Fatal("first leave timer closed the cluster during the second grace period")
	}
	h.Advance(100 * time.Millisecond)
	if open.Peek() || h.Timers() != 0 {
		t.Fatalf("after second grace period: open=%v timers=%d", open.Peek(), h.Timers())
	}
}
