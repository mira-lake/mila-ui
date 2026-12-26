package codeeditor_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestFileCompositionBoundaries(t *testing.T) {
	for _, action := range []string{"discard", "commit", "conflict", "read", "refreshUndo", "shortcut", "button", "save"} {
		t.Run(action, func(t *testing.T) {
			d := fileTestDocument("abc")
			defer d.Close()
			var el ui.Element
			saves := 0
			tt := testkit.New(t, func() {
				el = codeeditor.CodeEditor(&d.Editor, codeeditor.Options{Controls: true, Revision: d.Revision, OnSave: func() { saves++ }})
			})
			tt.SetLocale("en")
			el.Focus()
			d.Editor.Select(1, 2)
			d.Editor.Refresh()
			tt.Compose("ni", 2)
			if !d.Editor.Composing() || d.Editor.Buffer.String() != "anic" {
				t.Fatal("missing marked text")
			}
			want := "abc"
			switch action {
			case "shortcut":
				tt.Key(ui.Ctrl, ui.KeyS)
			case "button":
				tt.MustClick("Save edited text")
			case "save":
				if req, ok := d.BeginSave(); ok {
					t.Fatalf("saved %q", req.Text)
				}
			case "refreshUndo":
				d.Refresh()
				tt.Frame()
				tt.MustClick("Undo edit")
			case "discard", "commit":
				d.Discard()
			case "conflict", "read":
				if action == "read" {
					tt.Compose("b", 1)
				}
				s := d.Disk
				s.Text, s.Version = "external", "v2"
				d.ApplyRead(d.BeginRead(), s)
				if action == "conflict" {
					d.Discard()
				}
				want = s.Text
			}
			if saves != 0 {
				t.Fatalf("received %d save intents", saves)
			}
			if action == "save" || action == "shortcut" || action == "button" {
				return
			}
			tt.Frame()
			if d.Editor.Composing() {
				t.Error("old marked range survived")
			}
			if action == "commit" {
				tt.Type("你")
			} else if action != "refreshUndo" {
				tt.Compose("", 0)
			}
			if got := d.Editor.Buffer.String(); got != want {
				t.Fatalf("after composition got %q want %q", got, want)
			}
		})
	}
}

func TestCompletionExpiresWithDocument(t *testing.T) {
	for _, action := range []string{"refresh", "discard", "readonly", "reset"} {
		t.Run(action, func(t *testing.T) {
			d := fileTestDocument("test")
			defer d.Close()
			ro := ui.NewSignal(false)
			var el ui.Element
			tt := testkit.New(t, func() {
				el = codeeditor.CodeEditor(&d.Editor, codeeditor.Options{Revision: d.Revision, ReadOnly: ro.Get})
			})
			el.Focus()
			tt.Key(0, ui.KeyEnd)
			d.Editor.ShowCompletions(0, []editor.Completion{{Label: "testOutput"}})
			tt.Frame()
			if !tt.HasText("testOutput") {
				t.Fatal("missing candidate")
			}
			switch action {
			case "refresh":
				s := d.Disk
				s.Version, s.Text = "v2", "new content"
				d.ApplyRead(d.BeginRead(), s)
			case "discard":
				d.Discard()
			case "readonly":
				ro.Set(true)
			case "reset":
				d.Editor.Buffer.Reset("new content")
				d.Editor.Refresh()
			}
			tt.Frame()
			if tt.HasText("testOutput") {
				t.Error("stale menu still visible")
			}
			tt.Key(0, ui.KeyEnter)
			if d.Editor.Buffer.String() == "testOutput" {
				t.Fatal("accepted stale completion")
			}
		})
	}
}

func TestSaveConflictSupersedesRead(t *testing.T) {
	d := fileTestDocument("old")
	defer d.Close()
	read := d.BeginRead()
	d.Editor.Buffer.Set("draft")
	req, _ := d.BeginSave()
	s := d.Disk
	s.Text, s.Version = "other", "v2"
	if !d.ApplySave(req, codeeditor.FileSaveReply{State: status.SaveFailed, Conflict: &s}) || d.ApplyRead(read, d.Disk) || d.Conflict == nil {
		t.Fatal("old read superseded save conflict")
	}
}

func TestFileLanguageFollowsDisk(t *testing.T) {
	for _, mode := range []string{"protected", "confirmed"} {
		t.Run(mode, func(t *testing.T) {
			d := fileTestDocument("old")
			defer d.Close()
			d.Editor.Buffer.Set("draft")
			s := d.Disk
			s.Language = "python"
			if mode == "confirmed" {
				req, _ := d.BeginSave()
				s.Text, s.Version = req.Text, "v2"
				d.ApplyRead(d.BeginRead(), s)
				d.ApplySave(req, codeeditor.FileSaveReply{State: status.Confirmed, Version: s.Version})
			} else {
				d.ApplyRead(d.BeginRead(), s)
			}
			for _, b := range []*editor.Buffer{d.Editor.Buffer, d.Code.Buffer} {
				if l := b.Language(); l == nil || l.Name != editor.LanguageNamed("python").Name {
					t.Fatal("buffer language stale")
				}
			}
			if !d.Editor.Buffer.CanUndo() {
				t.Fatal("lost undo")
			}
		})
	}
}

func TestFileSaveRejectsNUL(t *testing.T) {
	d := fileTestDocument("old")
	defer d.Close()
	d.Editor.Buffer.Set("a\x00b")
	if _, ok := d.BeginSave(); ok || d.Detail == "" {
		t.Fatal("expected rejection with reason")
	}
	d.Editor.Buffer.Set("valid")
	if _, ok := d.BeginSave(); !ok {
		t.Fatal("corrected draft blocked")
	}
}

func TestSavePressInterruptedByDisable(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("a")}
	st.Buffer.Set("b")
	var input ui.Element
	saves := 0
	tt := testkit.New(t, func() { input = codeeditor.CodeEditor(&st, codeeditor.Options{OnSave: func() { saves++ }}) })
	tt.SetLocale("en")
	input.Focus()
	tt.Frame()
	pt := toolPoint(t, tt, "Save edited text")
	tt.Press(pt, 0)
	input.Disabled(true)
	ui.Flush()
	input.Disabled(false)
	ui.Flush()
	tt.Release(pt)
	if saves != 0 {
		t.Fatal("interrupted press saved")
	}
}

func TestStatusColumnTracksUnicodeEdits(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("界🙂ab\n中文")}
	tt := testkit.New(t, func() { codeeditor.CodeEditor(&st, codeeditor.Options{}) })
	tt.SetLocale("en")
	check := func(offset int, want string) {
		t.Helper()
		st.Select(offset, offset)
		st.Refresh()
		tt.Frame()
		if !tt.HasText(want) {
			t.Fatalf("offset %d: want %q in %v", offset, want, tt.Texts())
		}
	}
	check(9, "Ln 1 · Col 5")
	check(7, "Ln 1 · Col 3")
	check(3, "Ln 1 · Col 2")
	check(16, "Ln 2 · Col 3")
	st.Buffer.Set("123456789\nabcdef")
	check(16, "Ln 2 · Col 7")
}

func TestCompletionFiltersTypedPrefix(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("t")}
	st.OnCompletion = func(q editor.CompletionRequest) {
		if q.Explicit {
			st.ShowCompletions(0, []editor.Completion{{Label: "testOutput"}})
		}
	}
	var input ui.Element
	tt := testkit.New(t, func() { input = codeeditor.CodeEditor(&st, codeeditor.Options{}) })
	input.Focus()
	tt.Key(0, ui.KeyEnd)
	tt.Key(ui.Ctrl, ui.KeySpace)
	tt.Type("e")
	if !tt.HasText("testOutput") {
		t.Fatal("typing dismissed matching completion")
	}
	tt.Key(0, ui.KeyTab)
	if got := st.Buffer.String(); got != "testOutput" {
		t.Fatalf("got %q", got)
	}
}

func TestEditorToolsFollowIndependentDisable(t *testing.T) {
	for _, phase := range []string{"initial", "inactive"} {
		t.Run(phase, func(t *testing.T) {
			st := editor.State{Buffer: editor.NewBuffer("old")}
			st.Buffer.Set("draft")
			dis := ui.NewSignal(phase == "initial")
			tt := testkit.New(t, func() {
				codeeditor.CodeEditor(&st, codeeditor.Options{Controls: true, OnSave: func() {}}).Disabled(dis)
			})
			tt.SetLocale("en")
			if phase == "inactive" {
				tt.SetWindowActive(false)
				tt.Frame()
				dis.Set(true)
			}
			tt.Frame()
			tt.Frame()
			if phase == "inactive" {
				tt.SetWindowActive(true)
				tt.Frame()
			}
			for _, label := range []string{"Find in code", "Save edited text"} {
				assertButtonDisabled(t, tt, label, true)
			}
			dis.Set(false)
			tt.Frame()
			tt.Frame()
			assertButtonDisabled(t, tt, "Find in code", false)
		})
	}
}

func TestFileAdoptionDropsPendingCompletions(t *testing.T) {
	for _, mode := range []string{"read", "discard", "unmounted"} {
		t.Run(mode, func(t *testing.T) {
			d := fileTestDocument("test")
			defer d.Close()
			show := ui.NewSignal(mode != "unmounted")
			var input ui.Element
			tt := testkit.New(t, func() {
				ui.Show(show, func() { input = codeeditor.CodeEditor(&d.Editor, codeeditor.Options{Revision: d.Revision}) })
			})
			if input.Valid() {
				input.Focus()
			}
			d.Editor.Select(4, 4)
			d.Editor.ShowCompletions(0, []editor.Completion{{Label: "testOutput"}})
			if mode == "discard" {
				d.Discard()
			} else {
				s := d.Disk
				s.Version, s.Text = "v2", "new content"
				d.ApplyRead(d.BeginRead(), s)
			}
			show.Set(true)
			tt.Frame()
			input.Focus()
			tt.Frame()
			if tt.HasText("testOutput") {
				t.Error("old completion opened after file adoption")
			}
			tt.Key(0, ui.KeyTab)
			if d.Editor.Buffer.String() == "testOutput" {
				t.Fatal("old completion replaced the adopted file")
			}
		})
	}
}

func TestPendingCompletionAtFirstMount(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("test")}
	st.Select(4, 4)
	st.ShowCompletions(0, []editor.Completion{{Label: "testOutput"}})
	tt := testkit.New(t, func() { codeeditor.CodeEditor(&st, codeeditor.Options{}) })
	tt.Frame()
	if tt.HasText("testOutput") {
		t.Fatal("completion opened before editor became available")
	}
}
