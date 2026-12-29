package filepanel_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestReturnBeforeSavedSnapshot(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		t.Run(path, func(t *testing.T) {
			w := openSession(t, path, false)
			w.leaveDocument()
			w.replies[0]("2", nil)
			w.selectDocument(w.doc.Peek())
			if got := w.panelText(path); got != "B" {
				t.Errorf("reopened %q", got)
			}
			clickEditorBody(t, w.Tester, path)
			w.replace("C")
			w.publish("2", "B")
			w.Frame()
			if got := w.panelText(path); got != "C" {
				t.Fatalf("echo replaced edit with %q", got)
			}
			w.save()
			w.expectWrites(t, 2, "2", "C")
		})
	}
}

func TestSourceCommitBeforeDeparture(t *testing.T) {
	w := mountSession(t, "doc.md", true, 760)
	w.Key(ui.Cmd, ui.KeyA)
	w.Compose("final", 5)
	w.Frame()
	w.TextInputState().Client.UnmarkText()
	w.data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "other.go", Revision: "1"}})
	w.Frame()
	w.selectDocument(w.doc.Peek())
	if got := w.panel.Markdown.Markdown(); got != "final" {
		t.Fatalf("parked %q", got)
	}
	w.expectWrites(t, 1, "1", "final")
}

func TestSourceReplacementDuringMark(t *testing.T) {
	w := mountSession(t, "doc.md", true, 760)
	w.Compose("pin", 3)
	w.Frame()
	w.panel.Markdown.SetMarkdown("new")
	w.Frame()
	clickEditorBody(t, w.Tester, "doc.md")
	w.replace("edited")
	w.Advance(time.Second)
	w.expectWrites(t, 1, "1", "edited")
	if w.draft == nil || w.draft() != "edited" {
		t.Fatal("replacement retained stale draft")
	}
}

func TestRichDraftAfterReadOnly(t *testing.T) {
	w := openSession(t, "rich.md", true)
	w.Key(ui.Cmd, ui.KeyA)
	w.Compose("pin", 3)
	w.Frame()
	if !w.panel.Markdown.Composing() {
		t.Fatal("missing composition")
	}
	w.replies[0]("2", nil)
	w.Frame()
	w.ro.Set(true)
	w.Frame()
	if w.panel.Markdown.Markdown() != "B" || w.draft != nil {
		t.Fatalf("restored %q, draft retained %v", w.panel.Markdown.Markdown(), w.draft != nil)
	}
}

func TestResetDuringSaveConfirmation(t *testing.T) {
	var state filepanel.ViewState
	var receipt func(string, error)
	doc := ui.NewSignal(&filepanel.Document{Path: "a.md", Revision: "1", Content: "A"})
	reset := false
	tt := panelTester(t, func() {
		filepanel.View(&state, doc, filepanel.ViewOptions{OnSave: func(_ filepanel.SaveRequest, done func(string, error)) { receipt = done }})
		ui.Watch(state.Markdown.Dirty, func(dirty, was bool) {
			if was && !dirty && !reset {
				reset = true
				state.Reset()
			}
		})
	}, 760, 560)
	tt.Frame()
	clickEditorBody(t, tt, "a.md")
	tt.Type("B")
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyS)
	tt.Frame()
	if receipt == nil {
		t.Fatal("missing write")
	}
	receipt("2", nil)
	if !reset {
		t.Fatal("reset not observed")
	}
}

func TestCommittedDepartureAutoSave(t *testing.T) {
	for _, path := range []string{"doc.md", "doc.go"} {
		t.Run(path, func(t *testing.T) {
			w := mountSession(t, path, true, 760)
			w.Key(ui.Cmd, ui.KeyA)
			w.Compose("final", 5)
			w.Frame()
			w.TextInputState().Client.UnmarkText()
			w.selectDocument(&filepanel.Document{Path: "other.go", Revision: "4", Content: "disk", Draft: new("pending")})
			w.expectWrites(t, 1, "1", "final")
			w.Advance(time.Second)
			w.expectWrites(t, 2, "4", "pending")
		})
	}
}
