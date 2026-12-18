package filetree_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFileTreeRemountReveal(t *testing.T) {
	var state filetree.State
	for i := range 40 {
		name := fmt.Sprintf("doc-%02d.md", i)
		state.Nodes = append(state.Nodes, &filetree.FileNode{ID: name, Name: name, Path: name})
	}
	target := state.Nodes[len(state.Nodes)-1]
	state.Selected = state.Nodes[0].ID
	state.SetActive(state.Item(target))
	ver := ui.NewSignal(uint64(0))
	shown := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(shown.Get, func() {
			ui.DynamicOn(ver.Get, func(uint64) {
				filetree.FileTree(&state, filetree.Options{
					HideHeader: true, Height: 180,
				})
			})
		})
	}, testkit.WithSize(340, 220), testkit.WithMode(theme.AppearanceDark))
	if row, ok := h.AccessByRole(ui.RoleTreeItem, target.Name); ok && !row.Offscreen {
		t.Fatal("target should start outside the viewport")
	}
	state.LocateActive(true)
	ver.Set(1)
	h.Frame()
	row, ok := h.AccessByRole(ui.RoleTreeItem, target.Name)
	if !ok || row.Offscreen || row.Bounds.Empty() || state.Selected != state.Nodes[0].ID {
		t.Fatalf("reveal should scroll to the target without changing selection, got %+v selected=%q", row, state.Selected)
	}
	base := ftCloneRect(h.Image(), row.Bounds)
	start := h.Stats()
	h.Advance(260 * time.Millisecond)
	if diff := ftMaxDiff(base, ftCloneRect(h.Image(), row.Bounds)); diff < 6 {
		t.Fatalf("replacement tree lost its reveal sweep, max diff=%d", diff)
	}
	if end := h.Stats(); end.Made != start.Made || end.Measured != start.Measured {
		t.Fatal("reveal animation rebuilt or measured rows")
	}
	h.Advance(400 * time.Millisecond)
	if diff := ftMaxDiff(base, ftCloneRect(h.Image(), row.Bounds)); diff != 0 || h.Timers() != 0 {
		t.Fatalf("reveal did not settle, max diff=%d timers=%d", diff, h.Timers())
	}

	state.LocateActive(true)
	ver.Set(2)
	h.Frame()
	if h.Timers() == 0 {
		t.Fatal("second reveal did not start")
	}
	shown.Set(false)
	h.Frame()
	if h.Timers() != 0 {
		t.Fatal("unmount left an active reveal timer")
	}
	shown.Set(true)
	h.Frame()
	if h.Timers() != 0 {
		t.Fatal("remount replayed an already consumed reveal")
	}
}

func TestFileTreeRemountKeepsScrolledViewport(t *testing.T) {
	var state filetree.State
	for i := range 45 {
		name := fmt.Sprintf("file-%02d.txt", i)
		state.Nodes = append(state.Nodes, &filetree.FileNode{ID: name, Name: name, Path: name})
	}
	version := ui.NewSignal(0)
	visible := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(visible.Get, func() {
			ui.DynamicOn(version.Get, func(int) {
				filetree.FileTree(&state, filetree.Options{HideHeader: true, Height: 180})
			})
		})
	}, testkit.WithSize(340, 220))
	h.Scroll(ui.Point{X: 120, Y: 80}, 0, 420)
	h.Advance(time.Second)
	firstVisible := func() string {
		t.Helper()
		for _, node := range state.Nodes {
			if item, ok := h.AccessByRole(ui.RoleTreeItem, node.Name); ok && !item.Offscreen && !item.Bounds.Empty() {
				return node.Name
			}
		}
		t.Fatal("no visible file")
		return ""
	}
	before := firstVisible()
	if before == state.Nodes[0].Name {
		t.Fatal("initial scroll did not move the outline")
	}
	for i := 1; i <= 2; i++ {
		version.Set(i)
		h.Frame()
		if got := firstVisible(); got != before {
			t.Fatalf("remount %d changed first visible file from %q to %q", i, before, got)
		}
	}
	// Scroll by one row within the existing virtual window and detach
	// immediately after layout, before the scrollbar has faded.
	h.Scroll(ui.Point{X: 120, Y: 80}, 0, 24)
	h.Frame()
	if next := firstVisible(); next == before {
		t.Fatal("one-row scroll did not advance the viewport")
	} else {
		before = next
	}
	visible.Set(false)
	h.Frame()
	visible.Set(true)
	h.Frame()
	if got := firstVisible(); got != before {
		t.Fatalf("unmount changed first visible file from %q to %q", before, got)
	}
}
