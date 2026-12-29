package filepanel_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func (w *saveWindow) selectDocument(d *filepanel.Document) {
	w.data.Set(&filepanel.Data{Document: d})
	w.Frame()
}

func (w *saveWindow) leaveDocument() {
	w.selectDocument(&filepanel.Document{Path: "other.go", Revision: "other"})
}

func (w *saveWindow) panelText(path string) string {
	if path == "doc.go" {
		return w.panel.Code.Buffer.String()
	}
	return w.panel.Markdown.Markdown()
}

func TestPanelSavePreviewDeparture(t *testing.T) {
	var state filepanel.State
	prefs := &filepanel.Prefs{TreeClosed: true, AutoSave: true, DisablePreview: true}
	doc := &filepanel.Document{Path: "a.html", Revision: "1", Content: "A"}
	data := filepanel.Data{Document: doc}
	var saves int
	tt := newFilesTester(t, &state, &data, &filepanel.Options{Prefs: prefs, OnSave: func(filepanel.SaveRequest, func(string, error)) { saves++ }}, theme.AppearanceLight, 760, 560, "en")
	clickEditorBody(t, tt, doc.Path)
	tt.Type("B")
	tt.Key(ui.Cmd, ui.KeyS)
	tt.Frame()
	selectDoc := func(d *filepanel.Document) { data.Document = d; state.Refresh(); tt.Frame() }
	other := &filepanel.Document{Path: "other.go", Revision: "1"}
	selectDoc(other)
	prefs.DisablePreview = false
	selectDoc(doc)
	if state.Code.Buffer != nil || saves != 1 {
		t.Fatal("expected a source write followed by preview only")
	}
	selectDoc(other)
	if saves != 1 {
		t.Fatal("preview scheduled a write")
	}
}

func TestPanelSaveReattach(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, mode := range []string{"untouched", "host-draft", "restore", "continued-edit", "remote-edit", "same-text"} {
			t.Run(path+"/"+mode, func(t *testing.T) {
				w := openDraftWindow(t, false, true, path, "A")
				w.replace("B")
				w.save()
				d := w.doc.Peek()
				switch mode {
				case "restore", "host-draft", "continued-edit":
					w.replace("BC")
					w.save()
					if mode != "restore" {
						d = &filepanel.Document{Path: path, Revision: "1", Content: "A", Draft: new("BC")}
					}
				case "remote-edit":
					d = &filepanel.Document{Path: path, Revision: "3", Content: "remote"}
				case "same-text":
					d = &filepanel.Document{Path: path, Revision: "1", Content: "A", Draft: new("B")}
				}
				w.leaveDocument()
				w.selectDocument(d)
				if mode == "untouched" {
					w.leaveDocument()
					w.replies[0]("2", nil)
					w.Advance(time.Second)
					w.expectWrites(t, 1, "1", "B")
					return
				}
				want := "BC"
				if mode == "restore" && (!w.panel.HasUnsavedChanges(path) || w.panelText(path) != want) {
					t.Fatal("pending draft not restored")
				}
				if mode == "continued-edit" || mode == "remote-edit" {
					clickEditorBody(t, w.Tester, path)
					want = w.panelText(path) + "D"
					w.replace(want)
				}
				w.expectWrites(t, 1, "1", "B")
				w.replies[0]("2", nil)
				w.Frame()
				if mode == "same-text" {
					if w.panel.HasUnsavedChanges(path) {
						t.Fatal("reopened matching draft was not marked saved")
					}
					return
				}
				if w.panelText(path) != want {
					t.Fatalf("draft became %q, want %q", w.panelText(path), want)
				}
				w.Advance(time.Second)
				base := "2"
				if mode == "remote-edit" {
					base = "3"
				}
				w.expectWrites(t, 2, base, want)
				w.replies[1]("4", nil)
				w.Frame()
				if w.panel.HasUnsavedChanges(path) {
					t.Fatal("follow-up did not mark current editor")
				}
			})
		}
	}
}

func TestPanelReturnOrder(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, done := range []bool{false, true} {
			for _, edit := range []bool{false, true} {
				for _, host := range []struct{ mode, rev, text string }{{"same", "1", "A"}, {"updated", "2", "B"}, {"rollback", "0", "old"}} {
					t.Run(fmt.Sprintf("%s/done=%v/edit=%v/%s", path, done, edit, host.mode), func(t *testing.T) {
						w := openDraftWindow(t, false, true, path, "A")
						w.replace("B")
						w.save()
						w.leaveDocument()
						if done {
							w.replies[0]("2", nil)
							w.Frame()
						}
						w.selectDocument(&filepanel.Document{Path: path, Revision: host.rev, Content: host.text})
						want := host.text
						if host.mode == "same" {
							want = "B"
						}
						if edit {
							clickEditorBody(t, w.Tester, path)
							want += "X"
							w.replace(want)
							w.Advance(time.Second)
							if !done {
								w.expectWrites(t, 1, "1", "B")
							}
						}
						if !done {
							w.replies[0]("2", nil)
							w.Frame()
						}
						w.Advance(time.Second)
						if got := w.panelText(path); got != want {
							t.Fatalf("editor = %q, want %q", got, want)
						}
						if edit {
							base := host.rev
							if host.mode == "same" {
								base = "2"
							}
							w.expectWrites(t, 2, base, want)
							w.replies[1]("4", nil)
							w.Frame()
						}
						if w.panel.HasUnsavedChanges(path) {
							t.Fatal("settled editor remained dirty")
						}
						w.leaveDocument()
						if !edit {
							w.expectWrites(t, 1, "1", "B")
						}
					})
				}
			}
		}
	}
}

func TestPanelCloseLastTab(t *testing.T) {
	for _, mode := range []string{"confirmed", "failed", "failed-away"} {
		t.Run(mode, func(t *testing.T) {
			w := newSaveWindow(t, false, true)
			w.save()
			if mode == "failed-away" {
				w.selectDocument(nil)
			}
			if mode == "confirmed" {
				w.replies[0]("2", nil)
			} else {
				w.replies[0]("", context.Canceled)
			}
			w.Frame()
			if mode != "failed-away" {
				w.selectDocument(nil)
			}
			w.selectDocument(&filepanel.Document{Path: "doc.go", Revision: "1", Draft: new("B")})
			w.Advance(time.Second)
			if mode != "confirmed" {
				w.expectWrites(t, 1, "1", "B")
				clickEditorBody(t, w.Tester, "doc.go")
				w.replace("C")
				w.Advance(time.Second)
				w.expectWrites(t, 2, "1", "C")
				return
			}
			w.expectWrites(t, 1, "1", "B")
			if w.panel.HasUnsavedChanges("doc.go") {
				t.Fatal("the confirmed draft was reopened as dirty")
			}
		})
	}
}

func TestPanelLeavesWithCommittedInput(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, flight := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/flight=%v", path, flight), func(t *testing.T) {
				w := newDraftWindow(t, false, true, path)
				if flight {
					w.save()
				}
				w.Type("C")
				w.Compose("pending", 7)
				w.Frame()
				w.leaveDocument()
				if flight {
					w.replies[0]("2", nil)
					w.expectWrites(t, 2, "2", "BC")
				} else {
					w.expectWrites(t, 1, "1", "BC")
				}
			})
		}
	}
}

func TestPanelReleasesDepartedDraft(t *testing.T) {
	for _, more := range []bool{false, true} {
		t.Run(fmt.Sprint(more), func(t *testing.T) {
			var state filepanel.State
			data := filepanel.Data{Document: &filepanel.Document{Path: "doc.go", Revision: "1"}}
			drafts := map[string]func() string{}
			var replies []func(string, error)
			opts := filepanel.Options{Prefs: &filepanel.Prefs{TreeClosed: true, AutoSave: true}, OnDraftChange: func(path string, read func() string) { drafts[path] = read }, OnSave: func(_ filepanel.SaveRequest, done func(string, error)) { replies = append(replies, done) }}
			tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceLight, 760, 560, "en")
			clickEditorBody(t, tt, "doc.go")
			tt.Type("B")
			tt.Key(ui.Cmd, ui.KeyS)
			if more {
				tt.Type("C")
			}
			tt.Frame()
			data.Document = &filepanel.Document{Path: "other.go", Revision: "a"}
			state.Refresh()
			tt.Frame()
			clickEditorBody(t, tt, "other.go")
			tt.Type("other")
			tt.Frame()
			replies[0]("2", nil)
			if more {
				if drafts["doc.go"] == nil || drafts["doc.go"]() != "BC" {
					t.Fatal("released newer draft")
				}
				replies[1]("3", nil)
			}
			if drafts["doc.go"] != nil || drafts["other.go"]() == "" {
				t.Fatal("failed to release only the saved path")
			}
		})
	}
}

func TestPanelLastTabMovesRoot(t *testing.T) {
	w := newSaveWindow(t, false, true)
	w.save()
	w.replace("BC")
	w.selectDocument(nil)
	w.data.Set(&filepanel.Data{RootPath: "other", Document: &filepanel.Document{Path: "doc.go", Revision: "1", Content: "new"}})
	w.Frame()
	w.replies[0]("2", nil)
	w.Frame()
	if w.panel.Code.Buffer.String() != "new" || w.panel.HasUnsavedChanges("doc.go") {
		t.Fatal("an old root restored its queued draft")
	}
	w.expectWrites(t, 1, "1", "B")
}

func TestPanelReturnWithDeferredPublication(t *testing.T) {
	w := newSaveWindow(t, false, true)
	w.save()
	w.replace("BC")
	w.publish("remote", "R")
	w.Frame()
	w.leaveDocument()
	w.selectDocument(&filepanel.Document{Path: "doc.go", Revision: "remote", Content: "R"})
	if w.panel.Code.Buffer.String() != "BC" {
		t.Fatal("pending draft not restored before completion")
	}
	w.replies[0]("2", nil)
	w.Frame()
	w.expectWrites(t, 1, "1", "B")
	if w.panel.Code.Buffer.String() != "R" || w.panel.HasUnsavedChanges("doc.go") {
		t.Fatal("deferred revision was lost on return")
	}
}

func TestPanelNewDraftAfterDepartedFailure(t *testing.T) {
	w := newSaveWindow(t, false, true)
	w.save()
	w.replace("BC")
	w.leaveDocument()
	w.replies[0]("", context.Canceled)
	w.expectWrites(t, 2, "1", "BC")
	w.replies[1]("", context.Canceled)
	w.selectDocument(&filepanel.Document{Path: "doc.go", Revision: "1", Draft: new("BC")})
	w.Advance(time.Second)
	w.expectWrites(t, 2, "1", "BC")
	clickEditorBody(t, w.Tester, "doc.go")
	w.save()
	w.expectWrites(t, 3, "1", "BC")
}

func TestPanelReturnWithSupersededEcho(t *testing.T) {
	for _, when := range []string{"before-reply", "after-reply"} {
		t.Run(when, func(t *testing.T) {
			w := newSaveWindow(t, false, true)
			w.save()
			w.leaveDocument()
			w.publish("3", "remote")
			w.Frame()
			clickEditorBody(t, w.Tester, "doc.go")
			w.replace("remoteX")
			echo := func() { w.publish("2", "B"); w.Frame() }
			if when == "before-reply" {
				echo()
			}
			w.replies[0]("2", nil)
			w.Frame()
			if when == "after-reply" {
				echo()
			}
			if got := w.panel.Code.Buffer.String(); got != "remoteX" {
				t.Fatalf("old write replaced external draft with %q", got)
			}
			w.Advance(time.Second)
			w.expectWrites(t, 2, "3", "remoteX")
		})
	}
}

func TestQueuedSaveAcrossReplacement(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, replacement := range []struct {
			name, revision, content string
			draft                   *string
		}{
			{"external", "3", "R", nil},
			{"matching", "3", "B", nil},
			{"draft", "3", "R", new("B")},
			{"echo", "2", "B", nil},
		} {
			for _, action := range []string{"edit", "save"} {
				t.Run(path+"/"+replacement.name+"/"+action, func(t *testing.T) {
					w := openDraftWindow(t, false, false, path, "A")
					w.replace("B")
					w.save()
					w.save()
					w.leaveDocument()
					w.selectDocument(&filepanel.Document{Path: path, Revision: replacement.revision, Content: replacement.content, Draft: replacement.draft})
					want := replacement.content
					if replacement.draft != nil {
						want = *replacement.draft
					}
					if got := w.panelText(path); got != want {
						t.Fatalf("reopened %q, want replacement", got)
					}
					clickEditorBody(t, w.Tester, path)
					w.replace("D")
					if action == "save" {
						w.save()
					}
					w.expectWrites(t, 1, "1", "B")
					w.replies[0]("2", nil)
					w.Frame()
					if action == "save" {
						w.expectWrites(t, 2, replacement.revision, "D")
					} else {
						w.expectWrites(t, 1, "1", "B")
					}
				})
			}
		}
	}
}
