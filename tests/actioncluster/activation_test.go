package actioncluster_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestClusterDisableCancelsHeldPress(t *testing.T) {
	for _, target := range []string{"trigger", "item", "trigger with listener"} {
		t.Run(target, func(t *testing.T) {
			open := ui.NewSignal(false)
			triggerDisabled, itemDisabled := ui.NewSignal(false), ui.NewSignal(false)
			var calls []string
			var pressEnded bool
			h := testkit.New(t, func() {
				ui.Box().Style(fillCenter()).Children(func() {
					trigger := actioncluster.Cluster(open, func() []actioncluster.Item {
						items := sampleItems(&calls)
						items[0].Disabled = itemDisabled.Get()
						return items
					}, actioncluster.Options{
						Label:    prop.Str("Open"),
						OnSelect: func(id string) { calls = append(calls, id) },
					}).Disabled(triggerDisabled)
					if target == "trigger with listener" {
						trigger.OnPress(func(down bool) { pressEnded = !down })
					}
				})
			}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
			label, disabled := "Open", triggerDisabled
			if target == "item" {
				if err := h.Click("Open"); err != nil {
					t.Fatal(err)
				}
				label, disabled = "Quick note", itemDisabled
			}
			el, ok := h.AccessNamed(label)
			if !ok {
				t.Fatalf("missing %q", label)
			}
			at := el.Bounds.Center()
			h.Press(at, 0)
			disabled.Set(true)
			h.Frame()
			if el, ok := h.AccessNamed(label); !ok || !el.Disabled {
				t.Fatalf("%q did not become disabled", label)
			}
			if target == "trigger with listener" && !pressEnded {
				t.Fatal("caller was not notified when disable ended the press")
			}
			disabled.Set(false)
			h.Frame()
			h.Release(at)
			if open.Peek() != (target == "item") || len(calls) != 0 {
				t.Fatalf("release revived a canceled press: open=%v, calls=%v", open.Peek(), calls)
			}
			h.ClickAt(at)
			if target != "item" {
				if !open.Peek() {
					t.Fatal("fresh click did not open the cluster")
				}
				h.Key(0, ui.KeyDown)
				h.Key(0, ui.KeyEnter)
			}
			if open.Peek() || len(calls) != 2 || calls[0] != "note" || calls[1] != "action:note" {
				t.Fatalf("fresh activation: open=%v, calls=%v", open.Peek(), calls)
			}
		})
	}
}

func TestClusterShortcutRechecksAfterFocus(t *testing.T) {
	for _, change := range []string{"close", "reopen", "disable", "replace", "same key", "blur"} {
		t.Run(change, func(t *testing.T) {
			open := ui.NewSignal(true)
			disabled := ui.NewSignal(false)
			var calls []string
			item := func(id, label string) actioncluster.Item {
				return actioncluster.Item{
					ID: id, Label: label, Shortcut: "n",
					KeepOpen: change == "blur" && label == "Original",
					OnAction: func() { calls = append(calls, label) },
				}
			}
			items := ui.NewSignalFunc([]actioncluster.Item{item("note", "Original")}, func(_, _ []actioncluster.Item) bool { return false })
			changed := false
			update := func() {
				if changed {
					return
				}
				changed = true
				switch change {
				case "close":
					open.Set(false)
				case "reopen":
					open.Set(false)
					ui.Flush()
					open.Set(true)
				case "disable":
					disabled.Set(true)
				case "same key":
					items.Set([]actioncluster.Item{item("note", "Current")})
				default:
					items.Set([]actioncluster.Item{item("next", "Current")})
				}
			}
			h := testkit.New(t, func() {
				ui.Row().Style(fillCenter()).Children(func() {
					ui.Button("Other").OnFocus(func(focused bool) {
						if !focused && change == "blur" {
							update()
						}
					})
					actioncluster.Cluster(open, items, actioncluster.Options{
						Label:    prop.Str("Open"),
						OnSelect: func(id string) { calls = append(calls, id) },
					}).Disabled(disabled).OnFocus(func(focused bool) {
						if focused && change != "blur" {
							update()
						}
					})
				})
			}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
			h.Frame()
			if err := h.Focus("Other"); err != nil {
				t.Fatal(err)
			}
			h.Key(0, ui.KeyN)
			if !changed || open.Peek() != (change != "close" && change != "disable") || len(calls) != 0 {
				t.Fatalf("shortcut after focus change: changed=%v, open=%v, calls=%v", changed, open.Peek(), calls)
			}
			want := items.Peek()[0]
			disabled.Set(false)
			open.Set(true)
			h.Frame()
			h.Key(0, ui.KeyN)
			if open.Peek() || len(calls) != 2 || calls[0] != want.ID || calls[1] != want.Label {
				t.Fatalf("next shortcut: open=%v, calls=%v, want %s then %s", open.Peek(), calls, want.ID, want.Label)
			}
		})
	}
}
