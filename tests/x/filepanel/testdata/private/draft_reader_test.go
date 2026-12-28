package filepanel

import (
	"context"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

func draftReaderPanel(t *testing.T, mode markdowneditor.Mode) *effectPanel {
	t.Helper()
	w := newEffectHost(t, "doc.md", false, false)
	w.state.Markdown.SetMode(mode)
	w.Tester = ui.NewTester(func() { Panel(&w.state, w.data, w.opts) }, 760, 560)
	t.Cleanup(w.Close)
	w.Frame()
	field, ok := w.AccessByRole(ui.RoleTextField, "doc.md")
	if !ok {
		t.Fatal("missing Markdown editor")
	}
	w.ClickAt(field.Bounds.Center())
	w.Key(ui.Cmd, ui.KeyA)
	return w
}

func (w *effectPanel) publishMarkdown() {
	w.data.Set(&Data{Document: &Document{Path: "doc.md", Revision: "2", Content: "B"}})
}

func TestDraftReaderExternalAdoption(t *testing.T) {
	for _, path := range []string{"active-failure", "park-return", "publish-park-failure", "before-dispatch"} {
		t.Run(path, func(t *testing.T) {
			w := draftReaderPanel(t, markdowneditor.ModeSource)
			save := func() { w.state.saveDocument(w.state.mdSyncedKey, w.opts.OnSave) }
			if path == "before-dispatch" {
				// Reserve the request inside the host callback. The effect queue cannot
				// dispatch it until the callback returns.
				w.onDraft = func() {
					save()
					w.state.Markdown.MarkSavedAs("B")
					w.publishMarkdown()
				}
			}
			w.Type("B")
			w.Frame()
			if path == "before-dispatch" {
				w.check(t, "draft B", "draft nil")
			} else {
				save()
				w.state.Markdown.MarkSavedAs("B")
				w.Frame()
				w.check(t, "draft B", "save B@1")
				if path == "park-return" {
					w.away()
					w.Frame()
				}
				w.publishMarkdown()
				w.Frame()
				if path == "publish-park-failure" {
					w.away()
					w.Frame()
				}
				w.replies[0]("", context.Canceled)
				w.Frame()
				w.check(t, "draft B", "save B@1", "draft nil")
			}
			if q := w.state.save.paths["doc.md"]; q != nil && (q.flight != nil || q.base != "2" || q.dirty()) {
				t.Fatal("external document did not settle")
			}
			if w.state.HasUnsavedChanges("doc.md") {
				t.Fatal("retained superseded draft")
			}
		})
	}
}

func TestDraftReaderCleanInvariant(t *testing.T) {
	for _, mode := range []markdowneditor.Mode{markdowneditor.ModeRich, markdowneditor.ModeSource} {
		for _, order := range []string{"peer-publish-reply", "peer-reply-publish", "publish-peer-reply", "publish-reply-peer", "reply-publish-peer", "reply-peer-publish"} {
			for _, result := range []string{"success", "failure"} {
				t.Run(string(mode)+"/"+order+"/"+result, func(t *testing.T) {
					w := draftReaderPanel(t, mode)
					w.Type("B")
					w.Key(ui.Cmd, ui.KeyS)
					w.Frame()
					w.check(t, "draft B", "save B@1")
					for _, event := range strings.Split(order, "-") {
						switch event {
						case "peer":
							w.state.Markdown.MarkSavedAs("B")
						case "publish":
							w.publishMarkdown()
						case "reply":
							if result == "success" {
								w.replies[0]("2", nil)
							} else {
								w.replies[0]("", context.Canceled)
							}
						}
						w.Frame()
					}
					q := w.state.save.queue
					if q == nil || q.flight != nil || w.state.Markdown.Dirty() {
						t.Fatal("expected a clean, idle editor")
					}
					if w.events[len(w.events)-1] != "draft nil" {
						t.Fatalf("clean idle editor left a draft reader: %v", w.events)
					}
				})
			}
		}
	}
}

func TestDraftReaderQueuedAdoption(t *testing.T) {
	t.Run("undelivered", func(t *testing.T) {
		w := draftReaderPanel(t, markdowneditor.ModeSource)
		p := &w.state.save
		p.begin()
		w.Type("B")
		w.Frame()
		w.publishMarkdown()
		w.Frame()
		p.end()
		w.check(t)
	})
	t.Run("release", func(t *testing.T) {
		w := draftReaderPanel(t, markdowneditor.ModeSource)
		w.Type("B")
		w.onSend = func() {
			// Replace the document before the successful write's queued
			// release can reach the host.
			w.replies[0]("2", nil)
			w.data.Set(&Data{Document: &Document{Path: "doc.md", Revision: "3", Content: "C"}})
		}
		w.Key(ui.Cmd, ui.KeyS)
		w.Frame()
		w.check(t, "draft B", "save B@1", "draft nil")
		if w.state.Markdown.Markdown() != "C" {
			t.Fatal("external revision was not adopted")
		}
	})
}

func TestRichSnapshotLifetime(t *testing.T) {
	for _, exit := range []string{"cancel", "commit", "reset", "inactive"} {
		t.Run(exit, func(t *testing.T) {
			w := draftReaderPanel(t, markdowneditor.ModeRich)
			w.Compose("x", 1)
			w.Frame()
			if w.state.richBefore == nil || *w.state.richBefore != "A" || !w.state.Markdown.Composing() {
				t.Fatal("missing selection snapshot")
			}
			switch exit {
			case "cancel":
				w.Compose("", 0)
			case "commit":
				w.Type("x")
			case "reset":
				w.state.Reset()
			case "inactive":
				w.SetWindowActive(false)
			}
			if w.state.richBefore != nil {
				t.Errorf("retained selection snapshot after %s", exit)
			}
		})
	}
}

func TestRichDepartureRechecksComposition(t *testing.T) {
	w := draftReaderPanel(t, markdowneditor.ModeRich)
	w.Type("B")
	w.Frame()
	// Simulate a capture before the editor has accepted the composition.
	w.state.richBefore = new("A")
	w.away()
	w.Frame()
	w.check(t, "draft B")
}
