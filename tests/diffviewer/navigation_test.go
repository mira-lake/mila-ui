package diffviewer_test

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
)

func TestDiffViewerGoToLineRevealsOnlyTargetGap(t *testing.T) {
	var rows strings.Builder
	for i := 1; i <= 90; i++ {
		fmt.Fprintf(&rows, "line %d\n", i)
	}
	source := rows.String()
	changed := strings.NewReplacer("line 11\n", "first\n", "line 51\n", "second\n").Replace(source)
	for _, tc := range []struct {
		name   string
		layout editor.DiffLayout
		side   editor.DiffSide
		edit   bool
	}{
		{"unified", editor.DiffUnified, editor.DiffNew, false},
		{"left", editor.DiffSplit, editor.DiffOld, true},
		{"right", editor.DiffSplit, editor.DiffNew, true},
		{"read-only", editor.DiffSplit, editor.DiffNew, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := editor.DiffState{Old: editor.NewBuffer(source), New: editor.NewBuffer(changed), Layout: tc.layout, Editable: tc.edit}
			tt := tester(t, func() {
				diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 200})
			}, 720, 420)
			tt.SetLocale("en")
			name := "New text"
			if tc.side == editor.DiffOld {
				name = "Old text"
			}
			if err := tt.Focus(name); err != nil {
				t.Fatal(err)
			}
			jump := func(n int) {
				t.Helper()
				tt.Key(ui.Ctrl, ui.KeyG)
				tt.Type(strconv.Itoa(n))
				tt.Key(0, ui.KeyEnter)
				for range 3 {
					if tt.FrameRequested() {
						tt.Frame()
					}
				}
				if d.ActiveSide() != tc.side || d.CursorPos() != (editor.Pos{Line: n - 1}) || !tt.Focused(name) {
					t.Fatalf("jump to %d: side %v, cursor %+v, focus %t", n, d.ActiveSide(), d.CursorPos(), tt.Focused(name))
				}
				y := d.LineTop(tc.side, n-1) - d.ScrollY()
				bottom := d.LineTop(tc.side, n) - d.ScrollY()
				if y < 0 || bottom <= y || bottom > d.ViewportHeight() || d.ExpandUnchanged {
					t.Fatalf("line %d at %g..%g in %g, expanded all %v", n, y, bottom, d.ViewportHeight(), d.ExpandUnchanged)
				}
			}
			jump(12)
			tt.Key(ui.Ctrl, ui.KeyG)
			tt.Type("3")
			tt.Key(0, ui.KeyEscape)
			if d.Expanded() || d.CursorPos().Line != 11 {
				t.Fatal("preview or cancellation changed folded context or caret")
			}
			jump(3)
			if d.LineTop(tc.side, 29) != d.LineTop(tc.side, 30) {
				t.Fatal("unrelated gap expanded")
			}
			tt.Type("Z")
			if tc.edit && tc.side == editor.DiffNew {
				if d.New.Line(2) != "Zline 3" || len(d.Hunks()) != 3 {
					t.Fatalf("edit did not update the target and comparison: %q, %+v", d.New.Line(2), d.Hunks())
				}
				tt.Key(ui.Cmd, ui.KeyZ)
			}
			if d.Old.String() != source || d.New.String() != changed {
				t.Fatal("read-only edit or failed undo")
			}
			jump(12)
			jump(80)
			jump(30)
			jump(3)
		})
	}
}

func TestDiffViewerFindBarKeepsCurrentMatchVisible(t *testing.T) {
	const source = "package config\n\ntype Options struct {\n\tName string\n\tTimeout int\n}\n\nfunc Default() Options {\n\treturn Options{}\n}\n"
	text := source + strings.Repeat("more\n", 40)
	d := editor.DiffState{Old: editor.NewBuffer(text), New: editor.NewBuffer(text), NoCaretFind: true, KeepScrollbars: true}
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 200})
	}, 634, 420)
	tt.SetLocale("en")
	height := d.ViewportHeight()
	if err := tt.Click("Find in code"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Options")
	check := func(match int) {
		t.Helper()
		tt.Frame()
		name, side := "New text", editor.DiffNew
		if match <= 3 {
			name, side = "Old text", editor.DiffOld
		}
		field, ok := tt.AccessByRole(ui.RoleTextField, name)
		panel, hasBar := tt.AccessByRole(ui.RoleToolbar, "Find in code")
		if !ok || !hasBar || !tt.Focused("Find text") || !tt.HasText(fmt.Sprintf("%d of 6", match)) {
			t.Fatalf("match %d: field %+v, panel %+v, texts %v", match, field, panel, tt.Texts())
		}
		left, _ := tt.AccessByRole(ui.RoleTextField, "Old text")
		right, _ := tt.AccessByRole(ui.RoleTextField, "New text")
		if panel.Bounds.X != left.Bounds.X || panel.Bounds.X+panel.Bounds.W != right.Bounds.X+right.Bounds.W {
			t.Fatalf("panel %+v no longer spans the panes %+v and %+v", panel.Bounds, left.Bounds, right.Bounds)
		}
		line := []int{2, 7, 8}[(match-1)%3]
		top, bottom := d.LineTop(side, line)-d.ScrollY(), d.LineTop(side, line+1)-d.ScrollY()
		row := ui.Rect{X: field.Bounds.X, Y: field.Bounds.Y + float32(top), W: field.Bounds.W, H: float32(bottom - top)}
		if row.Empty() || row.Intersect(field.Bounds) != row || !row.Intersect(panel.Bounds).Empty() {
			t.Fatalf("match %d at %+v, pane %+v, panel %+v", match, row, field.Bounds, panel.Bounds)
		}
	}
	check(4)
	tt.Key(0, ui.KeyEnter)
	check(5)
	tt.Key(ui.Shift, ui.KeyEnter)
	check(4)
	tt.Resize(360, 420)
	tt.Frame()
	check(4)
	tt.Resize(880, 430)
	check(4)
	if ui.Cmd == ui.Super {
		tt.Key(ui.Cmd|ui.Shift, ui.KeyG)
	} else {
		tt.Key(ui.Shift, ui.KeyF3)
	}
	check(3)
	tt.Resize(634, 420)
	check(3)
	if err := tt.Click("Next match"); err != nil {
		t.Fatal(err)
	}
	check(4)
	d.SetScrollY(320)
	tt.Frame()
	tt.Frame()
	if d.ScrollY() != 320 || tt.FrameRequested() {
		t.Fatalf("manual scroll changed or idle frame requested: %g, %v", d.ScrollY(), tt.FrameRequested())
	}
	tt.Key(0, ui.KeyEnter)
	check(5)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if d.BarOpen() || !tt.Focused("New text") || d.ViewportHeight() != height {
		t.Fatalf("close left focus or viewport changed: focused=%t height=%g", tt.Focused("New text"), d.ViewportHeight())
	}
}

func TestDiffViewerGoToLineUsesPlacedSeparator(t *testing.T) {
	var lines strings.Builder
	for n := 1; n <= 110; n++ {
		fmt.Fprintf(&lines, "row %d\n", n)
	}
	old := lines.String()
	newText := strings.NewReplacer("row 11\n", "new\nextra\n", "row 22\n", "next\n", "row 33\n", "last\n", "row 60\n", "later\n").Replace(old)
	for _, side := range []editor.DiffSide{editor.DiffOld, editor.DiffNew} {
		t.Run(fmt.Sprint(side), func(t *testing.T) {
			d := editor.DiffState{Old: editor.NewBuffer(old), New: editor.NewBuffer(newText), ContextLines: 1, Connectors: true, RenderSeparator: editor.DefaultSeparator}
			tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 220}) }, 770, 400)
			tt.SetLocale("en")
			focus, line := "Old text", 14
			if side == editor.DiffNew {
				focus, line = "New text", 15
			}
			if err := tt.Focus(focus); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Ctrl, ui.KeyG)
			tt.Type(strconv.Itoa(line + 1))
			// Move the model without presenting another frame. The previous
			// frame's first separator is exactly at the new scroll origin.
			d.SetScrollY(d.LineTop(side, line))
			tt.Key(0, ui.KeyEnter)
			top, bottom := d.LineTop(side, line)-d.ScrollY(), d.LineTop(side, line+1)-d.ScrollY()
			if d.LineTop(side, 1) != d.LineTop(side, 2) || top < 0 || bottom <= top || bottom > d.ViewportHeight() || d.CursorPos().Line != line {
				t.Fatalf("first gap %g..%g, wanted row %d at %g..%g in %g", d.LineTop(side, 1), d.LineTop(side, 2), line, top, bottom, d.ViewportHeight())
			}
		})
	}
}

func TestDiffViewerGoToLineDoesNotOverrideLaterInput(t *testing.T) {
	for _, action := range []string{"wheel", "find", "another jump", "hidden", "buffer change", "new position"} {
		t.Run(action, func(t *testing.T) {
			text := strings.Repeat("x\n", 30)
			d := editor.DiffState{
				Old:         editor.NewBuffer(strings.Repeat("before\n"+text, 6)),
				New:         editor.NewBuffer(strings.Repeat("after\n"+text, 6)),
				NoCaretFind: true,
			}
			tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 140}) }, 680, 350)
			tt.SetLocale("en")
			focusNativeCode(t, tt, "New text")
			tt.Key(ui.Ctrl, ui.KeyG)
			tt.Type("145")
			tt.Key(0, ui.KeyEnter)
			if d.ScrollY() == 0 || d.CursorPos().Line != 144 {
				t.Fatal("destination was not scrolled into view")
			}
			want := d.ScrollY()
			switch action {
			case "wheel":
				old, _ := tt.AccessByRole(ui.RoleTextField, "Old text")
				tt.Wheel(ui.Point{X: old.Bounds.X + 20, Y: old.Bounds.Y + 32}, 0, -2000, true, 0)
				want = 0
			case "find":
				tt.Key(ui.Cmd, ui.KeyF)
			case "another jump":
				tt.Key(ui.Ctrl, ui.KeyG)
			case "hidden":
				tt.SetWindowHidden(true)
			case "buffer change":
				d.Old.Set(d.Old.String() + "end\n")
			default:
				d.SetScrollY(0)
				want = 0
			}
			tt.Frame()
			tt.Frame()
			if d.ScrollY() != want || action == "find" && !tt.Focused("Find text") || action == "another jump" && !tt.Focused("Go to line") {
				t.Fatalf("position %g after %s, wanted %g", d.ScrollY(), action, want)
			}
		})
	}
}
