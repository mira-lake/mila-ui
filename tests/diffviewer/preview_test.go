package diffviewer_test

import (
	"fmt"
	"strings"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
)

func reducedTester(t testing.TB, view func(), w, h float32) *ui.Tester {
	t.Helper()
	return testkit.New(t, view, testkit.WithSize(w, h), testkit.WithoutTheme(), testkit.WithReduceMotion(true)).Tester
}

func TestReadOnlyPreviewPanicsOnNilState(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("ReadOnlyPreview(nil, ...) did not panic")
		}
	}()
	diffviewer.ReadOnlyPreview(nil, diffviewer.PreviewOptions{})
}

func TestReadOnlyPreviewProtectsEditableOriginal(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("old"), New: editor.NewBuffer("new"), Layout: editor.DiffSplit, EditableOriginal: true}
	tt := reducedTester(t, func() { diffviewer.ReadOnlyPreview(&d, diffviewer.PreviewOptions{Height: 200}) }, 760, 340)
	tt.SetLocale("en")
	tt.Frame()
	focusNativeCode(t, tt, "Old text")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("overwrite")
	if got := d.Old.String(); got != "old" || !d.EditableOriginal {
		t.Fatalf("original=%q editable=%v", got, d.EditableOriginal)
	}
}

func TestReadOnlyPreviewStrictlyReadOnly(t *testing.T) {
	oldSrc := "package sample\n\nconst Timeout = 10\n"
	newSrc := "package sample\n\nconst Timeout = 30\nconst Retries = 3\n"
	gutterFired, selectionFired := false, false
	callerDiff := &editor.DiffState{
		Old:            editor.NewBuffer(oldSrc),
		New:            editor.NewBuffer(newSrc),
		Layout:         editor.DiffUnified,
		ContextLines:   2,
		Editable:       true,
		HunkActions:    true,
		LineSelection:  true,
		Bindings:       []editor.Binding{{Key: ui.KeyX, Command: editor.DeleteLine}},
		OnGutterButton: func(editor.DiffLineRange) { gutterFired = true },
		OnLineSelection: func(editor.DiffLineRange) {
			selectionFired = true
		},
	}

	tt := reducedTester(t, func() {
		diffviewer.ReadOnlyPreview(callerDiff, diffviewer.PreviewOptions{
			Height: 200,
		})
	}, 640, 420)
	tt.SetLocale("en")
	tt.Frame()

	// Hover inside the diff viewport and attempt typing, backspace, and bound key.
	var preview ui.Rect
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTextField && a.Bounds.W > 0 && a.Bounds.H > 0 {
			preview = a.Bounds
			break
		}
	}
	if preview.Empty() {
		t.Fatal("missing inline diff preview viewport")
	}
	previewCenter := ui.Point{X: preview.X + preview.W/2, Y: preview.Y + preview.H/2}
	tt.MoveTo(previewCenter)
	tt.Frame()
	if tt.HasText("Revert") || tt.HasText("Keep") {
		t.Fatal("read-only preview unexpectedly rendered hunk mutation actions")
	}
	tt.ClickAt(previewCenter)
	tt.Type("MUTATED")
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyX)
	tt.Frame()

	if callerDiff.Old.String() != oldSrc || callerDiff.New.String() != newSrc {
		t.Fatalf("read-only preview mutated buffers: old=%q new=%q", callerDiff.Old.String(), callerDiff.New.String())
	}
	if gutterFired || selectionFired {
		t.Fatalf("host callbacks fired inside read-only preview: gutter=%t sel=%t", gutterFired, selectionFired)
	}
	if !callerDiff.Editable || !callerDiff.HunkActions || !callerDiff.LineSelection || len(callerDiff.Bindings) != 1 || callerDiff.OnGutterButton == nil {
		t.Fatal("ReadOnlyPreview mutated caller's DiffState configuration")
	}
}

func TestReadOnlyPreviewMissingDiffSideKeepsReadingPosition(t *testing.T) {
	for _, missing := range []string{"old", "new"} {
		t.Run(missing, func(t *testing.T) {
			var source strings.Builder
			for i := range 120 {
				fmt.Fprintf(&source, "line %03d\n", i)
			}
			diff := &editor.DiffState{Old: editor.NewBuffer(source.String())}
			side, role := &diff.New, ui.RoleDeletion
			if missing == "old" {
				diff.Old, diff.New = nil, diff.Old
				side, role = &diff.Old, ui.RoleInsertion
			}
			showSecond := ui.NewSignal(false)
			rev := ui.NewSignal(uint64(0))
			tt := reducedTester(t, func() {
				ui.Column().Style(st.Width(st.Fill), st.Gap(8)).Children(func() {
					diffviewer.ReadOnlyPreview(diff, diffviewer.PreviewOptions{Revision: rev.Get, Height: 120})
					ui.Show(showSecond, func() {
						diffviewer.ReadOnlyPreview(diff, diffviewer.PreviewOptions{Revision: rev.Get, Height: 120})
					})
				})
			}, 680, 600)
			scrollAway := func() ui.AccessInfo {
				t.Helper()
				top, ok := tt.AccessByRole(role, "line 000")
				if !ok {
					t.Fatal("expected the first line after replacing a buffer")
				}
				r := top.Bounds
				tt.Scroll(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0, 240)
				tt.Frame()
				if _, ok := tt.AccessByRole(role, "line 000"); ok {
					t.Fatal("redraw lost the preview's scroll position")
				}
				for _, a := range tt.AccessAll() {
					if a.Role == role && strings.HasPrefix(a.Name, "line ") {
						return a
					}
				}
				t.Fatal("no visible lines in the scrolled preview")
				return ui.AccessInfo{}
			}
			line := scrollAway()
			showSecond.Set(true)
			tt.Frame()
			secondTop, ok := tt.AccessByRole(role, "line 000")
			firstLine, stillVisible := tt.AccessByRole(role, line.Name)
			if !ok || !stillVisible || secondTop.Bounds.Y <= line.Bounds.Y || firstLine.Bounds != line.Bounds || *side != nil {
				t.Fatal("previews sharing host buffers did not retain independent positions")
			}
			showSecond.Set(false)
			for _, replacement := range []*editor.Buffer{editor.NewBuffer(""), editor.NewBuffer(""), nil} {
				*side = replacement
				rev.Set(rev.Peek() + 1)
				tt.Frame()
				scrollAway()
			}
			if *side != nil {
				t.Fatal("preview assigned a placeholder to the caller")
			}
		})
	}
}

func TestReadOnlyPreviewRebindsVisibleRenderers(t *testing.T) {
	for _, slot := range []string{"separator", "find", "line"} {
		t.Run(slot, func(t *testing.T) {
			body := strings.Repeat("context\n", 26)
			d := &editor.DiffState{Old: editor.NewBuffer("before\n" + body + "old"), New: editor.NewBuffer("after\n" + body + "new"), ContextLines: 2}
			rev := ui.NewSignal(uint64(0))
			var input *ui.Signal[string]
			var field ui.Element
			builds := 0
			set := func(name string) {
				switch slot {
				case "separator":
					d.RenderSeparator = func(el ui.Element, s *editor.DiffSeparator) {
						builds++
						ui.Text(name)
					}
				case "find":
					d.RenderFindBar = func(el ui.Element, f *editor.FindBar) {
						builds++
						input = f.Query()
						ui.Text(name)
						field = f.QueryInput(ui.TextInput(input)).Element
					}
				case "line":
					d.RenderGoToLine = func(el ui.Element, g *editor.GoToLineBar) {
						builds++
						input = g.Text()
						ui.Text(name)
						field = g.Input(ui.TextInput(input)).Element
					}
				}
			}
			set("first renderer")
			tt := reducedTester(t, func() {
				diffviewer.ReadOnlyPreview(d, diffviewer.PreviewOptions{Revision: rev.Get, Height: 240})
			}, 800, 520)
			old, ok := tt.AccessByRole(ui.RoleTextField, "Old text")
			if !ok {
				t.Fatal("preview missing")
			}
			from := ui.Point{X: old.Bounds.X + old.Bounds.W + .5, Y: old.Bounds.Y + 10}
			tt.Drag(from, ui.Point{X: from.X + 40, Y: from.Y})
			pane, _ := tt.AccessByRole(ui.RoleTextField, "Old text")
			if pane.Bounds.W <= old.Bounds.W {
				t.Fatal("preview split did not move")
			}
			if slot != "separator" {
				focusNativeCode(t, tt, "New text")
				if slot == "find" {
					tt.Key(ui.Ctrl, ui.KeyF)
				} else {
					tt.Key(ui.Ctrl, ui.KeyG)
				}
				tt.Type("2")
				if input == nil || input.Peek() != "2" {
					t.Fatal("missing panel input")
				}
			}
			if !tt.HasText("first renderer") {
				t.Fatalf("initial renderer missing: %v", tt.Texts())
			}
			start, pending := builds, input
			set("next renderer")
			rev.Set(1)
			tt.Frame()
			if !tt.HasText("next renderer") || tt.HasText("first renderer") || builds <= start {
				t.Errorf("replacement not visible: %v", tt.Texts())
			}
			if input != pending || input != nil && (input.Peek() != "2" || !field.Focused()) {
				t.Error("replacing panel contents lost its input")
			}
			next, _ := tt.AccessByRole(ui.RoleTextField, "Old text")
			if pane.Bounds != next.Bounds || d.SplitPercent != 0 {
				t.Errorf("preview split changed from %+v to %+v, source %g", pane.Bounds, next.Bounds, d.SplitPercent)
			}
			start = builds
			rev.Set(2)
			tt.Frame()
			if builds != start {
				t.Error("unchanged renderer rebuilt")
			}
			d.SplitPercent = 64
			d.RenderSeparator, d.RenderFindBar, d.RenderGoToLine = nil, nil, nil
			rev.Set(3)
			tt.Frame()
			reset, _ := tt.AccessByRole(ui.RoleTextField, "Old text")
			if tt.HasText("next renderer") || reset.Bounds.W <= next.Bounds.W {
				t.Fatalf("preview ignored the host reset: %+v, %v", reset.Bounds, tt.Texts())
			}
		})
	}
}

func TestReadOnlyPreviewUsesCurrentMountedSourceHooks(t *testing.T) {
	d := &editor.DiffState{Old: editor.NewBuffer("before"), New: editor.NewBuffer("after")}
	set := func(label string) {
		d.RenderFindBar = func(_ ui.Element, f *editor.FindBar) {
			ui.Text(label)
			f.QueryInput(ui.TextInput(f.Query()))
		}
	}
	set("first search")
	main := ui.NewSignal(true)
	rev := ui.NewSignal(uint64(0))
	tt := reducedTester(t, func() {
		ui.Column().Style(st.Width(st.Fill)).Children(func() {
			ui.Show(main, func() {
				diffviewer.DiffViewer(d, diffviewer.Options{Height: 140})
			})
			diffviewer.ReadOnlyPreview(d, diffviewer.PreviewOptions{Height: 160, Revision: rev.Get})
		})
	}, 770, 600)
	var preview ui.Rect
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTextField && a.Name == "New text" && a.Bounds.Y > preview.Y {
			preview = a.Bounds
		}
	}
	if preview.Empty() {
		t.Fatal("missing comparison")
	}
	tt.ClickAt(ui.Point{X: preview.X + 80, Y: preview.Y + 12})
	tt.Key(ui.Ctrl, ui.KeyF)
	if !tt.HasText("first search") {
		t.Fatal("preview did not use the source renderer")
	}
	set("updated search")
	rev.Set(1)
	tt.Frame()
	if tt.HasText("first search") || !tt.HasText("updated search") {
		t.Fatal("mounted source masked a new host callback")
	}
	main.Set(false)
	tt.Frame()
	rev.Set(2)
	tt.Frame()
	if d.RenderFindBar == nil || d.RenderGoToLine != nil || d.RenderSeparator != nil || !tt.HasText("updated search") {
		t.Fatal("releasing the main viewer affected the preview or host hooks")
	}
}
