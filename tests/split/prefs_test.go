package split_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSplitLayoutOnWidthCommit(t *testing.T) {
	width := ui.NewSignal(float32(200))
	var commits []float32

	h := testkit.New(t, func() {
		split.Layout(split.Options{
			Width:         600,
			SideWidth:     width,
			Reset:         240,
			OnWidthCommit: func(w float32) { commits = append(commits, w) },
		}, func() { ui.Text("main") }, func() { ui.Text("side") }).Key("split-commit").Style(s.Height(300))
	}, testkit.WithSize(600, 300), testkit.WithMode(theme.AppearanceLight))

	r, ok := h.Find("Divider")
	if !ok {
		t.Fatal("missing divider")
	}

	// Multi-frame drag: live width updates every move, OnWidthCommit fires ONCE on release.
	h.Press(ui.Point{X: r.X, Y: 150}, 0)
	h.MoveTo(ui.Point{X: r.X - 20, Y: 150})
	h.Frame()
	h.MoveTo(ui.Point{X: r.X - 50, Y: 150})
	h.Frame()
	h.MoveTo(ui.Point{X: r.X - 80, Y: 150})
	h.Frame()
	if width.Peek() != 280 {
		t.Fatalf("mid-drag width = %v, want 280", width.Peek())
	}
	if len(commits) != 0 {
		t.Fatalf("OnWidthCommit fired mid-drag: %v", commits)
	}
	h.Release(ui.Point{X: r.X - 80, Y: 150})
	h.Frame()
	if len(commits) != 1 || commits[0] != 280 {
		t.Fatalf("after drag release commits = %v, want [280]", commits)
	}

	// Dragging away and returning to the starting width must NOT fire OnWidthCommit.
	h.Advance(time.Second)
	r, _ = h.Find("Divider")
	h.Press(ui.Point{X: r.X, Y: 150}, 0)
	h.MoveTo(ui.Point{X: r.X - 40, Y: 150})
	h.Frame()
	h.MoveTo(ui.Point{X: r.X, Y: 150})
	h.Frame()
	h.Release(ui.Point{X: r.X, Y: 150})
	h.Frame()
	if width.Peek() != 280 || len(commits) != 1 {
		t.Fatalf("no-op drag fired commit: width=%v commits=%v", width.Peek(), commits)
	}

	// Canceled drag must roll back width AND must NOT fire OnWidthCommit.
	h.Advance(time.Second)
	r, _ = h.Find("Divider")
	h.Press(ui.Point{X: r.X, Y: 150}, 0)
	h.MoveTo(ui.Point{X: r.X - 30, Y: 150})
	h.Frame()
	if width.Peek() != 310 {
		t.Fatalf("mid-drag width before cancel = %v, want 310", width.Peek())
	}
	h.CancelPress()
	h.Frame()
	if width.Peek() != 280 || len(commits) != 1 {
		t.Fatalf("canceled drag did not roll back cleanly: width=%v commits=%v", width.Peek(), commits)
	}

	// Double-click resets width to 240 and commits ONCE; second double-click at 240 does not commit.
	h.Advance(time.Second)
	r, _ = h.Find("Divider")
	h.ClickCount(ui.Point{X: r.X, Y: 150}, 2)
	h.Frame()
	if width.Peek() != 240 || len(commits) != 2 || commits[1] != 240 {
		t.Fatalf("double-click reset: width=%v commits=%v", width.Peek(), commits)
	}
	h.Advance(time.Second)
	r, _ = h.Find("Divider")
	h.ClickCount(ui.Point{X: r.X, Y: 150}, 2)
	h.Frame()
	if len(commits) != 2 {
		t.Fatalf("redundant double-click fired commit: %v", commits)
	}

	// Keyboard arrow, Home, End, and Enter each commit once when width changes.
	h.Key(0, ui.KeyLeft) // RTL side pane: left increases side width by +10 -> 250
	if width.Peek() != 250 || len(commits) != 3 || commits[2] != 250 {
		t.Fatalf("KeyLeft: width=%v commits=%v", width.Peek(), commits)
	}
	h.Key(0, ui.KeyRight) // -> 240
	if width.Peek() != 240 || len(commits) != 4 || commits[3] != 240 {
		t.Fatalf("KeyRight: width=%v commits=%v", width.Peek(), commits)
	}
	h.Key(0, ui.KeyHome) // minPane = 40
	if width.Peek() != 40 || len(commits) != 5 || commits[4] != 40 {
		t.Fatalf("KeyHome: width=%v commits=%v", width.Peek(), commits)
	}
	h.Key(0, ui.KeyHome) // already at minPane -> no commit
	if len(commits) != 5 {
		t.Fatalf("redundant KeyHome fired commit: %v", commits)
	}
	h.Key(0, ui.KeyEnd) // maxShown = 600 - 1 - 40 = 559
	if width.Peek() != 559 || len(commits) != 6 || commits[5] != 559 {
		t.Fatalf("KeyEnd: width=%v commits=%v", width.Peek(), commits)
	}
	h.Key(0, ui.KeyEnter) // reset to 240
	if width.Peek() != 240 || len(commits) != 7 || commits[6] != 240 {
		t.Fatalf("KeyEnter: width=%v commits=%v", width.Peek(), commits)
	}
}

func TestSplitLayoutDragRollbackOnEscapeSwapAndUnmount(t *testing.T) {
	wA := ui.NewSignal(float32(200))
	wB := ui.NewSignal(float32(250))
	useB := ui.NewSignal(false)
	mounted := ui.NewSignal(true)
	var commits []float32

	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			ui.DynamicOn(useB.Get, func(b bool) {
				sig := wA
				if b {
					sig = wB
				}
				split.Layout(split.Options{
					Width:         600,
					SideWidth:     sig,
					Reset:         240,
					OnWidthCommit: func(w float32) { commits = append(commits, w) },
				}, func() { ui.Text("main") }, func() { ui.Text("side") }).Key("split-rollback").Style(s.Height(300))
			})
		}, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
		})
	}, testkit.WithSize(600, 300), testkit.WithMode(theme.AppearanceLight))

	// Escape while dragging restores width and ignores remaining motion/release.
	r, ok := h.Find("Divider")
	if !ok {
		t.Fatal("missing divider")
	}
	h.Press(ui.Point{X: r.X, Y: 150}, 0)
	h.MoveTo(ui.Point{X: r.X - 40, Y: 150})
	h.Frame()
	if wA.Peek() != 240 {
		t.Fatalf("mid-drag wA = %v, want 240", wA.Peek())
	}
	h.Key(0, ui.KeyEscape)
	h.Frame()
	h.MoveTo(ui.Point{X: r.X - 60, Y: 150})
	h.Release(ui.Point{X: r.X - 60, Y: 150})
	h.Frame()
	if wA.Peek() != 200 || len(commits) != 0 {
		t.Fatalf("Escape rollback failed: wA=%v commits=%v", wA.Peek(), commits)
	}

	// Source swap mid-drag restores wA and leaves wB untouched with 0 commits.
	h.Advance(time.Second)
	r, _ = h.Find("Divider")
	h.Press(ui.Point{X: r.X, Y: 150}, 0)
	h.MoveTo(ui.Point{X: r.X - 30, Y: 150})
	h.Frame()
	if wA.Peek() != 230 {
		t.Fatalf("mid-drag wA before swap = %v, want 230", wA.Peek())
	}
	useB.Set(true)
	h.Frame()
	h.MoveTo(ui.Point{X: r.X - 50, Y: 150})
	h.Release(ui.Point{X: r.X - 50, Y: 150})
	h.Frame()
	if wA.Peek() != 200 || wB.Peek() != 250 || len(commits) != 0 {
		t.Fatalf("source swap rollback failed: wA=%v wB=%v commits=%v", wA.Peek(), wB.Peek(), commits)
	}

	// Unmount mid-drag restores wB with 0 commits.
	h.Advance(time.Second)
	r, _ = h.Find("Divider")
	h.Press(ui.Point{X: r.X, Y: 150}, 0)
	h.MoveTo(ui.Point{X: r.X - 25, Y: 150})
	h.Frame()
	if wB.Peek() != 275 {
		t.Fatalf("mid-drag wB before unmount = %v, want 275", wB.Peek())
	}
	mounted.Set(false)
	h.Frame()
	h.Release(ui.Point{X: r.X - 25, Y: 150})
	h.Frame()
	if wB.Peek() != 250 || len(commits) != 0 {
		t.Fatalf("unmount rollback failed: wB=%v commits=%v", wB.Peek(), commits)
	}
}
