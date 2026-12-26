package diffviewer_test

import (
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestEscapeFromToolPanelPadding(t *testing.T) {
	const old, updated = "original text\n", "updated text\n"
	d := editor.DiffState{Old: editor.NewBuffer(old), New: editor.NewBuffer(updated), Editable: true}
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 240})
	}, 700, 420)
	tt.SetLocale("en")
	tools := []struct {
		name string
		key  ui.Key
	}{
		{"Find in code", ui.KeyF},
		{"Go to line", ui.KeyG},
	}
	for _, name := range []string{"Old text", "New text"} {
		focusNativeCode(t, tt, name)
		for _, tool := range tools {
			tt.Key(ui.Ctrl, tool.key)
			panel, ok := tt.AccessByRole(ui.RoleToolbar, tool.name)
			if !ok {
				t.Fatalf("missing %q panel on %s", tool.name, name)
			}
			side, _ := tt.AccessByRole(ui.RoleTextField, name)
			tt.ClickAt(ui.Point{X: side.Bounds.X + 80, Y: panel.Bounds.Y + panel.Bounds.H + 10})
			tt.Key(ui.Ctrl, ui.KeyHome)
			start := d.Cursor()
			tt.Key(0, ui.KeyEnd)
			side, _ = tt.AccessByRole(ui.RoleTextField, name)
			if !side.Focused || d.Cursor() == start {
				t.Fatalf("End outside %s did not navigate %s", tool.name, name)
			}
			tt.Key(0, ui.KeyHome)
			before := d.Cursor()
			tt.ClickAt(ui.Point{X: panel.Bounds.X + 3, Y: panel.Bounds.Y + panel.Bounds.H/2})
			tt.Key(0, ui.KeyEnd)
			tt.Type("marker")
			if d.Cursor() != before || d.Old.String() != old || d.New.String() != updated {
				t.Fatalf("%s padding on %s changed the cursor or a buffer", tool.name, name)
			}
			tt.Key(0, ui.KeyEscape)
			// Unified split Find is owned by the New side; Go to line stays per-side.
			wantSide := name
			if tool.key == ui.KeyF {
				wantSide = "New text"
			}
			side, _ = tt.AccessByRole(ui.RoleTextField, wantSide)
			if _, open := tt.AccessByRole(ui.RoleToolbar, tool.name); open || !side.Focused {
				t.Fatalf("Escape from %s padding: open=%t, %s focused=%t", tool.name, open, wantSide, side.Focused)
			}
			if wantSide != name {
				focusNativeCode(t, tt, name)
			}
		}
	}
}

func TestStatisticsEnterOwnsActivationInsideNativeList(t *testing.T) {
	selected, submitted := 0, 0
	sel := ui.NewSignal(selected)
	focus := true
	tt := tester(t, func() {
		ui.List(func() []int { return []int{0} }, func(i int) int { return i }, func(int, ui.ListRow) {
			action := diffviewer.DiffStats(diffviewer.DiffCounts{
				Added: 12, Deleted: 3, Status: diffviewer.StatsComplete,
			}, diffviewer.DiffStatsOptions{
				Variant: diffviewer.StatsCompact, Label: prop.Str("File statistics"),
			})
			if focus {
				action.AutoFocus()
				focus = false
			}
		}).Style(st.Height(80)).Select(sel).OnActivate(func(int) { submitted++ })
	}, 320, 120)
	tt.SetLocale("en")
	tt.Key(0, ui.KeyEnter)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Copy exact counts"); !ok || submitted != 0 {
		t.Fatalf("Enter escaped the statistics action: parent submissions=%d", submitted)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if tt.Clipboard() != "+12 −3" || submitted != 0 {
		t.Fatal("popup copying inherited the containing list's Enter action")
	}
	tt.Key(0, ui.KeyEscape)
	trigger, _ := tt.AccessByRole(ui.RoleButton, "File statistics")
	if !trigger.Focused {
		t.Fatal("keyboard dismissal did not return to the statistics trigger")
	}
}

func TestDefaultToolPanelsFollowTheirAnchor(t *testing.T) {
	for _, tool := range []struct {
		name, field, query, close string
		key                       ui.Key
	}{
		{"Find in code", "Find text", "old", "Close find", ui.KeyF},
		{"Go to line", "Go to line", "2", "Close go to line", ui.KeyG},
	} {
		t.Run(tool.name, func(t *testing.T) {
			d := editor.DiffState{Old: editor.NewBuffer("old\nend"), New: editor.NewBuffer("new\nend")}
			scroll := ui.NewScrollState()
			disabled := ui.NewSignal(false)
			tt := tester(t, func() {
				ui.ScrollView().Style(st.Size(st.Fill)).Scrollbars(false).TrackScroll(scroll).Children(func() {
					ui.Column().Style(st.Width(st.Fill)).Style(st.Shrink(0)).Children(func() {
						diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 200})
					}).Disabled(disabled)
					ui.Box().Style(st.Height(640)).Style(st.Shrink(0))
				})
			}, 600, 350)
			tt.SetLocale("en")
			focusNativeCode(t, tt, "Old text")
			tt.Key(ui.Ctrl, tool.key)
			field, ok := tt.AccessByRole(ui.RoleTextField, tool.field)
			if !ok || !field.Focused {
				t.Fatalf("missing focused %s field", tool.name)
			}
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type(tool.query)
			for _, cause := range []string{"scroll", "late disable"} {
				if cause == "scroll" {
					scroll.ScrollTo(0, scroll.MaxY())
				} else {
					closeButton, ok := tt.AccessByRole(ui.RoleButton, tool.close)
					if !ok {
						t.Fatal("missing panel close button")
					}
					x, y := closeButton.Bounds.X+closeButton.Bounds.W/2, closeButton.Bounds.Y+closeButton.Bounds.H/2
					tt.Press(ui.Point{X: x, Y: y}, 0)
					disabled.Set(true)
					tt.Release(ui.Point{X: x, Y: y})
				}
				for range 3 {
					tt.Frame()
					if _, ok := tt.AccessByRole(ui.RoleTextField, tool.field); ok {
						t.Fatalf("%s left the tool field mounted", cause)
					}
				}
				scroll.ScrollTo(0, 0)
				disabled.Set(false)
				tt.Frame()
				if field, ok := tt.AccessByRole(ui.RoleTextField, tool.field); !ok || field.Value != tool.query {
					t.Fatalf("return after %s lost query %q: %+v", cause, tool.query, field)
				}
			}
			if tool.key == ui.KeyF {
				option, ok := tt.AccessNamed("Match case")
				if !ok {
					t.Fatal("missing search option")
				}
				x, y := option.Bounds.X+option.Bounds.W/2, option.Bounds.Y+option.Bounds.H/2
				tt.Press(ui.Point{X: x, Y: y}, 0)
				disabled.Set(true)
				tt.Release(ui.Point{X: x, Y: y})
				disabled.Set(false)
				tt.Frame()
				if field, ok := tt.AccessByRole(ui.RoleTextField, tool.field); !ok || field.Value != tool.query {
					t.Fatal("transient disable lost the active query")
				}
				if current, ok := tt.AccessNamed("Match case"); !ok || current.Checked != option.Checked {
					t.Fatal("release on a disabled document changed a search option")
				}
			}
			if err := tt.Click(tool.name); err != nil {
				t.Fatal(err)
			}
			if _, ok := tt.AccessByRole(ui.RoleTextField, tool.field); ok {
				t.Fatal("toolbar did not close the restored native panel")
			}
		})
	}
}

func TestDefaultDiffPanelComposition(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("old\nend"), New: editor.NewBuffer("new\nend")}
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Actions: func() {
			// The host can restore the default renderers before the editors build.
			d.RenderFindBar, d.RenderGoToLine = nil, nil
		}})
	}, 600, 480)
	tt.SetLocale("en")
	for _, tool := range []struct{ trigger, field string }{
		{"Find in code", "Find text"}, {"Go to line", "Go to line"},
	} {
		if err := tt.Click(tool.trigger); err != nil {
			t.Fatal(err)
		}
		tt.Compose("pin", 3)
		tt.Key(0, ui.KeyEscape)
		if field, ok := tt.AccessByRole(ui.RoleTextField, tool.field); !ok || !field.Focused {
			t.Fatalf("IME Escape closed %s", tool.trigger)
		}
		tt.Compose("", 0)
		tt.Key(0, ui.KeyEscape)
		if _, ok := tt.AccessByRole(ui.RoleTextField, tool.field); ok {
			t.Fatalf("ordinary Escape left %s open", tool.trigger)
		}
	}
}

func TestDiffViewerEscapeClearsLineSelectionThenBubbles(t *testing.T) {
	var outerEscapes, selectionEvents int
	var lastSelection editor.DiffLineRange
	d := editor.DiffState{
		Old:             editor.NewBuffer("alpha\nbeta\ngamma\n"),
		New:             editor.NewBuffer("alpha\nbeta2\ngamma\n"),
		LineSelection:   true,
		ExpandUnchanged: true,
		OnLineSelection: func(r editor.DiffLineRange) {
			selectionEvents++
			lastSelection = r
		},
	}
	tt := tester(t, func() {
		ui.Column().Style(st.Width(st.Fill)).OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEscape && k.Mods == 0 {
				outerEscapes++
				return true
			}
			return false
		}).Children(func() {
			diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 180})
		})
	}, 720, 320)
	tt.SetLocale("en")
	tt.Frame()

	// Without line selection, Escape must bubble cleanly to the enclosing container.
	focusNativeCode(t, tt, "Old text")
	tt.Key(0, ui.KeyEscape)
	if outerEscapes != 1 {
		t.Fatalf("Escape without line selection did not bubble: outerEscapes=%d, want 1", outerEscapes)
	}

	// Click line 2 (0-based 1) in the Old gutter to select a line.
	oldPane, ok := tt.AccessByRole(ui.RoleTextField, "Old text")
	if !ok {
		t.Fatal("missing Old text pane")
	}
	gutterPt := ui.Point{
		X: oldPane.Bounds.X + 18,
		Y: oldPane.Bounds.Y + float32(d.LineTop(editor.DiffOld, 1)-d.ScrollY()) + 8,
	}
	tt.ClickAt(gutterPt)
	tt.Frame()
	if sel, has := d.SelectedLines(); !has || sel.Side != editor.DiffOld || sel.Start != 1 || sel.End != 1 {
		t.Fatalf("gutter click did not select Old line 1: has=%t sel=%+v", has, sel)
	}
	eventsBefore := selectionEvents

	// First Escape clears line selection, notifies OnLineSelection, and consumes the key.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if sel, has := d.SelectedLines(); has {
		t.Fatalf("Escape did not clear line selection: still selected %+v", sel)
	}
	if selectionEvents != eventsBefore+1 || lastSelection != (editor.DiffLineRange{}) {
		t.Fatalf("Escape did not notify OnLineSelection with cleared range: events=%d->%d last=%+v", eventsBefore, selectionEvents, lastSelection)
	}
	if outerEscapes != 1 {
		t.Fatalf("Escape with line selection leaked to outer container: outerEscapes=%d, want 1", outerEscapes)
	}

	// Second Escape now bubbles to the enclosing container.
	tt.Key(0, ui.KeyEscape)
	if outerEscapes != 2 {
		t.Fatalf("second Escape after clearing selection did not bubble: outerEscapes=%d, want 2", outerEscapes)
	}
}

func TestDiffViewerEscapeClearsLineSelectionAfterBlurDuringIMEComposition(t *testing.T) {
	for _, target := range []string{"outside", "splitter", "splitter round trip", "annotation", "annotation compose", "annotation round trip"} {
		t.Run(target, func(t *testing.T) {
			d := editor.DiffState{
				Old:             editor.NewBuffer("alpha\nbeta\ngamma\n"),
				New:             editor.NewBuffer("alpha\nbeta2\ngamma\n"),
				Editable:        true,
				LineSelection:   true,
				ExpandUnchanged: true,
			}
			outerEscapes := 0
			var outside, note, root ui.Element
			var c *ui.Context
			switch target {
			case "annotation", "annotation compose", "annotation round trip":
				d.Annotations = []editor.DiffAnnotation{{Side: editor.DiffNew, Line: 2, Height: 36}}
				d.RenderAnnotation = func(editor.DiffAnnotation) {
					note = ui.TextInput(ui.NewSignal("")).Label("Note")
				}
			}
			tt := tester(t, func() {
				ui.Column().Style(st.Size(st.Fill), st.Gap(8)).OnKey(func(k ui.KeyEvent) bool {
					if k.Key == ui.KeyEscape && k.Mods == 0 {
						outerEscapes++
						return true
					}
					return false
				}).Children(func() {
					c = ui.Current()
					outside = ui.Button("Outside")
					root = diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 180})
				})
			}, 720, 360)
			tt.SetLocale("en")
			tt.Frame()

			focusNativeCode(t, tt, "New text")
			if target == "annotation compose" {
				note.Focus()
				tt.Frame()
			}
			tt.Compose("ni", 2)
			client := tt.TextInputState().Client
			if client == nil {
				t.Fatal("missing input client")
			}
			if _, marked := client.MarkedRange(); !marked {
				t.Fatal("composition did not start")
			}
			switch target {
			case "outside":
				outside.Focus()
			case "splitter":
				if err := tt.Focus("Divider"); err != nil {
					t.Fatal(err)
				}
				if active, _ := tt.TextInputActive(); active || !tt.Focused("Divider") || d.ActiveSide() != editor.DiffNew {
					t.Fatal("divider did not blur new editor")
				}
			case "splitter round trip":
				// Let the grip take focus directly on press, then restore
				// the editor after release but before the frame is drawn.
				div, ok := tt.AccessByRole(ui.RoleSplitter, "Divider")
				if !ok {
					t.Fatal("missing divider")
				}
				root.KeepFocus()
				c.Post(func() {
					if !tt.Focused("Divider") {
						t.Error("divider never received focus")
					}
					d.Focus()
				})
				tt.ClickAt(div.Bounds.Center())
				if !tt.Focused("New text") {
					t.Fatal("editor did not regain focus before painting")
				}
			case "annotation", "annotation round trip":
				note.Focus()
				if !note.Focused() {
					t.Fatal("note did not receive focus")
				}
				if target == "annotation round trip" {
					d.Focus()
					if !tt.Focused("New text") {
						t.Fatal("annotation did not return focus to editor")
					}
				}
			}
			tt.Frame()

			// Select a line in the diff gutter, then press Escape.
			newPane, ok := tt.AccessByRole(ui.RoleTextField, "New text")
			if !ok {
				t.Fatal("missing New text pane")
			}
			gutterPt := ui.Point{
				X: newPane.Bounds.X + 18,
				Y: newPane.Bounds.Y + float32(d.LineTop(editor.DiffNew, 1)-d.ScrollY()) + 8,
			}
			tt.ClickAt(gutterPt)
			tt.Frame()
			if active, _ := tt.TextInputActive(); !active || !tt.Focused("New text") {
				t.Fatal("gutter did not focus new editor")
			}
			if sel, has := d.SelectedLines(); !has || sel.Side != editor.DiffNew || sel.Start != 1 || sel.End != 1 {
				t.Fatalf("gutter click did not select New line 1: has=%t sel=%+v", has, sel)
			}

			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if sel, has := d.SelectedLines(); has {
				t.Fatalf("Escape after IME blur did not clear line selection: still selected %+v", sel)
			}
			if outerEscapes != 0 {
				t.Fatalf("Escape after IME blur leaked to outer container: outerEscapes=%d, want 0", outerEscapes)
			}

			tt.Key(0, ui.KeyEscape)
			if outerEscapes != 1 {
				t.Fatalf("second Escape after clearing selection did not bubble: outerEscapes=%d, want 1", outerEscapes)
			}
		})
	}
}
