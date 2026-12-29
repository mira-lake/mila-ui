package filepanel_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestRichCancelEdit(t *testing.T) {
	var state filepanel.State
	doc := &filepanel.Document{Path: "rich.md", Content: "hello"}
	var changes, drafts, saves []string
	tt := panelTester(t, func() {
		filepanel.Panel(&state, ui.NewSignal(&filepanel.Data{Document: doc}), filepanel.Options{
			Prefs:    &filepanel.Prefs{TreeClosed: true, AutoSave: true},
			OnChange: func(_, s string) { changes = append(changes, s) },
			OnDraftChange: func(_ string, read func() string) {
				if read != nil {
					drafts = append(drafts, read())
				}
			},
			OnSave: func(r filepanel.SaveRequest, _ func(string, error)) { saves = append(saves, r.Content) },
		})
	}, 760, 560)
	tt.Frame()
	clickEditorBody(t, tt, doc.Path)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Compose("pin", 3)
	tt.Compose("", 0)
	tt.Frame()
	tt.Advance(time.Second)
	text := state.Markdown.Markdown()
	if text == doc.Content && len(changes)+len(drafts)+len(saves) == 0 {
		return
	}
	if len(changes) != 1 || changes[0] != text || len(drafts) != 1 || drafts[0] != text || len(saves) != 1 || saves[0] != text {
		t.Fatalf("final %q changes %q drafts %q saves %q", text, changes, drafts, saves)
	}
}

func TestSourceMarkBodyChange(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		t.Run(path, func(t *testing.T) {
			var state filepanel.State
			state.Markdown.SetMode(markdowneditor.ModeSource)
			doc := &filepanel.Document{Path: path, Content: "hello"}
			prefs := &filepanel.Prefs{AutoSave: true}
			tt := panelTester(t, func() {
				filepanel.Panel(&state, ui.NewSignal(&filepanel.Data{Document: doc}), filepanel.Options{Prefs: prefs, Width: 760,
					OnSave: func(r filepanel.SaveRequest, _ func(string, error)) { t.Errorf("unexpected write %+v", r) },
				})
			}, 760, 560)
			tt.Frame()
			clickEditorBody(t, tt, path)
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Compose("pin", 3)
			prefs.TreePosition = filepanel.TreeLeft
			state.Refresh()
			tt.Frame()
			tt.Advance(time.Second)
			st := &state.Code
			if path == "doc.md" {
				st = state.Markdown.SourceState()
			}
			if got := st.Buffer.String(); got != doc.Content || state.HasUnsavedChanges(path) {
				t.Fatalf("after tree move %q, composing %v", got, st.Composing())
			}
		})
	}
}

func TestExplicitRichReplacementDeparture(t *testing.T) {
	w := openDraftWindow(t, false, true, "rich.md", "hello")
	md := &w.panel.Markdown
	md.Document().SetSelection(5, 5)
	w.TextInputState().Client.SetMarkedText(&ui.TextInputRange{End: 5}, "pin", ui.TextInputRange{Start: 3, End: 3})
	w.Frame()
	if !md.Composing() {
		t.Fatal("expected active replacement")
	}
	w.leaveDocument()
	w.selectDocument(w.doc.Peek())
	if len(w.requests) != 0 || md.Markdown() != "hello" {
		t.Fatalf("restored %q, writes %+v", md.Markdown(), w.requests)
	}
}

func TestExplicitRichReplacementQueue(t *testing.T) {
	w := newDraftWindow(t, false, false, "rich.md")
	w.save()
	w.replace("hello")
	w.save()
	w.panel.Markdown.Document().SetSelection(5, 5)
	w.TextInputState().Client.SetMarkedText(&ui.TextInputRange{End: 5}, "pin", ui.TextInputRange{Start: 3, End: 3})
	w.Frame()
	w.replies[0]("2", nil)
	w.expectWrites(t, 2, "2", "hello")
}
