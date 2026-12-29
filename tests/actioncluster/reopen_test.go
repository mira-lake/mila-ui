package actioncluster_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
)

func TestClusterReleaseAfterShortcutReopens(t *testing.T) {
	open, doc := ui.NewSignal(true), ui.NewSignal("A")
	deleted := ""

	h := testkit.New(t, func() {
		ui.Box().Style(
			s.Size(s.Fill, s.Fill),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			actioncluster.Cluster(open, func() []actioncluster.Item {
				id := doc.Get()
				return []actioncluster.Item{
					{
						ID:       "delete",
						Label:    "Delete " + id,
						Danger:   true,
						OnAction: func() { deleted = id },
					},
					{
						ID:       "next",
						Label:    "Next",
						Shortcut: "n",
						OnAction: func() {
							if open.Peek() {
								t.Error("not closed")
							}
							doc.Set("B")
							open.Set(true)
						},
					},
				}
			}, actioncluster.Options{})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true), testkit.WithoutTheme())

	h.Frame()
	a, ok := h.AccessByRole(ui.RoleMenuItem, "Delete A")
	if !ok {
		t.Fatal("missing A")
	}

	p := a.Bounds.Center()
	h.Press(p, 0)
	h.Key(0, ui.KeyN)

	next, ok := h.AccessByRole(ui.RoleMenuItem, "Delete B")
	if !ok || !open.Peek() {
		t.Fatal("not reopened")
	}

	h.Release(p)
	if deleted != "" {
		t.Fatalf("Delete callback for %s", deleted)
	}
	h.ClickAt(next.Bounds.Center())
	if deleted != "B" {
		t.Fatalf("fresh click deleted %q", deleted)
	}
}
