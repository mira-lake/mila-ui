package diffviewer_test

import (
	"fmt"
	"math"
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

func TestDiffViewerEditKeepsEditingLineInPlaceWhenContextExpands(t *testing.T) {
	oldSrc := "package config\n\ntype Options struct {\n\tName string\n\tTimeout int\n}\n\nfunc Default() Options {\n\treturn Options{\n\t\tName: \"preview\",\n\t\tTimeout: 10,\n\t}\n}\n\nfunc Enabled() bool {\n\treturn false\n}\n"
	newSrc := strings.ReplaceAll(strings.ReplaceAll(oldSrc, "Timeout: 10", "Timeout: 30"), "return false", "return true")
	d := editor.DiffState{
		Old:            editor.NewBuffer(oldSrc),
		New:            editor.NewBuffer(newSrc),
		Editable:       true,
		KeepScrollbars: true,
	}
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 204})
	}, 880, 400)
	tt.SetLocale("en")
	tt.Frame()

	pane, ok := tt.AccessByRole(ui.RoleTextField, "New text")
	if !ok {
		t.Fatal("missing New text pane")
	}
	// Click directly on line 10 (0-based line 9: Name: "preview",) and move to line end.
	line9Y := pane.Bounds.Y + float32(d.LineTop(editor.DiffNew, 9)-d.ScrollY()) + 8
	tt.ClickAt(ui.Point{X: pane.Bounds.X + 120, Y: line9Y})
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if got := d.CursorPos(); got.Line != 9 {
		t.Fatalf("expected caret on line 9, got %+v", got)
	}

	beforeCaret, caretOK := tt.TextCaret()
	if !caretOK {
		t.Fatal("missing active caret before edit")
	}
	beforeOffset := d.LineTop(editor.DiffNew, 9) - d.ScrollY()
	beforeTop := d.LineTop(editor.DiffNew, 9)

	// Type triggers a single presented frame; verify immediately before any
	// follow-up frame that neither the caret nor the line jumped for a frame.
	tt.Type(" // x")
	if !strings.HasSuffix(d.New.Line(9), " // x") {
		t.Fatalf("edit did not apply to line 9: %q", d.New.Line(9))
	}
	afterTop := d.LineTop(editor.DiffNew, 9)
	if afterTop <= beforeTop {
		t.Fatalf("expected collapsed context above line 9 to expand: lineTop %.1f -> %.1f", beforeTop, afterTop)
	}
	afterCaret, caretOK := tt.TextCaret()
	if !caretOK {
		t.Fatal("missing active caret immediately after edit")
	}
	if dy := afterCaret.Y - beforeCaret.Y; dy < -0.5 || dy > 0.5 {
		t.Fatalf("editing line 9 jumped caret on the presented frame: caretY %.1f -> %.1f (scrollY=%.1f)", beforeCaret.Y, afterCaret.Y, d.ScrollY())
	}
	afterOffset := afterTop - d.ScrollY()
	if diff := afterOffset - beforeOffset; diff < -0.5 || diff > 0.5 {
		t.Fatalf("editing line 9 jumped vertically on screen: offset %.1f -> %.1f (scrollY=%.1f)", beforeOffset, afterOffset, d.ScrollY())
	}
	if tt.FrameRequested() {
		t.Fatal("scroll compensation requested an extra follow-up frame instead of settling in-frame")
	}

	// Undo collapses the line above and must keep the caret at the exact same Y
	// on the very first presented frame.
	d.Run(editor.Undo)
	tt.Frame()
	undoCaret, caretOK := tt.TextCaret()
	if !caretOK {
		t.Fatal("missing active caret immediately after undo")
	}
	if dy := undoCaret.Y - beforeCaret.Y; dy < -0.5 || dy > 0.5 {
		t.Fatalf("undoing line 9 jumped caret on the presented frame: caretY %.1f -> %.1f (scrollY=%.1f)", beforeCaret.Y, undoCaret.Y, d.ScrollY())
	}
	undoOffset := d.LineTop(editor.DiffNew, 9) - d.ScrollY()
	if diff := undoOffset - beforeOffset; diff < -0.5 || diff > 0.5 {
		t.Fatalf("undoing line 9 shifted vertical offset: %.1f -> %.1f (scrollY=%.1f)", beforeOffset, undoOffset, d.ScrollY())
	}
	if tt.FrameRequested() {
		t.Fatal("undo compensation requested an extra follow-up frame")
	}

	// Redo re-expands the line above and must also settle on the first frame.
	d.Run(editor.Redo)
	tt.Frame()
	redoCaret, caretOK := tt.TextCaret()
	if !caretOK {
		t.Fatal("missing active caret immediately after redo")
	}
	if dy := redoCaret.Y - beforeCaret.Y; dy < -0.5 || dy > 0.5 {
		t.Fatalf("redoing line 9 jumped caret on the presented frame: caretY %.1f -> %.1f (scrollY=%.1f)", beforeCaret.Y, redoCaret.Y, d.ScrollY())
	}
	redoOffset := d.LineTop(editor.DiffNew, 9) - d.ScrollY()
	if diff := redoOffset - beforeOffset; diff < -0.5 || diff > 0.5 {
		t.Fatalf("redoing line 9 shifted vertical offset: %.1f -> %.1f (scrollY=%.1f)", beforeOffset, redoOffset, d.ScrollY())
	}
	if tt.FrameRequested() {
		t.Fatal("redo compensation requested an extra follow-up frame")
	}
}

func TestDiffViewerEditBottomMarginRespectsNativeReveal(t *testing.T) {
	var b strings.Builder
	for i := 1; i <= 40; i++ {
		fmt.Fprintf(&b, "line %02d value\n", i)
	}
	oldSrc := b.String()
	// Hunks at lines 3, 9, and 26 keep lines 1..12 visible (giving scroll room above),
	// collapse lines 13..22 into a separator above line 25 (0-based 24), and leave
	// lines 27..40 below so native doReveal can maintain its 3-line bottom margin.
	newSrc := strings.Replace(oldSrc, "line 03 value\n", "line 03 changed\n", 1)
	newSrc = strings.Replace(newSrc, "line 09 value\n", "line 09 changed\n", 1)
	newSrc = strings.Replace(newSrc, "line 26 value\n", "line 26 changed\n", 1)
	d := editor.DiffState{
		Old:            editor.NewBuffer(oldSrc),
		New:            editor.NewBuffer(newSrc),
		Layout:         editor.DiffSplit,
		Editable:       true,
		KeepScrollbars: true,
	}
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 180})
	}, 880, 400)
	tt.SetLocale("en")
	tt.Frame()

	// Target 0-based line 24 (1 line before hunk at line 25) so editing it
	// expands 1 collapsed line above it.
	targetLine := 24
	lineTop := d.LineTop(editor.DiffNew, targetLine)
	lineH := d.LineTop(editor.DiffNew, targetLine+1) - lineTop
	viewH := d.ViewportHeight()
	d.SetScrollY(max(0, lineTop+lineH-(viewH-2)))
	tt.Frame()

	pane, ok := tt.AccessByRole(ui.RoleTextField, "New text")
	if !ok {
		t.Fatal("missing New text pane")
	}
	clickY := pane.Bounds.Y + float32(d.LineTop(editor.DiffNew, targetLine)-d.ScrollY()) + 6
	tt.ClickAt(ui.Point{X: pane.Bounds.X + 80, Y: clickY})
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if got := d.CursorPos(); got.Line != targetLine {
		t.Fatalf("expected caret on line %d, got %+v", targetLine, got)
	}

	// Re-position so line 24 sits right near the bottom edge (inside the 3-line margin)
	// before the edit triggers native doReveal.
	d.SetScrollY(max(0, d.LineTop(editor.DiffNew, targetLine)+lineH-(viewH-2)))
	tt.Frame()
	beforeTop := d.LineTop(editor.DiffNew, targetLine)
	beforeScroll := d.ScrollY()
	beforeBottomRoom := (beforeScroll + viewH) - (beforeTop + lineH)
	if beforeBottomRoom >= lineH*1.5 {
		t.Fatalf("precondition failed: expected line near bottom edge, bottomRoom=%.1f (lineH=%.1f lineTop=%.1f scrollY=%.1f viewH=%.1f)", beforeBottomRoom, lineH, beforeTop, beforeScroll, viewH)
	}

	tt.Type(" // x")
	for range 2 {
		if tt.FrameRequested() {
			tt.Frame()
		}
	}
	afterTop := d.LineTop(editor.DiffNew, targetLine)
	if afterTop <= beforeTop {
		t.Fatalf("expected context above line %d to expand: lineTop %.1f -> %.1f", targetLine, beforeTop, afterTop)
	}
	afterBottomRoom := (d.ScrollY() + viewH) - (afterTop + lineH)
	// Native editor.doReveal maintains a 3-line bottom scroll margin when room exists.
	if afterBottomRoom < lineH*2.5 {
		t.Fatalf("anchor compensation overwrote native bottom reveal margin: bottomRoom=%.1f want >= %.1f (scrollY=%.1f)", afterBottomRoom, lineH*2.5, d.ScrollY())
	}
}

func TestDiffViewerEditSplitScrollPastEndWithContextExpansionAbove(t *testing.T) {
	var b strings.Builder
	for i := 1; i <= 24; i++ {
		fmt.Fprintf(&b, "line %02d value\n", i)
	}
	oldSrc := b.String()
	// Hunk at line 20 collapses lines 1..16 above; editing line 19 expands one
	// collapsed line above while scrolled past normalMax via ScrollPastEnd.
	newSrc := strings.Replace(oldSrc, "line 20 value\n", "line 20 changed\n", 1)
	d := editor.DiffState{
		Old:            editor.NewBuffer(oldSrc),
		New:            editor.NewBuffer(newSrc),
		Layout:         editor.DiffSplit,
		Editable:       true,
		ScrollPastEnd:  true,
		KeepScrollbars: true,
	}
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 204})
	}, 880, 400)
	tt.SetLocale("en")
	tt.Frame()

	targetLine := 18
	normalMax := max(0, d.LineTop(editor.DiffNew, d.New.LineCount())-d.ViewportHeight())
	pastEndY := normalMax + 60
	d.SetScrollY(pastEndY)
	tt.Frame()
	if d.ScrollY() <= normalMax+30 {
		t.Fatalf("expected ScrollPastEnd beyond normalMax=%.1f, got %.1f", normalMax, d.ScrollY())
	}

	pane, ok := tt.AccessByRole(ui.RoleTextField, "New text")
	if !ok {
		t.Fatal("missing New text pane")
	}
	clickY := pane.Bounds.Y + float32(d.LineTop(editor.DiffNew, targetLine)-d.ScrollY()) + 6
	tt.ClickAt(ui.Point{X: pane.Bounds.X + 80, Y: clickY})
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if got := d.CursorPos(); got.Line != targetLine {
		t.Fatalf("expected caret on line %d, got %+v", targetLine, got)
	}
	if d.ScrollY() <= normalMax+20 {
		// Re-apply past-end scroll with line 18 still safely visible near top-middle.
		d.SetScrollY(min(pastEndY, d.LineTop(editor.DiffNew, targetLine)-60))
		tt.Frame()
	}
	if d.ScrollY() <= normalMax+10 {
		t.Fatalf("precondition failed: expected scrollY > normalMax+10, got scrollY=%.1f normalMax=%.1f", d.ScrollY(), normalMax)
	}
	beforeTop := d.LineTop(editor.DiffNew, targetLine)
	beforeScroll := d.ScrollY()
	beforeCaret, caretOK := tt.TextCaret()
	if !caretOK {
		t.Fatal("missing active caret before past-end edit")
	}

	tt.Type(" // x")
	afterTop := d.LineTop(editor.DiffNew, targetLine)
	if afterTop <= beforeTop {
		t.Fatalf("expected context above line %d to expand: %.1f -> %.1f", targetLine, beforeTop, afterTop)
	}
	newNormalMax := max(0, d.LineTop(editor.DiffNew, d.New.LineCount())-d.ViewportHeight())
	if d.ScrollY() <= newNormalMax+10 || d.ScrollY() <= beforeScroll {
		t.Fatalf("ScrollPastEnd split edit with expansion above did not advance past normalMax: before=%.1f after=%.1f newNormalMax=%.1f", beforeScroll, d.ScrollY(), newNormalMax)
	}
	afterCaret, caretOK := tt.TextCaret()
	if !caretOK {
		t.Fatal("missing active caret after past-end edit")
	}
	if dy := afterCaret.Y - beforeCaret.Y; dy < -0.5 || dy > 0.5 {
		t.Fatalf("ScrollPastEnd split edit jumped caret on presented frame: %.1f -> %.1f", beforeCaret.Y, afterCaret.Y)
	}
	if tt.FrameRequested() {
		t.Fatal("ScrollPastEnd split edit requested an extra follow-up frame instead of settling in-frame")
	}
}

func TestDiffViewerEditPreservesScrollPastEndOnLastLine(t *testing.T) {
	var b strings.Builder
	for i := 1; i <= 24; i++ {
		fmt.Fprintf(&b, "line %02d\n", i)
	}
	oldSrc := b.String()
	newSrc := strings.Replace(oldSrc, "line 02\n", "line 02 updated\n", 1)
	d := editor.DiffState{
		Old:             editor.NewBuffer(oldSrc),
		New:             editor.NewBuffer(newSrc),
		Editable:        true,
		ScrollPastEnd:   true,
		ExpandUnchanged: true,
		KeepScrollbars:  true,
	}
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 204})
	}, 880, 400)
	tt.SetLocale("en")
	tt.Frame()

	lastLine := d.New.LineCount() - 1
	normalMax := max(0, d.LineTop(editor.DiffNew, d.New.LineCount())-d.ViewportHeight())
	pastEndY := normalMax + 80
	d.SetScrollY(pastEndY)
	tt.Frame()
	if d.ScrollY() <= normalMax+40 {
		t.Fatalf("expected ScrollPastEnd to scroll beyond normalMax=%.1f, got scrollY=%.1f", normalMax, d.ScrollY())
	}
	beforeScroll := d.ScrollY()

	pane, ok := tt.AccessByRole(ui.RoleTextField, "New text")
	if !ok {
		t.Fatal("missing New text pane")
	}
	lastY := pane.Bounds.Y + float32(d.LineTop(editor.DiffNew, lastLine)-d.ScrollY()) + 8
	tt.ClickAt(ui.Point{X: pane.Bounds.X + 80, Y: lastY})
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if got := d.CursorPos(); got.Line != lastLine {
		t.Fatalf("expected caret on last line %d, got %+v", lastLine, got)
	}

	tt.Type("tail")
	for range 4 {
		if tt.FrameRequested() {
			tt.Frame()
		}
	}
	if d.ScrollY() < beforeScroll-1 {
		t.Fatalf("editing last line with ScrollPastEnd clamped scrollY back: before=%.1f after=%.1f (normalMax=%.1f)", beforeScroll, d.ScrollY(), normalMax)
	}
}

func TestDiffViewerEditBottomSoftWrapKeepsCaretVisible(t *testing.T) {
	for _, tc := range []struct {
		name   string
		layout editor.DiffLayout
	}{
		{"unified", editor.DiffUnified},
		{"split", editor.DiffSplit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var b strings.Builder
			for i := 1; i <= 20; i++ {
				fmt.Fprintf(&b, "line %02d value\n", i)
			}
			oldSrc := b.String()
			newSrc := strings.Replace(oldSrc, "line 02 value\n", "line 02 changed\n", 1)
			d := editor.DiffState{
				Old:             editor.NewBuffer(oldSrc),
				New:             editor.NewBuffer(newSrc),
				Layout:          tc.layout,
				Editable:        true,
				Wrap:            true,
				ExpandUnchanged: true,
				KeepScrollbars:  true,
			}
			tt := tester(t, func() {
				diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 180})
			}, 620, 360)
			tt.SetLocale("en")
			tt.Frame()

			pane, ok := tt.AccessByRole(ui.RoleTextField, "New text")
			if !ok {
				t.Fatal("missing New text pane")
			}
			viewH := d.ViewportHeight()
			// Pick the line whose bottom sits nearest the bottom edge of the viewport.
			targetLine := -1
			for line := 0; line < d.New.LineCount()-1; line++ {
				top := d.LineTop(editor.DiffNew, line) - d.ScrollY()
				bottom := d.LineTop(editor.DiffNew, line+1) - d.ScrollY()
				if top >= 0 && bottom <= viewH+1 {
					targetLine = line
				}
			}
			if targetLine < 0 {
				t.Fatalf("could not locate bottom visible line in viewport height %.1f", viewH)
			}

			clickY := pane.Bounds.Y + float32(d.LineTop(editor.DiffNew, targetLine)-d.ScrollY()) + 8
			tt.ClickAt(ui.Point{X: pane.Bounds.X + 80, Y: clickY})
			tt.Key(0, ui.KeyEnd)
			tt.Frame()
			if got := d.CursorPos(); got.Line != targetLine {
				t.Fatalf("expected caret on line %d, got %+v", targetLine, got)
			}
			beforeHeight := d.LineTop(editor.DiffNew, targetLine+1) - d.LineTop(editor.DiffNew, targetLine)

			// Type incrementally so soft-wrap height grows and MyGo reveals the caret row.
			for _, chunk := range []string{
				" wrapped text segment one two three four five six seven eight nine",
				" ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen",
			} {
				tt.Type(chunk)
				for range 4 {
					if tt.FrameRequested() {
						tt.Frame()
					}
				}
			}
			afterHeight := d.LineTop(editor.DiffNew, targetLine+1) - d.LineTop(editor.DiffNew, targetLine)
			if afterHeight <= beforeHeight+4 {
				t.Fatalf("expected line %d to soft-wrap taller: %.1f -> %.1f", targetLine, beforeHeight, afterHeight)
			}
			lineBottomInView := d.LineTop(editor.DiffNew, targetLine+1) - d.ScrollY()
			if lineBottomInView > viewH+1 {
				t.Fatalf("wrapped line bottom pushed outside viewport after edit: bottom=%.1f > viewH=%.1f (scrollY=%.1f)", lineBottomInView, viewH, d.ScrollY())
			}
			caret, active := tt.TextCaret()
			if !active || caret.Y+caret.H > pane.Bounds.Y+pane.Bounds.H+1 || caret.Y < pane.Bounds.Y-1 {
				t.Fatalf("caret pushed outside visible pane after bottom soft-wrap: active=%t caret=%+v pane=%+v", active, caret, pane.Bounds)
			}
		})
	}
}

// The gap before the change at line 26 ends at zero-based line 21.
func editContextSample() (string, string) {
	var src strings.Builder
	for i := 1; i <= 48; i++ {
		fmt.Fprintf(&src, "line %02d value\n", i)
	}
	old := src.String()
	next := strings.NewReplacer("03 value", "03 changed", "09 value", "09 changed", "26 value", "26 changed", "34 value", "34 changed").Replace(old)
	return old, next
}

func TestDiffViewerEditPaintOffset(t *testing.T) {
	old, next := editContextSample()
	const line = 24
	for _, tc := range []struct {
		name   string
		layout editor.DiffLayout
	}{
		{"top", editor.DiffSplit},
		{"bottom", editor.DiffSplit},
		{"adjacent replacement", editor.DiffUnified},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := editor.DiffState{Old: editor.NewBuffer(old), New: editor.NewBuffer(next), Layout: tc.layout, Editable: true, KeepScrollbars: true}
			top := func() float64 { return d.LineTop(editor.DiffNew, line) }
			var painted []float64
			var root ui.Element
			tt := tester(t, func() {
				root = diffviewer.DiffViewer(&d, diffviewer.Options{Height: 204})
				root.DrawOver(func(*ui.Painter, ui.Rect) {
					painted = append(painted, top()-d.ScrollY())
				})
			}, 880, 400)
			tt.SetLocale("en")
			tt.Frame()
			h := top() - d.LineTop(editor.DiffNew, line-1)
			room := d.ViewportHeight() - h
			d.SetScrollY(top() - room/2)
			tt.Frame()
			pane, ok := tt.AccessByRole(ui.RoleTextField, "New text")
			if !ok {
				t.Fatal("missing editor")
			}
			tt.ClickAt(ui.Point{X: pane.Bounds.X + 100, Y: pane.Bounds.Y + float32(top()-d.ScrollY()+h/2)})
			tt.Key(0, ui.KeyEnd)
			if d.CursorPos().Line != line || room < 7*h {
				t.Fatalf("invalid setup: pos=%v room=%v height=%v", d.CursorPos(), room, h)
			}
			offset, want := room/2, room/2
			switch tc.name {
			case "top":
				offset, want = 2.5*h, 3*h
			case "bottom":
				tt.Type("!")
				offset, want = room-2.5*h, room-3*h
			}
			d.SetScrollY(top() - offset)
			tt.Frame()
			before := top()
			if math.Abs(before-d.ScrollY()-offset) > .5 {
				t.Fatalf("setup offset=%g want %g", before-d.ScrollY(), offset)
			}
			check := func() {
				t.Helper()
				if len(painted) == 0 || math.Abs(painted[0]-want) > .5 || math.Abs(top()-d.ScrollY()-want) > .5 {
					t.Fatalf("painted offsets %v settled %g want %g", painted, top()-d.ScrollY(), want)
				}
			}
			painted = nil
			root.Repaint()
			if tc.name == "bottom" {
				d.Run(editor.Undo)
				tt.Frame()
			} else {
				tt.Type("!")
			}
			if math.Abs(top()-before) < h-.5 {
				t.Fatal("context did not change above caret")
			}
			check()
			painted = nil
			root.Repaint()
			tt.Type("?")
			check()
		})
	}
}

func TestDiffViewerIdleFramesSkipHostReads(t *testing.T) {
	for _, editable := range []bool{false, true} {
		t.Run(fmt.Sprintf("editable=%t", editable), func(t *testing.T) {
			d := editor.DiffState{Old: editor.NewBuffer("a"), New: editor.NewBuffer("b"), Editable: editable}
			var reads int
			var root ui.Element
			tt := tester(t, func() {
				root = diffviewer.DiffViewer(&d, diffviewer.Options{Revision: func() uint64 { reads++; return 0 }})
			}, 640, 360)
			tt.Frame()
			tt.Frame()
			reads = 0
			for range 5 {
				root.Repaint()
				tt.Frame()
			}
			if reads != 0 {
				t.Fatalf("idle frames read host revision %d times", reads)
			}
		})
	}
}

func TestDiffViewerEditLastHiddenLineDoesNotAnchorSeparator(t *testing.T) {
	old, next := editContextSample()
	d := editor.DiffState{Old: editor.NewBuffer(old), New: editor.NewBuffer(next), Editable: true, ExpandUnchanged: true}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 300}) }, 880, 440)
	tt.SetLocale("en")
	tt.Frame()
	const line = 21
	top := func(i int) float64 { return d.LineTop(editor.DiffNew, i) }
	h := top(line+1) - top(line)
	d.SetScrollY(top(line) - 4*h)
	tt.Frame()
	pane, ok := tt.AccessByRole(ui.RoleTextField, "New text")
	if !ok {
		t.Fatal("missing editor")
	}
	tt.ClickAt(ui.Point{X: pane.Bounds.X + 100, Y: pane.Bounds.Y + float32(top(line)-d.ScrollY()+h/2)})
	tt.Key(0, ui.KeyEnd)
	d.CollapseAll()
	tt.Frame()
	d.SetScrollY(top(line) - 4*h)
	tt.Frame()
	if d.CursorPos().Line != line || top(line-1) != top(line) || top(line+1) <= top(line) {
		t.Fatalf("caret=%v tops=%g,%g,%g", d.CursorPos(), top(line-1), top(line), top(line+1))
	}
	before := d.ScrollY()
	tt.Type("!")
	if !strings.HasSuffix(d.New.Line(line), "!") || top(line) == top(line-1) || top(line)-before < 3*h || top(line)+4*h > before+d.ViewportHeight() {
		t.Fatalf("edit did not expose line within margins: %g height=%g", top(line)-before, d.ViewportHeight())
	}
	if d.ScrollY() != before {
		t.Fatalf("anchored hidden line to separator: scroll %g -> %g", before, d.ScrollY())
	}
}

// MyGo formats each visible annotation key while placing the diff's overlays.
type placementKey struct{ reads int }

func (k *placementKey) String() string {
	k.reads++
	return "note"
}

func TestDiffViewerTopEditSkipsRedundantPlacement(t *testing.T) {
	key := new(placementKey)
	d := editor.DiffState{
		Old: editor.NewBuffer("alpha\nbeta\ngamma\ndelta\n"), New: editor.NewBuffer("alpha\nchanged\ngamma\ndelta\n"),
		Layout: editor.DiffUnified, Editable: true, ExpandUnchanged: true,
		Annotations:      []editor.DiffAnnotation{{Side: editor.DiffNew, Line: 2, Height: 20, Key: key}},
		RenderAnnotation: func(editor.DiffAnnotation) { ui.Text("note") },
	}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 220}) }, 880, 420)
	tt.SetLocale("en")
	tt.Frame()
	focusNativeCode(t, tt, "New text")
	tt.Key(0, ui.KeyEnd)
	top := d.LineTop(editor.DiffNew, 0)
	typeAndCount := func() int {
		key.reads = 0
		tt.Type("!")
		return key.reads
	}
	first := typeAndCount()
	if d.LineTop(editor.DiffNew, 0) <= top || d.ScrollY() != 0 {
		t.Fatalf("first line top=%g -> %g, scroll=%g", top, d.LineTop(editor.DiffNew, 0), d.ScrollY())
	}
	if second := typeAndCount(); second == 0 || first != second {
		t.Fatalf("annotation key reads on top edits: %d then %d", first, second)
	}
}

func TestUnifiedJumpAfterSplitFind(t *testing.T) {
	tail := strings.Repeat("context\n", 60)
	d := editor.DiffState{Old: editor.NewBuffer(strings.Repeat("old\n", 40) + tail), New: editor.NewBuffer(strings.Repeat("new\n", 40) + tail)}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 200}) }, 920, 440)
	tt.SetLocale("en")
	focusNativeCode(t, tt, "New text")
	tt.Key(ui.Cmd, ui.KeyF)
	for _, label := range []string{"Unified view", "Close find"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if d.Layout != editor.DiffUnified || d.Expanded() {
		t.Fatal("expected a folded unified diff")
	}
	if err := tt.Focus("New text"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyG)
	tt.Type("80")
	tt.Key(0, ui.KeyEnter)
	for range 4 {
		tt.Frame()
	}
	y := d.LineTop(editor.DiffNew, 79) - d.ScrollY()
	if !d.Expanded() || d.CursorPos().Line != 79 || y < 0 || y >= d.ViewportHeight() {
		t.Fatalf("expanded=%v cursor=%v y=%g", d.Expanded(), d.CursorPos(), y)
	}
}

func TestExpandAllKeepsVisibleChange(t *testing.T) {
	ctx := strings.Repeat("context\n", 150)
	d := editor.DiffState{Old: editor.NewBuffer("before\n" + ctx + "old"), New: editor.NewBuffer("after\n" + ctx + "new")}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 220}) }, 760, 340)
	tt.SetLocale("en")
	d.GoToHunk(1)
	tt.Frame()
	clickEditingTool(t, tt, "Expand all context")
	tt.Frame()
	if y := d.LineTop(editor.DiffNew, 151) - d.ScrollY(); y < 0 || y >= d.ViewportHeight() {
		t.Fatalf("change at %v outside %v", y, d.ViewportHeight())
	}
}

func TestExpandUpKeepsFollowingChange(t *testing.T) {
	ctx := strings.Repeat("context\n", 50)
	d := editor.DiffState{Old: editor.NewBuffer("before\n" + ctx + "old"), New: editor.NewBuffer("after\n" + ctx + "new"), ExpansionLines: 10, ScrollPastEnd: true}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 300}) }, 760, 420)
	tt.SetLocale("en")
	tt.Frame()
	y := func() float64 { return d.LineTop(editor.DiffNew, 51) - d.ScrollY() }
	before := y()
	clickEditingTool(t, tt, "Expand up")
	tt.Frame()
	if math.Abs(y()-before) > 1 {
		t.Fatalf("change moved from %v to %v", before, y())
	}
}

func TestExpandAllAtSeparatorKeepsFollowingChange(t *testing.T) {
	ctx := strings.Repeat("context\n", 50)
	d := editor.DiffState{Old: editor.NewBuffer("before\n" + ctx + "old"), New: editor.NewBuffer("after\n" + ctx + "new"), ScrollPastEnd: true}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 220}) }, 760, 340)
	tt.SetLocale("en")
	d.SetScrollY(d.LineTop(editor.DiffNew, 20))
	tt.Frame()
	y := func() float64 { return d.LineTop(editor.DiffNew, 51) - d.ScrollY() }
	before := y()
	clickEditingTool(t, tt, "Expand all context")
	tt.Frame()
	if math.Abs(y()-before) > 1 {
		t.Fatalf("change moved from %g to %g", before, y())
	}
}

func TestExpandUpUsesConnectorPane(t *testing.T) {
	ctx := strings.Repeat("context\n", 50)
	d := editor.DiffState{Old: editor.NewBuffer(strings.Repeat("removed\n", 20) + "before\n" + ctx + "old"), New: editor.NewBuffer("after\n" + ctx + "new"), Connectors: true, ExpansionLines: 10, ScrollPastEnd: true}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 300}) }, 760, 420)
	tt.SetLocale("en")
	d.SetScrollY(d.LineTop(editor.DiffOld, 23))
	tt.Frame()
	y := func() float64 { return d.LineTop(editor.DiffOld, 71) - d.ScrollY() }
	before := y()
	clickEditingTool(t, tt, "Expand up")
	tt.Frame()
	if math.Abs(y()-before) > 1 {
		t.Fatalf("change moved from %g to %g", before, y())
	}
}
