package filetree_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
)

type nameEditorFixture struct {
	state    filetree.State
	h        *testkit.Harness
	requests []filetree.FileTreeActionRequest
}

func openNameEditor(t *testing.T, action filetree.FileTreeAction, onMount func(*ui.Context)) *nameEditorFixture {
	t.Helper()
	f := &nameEditorFixture{state: outlineTestTree()}
	f.h = testkit.New(t, func() {
		filetree.FileTree(&f.state, filetree.Options{
			OnAction: func(q filetree.FileTreeActionRequest) { f.requests = append(f.requests, q) },
		})
		if onMount != nil {
			onMount(ui.Current())
		}
	}, testkit.WithSize(500, 400))
	f.h.SetLocale("en")
	clickControl(t, f.h, "src")
	if action == filetree.FileTreeRename {
		f.h.Key(0, ui.KeyF2)
	} else {
		clickControl(t, f.h, "New file")
	}
	f.h.Frame()
	if !f.h.Focused("Name") {
		t.Fatal("editor did not receive focus")
	}
	f.h.Type("draft")
	return f
}

// TestNameEditorCompositionKeys exercises real IME composition guards by
// triggering Compose during KeyDown capture (bypassing Tester's pre-filter so
// the key genuinely enters the component's composition guard).
func TestNameEditorCompositionKeys(t *testing.T) {
	for _, action := range []filetree.FileTreeAction{filetree.FileTreeRename, filetree.FileTreeNewFile} {
		for _, key := range []ui.Key{ui.KeyEnter, ui.KeyEscape} {
			t.Run(string(action)+"/"+fmt.Sprint(key), func(t *testing.T) {
				var f *nameEditorFixture
				armCompose := false
				delivered := false
				f = openNameEditor(t, action, func(c *ui.Context) {
					c.Root().ObserveInput(func(ev ui.InputEvent) {
						if armCompose && ev.Kind == ui.InputKeyDown && ev.Key == key {
							armCompose = false
							delivered = true
							f.h.Compose("ni", 2)
						}
					})
				})
				armCompose = true
				f.h.Key(0, key)
				if !delivered || len(f.requests) != 0 || !f.h.Focused("Name") {
					t.Fatalf("candidate key reached=%t requests=%v editor focused=%t", delivered, f.requests, f.h.Focused("Name"))
				}
				f.h.Type("你")
				f.h.Key(0, key)
				if key == ui.KeyEscape {
					if f.h.HasText("Name") || len(f.requests) != 0 {
						t.Fatal("Escape did not cancel after commit")
					}
				} else if len(f.requests) != 1 || f.requests[0].Name != "draft你" || f.requests[0].Action != action {
					t.Fatalf("Enter after composition: %+v", f.requests)
				}
			})
		}
	}
}

func TestNameEditorConfirmGestureDuringComposition(t *testing.T) {
	for _, phase := range []string{"press", "release"} {
		t.Run(phase, func(t *testing.T) {
			f := openNameEditor(t, filetree.FileTreeRename, nil)
			b, ok := f.h.Find("Confirm")
			if !ok {
				t.Fatal("missing confirm button")
			}
			x, y := b.X+b.W/2, b.Y+b.H/2
			if phase == "press" {
				f.h.Compose("ni", 2)
				pressAt(f.h, x, y)
				f.h.Type("你")
				releaseAt(f.h, x, y)
			} else {
				pressAt(f.h, x, y)
				f.h.Compose("ni", 2)
				releaseAt(f.h, x, y)
				f.h.Type("你")
			}
			if len(f.requests) != 0 || !f.h.Focused("Name") {
				t.Fatalf("candidate click submitted or blurred: requests=%+v", f.requests)
			}
			clickControl(t, f.h, "Confirm")
			if len(f.requests) != 1 || f.requests[0].Name != "draft你" {
				t.Fatalf("fresh confirmation: %+v", f.requests)
			}
		})
	}
}

func TestCreateConfirmPressCannotCrossStateSwap(t *testing.T) {
	a, b := outlineTestTree(), outlineTestTree()
	if !a.Edit(a.Item(a.Nodes[0]), filetree.FileTreeNewFile) || !b.Edit(b.Item(b.Nodes[0]), filetree.FileTreeNewFile) {
		t.Fatal("failed to prepare independent drafts")
	}
	current := ui.NewSignal(&a)
	var names []string
	h := testkit.New(t, func() {
		ui.DynamicOn(current.Get, func(st *filetree.State) {
			filetree.FileTree(st, filetree.Options{
				OnAction: func(q filetree.FileTreeActionRequest) { names = append(names, q.Name) },
			})
		})
	}, testkit.WithSize(500, 400))
	h.SetLocale("en")
	h.Frame()
	h.Type("old")
	btn, ok := h.Find("Confirm")
	if !ok {
		t.Fatal("missing confirm button")
	}
	x, y := btn.X+btn.W/2, btn.Y+btn.H/2
	pressAt(h, x, y)
	current.Set(&b)
	h.Frame()
	h.Frame()
	h.Type("fresh")
	releaseAt(h, x, y)
	if len(names) != 0 {
		t.Fatalf("old press submitted the replacement: %v", names)
	}
	clickControl(t, h, "Confirm")
	if len(names) != 1 || names[0] != "fresh" {
		t.Fatalf("fresh editor lost its identity: %v", names)
	}
}
