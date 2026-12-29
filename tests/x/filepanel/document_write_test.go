package filepanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestDocumentWritePolicyAndTrailingWhitespace(t *testing.T) {
	const initial = "body \t"
	for _, surface := range []string{"panel", "view"} {
		for _, access := range []string{"writable", "read-only"} {
			t.Run(surface+"/"+access, func(t *testing.T) {
				var panel filepanel.State
				var view filepanel.ViewState
				doc := &filepanel.Document{Path: "doc.go", Content: initial, Revision: "1", ReadOnly: access == "read-only"}
				var host string
				var writes []string
				tt, _ := mountDraftHost(t, surface, &panel, &view, doc, &host, func(req filepanel.SaveRequest, done func(string, error)) {
					writes = append(writes, req.Content)
					done("2", nil)
				})
				ed := &panel.Code
				if surface == "view" {
					ed = &view.Code
				}
				ed.Select(0, 0)
				tt.Type("prefix")
				tt.Frame()
				draft := host
				tt.Key(ui.Cmd, ui.KeyS)
				tt.Frame()
				if access == "read-only" {
					if got := ed.Buffer.String(); got != initial || len(writes) != 0 {
						t.Fatalf("read-only text=%q writes=%q", got, writes)
					}
					return
				}
				if want := "prefix" + initial; len(writes) != 1 || writes[0] != want || draft != want {
					t.Fatalf("draft=%q writes=%q, want %q", draft, writes, want)
				}
			})
		}
	}
}
