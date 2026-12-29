package filepanel_test

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestRichCancelEdit(t *testing.T) {
	for _, mode := range []string{"plain", "source", "again", "detach", "leave", "external"} {
		t.Run(mode, func(t *testing.T) {
			var state filepanel.State
			var ctx *ui.Context
			doc := &filepanel.Document{Path: "rich.md", Content: "hello"}
			data := ui.NewSignal(&filepanel.Data{Document: doc})
			visible := ui.NewSignal(true)
			var changes, drafts, saves []string
			tt := panelTester(t, func() {
				ctx = ui.Current()
				ui.Show(visible.Get, func() {
					filepanel.Panel(&state, data, filepanel.Options{
						Prefs:    &filepanel.Prefs{TreeClosed: true, AutoSave: true},
						OnChange: func(path, s string) { changes = append(changes, path+"="+s) },
						OnDraftChange: func(path string, read func() string) {
							if read != nil {
								drafts = append(drafts, path+"="+read())
							}
						},
						OnSave: func(r filepanel.SaveRequest, _ func(string, error)) { saves = append(saves, r.Path+"="+r.Content) },
					})
				})
			}, 760, 560)
			tt.Frame()
			clickEditorBody(t, tt, doc.Path)
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Compose("pin", 3)
			client := tt.TextInputState().Client
			ctx.Post(func() {
				switch mode {
				case "source":
					state.Markdown.SetMode(markdowneditor.ModeSource)
				case "again":
					client.SetMarkedText(nil, "ni", ui.TextInputRange{Start: 2, End: 2})
				case "detach":
					visible.Set(false)
				case "leave":
					data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "other.md", Content: "other"}})
				case "external":
					data.Set(&filepanel.Data{Document: &filepanel.Document{Path: doc.Path, Revision: "2", Content: "external"}})
				}
			})
			tt.Compose("", 0)
			tt.Frame()
			if mode == "again" {
				tt.Compose("", 0)
			}
			tt.Advance(time.Second)
			if mode == "external" {
				if state.Markdown.Markdown() != "external" || len(changes)+len(drafts)+len(saves) != 0 {
					t.Fatalf("external replacement: %q %q %q", changes, drafts, saves)
				}
				return
			}
			if mode == "leave" && state.Markdown.Markdown() != "other" {
				t.Fatal("changed the next document")
			}
			if mode != "leave" && mode != "detach" && state.Markdown.Markdown() != "" {
				t.Fatalf("selection was not deleted: %q", state.Markdown.Markdown())
			}
			want := doc.Path + "="
			saved := len(saves) == 1 && saves[0] == want
			if mode == "detach" {
				saved = len(saves) == 0
			}
			if len(changes) != 1 || changes[0] != want || len(drafts) != 1 || drafts[0] != want || !saved {
				t.Fatalf("changes %q drafts %q saves %q", changes, drafts, saves)
			}
		})
	}
}

func TestDirtySourceMarkBodyChange(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		for _, mode := range []string{"side", "narrow"} {
			t.Run(path+"/"+mode, func(t *testing.T) {
				width := float32(760)
				if mode == "narrow" {
					width = 380
				}
				w := mountSession(t, path, true, width)
				w.Compose("pin", 3)
				if mode == "narrow" {
					w.Key(ui.Cmd|ui.Shift, ui.KeyY)
					w.Frame()
					if _, ok := w.AccessByRole(ui.RoleTextField, path); ok {
						t.Fatal("tree did not replace editor")
					}
				} else {
					w.prefs.TreePosition = filepanel.TreeLeft
					w.panel.Refresh()
				}
				w.Frame()
				w.Advance(time.Second)
				w.expectWrites(t, 1, "1", "B")
			})
		}
	}
}

func TestSourceMarkBodyChange(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		t.Run(path, func(t *testing.T) {
			var state filepanel.State
			state.Markdown.SetMode(markdowneditor.ModeSource)
			doc := &filepanel.Document{Path: path, Content: "hello"}
			prefs := &filepanel.Prefs{AutoSave: true}
			tt := panelTester(t, func() {
				filepanel.Panel(&state, ui.NewSignal(&filepanel.Data{Document: doc}), filepanel.Options{Prefs: prefs, Width: 760,
					OnSave: func(r filepanel.SaveRequest, _ func(string, error)) { t.Errorf("unexpected write %+v", r) },
				})
			}, 760, 560)
			tt.Frame()
			clickEditorBody(t, tt, path)
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Compose("pin", 3)
			prefs.TreePosition = filepanel.TreeLeft
			state.Refresh()
			tt.Frame()
			tt.Advance(time.Second)
			st := &state.Code
			if path == "doc.md" {
				st = state.Markdown.SourceState()
			}
			if got := st.Buffer.String(); got != doc.Content || state.HasUnsavedChanges(path) {
				t.Fatalf("after tree move %q, composing %v", got, st.Composing())
			}
		})
	}
}

func TestExplicitRichReplacementDeparture(t *testing.T) {
	w := openDraftWindow(t, false, true, "rich.md", "hello")
	md := &w.panel.Markdown
	md.Document().SetSelection(5, 5)
	w.TextInputState().Client.SetMarkedText(&ui.TextInputRange{End: 5}, "pin", ui.TextInputRange{Start: 3, End: 3})
	w.Frame()
	if !md.Composing() {
		t.Fatal("expected active replacement")
	}
	w.leaveDocument()
	w.selectDocument(w.doc.Peek())
	if len(w.requests) != 0 || md.Markdown() != "hello" {
		t.Fatalf("restored %q, writes %+v", md.Markdown(), w.requests)
	}
}

func TestExplicitRichReplacementQueue(t *testing.T) {
	w := newDraftWindow(t, false, false, "rich.md")
	w.save()
	w.replace("hello")
	w.save()
	w.panel.Markdown.Document().SetSelection(5, 5)
	w.TextInputState().Client.SetMarkedText(&ui.TextInputRange{End: 5}, "pin", ui.TextInputRange{Start: 3, End: 3})
	w.Frame()
	w.replies[0]("2", nil)
	w.expectWrites(t, 2, "2", "hello")
}

func TestCloseDuringCaretPreedit(t *testing.T)     { testCloseDuringPreedit(t, false) }
func TestCloseDuringSelectionPreedit(t *testing.T) { testCloseDuringPreedit(t, true) }
func testCloseDuringPreedit(t *testing.T, selectAll bool) {
	var state filepanel.State
	doc := &filepanel.Document{Path: "rich.md", Content: "A"}
	data := ui.NewSignal(&filepanel.Data{Document: doc})
	var draft string
	var closed bool
	tt := panelTester(t, func() {
		filepanel.Panel(&state, data, filepanel.Options{Prefs: &filepanel.Prefs{TreeClosed: true},
			OnDraftChange: func(_ string, read func() string) {
				if read != nil {
					draft = read()
				}
			},
			OnCloseFile: func(string) {
				draft = ""
				closed = true
				data.Set(&filepanel.Data{})
			},
		})
	}, 760, 560)
	tt.Frame()
	clickEditorBody(t, tt, doc.Path)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("B")
	tt.Frame()
	if selectAll {
		tt.Key(ui.Cmd, ui.KeyA)
	}
	tt.Compose("pin", 3)
	tt.Frame()
	if draft != "B" || !state.Markdown.Composing() {
		t.Fatal("missing draft or preedit")
	}
	tt.Key(ui.Cmd, ui.KeyW)
	tt.Frame()
	if !closed || draft != "" {
		t.Fatalf("closed %v, draft %q", closed, draft)
	}
}

func TestRichDeletionBeforePostedChange(t *testing.T) {
	for _, action := range []string{"switch", "close", "shortcut", "receipt"} {
		t.Run(action, func(t *testing.T) {
			var st filepanel.State
			doc := &filepanel.Document{Path: "rich.md", Revision: "1", Content: "abc"}
			data := ui.NewSignal(&filepanel.Data{Document: doc, OpenFiles: []string{doc.Path, "next.go"}})
			var changes, drafts, writes []string
			var reply func(string, error)
			tt := panelTester(t, func() {
				filepanel.Panel(&st, data, filepanel.Options{
					Prefs: &filepanel.Prefs{TreeClosed: true, AutoSave: true},
					OnCloseFile: func(string) {
						if len(changes) != 1 || changes[0] != "bc" {
							t.Errorf("close saw %q", changes)
						}
						data.Set(&filepanel.Data{})
					},
					OnChange: func(_, md string) { changes = append(changes, md) },
					OnDraftChange: func(_ string, read func() string) {
						if read != nil {
							drafts = append(drafts, read())
						}
					},
					OnSave: func(req filepanel.SaveRequest, done func(string, error)) {
						writes = append(writes, req.Content)
						reply = done
					},
				})
			}, 760, 560)
			tt.Frame()
			clickEditorBody(t, tt, doc.Path)
			if action == "receipt" {
				st.Markdown.Document().SetSelection(0, 0)
				tt.Type("x")
				tt.Advance(time.Second)
				if reply == nil {
					t.Fatal("missing write")
				}
				changes, drafts, writes = nil, nil, nil
			}
			d := st.Markdown.Document()
			d.SetSelection(0, d.Text().Len()-2)
			tt.Compose("pin", 3)
			tt.TextInputState().Client.SetMarkedText(nil, "", ui.TextInputRange{})
			switch action {
			case "switch":
				data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "next.go"}})
			case "close":
				data.Set(&filepanel.Data{})
			case "shortcut":
				tt.Key(ui.Cmd, ui.KeyW)
			case "receipt":
				reply("2", nil)
			}
			tt.Frame()
			tt.Advance(time.Second)
			if len(changes) != 1 || changes[0] != "bc" || len(drafts) != 1 || drafts[0] != "bc" || len(writes) != 1 || writes[0] != "bc" {
				t.Fatalf("changes=%q drafts=%q writes=%q", changes, drafts, writes)
			}
		})
	}
}

func TestRichUndoCompositionKeepsDraft(t *testing.T) {
	for _, auto := range []bool{false, true} {
		var st filepanel.State
		doc := &filepanel.Document{Path: "rich.md", Content: "abc"}
		var changes, drafts, writes []string
		tt := panelTester(t, func() {
			filepanel.Panel(&st, ui.NewSignal(&filepanel.Data{Document: doc, OpenFiles: []string{doc.Path}}), filepanel.Options{
				Prefs:    &filepanel.Prefs{TreeClosed: true, AutoSave: auto},
				OnChange: func(_, s string) { changes = append(changes, s) },
				OnDraftChange: func(_ string, read func() string) {
					if read != nil {
						drafts = append(drafts, read())
					}
				},
				OnSave: func(req filepanel.SaveRequest, _ func(string, error)) { writes = append(writes, req.Content) },
			})
		}, 760, 560)
		tt.SetLocale("en")
		tt.Frame()
		clickEditorBody(t, tt, doc.Path)
		st.Markdown.Document().SetSelection(0, 0)
		tt.Type("X")
		tt.Compose("ni", 2)
		tt.Key(ui.Cmd, ui.KeyZ)
		tt.Frame()
		tt.Advance(time.Second)
		_, dot := tt.Find("Unsaved changes")
		want := []string{"Xabc"}
		var saved []string
		if auto {
			saved = want
		}
		if st.Markdown.Markdown() != "Xabc" || !st.HasUnsavedChanges(doc.Path) || dot == auto ||
			!slices.Equal(changes, want) || !slices.Equal(drafts, want) || !slices.Equal(writes, saved) {
			t.Fatalf("auto=%t dot=%t text=%q changes=%q drafts=%q writes=%q", auto, dot, st.Markdown.Markdown(), changes, drafts, writes)
		}
	}
}

func TestRichClauseDepartureSequence(t *testing.T) {
	r := rand.New(rand.NewPCG(83, 7))
	for _, step := range r.Perm(8) {
		var st filepanel.State
		doc := &filepanel.Document{Path: "rich.md", Content: "abc"}
		data := ui.NewSignal(&filepanel.Data{Document: doc, OpenFiles: []string{doc.Path, "next.go"}})
		var changes, drafts, writes []string
		tt := panelTester(t, func() {
			filepanel.Panel(&st, data, filepanel.Options{
				Prefs:    &filepanel.Prefs{TreeClosed: true, AutoSave: true},
				OnChange: func(_, md string) { changes = append(changes, md) },
				OnDraftChange: func(_ string, read func() string) {
					if read != nil {
						drafts = append(drafts, read())
					}
				},
				OnSave: func(req filepanel.SaveRequest, _ func(string, error)) { writes = append(writes, req.Content) },
			})
		}, 760, 560)
		tt.Frame()
		clickEditorBody(t, tt, doc.Path)
		end := step % 2
		st.Markdown.Document().SetSelection(0, end)
		c := tt.TextInputState().Client
		check := func(want bool) {
			t.Helper()
			_, marked := c.MarkedRange()
			if marked != want || marked != st.Markdown.Composing() || marked && len(changes)+len(drafts)+len(writes) != 0 {
				t.Fatalf("step %d: marked=%t composing=%t changes=%q drafts=%q writes=%q", step, marked, st.Markdown.Composing(), changes, drafts, writes)
			}
		}
		c.SetMarkedText(nil, "哈哈", ui.TextInputRange{Start: 2, End: 2})
		check(true)
		c.SetMarkedText(&ui.TextInputRange{Start: 1, End: 2}, "哈", ui.TextInputRange{Start: 1, End: 1})
		tt.Advance(time.Second)
		check(true)
		var want []string
		if step%4 >= 2 {
			c.UnmarkText()
			check(false)
			want = []string{"哈哈" + doc.Content[end:]}
		}
		data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "next.go"}})
		tt.Frame()
		tt.Advance(time.Second)
		if !slices.Equal(changes, want) || !slices.Equal(drafts, want) || !slices.Equal(writes, want) {
			t.Fatalf("step %d: changes=%q drafts=%q writes=%q want=%q", step, changes, drafts, writes, want)
		}
	}
}
