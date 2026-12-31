package changespanel_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func editData() changespanel.Data {
	return changespanel.Data{
		Files: []changespanel.File{{Path: "a", NewText: "first\nsecond\nfollowing"}},
		Notes: []changespanel.ReviewNote{{ID: "one", Path: "a", Line: 1, Body: "Review 这行"}},
	}
}

func settleNote(tt *ui.Tester) {
	for range 5 {
		tt.Frame()
	}
}

func TestNoteEditFinish(t *testing.T) {
	for _, action := range []string{"Done", "Escape", "Ctrl", "Cmd", "clear", "unchanged", "copy", "send", "collapse", "unmount", "scope"} {
		t.Run(action, func(t *testing.T) {
			d := editData()
			src := ui.NewSignal(&d)
			show := ui.NewSignal(true)
			var state changespanel.State
			state.ExpandAll(d.Files)
			var calls []string
			var sent []changespanel.ReviewNote
			tt := panelTester(t, func() {
				ui.Show(show, func() {
					changespanel.Panel(&state, src, changespanel.Options{
						Prefs:       &changespanel.Prefs{IndexClosed: true},
						OnEditNote:  func(id, body string) { calls = append(calls, id+"/"+body) },
						OnSendNotes: func(n []changespanel.ReviewNote) { sent = n },
					})
				})
			}, 800, 700)
			tt.SetLocale("en")
			settleNote(tt)
			original := d.Notes[0].Body
			body, _ := tt.Find(original)
			before := findAccessLineContaining(t, tt, "following")
			clickCenter(t, tt, ui.RoleButton, "Edit note")
			settleNote(tt)
			field, ok := tt.AccessByRole(ui.RoleTextField, "Edit note")
			if !ok || !field.Focused || field.Value != original || field.Bounds.X != body.X || field.Bounds.W != body.W {
				t.Fatalf("editor %+v, original %+v", field, body)
			}
			want := original + "!"
			if action == "clear" {
				tt.Key(ui.Ctrl, ui.KeyA)
				tt.Key(0, ui.KeyBackspace)
			} else if action != "unchanged" {
				tt.Type("!")
			}
			tt.Frame()
			if len(calls) != 0 {
				t.Fatal("early edit")
			}
			switch action {
			case "Done":
				clickCenter(t, tt, ui.RoleButton, "Done")
			case "Ctrl":
				tt.Key(ui.Ctrl, ui.KeyEnter)
			case "Cmd":
				tt.Key(ui.Super, ui.KeyEnter)
			case "copy":
				clickCenter(t, tt, ui.RoleButton, "Copy all notes")
			case "send":
				clickCenter(t, tt, ui.RoleButton, "Send to chat (1)")
			case "collapse":
				state.CollapseAll(d.Files)
			case "scope":
				next := d
				next.ScopeOptions = []changespanel.Scope{changespanel.ScopeBranch}
				next.Notes = nil
				src.Set(&next)
			case "unmount":
				show.Set(false)
			default:
				tt.Key(0, ui.KeyEscape)
			}
			settleNote(tt)
			if action == "clear" || action == "unchanged" {
				if len(calls) != 0 || !tt.HasExactText(original) {
					t.Fatalf("original lost, calls %v", calls)
				}
				return
			}
			if !slices.Equal(calls, []string{"one/" + want}) || d.Notes[0].Body != original {
				t.Fatalf("calls %v, source %v", calls, d.Notes)
			}
			switch action {
			case "collapse", "scope", "unmount":
				return
			case "copy":
				if !strings.Contains(tt.Clipboard(), want) {
					t.Fatal(tt.Clipboard())
				}
			case "send":
				if len(sent) != 1 || sent[0].Body != want {
					t.Fatal(sent)
				}
			default:
				if !tt.Focused("Edit note") {
					t.Fatal("pencil lost focus")
				}
				clickCenter(t, tt, ui.RoleButton, "Send to chat (1)")
				if len(sent) != 1 || sent[0].Body != want {
					t.Fatal(sent)
				}
			}
			if !tt.HasExactText(want) {
				t.Fatal("delayed host reverted note")
			}
			next := editData()
			next.Notes[0].Body = want
			src.Set(&next)
			settleNote(tt)
			if got := findAccessLineContaining(t, tt, "following"); got.Y != before.Y {
				t.Fatalf("code moved from %v to %v", before, got)
			}
		})
	}
}

func TestNoteEditInvalidation(t *testing.T) {
	for _, action := range []string{"file", "removed", "switch", "draft"} {
		t.Run(action, func(t *testing.T) {
			d := editData()
			if action == "switch" {
				d.Notes = append(d.Notes, changespanel.ReviewNote{ID: "two", Path: "a", Line: 2, Body: "other"})
			}
			var state changespanel.State
			state.ExpandAll(d.Files)
			var calls []string
			tt, src := reviewPanel(t, &state, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{OnAddNote: func(changespanel.ReviewNote) {}, OnEditNote: func(id, body string) { calls = append(calls, id+"/"+body) }})
			clickCenter(t, tt, ui.RoleButton, "Edit note")
			settleNote(tt)
			tt.Type("!")
			tt.Compose("pin", 3)
			for _, k := range []struct {
				mods ui.Modifiers
				key  ui.Key
			}{{0, ui.KeyEscape}, {ui.Ctrl, ui.KeyEnter}, {ui.Super, ui.KeyEnter}} {
				tt.Compose("pin", 3)
				tt.KeyPress(k.mods, k.key)
				tt.KeyRelease(k.mods, k.key)
			}
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleTextField, "Edit note"); !ok || len(calls) > 0 {
				t.Fatal("composition interrupted")
			}
			tt.Compose("", 0)
			switch action {
			case "switch":
				clickCenter(t, tt, ui.RoleButton, "Edit note")
				settleNote(tt)
				if field, ok := tt.AccessByRole(ui.RoleTextField, "Edit note"); !ok || field.Value != "other" || !field.Focused {
					t.Fatalf("second editor %+v", field)
				}
			case "draft":
				line := findAccessLineContaining(t, tt, "second")
				tt.ClickAt(ui.Point{X: line.X - 12, Y: line.Center().Y})
				tt.Frame()
				clickCenter(t, tt, ui.RoleButton, "Add note")
				settleNote(tt)
				tt.Key(0, ui.KeyEscape)
				settleNote(tt)
				if _, ok := tt.AccessByRole(ui.RoleTextField, "Add note"); ok {
					t.Fatal("empty draft survived Escape")
				}
				tt.ClickAt(gutterPoint(t, tt, "second"))
				tt.Frame()
				clickCenter(t, tt, ui.RoleButton, "Add note")
				settleNote(tt)
				tt.Type("keep")
				tt.Key(0, ui.KeyEscape)
				settleNote(tt)
				if field, ok := tt.AccessByRole(ui.RoleTextField, "Add note"); !ok || field.Value != "keep" || field.Focused || !tt.Focused("New text") {
					t.Fatalf("draft %+v", field)
				}
			default:
				next := editData()
				if action == "file" {
					next.Files[0].NewText = "changed"
				} else {
					next.Notes = nil
				}
				src.Set(&next)
				settleNote(tt)
				tt.Resize(360, 600)
				settleNote(tt)
				dismiss, _ := tt.AccessByRole(ui.RoleButton, "Close")
				copyBtn, _ := tt.AccessByRole(ui.RoleButton, "Copy")
				testkit.AssertButtonOrder(t, ui.LeftToRight, dismiss.Bounds, copyBtn.Bounds)
				clickCenter(t, tt, ui.RoleButton, "Copy")
				if tt.Clipboard() != "Review 这行!" || len(calls) > 0 {
					t.Fatalf("copy %q calls %v", tt.Clipboard(), calls)
				}
				return
			}
			if !slices.Equal(calls, []string{"one/Review 这行!"}) {
				t.Fatal(calls)
			}
		})
	}
}

func TestNoteEditUnavailable(t *testing.T) {
	for _, noID := range []bool{false, true} {
		d := editData()
		var state changespanel.State
		state.ExpandAll(d.Files)
		var o changespanel.Options
		if noID {
			d.Notes[0].ID = ""
			o.OnEditNote = func(string, string) { t.Fatal("unexpected edit") }
		}
		tt, _ := reviewPanel(t, &state, &d, &changespanel.Prefs{}, o)
		if tt.HasText("Edit note") {
			t.Fatal("unexpected pencil")
		}
	}
}

func TestNoteEditSelection(t *testing.T) {
	d := editData()
	var state changespanel.State
	state.ExpandAll(d.Files)
	tt, _ := reviewPanel(t, &state, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{OnEditNote: func(string, string) { t.Fatal("unexpected edit") }})
	body, _ := tt.Find(d.Notes[0].Body)
	start := ui.Point{X: body.X + 1, Y: body.Center().Y}
	tt.ClickAt(start)
	tt.ClickAt(start)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, "Edit note"); ok {
		t.Fatal("double-click started editing")
	}
	tt.Drag(start, body.Center())
	tt.Key(ui.Ctrl, ui.KeyC)
	tt.Frame()
	if !strings.Contains(tt.Clipboard(), "Review") {
		t.Fatalf("selection copied %q", tt.Clipboard())
	}
}

func TestNoteEditPendingSnapshots(t *testing.T) {
	d := editData()
	var state changespanel.State
	state.ExpandAll(d.Files)
	var edits []string
	var sent string
	tt, src := reviewPanel(t, &state, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{
		OnEditNote:  func(_, body string) { edits = append(edits, body) },
		OnSendNotes: func(notes []changespanel.ReviewNote) { sent = notes[0].Body },
	})
	for _, add := range []string{"!", "?"} {
		clickCenter(t, tt, ui.RoleButton, "Edit note")
		settleNote(tt)
		tt.Type(add)
		tt.Key(0, ui.KeyEscape)
		settleNote(tt)
		clickCenter(t, tt, ui.RoleButton, "Send to chat (1)")
		state.Refresh()
		settleNote(tt)
	}
	if !slices.Equal(edits, []string{"Review 这行!", "Review 这行!?"}) {
		t.Fatal(edits)
	}
	for _, body := range []string{edits[0], edits[1], "host replacement"} {
		next := editData()
		next.Notes[0].Body = body
		src.Set(&next)
		settleNote(tt)
		clickCenter(t, tt, ui.RoleButton, "Send to chat (1)")
		if body == edits[0] {
			body = edits[1]
		}
		if sent != body || !tt.HasExactText(body) {
			t.Fatalf("sent %q, want %q", sent, body)
		}
	}
}

func TestNoteEditHostEcho(t *testing.T) {
	for _, collapse := range []bool{false, true} {
		d := editData()
		var state changespanel.State
		state.ExpandAll(d.Files)
		var src *ui.Signal[*changespanel.Data]
		var tt *ui.Tester
		tt, src = reviewPanel(t, &state, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{
			OnEditNote: func(_, body string) {
				next := editData()
				next.Notes[0].Body = body
				src.Set(&next)
			},
		})
		clickCenter(t, tt, ui.RoleButton, "Edit note")
		settleNote(tt)
		tt.Type("!")
		if collapse {
			state.SetExpanded("a", false)
		} else {
			tt.Key(0, ui.KeyEscape)
		}
		settleNote(tt)
		if src.Peek().Notes[0].Body != "Review 这行!" || (!collapse && !tt.Focused("Edit note")) {
			t.Fatal("edit or pencil focus lost")
		}
	}
}

func TestNoteEditHeight(t *testing.T) {
	for _, lines := range []int{1, 6, 30} {
		d := editData()
		d.Notes[0].Body = strings.Repeat("A complete line.\n", lines-1) + "Last line"
		var state changespanel.State
		state.ExpandAll(d.Files)
		src := ui.NewSignal(&d)
		tt := panelTester(t, func() {
			changespanel.Panel(&state, src, changespanel.Options{Prefs: &changespanel.Prefs{IndexClosed: true}, OnEditNote: func(string, string) {}})
		}, 800, 1000)
		tt.SetLocale("en")
		settleNote(tt)
		before := findAccessLineContaining(t, tt, "following")
		body, _ := tt.Find(d.Notes[0].Body)
		clickCenter(t, tt, ui.RoleButton, "Edit note")
		settleNote(tt)
		field, ok := tt.AccessByRole(ui.RoleTextField, "Edit note")
		after := findAccessLineContaining(t, tt, "following")
		if !ok || field.Bounds.W != body.W || field.Bounds.X != body.X || field.Bounds.Y != body.Y || field.Bounds.H > 190 || lines < 10 && after.Y != before.Y {
			t.Errorf("%d lines: body %+v, editor %+v, following line moved from %v to %v", lines, body, field.Bounds, before.Y, after.Y)
		}
		tt.Key(0, ui.KeyEscape)
		settleNote(tt)
		if got := findAccessLineContaining(t, tt, "following"); got.Y != before.Y {
			t.Errorf("after leaving editor: got %v, want %v", got.Y, before.Y)
		}
	}
}

func TestNoteEditTrayPreview(t *testing.T) {
	d := editData()
	var state changespanel.State
	state.ExpandAll(d.Files)
	state.NotesOpen = true
	var edits int
	tt, _ := reviewPanel(t, &state, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{
		OnEditNote: func(string, string) { edits++ },
	})
	count := 0
	for _, item := range tt.AccessAll() {
		if item.Role == ui.RoleButton && item.Name == "Edit note" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("found %d edit buttons", count)
	}
	clickCenter(t, tt, ui.RoleButton, "Edit note")
	settleNote(tt)
	tt.Type("!")
	tt.Frame()
	if _, ok := tt.AccessNamed("Review 这行!"); edits != 0 || !ok || tt.HasExactText("Review 这行") {
		t.Fatalf("tray did not preview the edit, calls %d", edits)
	}
}

func TestDoneDoesNotExposeDelete(t *testing.T) {
	d := editData()
	var state changespanel.State
	state.ExpandAll(d.Files)
	tt := panelTester(t, func() {
		changespanel.Panel(&state, ui.NewSignal(&d), changespanel.Options{
			Prefs:      &changespanel.Prefs{IndexClosed: true},
			OnEditNote: func(string, string) {}, OnDeleteNote: func(string) { t.Error("second click deleted note") },
		})
	}, 360, 600)
	tt.SetLocale("en")
	settleNote(tt)
	clickCenter(t, tt, ui.RoleButton, "Edit note")
	settleNote(tt)
	tt.Type("!")
	done, ok := tt.AccessByRole(ui.RoleButton, "Done")
	if !ok {
		t.Fatal("missing Done")
	}
	clickCenter(t, tt, ui.RoleButton, "Done")
	settleNote(tt)
	del, ok := tt.AccessByRole(ui.RoleButton, "Delete note")
	if !ok || !done.Bounds.Intersect(del.Bounds).Empty() {
		t.Fatalf("Done %v became Delete %v", done.Bounds, del.Bounds)
	}
}

func TestNoteDoneClickSeries(t *testing.T) {
	for _, next := range []string{"repeat", "delete", "fresh", "keyboard"} {
		t.Run(next, func(t *testing.T) {
			d := editData()
			var state changespanel.State
			state.ExpandAll(d.Files)
			var edits []string
			tt, _ := reviewPanel(t, &state, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{
				OnEditNote:   func(_ string, body string) { edits = append(edits, body) },
				OnDeleteNote: func(string) { t.Error("repeat deleted the note") },
			})
			pencil, ok := tt.AccessByRole(ui.RoleButton, "Edit note")
			if !ok {
				t.Fatal("missing pencil")
			}
			tt.ClickAt(pencil.Bounds.Center())
			settleNote(tt)
			tt.Type("!")
			done, ok := tt.AccessByRole(ui.RoleButton, "Done")
			if !ok {
				t.Fatal("missing Done")
			}
			p := done.Bounds.Intersect(pencil.Bounds).Center()
			tt.ClickAt(p)
			pencil, ok = tt.AccessByRole(ui.RoleButton, "Edit note")
			if !ok || !pencil.Bounds.Contains(p) {
				t.Fatalf("pencil did not replace Done at %v: %v", p, pencil.Bounds)
			}
			switch next {
			case "repeat":
				tt.ClickCount(p, 2)
			case "delete":
				del, ok := tt.AccessByRole(ui.RoleButton, "Delete note")
				if !ok {
					t.Fatal("missing Delete note")
				}
				tt.ClickCount(del.Bounds.Center(), 2)
			case "fresh":
				tt.ClickAt(p)
			case "keyboard":
				tt.Key(0, ui.KeyEnter)
			}
			settleNote(tt)
			want := d.Notes[0].Body + "!"
			field, editing := tt.AccessByRole(ui.RoleTextField, "Edit note")
			if !slices.Equal(edits, []string{want}) || editing != (next == "fresh" || next == "keyboard") {
				t.Fatalf("edits=%v editing=%t", edits, editing)
			}
			if editing && (!field.Focused || field.Value != want) {
				t.Fatalf("reopened editor focused=%t value=%q", field.Focused, field.Value)
			}
		})
	}
}
