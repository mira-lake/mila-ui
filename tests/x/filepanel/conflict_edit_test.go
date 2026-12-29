package filepanel_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestConflictMatchingEdit(t *testing.T) {
	for _, path := range []string{"a.go", "source.md", "a.md"} {
		for _, side := range []string{"panel", "view"} {
			for _, action := range []string{"continue", "undo", "batch"} {
				t.Run(path+"/"+side+"/"+action, func(t *testing.T) {
					view := side == "view"
					h := openSharedEditors(t, path, "A", side)
					h.focus(t, view)
					h.replace("B")
					h.disk[path] = "R"
					d := h.document(path)
					if view {
						d.Draft = nil
						h.doc.Set(d)
					} else {
						h.selectDocument(d)
					}
					h.Frame()
					h.Advance(time.Second)
					h.checkDraft(t, path, new("B"))
					if len(h.requests) != 0 {
						t.Fatalf("conflicting writes %+v", h.requests)
					}
					h.focus(t, view)
					h.Key(ui.Cmd, ui.KeyA)
					client := h.TextInputState().Client
					if client == nil {
						t.Fatal("missing focused editor")
					}
					want := "RX"
					if action == "batch" {
						h.afterEdit = func() { h.afterEdit = nil; h.ctx.Post(func() { client.ReplaceText(nil, "X") }) }
						h.Type("R")
						h.Frame()
					} else {
						h.Type("R")
						h.Frame()
						if h.TextInputState().Client != client {
							t.Error("matching edit replaced or blurred the editor")
						}
						if view {
							h.checkDraft(t, path, new("R"))
							if h.view.HasUnsavedChanges() {
								t.Error("view retained conflict")
							}
						} else {
							h.checkDraft(t, path, nil)
							if h.panel.HasUnsavedChanges(path) {
								t.Error("panel retained conflict")
							}
						}
						if action == "undo" {
							h.Key(ui.Cmd, ui.KeyZ)
							want = "B"
						} else {
							h.Type("X")
						}
					}
					h.Frame()
					h.checkDraft(t, path, &want)
					h.Advance(time.Second)
					h.expectWrites(t, 1, d.Revision, want)
				})
			}
		}
	}
}

func TestConflictMixedEndings(t *testing.T) {
	const base = "tail\r\ntwo\nthird\r\n"
	for _, path := range []string{"mixed.go", "source.md", "mixed.md"} {
		t.Run(path, func(t *testing.T) {
			h := openSharedEditors(t, path, base, "panel")
			h.focus(t, false)
			h.Key(ui.Cmd, ui.KeyHome)
			h.Type("B")
			h.checkDraft(t, path, new("B"+base))
			h.disk[path] = "R" + base
			d := h.document(path)
			h.selectDocument(d)
			h.Advance(time.Second)
			if len(h.requests) != 0 {
				t.Fatalf("unexpected writes %+v", h.requests)
			}
			h.focus(t, false)
			h.Key(ui.Cmd, ui.KeyHome)
			h.Key(ui.Shift, ui.KeyRight)
			h.Type("R")
			h.checkDraft(t, path, nil)
			h.Type("X")
			h.Advance(time.Second)
			h.checkDraft(t, path, new("RX"+base))
			h.expectWrites(t, 1, d.Revision, "RX"+base)
		})
	}
}

func TestConflictEditPreservesViewport(t *testing.T) {
	for _, path := range []string{"doc.go", "source.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			base := strings.Repeat("line\n\n", 100) + "last"
			h := openSharedEditors(t, path, base, "panel")
			h.focus(t, false)
			h.Key(ui.Cmd, ui.KeyEnd)
			h.Type("B")
			h.checkDraft(t, path, new(base+"B"))
			h.disk[path] = base + "R"
			d := h.document(path)
			h.selectDocument(d)
			h.focus(t, false)
			h.Key(ui.Cmd, ui.KeyEnd)
			h.Key(ui.Shift, ui.KeyLeft)
			position := func() int {
				if path == "rich.md" {
					return h.panel.Markdown.Document().VisibleParagraphs()[0].Index
				}
				ed := &h.panel.Code
				if path == "source.md" {
					ed = h.panel.Markdown.SourceState()
				}
				return int(ed.ScrollY())
			}
			before := position()
			h.Type("R")
			h.Frame()
			if after := position(); before <= 0 || before != after {
				t.Errorf("viewport %d to %d", before, after)
			}
			h.checkDraft(t, path, nil)
			h.Type("X")
			h.Advance(time.Second)
			h.checkDraft(t, path, new(base+"RX"))
			h.expectWrites(t, 1, d.Revision, base+"RX")
		})
	}
}

func TestInitialDraftStillAutoSaves(t *testing.T) {
	w := mountPanelDocument(t, &filepanel.Document{Path: "doc.go", Revision: "3", Content: "S", Draft: new("B")}, true, 760)
	w.Advance(time.Second)
	w.expectWrites(t, 1, "3", "B")
}
