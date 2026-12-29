package actioncluster_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
)

func TestClusterHeldKeyAfterRemoval(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.Key1} {
		pinned := ui.NewSignal(false)
		deleted := 0
		h := testkit.New(t, func() {
			ui.Box().Style(fillCenter()).Children(func() {
				actioncluster.Cluster(ui.NewSignal(false), func() []actioncluster.Item {
					del := actioncluster.Item{ID: "delete", Label: "Delete", Danger: true, Shortcut: "1", OnAction: func() { deleted++ }}
					if pinned.Get() {
						return []actioncluster.Item{del}
					}
					return []actioncluster.Item{{ID: "pin", Label: "Pin", Shortcut: "1", KeepOpen: true, OnAction: func() { pinned.Set(true) }}, del}
				}, actioncluster.Options{})
			})
		}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyDown)
		h.KeyPress(0, key)
		h.KeyRepeat(0, key)
		h.KeyRelease(0, key)
		if !pinned.Peek() || deleted != 0 {
			t.Errorf("held %v: pinned=%t deleted=%d", key, pinned.Peek(), deleted)
			continue
		}
		h.Key(0, key)
		if deleted != 1 {
			t.Errorf("fresh %v: deleted=%d", key, deleted)
		}
	}
}
