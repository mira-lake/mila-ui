package filepanel_test

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func (w *saveWindow) publish(rev, text string) {
	d := &filepanel.Document{Path: w.doc.Peek().Path, Revision: rev, Content: text}
	w.doc.Set(d)
	w.data.Set(&filepanel.Data{Document: d})
}
func (w *saveWindow) replace(text string) {
	w.Key(ui.Cmd, ui.KeyA)
	w.Type(text)
	w.Frame()
}
func (w *saveWindow) expectWrites(t *testing.T, n int, base, text string) {
	t.Helper()
	if len(w.requests) != n || w.requests[n-1].Revision != base || w.requests[n-1].Content != text {
		t.Fatalf("writes = %+v, want %d ending in %q on %q", w.requests, n, text, base)
	}
}

func TestSavePublicationOrder(t *testing.T) {
	for _, surface := range []string{"panel", "view"} {
		for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
			for _, when := range []string{"before", "after", "none"} {
				for _, reply := range []struct {
					name, version string
					err           error
				}{
					{"version", "2", nil}, {"unchanged", "", nil}, {"failure", "", errors.New("write failed")}, {"cancel", "", context.Canceled},
				} {
					for _, external := range []bool{false, true} {
						if when == "none" && external {
							continue
						}
						t.Run(surface+"/"+path+"/"+when+"/"+reply.name+"/external="+strconv.FormatBool(external), func(t *testing.T) {
							view := surface == "view"
							w := newDraftWindow(t, view, true, path)
							w.save()
							w.replace("C")
							publish := func() {
								if external {
									w.publish("remote", "R")
								} else if reply.version != "" {
									w.publish("2", "B")
								} else {
									w.publish("1", "")
								}
								w.Frame()
							}
							dirty := func() bool {
								if view {
									return w.view.HasUnsavedChanges()
								}
								return w.panel.HasUnsavedChanges(path)
							}
							if when == "before" {
								publish()
								if !dirty() {
									t.Fatal("publication replaced draft while save was in flight")
								}
							}
							w.replies[0](reply.version, reply.err)
							w.Frame()
							if when == "after" {
								publish()
							}
							unrelated := external
							if dirty() != (view || !unrelated) {
								t.Fatal("wrong dirty state after publication")
							}
							if unrelated && !view {
								clickEditorBody(t, w.Tester, path)
								w.replace("C")
							}
							_, manual := w.AccessByRole(ui.RoleButton, "Save")
							if manual != (view && unrelated) {
								t.Fatalf("manual save visible = %v", manual)
							}
							base := "1"
							if reply.version != "" {
								base = reply.version
							}
							if unrelated && !view {
								base = "remote"
							}
							w.save()
							w.expectWrites(t, 2, base, "C")
						})
					}
				}
			}
		}
	}
}

func TestSaveFlightCoalesces(t *testing.T) {
	for _, surface := range []string{"panel", "view"} {
		for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
			t.Run(surface+"/"+path, func(t *testing.T) {
				w := newDraftWindow(t, surface == "view", true, path)
				w.Advance(time.Second)
				w.expectWrites(t, 1, "1", "B")
				w.replace("C")
				w.Advance(time.Second)
				w.replace("D")
				w.save()
				w.replace("E")
				w.expectWrites(t, 1, "1", "B")
				w.replies[0]("2", nil)
				w.expectWrites(t, 2, "2", "E")
				w.replies[0]("stale", nil)
				w.replies[1]("3", nil)
				w.Advance(time.Second)
				w.expectWrites(t, 2, "2", "E")
			})
		}
	}
}

func TestSaveFlightLeavesPanel(t *testing.T) {
	for _, mode := range []string{"away", "return", "reset", "root", "kind"} {
		t.Run(mode, func(t *testing.T) {
			w := newSaveWindow(t, false, true)
			w.save()
			w.Type("C")
			w.Frame()
			w.data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "other.go", Revision: "a"}})
			w.Frame()
			w.expectWrites(t, 1, "1", "B")
			switch mode {
			case "return":
				w.publish("1", "original")
				w.Frame()
				clickEditorBody(t, w.Tester, "doc.go")
				w.replace("D")
				w.save()
			case "reset":
				w.panel.Reset()
			case "root":
				w.data.Set(&filepanel.Data{RootPath: "next", Document: &filepanel.Document{Path: "doc.go", Revision: "1"}})
			case "kind":
				w.data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "doc.go", Kind: filepanel.KindMarkdown, Revision: "1"}})
			}
			w.Frame()
			w.expectWrites(t, 1, "1", "B")
			w.replies[0]("2", nil)
			w.Frame()
			switch mode {
			case "away":
				w.expectWrites(t, 2, "2", "BC")
			case "return":
				w.expectWrites(t, 2, "2", "D")
				if !w.panel.HasUnsavedChanges("doc.go") {
					t.Fatal("old save marked new editor")
				}
			default:
				w.expectWrites(t, 1, "1", "B")
			}
		})
	}
}

func TestRetainedSaveFollowsUp(t *testing.T) {
	w := newSaveWindow(t, true, false)
	w.save()
	w.Type("C")
	w.save()
	w.visible.Set(false)
	w.Frame()
	w.expectWrites(t, 1, "1", "B")
	w.replies[0]("2", nil)
	w.expectWrites(t, 2, "2", "BC")
	w.replies[1]("3", nil)
	w.Frame()
	if w.view.HasUnsavedChanges() || w.dirty {
		t.Fatal("detached follow-up stayed dirty")
	}
}

func TestViewConflictLifetime(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, mode := range []string{"undo", "nil", "move", "retry-empty", "retry-rollback", "edit-undo-retry"} {
			t.Run(path+"/"+mode, func(t *testing.T) {
				w := newDraftWindow(t, true, true, path)
				w.publish("remote", "R")
				w.Frame()
				switch mode {
				case "undo":
					w.Key(ui.Cmd, ui.KeyZ)
					w.Frame()
					w.Frame()
					if w.view.HasUnsavedChanges() || fileViewText(&w.view, path) != "R" {
						t.Fatal("undo did not adopt external revision")
					}
					return
				case "nil":
					d := w.doc.Peek()
					w.doc.Set(nil)
					w.Frame()
					w.doc.Set(d)
					w.Frame()
					clickEditorBody(t, w.Tester, path)
				case "move":
					w.save()
					w.root.Set("moved")
					w.Frame()
					w.replies[0]("retired", nil)
					w.Frame()
				case "edit-undo-retry":
					if path == "doc.go" {
						w.view.Code.Buffer.EndGroup()
					} else if path == "doc.md" {
						w.view.Markdown.SourceState().Buffer.EndGroup()
					} else {
						w.view.Markdown.Document().BreakUndoCoalescing()
					}
					w.Type("x")
					w.Key(ui.Cmd, ui.KeyZ)
					w.Frame()
				}
				n := len(w.requests)
				w.Advance(time.Second)
				if len(w.requests) != n {
					t.Fatal("conflict triggered auto-save")
				}
				w.save()
				w.expectWrites(t, n+1, "1", "B")
				if mode == "retry-rollback" {
					w.publish("1", "")
					w.Frame()
				}
				w.replies[n]("", nil)
				w.Frame()
				w.replace("BD")
				w.Advance(time.Second)
				w.expectWrites(t, n+2, "remote", "BD")
			})
		}
	}

}

func TestOwnedRevisionBound(t *testing.T) {
	w := newSaveWindow(t, false, false)
	for i := 1; i <= 18; i++ {
		if i > 1 {
			w.replace(strconv.Itoa(i))
		}
		w.save()
		w.replies[i-1](strconv.Itoa(i+1), nil)
		w.Frame()
	}
	buf := w.panel.Code.Buffer
	w.publish("4", "old")
	w.Frame()
	if w.panel.Code.Buffer != buf {
		t.Fatal("recent echo replaced editor")
	}
	w.publish("3", "old")
	w.Frame()
	if w.panel.Code.Buffer == buf {
		t.Fatal("evicted revision still recognized")
	}
}

func TestQueuedSaveResetFromDraftCallback(t *testing.T) {
	var state filepanel.State
	var done func(string, error)
	var reset bool
	data := ui.NewSignal(&filepanel.Data{Document: &filepanel.Document{Path: "doc.go", Revision: "1"}})
	tt := panelTester(t, func() {
		filepanel.Panel(&state, data, filepanel.Options{
			Width: 760, Prefs: &filepanel.Prefs{TreeClosed: true},
			OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
				if done != nil {
					t.Fatalf("reset released pending write %+v", req)
				}
				done = complete
			},
			OnDraftChange: func(string, func() string) {
				if reset {
					state.Reset()
				}
			},
		})
	}, 760, 560)
	tt.Frame()
	clickEditorBody(t, tt, "doc.go")
	tt.Type("B")
	tt.Key(ui.Cmd, ui.KeyS)
	tt.Type("C")
	tt.Key(ui.Cmd, ui.KeyS)
	tt.Frame()
	reset = true
	done("2", nil)
}

func TestQueuedSaveLeavesDuringComposition(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := newDraftWindow(t, false, false, path)
			w.save()
			w.Type("C")
			w.save()
			w.Compose("pending", 7)
			w.Frame()
			w.data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "other.go", Revision: "1"}})
			w.Frame()
			w.replies[0]("2", nil)
			w.expectWrites(t, 1, "1", "B")
			w.selectDocument(w.doc.Peek())
			if w.panelText(path) != "BC" || !w.panel.HasUnsavedChanges(path) {
				t.Fatal("manual save must retain committed text without sending it")
			}
			clickEditorBody(t, w.Tester, path)
			w.save()
			w.expectWrites(t, 2, "2", "BC")
		})
	}
}

func TestQueuedSaveDuringComposition(t *testing.T) {
	for _, surface := range []string{"panel", "view"} {
		for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
			t.Run(surface+"/"+path, func(t *testing.T) {
				w := newDraftWindow(t, surface == "view", false, path)
				w.save()
				w.Type("C")
				w.save()
				w.Compose("pending", 7)
				w.Frame()
				w.replies[0]("2", nil)
				w.expectWrites(t, 2, "2", "BC")
				w.replies[1]("3", nil)
				w.Compose("", 0)
				w.Frame()
				if w.dirtyState(surface) {
					t.Fatal("saved committed text stayed dirty after cancellation")
				}
			})
		}
	}
}
