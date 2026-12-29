package composer_test

import (
	"strings"
	"testing"

	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func sessionRef(id string, offset int) composer.Reference {
	return composer.Reference{ID: id, Token: "@x", Trigger: composer.TriggerMention, Label: id, RuneStart: offset, RuneEnd: offset + 2, Meta: map[string]string{"source": id}}
}

func TestCompletionSessionCut(t *testing.T) {
	for _, mode := range []string{"first", "last", "menu", "retype", "undo"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			f.state.ReplaceDraftWithReferences("@x @x ", []composer.Reference{sessionRef("Alpha", 0), sessionRef("Beta", 3)})
			f.publish()
			click(t, f.Harness, "Message composer")
			want := "Beta"
			switch mode {
			case "first", "menu":
				f.editor.SetTextSelection(0, 5)
			case "last":
				f.editor.SetTextSelection(5, 10)
				want = "Alpha"
			default:
				f.Key(ui.Cmd, ui.KeyA)
			}
			if mode == "menu" {
				if err := f.RightClick("Message composer"); err != nil {
					t.Fatal(err)
				}
				f.editor.SetTextSelection(0, 5)
				if err := f.ChooseMenuItem("Cut"); err != nil {
					t.Fatal(err)
				}
			} else {
				f.Key(ui.Cmd, ui.KeyX)
			}
			f.Frame()
			switch mode {
			case "retype":
				f.Type("@x @x ")
				if got := f.state.References(); len(got) != 0 {
					t.Fatalf("retyped text inherited %+v", got)
				}
			case "undo":
				f.Key(ui.Cmd, ui.KeyZ)
				if got := f.state.References(); len(got) != 2 || got[0].ID != "Alpha" || got[1].ID != "Beta" {
					t.Fatalf("undo refs %+v", got)
				}
			default:
				if got := f.state.References(); f.state.Text != "@x " || len(got) != 1 || got[0].ID != want || got[0].Meta["source"] != want {
					t.Fatalf("text=%q refs=%+v", f.state.Text, got)
				}
			}
		})
	}
}

func TestCompletionSessionHover(t *testing.T) {
	f := newCompletionInputTest(t)
	f.state.ReplaceDraftWithReferences("@x ", []composer.Reference{sessionRef("Alpha", 0)})
	f.publish()
	f.Frame()
	r := f.editor.Bounds()
	f.MoveTo(ui.Point{X: r.X + 3, Y: r.Y + 10})
	f.Frame()
	if _, ok := f.AccessByRole(ui.RoleTooltip, "Alpha"); !ok {
		t.Fatal("no tooltip")
	}
	f.state.ReplaceDraftWithReferences("prefix prefix prefix @x ", []composer.Reference{sessionRef("Beta", 21)})
	f.Frame()
	f.Frame()
	if _, ok := f.AccessByRole(ui.RoleTooltip, "Beta"); ok {
		t.Error("hover moved to another target")
	}
}

func TestCompletionSessionRemount(t *testing.T) {
	f := newCompletionInputTest(t)
	f.state.ReplaceDraft("example")
	f.publish()
	f.remount()
	f.editor.SetTextSelection(1, 4)
	if a, z := f.state.TextSelection(); a != 1 || z != 4 {
		t.Fatalf("selection [%d,%d)", a, z)
	}
	f.state.SetLineBounds(4, 6)
	f.Frame()
	f.Frame()
	if f.editor.Bounds().H < 60 {
		t.Fatalf("line bounds ignored %+v", f.editor.Bounds())
	}
}

func BenchmarkCompletionSessionEdit(b *testing.B) {
	for _, mode := range []string{"long", "many"} {
		b.Run(mode, func(b *testing.B) {
			var st composer.State
			defer st.Close()
			refs := []composer.Reference{sessionRef("a", 0)}
			text := "@x " + strings.Repeat("abcd\n", 20000)
			if mode == "many" {
				refs = make([]composer.Reference, 1000)
				for i := range refs {
					refs[i] = sessionRef("a", 3*i)
				}
				text = strings.Repeat("@x ", len(refs)) + strings.Repeat("a", 256)
			}
			st.ReplaceDraftWithReferences(text, refs)
			h := testkit.NewToolbar(b, 680, 500, false, func() { composer.Composer(&st, composer.Options{}) })
			h.MustClick("Message composer")
			h.Key(ui.Cmd, ui.KeyEnd)
			b.ReportAllocs()
			for b.Loop() {
				h.Type("x")
				h.Key(0, ui.KeyBackspace)
			}
		})
	}
}

func TestCompletionSessionDragReadOnly(t *testing.T) {
	var st composer.State
	t.Cleanup(st.Close)
	ro := ui.NewSignal(false)
	tree := filetree.State{Nodes: []*filetree.FileNode{{ID: "file", Name: "main.go", Path: "main.go"}}}
	h := testkit.NewToolbar(t, 720, 360, false, func() {
		ui.Row().Style(style.Width(style.Fill)).Children(func() {
			ui.Column().Style(style.Width(200)).Children(func() {
				filetree.FileTree(&tree, filetree.Options{Height: 180, ReadOnly: prop.True, AllowExternalDrag: prop.True})
			})
			ui.Column().Style(style.Grow(1)).Children(func() { composer.Composer(&st, composer.Options{ReadOnly: ro.Get}) })
		})
	})
	h.SetLocale("en")
	h.Frame()
	r := h.MustFind("main.go")
	ed := h.MustFind("Message composer")
	p := ui.Point{X: ed.X + ed.W/2, Y: ed.Y + ed.H/2}
	h.Press(ui.Point{X: r.X + 30, Y: r.Y + r.H/2}, 0)
	h.MoveTo(ui.Point{X: r.X + 48, Y: r.Y + r.H/2})
	h.MoveTo(p)
	h.Frame()
	const label = "Drop to insert @ file references"
	if _, ok := h.Find(label); !ok {
		t.Fatal("no drop prompt")
	}
	ro.Set(true)
	h.Frame()
	h.Frame()
	if _, ok := h.Find(label); ok {
		t.Error("drop prompt still shown")
	}
	h.Release(p)
	ro.Set(false)
	h.Frame()
	if _, ok := h.Find(label); ok || st.Text != "" {
		t.Errorf("prompt=%t text=%q", ok, st.Text)
	}
}

func TestAnchorTip(t *testing.T) {
	f := newCompletionInputTest(t)
	insertFileAndPaste(t, f)
	f.remount()
	r, _ := f.Find("Message composer")
	for x := r.X + 4; x < r.X+52; x += 8 {
		f.MoveTo(ui.Point{X: x, Y: r.Y + 10})
		f.Frame()
		if _, ok := f.AccessByRole(ui.RoleTooltip, "[File] · notes.txt"); ok {
			return
		}
	}
	t.Fatalf("missing file hint: %q", f.Texts())
}
