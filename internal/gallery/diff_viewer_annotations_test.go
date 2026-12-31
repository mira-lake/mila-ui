package gallery

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestDiffViewerUnifiedCommentTarget(t *testing.T) {
	d := newDiffViewerDemo(8)
	v := d.Views[0]
	tt := newGalleryTester(t, func() { renderDiffViewer(8, d) }, 880, 540)
	mustClick(t, tt, "撤下草稿 · 新版第 11 行")
	mustClick(t, tt, "统一视图")
	row := validationTarget(t, tt, ui.RoleDeletion, "\t\tTimeout: 10,")
	number := ui.Point{X: row.Bounds.X - 14, Y: row.Bounds.Center().Y}
	tt.MoveTo(number)
	tt.ClickAt(number)
	if r, ok := v.SelectedLines(); !ok || r != (editor.DiffLineRange{Side: editor.DiffOld, Start: 10, End: 10}) {
		t.Fatalf("old timeout selected %+v, %t", r, ok)
	}
	if v.OnGutterButton != nil {
		t.Error("unified hover can place the old line's button on the new line")
	}
	mustClick(t, tt, "批注旧版第 11 行")
	tt.Frame()
	tt.Type("why 10?")
	if len(d.Notes) != 1 || d.Notes["0:10"] == nil || d.Notes["0:10"].Get() != "why 10?" {
		t.Fatalf("old timeout draft: %v", d.Notes)
	}
}

func TestDiffViewerCommentRows(t *testing.T) {
	for _, tc := range []struct {
		name, old, new string
		side           editor.DiffSide
		line           int
	}{
		{"old timeout", "", "", editor.DiffOld, 10},
		{"new timeout", "", "", editor.DiffNew, 10},
		{"old enabled", "", "", editor.DiffOld, 15},
		{"new enabled", "", "", editor.DiffNew, 15},
		{"context", "", "", editor.DiffNew, 9},
		{"deleted last", "keep\nremoved", "keep", editor.DiffOld, 1},
		{"deleted file", "gone\nlast\n", "", editor.DiffOld, 1},
		{"added file", "", "first\nlast", editor.DiffNew, 1},
	} {
		for _, layout := range []editor.DiffLayout{editor.DiffSplit, editor.DiffUnified} {
			t.Run(fmt.Sprintf("%s/%d", tc.name, layout), func(t *testing.T) {
				d := newDiffViewerDemo(8)
				v := d.Views[0]
				tt := newGalleryTester(t, func() { renderDiffViewer(8, d) }, 880, 540)
				mustClick(t, tt, "撤下草稿 · 新版第 11 行")
				if tc.old != "" || tc.new != "" {
					v.Old, v.New = editor.NewBuffer(tc.old), editor.NewBuffer(tc.new)
					d.revision.Set(d.revision.Peek() + 1)
					tt.Frame()
				}
				if layout == editor.DiffUnified {
					mustClick(t, tt, "统一视图")
				}
				pane := "新文本"
				if layout == editor.DiffSplit && tc.side == editor.DiffOld {
					pane = "旧文本"
				}
				view := validationTarget(t, tt, ui.RoleTextField, pane).Bounds
				p := ui.Point{X: view.X + 8, Y: view.Y + float32(v.LineTop(tc.side, tc.line)-v.ScrollY()) + 8}
				tt.MoveTo(p)
				if layout == editor.DiffUnified {
					tt.ClickAt(p)
					if r, ok := v.SelectedLines(); !ok || r.Side != tc.side || r.Start != tc.line || r.End != tc.line {
						t.Fatalf("line at %v selected %+v, %t", p, r, ok)
					}
				}
				target := diffNoteLine("zh-Hans", tc.side, tc.line)
				mustClick(t, tt, "批注"+target)
				tt.Frame()
				field := validationTarget(t, tt, ui.RoleTextField, "批注草稿 · "+target)
				if !field.Focused || !tt.HasExactText(target+" · 本地草稿") {
					t.Fatalf("wrong draft header or focus: %+v", field)
				}
				tt.Type("question")
				if len(v.Annotations) != 1 || v.Annotations[0].Side != tc.side || v.Annotations[0].Line != tc.line {
					t.Fatalf("annotations = %+v", v.Annotations)
				}
				tt.Key(0, ui.KeyEscape)
				for range 4 {
					mustClick(t, tt, "统一视图")
				}
				if f := validationTarget(t, tt, ui.RoleTextField, "批注草稿 · "+target); f.Value != "question" {
					t.Fatalf("lost draft: %+v", f)
				}
			})
		}
	}
}

func TestDiffViewerUnifiedSelectionChanges(t *testing.T) {
	d := newDiffViewerDemo(8)
	v := d.Views[0]
	tt := newGalleryTester(t, func() { renderDiffViewer(8, d) }, 880, 540)
	mustClick(t, tt, "撤下草稿 · 新版第 11 行")
	mustClick(t, tt, "统一视图")
	row := validationTarget(t, tt, ui.RoleDeletion, "\t\tTimeout: 10,")
	p := ui.Point{X: row.Bounds.X - 14, Y: row.Bounds.Center().Y}
	noAction := func() {
		t.Helper()
		tt.Frame()
		for _, el := range tt.AccessAll() {
			if el.Role == ui.RoleButton && strings.HasPrefix(el.Name, "批注") {
				t.Fatalf("stale action %q", el.Name)
			}
		}
	}
	noAction()
	tt.ClickAt(p)
	validationTarget(t, tt, ui.RoleButton, "批注旧版第 11 行")
	tt.ClickAt(p)
	noAction()
	tt.Press(ui.Point{X: p.X, Y: p.Y - 20}, 0)
	tt.MoveTo(ui.Point{X: p.X, Y: p.Y - 40})
	tt.Release(ui.Point{X: p.X, Y: p.Y - 40})
	if r, ok := v.SelectedLines(); !ok || r.Start == r.End {
		t.Fatalf("no range: %+v", r)
	}
	noAction()
	tt.ClickAt(p)
	validationTarget(t, tt, ui.RoleButton, "批注旧版第 11 行")
	for _, tool := range []string{"显示行号", "统一视图"} {
		mustClick(t, tt, tool)
		noAction()
		mustClick(t, tt, tool)
		noAction()
		tt.ClickAt(p)
		validationTarget(t, tt, ui.RoleButton, "批注旧版第 11 行")
	}
	mustClick(t, tt, "展开全部上下文")
	view := validationTarget(t, tt, ui.RoleTextField, "新文本").Bounds
	tt.Scroll(view.Center(), 0, -300)
	tt.ClickAt(ui.Point{X: p.X, Y: view.Y + 10})
	validationTarget(t, tt, ui.RoleButton, "批注新版第 1 行")
	mustClick(t, tt, "展开全部上下文")
	noAction()
	mustClick(t, tt, "复制新版本文本")
	if tt.Clipboard() != v.New.String() {
		t.Fatalf("clipboard %q", tt.Clipboard())
	}
	mustClick(t, tt, "下一个差异")
	if len(d.Notes) != 0 {
		t.Fatalf("unexpected drafts after navigation: %v", d.Notes)
	}
}

func TestDiffViewerUnifiedSameNumberDrafts(t *testing.T) {
	d := newDiffViewerDemo(8)
	v := d.Views[0]
	tt := newGalleryTester(t, func() { renderDiffViewer(8, d) }, 880, 540)
	mustClick(t, tt, "撤下草稿 · 新版第 11 行")
	mustClick(t, tt, "统一视图")
	open := func(role ui.AccessRole, body, target string) {
		t.Helper()
		row := validationTarget(t, tt, role, body)
		tt.ClickAt(ui.Point{X: row.Bounds.X - 14, Y: row.Bounds.Center().Y})
		mustClick(t, tt, "批注"+target)
		tt.Frame()
		if !tt.Focused("批注草稿 · " + target) {
			t.Fatalf("missing focus for %s", target)
		}
	}
	open(ui.RoleDeletion, "\t\tTimeout: 10,", "旧版第 11 行")
	tt.Type("why 10?")
	open(ui.RoleInsertion, "\t\tTimeout: 30,", "新版第 11 行")
	tt.Type("why 30?")
	tt.SetLocale("en")
	for target, want := range map[string]string{"Old line 11": "why 10?", "New line 11": "why 30?"} {
		field := validationTarget(t, tt, ui.RoleTextField, "Comment draft · "+target)
		if !tt.HasExactText(target+" · Local draft") || field.Value != want {
			t.Fatalf("wrong field: %+v", field)
		}
	}
	validationTarget(t, tt, ui.RoleButton, "Comment · New line 11")
	mustClick(t, tt, "Unified view")
	mustClick(t, tt, "Unified view")
	tt.SetLocale("zh-Hans")
	open(ui.RoleDeletion, "\t\tTimeout: 10,", "旧版第 11 行")
	if len(v.Annotations) != 2 || d.Notes["0:10"].Get() != "why 10?" {
		t.Fatal("reopening replaced or duplicated draft")
	}
	mustClick(t, tt, "撤下草稿 · 旧版第 11 行")
	mustClick(t, tt, "批注旧版第 11 行")
	tt.Frame()
	tt.Type("again")
	if len(v.Annotations) != 2 || d.Notes["0:10"].Get() != "again" || d.Notes["1:10"].Get() != "why 30?" {
		t.Fatal("drafts not independent")
	}

	view := validationTarget(t, tt, ui.RoleTextField, "新文本").Bounds
	gutter := ui.Point{X: view.X + 20, Y: view.Center().Y}
	tt.Scroll(gutter, 0, 400)
	open(ui.RoleInsertion, "\treturn true", "新版第 16 行")
	tt.Type("why true?")
	tt.Scroll(gutter, 0, -400)
	mustClick(t, tt, "批注草稿 · 旧版第 11 行")
	mustClick(t, tt, "批注新版第 16 行")
	tt.Frame()
	field := validationTarget(t, tt, ui.RoleTextField, "批注草稿 · 新版第 16 行")
	if !field.Focused || field.Value != "why true?" || len(v.Annotations) != 3 {
		t.Fatalf("offscreen draft not restored: %+v", field)
	}
}

func clickDiffNote(t *testing.T, tt *ui.Tester, v *editor.DiffState, side editor.DiffSide, line int) {
	t.Helper()
	pane := "新文本"
	if v.Layout == editor.DiffSplit && side == editor.DiffOld {
		pane = "旧文本"
	}
	view := validationTarget(t, tt, ui.RoleTextField, pane).Bounds
	p := ui.Point{X: view.X + 8, Y: view.Y + float32(v.LineTop(side, line)-v.ScrollY()) + 8}
	tt.MoveTo(p)
	if v.Layout == editor.DiffUnified {
		tt.ClickAt(p)
	}
	mustClick(t, tt, "批注"+diffNoteLine("zh-Hans", side, line))
	tt.Frame()
}

func TestDiffViewerNoteReveal(t *testing.T) {
	t.Run("replacement", func(t *testing.T) {
		d := newDiffViewerDemo(8)
		v := d.Views[0]
		tt := newGalleryTester(t, func() { renderDiffViewer(8, d) }, 880, 540)
		mustClick(t, tt, "统一视图")
		mustClick(t, tt, "展开全部上下文")
		before := v.ScrollY()
		clickDiffNote(t, tt, v, editor.DiffOld, 10)
		if !tt.Focused("批注草稿 · 旧版第 11 行") || v.ScrollY() != before {
			t.Fatalf("opening old line scrolled from %v to %v", before, v.ScrollY())
		}
	})
	for _, layout := range []editor.DiffLayout{editor.DiffUnified, editor.DiffSplit} {
		t.Run(fmt.Sprintf("deletion/%d", layout), func(t *testing.T) {
			d := newDiffViewerDemo(8)
			v := d.Views[0]
			prefix := strings.Repeat("same\n", 10)
			v.Old = editor.NewBuffer(prefix + strings.Repeat("deleted\n", 6) + "end")
			v.New = editor.NewBuffer(prefix + "end")
			d.removeNote("1:10")
			v.ExpandUnchanged = true
			tt := newGalleryTester(t, func() { renderDiffViewer(8, d) }, 880, 540)

			if layout == editor.DiffUnified {
				mustClick(t, tt, "统一视图")
			}
			clickDiffNote(t, tt, v, editor.DiffNew, 9)
			if !tt.Focused("批注草稿 · 新版第 10 行") || v.ScrollY() != 0 {
				t.Fatalf("draft before deleted block scrolled to %v", v.ScrollY())
			}
		})
	}
	t.Run("align across deletion", func(t *testing.T) {
		d := newDiffViewerDemo(8)
		v := d.Views[0]
		tail := strings.Repeat("same\n", 14)
		v.Old = editor.NewBuffer("start\n" + strings.Repeat("deleted\n", 6) + tail)
		v.New = editor.NewBuffer("start\n" + tail)
		d.removeNote("1:10")
		v.ExpandUnchanged = true
		tt := newGalleryTester(t, func() { renderDiffViewer(8, d) }, 880, 540)

		mustClick(t, tt, "统一视图")
		clickDiffNote(t, tt, v, editor.DiffNew, 10)
		if want := v.LineTop(editor.DiffOld, 5); v.ScrollY() != want || !tt.Focused("批注草稿 · 新版第 11 行") {
			t.Fatalf("got %v, want first whole deleted line at %v", v.ScrollY(), want)
		}
	})
}

func TestDiffViewerNoteUnmount(t *testing.T) {
	for _, op := range []string{"scroll", "collapse", "return"} {
		t.Run(op, func(t *testing.T) {
			d := newDiffViewerDemo(8)
			v := d.Views[0]
			tt := newGalleryTester(t, func() { renderDiffViewer(8, d) }, 880, 540)
			mustClick(t, tt, "展开全部上下文")
			// Expansion keeps the visible change in place. Scroll back to the first line.
			view := validationTarget(t, tt, ui.RoleTextField, "新文本").Bounds
			tt.Scroll(view.Center(), 0, -300)
			clickDiffNote(t, tt, v, editor.DiffNew, 0)
			tt.Type("first")
			view = validationTarget(t, tt, ui.RoleTextField, "新文本").Bounds
			if op == "collapse" {
				mustClick(t, tt, "展开全部上下文")
			} else {
				tt.Scroll(ui.Point{X: view.X + 22, Y: view.Center().Y}, 0, 300)
			}
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleTextField, "批注草稿 · 新版第 1 行"); ok {
				t.Fatal("first draft still mounted")
			}
			if op == "return" {
				tt.Scroll(ui.Point{X: view.X + 22, Y: view.Center().Y}, 0, -300)
				tt.Frame()
				if first := validationTarget(t, tt, ui.RoleTextField, "批注草稿 · 新版第 1 行"); first.Focused {
					t.Fatal("scrolling back unexpectedly resumed the draft")
				}
				return
			}
			clickDiffNote(t, tt, v, editor.DiffNew, 10)
			tt.Type("second")
			if d.Notes["1:10"].Get() != "second" || d.Notes["1:0"].Get() != "first" {
				t.Fatal("unmounted draft blocked editing another draft")
			}
		})
	}
}
