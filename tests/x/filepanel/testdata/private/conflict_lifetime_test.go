package filepanel

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

func TestImportedDraftWithoutCallback(t *testing.T) {
	for _, action := range []string{"saved", "replaced"} {
		t.Run(action, func(t *testing.T) {
			w := newEffectHost(t, "doc.go", false, false)
			w.opts.OnDraftChange = nil
			publish := func(rev, content string, draft *string) {
				w.data.Set(&Data{Document: &Document{Path: "doc.go", Revision: rev, Content: content, Draft: draft}})
			}
			publish("1", "A", new("B"))
			w.Tester = ui.NewTester(func() { Panel(&w.state, w.data, w.opts) }, 760, 560)
			t.Cleanup(w.Close)
			w.Frame()
			if action == "saved" {
				w.ClickAt(w.state.codeHandle.Bounds().Center())
				w.save()
				w.replies[0]("2", nil)
				w.Frame()
			} else {
				publish("2", "S", nil)
				w.Frame()
			}
			if w.state.save.queue.hostDraft != nil {
				t.Error("retained released reader")
			}
			w.ClickAt(w.state.codeHandle.Bounds().Center())
			w.Key(ui.Cmd, ui.KeyA)
			w.Type("C")
			w.Frame()
			publish("3", "R", new("B"))
			w.Frame()
			if got := w.state.Code.Buffer.String(); got != "B" {
				t.Errorf("restored %q", got)
			}
			w.ClickAt(w.state.codeHandle.Bounds().Center())
			w.save()
			if action == "saved" {
				w.check(t, "save B@1", "save B@3")
			} else {
				w.check(t, "save B@3")
			}
		})
	}
}

func TestRetiredConflictReferences(t *testing.T) {
	t.Run("conflict", func(t *testing.T) {
		w := openEffectPanel(t, false)
		w.away()
		w.Frame()
		w.data.Set(&Data{Document: &Document{Path: "doc.go", Revision: "3", Content: "R", Draft: new("B")}})
		w.Frame()
		q := w.state.save.queue
		if !q.conflicted() {
			t.Fatal("expected conflict")
		}
		w.state.Reset()
		w.replies[0]("2", nil)
		w.check(t, "draft B", "save B@1")
		if q.conflict != nil {
			t.Error("retired session retained a conflict")
		}
	})
	t.Run("selection", func(t *testing.T) {
		w := draftReaderPanel(t, markdowneditor.ModeRich)
		w.Type("B")
		w.Key(ui.Cmd, ui.KeyS)
		w.Key(ui.Cmd, ui.KeyA)
		w.Compose("x", 1)
		w.Frame()
		q := w.state.save.queue
		w.replies[0]("2", nil)
		if q.richReceipt == nil {
			t.Fatal("expected pending receipt")
		}
		w.state.save.retire(q)
		if q.richReceipt != nil {
			t.Error("retired session retained a selection")
		}
	})
}
