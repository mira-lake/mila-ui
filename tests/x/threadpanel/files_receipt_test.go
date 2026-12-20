package threadpanel_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestFilesSearchUndoFollowsQuery(t *testing.T) {
	var state threadpanel.FilesState
	data := threadpanel.FilesData{Tree: sampleFilesTree()}
	opts := threadpanel.FilesOptions{Width: 760}
	tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceLight, 760, 800, "en")
	field, ok := tt.AccessByRole(ui.RoleTextField, "Search files")
	if !ok {
		t.Fatal("missing search field")
	}
	tt.ClickAt(field.Bounds.Center())
	tt.Type("view")
	tt.Type(".go")
	if state.Tree.Query != "view.go" {
		t.Fatalf("search text never published: %q", state.Tree.Query)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	if text := tt.TextInputState().Text; text != "view" || state.Tree.Query != text {
		t.Fatalf("undo left search text %q and tree query %q", text, state.Tree.Query)
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	tt.Frame()
	if text := tt.TextInputState().Text; text != "view.go" || state.Tree.Query != text {
		t.Fatalf("redo left search text %q and tree query %q", text, state.Tree.Query)
	}
}

func TestFilesRichCompositionProtectsDocument(t *testing.T) {
	var state threadpanel.FilesState
	const path = "docs/review.md"
	data := threadpanel.FilesData{Document: &threadpanel.FileDocument{Path: path, Revision: "1", Content: "# Title\n"}}
	opts := threadpanel.FilesOptions{Width: 760, Prefs: &threadpanel.FilesPrefs{TreeClosed: true}, OnSave: func(string, string) { t.Fatal("unexpected save") }}
	tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceLight, 760, 600, "en")
	clickEditorBody(t, tt, path)
	tt.Compose("wen", 3)
	tt.Frame()
	if state.Markdown.Dirty() || !state.HasUnsavedChanges(path) {
		t.Fatal("the provisional mark should protect the document without changing its text")
	}
	tt.Compose("", 0)
	tt.Frame()
	if state.HasUnsavedChanges(path) {
		t.Fatal("a canceled composition kept the clean document locked")
	}
	tt.Compose("wen", 3)
	tt.Type("文")
	tt.Frame()
	if !state.Markdown.Dirty() || !state.HasUnsavedChanges(path) {
		t.Fatal("committed text lost its draft protection")
	}
}

func TestFilesDraftSnapshots(t *testing.T) {
	for _, mode := range []string{"code", "both", "rich", "source"} {
		t.Run(mode, func(t *testing.T) {
			var state threadpanel.FilesState
			path := "doc.go"
			if mode == "rich" || mode == "source" {
				path = "doc.md"
			}
			if mode == "source" {
				state.Markdown.SetMode(markdowneditor.ModeSource)
			}
			data := threadpanel.FilesData{Document: &threadpanel.FileDocument{Path: path, Revision: "1", Content: "abc"}}
			var drafts []func() string
			var texts []string
			opts := threadpanel.FilesOptions{
				Width: 760, Prefs: &threadpanel.FilesPrefs{TreeClosed: true},
				OnDraftChange: func(p string, read func() string) {
					if p != path {
						t.Fatalf("edit attributed to %q", p)
					}
					drafts = append(drafts, read)
				},
			}
			if mode == "both" {
				opts.OnChange = func(_ string, text string) { texts = append(texts, text) }
			}
			tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceLight, 760, 600, "en")
			clickEditorBody(t, tt, path)
			tt.Compose("wen", 3)
			tt.Frame()
			if len(drafts) != 0 {
				t.Fatal("provisional input published a draft")
			}
			tt.Compose("", 0)
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Key(0, ui.KeyBackspace)
			tt.Frame()
			if len(drafts) != 1 || drafts[0] == nil || drafts[0]() != "" {
				t.Fatal("deleting the text must produce an empty draft")
			}
			tt.Key(ui.Cmd, ui.KeyZ)
			tt.Frame()
			if len(drafts) != 2 || drafts[1] != nil {
				t.Fatal("undo to the baseline must release the draft")
			}
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("x")
			tt.Frame()
			data.Document = &threadpanel.FileDocument{Path: "other.go", Revision: "1", Content: "other"}
			state.Refresh()
			tt.Frame()
			if len(drafts) != 3 || drafts[2] == nil || drafts[2]() != "x" || drafts[0]() != "" {
				t.Fatal("edit snapshots changed after navigating away")
			}
			if mode == "both" && (len(texts) != 3 || texts[0] != "" || texts[1] != "abc" || texts[2] != "x") {
				t.Fatalf("unexpected text notifications: %q", texts)
			}
		})
	}
}

func TestFilesDraftAfterSave(t *testing.T) {
	for _, mode := range []string{"code", "source", "rich"} {
		for _, scenario := range []string{"reverted", "overlap", "composing", "replaceSelection"} {
			t.Run(mode+"/"+scenario, func(t *testing.T) {
				checkDraftAfterSave(t, mode, scenario)
			})
		}
	}
}

func checkDraftAfterSave(t *testing.T, mode, scenario string) {
	var state threadpanel.FilesState
	path := "doc.go"
	if mode != "code" {
		path = "doc.md"
	}
	if mode == "source" {
		state.Markdown.SetMode(markdowneditor.ModeSource)
	}
	initial := "A"
	if mode == "source" && scenario == "composing" {
		initial = "A\r\nsecond\n"
	}
	var draft func() string
	var edits, saves int
	data := threadpanel.FilesData{Document: &threadpanel.FileDocument{Path: path, Revision: "1", Content: initial}}
	opts := threadpanel.FilesOptions{
		Width: 760, Prefs: &threadpanel.FilesPrefs{TreeClosed: true},
		OnChange: func(string, string) { edits++ },
		OnSave:   func(string, string) { saves++ },
		OnDraftChange: func(p string, read func() string) {
			if p != path {
				t.Fatalf("draft assigned to %q", p)
			}
			draft = read
			state.Refresh()
		},
	}
	tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceLight, 760, 600, "en")
	publish := func(doc *threadpanel.FileDocument) {
		data.Document = doc
		state.Refresh()
		tt.Frame()
	}
	clickEditorBody(t, tt, path)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("B")
	tt.Key(ui.Cmd, ui.KeyS)
	retained, saved := initial, "B"
	if scenario == "overlap" {
		tt.Type("C")
		tt.Key(ui.Cmd, ui.KeyS)
		tt.Key(0, ui.KeyBackspace)
		publish(&threadpanel.FileDocument{Path: path, Revision: "2", Content: "B"})
		if saves != 2 || draft != nil || state.HasUnsavedChanges(path) {
			t.Fatal("the first receipt should clear the matching draft")
		}
		retained, saved = "B", "BC"
	} else {
		tt.Key(ui.Cmd, ui.KeyZ)
		if saves != 1 || draft != nil {
			t.Fatal("returning to the initial text should clear the draft")
		}
	}
	if scenario == "composing" {
		tt.Key(0, ui.KeyRight)
		tt.Compose("pending", 7)
	}
	if scenario == "replaceSelection" {
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Compose("pending", 7)
		// The rich editor removes the selection before presenting
		// provisional text. Source editors commit it on input end.
		if mode == "rich" {
			retained = ""
		}
	}
	before := edits
	doc := &threadpanel.FileDocument{Path: path, Revision: "3", Content: saved}
	publish(doc)
	if draft == nil || draft() != retained || edits != before {
		t.Fatalf("receipt must restore the draft %q without reporting a user edit", retained)
	}
	if scenario == "composing" || scenario == "replaceSelection" {
		tt.Compose("", 0)
		tt.Frame()
	}
	if scenario == "replaceSelection" {
		retained = ""
	}
	if draft == nil || draft() != retained {
		t.Fatalf("expected draft %q before switching files", retained)
	}
	publish(&threadpanel.FileDocument{Path: "other.go", Revision: "1"})
	doc.Draft = new(draft())
	publish(doc)
	if !state.HasUnsavedChanges(path) || mode == "code" && state.Code.Buffer.String() != retained ||
		mode != "code" && state.Markdown.Markdown() != retained {
		t.Fatal("reopening the file lost the retained edit")
	}
}

func TestFilesDraftBelongsToEditorKind(t *testing.T) {
	const path = "doc"
	for _, pair := range []struct{ from, to threadpanel.FileKind }{
		{threadpanel.FileKindMarkdown, threadpanel.FileKindCode},
		{threadpanel.FileKindCode, threadpanel.FileKindMarkdown},
		{threadpanel.FileKindCode, threadpanel.FileKindBinary},
	} {
		var state threadpanel.FilesState
		data := threadpanel.FilesData{Document: &threadpanel.FileDocument{Path: path, Revision: "1", Kind: pair.from, Content: "original", Draft: new("unsaved")}}
		opts := threadpanel.FilesOptions{Width: 760, Prefs: &threadpanel.FilesPrefs{TreeClosed: true}}
		tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceLight, 760, 600, "en")
		if !state.HasUnsavedChanges(path) {
			t.Fatalf("missing initial draft for kind %v", pair.from)
		}
		data.Document = &threadpanel.FileDocument{Path: path, Loading: true}
		state.Refresh()
		tt.Frame()
		if !state.HasUnsavedChanges(path) {
			t.Errorf("loading with unknown kind lost draft for kind %v", pair.from)
		}
		data.Document = &threadpanel.FileDocument{Path: path, Revision: "2", Kind: pair.to, Content: "replacement"}
		state.Refresh()
		tt.Frame()
		if state.HasUnsavedChanges(path) {
			t.Errorf("kind %v still reports the previous kind %v draft", pair.to, pair.from)
		}
	}
}

func TestFilesSaveAcknowledgement(t *testing.T) {
	for _, marked := range []string{"文", "wen"} {
		t.Run(marked, func(t *testing.T) {
			var state threadpanel.FilesState
			doc := &threadpanel.FileDocument{Path: "src/view.go", Revision: "1"}
			data := threadpanel.FilesData{RootPath: "project", Document: doc}
			prefs := threadpanel.FilesPrefs{AutoSave: true, TreeClosed: true}
			var edits, saves []string
			opts := threadpanel.FilesOptions{Width: 760, Prefs: &prefs,
				OnChange: func(p, text string) { edits = append(edits, text) },
				OnSave: func(p, text string) {
					if p != data.Document.Path {
						t.Fatalf("unexpected save for %s", p)
					}
					saves = append(saves, text)
					data.Document = &threadpanel.FileDocument{Path: p, Revision: strconv.Itoa(len(saves) + 1), Content: text}
					state.Refresh()
				},
			}
			tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceLight, 760, 800, "en")
			clickEditorBody(t, tt, doc.Path)
			buf := state.Code.Buffer
			tt.Compose(marked, len([]rune(marked)))
			if !state.HasUnsavedChanges(doc.Path) || state.HasUnsavedChanges("other.go") {
				t.Fatal("marked text should protect just the active file")
			}
			tt.Advance(time.Second)
			if len(edits) != 0 || len(saves) != 0 {
				t.Fatalf("marked text published: %v %v", edits, saves)
			}
			tt.Type("文")
			tt.Advance(time.Second)
			tt.Frame()
			if len(edits) != 1 || edits[0] != "文" || len(saves) != 1 || saves[0] != "文" || data.Document.Revision != "2" {
				t.Fatalf("missing or duplicate commit: edits=%q saves=%q revision=%s", edits, saves, data.Document.Revision)
			}
			if state.Code.Buffer != buf || !state.Code.Focused() || !buf.CanUndo() || buf.Modified() {
				t.Fatalf("save replaced editing state: same=%t focused=%t undo=%t dirty=%t", state.Code.Buffer == buf, state.Code.Focused(), buf.CanUndo(), buf.Modified())
			}
			tt.Advance(time.Second)
			if len(saves) != 1 || len(edits) != 1 {
				t.Fatal("acknowledgement echoed an edit")
			}
			tt.Key(ui.Cmd, ui.KeyZ)
			tt.Frame()
			if buf.String() != "" || !buf.Modified() {
				t.Fatal("save discarded undo")
			}
			tt.Type("next")
			tt.Advance(time.Second)
			if len(saves) != 2 || saves[1] != "next" || data.Document.Revision != "3" || state.Code.Buffer != buf || buf.Modified() {
				t.Fatalf("second edit stayed on old revision: saves=%v revision=%q", saves, data.Document.Revision)
			}
			tt.Type("pending")
			data.Document = &threadpanel.FileDocument{Path: doc.Path, Revision: "4", Content: "external"}
			state.Refresh()
			tt.Frame()
			tt.Type("stale")
			buf.Set("old")
			tt.Advance(time.Second)
			if len(saves) != 2 || state.Code.Buffer == buf || state.Code.Buffer.String() != "external" || state.Code.Buffer.CanUndo() || state.Code.Focused() {
				t.Fatal("external revision inherited stale edits, pending save or focus")
			}
		})
	}
}

func filesSaveTester(t *testing.T, path, initial string, auto bool) (*fileInputWindow, func(string, string)) {
	t.Helper()
	w := new(fileInputWindow)
	w.source = &w.panel.Code
	if path == "doc.md" {
		w.panel.Markdown.SetMode(markdowneditor.ModeSource)
		w.source = w.panel.Markdown.SourceState()
	}
	data := threadpanel.FilesData{RootPath: "first", Document: &threadpanel.FileDocument{Path: path, Revision: "1", Content: initial}}
	opts := threadpanel.FilesOptions{Width: 760, Prefs: &threadpanel.FilesPrefs{TreeClosed: true, AutoSave: auto},
		OnChange: func(_, text string) { w.changes = append(w.changes, text) },
		OnSave: func(p, text string) {
			if p != path {
				t.Fatalf("save sent to %q", p)
			}
			w.saves = append(w.saves, text)
		},
	}
	w.Tester = newFilesTester(t, &w.panel, &data, &opts, theme.AppearanceLight, 760, 600, "en")
	clickEditorBody(t, w.Tester, path)
	return w, func(rev, content string) {
		data.Document = &threadpanel.FileDocument{Path: path, Revision: rev, Content: content}
		w.panel.Refresh()
		w.Frame()
	}
}

func TestFilesLateSaveBaseline(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		t.Run(path, func(t *testing.T) {
			w, publish := filesSaveTester(t, path, "A", false)
			buf := w.source.Buffer
			check := func(text string, dirty bool) {
				t.Helper()
				if w.panel.HasUnsavedChanges(path) != dirty || w.panel.HasUnsavedChanges("other.md") {
					t.Fatalf("wrong saved state for %q after a late acknowledgement", text)
				}
				if w.source.Buffer != buf || buf.String() != text || !buf.CanUndo() || !w.source.Focused() {
					t.Fatalf("lost editing state at %q", text)
				}
				_, save := w.AccessByRole(ui.RoleButton, "Save")
				_, dot := w.Find("Unsaved changes")
				if save != dirty || dot != dirty || path == "doc.md" && w.panel.Markdown.Dirty() != dirty {
					t.Errorf("at %q: save=%t dot=%t markdown dirty=%t, want dirty=%t", text, save, dot, w.panel.Markdown.Dirty(), dirty)
				}
			}
			w.Key(ui.Cmd, ui.KeyA)
			w.Type("B")
			w.Key(ui.Cmd, ui.KeyS)
			w.Type("X")
			publish("2", "B")
			check("BX", true)
			w.Key(0, ui.KeyBackspace)
			check("B", false)
			if buf.Modified() {
				t.Error("native save marker did not catch up at B")
			}
			w.Key(ui.Cmd, ui.KeyS)
			w.expect(t, []string{"B", "BX", "B"}, []string{"B"})
			w.Key(ui.Cmd, ui.KeyA)
			w.Type("A")
			check("A", true)
			w.Key(ui.Cmd, ui.KeyS)
			w.expect(t, []string{"B", "BX", "B", "A"}, []string{"B", "A"})
		})
		for _, auto := range []bool{false, true} {
			t.Run(path+"/revertedBeforeAck/auto="+strconv.FormatBool(auto), func(t *testing.T) {
				w, publish := filesSaveTester(t, path, "A", auto)
				w.Key(ui.Cmd, ui.KeyA)
				w.Type("B")
				w.Key(ui.Cmd, ui.KeyS)
				w.Key(ui.Cmd, ui.KeyA)
				w.Type("A")
				publish("2", "B")
				if auto {
					w.Advance(time.Second)
				} else {
					if _, ok := w.AccessByRole(ui.RoleButton, "Save"); !ok {
						t.Error("missing Save for A after confirming B")
					}
					w.Key(ui.Cmd, ui.KeyS)
				}
				w.expect(t, []string{"B", "A"}, []string{"B", "A"})
			})
		}
		t.Run(path+"/auto", func(t *testing.T) {
			w, publish := filesSaveTester(t, path, "A", true)
			w.Key(ui.Cmd, ui.KeyA)
			w.Type("B")
			w.Key(ui.Cmd, ui.KeyS)
			w.Type("X")
			publish("2", "B")
			w.Key(ui.Cmd, ui.KeyA)
			w.Type("A")
			w.Advance(time.Second)
			w.expect(t, []string{"B", "BX", "A"}, []string{"B", "A"})
			w.Key(ui.Cmd, ui.KeyA)
			w.Type("B")
			w.Advance(time.Second)
			w.expect(t, []string{"B", "BX", "A", "B"}, []string{"B", "A"})
		})
	}
}

func TestFilesOverlappingSaves(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		for _, order := range []string{"ordered", "coalesced"} {
			t.Run(path+"/"+order, func(t *testing.T) {
				w, publish := filesSaveTester(t, path, "", false)
				buf := w.source.Buffer
				w.Type("submitted")
				w.Key(ui.Cmd, ui.KeyS)
				w.Type("X")
				w.Key(ui.Cmd, ui.KeyS)
				// End the typing group so Undo removes just the last edit.
				w.Key(0, ui.KeyLeft)
				w.Key(0, ui.KeyRight)
				w.Type("Y")
				w.Key(ui.Shift, ui.KeyLeft)
				sel := w.source.Selection()
				ack := func(rev, text string) {
					t.Helper()
					publish(rev, text)
					if w.source.Buffer != buf || w.source.Buffer.String() != "submittedXY" || !w.source.Focused() ||
						!buf.CanUndo() || w.source.Selection() != sel || w.source.SelectedText() != "Y" {
						t.Fatalf("after %q: same=%t text=%q focus=%t undo=%t selection=%v", text, w.source.Buffer == buf, w.source.Buffer.String(), w.source.Focused(), w.source.Buffer.CanUndo(), w.source.Selection())
					}
				}
				if order == "ordered" {
					ack("z", "submitted")
				}
				ack("a", "submittedX")
				w.expect(t, []string{"submitted", "submittedX", "submittedXY"}, []string{"submitted", "submittedX"})
				if order == "ordered" {
					w.Key(ui.Cmd, ui.KeyZ)
				} else if err := w.Click("Undo"); err != nil {
					t.Fatal(err)
				}
				if buf.String() != "submittedX" || !buf.CanRedo() || buf.Modified() {
					t.Fatalf("undo to confirmed content: %q, redo=%t modified=%t", buf.String(), buf.CanRedo(), buf.Modified())
				}
				w.Key(ui.Cmd|ui.Shift, ui.KeyZ)
				publish("external", "submitted")
				if w.source.Buffer == buf || w.source.Buffer.CanUndo() || w.source.Focused() || w.source.Buffer.String() != "submitted" {
					t.Fatal("retired request consumed an external revision")
				}
			})
		}
	}
}

func TestFilesSaveAcknowledgementAfterTyping(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		t.Run(path, func(t *testing.T) {
			w, publish := filesSaveTester(t, path, "", false)
			w.Type("submitted")
			w.Key(ui.Cmd, ui.KeyS)
			w.expect(t, []string{"submitted"}, []string{"submitted"})
			buf := w.source.Buffer
			w.Type(" newer")
			publish("2", w.saves[0])
			if w.source.Buffer != buf || !buf.Modified() || buf.String() != "submitted newer" || !buf.CanUndo() || !w.source.Focused() {
				t.Fatalf("late save replaced newer input, same=%t dirty=%t text=%q undo=%t focus=%t", w.source.Buffer == buf, buf.Modified(), buf.String(), buf.CanUndo(), w.source.Focused())
			}
			w.Key(ui.Cmd, ui.KeyS)
			w.expect(t, []string{"submitted", "submitted newer"}, []string{"submitted", "submitted newer"})
			publish("3", w.saves[1])
			if w.source.Buffer != buf || buf.Modified() || !buf.CanUndo() || !w.source.Focused() {
				t.Fatal("matching manual save did not confirm in place")
			}
			publish("4", w.saves[1])
			if w.source.Buffer == buf || w.source.Buffer.CanUndo() || w.source.Focused() {
				t.Fatal("unrequested identical external revision was treated as a save")
			}
		})
	}
}

func TestFilesAutoSaveAfterPartialReceipt(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		for _, second := range []string{"B", "BC"} {
			t.Run(path+"/"+second, func(t *testing.T) {
				w, publish := filesSaveTester(t, path, "", true)
				changes := []string{"B"}
				w.Type("B")
				w.Key(ui.Cmd, ui.KeyS)
				if second == "BC" {
					w.Type("C")
					changes = append(changes, second)
				}
				w.Key(ui.Cmd, ui.KeyS)
				w.Key(ui.Cmd, ui.KeyA)
				w.Key(0, ui.KeyBackspace)
				publish("2", "B")
				w.Advance(time.Second)
				w.expect(t, append(changes, ""), []string{"B", second, ""})
				publish("3", "")
				w.Advance(time.Second)
				if w.source.Buffer.Modified() || len(w.saves) != 3 {
					t.Fatal("empty draft was not confirmed exactly once")
				}
			})
		}
		t.Run(path+"/latest", func(t *testing.T) {
			w, publish := filesSaveTester(t, path, "", true)
			w.Type("B")
			w.Key(ui.Cmd, ui.KeyS)
			w.Type("C")
			w.Key(ui.Cmd, ui.KeyS)
			publish("2", "B")
			w.Advance(time.Second)
			w.expect(t, []string{"B", "BC"}, []string{"B", "BC"})
		})
	}
}

func TestFilesPartialReceiptBeforeSwitch(t *testing.T) {
	var state threadpanel.FilesState
	var saves []string
	data := ui.NewSignal(&threadpanel.FilesData{Document: &threadpanel.FileDocument{Path: "doc.go", Revision: "1"}})
	tt := panelTester(t, func() {
		threadpanel.FilesPanel(&state, data, threadpanel.FilesOptions{
			Width: 760, Prefs: &threadpanel.FilesPrefs{TreeClosed: true, AutoSave: true},
			OnSave: func(path, text string) {
				saves = append(saves, text)
				if len(saves) == 2 {
					data.Set(&threadpanel.FilesData{Document: &threadpanel.FileDocument{Path: path, Revision: "2", Content: "B"}})
				}
			},
		})
	}, 760, 600)
	clickEditorBody(t, tt, "doc.go")
	tt.Type("B")
	tt.Key(ui.Cmd, ui.KeyS)
	tt.Type("C")
	tt.Key(ui.Cmd, ui.KeyS)
	if state.Code.Buffer.String() != "BC" || !state.Code.Focused() {
		t.Fatal("synchronous acknowledgement replaced the newer edit")
	}
	data.Set(&threadpanel.FilesData{Document: &threadpanel.FileDocument{Path: "other.go", Revision: "1"}})
	tt.Advance(time.Second)
	if len(saves) != 2 || saves[0] != "B" || saves[1] != "BC" {
		t.Fatalf("switch flushed an already submitted draft: %q", saves)
	}
}

func TestFilesReceiptDuringReconversion(t *testing.T) {
	for _, draft := range []string{"A", "B"} {
		t.Run(draft, func(t *testing.T) {
			w, publish := filesSaveTester(t, "doc.go", "A", true)
			w.Key(ui.Cmd, ui.KeyA)
			w.Type("B")
			w.Key(ui.Cmd, ui.KeyS)
			if draft == "A" {
				w.Key(ui.Cmd, ui.KeyA)
				w.Type("A")
			}
			w.Key(ui.Cmd, ui.KeyA)
			w.Compose(draft, 1)
			publish("2", "B")
			w.Type(draft)
			w.Advance(time.Second)
			if draft == "A" {
				w.expect(t, []string{"B", "A"}, []string{"B", "A"})
			} else {
				w.expect(t, []string{"B"}, []string{"B"})
				if w.source.Buffer.Modified() {
					t.Fatal("reconversion left the confirmed text modified")
				}
			}
		})
	}
}

func TestFilesReceiptBeforeReset(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		t.Run(path, func(t *testing.T) {
			w, publish := filesSaveTester(t, path, "", true)
			w.Type("B")
			w.Key(ui.Cmd, ui.KeyS)
			w.Key(ui.Cmd, ui.KeyS)
			w.Compose("pending", 7)
			publish("2", "B")
			w.panel.Reset()
			if buf := w.source.Buffer; buf.String() != "B" || buf.Modified() {
				t.Fatalf("after reset: text=%q modified=%t", buf.String(), buf.Modified())
			}
			w.Advance(time.Second)
			w.expect(t, []string{"B"}, []string{"B", "B"})
			buf := w.source.Buffer
			publish("3", "B")
			if w.source.Buffer == buf {
				t.Fatal("reset retained a pending receipt")
			}
		})
	}
}

func TestFilesSaveDuringComposition(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		t.Run(path, func(t *testing.T) {
			w, publish := filesSaveTester(t, path, "", true)
			buf := w.source.Buffer
			w.Type("B")
			w.Key(ui.Cmd, ui.KeyS)
			w.Key(ui.Cmd, ui.KeyS)
			w.Compose("preedit", 7)
			publish("2", "B")
			publish("3", "B")
			w.Advance(time.Second)
			if w.source.Buffer != buf || !w.source.Focused() || buf.String() != "Bpreedit" || !buf.Modified() {
				t.Fatal("repeated save lost or confirmed provisional text")
			}
			w.Compose("", 0)
			w.Advance(time.Second)
			w.expect(t, []string{"B"}, []string{"B", "B"})
			if buf.String() != "B" || buf.Modified() || !buf.CanUndo() {
				t.Fatal("cancel did not return to the confirmed text")
			}
			publish("4", "B")
			if w.source.Buffer == buf {
				t.Fatal("consumed an extra acknowledgement")
			}
		})
	}
}

func TestFilesRichAutoSaveAfterUndo(t *testing.T) {
	w, publish := filesSaveTester(t, "doc.md", "", true)
	md := &w.panel.Markdown
	md.SetMode(markdowneditor.ModeRich)
	w.Frame()
	clickEditorBody(t, w.Tester, "doc.md")
	w.Type("draft")
	w.Key(ui.Cmd, ui.KeyS)
	w.Key(ui.Cmd, ui.KeyZ)
	w.Frame()
	if md.Dirty() || md.Markdown() != "" {
		t.Fatal("undo did not return to the original baseline")
	}
	publish("2", "draft")
	if !md.Dirty() || !md.CanRedo() {
		t.Fatal("late receipt lost the rich undo position")
	}
	md.SetMode(markdowneditor.ModeSource)
	w.Frame()
	w.Advance(time.Second)
	if len(w.saves) != 2 || w.saves[0] != "draft" || w.saves[1] != "" {
		t.Fatalf("mode change lost the reverted draft: %q", w.saves)
	}
	publish("3", "")
	md.SetMode(markdowneditor.ModeRich)
	w.Frame()
	if md.Dirty() || md.Markdown() != "" {
		t.Fatal("confirmed baseline did not survive the round trip")
	}
}

func TestFilesRichSaveBaseline(t *testing.T) {
	w, publish := filesSaveTester(t, "doc.md", "", false)
	md := &w.panel.Markdown
	md.SetMode(markdowneditor.ModeRich)
	w.Frame()
	doc := md.Document()
	doc.InsertText("first")
	w.Frame()
	if err := w.Click("Save"); err != nil {
		t.Fatal(err)
	}
	doc.BreakUndoCoalescing()
	doc.InsertText(" second")
	w.Frame()
	publish("2", "first")
	if md.Document() != doc || !md.Dirty() || md.Markdown() != "first second" {
		t.Fatal("late save replaced the rich draft")
	}
	if err := w.Click("Undo"); err != nil {
		t.Fatal(err)
	}
	if md.Dirty() || md.Markdown() != "first" || !md.CanRedo() {
		t.Fatal("undo did not restore confirmed rich text")
	}
}

func TestFilesPromotionSweepStops(t *testing.T) {
	var state threadpanel.FilesState
	doc := &threadpanel.FileDocument{Path: "doc.go", Revision: "1", Content: "sample"}
	show, disabled := ui.NewSignal(true), ui.NewSignal(false)
	policy := ui.NewSignal(motion.Policy{ReduceMotion: true})
	tt := panelTester(t, func() {
		motion.Adopt(policy)
		ui.Show(show.Get, func() {
			threadpanel.FilesPanel(&state, ui.NewSignal(&threadpanel.FilesData{Document: doc}), threadpanel.FilesOptions{
				Width: 760, OnOpenInTab: func(string) {},
			}).Disabled(disabled)
		})
	}, 760, 540)
	tt.Frame()
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatal("reduced motion started a sweep")
	}
	policy.Set(motion.Policy{})
	tt.Frame()
	tt.Frame()
	tt.Advance(time.Second)
	if tt.Timers() == 0 {
		t.Fatal("no pending sweep")
	}
	for _, stop := range []struct {
		name  string
		pause func(bool)
	}{
		{"disabled", disabled.Set}, {"inactive", func(paused bool) { tt.SetWindowActive(!paused) }}, {"hidden", tt.SetWindowHidden}, {"reduced", tt.SetReduceMotion},
	} {
		stop.pause(true)
		tt.Frame()
		if n := tt.Timers(); n != 0 {
			t.Fatalf("sweep left %d timer(s) when %s", n, stop.name)
		}
		stop.pause(false)
		tt.Frame()
		tt.Frame()
		if tt.Timers() == 0 {
			t.Fatalf("sweep never resumed after %s", stop.name)
		}
	}
	show.Set(false)
	tt.Frame()
	if n := tt.Timers(); n != 0 {
		t.Fatalf("sweep left %d timer(s) after unmount", n)
	}
}

func TestPanelOwnedStateClose(t *testing.T) {
	(*threadpanel.ArtifactViewState)(nil).Reset()
	(*threadpanel.ArtifactsState)(nil).Reset()
	(*threadpanel.GitState)(nil).Reset()
	doc := sampleArtifactsData().Items[1]
	for _, tc := range []struct {
		name  string
		state interface{ Reset() }
		build func(any)
	}{
		{"document", &threadpanel.ArtifactViewState{}, func(v any) {
			threadpanel.ArtifactView(v.(*threadpanel.ArtifactViewState), ui.NewSignal(&doc), threadpanel.ArtifactViewOptions{})
		}},
		{"artifacts", &threadpanel.ArtifactsState{SelectedID: doc.ID}, func(v any) {
			threadpanel.ArtifactsPanel(v.(*threadpanel.ArtifactsState), ui.NewSignal(&threadpanel.ArtifactsData{Items: []threadpanel.Artifact{doc}}), threadpanel.ArtifactsOptions{Width: 850})
		}},
		{"actions", &threadpanel.GitState{}, func(v any) {
			gitData := sampleGitData()
			threadpanel.GitPanel(v.(*threadpanel.GitState), ui.NewSignal(&gitData), threadpanel.GitOptions{})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			show := ui.NewSignal(true)
			tt := panelTester(t, func() {
				ui.Show(show.Get, func() { tc.build(tc.state) })
			}, 850, 700, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			if tc.name == "actions" {
				tt.SetLocale("en")
			}
			for i := range 2 {
				tt.Frame()
				tt.Frame()
				switch st := tc.state.(type) {
				case *threadpanel.ArtifactViewState:
					if st.Markdown.View() == nil {
						t.Fatalf("missing reader on pass %d, text=%v", i, tt.HasText("Final Report"))
					}
				case *threadpanel.ArtifactsState:
					if !tt.HasText("Final Report") {
						t.Fatal("missing document preview")
					}
				case *threadpanel.GitState:
					if err := tt.Click("More Git actions"); err != nil {
						t.Fatal(err)
					}
					if !tt.HasText("Amend last commit") {
						t.Fatal("missing Git action")
					}
				}
				tc.state.Reset()
				tc.state.Reset()
				if st, ok := tc.state.(*threadpanel.ArtifactViewState); ok && st.Markdown.View() != nil {
					t.Fatal("reader remained attached")
				}
				if tt.HasText("Amend last commit") {
					t.Fatal("action menu remained open")
				}
				show.Set(false)
				tt.Frame()
				if tt.Timers() != 0 {
					t.Fatalf("retained %d timers", tt.Timers())
				}
				show.Set(true)
			}
		})
	}
}

func TestFilesComposingRefreshAndCancel(t *testing.T) {
	var state threadpanel.FilesState
	doc := &threadpanel.FileDocument{Path: "doc.go", Revision: "1"}
	data := threadpanel.FilesData{Document: doc}
	var saves, edits []string
	opts := threadpanel.FilesOptions{Width: 760, Prefs: &threadpanel.FilesPrefs{TreeClosed: true, AutoSave: true}, OnSave: func(_, s string) { saves = append(saves, s) }, OnChange: func(_, s string) { edits = append(edits, s) }}
	tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceLight, 760, 600, "en")
	clickEditorBody(t, tt, doc.Path)
	tt.Compose("marked", 6)
	tt.Compose("", 0)
	tt.Advance(time.Second)
	if len(edits) != 0 || len(saves) != 0 || state.Code.Buffer.CanUndo() {
		t.Fatalf("cancel reported edits=%q saves=%q", edits, saves)
	}
	tt.Compose("pending", 7)
	state.Refresh()
	tt.Frame()
	tt.Advance(time.Second)
	if len(edits) != 0 || len(saves) != 0 || !state.Code.Focused() {
		t.Fatalf("refresh committed composition, edits=%q saves=%q", edits, saves)
	}
	tt.Type("done")
	tt.Advance(time.Second)
	if len(edits) != 1 || edits[0] != "done" || len(saves) != 1 || saves[0] != "done" {
		t.Fatalf("composition lost after refresh, edits=%q saves=%q", edits, saves)
	}
	tt.Type("!")
	tt.Compose("pending", 7)
	tt.Compose("", 0)
	tt.Advance(time.Second)
	if len(edits) != 2 || edits[1] != "done!" || len(saves) != 2 || saves[1] != "done!" {
		t.Fatalf("cancel lost pending save, edits=%q saves=%q", edits, saves)
	}
}

func TestFilesRestoreEmptyDraftAndConfirmSave(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		t.Run(path, func(t *testing.T) {
			var state threadpanel.FilesState
			source := &state.Code
			if path == "doc.md" {
				state.Markdown.SetMode(markdowneditor.ModeSource)
				source = state.Markdown.SourceState()
			}
			empty := ""
			data := threadpanel.FilesData{RootPath: "project", Document: &threadpanel.FileDocument{
				Path: path, Revision: "1", Content: "saved", Draft: &empty,
			}}
			var changes, saves int
			opts := threadpanel.FilesOptions{Width: 760, Prefs: &threadpanel.FilesPrefs{TreeClosed: true},
				OnChange: func(string, string) { changes++ },
				OnSave: func(p, content string) {
					if p != path || content != "" {
						t.Fatalf("saved %q to %q", content, p)
					}
					saves++
					data.Document = &threadpanel.FileDocument{Path: path, Revision: "2", Content: content}
					state.Refresh()
				},
			}
			tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceLight, 760, 600, "en")
			clickEditorBody(t, tt, path)
			buf := source.Buffer
			if buf == nil || buf.String() != "" || !source.Focused() || changes != 0 || saves != 0 {
				t.Fatal("restoration should show an empty editor without a host callback")
			}
			stale := "late draft"
			data.Document = &threadpanel.FileDocument{Path: path, Revision: "1", Content: "saved", Draft: &stale}
			state.Refresh()
			tt.Frame()
			if source.Buffer != buf || buf.String() != "" || changes != 0 {
				t.Fatal("refresh reapplied a draft at the same revision")
			}
			tt.Key(ui.Cmd, ui.KeyS)
			tt.Frame()
			if saves != 1 || source.Buffer != buf || buf.Modified() || state.Markdown.Dirty() || !source.Focused() {
				t.Fatalf("empty save was not acknowledged in place, saves=%d", saves)
			}
		})
	}
}
