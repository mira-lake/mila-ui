package filepanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestHeldFileActionAcrossLoads(t *testing.T) {
	for _, label := range []string{"Save", "Undo"} {
		for _, change := range []string{"root", "revision"} {
			for _, input := range []string{"space", "mouse"} {
				t.Run(label+"/"+change+"/"+input, func(t *testing.T) {
					w := newSaveWindow(t, false, false)
					btn, ok := w.Find(label)
					if !ok {
						t.Fatal("missing action")
					}
					pt := btn.Center()
					if input == "space" {
						if err := w.Focus(label); err != nil {
							t.Fatal(err)
						}
						w.KeyPress(0, ui.KeySpace)
					} else {
						w.Press(pt, 0)
					}
					draft := "second"
					d := &filepanel.Document{Path: "doc.go", Revision: "1", Content: "base", Draft: &draft}
					data := &filepanel.Data{Document: d}
					if change == "root" {
						data.RootPath = "next"
					} else {
						d.Revision = "2"
					}
					w.data.Set(data)
					w.Frame()
					if w.panel.Code.Buffer.String() != draft {
						t.Fatal("replacement not loaded")
					}
					if input == "space" {
						w.KeyRelease(0, ui.KeySpace)
					} else {
						w.Release(pt)
					}
					w.Frame()
					if got := w.panel.Code.Buffer.String(); got != draft || len(w.requests) != 0 {
						t.Fatalf("replacement became %q, writes %+v", got, w.requests)
					}
				})
			}
		}
	}

}
func TestCloseAllStopsAtWorkspaceChange(t *testing.T) {
	var panel filepanel.State
	d := filepanel.Data{RootPath: "/one", OpenFiles: []string{"a.go", "b.go"}, Document: &filepanel.Document{Path: "a.go"}}
	data := ui.NewSignal(&d)
	var closed []string
	tt := panelTester(t, func() {
		filepanel.Panel(&panel, data, filepanel.Options{OnCloseFile: func(p string) {
			closed = append(closed, p)
			next := d
			next.RootPath = "/two"
			data.Set(&next)
		}})
	}, 760, 560)
	tt.SetLocale("en")
	tt.Frame()
	tab, ok := tt.AccessByRole(ui.RoleTab, "a.go")
	if !ok {
		t.Fatal("missing tab")
	}
	tt.RightClickAt(tab.Bounds.Center())
	tt.Frame()
	if err := tt.Click("Close All"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(closed) != 1 {
		t.Fatalf("closed %q", closed)
	}
}

func TestHeldModeActionAcrossLoads(t *testing.T) {
	for _, action := range []string{"html", "markdown", "frontmatter"} {
		for _, change := range []string{"root", "revision", "same"} {
			t.Run(action+"/"+change, func(t *testing.T) {
				var panel filepanel.State
				prefs := &filepanel.Prefs{TreeClosed: true}
				doc := &filepanel.Document{Path: "rich.md", Content: "---\na: b\n---\nhello"}
				label := "Source"
				if action == "html" {
					doc.Path = "a.html"
				}
				if action == "frontmatter" {
					label = "YAML frontmatter · 3 lines"
				}
				data := ui.NewSignal(&filepanel.Data{Document: doc})
				tt := panelTester(t, func() { filepanel.Panel(&panel, data, filepanel.Options{Width: 760, Prefs: prefs}) }, 760, 560)
				tt.SetLocale("en")
				tt.Frame()
				b, ok := tt.Find(label)
				if !ok {
					t.Fatalf("missing %s", label)
				}
				pt := b.Center()
				tt.Press(pt, 0)
				next := *doc
				d := &filepanel.Data{Document: &next}
				if change == "root" {
					d.RootPath = "next"
				}
				if change == "revision" {
					next.Revision = "2"
				}
				data.Set(d)
				tt.Frame()
				tt.Release(pt)
				source := prefs.DisablePreview || panel.Markdown.Mode() == markdowneditor.ModeSource
				if source != (change == "same") {
					t.Fatalf("source mode: %v", source)
				}
			})
		}
	}
}

func TestHeldActionDuringReceipt(t *testing.T) {
	for _, mode := range []string{"html", "publish-first", "receipt-first"} {
		t.Run(mode, func(t *testing.T) {
			path, label, width := "doc.go", "Save", float32(760)
			if mode == "html" {
				path, label, width = "a.html", "View source", 380
			}
			w := mountSession(t, path, false, width)
			w.save()
			if mode == "html" {
				w.leaveDocument()
				w.prefs.DisablePreview = false
				w.selectDocument(w.doc.Peek())
			} else {
				w.replace("BC")
			}
			b, ok := w.Find(label)
			if !ok {
				t.Fatalf("missing %s", label)
			}
			pt := b.Center()
			w.Press(pt, 0)
			if mode == "publish-first" {
				w.publish("2", "B")
				w.Frame()
			}
			w.replies[0]("2", nil)
			w.Frame()
			if mode == "receipt-first" {
				w.publish("2", "B")
				w.Frame()
			}
			w.Release(pt)
			if mode == "html" {
				if !w.prefs.DisablePreview {
					t.Fatal("receipt blocked the source toggle")
				}
			} else {
				w.expectWrites(t, 2, "2", "BC")
			}
		})
	}
}
