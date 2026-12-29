package changespanel_test

import (
	"runtime"
	"strings"
	"testing"
	"unicode/utf8"
	"unsafe"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func TestReviewNoteContinuity(t *testing.T) {
	f := changespanel.File{Path: "a", Revision: "one", OldText: "before", NewText: "after"}
	note := changespanel.ReviewNote{ID: "id", Path: "a", Line: 1, Body: "keep"}
	d := changespanel.Data{Files: []changespanel.File{f}, Notes: []changespanel.ReviewNote{note}}
	var st changespanel.State
	st.ExpandAll(d.Files)
	var sent []changespanel.ReviewNote
	var deleted string
	tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{}, changespanel.Options{
		OnSendNotes:  func(notes []changespanel.ReviewNote) { sent = notes },
		OnDeleteNote: func(id string) { deleted = id },
	})
	f.Revision = "two"
	src.Set(&changespanel.Data{Files: []changespanel.File{f}, Notes: d.Notes})
	tt.Frame()
	if !tt.HasText("keep") {
		t.Error("revision alone hid the inline comment")
	}
	f.NewText = "replacement"
	st.NotesOpen = true
	src.Set(&changespanel.Data{Files: []changespanel.File{f}, Notes: d.Notes})
	tt.Frame()
	if !tt.HasText("The document changed. Notes still belong to their original version.") {
		t.Errorf("missing warning: %v", tt.Texts())
	}
	if jump, ok := tt.AccessByRole(ui.RoleButton, "a:1"); !ok || !jump.Disabled {
		t.Error("changed text allowed a jump")
	}
	if !tt.HasText("Copy") {
		t.Fatal("missing copy action")
	}
	clickCenter(t, tt, ui.RoleButton, "Copy")
	if tt.Clipboard() != "keep" {
		t.Errorf("copied %q", tt.Clipboard())
	}
	if len(sent) != 0 || d.Notes[0] != note {
		t.Fatal("updated host state")
	}
	clickCenter(t, tt, ui.RoleButton, "Send to chat (1)")
	if len(sent) != 1 || sent[0].Revision != "one" || sent[0].Snippet != "after" || d.Notes[0] != note {
		t.Fatalf("incorrect source snapshot: %+v", sent)
	}
	src.Set(&d)
	tt.Frame()
	if jump, ok := tt.AccessByRole(ui.RoleButton, "a:1"); !ok || jump.Disabled {
		t.Error("original text did not restore the jump")
	}
	src.Set(&changespanel.Data{Files: []changespanel.File{f}, Notes: d.Notes})
	tt.Frame()
	clickCenter(t, tt, ui.RoleButton, "Delete note")
	if deleted != note.ID {
		t.Error("could not remove old note")
	}
}

func TestReviewNoteExcerpts(t *testing.T) {
	f := changespanel.File{Path: "a", Revision: "one", OldText: "skip\nold\ntext\nend", NewText: strings.Repeat("界", 2000)}
	d := changespanel.Data{Files: []changespanel.File{f}, Notes: []changespanel.ReviewNote{
		{ID: "old", Path: "a", OldSide: true, Line: 2, EndLine: 3},
		{ID: "new", Path: "a", Line: 1},
		{ID: "host", Path: "a", Line: 1, Revision: "original", Snippet: "supplied"},
	}}
	var sent []changespanel.ReviewNote
	tt, _ := reviewPanel(t, &changespanel.State{}, &d, &changespanel.Prefs{}, changespanel.Options{OnSendNotes: func(notes []changespanel.ReviewNote) { sent = notes }})
	clickCenter(t, tt, ui.RoleButton, "Send to chat (3)")
	if len(sent) != 3 || sent[0].Snippet != "old\ntext" || len(sent[1].Snippet) != 4095 || !utf8.ValidString(sent[1].Snippet) || sent[2] != d.Notes[2] {
		t.Fatalf("incorrect excerpts: %+v", sent)
	}
}

func TestReviewNoteScopeReturn(t *testing.T) {
	f := changespanel.File{Path: "a", Revision: "one", NewText: "after"}
	note := changespanel.ReviewNote{ID: "id", Path: "a", Line: 1, Body: "keep", Revision: "one", Snippet: "after"}
	d := changespanel.Data{Scope: changespanel.ScopeUncommitted, Files: []changespanel.File{f}, Notes: []changespanel.ReviewNote{note}}
	var st changespanel.State
	st.ExpandAll(d.Files)
	tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{}, changespanel.Options{})
	f.Revision = "two"
	updated := d
	updated.Files = []changespanel.File{f}
	src.Set(&updated)
	tt.Frame()
	src.Set(&changespanel.Data{Scope: changespanel.ScopeTurn, Files: d.Files})
	tt.Frame()
	src.Set(&updated)
	tt.Frame()
	if !tt.HasText("keep") {
		t.Fatal("switching scopes lost the unchanged inline anchor")
	}
}

func TestReviewReusedNoteID(t *testing.T) {
	for _, change := range []string{"path", "root", "line", "range", "side", "revision", "stage"} {
		t.Run(change, func(t *testing.T) {
			f := changespanel.File{Path: "a", Revision: "one", NewText: "first\nsecond", OldText: "base"}
			n := changespanel.ReviewNote{ID: "same", Path: "a", Line: 1, Body: "note", Staged: new(false)}
			d := changespanel.Data{AllowStaging: true, Files: []changespanel.File{f}, Notes: []changespanel.ReviewNote{n}}
			var st changespanel.State
			st.ExpandAll(d.Files)
			var sent []changespanel.ReviewNote
			tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{}, changespanel.Options{OnSendNotes: func(ns []changespanel.ReviewNote) { sent = ns }})
			updated := d
			want := "replacement"
			switch change {
			case "path":
				f.Path = "b"
				n.Path = f.Path
			case "root":
				updated.RootPath = "other"
			case "line":
				n.Line = 2
				want = "second"
			case "range":
				n.EndLine = 2
				want = "first\nsecond"
			case "side":
				n.OldSide = true
				want = "base"
			case "revision":
				n.Revision = "two"
			case "stage":
				n.Staged = new(true)
				f.Staged = true
			}
			if want == "replacement" {
				f.NewText = want
				f.Revision = "two"
			}
			updated.Files = []changespanel.File{f}
			if change == "stage" {
				updated.Files = append(updated.Files, d.Files[0])
			}
			updated.Notes = []changespanel.ReviewNote{n}
			st.ExpandAll(updated.Files)
			src.Set(&updated)
			tt.Frame()
			tt.Frame()
			if !tt.HasExactText("note") {
				t.Error("replacement did not appear inline")
			}
			clickCenter(t, tt, ui.RoleButton, "Send to chat (1)")
			if len(sent) != 1 || sent[0].Snippet != want || sent[0].Revision != f.Revision {
				t.Fatalf("wrong origin: %+v", sent)
			}
		})
	}
}

func TestReviewNoteMovesWithFile(t *testing.T) {
	f := changespanel.File{Path: "a", Revision: "one", NewText: "after"}
	n := changespanel.ReviewNote{ID: "same", Path: "a", Line: 1, Body: "note", Staged: new(false)}
	d := changespanel.Data{AllowStaging: true, Files: []changespanel.File{f}, Notes: []changespanel.ReviewNote{n}}
	var st changespanel.State
	st.ExpandAll(d.Files)
	tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{}, changespanel.Options{})
	f.Staged = true
	src.Set(&changespanel.Data{AllowStaging: true, Files: []changespanel.File{f}, Notes: d.Notes})
	tt.Frame()
	if !tt.HasExactText("note") {
		t.Error("staging hid inline note")
	}
	st.SetExpanded("a", false)
	st.NotesOpen = true
	st.Refresh()
	tt.Frame()
	clickCenter(t, tt, ui.RoleButton, "a:1")
	if st.SelectedPath != "a" || !st.IsExpanded("a") || *n.Staged {
		t.Error("jump failed or host note mutated")
	}
}

func TestReviewNormalizedExcerpts(t *testing.T) {
	f := changespanel.File{Path: "a", NewText: "skip\r\n  first\r\nsecond\rthird\n \t\n\n"}
	d := changespanel.Data{Files: []changespanel.File{f}, Notes: []changespanel.ReviewNote{
		{ID: "multi", Path: "a", Line: 2, EndLine: 4}, {ID: "blank", Path: "a", Line: 5, EndLine: 6}, {ID: "spaces", Path: "a", Line: 5},
	}}
	var sent []changespanel.ReviewNote
	tt, _ := reviewPanel(t, &changespanel.State{}, &d, &changespanel.Prefs{}, changespanel.Options{OnSendNotes: func(ns []changespanel.ReviewNote) { sent = ns }})
	clickCenter(t, tt, ui.RoleButton, "Send to chat (3)")
	if len(sent) != 3 || sent[0].Snippet != "  first\nsecond\nthird" || sent[1].Snippet != "" || sent[2].Snippet != "" {
		t.Fatalf("excerpts: %#v", sent)
	}
}

func TestReviewSuspendedNoteReleasesBuffers(t *testing.T) {
	var st changespanel.State
	tt, src := reviewPanel(t, &st, &changespanel.Data{}, &changespanel.Prefs{}, changespanel.Options{})
	text := strings.Repeat("line\n", 20000)
	ptr := weak.Make(unsafe.StringData(text))
	src.Set(&changespanel.Data{Scope: changespanel.ScopeUncommitted, Files: []changespanel.File{{Path: "a", NewText: text}}, Notes: []changespanel.ReviewNote{{ID: "a", Path: "a", Line: 1}}})
	tt.Frame()
	src.Set(&changespanel.Data{Scope: changespanel.ScopeTurn})
	tt.Frame()
	tt.Frame()
	for range 3 {
		runtime.GC()
	}
	if ptr.Value() != nil {
		t.Error("suspended review retained the file buffer")
	}
	runtime.KeepAlive(&st)
}
