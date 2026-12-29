package filepanel_test

import (
	"errors"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

type peerFiles struct {
	*sharedFiles
	fromView []bool
}

func openPeerFiles(t *testing.T, path string, auto bool) *peerFiles {
	t.Helper()
	h := &peerFiles{sharedFiles: &sharedFiles{
		saveWindow: &saveWindow{}, path: path,
		disk: map[string]string{path: "base"}, drafts: make(map[string]func() string),
	}}
	h.data = ui.NewSignal(&filepanel.Data{Document: h.document(path)})
	h.doc = ui.NewSignal(h.document(path))
	if path == "source.md" {
		h.panel.Markdown.SetMode(markdowneditor.ModeSource)
		h.view.Markdown.SetMode(markdowneditor.ModeSource)
	}
	save := func(view bool) func(filepanel.SaveRequest, func(string, error)) {
		return func(req filepanel.SaveRequest, done func(string, error)) {
			h.fromView = append(h.fromView, view)
			h.requests = append(h.requests, req)
			h.replies = append(h.replies, done)
		}
	}
	h.prefs = &filepanel.Prefs{TreeClosed: true, DisablePreview: true, AutoSave: auto}
	change := func(view, dirty bool, text string) {
		if read := h.drafts[path]; dirty && read != nil && read() == text {
			return
		}
		if !dirty {
			if h.drafts[path] == nil {
				return
			}
			delete(h.drafts, path)
			h.releases++
		} else {
			h.drafts[path] = func() string { return text }
		}
		// Invalidate only the peer. The focused editor keeps its revision and undo history.
		if view {
			h.data.Set(&filepanel.Data{Document: h.document(path)})
			d := h.document(path)
			d.Revision = h.doc.Peek().Revision
			h.doc.Set(d)
		} else {
			h.view.Reset()
			h.doc.Set(h.document(path))
		}
	}
	h.Tester = panelTester(t, func() {
		ui.Row().Style(s.Size(s.Fill)).Children(func() {
			filepanel.Panel(&h.panel, h.data, filepanel.Options{
				Width: 760, Prefs: h.prefs, OnSave: save(false),
				OnDraftChange: func(_ string, read func() string) {
					if read != nil {
						change(false, true, read())
					}
				},
				OnChange: func(_, text string) {
					if !h.panel.HasUnsavedChanges(path) {
						change(false, false, text)
					}
				},
			})
			ui.Column().Style(s.Width(s.Px(760)), s.Height(s.Fill)).Children(func() {
				filepanel.View(&h.view, h.doc, filepanel.ViewOptions{
					RetainOnUnmount: true, Prefs: h.prefs, OnSave: save(true),
					OnChange: func(_, text string) { change(true, h.view.HasUnsavedChanges(), text) },
				})
			})
		})
	}, 1520, 560)
	h.SetLocale("en")
	h.Frame()
	return h
}

func (h *peerFiles) revision(view bool) string {
	if view {
		return h.doc.Peek().Revision
	}
	return h.data.Peek().Document.Revision
}

func (h *peerFiles) saveFrom(t *testing.T, view bool, revision, text string) {
	t.Helper()
	n := len(h.requests)
	h.save()
	h.expectWrites(t, n+1, revision, text)
	if h.fromView[n] != view || h.requests[n].Path != h.path {
		t.Fatalf("save from view=%v for %q, want view=%v for %q", h.fromView[n], h.requests[n].Path, view, h.path)
	}
}

func (h *peerFiles) editDuringWrite(t *testing.T, view bool) string {
	t.Helper()
	h.focus(t, !view)
	h.Key(0, ui.KeyEnd)
	h.Type("first")
	h.Frame()
	first := "basefirst"
	h.check(t, first, &first, true, true, 0)
	h.saveFrom(t, !view, h.revision(!view), first)
	h.focus(t, view)
	h.Key(0, ui.KeyEnd)
	h.Type("2")
	h.Frame()
	base := h.revision(view)
	client := h.TextInputState().Client
	h.disk[h.path] = first
	code, md := &h.panel.Code, &h.panel.Markdown
	if view {
		code, md = &h.view.Code, &h.view.Markdown
	}
	if filepanel.ResolveKind(h.path, filepanel.KindAuto) == filepanel.KindCode {
		code.Buffer.MarkSavedAt(editor.NewBuffer(first).Snapshot())
	} else {
		md.MarkSavedAs(first)
	}
	// The receipt acknowledges the previous generation of the writing editor.
	// The peer's displayed revision now maps to the saved bytes.
	panel, tab := h.document(h.path), h.document(h.path)
	if view {
		tab.Revision = base
	} else {
		panel.Revision = base
	}
	h.data.Set(&filepanel.Data{Document: panel})
	h.doc.Set(tab)
	h.replies[0]("saved", nil)
	h.Frame()
	h.check(t, "basefirst2", new("basefirst2"), true, true, 1)
	if client == nil || client != h.TextInputState().Client {
		t.Fatal("peer receipt lost focus")
	}
	return base
}

func TestPeerSaveShortcut(t *testing.T) {
	for _, tc := range []struct {
		path, mode string
		view       bool
	}{
		{"a.go", "auto", true},
		{"a.go", "auto", false},
		{"a.go", "loading", true},
		{"source.md", "manual", true},
		{"rich.md", "manual", false},
	} {
		side := "panel"
		if tc.view {
			side = "view"
		}
		t.Run(tc.path+"/"+side+"/"+tc.mode, func(t *testing.T) {
			h := openPeerFiles(t, tc.path, tc.mode != "manual")
			base := h.editDuringWrite(t, tc.view)
			client := h.TextInputState().Client
			if tc.mode == "loading" {
				p, v := *h.data.Peek().Document, *h.doc.Peek()
				p.Loading, v.Loading = true, true
				h.data.Set(&filepanel.Data{Document: &p})
				h.doc.Set(&v)
				h.Frame()
			}
			h.disk[tc.path] = "disk"
			h.data.Set(&filepanel.Data{Document: h.document(tc.path)})
			h.doc.Set(h.document(tc.path))
			h.Frame()
			h.Advance(time.Second)
			h.check(t, "basefirst2", new("basefirst2"), true, true, 1)
			if tc.mode == "loading" {
				if h.TextInputState().Client != nil {
					t.Fatal("loading restored editor focus")
				}
				h.save()
				h.check(t, "basefirst2", new("basefirst2"), true, true, 1)
				h.focus(t, tc.view)
			} else if h.TextInputState().Client != client {
				t.Fatal("external revision blurred the editor")
			}
			h.saveFrom(t, tc.view, base, "basefirst2")
			h.replies[1]("", errors.New("changed on disk"))
			h.Frame()
			h.check(t, "basefirst2", new("basefirst2"), true, true, 2)
			h.Key(ui.Cmd, ui.KeyZ)
			h.Frame()
			h.Advance(time.Second)
			h.check(t, "disk", nil, false, false, 2)
			if h.releases != 1 {
				t.Errorf("draft released %d times", h.releases)
			}
		})
	}
}

func TestPeerSaveAfterReceipt(t *testing.T) {
	for _, path := range []string{"a.go", "source.md"} {
		t.Run(path, func(t *testing.T) {
			h := openPeerFiles(t, path, false)
			view := path == "a.go"
			base := h.editDuringWrite(t, view)
			if view {
				h.Key(ui.Cmd, ui.KeyZ)
				h.Frame()
				h.check(t, "basefirst", nil, false, false, 1)
				h.Key(ui.Cmd|ui.Shift, ui.KeyZ)
				h.Frame()
				h.check(t, "basefirst2", new("basefirst2"), true, true, 1)
			}
			h.replace("base")
			h.check(t, "base", new("base"), true, true, 1)
			h.saveFrom(t, view, base, "base")
			// A matching write releases the host draft and invalidates the peer.
			delete(h.drafts, path)
			if !view {
				h.view.Reset()
			}
			h.settle(view, true)
			h.check(t, "base", nil, false, false, 2)
		})
	}
}
