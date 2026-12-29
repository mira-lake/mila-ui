package filepanel_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestPeerConfirmationAroundFailure(t *testing.T) {
	for _, surface := range []string{"panel", "view"} {
		for _, when := range []string{"composing", "writing"} {
			t.Run(surface+"/"+when, func(t *testing.T) {
				w := newDraftWindow(t, surface == "view", true, "doc.md")
				md := &w.panel.Markdown
				if surface == "view" {
					md = &w.view.Markdown
				}
				w.save()
				w.expectWrites(t, 1, "1", "B")
				fail := func() { w.replies[0]("", errors.New("write failed")); w.Frame() }
				if when == "composing" {
					fail()
					w.Compose("ni", 2)
					w.Frame()
					if !md.Composing() {
						t.Fatal("expected active source composition")
					}
				}
				md.MarkSavedAs("B")
				w.Frame()
				if when == "composing" {
					w.Compose("", 0)
					w.Frame()
					w.Frame()
				} else {
					fail()
				}
				if md.Dirty() || md.Composing() {
					t.Fatal("committed text should be clean")
				}
				// A later peer write makes this text dirty again without an edit.
				md.MarkSavedAs("C")
				w.Frame()
				w.Advance(time.Second)
				w.expectWrites(t, 2, "1", "B")
			})
		}
	}
}

func TestPeerConfirmationDraftWhileSaving(t *testing.T) {
	for _, tab := range []string{"active", "parked"} {
		t.Run(tab, func(t *testing.T) {
			w := openSession(t, "doc.md", true)
			var notices []string
			w.onDraft = func() {
				if w.draft == nil {
					notices = append(notices, "clean")
				} else {
					notices = append(notices, w.draft())
				}
			}
			w.panel.Markdown.MarkSavedAs("B")
			w.Frame()
			if len(notices) != 0 {
				t.Fatalf("premature notices: %v", notices)
			}
			if tab == "parked" {
				w.leaveDocument()
			}
			w.replies[0]("", errors.New("write failed"))
			w.Frame()
			if !slices.Equal(notices, []string{"clean"}) {
				t.Fatalf("draft notices after failure: %v", notices)
			}
		})
	}
}

func TestPeerConfirmationReentrant(t *testing.T) {
	for _, action := range []string{"switch", "confirm"} {
		t.Run(action, func(t *testing.T) {
			var state filepanel.State
			data := ui.NewSignal(&filepanel.Data{Document: &filepanel.Document{Path: "a.md", Revision: "1", Content: "A"}})
			var drafts []string
			tt := panelTester(t, func() {
				filepanel.Panel(&state, data, filepanel.Options{Width: 760, Prefs: &filepanel.Prefs{TreeClosed: true},
					OnDraftChange: func(path string, read func() string) {
						if read == nil {
							drafts = append(drafts, path+"=<nil>")
						} else {
							drafts = append(drafts, path+"="+read())
						}
					},
				})
				ui.Watch(state.Markdown.Dirty, func(dirty, previous bool) {
					if dirty || !previous {
						return
					}
					if action == "switch" {
						data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "b.md", Revision: "1", Content: "C"}})
					} else {
						state.Markdown.MarkSavedAs("D")
					}
				})
			}, 760, 560)
			tt.Frame()
			clickEditorBody(t, tt, "a.md")
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("B")
			tt.Frame()
			state.Markdown.MarkSavedAs("B")
			tt.Frame()
			wantText, wantDrafts := "C", []string{"a.md=B"}
			if action == "switch" {
				wantDrafts = append(wantDrafts, "a.md=<nil>")
			}
			if action == "confirm" {
				wantText = "B"
				wantDrafts = append(wantDrafts, "a.md=B")
			}
			if state.Markdown.Markdown() != wantText || !slices.Equal(drafts, wantDrafts) {
				t.Fatalf("text=%q drafts=%v, want %q %v", state.Markdown.Markdown(), drafts, wantText, wantDrafts)
			}
		})
	}
}

func TestPeerConfirmationQueuedDraft(t *testing.T) {
	w := openSession(t, "doc.md", true)
	w.replace("C")
	w.save()
	w.panel.Markdown.MarkSavedAs("C")
	w.Frame()
	w.replies[0]("", errors.New("failed"))
	w.Frame()
	w.Advance(time.Second)
	w.expectWrites(t, 1, "1", "B")
	if w.draft != nil {
		t.Fatal("already persisted draft retained")
	}
}
