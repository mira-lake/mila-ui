package changespanel_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func gutterPoint(t *testing.T, tt *ui.Tester, line string) ui.Point {
	t.Helper()
	r, ok := tt.AccessNamed(line)
	if !ok || r.Bounds.H <= 0 {
		t.Fatalf("missing %s", line)
	}
	return ui.Point{X: r.Bounds.X - 12, Y: r.Bounds.Center().Y}
}

func TestGutterSelectionKeepsLine(t *testing.T) {
	for _, mode := range []string{"top", "sticky", "short"} {
		t.Run(mode, func(t *testing.T) {
			text := "one\ntwo\nthree\nfour\nfive\nsix\nseven"
			if mode != "short" {
				text += "\n" + strings.Repeat("more\n", 45)
			}
			st := &changespanel.State{}
			data := &changespanel.Data{Files: []changespanel.File{{Path: "a.go", NewText: text}}}
			st.ExpandAll(data.Files)
			tt, _ := reviewPanel(t, st, data, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{
				OnAttachToChat: func(changespanel.SelectionRef) {}, OnAddNote: func(changespanel.ReviewNote) {},
			})
			if mode == "sticky" {
				st.Scroll.ScrollTo(0, 60)
				tt.Frame()
			}
			p, q := gutterPoint(t, tt, "five"), gutterPoint(t, tt, "seven")
			check := func(want string) {
				t.Helper()
				tt.Frame()
				if got := gutterPoint(t, tt, "five"); got != p {
					t.Errorf("line moved from %v to %v", p, got)
				}
				_, viewed := tt.AccessByRole(ui.RoleToggleButton, "Mark as viewed: a.go")
				clear, active := tt.AccessByRole(ui.RoleButton, "Clear line selection")
				if viewed != (want == "") || active == viewed || active && (!tt.HasExactText(want) || clear.Bounds.H == 0) {
					t.Fatalf("want %q, viewed=%v clear=%v got %v", want, viewed, clear.Bounds, tt.Texts())
				}
			}
			tt.ClickAt(p)
			check("L5")
			tt.ClickAt(p)
			check("")
			tt.ClickAt(p)
			tt.ClickCount(p, 2)
			check("")
			tt.Press(p, 0)
			check("L5")
			first, _ := tt.AccessByRole(ui.RoleButton, "Add note")
			tt.MoveTo(ui.Point{X: p.X, Y: (p.Y + q.Y) / 2})
			check("L5–L6")
			tt.MoveTo(q)
			tt.Frame()
			tt.Release(q)
			check("L5–L7")
			if last, _ := tt.AccessByRole(ui.RoleButton, "Add note"); last.ID != first.ID {
				t.Errorf("drag replaced the action button %v -> %v", first.ID, last.ID)
			}
			if mode == "short" {
				if err := tt.Focus("Add note"); err != nil {
					t.Fatal(err)
				}
				tt.Key(0, ui.KeyTab)
				tt.Frame()
				if !tt.Focused("Clear line selection") {
					t.Fatal("Tab missed clear")
				}
				tt.Key(0, ui.KeyEnter)
			} else {
				clickCenter(t, tt, ui.RoleButton, "Clear line selection")
			}
			check("")
			target := "New text"
			if mode == "short" {
				target = "a.go"
			}
			if !tt.Focused(target) {
				t.Fatalf("wanted focus on %q after clearing", target)
			}
		})
	}
}

func TestSelectionEnterHandoff(t *testing.T) {
	for _, action := range []string{"Clear line selection", "Attach to chat"} {
		t.Run(action, func(t *testing.T) {
			st := &changespanel.State{}
			data := &changespanel.Data{Files: []changespanel.File{{Path: "a.go", NewText: "one"}}}
			st.ExpandAll(data.Files)
			tt, _ := reviewPanel(t, st, data, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{OnAttachToChat: func(changespanel.SelectionRef) {}})
			tt.ClickAt(gutterPoint(t, tt, "one"))
			if err := tt.Focus(action); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			tt.KeyRepeat(0, ui.KeyEnter)
			tt.Frame()
			if !tt.Focused("a.go") || !st.IsExpanded("a.go") {
				t.Fatal("held Enter collapsed the file")
			}
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if st.IsExpanded("a.go") {
				t.Fatal("fresh Enter did not collapse the file")
			}
		})
	}
}

func TestNarrowSelectionActions(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		st := &changespanel.State{}
		data := &changespanel.Data{Files: []changespanel.File{{Path: "internal/review/very_long_keyboard_test.go", NewText: "one\ntwo\nthree"}}}
		st.ExpandAll(data.Files)
		var attached changespanel.SelectionRef
		tt, _ := reviewPanel(t, st, data, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{
			OnAttachToChat: func(r changespanel.SelectionRef) { attached = r },
			OnAddNote:      func(changespanel.ReviewNote) {},
		})
		tt.SetDirection(dir)
		for _, w := range []float32{220, 240, 260, 280, 300, 320, 340, 360} {
			tt.Resize(w, 480)
			tt.Frame()
			tt.Frame()
			for _, action := range []string{"Clear line selection", "Attach to chat", "Add note"} {
				attached = changespanel.SelectionRef{}
				tt.ClickAt(gutterPoint(t, tt, "two"))
				btn, ok := tt.AccessByRole(ui.RoleButton, action)
				// Clipping computes the width by subtracting fractional endpoints.
				if !ok || btn.Bounds.W < 20 || btn.Bounds.H < 20 || btn.Bounds.W+0.01 < btn.UnclippedBounds.W || btn.Bounds.H < btn.UnclippedBounds.H {
					t.Fatalf("dir=%v width=%v %s bounds=%v full=%v", dir, w, action, btn.Bounds, btn.UnclippedBounds)
				}
				tt.ClickAt(btn.Bounds.Center())
				if _, active := tt.AccessByRole(ui.RoleButton, "Clear line selection"); active {
					t.Fatalf("dir=%v w=%v missed %s at %v", dir, w, action, btn.Bounds)
				}
				if action == "Attach to chat" && attached.StartLine != 2 {
					t.Fatal("missed attach")
				}
				if action == "Add note" {
					tt.Frame()
					if _, ok := tt.AccessByRole(ui.RoleTextField, "Add note"); !ok {
						t.Fatal("missed add note")
					}
					tt.Key(0, ui.KeyEscape)
					tt.Frame()
					tt.Frame()
				}
			}
		}
	}
}
