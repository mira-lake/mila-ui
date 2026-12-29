package filepanel_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestRichCloseKeepsFocusAndDocumentIdentity(t *testing.T) {
	for _, action := range []string{"move", "remove", "reject", "focus"} {
		var other ui.Element
		var changes []string
		var s filepanel.State
		doc := func(root string) *filepanel.Data {
			return &filepanel.Data{
				RootPath: root,
				Document: &filepanel.Document{
					Path: "rich.md", Revision: "1",
				},
			}
		}
		d := ui.NewSignal(doc("old"))
		closed := ""

		tt := panelTester(t, func() {
			other = ui.Button("Elsewhere")
			filepanel.Panel(&s, d, filepanel.Options{
				Prefs: &filepanel.Prefs{TreeClosed: true},
				OnChange: func(_, v string) {
					changes = append(changes, v)
					switch action {
					case "move":
						d.Set(doc("new"))
					case "remove":
						d.Set(&filepanel.Data{RootPath: "old"})
					case "focus":
						other.Focus()
					}
				},
				OnCloseFile: func(p string) {
					closed = d.Peek().RootPath + "/" + p
				},
			})
		}, 760, 560)

		tt.Frame()
		clickEditorBody(t, tt, "rich.md")
		tt.Compose("文", 1)
		tt.Frame()
		if !s.Markdown.Composing() {
			t.Fatal("no composition")
		}

		tt.Key(ui.Cmd, ui.KeyW)
		tt.Frame()

		if !slices.Equal(changes, []string{"文"}) {
			t.Fatalf("%s changes=%q", action, changes)
		}
		switch action {
		case "move", "remove":
			if closed != "" {
				t.Errorf("%s closed %q", action, closed)
			}
		case "focus":
			if !other.Focused() {
				t.Fatal("overrode host focus")
			}
		case "reject":
			tt.Type("X")
			tt.Frame()
			if closed != "old/rich.md" || !slices.Equal(changes, []string{"文", "文X"}) {
				t.Errorf("closed %q changes=%q", closed, changes)
			}
		}
	}
}

func TestMarkdownCompositionDeparture(t *testing.T) {
	for _, mode := range []markdowneditor.Mode{markdowneditor.ModeRich, markdowneditor.ModeSource} {
		for _, action := range []string{"shortcut", "button", "switch"} {
			t.Run(string(mode)+"/"+action, func(t *testing.T) {
				var st filepanel.State
				st.Markdown.SetMode(mode)
				const path = "notes.md"
				data := ui.NewSignal(&filepanel.Data{Document: &filepanel.Document{Path: path}, OpenFiles: []string{path, "other.go"}})
				var events []string
				depart := func(p string) {
					events = append(events, "depart "+p)
					if p == path {
						data.Set(&filepanel.Data{})
					} else {
						data.Set(&filepanel.Data{Document: &filepanel.Document{Path: p}})
					}
				}
				tt := panelTester(t, func() {
					filepanel.Panel(&st, data, filepanel.Options{Width: 1060, Prefs: &filepanel.Prefs{TreeClosed: true, AutoSave: true},
						OnChange: func(_, v string) { events = append(events, "change "+v) },
						OnDraftChange: func(_ string, read func() string) {
							if read != nil {
								events = append(events, "draft "+read())
							} else {
								events = append(events, "release")
							}
						},
						OnSave:      func(req filepanel.SaveRequest, _ func(string, error)) { events = append(events, "save "+req.Content) },
						OnCloseFile: depart, OnSelectFile: depart})
				}, 1060, 580)
				tt.SetLocale("en")
				tt.Frame()
				clickEditorBody(t, tt, path)
				tt.Compose("文", 1)
				tt.Frame()
				if !st.Markdown.Composing() {
					t.Fatal("missing composition")
				}
				target := path
				switch action {
				case "shortcut":
					tt.Key(ui.Cmd, ui.KeyW)
				case "button":
					clickNamed(t, tt, "Close: "+path)
				case "switch":
					target = "other.go"
					clickNamed(t, tt, target)
				}
				tt.Advance(time.Second)
				want := []string{"draft 文", "change 文", "depart " + target, "save 文"}
				// The source editor publishes a native blur after the pointer
				// action. A shortcut alone does not commit its provisional text.
				if mode == markdowneditor.ModeSource {
					want = []string{"depart " + target, "change 文", "draft 文", "save 文"}
				}
				if mode == markdowneditor.ModeSource && action == "shortcut" {
					want = []string{"depart " + target}
				}
				if !slices.Equal(events, want) {
					t.Errorf("events=%q want=%q", events, want)
				}
			})
		}
	}
}
