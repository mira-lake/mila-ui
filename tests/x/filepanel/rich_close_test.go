package filepanel_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestRichCompositionClosePrompt(t *testing.T) {
	for _, cancel := range []bool{true, false} {
		testRichCompositionClosePrompt(t, cancel)
	}
}

func testRichCompositionClosePrompt(t *testing.T, cancel bool) {
	var state filepanel.State
	open := ui.NewSignal(false)
	doc := &filepanel.Document{Path: "rich.md"}
	data := ui.NewSignal(&filepanel.Data{Document: doc})
	var draft, saved string
	var calls int
	tt := panelTester(t, func() {
		filepanel.Panel(&state, data, filepanel.Options{
			Prefs: &filepanel.Prefs{TreeClosed: true},
			OnChange: func(_, text string) {
				calls++
				draft = text
			},
			OnCloseFile: func(string) { open.Set(true) },
		})
		surface.AlertDialog(open, surface.DialogOptions{Title: prop.Str("Save changes?")}, func() {}, func() {
			ui.Button("Cancel").AutoFocus().OnClick(func() { open.Set(false) })
			ui.Button("Save and close").OnClick(func() {
				saved = draft
				open.Set(false)
				data.Set(&filepanel.Data{})
			})
		}, ui.NewScrollState())
	}, 760, 560)
	tt.Frame()
	clickEditorBody(t, tt, doc.Path)
	tt.Type("Draft ")
	tt.Compose("文", 1)
	tt.Frame()
	if !state.Markdown.Composing() || strings.Contains(draft, "文") {
		t.Fatalf("unexpected draft during composition: %q", draft)
	}
	calls = 0
	tt.Key(ui.Cmd, ui.KeyW)
	tt.Frame()
	committed := state.Markdown.Markdown()
	if state.Markdown.Composing() || !strings.Contains(committed, "Draft 文") {
		t.Fatalf("expected focus transfer to commit text, got %q", committed)
	}
	if cancel {
		if btn, ok := tt.AccessByRole(ui.RoleButton, "Cancel"); !ok || !btn.Focused {
			t.Fatal("missing dialog focus")
		}
		clickNamed(t, tt, "Cancel")
		tt.Frame()
		tt.Type("X")
		tt.Frame()
		if draft != committed+"X" || calls != 2 {
			t.Fatalf("after cancel %q, %d changes", draft, calls)
		}
		return
	}
	if err := tt.Click("Save and close"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if saved != committed || calls != 1 {
		t.Fatalf("saved %q, want %q once, got %d changes", saved, committed, calls)
	}
}
