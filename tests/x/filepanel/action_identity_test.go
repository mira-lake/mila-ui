package filepanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestHeldFileActionAcrossLoads(t *testing.T) {
	for _, label := range []string{"Save", "Undo"} {
		for _, change := range []string{"root", "revision"} {
			t.Run(label+"/"+change, func(t *testing.T) {
				w := newSaveWindow(t, false, false)
				btn, ok := w.Find(label)
				if !ok {
					t.Fatal("missing action")
				}
				pt := btn.Center()
				w.Press(pt, 0)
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
				w.Release(pt)
				w.Frame()
				if got := w.panel.Code.Buffer.String(); got != draft || len(w.requests) != 0 {
					t.Fatalf("replacement became %q, writes %+v", got, w.requests)
				}
			})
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
