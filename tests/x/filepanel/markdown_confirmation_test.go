package filepanel_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestMarkdownConfirmation(t *testing.T) {
	for _, surface := range []string{"panel", "view"} {
		for _, path := range []string{"doc.md", "rich.md"} {
			run := func(name string, test func(*testing.T, *saveWindow, *markdowneditor.State)) {
				t.Run(surface+"/"+path+"/"+name, func(t *testing.T) {
					w := openDraftWindow(t, surface == "view", true, path, "A")
					md := &w.panel.Markdown
					if surface == "view" {
						md = &w.view.Markdown
					}
					test(t, w, md)
				})
			}
			for _, auto := range []bool{false, true} {
				name := "manual"
				if auto {
					name = "auto"
				}
				t.Run(surface+"/"+path+"/"+name, func(t *testing.T) {
					// Start the write on the other surface before this editor mounts.
					peer := openDraftWindow(t, surface == "panel", false, path, "A")
					peer.replace("B")
					peer.save()
					peer.expectWrites(t, 1, "1", "B")
					draft := peer.requests[0].Content
					w := openFileWindow(t, surface == "view", auto, &filepanel.Document{
						Path: path, Revision: "1", Content: "A", Draft: &draft,
					})
					md := &w.panel.Markdown
					if surface == "view" {
						md = &w.view.Markdown
					}
					w.replace("C")
					peer.replies[0]("2", nil)
					md.MarkSavedAs(draft)
					w.Key(ui.Cmd, ui.KeyZ)
					w.Frame()
					if md.Dirty() || md.Markdown() != "B" {
						t.Fatal("undo missed saved draft")
					}
					w.replace("A")
					if auto {
						w.Advance(time.Second)
					} else {
						w.save()
					}
					w.expectWrites(t, 1, "1", "A")
				})
			}
			run("undo", func(t *testing.T, w *saveWindow, md *markdowneditor.State) {
				w.replace("B")
				w.Key(ui.Cmd, ui.KeyZ)
				w.Frame()
				if md.Dirty() {
					t.Fatal("undo did not restore original")
				}
				md.MarkSavedAs("B")
				w.Frame()
				w.Advance(time.Second)
				w.expectWrites(t, 1, "1", "A")
			})
			run("clean", func(t *testing.T, w *saveWindow, md *markdowneditor.State) {
				w.replace("B")
				md.MarkSavedAs("B")
				w.Advance(time.Second)
				if len(w.requests) != 0 || md.Dirty() {
					t.Fatal("saved text still pending")
				}
				w.replace("C")
				w.save()
				w.expectWrites(t, 1, "1", "C")
				w.replies[0]("", errors.New("failed"))
				w.Frame()
				md.MarkSavedAs("C")
				w.Frame()
				md.MarkSavedAs("D")
				w.Frame()
				w.Advance(time.Second)
				w.expectWrites(t, 2, "1", "C")
			})
			run("external", func(t *testing.T, w *saveWindow, md *markdowneditor.State) {
				w.replace("B")
				md.MarkSavedAs("A")
				md.MarkSavedAs("B")
				if md.Dirty() {
					t.Fatal("matching baseline left the draft dirty")
				}
				md.MarkSavedAs("C")
				w.publish("remote", "R")
				w.Frame()
				if surface == "view" {
					md.MarkSavedAs("D")
					w.Advance(time.Second)
					if !md.Dirty() || md.Markdown() != "B" || len(w.requests) != 0 {
						t.Fatal("lost conflict")
					}
					md.MarkSavedAs("B")
					w.Frame()
				}
				if md.Markdown() != "R" || md.Dirty() {
					t.Fatal("external revision not adopted")
				}
			})
		}
	}
}

func TestPanelConfirmationDraftOrder(t *testing.T) {
	var state filepanel.State
	state.Markdown.SetMode(markdowneditor.ModeSource)
	doc := &filepanel.Document{Path: "doc.md", Revision: "1", Content: "A"}
	data := ui.NewSignal(&filepanel.Data{Document: doc})
	var drafts, changes []string
	tt := panelTester(t, func() {
		filepanel.Panel(&state, data, filepanel.Options{Width: 760, Prefs: &filepanel.Prefs{TreeClosed: true},
			OnDraftChange: func(path string, read func() string) {
				text := "<nil>"
				if read != nil {
					text = read()
				}
				drafts = append(drafts, path+"="+text)
			},
			OnChange: func(_, text string) { changes = append(changes, text) },
			OnSave:   func(_ filepanel.SaveRequest, done func(string, error)) { done("2", nil) },
		})
	}, 760, 560)
	tt.Frame()
	clickEditorBody(t, tt, doc.Path)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("B")
	tt.Frame()
	tt.Compose("ni", 2)
	tt.Frame()
	state.Markdown.MarkSavedAs("C")
	tt.Frame()
	state.Markdown.MarkSavedAs("B")
	tt.Frame()
	tt.Compose("", 0)
	tt.Frame()
	state.Markdown.MarkSavedAs("A")
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyS)
	tt.Frame()
	want := []string{"doc.md=B", "doc.md=B", "doc.md=<nil>", "doc.md=B", "doc.md=<nil>"}
	if !slices.Equal(drafts, want) || !slices.Equal(changes, []string{"B"}) {
		t.Fatalf("drafts=%v changes=%v", drafts, changes)
	}
}

func TestPanelConfirmationLeavesParkedMarkdown(t *testing.T) {
	w := openDraftWindow(t, false, false, "doc.md", "A")
	w.replace("B")
	w.selectDocument(&filepanel.Document{Path: "other.md", Revision: "1", Content: "B"})
	w.panel.Markdown.MarkSavedAs("C")
	w.Frame()
	if !w.panel.HasUnsavedChanges("doc.md") || !w.panel.HasUnsavedChanges("other.md") {
		t.Fatal("lost a draft")
	}
	w.selectDocument(w.doc.Peek())
	if w.panelText("doc.md") != "B" || !w.panel.Markdown.SourceState().Buffer.Modified() {
		t.Fatal("parked draft lost its baseline")
	}
}
