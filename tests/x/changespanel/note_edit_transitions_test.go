package changespanel_test

import (
	"reflect"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func startNoteEdit(t *testing.T, tt *ui.Tester) {
	t.Helper()
	clickCenter(t, tt, ui.RoleButton, "Edit note")
	settleNote(tt)
	tt.Type("!")
	tt.Frame()
}

func TestNoteEditRecheckAfterSave(t *testing.T) {
	for _, action := range []string{"replace", "remove", "file", "selection", "gutter"} {
		t.Run(action, func(t *testing.T) {
			d := editData()
			other := changespanel.ReviewNote{ID: "two", Path: "a", Line: 2, Body: "original target"}
			d.Notes = append(d.Notes, other)
			var state changespanel.State
			state.ExpandAll(d.Files)
			var src *ui.Signal[*changespanel.Data]
			var tt *ui.Tester
			saved := false
			tt, src = reviewPanel(t, &state, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{
				OnAddNote: func(changespanel.ReviewNote) {},
				OnEditNote: func(id, body string) {
					saved = id == "one" && body == "Review 这行!"
					next := editData()
					next.Notes[0].Body = body
					if action != "remove" {
						other.Body = "latest target"
						next.Notes = append(next.Notes, other)
					}
					if action != "replace" && action != "remove" {
						next.Files[0].NewText = "changed"
					}
					src.Set(&next)
				},
			})
			startNoteEdit(t, tt)
			switch action {
			case "selection":
				tt.ClickAt(gutterPoint(t, tt, "second"))
				tt.Frame()
				clickCenter(t, tt, ui.RoleButton, "Add note")
			case "gutter":
				p := gutterPoint(t, tt, "second")
				p.X = 9
				tt.MoveTo(p)
				tt.Frame()
				tt.ClickAt(p)
			default:
				clickCenter(t, tt, ui.RoleButton, "Edit note")
			}
			settleNote(tt)
			field, editing := tt.AccessByRole(ui.RoleTextField, "Edit note")
			_, adding := tt.AccessByRole(ui.RoleTextField, "Add note")
			if !saved || tt.HasText("The document changed") || adding || editing != (action == "replace") || editing && field.Value != "latest target" {
				t.Fatalf("saved %v, editing %v value %q, adding %v, texts %v", saved, editing, field.Value, adding, tt.Texts())
			}
		})
	}
}

func TestNoteEditHidden(t *testing.T) {
	for _, hide := range []string{"search", "tests", "noise", "context"} {
		t.Run(hide, func(t *testing.T) {
			d := editData()
			f := &d.Files[0]
			state := changespanel.State{NoiseGroupOpen: true}
			prefs := &changespanel.Prefs{IndexClosed: true}
			switch hide {
			case "noise":
				f.Path = "go.sum"
				f.IsGenerated = true
			case "tests":
				f.IsTest = true
				f.Path = "a_test.go"
			case "context":
				tail := strings.Repeat("\nunchanged", 14)
				f.OldText = "old" + tail
				f.NewText = "new" + tail
				d.Notes[0].Line = 12
				state.ShowFullFile = map[string]bool{"a": true}
			}
			d.Notes[0].Path = f.Path
			state.ExpandAll(d.Files)
			var saved []string
			tt, _ := reviewPanel(t, &state, &d, prefs, changespanel.Options{OnEditNote: func(_, text string) { saved = append(saved, text) }})
			startNoteEdit(t, tt)
			state.NoiseGroupOpen = false
			prefs.HideTests = true
			state.ShowFullFile = nil
			if hide == "search" {
				state.FilterQuery = "no-match"
			}
			state.Refresh()
			settleNote(tt)
			_, visible := tt.AccessByRole(ui.RoleTextField, "Edit note")
			if visible || len(saved) != 1 || saved[0] != "Review 这行!" {
				t.Fatalf("visible %v saved %v", visible, saved)
			}
		})
	}
}

func TestNoteEditSnapshotDuringEdit(t *testing.T) {
	d := editData()
	var state changespanel.State
	state.ExpandAll(d.Files)
	var sent string
	tt, src := reviewPanel(t, &state, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{
		OnEditNote: func(string, string) {}, OnSendNotes: func(notes []changespanel.ReviewNote) { sent = notes[0].Body },
	})
	startNoteEdit(t, tt)
	before, _ := tt.AccessByRole(ui.RoleTextField, "Edit note")
	tt.Compose("ni", 2)
	next := editData()
	next.Notes[0].Body = "remote"
	src.Set(&next)
	settleNote(tt)
	after, ok := tt.AccessByRole(ui.RoleTextField, "Edit note")
	if !ok || before.ID != after.ID || !after.Focused {
		t.Errorf("editor replaced: %v -> %v", before.ID, after.ID)
	}
	tt.Compose("", 0)
	clickCenter(t, tt, ui.RoleButton, "Send to chat (1)")
	if sent != "Review 这行!" {
		t.Errorf("sent %q", sent)
	}
}

func TestNoteEditPendingRevert(t *testing.T) {
	d := editData()
	var state changespanel.State
	state.ExpandAll(d.Files)
	tt, src := reviewPanel(t, &state, &d, &changespanel.Prefs{}, changespanel.Options{OnEditNote: func(string, string) {}})
	startNoteEdit(t, tt)
	tt.Key(0, ui.KeyEscape)
	settleNote(tt)
	clickCenter(t, tt, ui.RoleButton, "Edit note")
	settleNote(tt)
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyEscape)
	settleNote(tt)
	next := editData()
	next.Notes[0].Body += "!"
	src.Set(&next)
	settleNote(tt)
	if !tt.HasExactText(next.Notes[0].Body) {
		t.Fatal("host update hidden by reverted edit")
	}
}

func TestNoteEditUnrelatedCard(t *testing.T) {
	d := editData()
	d.Files = append(d.Files, changespanel.File{Path: "b", NewText: "other"})
	d.Notes = append(d.Notes, changespanel.ReviewNote{ID: "two", Path: "b", Line: 1, Body: "kept"})
	var state changespanel.State
	state.ExpandAll(d.Files)
	tt, src := reviewPanel(t, &state, &d, &changespanel.Prefs{}, changespanel.Options{OnEditNote: func(string, string) {}, OnDeleteNote: func(string) {}})
	startNoteEdit(t, tt)
	before, _ := tt.AccessByRole(ui.RoleButton, "Delete note")
	next := d
	next.Notes = next.Notes[1:]
	src.Set(&next)
	settleNote(tt)
	after, ok := tt.AccessByRole(ui.RoleButton, "Delete note")
	if !ok || before.ID != after.ID {
		t.Fatal("unrelated action remounted")
	}
}

func TestNoteEditCopyReceipt(t *testing.T) {
	for _, echo := range []bool{true, false} {
		d := editData()
		staged := false
		d.AllowStaging = true
		d.Notes[0].Staged = &staged
		var state changespanel.State
		state.ExpandAll(d.Files)
		var tt *ui.Tester
		var src *ui.Signal[*changespanel.Data]
		tt, src = reviewPanel(t, &state, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{OnEditNote: func(_, body string) {
			if echo {
				next := editData()
				side := false
				next.AllowStaging = true
				next.Notes[0].Staged = &side
				next.Notes[0].Body = body
				src.Set(&next)
			}
		}})
		startNoteEdit(t, tt)
		if err := tt.Focus("Copy all notes"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEnter)
		settleNote(tt)
		refreshed := *src.Peek()
		refreshed.Notes = []changespanel.ReviewNote{refreshed.Notes[0]}
		side := false
		refreshed.Notes[0].Staged = &side
		src.Set(&refreshed)
		state.Refresh()
		settleNote(tt)
		if !tt.HasText("Copied") || !tt.Focused("Copy all notes") || !strings.Contains(tt.Clipboard(), "Review 这行!") {
			t.Errorf("echo %v, focus %v, texts %v", echo, tt.Focused("Copy all notes"), tt.Texts())
		}
	}
}

func TestNoteEditHeldKeys(t *testing.T) {
	for _, target := range []string{"Edit note", "Done", "Delete note", "escape", "draft", "newline"} {
		t.Run(target, func(t *testing.T) {
			d := editData()
			var state changespanel.State
			state.ExpandAll(d.Files)
			src := ui.NewSignal(&d)
			var escapes, deletes int
			tt := panelTester(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).OnKey(func(k ui.KeyEvent) bool {
					if k.Key == ui.KeyEscape {
						escapes++
						return true
					}
					return false
				}).Children(func() {
					changespanel.Panel(&state, src, changespanel.Options{OnEditNote: func(string, string) {}, OnDeleteNote: func(string) { deletes++ }, OnAddNote: func(changespanel.ReviewNote) {}})
				})
			}, 800, 700)
			tt.SetLocale("en")
			settleNote(tt)
			key := ui.KeyEnter
			switch target {
			case "Done", "escape", "newline":
				startNoteEdit(t, tt)
			case "draft":
				tt.ClickAt(gutterPoint(t, tt, "second"))
				tt.Frame()
				clickCenter(t, tt, ui.RoleButton, "Add note")
				settleNote(tt)
				tt.Type("draft")
			}
			if target == "escape" || target == "draft" {
				key = ui.KeyEscape
			} else if target != "newline" {
				if err := tt.Focus(target); err != nil {
					t.Fatal(err)
				}
			}
			tt.KeyPress(0, key)
			settleNote(tt)
			for range 2 {
				tt.KeyRepeat(0, key)
				tt.Frame()
			}
			tt.KeyRelease(0, key)
			settleNote(tt)
			field, editing := tt.AccessByRole(ui.RoleTextField, "Edit note")
			if escapes != 0 || target == "Delete note" && deletes != 1 || target == "Done" && editing || target == "Edit note" && field.Value != d.Notes[0].Body || target == "newline" && field.Value != d.Notes[0].Body+"!\n" {
				t.Fatalf("escapes %d deletions %d editing %v value %q", escapes, deletes, editing, field.Value)
			}
		})
	}
}

func TestNoteEditScopeAndFocus(t *testing.T) {
	for _, action := range []string{"menu", "unmount", "focus"} {
		t.Run(action, func(t *testing.T) {
			d := editData()
			var state changespanel.State
			state.ExpandAll(d.Files)
			show := ui.NewSignal(true)
			src := ui.NewSignal(&d)
			var order []string
			tt := panelTester(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					other := button.Button("External", button.Options{}).OnClick(func() {
						src.Set(&changespanel.Data{Scope: changespanel.ScopeBranch})
						show.Set(false)
					})
					ui.Show(show, func() {
						changespanel.Panel(&state, src, changespanel.Options{
							OnEditNote: func(_, body string) {
								order = append(order, body)
								if action == "focus" {
									other.Focus()
								}
							},
							OnScopeChange: func(scope changespanel.Scope) { order = append(order, string(scope)) },
						})
					})
				})
			}, 800, 700)
			tt.SetLocale("en")
			settleNote(tt)
			startNoteEdit(t, tt)
			want := []string{"Review 这行!"}
			switch action {
			case "menu":
				clickCenter(t, tt, ui.RoleMenuButton, "Uncommitted")
				clickCenter(t, tt, ui.RoleMenuItemRadio, "Branch vs base")
				want = append(want, string(changespanel.ScopeBranch))
			case "unmount":
				clickCenter(t, tt, ui.RoleButton, "External")
			case "focus":
				tt.Key(0, ui.KeyEscape)
			}
			settleNote(tt)
			if !reflect.DeepEqual(order, want) || action == "focus" && !tt.Focused("External") {
				t.Fatalf("order %v, external focus %v", order, tt.Focused("External"))
			}
		})
	}
}

func TestNoteEditSendMetadata(t *testing.T) {
	d := editData()
	d.AllowStaging = true
	d.Files[0].OldText = "before\nprior\nfollowing"
	d.Files[0].Revision = "rev"
	side := false
	old := changespanel.ReviewNote{ID: "old", Path: "a", Line: 1, EndLine: 2, OldSide: true, Staged: &side, Body: "review", Revision: "rev", Snippet: "before\nprior"}
	n := d.Notes[0]
	n.Staged = &side
	n.Revision = "rev"
	n.Snippet = "first"
	d.Notes = []changespanel.ReviewNote{n, old}
	var state changespanel.State
	state.ExpandAll(d.Files)
	var sent []changespanel.ReviewNote
	h := testkit.New(t, func() {
		changespanel.Panel(&state, ui.NewSignal(&d), changespanel.Options{OnEditNote: func(string, string) {}, OnSendNotes: func(notes []changespanel.ReviewNote) { sent = notes }})
	}, testkit.WithSize(800, 700))
	tt := h.Tester
	tt.SetLocale("en")
	settleNote(tt)
	startNoteEdit(t, tt)
	clickCenter(t, tt, ui.RoleButton, "Send to chat (2)")
	n.Body += "!"
	if !reflect.DeepEqual(sent, []changespanel.ReviewNote{n, old}) {
		t.Fatalf("sent %+v", sent)
	}
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 60)
}

func TestNoteEditCompositionOwnsSubmit(t *testing.T) {
	d := editData()
	var state changespanel.State
	state.ExpandAll(d.Files)
	src := ui.NewSignal(&d)
	var submitted int
	tt := panelTester(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).OnKey(func(k ui.KeyEvent) bool {
			if k.Mods == ui.Cmd && k.Key == ui.KeyEnter {
				submitted++
				return true
			}
			return false
		}).Children(func() {
			changespanel.Panel(&state, src, changespanel.Options{OnEditNote: func(string, string) { submitted++ }})
		})
	}, 800, 700)
	tt.SetLocale("en")
	settleNote(tt)
	startNoteEdit(t, tt)
	tt.Compose("pin", 3)
	tt.KeyPress(ui.Cmd, ui.KeyEnter)
	tt.KeyRelease(ui.Cmd, ui.KeyEnter)
	tt.Type("拼")
	field, ok := tt.AccessByRole(ui.RoleTextField, "Edit note")
	if submitted != 0 || !ok || field.Value != "Review 这行!拼" {
		t.Fatalf("submissions %d, value %q", submitted, field.Value)
	}
}
