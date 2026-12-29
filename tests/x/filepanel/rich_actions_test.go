package filepanel_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestRichCompositionActions(t *testing.T) {
	for _, surface := range []string{"panel", "view"} {
		for _, action := range []string{
			"unmark", "type", "left", "enter", "backspace", "click", "secondary",
			"bold", "blur", "window", "format", "cancel", "delete-selection", "switch", "close",
		} {
			if surface == "view" && (action == "close" || action == "switch") {
				continue
			}
			t.Run(surface+"/"+action, func(t *testing.T) {
				var panel filepanel.State
				var view filepanel.ViewState
				md := &panel.Markdown
				doc := &filepanel.Document{Path: "rich.md", Content: "Draft"}
				data := ui.NewSignal(&filepanel.Data{Document: doc, OpenFiles: []string{doc.Path, "other.go"}})
				var changes, drafts, writes []string
				change := func(_, text string) { changes = append(changes, text) }
				prefs := &filepanel.Prefs{AutoSave: true, TreeClosed: true}
				save := func(r filepanel.SaveRequest, _ func(string, error)) { writes = append(writes, r.Content) }
				var departing string
				tt := panelTester(t, func() {
					if surface == "view" {
						md = &view.Markdown
						filepanel.View(&view, ui.NewSignal(doc), filepanel.ViewOptions{Prefs: prefs, OnChange: change, OnSave: save})
						return
					}
					filepanel.Panel(&panel, data, filepanel.Options{Prefs: prefs, Width: 1060, OnChange: change, OnSave: save,
						OnDraftChange: func(_ string, read func() string) {
							if read != nil {
								drafts = append(drafts, read())
							}
						},
						OnSelectFile: func(path string) {
							departing = md.Markdown()
							data.Set(&filepanel.Data{Document: &filepanel.Document{Path: path}})
						},
						OnCloseFile: func(string) {
							departing = md.Markdown()
							data.Set(&filepanel.Data{})
						},
					})
				}, 1060, 580)
				tt.SetLocale("en")
				tt.Frame()
				clickEditorBody(t, tt, doc.Path)
				md.Document().SetSelection(5, 5)
				if action == "format" {
					md.SetFormattingOpen(true)
				}
				if action == "delete-selection" || action == "backspace" {
					tt.Key(ui.Cmd, ui.KeyA)
				}
				tt.Compose("文", 1)
				tt.Frame()
				if !md.Composing() || len(changes) != 0 || len(drafts) != 0 {
					t.Fatalf("preedit: composing=%v changes=%q drafts=%q", md.Composing(), changes, drafts)
				}
				field, _ := tt.AccessByRole(ui.RoleTextField, doc.Path)
				// Key filters plain keys during composition. KeyPress models a
				// key the input method has passed on to the native editor.
				press := func(key ui.Key) {
					tt.KeyPress(0, key)
					tt.KeyRelease(0, key)
				}
				switch action {
				case "unmark":
					tt.TextInputState().Client.UnmarkText()
				case "type":
					tt.Type("文")
				case "left":
					press(ui.KeyLeft)
				case "enter":
					press(ui.KeyEnter)
				case "backspace":
					press(ui.KeyBackspace)
				case "click":
					tt.ClickAt(field.Bounds.Center())
				case "secondary":
					tt.RightClickAt(field.Bounds.Center())
				case "bold":
					tt.Key(ui.Cmd, ui.KeyB)
				case "blur":
					press(ui.KeyTab)
				case "window":
					tt.SetWindowActive(false)
					tt.Frame()
					tt.SetWindowActive(true)
				case "format":
					if err := tt.Click("Bullet list"); err != nil {
						t.Fatal(err)
					}
				case "cancel", "delete-selection":
					tt.Compose("", 0)
				case "switch":
					if err := tt.Click("other.go"); err != nil {
						t.Fatal(err)
					}
				case "close":
					tt.Key(ui.Cmd, ui.KeyW)
				}
				tt.Frame()
				tt.Advance(time.Second)
				got := md.Markdown()
				if action == "switch" || action == "close" {
					got = departing
				}
				if action == "cancel" {
					if got != "Draft" || len(changes)+len(drafts)+len(writes) != 0 {
						t.Fatalf("cancel: %q changes=%q drafts=%q writes=%q", got, changes, drafts, writes)
					}
					return
				}
				text := "Draft文"
				switch action {
				case "backspace", "delete-selection":
					text = ""
				case "enter":
					text += "\n\n"
				case "format":
					text = "- " + text
				}
				if got != text {
					t.Errorf("document = %q, want %q", got, text)
				}
				want := []string{text}
				if md.Composing() || !slices.Equal(changes, want) || surface == "panel" && !slices.Equal(drafts, want) || !slices.Equal(writes, want) {
					t.Errorf("want %q once: composing=%v changes=%q drafts=%q writes=%q", got, md.Composing(), changes, drafts, writes)
				}
			})
		}
	}
}

func TestRichCompositionProgrammaticDeparture(t *testing.T) {
	for _, surface := range []string{"view", "panel"} {
		for _, action := range []string{"load", "error", "large", "type", "reset", "replace", "dismiss", "selection"} {
			t.Run(surface+"/"+action, func(t *testing.T) {
				var panel filepanel.State
				var view filepanel.ViewState
				md := &panel.Markdown
				doc := &filepanel.Document{Path: "rich.md", Revision: "1", Content: "Draft"}
				current := ui.NewSignal(doc)
				data := ui.NewSignal(&filepanel.Data{Document: doc})
				var changes, writes, drafts []string
				edit := func(_, s string) { changes = append(changes, s) }
				save := func(r filepanel.SaveRequest, _ func(string, error)) { writes = append(writes, r.Content) }
				prefs := &filepanel.Prefs{TreeClosed: true, AutoSave: true}
				tt := panelTester(t, func() {
					if surface == "view" {
						md = &view.Markdown
						filepanel.View(&view, current, filepanel.ViewOptions{Prefs: prefs, OnChange: edit, OnSave: save})
						return
					}
					filepanel.Panel(&panel, data, filepanel.Options{Prefs: prefs, OnChange: edit, OnSave: save, OnDraftChange: func(_ string, read func() string) {
						if read != nil {
							drafts = append(drafts, read())
						}
					}})
				}, 760, 560)
				tt.Frame()
				clickEditorBody(t, tt, doc.Path)
				if action == "selection" {
					tt.Key(ui.Cmd, ui.KeyA)
				}
				tt.Compose("pin", 3)
				tt.Frame()
				if !md.Composing() {
					t.Fatal("missing preedit")
				}
				publish := func(d *filepanel.Document) {
					current.Set(d)
					data.Set(&filepanel.Data{Document: d})
					tt.Frame()
				}
				next := *doc
				switch action {
				case "load", "selection":
					next.Loading = true
				case "error":
					next.Error = "failed"
				case "large":
					next.TooLarge = true
				case "type":
					next.Kind = filepanel.KindCode
				case "replace":
					next.Path = "other.md"
				case "dismiss":
					md.Dismiss()
				case "reset":
					if surface == "view" {
						view.Reset()
					} else {
						panel.Reset()
					}
				}
				publish(&next)
				publish(doc)
				tt.Advance(time.Second)
				if md.Composing() || md.Dirty() || md.Markdown() != "Draft" || len(changes)+len(writes)+len(drafts) != 0 {
					t.Fatalf("text=%q dirty=%v changes=%q drafts=%q saves=%q", md.Markdown(), md.Dirty(), changes, drafts, writes)
				}
			})
		}
	}
}
