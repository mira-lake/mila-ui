package changespanel_test

import (
	"strings"
	"testing"
	"unicode/utf8"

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
	tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{}, changespanel.Options{OnSendNotes: func(notes []changespanel.ReviewNote) { sent = notes }})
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
