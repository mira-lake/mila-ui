package filetree_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type dragPayload interface{ IsValid() bool }

type dragTarget struct {
	hover   dragPayload
	allowed bool
	drops   int
}

func (d *dragTarget) build() {
	target := ui.Box().Style(s.Width(200), s.Height(40)).Label("Drop here")
	target.OnDragOver(func(p dragPayload, over bool) {
		if over {
			d.hover = p
			d.allowed = p.IsValid()
		}
	}).OnDrop(func(p dragPayload, _ ui.Point) {
		if p.IsValid() {
			d.drops++
		}
	})
}

func dragFileOver(h *testkit.Harness, label string) ui.Point {
	from := h.MustFind("one.go").Center()
	to := h.MustFind(label).Center()
	h.Press(from, 0)
	h.MoveTo(ui.Point{X: from.X + 14, Y: from.Y})
	h.MoveTo(to)
	return to
}

func TestDragMoveAndExportPermissions(t *testing.T) {
	for _, mode := range []string{"internal only", "export revoked"} {
		t.Run(mode, func(t *testing.T) {
			st := outlineTestTree()
			st.Nodes[1].Loaded = false
			allow := ui.NewSignal(true)
			var target dragTarget
			var moves []filetree.FileTreeActionRequest
			h := testkit.New(t, func() {
				opts := filetree.Options{
					Height:   240,
					OnAction: func(q filetree.FileTreeActionRequest) { moves = append(moves, q) },
				}
				if mode == "export revoked" {
					opts.AllowExternalDrag = allow.Get
				}
				filetree.FileTree(&st, opts)
				target.build()
			}, testkit.WithSize(500, 430))

			to := dragFileOver(h, "Drop here")
			if target.hover == nil || target.allowed != (mode == "export revoked") {
				t.Fatal("unexpected export permission on hover")
			}
			allow.Set(false)
			h.Release(to)
			if target.drops != 0 {
				t.Fatal("move permission allowed export")
			}

			allow.Set(true)
			to = dragFileOver(h, "docs")
			allow.Set(false)
			h.Advance(700 * time.Millisecond)
			if !st.Nodes[1].Expanded {
				t.Fatal("internal hover lost expansion without export permission")
			}
			h.Release(to)
			if len(moves) != 1 || moves[0].Action != filetree.FileTreeMove || moves[0].Target.ID != "docs" ||
				len(moves[0].Items) != 1 || moves[0].Items[0].ID != "one" {
				t.Fatalf("unexpected internal move: %+v", moves)
			}
		})
	}
}

func TestDragExportChecksLiveSource(t *testing.T) {
	for _, change := range []string{"permission", "owner", "source", "node", "disabled"} {
		t.Run(change, func(t *testing.T) {
			a, b := outlineTestTree(), outlineTestTree()
			owner := ui.NewSignal(&a)
			allow := ui.NewSignal(true)
			disabled := ui.NewSignal(false)
			var target dragTarget
			h := testkit.New(t, func() {
				ui.DynamicOn(owner.Get, func(st *filetree.State) {
					filetree.FileTree(st, filetree.Options{
						Height: 240, ReadOnly: prop.True,
						AllowExternalDrag: allow.Get,
					}).Disabled(disabled.Get)
				})
				target.build()
			}, testkit.WithSize(500, 430))

			to := dragFileOver(h, "Drop here")
			old := target.hover
			if old == nil || !target.allowed {
				t.Fatal("read-only export was not available")
			}
			applyRevoke := func() {
				switch change {
				case "permission":
					allow.Set(false)
				case "owner":
					owner.Set(&b)
				case "source":
					a.Ref.Source = "other"
					a.Replace(b.Nodes)
				case "node":
					a.Nodes[0].Children[0].Path = "/src/new.go"
					a.Invalidate()
				case "disabled":
					disabled.Set(true)
				}
				if old.IsValid() {
					t.Error("stale export remained valid before release")
				}
				h.Release(to)
			}
			if change == "owner" || change == "disabled" {
				applyRevoke()
			} else {
				runInBatch(applyRevoke)
			}
			if target.drops != 0 {
				t.Fatal("stale export accepted at release")
			}
			allow.Set(true)
			disabled.Set(false)
			h.Frame()
			target.hover = nil
			to = dragFileOver(h, "Drop here")
			if target.hover == nil || !target.allowed || old.IsValid() {
				t.Fatal("fresh gesture did not get an independent export")
			}
			h.Release(to)
			if target.drops != 1 {
				t.Fatal("fresh export rejected")
			}
		})
	}
}

func TestDragLosesCapture(t *testing.T) {
	for _, label := range []string{"Drop here", "docs"} {
		for button, name := range map[int]string{1: "secondary", 2: "middle"} {
			t.Run(label+"/"+name, func(t *testing.T) {
				st := outlineTestTree()
				st.Nodes[1].Loaded = false
				var target dragTarget
				moves := 0
				h := testkit.New(t, func() {
					filetree.FileTree(&st, filetree.Options{
						Height: 240, AllowExternalDrag: prop.True,
						OnAction: func(filetree.FileTreeActionRequest) { moves++ },
					}).OnPressInside(func() {}).OnPressOutside(func() {})
					target.build()
				}, testkit.WithSize(500, 430))

				to := dragFileOver(h, label)
				h.PressButton(to, button, 1)
				h.Advance(700 * time.Millisecond)
				if st.Nodes[1].Expanded {
					t.Fatal("interrupted hover expanded the target")
				}
				h.ReleaseButton(to, 0)
				h.ReleaseButton(to, button)
				if target.drops != 0 || moves != 0 {
					t.Fatalf("interrupted drag emitted %d drops and %d moves", target.drops, moves)
				}
			})
		}
	}
}

func TestDragMoveRequiresWritableSourceTree(t *testing.T) {
	st := outlineTestTree()
	st.Nodes[1].Loaded = false
	readOnly := ui.NewSignal(false)
	showSibling := ui.NewSignal(false)
	var target dragTarget
	moves := 0
	h := testkit.New(t, func() {
		move := func(filetree.FileTreeActionRequest) { moves++ }
		filetree.FileTree(&st, filetree.Options{
			Label: prop.Str("First"), Height: 240, AllowExternalDrag: prop.True,
			ReadOnly: readOnly.Get, OnAction: move,
		})
		target.build()
		ui.Show(showSibling.Get, func() {
			filetree.FileTree(&st, filetree.Options{Label: prop.Str("Second"), Height: 240, OnAction: move})
		})
	}, testkit.WithSize(500, 560))
	to := dragFileOver(h, "docs")
	runInBatch(func() {
		readOnly.Set(true)
		h.Release(to)
	})
	if moves != 0 {
		t.Fatal("export permission overrode read-only on release")
	}

	// The second view shares the state, but has its own action permissions.
	dragFileOver(h, "Drop here")
	showSibling.Set(true)
	h.Frame()
	to.Y += h.MustFind("Second").Y - h.MustFind("First").Y
	h.MoveTo(to)
	h.Advance(700 * time.Millisecond)
	if target.hover == nil || !target.hover.IsValid() {
		t.Fatal("missing live export over the second view")
	}
	h.Release(to)
	if moves != 0 || st.Nodes[1].Expanded {
		t.Fatal("another view of the same source accepted a private move")
	}

	showSibling.Set(false)
	readOnly.Set(false)
	h.Frame()
	to = dragFileOver(h, "docs")
	h.Release(to)
	if moves != 1 {
		t.Fatalf("fresh writable move emitted %d actions", moves)
	}
}

func TestSiblingTreePreservesSourcePress(t *testing.T) {
	for _, action := range []string{"drag", "click"} {
		t.Run(action, func(t *testing.T) {
			st := outlineTestTree()
			var moves []string
			h := testkit.New(t, func() {
				for _, name := range []string{"First", "Second"} {
					filetree.FileTree(&st, filetree.Options{
						Label: prop.Str(name), Height: 240,
						OnAction: func(filetree.FileTreeActionRequest) { moves = append(moves, name) },
					})
				}
			}, testkit.WithSize(500, 560))
			if action == "click" {
				h.ClickAt(h.MustFind("src").Center())
				if st.Nodes[0].Expanded || len(moves) != 0 {
					t.Fatalf("first tree directory click lost: expanded=%v moves=%v", st.Nodes[0].Expanded, moves)
				}
				return
			}
			h.Release(dragFileOver(h, "docs"))
			if len(moves) != 1 || moves[0] != "First" {
				t.Fatalf("expected one move in the first tree, got %v", moves)
			}
		})
	}
}

func TestCanMovePublishesStatus(t *testing.T) {
	st := outlineTestTree()
	checks, moves := 0, 0
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{Height: 260, CanMove: func([]filetree.Item, filetree.Item) bool {
			checks++
			st.Nodes[1].Modified = !st.Nodes[1].Modified
			st.Invalidate()
			return true
		}, OnAction: func(filetree.FileTreeActionRequest) { moves++ }})
	}, testkit.WithSize(460, 320))
	to := dragFileOver(h, "docs")
	h.Frame()
	initial := checks
	st.Invalidate()
	h.Frame()
	if initial == 0 || checks <= initial {
		t.Fatal("external update did not revalidate hover")
	}
	before := checks
	h.Release(to)
	if checks <= before || moves != 1 {
		t.Fatalf("hover checks=%d total=%d moves=%d", before, checks, moves)
	}
}

func TestHoverObservesPolicyChangeDuringValidation(t *testing.T) {
	st := outlineTestTree()
	allowed := true
	lastAccepted := false
	started := false
	moves := 0
	h := testkit.New(t, func() {
		ui.Watch(func() bool { _ = st.QueryValue(); return started }, func(active, _ bool) {
			if active {
				allowed = false
				st.Invalidate()
			}
		})
		filetree.FileTree(&st, filetree.Options{Height: 260, CanMove: func([]filetree.Item, filetree.Item) bool {
			lastAccepted = allowed
			if !started {
				started = true
				st.Invalidate()
				ui.Flush()
			}
			return lastAccepted
		}, OnAction: func(filetree.FileTreeActionRequest) { moves++ }})
	}, testkit.WithSize(460, 320))
	to := dragFileOver(h, "docs")
	h.Frame()
	if allowed || lastAccepted {
		t.Fatalf("stale hover policy: allowed=%t last accepted=%t", allowed, lastAccepted)
	}
	h.Release(to)
	if moves != 0 {
		t.Fatal("revoked move executed")
	}
}

func TestDropDismissesTargetPath(t *testing.T) {
	st := outlineTestTree()
	escapes := 0
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { escapes++ })
		filetree.FileTree(&st, filetree.Options{Height: 240, OnAction: func(q filetree.FileTreeActionRequest) { st.ResolveAction(q, "") }})
	}, testkit.WithSize(500, 320))
	to := dragFileOver(h, "docs")
	h.Advance(time.Second)
	if h.HasText("/docs") {
		t.Error("unexpected tooltip during drag")
	}
	h.Release(to)
	h.Advance(time.Second)
	if h.HasText("/docs") {
		t.Fatal("destination tooltip survived release")
	}
	h.Key(0, ui.KeyEscape)
	if escapes != 1 {
		t.Error("drop consumed the next Escape")
	}
	to = dragFileOver(h, "docs")
	h.Advance(time.Second)
	h.Release(to)
	h.MoveTo(ui.Point{X: to.X + 1, Y: to.Y})
	if h.HasText("/docs") {
		t.Error("slight pointer movement immediately restored the previous tooltip")
	}
	h.MoveTo(h.MustFind("two.go").Center())
	h.Advance(time.Second)
	if !h.HasText("/src/two.go") {
		t.Fatal("pointer movement did not restore path hints")
	}
}

func TestDragCopyClearsDestinationRow(t *testing.T) {
	st := outlineTestTree()
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{Height: 240, OnAction: func(filetree.FileTreeActionRequest) {}})
	}, testkit.WithSize(500, 320), testkit.WithReduceMotion(true))
	to := dragFileOver(h, "docs")
	left := *h.Image()
	left.Pix = append([]byte(nil), left.Pix...)
	h.MoveTo(ui.Point{X: to.X + 100, Y: to.Y})
	right := h.Image()
	for y := int(to.Y) - 6; y <= int(to.Y)+6; y++ {
		for x := 1; x < 480; x++ {
			if left.RGBAAt(x, y) != right.RGBAAt(x, y) {
				t.Fatal("drag copy moved across the destination row")
			}
		}
	}
}

func TestDropDoesNotHoverReplacementRow(t *testing.T) {
	for _, mode := range []string{"immediate", "delayed", "collapsed"} {
		t.Run(mode, func(t *testing.T) {
			delayed := mode == "delayed"
			var request filetree.FileTreeActionRequest
			st := outlineTestTree()
			src, docs := st.Nodes[0], st.Nodes[1]
			docs.Expanded = mode != "collapsed"
			escapes := 0
			complete := func() {
				moved := src.Children[0]
				moved.Path = "/docs/one.go"
				src.Children = src.Children[1:]
				docs.Children = []*filetree.FileNode{moved}
				st.Invalidate()
				st.ResolveAction(request, "")
				if mode != "collapsed" {
					st.Locate(st.Item(moved), false)
				}
			}
			h := testkit.New(t, func() {
				ui.Shortcut(0, ui.KeyEscape, func() { escapes++ })
				filetree.FileTree(&st, filetree.Options{Height: 240, OnAction: func(q filetree.FileTreeActionRequest) {
					request = q
					if !delayed {
						complete()
					}
				}})
			}, testkit.WithSize(500, 320))
			to := dragFileOver(h, "docs")
			to.X = 200
			h.MoveTo(to)
			if mode != "collapsed" {
				h.Advance(time.Second)
			}
			h.Release(to)
			if request.Request == 0 {
				t.Fatal("missing move request")
			}
			if delayed {
				h.Advance(time.Second)
				complete()
			}
			h.Advance(time.Second)
			if mode == "collapsed" {
				if h.HasText("one.go") {
					t.Fatal("destination expanded before the drop")
				}
			} else {
				if box := h.MustFind("one.go"); to.Y < box.Y || to.Y >= box.Y+box.H {
					t.Fatalf("expected moved row at pointer %v, got %v", to, box)
				}
			}
			if h.HasText("/docs/one.go") {
				t.Error("drop started a new tooltip under a stationary pointer")
			}
			h.Key(0, ui.KeyEscape)
			if escapes != 1 {
				t.Error("replacement row consumed Escape")
			}
			h.MoveTo(h.MustFind("two.go").Center())
			h.Advance(time.Second)
			if !h.HasText("/src/two.go") {
				t.Fatal("path did not return on fresh hover")
			}
		})
	}
}
