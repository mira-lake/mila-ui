package filepanel_test

import (
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

// The panel can switch files while the standalone view stays on the first.
// Each edit publishes a fresh snapshot only to the other surface.
type sharedFiles struct {
	*saveWindow
	path              string
	disk              map[string]string
	drafts            map[string]func() string
	seq               int
	reports, releases int
	afterEdit         func()
}

func openSharedFiles(t *testing.T, path, base string) *sharedFiles {
	t.Helper()
	return openSharedEditors(t, path, base, "")
}

func openSharedEditors(t *testing.T, path, base, automatic string) *sharedFiles {
	t.Helper()
	h := &sharedFiles{saveWindow: &saveWindow{}, path: path, disk: map[string]string{path: base, "b.md": base}, drafts: make(map[string]func() string)}
	h.data = ui.NewSignal(&filepanel.Data{Document: h.document(path)})
	h.doc = ui.NewSignal(h.document(path))
	if path == "source.md" {
		h.panel.Markdown.SetMode(markdowneditor.ModeSource)
		h.view.Markdown.SetMode(markdowneditor.ModeSource)
	}
	save := func(req filepanel.SaveRequest, done func(string, error)) {
		h.requests = append(h.requests, req)
		h.replies = append(h.replies, done)
	}
	prefs := &filepanel.Prefs{TreeClosed: true, DisablePreview: true, AutoSave: automatic == "panel"}
	viewPrefs := *prefs
	viewPrefs.AutoSave = automatic == "view"
	h.Tester = panelTester(t, func() {
		h.ctx = ui.Current()
		ui.Row().Style(s.Size(s.Fill)).Children(func() {
			filepanel.Panel(&h.panel, h.data, filepanel.Options{Width: 760, Prefs: prefs, OnSave: save, OnDraftChange: func(p string, read func() string) {
				if read == nil {
					h.releases++
				} else {
					h.reports++
				}
				h.drafts[p] = read
				if h.afterEdit != nil {
					h.afterEdit()
				}
				if p == path {
					h.view.Reset()
					h.doc.Set(h.document(path))
				}
			}})
			ui.Column().Style(s.Width(s.Px(760)), s.Height(s.Fill)).Children(func() {
				filepanel.View(&h.view, h.doc, filepanel.ViewOptions{Prefs: &viewPrefs, OnSave: save, OnChange: func(p, text string) {
					h.drafts[p] = func() string { return text }
					if h.afterEdit != nil {
						h.afterEdit()
					}
					if h.data.Peek().Document.Path == p {
						h.data.Set(&filepanel.Data{Document: h.document(p)})
					}
				}})
			})
		})
	}, 1520, 560)
	h.SetLocale("en")
	h.Frame()
	return h
}

func (h *sharedFiles) document(path string) *filepanel.Document {
	h.seq++
	d := &filepanel.Document{Path: path, Revision: strconv.Itoa(h.seq), Content: h.disk[path]}
	if read := h.drafts[path]; read != nil {
		d.Draft = new(read())
	}
	return d
}

func (h *sharedFiles) focus(t *testing.T, view bool) {
	t.Helper()
	path := h.data.Peek().Document.Path
	if view {
		path = h.path
	}
	for _, field := range h.AccessAll() {
		if field.Name == path && field.Bounds.H > 40 && (field.Bounds.X >= 760) == view {
			h.ClickAt(field.Bounds.Center())
			return
		}
	}
	t.Fatalf("missing editor %s, view=%v", path, view)
}

func (h *sharedFiles) checkDraft(t *testing.T, path string, want *string) {
	t.Helper()
	read := h.drafts[path]
	if read == nil {
		if want != nil {
			t.Errorf("missing host draft for %s, want %q", path, *want)
		}
	} else if want == nil {
		t.Errorf("unexpected host draft for %s: %q", path, read())
	} else if read() != *want {
		t.Errorf("host draft for %s = %q, want %q", path, read(), *want)
	}
}

func (h *sharedFiles) check(t *testing.T, text string, draft *string, panelDirty, viewDirty bool, writes int) {
	t.Helper()
	h.checkDraft(t, h.path, draft)
	for _, view := range []bool{false, true} {
		code, md := &h.panel.Code, &h.panel.Markdown
		if view {
			code, md = &h.view.Code, &h.view.Markdown
		}
		var got string
		if strings.HasSuffix(h.path, ".go") {
			var b strings.Builder
			code.Buffer.Snapshot().WriteTo(&b)
			got = b.String()
		} else {
			got = md.Markdown()
		}
		if got != text {
			t.Errorf("view=%v text %q, want %q", view, got, text)
		}
	}
	if got := h.panel.HasUnsavedChanges(h.path); got != panelDirty {
		t.Errorf("panel dirty %v, want %v", got, panelDirty)
	}
	if got := h.view.HasUnsavedChanges(); got != viewDirty {
		t.Errorf("view dirty %v, want %v", got, viewDirty)
	}
	if len(h.requests) != writes {
		t.Fatalf("writes %+v, want %d", h.requests, writes)
	}
}

func (h *sharedFiles) settle(view, success bool) {
	i := len(h.requests) - 1
	r := h.requests[i]
	if success {
		h.disk[r.Path] = r.Content
	}
	if view {
		if read := h.drafts[r.Path]; read != nil && read() == h.disk[r.Path] {
			delete(h.drafts, r.Path)
		}
		if h.data.Peek().Document.Path == r.Path {
			h.data.Set(&filepanel.Data{Document: h.document(r.Path)})
		}
	}
	if success {
		d := h.document(r.Path)
		h.replies[i](d.Revision, nil)
		if view {
			h.doc.Set(d)
		} else {
			h.data.Set(&filepanel.Data{Document: d})
			h.doc.Set(h.document(r.Path))
		}
	} else {
		h.replies[i]("", errors.New("write failed"))
	}
	h.Frame()
	h.Advance(time.Second)
}

func TestSharedUndoDuringWrite(t *testing.T) {
	for _, path := range []string{"a.go", "mixed.go", "a.md", "source.md"} {
		for _, side := range []string{"panel", "view"} {
			for _, action := range []string{"success", "failure", "switch", "edit"} {
				t.Run(path+"/"+side+"/"+action, func(t *testing.T) {
					base := "base"
					if path == "mixed.go" {
						base = "// sample\r\npackage p\nvar n = 1\r\n"
					}
					view := side == "view"
					h := openSharedFiles(t, path, base)
					h.check(t, base, nil, false, false, 0)
					h.focus(t, view)
					h.Key(ui.Cmd, ui.KeyHome)
					h.Type("edit")
					h.Frame()
					edited := "edit" + base
					h.check(t, edited, &edited, true, true, 0)
					h.save()
					h.check(t, edited, &edited, true, true, 1)
					h.reports, h.releases = 0, 0
					h.Key(ui.Cmd, ui.KeyZ)
					h.Frame()
					h.check(t, base, &base, !view, view, 1)
					want := base
					switch action {
					case "switch":
						original := h.data.Peek().Document
						h.selectDocument(h.document("b.md"))
						h.checkDraft(t, path, &base)
						h.selectDocument(original)
						h.check(t, base, &base, !view, view, 1)
					case "edit":
						h.Key(ui.Cmd, ui.KeyHome)
						h.Type("next")
						h.Frame()
						want = "next" + base
						h.check(t, want, &want, true, true, 1)
					}
					h.settle(view, action != "failure")
					if !view && action != "edit" {
						reports, releases := 2, 0
						if action == "failure" {
							reports, releases = 1, 1
						}
						if h.reports != reports || h.releases != releases {
							t.Errorf("undo and receipt delivered %d drafts and %d releases, want %d drafts and %d releases", h.reports, h.releases, reports, releases)
						}
					}
					if action == "failure" {
						h.check(t, base, nil, false, false, 1)
						return
					}
					h.check(t, want, &want, true, true, 1)
					h.focus(t, view)
					h.save()
					h.check(t, want, &want, true, true, 2)
					revision := h.data.Peek().Document.Revision
					if view {
						revision = h.doc.Peek().Revision
					}
					h.expectWrites(t, 2, revision, want)
					h.settle(view, true)
					h.check(t, want, nil, false, false, 2)
				})
			}
		}
	}
}

func TestSharedProjectRevision(t *testing.T) {
	for _, path := range []string{"a.go", "a.md", "source.md"} {
		t.Run(path, func(t *testing.T) {
			h := openSharedFiles(t, path, "base")
			h.focus(t, true)
			h.replace("draft")
			h.check(t, "draft", new("draft"), true, true, 0)
			base := h.data.Peek().Document.Revision
			for _, disk := range []string{"base", "external"} {
				h.disk[path] = disk
				h.selectDocument(h.document(path))
				h.check(t, "draft", new("draft"), true, true, 0)
			}
			h.focus(t, false)
			h.save()
			h.expectWrites(t, 1, base, "draft")
			h.settle(false, false)
			h.check(t, "draft", new("draft"), true, true, 1)
		})
	}
}

func TestSharedDraftDeparture(t *testing.T) {
	for _, path := range []string{"a.md", "source.md", "a.go"} {
		t.Run(path, func(t *testing.T) {
			h := openSharedFiles(t, path, "base")
			h.focus(t, true)
			h.replace("first")
			h.check(t, "first", new("first"), true, true, 0)
			h.save()
			h.check(t, "first", new("first"), true, true, 1)
			h.focus(t, false)
			h.replace("second")
			h.check(t, "second", new("second"), true, true, 1)
			h.selectDocument(h.document("b.md"))
			h.focus(t, false)
			h.replace("first")
			for _, complete := range []bool{false, true} {
				if complete {
					h.settle(true, true)
				}
				h.checkDraft(t, path, new("second"))
				h.checkDraft(t, "b.md", new("first"))
				if got := h.panel.Markdown.Markdown(); got != "first" {
					t.Fatalf("other tab text %q", got)
				}
			}
			h.selectDocument(h.document(path))
			h.check(t, "second", new("second"), true, true, 1)
			h.focus(t, false)
			h.releases = 0
			h.replace("first")
			h.check(t, "first", nil, false, false, 1)
			if h.releases != 1 {
				t.Errorf("returning to saved text released %d drafts", h.releases)
			}
			h.checkDraft(t, "b.md", new("first"))
		})
	}
}

func TestPanelDraftConflict(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, action := range []string{"undo", "save", "switch", "matched"} {
			t.Run(path+"/"+action, func(t *testing.T) {
				w := mountSession(t, path, true, 760)
				next := &filepanel.Document{Path: path, Revision: "2", Content: "R", Draft: new("B")}
				if action == "matched" {
					next.Content = "B"
				}
				w.selectDocument(next)
				w.Advance(time.Second)
				check := func(text string, dirty bool, n int) {
					t.Helper()
					if w.panelText(path) != text || w.panel.HasUnsavedChanges(path) != dirty || (w.draft != nil) != dirty || dirty && w.draft() != text || len(w.requests) != n {
						t.Fatalf("text %q dirty %v reader %v writes %+v", w.panelText(path), w.panel.HasUnsavedChanges(path), w.draft != nil, w.requests)
					}
				}
				check("B", action != "matched", 0)
				if action == "matched" {
					return
				}
				if action == "switch" {
					w.leaveDocument()
					w.selectDocument(next)
					w.Advance(time.Second)
					check("B", true, 0)
				}
				clickEditorBody(t, w.Tester, path)
				if action == "undo" {
					w.Key(ui.Cmd, ui.KeyZ)
					w.Frame()
					check("R", false, 0)
					return
				}
				w.replace("C")
				w.Advance(time.Second)
				check("C", true, 0)
				w.save()
				w.expectWrites(t, 1, "1", "C")
				w.replies[0]("", errors.New("conflict"))
				w.Frame()
				w.Advance(time.Second)
				check("C", true, 1)
				w.save()
				w.expectWrites(t, 2, "1", "C")
				w.replies[1]("3", nil)
				w.Frame()
				check("C", false, 2)
				w.replace("D")
				w.Advance(time.Second)
				w.expectWrites(t, 3, "3", "D")
			})
		}
	}
}

func TestSharedRepeatedDraft(t *testing.T) {
	for _, path := range []string{"a.go", "source.md", "a.md"} {
		t.Run(path, func(t *testing.T) {
			h := openSharedFiles(t, path, "base")
			h.focus(t, true)
			h.replace("edit")
			h.save()
			h.check(t, "edit", new("edit"), true, true, 1)
			h.Key(ui.Cmd, ui.KeyZ)
			h.Frame()
			h.check(t, "base", new("base"), false, true, 1)
			h.replace("edit")
			h.check(t, "edit", new("edit"), true, true, 1)
			h.settle(true, true)
			h.check(t, "edit", nil, false, false, 1)
		})
	}
}
