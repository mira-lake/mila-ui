package filetree_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
)

type nameEditorFixture struct {
	state    filetree.State
	tt       *ui.Tester
	after    func(*ui.Context)
	requests []filetree.FileTreeActionRequest
}

func openNameEditor(t *testing.T, action filetree.FileTreeAction) *nameEditorFixture {
	t.Helper()
	f := &nameEditorFixture{state: outlineTestTree()}
	f.tt = ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &f.state, filetree.Options{
			OnAction: func(q filetree.FileTreeActionRequest) { f.requests = append(f.requests, q) },
		})
		if f.after != nil {
			f.after(c)
		}
	}, 500, 400)
	f.tt.SetLocale("en")
	clickFileControl(t, f.tt, "src")
	if action == filetree.FileTreeRename {
		f.tt.Key(0, ui.KeyF2)
	} else {
		clickFileControl(t, f.tt, "New file")
	}
	if !f.tt.Focused("Name") {
		t.Fatal("editor did not receive focus")
	}
	f.tt.Type("draft")
	return f
}

// Deliver the events to the same built editor before the next construction pass.
func (f *nameEditorFixture) batch(t *testing.T, events ...func()) {
	t.Helper()
	delivered := 0
	f.after = func(c *ui.Context) {
		f.after = nil
		for _, event := range events {
			c.WriteClipboardThen("", func(err error) {
				if err != nil {
					t.Fatal(err)
				}
				delivered++
				event()
			})
		}
	}
	f.tt.Frame()
	if delivered != len(events) {
		t.Fatalf("delivered %d events", delivered)
	}
}

func TestNameEditorCompositionKeys(t *testing.T) {
	for _, action := range []filetree.FileTreeAction{filetree.FileTreeRename, filetree.FileTreeNewFile} {
		for _, key := range []ui.Key{ui.KeyEnter, ui.KeyEscape} {
			t.Run(string(action)+"/"+fmt.Sprint(key), func(t *testing.T) {
				f := openNameEditor(t, action)
				sent, delivered := false, false
				// Mark the text after the platform has delivered the candidate key.
				f.after = func(c *ui.Context) {
					c.Root().ObserveInput(func(ev ui.InputEvent) {
						if ev.Kind == ui.InputKeyDown && ev.Key == key {
							delivered = true
							f.tt.Compose("ni", 2)
						}
					}).DrawOver(func(*ui.Painter, ui.Rect) {
						if !sent {
							sent = true
							f.tt.Key(0, key)
						}
					})
				}
				f.tt.Frame()
				f.after = nil
				f.tt.Frame()
				if !delivered || len(f.requests) != 0 || !f.tt.Focused("Name") {
					t.Fatalf("candidate key reached=%t requests=%v editor focused=%t", delivered, f.requests, f.tt.Focused("Name"))
				}
				f.batch(t, func() { f.tt.Type("你") }, func() { f.tt.Key(0, key) })
				if key == ui.KeyEscape {
					if f.tt.HasText("Name") || len(f.requests) != 0 {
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
			f := openNameEditor(t, filetree.FileTreeRename)
			b, ok := f.tt.Find("Confirm")
			if !ok {
				t.Fatal("missing confirm button")
			}
			x, y := b.X+b.W/2, b.Y+b.H/2
			if phase == "press" {
				f.batch(t, func() { f.tt.Compose("ni", 2) }, func() { f.tt.Press(x, y) })
				f.batch(t, func() { f.tt.Type("你") }, func() { f.tt.Release(x, y) })
			} else {
				f.tt.Press(x, y)
				f.batch(t, func() { f.tt.Compose("ni", 2) }, func() { f.tt.Release(x, y) }, func() { f.tt.Type("你") })
			}
			if len(f.requests) != 0 || !f.tt.Focused("Name") {
				t.Fatalf("candidate click submitted or blurred: requests=%+v", f.requests)
			}
			clickFileControl(t, f.tt, "Confirm")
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
	current := &a
	var names []string
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, current, filetree.Options{
			OnAction: func(q filetree.FileTreeActionRequest) { names = append(names, q.Name) },
		})
	}, 500, 400)
	tt.SetLocale("en")
	tt.Type("old")
	button, ok := tt.Find("Confirm")
	if !ok {
		t.Fatal("missing confirm button")
	}
	x, y := button.X+button.W/2, button.Y+button.H/2
	tt.Press(x, y)
	current = &b
	tt.Frame()
	tt.Type("fresh")
	tt.Release(x, y)
	if len(names) != 0 {
		t.Fatalf("old press submitted the replacement: %v", names)
	}
	clickFileControl(t, tt, "Confirm")
	if len(names) != 1 || names[0] != "fresh" {
		t.Fatalf("fresh editor lost its identity: %v", names)
	}
}
