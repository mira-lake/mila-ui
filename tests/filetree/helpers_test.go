package filetree_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
)

func clickControl(t *testing.T, h *testkit.Harness, label string) {
	t.Helper()
	if err := h.Click(label); err != nil {
		t.Fatal(err)
	}
}

func clickWith(t *testing.T, h *testkit.Harness, mods ui.Modifiers, label string) {
	t.Helper()
	r, ok := h.Find(label)
	if !ok {
		t.Fatalf("missing %q", label)
	}
	p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	h.Press(p, mods)
	h.Release(p)
}

func clickAt(h *testkit.Harness, x, y float32) {
	h.ClickAt(ui.Point{X: x, Y: y})
}

func clickAtWith(h *testkit.Harness, mods ui.Modifiers, x, y float32) {
	p := ui.Point{X: x, Y: y}
	h.Press(p, mods)
	h.Release(p)
}

func pressAt(h *testkit.Harness, x, y float32) {
	h.Press(ui.Point{X: x, Y: y}, 0)
}

func moveAt(h *testkit.Harness, x, y float32) {
	h.MoveTo(ui.Point{X: x, Y: y})
}

func releaseAt(h *testkit.Harness, x, y float32) {
	h.Release(ui.Point{X: x, Y: y})
}

type treeRoute struct {
	mode string
	away *ui.Signal[bool]
}

func newTreeRoute(mode string, initAway bool) *treeRoute {
	return &treeRoute{mode: mode, away: ui.NewSignal(initAway)}
}

func (r *treeRoute) build(build func()) {
	if r.mode == "unmounted" {
		ui.Column().Style(s.Width(s.Fill), s.Height(300)).Children(func() {
			ui.Show(func() bool { return !r.away.Get() }, build)
		})
		return
	}
	host := ui.Column().Style(
		s.Width(s.Fill), s.Height(300),
		s.Dynamic(func() s.Attr {
			if r.mode == "clipped" && r.away.Get() {
				return s.Translate(0, 600)
			}
			return s.Attr{}
		}),
	)
	switch r.mode {
	case "hidden":
		host.Hidden(r.away.Get)
	case "disabled":
		host.Disabled(r.away.Get)
	}
	host.Children(build)
	if r.mode == "late-disabled" {
		host.Disabled(r.away.Get)
	}
}

func (r *treeRoute) set(h *testkit.Harness, away bool) {
	r.away.Set(away)
	if r.mode == "window" {
		h.SetWindowHidden(away)
	}
	if r.mode == "disabled" || r.mode == "late-disabled" {
		h.SettleFrames(2)
		return
	}
	h.Frame()
}

func fileTreeDraft(t *testing.T, h *testkit.Harness) string {
	t.Helper()
	if err := h.Click("名称"); err != nil {
		t.Fatal(err)
	}
	h.SetClipboard("not copied")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Key(ui.Ctrl, ui.KeyC)
	return h.Clipboard()
}

func outlineTestTree() filetree.State {
	return filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{
		{ID: "src", Name: "src", Path: "/src", Directory: true, Loaded: true, Expanded: true, Children: []*filetree.FileNode{
			{ID: "one", Name: "one.go", Path: "/src/one.go"},
			{ID: "two", Name: "two.go", Path: "/src/two.go"},
		}},
		{ID: "docs", Name: "docs", Path: "/docs", Directory: true, Loaded: true},
	}}
}
