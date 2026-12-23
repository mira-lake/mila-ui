package threadpanel_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

type fileInputWindow struct {
	*ui.Tester
	panel          threadpanel.FilesState
	view           threadpanel.FileViewState
	source         *editor.State
	changes, saves []string
}

func openFileInput(t *testing.T, standalone bool, path, content string, auto bool) *fileInputWindow {
	t.Helper()
	w := new(fileInputWindow)
	prefs := &threadpanel.FilesPrefs{TreeClosed: true, AutoSave: auto}
	doc := &threadpanel.FileDocument{Path: path, Content: content, Revision: "1"}
	md := &w.panel.Markdown
	w.source = &w.panel.Code
	if standalone {
		md = &w.view.Markdown
		w.source = &w.view.Code
	}
	if path == "doc.md" {
		md.SetMode(markdowneditor.ModeSource)
		w.source = md.SourceState()
	}
	w.panel.PreviewTab, w.panel.PreviewPath = true, path
	edit := func(p, text string) {
		if p != path {
			t.Fatalf("change to %q", p)
		}
		w.changes = append(w.changes, text)
	}
	save := func(p, text string) {
		if p != path {
			t.Fatalf("save to %q", p)
		}
		w.saves = append(w.saves, text)
	}
	w.Tester = panelTester(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			ui.Button("Outside").Style(s.Height(36), s.NoShrink(true))
			ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				if standalone {
					threadpanel.FileView(&w.view, ui.NewSignal(doc), threadpanel.FileViewOptions{Prefs: prefs, OnChange: edit, OnSave: save})
				} else {
					threadpanel.FilesPanel(&w.panel, ui.NewSignal(&threadpanel.FilesData{Document: doc}), threadpanel.FilesOptions{Width: 820, Prefs: prefs, OnChange: edit, OnSave: save})
				}
			})
		})
	}, 820, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	w.Frame()
	w.Frame()
	clickEditorBody(t, w.Tester, path)
	if !w.source.Focused() || w.TextInputState().Client == nil {
		t.Fatal("missing focused native editor")
	}
	return w
}

func clickEditorBody(t *testing.T, tt *ui.Tester, path string) {
	t.Helper()
	if field, ok := tt.AccessByRole(ui.RoleTextField, path); ok && field.Bounds.W > 0 && field.Bounds.H > 0 {
		tt.ClickAt(field.Bounds.Center())
		return
	}
	if tree := tt.Access(); tree != nil {
		for _, n := range tree.Nodes {
			if n.Label == path && n.Bounds.H > 40 && n.Bounds.W > 0 {
				tt.ClickAt(ui.Point{X: float32(n.Bounds.X + n.Bounds.W/2), Y: float32(n.Bounds.Y + n.Bounds.H/2)})
				return
			}
		}
	}
	t.Fatalf("missing editor surface for %q", path)
}

func (w *fileInputWindow) expect(t *testing.T, changes, saves []string) {
	t.Helper()
	if !slices.Equal(w.changes, changes) || !slices.Equal(w.saves, saves) {
		t.Fatalf("changes %q, saves %q, want %q and %q", w.changes, w.saves, changes, saves)
	}
}

func TestFilesMarkdownSourceUnmountCancelsMark(t *testing.T) {
	const path = "doc.md"
	var state threadpanel.FilesState
	state.Markdown.SetMode(markdowneditor.ModeSource)
	data := ui.NewSignal(&threadpanel.FilesData{Document: &threadpanel.FileDocument{Path: path, Revision: "1", Content: "abc"}})
	visible := ui.NewSignal(true)
	tt := panelTester(t, func() {
		ui.Show(visible.Get, func() {
			threadpanel.FilesPanel(&state, data, threadpanel.FilesOptions{Width: 820, Prefs: &threadpanel.FilesPrefs{TreeClosed: true}})
		})
	}, 820, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	clickEditorBody(t, tt, path)
	tt.Compose("wen", 3)
	tt.Frame()
	if !state.HasUnsavedChanges(path) {
		t.Fatal("missing source mark")
	}
	visible.Set(false)
	tt.Frame()
	if state.HasUnsavedChanges(path) || state.Markdown.Markdown() != "abc" {
		t.Errorf("detached file still has a provisional edit: %q", state.Markdown.Markdown())
	}
	visible.Set(true)
	tt.Frame()
	clickEditorBody(t, tt, path)
	if state.HasUnsavedChanges(path) || state.Markdown.SourceState().Composing() {
		t.Fatal("reopening a clean file revived an old composition")
	}
}

func TestFilesMarkdownSourceComposition(t *testing.T) {
	for _, finish := range []string{"replace", "same", "cancel"} {
		t.Run(finish, func(t *testing.T) {
			w := openFileInput(t, false, "doc.md", "", true)
			w.Compose("pin", 3)
			w.Compose("ping", 4)
			w.Key(ui.Cmd, ui.KeyS)
			w.Advance(time.Second)
			w.expect(t, nil, nil)
			if w.panel.PreviewPath != "doc.md" {
				t.Fatal("preedit pinned the preview")
			}
			if finish == "cancel" {
				w.Compose("", 0)
				w.Advance(time.Second)
				w.expect(t, nil, nil)
				if w.source.Buffer.CanUndo() || w.panel.PreviewPath != "doc.md" {
					t.Fatal("cancel kept a marked edit")
				}
				return
			}
			final := "拼"
			if finish == "same" {
				final = "ping"
			}
			w.Type(final)
			w.Frame()
			w.expect(t, []string{final}, nil)
			if w.panel.PreviewPath != "" {
				t.Fatal("edit left preview unpinned")
			}
			w.Advance(time.Second)
			w.expect(t, []string{final}, []string{final})
		})
	}
}

func TestFileViewMarkdownSourceUnmark(t *testing.T) {
	for _, finish := range []string{"client", "blur", "same"} {
		t.Run(finish, func(t *testing.T) {
			w := openFileInput(t, true, "doc.md", "", true)
			w.Compose("文", 1)
			w.Advance(time.Second)
			w.expect(t, nil, nil)
			switch finish {
			case "client":
				w.TextInputState().Client.UnmarkText()
			case "blur":
				if err := w.Click("Outside"); err != nil {
					t.Fatal(err)
				}
				if w.source.Focused() {
					t.Fatal("editor retained focus")
				}
			case "same":
				w.Type("文")
			}
			w.Frame()
			w.expect(t, []string{"文"}, nil)
			w.Advance(time.Second)
			w.expect(t, []string{"文"}, []string{"文"})
		})
	}
}

func TestFileSourceSameLengthComposition(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		for _, view := range []string{"panel", "tab"} {
			t.Run(view+"/"+path, func(t *testing.T) {
				for _, finish := range []string{"unmark", "blur", "text", "cancel", "restore"} {
					t.Run(finish, func(t *testing.T) {
						w := openFileInput(t, view == "tab", path, "ab", false)
						w.source.Select(0, 1)
						w.source.Refresh()
						w.Frame()
						client := w.TextInputState().Client
						client.SetMarkedText(nil, "x", ui.TextInputRange{Start: 1, End: 1})
						w.Frame()
						w.expect(t, nil, nil)
						if w.source.Buffer.String() != "xb" {
							t.Fatal("selection not replaced")
						}
						want := "xb"
						switch finish {
						case "unmark":
							client.UnmarkText()
						case "blur":
							if err := w.Click("Outside"); err != nil {
								t.Fatal(err)
							}
						case "text":
							client.ReplaceText(nil, "y")
							want = "yb"
						case "restore":
							client.ReplaceText(nil, "a")
							w.Frame()
							if w.source.Buffer.String() != "ab" || view == "panel" && w.panel.PreviewPath != path {
								t.Fatal("restoring the selection pinned the preview or left a mark")
							}
							w.expect(t, nil, nil)
							return
						case "cancel":
							client.SetMarkedText(nil, "", ui.TextInputRange{})
							want = "b"
						}
						w.Frame()
						if got := w.source.Buffer.String(); got != want {
							t.Fatalf("final text=%q, want %q", got, want)
						}
						w.expect(t, []string{want}, nil)
						if view == "panel" && w.panel.PreviewPath != "" {
							t.Fatal("same-length edit did not pin the preview")
						}
					})
				}
			})
		}
	}
}

func TestFilesWideTreeShortcutKeepsEditor(t *testing.T) {
	for _, position := range []threadpanel.FilesTreePosition{threadpanel.FilesTreeRight, threadpanel.FilesTreeLeft} {
		for _, startClosed := range []bool{true, false} {
			action := "open"
			if !startClosed {
				action = "close"
			}
			t.Run(action+"/"+string(position), func(t *testing.T) {
				var state threadpanel.FilesState
				data := threadpanel.FilesData{Tree: sampleFilesTree(), Document: &threadpanel.FileDocument{Path: "doc.go", Revision: "1"}}
				prefs := &threadpanel.FilesPrefs{TreeClosed: startClosed, TreePosition: position}
				opts := threadpanel.FilesOptions{Width: 900, Prefs: prefs}
				tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceLight, 900, 540, "en")
				clickEditorBody(t, tt, "doc.go")
				tt.Type("a")
				if !state.Code.Focused() {
					t.Fatal("missing initial editor focus")
				}
				tt.Key(ui.Cmd|ui.Shift, ui.KeyY)
				tt.Frame()
				tt.Type("b")
				field, ok := tt.AccessByRole(ui.RoleTextField, "doc.go")
				if !ok || !field.Focused || prefs.TreeClosed == startClosed || !state.Code.Focused() || state.Code.Buffer.String() != "ab" {
					t.Fatalf("tree closed=%t, focused=%t, text=%q", prefs.TreeClosed, state.Code.Focused(), state.Code.Buffer.String())
				}
			})
		}
	}
}

func TestFilesTreeCloseRestoresToggleFromTree(t *testing.T) {
	for _, name := range []string{"Search files", "File tree divider"} {
		t.Run(name, func(t *testing.T) {
			var state threadpanel.FilesState
			data := threadpanel.FilesData{Tree: sampleFilesTree(), Document: &threadpanel.FileDocument{Path: "doc.go", Revision: "1"}}
			prefs := &threadpanel.FilesPrefs{}
			opts := threadpanel.FilesOptions{Width: 900, Prefs: prefs}
			tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceLight, 900, 540, "en")
			if err := tt.Focus(name); err != nil {
				t.Fatal(err)
			}
			if !tt.Focused(name) {
				t.Fatal("no focus inside the tree pane")
			}
			tt.Key(ui.Cmd|ui.Shift, ui.KeyY)
			tt.Frame()
			btn, ok := tt.AccessByRole(ui.RoleButton, "Show or hide file tree")
			if !ok || !prefs.TreeClosed || !btn.Focused {
				t.Fatal("tree disappeared without returning focus to its toggle")
			}
		})
	}
}

func TestFileSourceCanceledComposition(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		for _, view := range []string{"panel", "tab"} {
			t.Run(view+"/"+path, func(t *testing.T) {
				w := openFileInput(t, view == "tab", path, "", true)
				w.Type("kept")
				w.Compose("x", 1)
				w.Advance(time.Second)
				w.expect(t, []string{"kept"}, nil)
				w.Compose("", 0)
				w.Advance(time.Second)
				w.expect(t, []string{"kept"}, []string{"kept"})
				if w.source.Buffer.String() != "kept" || !w.source.Buffer.CanUndo() {
					t.Fatal("cancellation changed prior text or history")
				}
			})
		}
	}
}

func TestFilesMarkdownSourceSaveWhileMarked(t *testing.T) {
	w := openFileInput(t, false, "doc.md", "", false)
	w.SetLocale("en")
	clickEditorBody(t, w.Tester, "doc.md")
	w.Compose("draft", 5)
	if err := w.Click("Save"); err != nil {
		t.Fatal(err)
	}
	w.Frame()
	w.expect(t, nil, nil)
	w.Type("final")
	w.Key(ui.Cmd, ui.KeyS)
	w.expect(t, []string{"final"}, []string{"final"})
}

func TestFilesMarkdownSourceRetiresPendingCallback(t *testing.T) {
	var state threadpanel.FilesState
	state.Markdown.SetMode(markdowneditor.ModeSource)
	data := threadpanel.FilesData{Document: &threadpanel.FileDocument{Path: "doc.md", Revision: "1"}}
	prefs := &threadpanel.FilesPrefs{TreeClosed: true, AutoSave: true}
	var edits, saves []string
	opts := threadpanel.FilesOptions{Width: 800, Prefs: prefs,
		OnChange: func(_, text string) { edits = append(edits, text) },
		OnSave:   func(_, text string) { saves = append(saves, text) },
	}
	tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceLight, 800, 560, "en")
	clickEditorBody(t, tt, "doc.md")
	tt.Compose("x", 1)
	client := tt.TextInputState().Client
	if client == nil {
		t.Fatal("no source client")
	}
	client.UnmarkText()
	data.Document = &threadpanel.FileDocument{Path: "next.md", Revision: "1", Content: "replacement"}
	state.Refresh()
	tt.Frame()
	tt.Advance(time.Second)
	if state.Markdown.Markdown() != "replacement" || len(edits) != 0 || len(saves) != 0 {
		t.Fatalf("retired edit reached another file: changes %q, saves %q", edits, saves)
	}
	clickEditorBody(t, tt, "next.md")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("new")
	tt.Advance(time.Second)
	if !slices.Equal(edits, []string{"new"}) || !slices.Equal(saves, []string{"new"}) {
		t.Fatalf("replacement edits=%q saves=%q", edits, saves)
	}
}

func TestFileViewRetainsCommittedCompositionBeforeNextFrame(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		t.Run(path, func(t *testing.T) {
			var state threadpanel.FileViewState
			show := ui.NewSignal(true)
			doc := threadpanel.FileDocument{Path: path, Revision: "1"}
			if path == "doc.md" {
				state.Markdown.SetMode(markdowneditor.ModeSource)
			}
			docSig := ui.NewSignal(&doc)
			tt := panelTester(t, func() {
				ui.Show(show.Get, func() {
					threadpanel.FileView(&state, docSig, threadpanel.FileViewOptions{
						RetainOnUnmount: true,
						OnSave:          func(string, string) { t.Fatal("saved while unmounting") },
					})
				})
			}, 720, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()
			clickEditorBody(t, tt, path)
			tt.Compose("文", 1)
			client := tt.TextInputState().Client
			if client == nil {
				t.Fatal("source has no client")
			}
			client.UnmarkText()
			show.Set(false)
			tt.Frame()
			if tt.Timers() != 0 {
				t.Fatal("pending commit kept work after unmount")
			}
			show.Set(true)
			tt.Frame()
			if got := fileViewText(&state, path); got != "文" {
				t.Fatalf("unmount discarded a committed composition: %q", got)
			}
		})
	}
}

func TestFileSourceHistoryDuringComposition(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		for _, view := range []string{"panel", "tab"} {
			for _, via := range []string{"key", "command"} {
				t.Run(view+"/"+path+"/"+via, func(t *testing.T) {
					w := openFileInput(t, view == "tab", path, "", true)
					w.Type("kept")
					w.Compose("x", 1)
					w.Compose("x", 1)
					w.Key(ui.Cmd, ui.KeyS)
					w.Key(ui.Cmd|ui.Shift, ui.KeyZ)
					w.Advance(time.Second)
					w.expect(t, []string{"kept"}, nil)
					if via == "key" {
						w.Key(ui.Cmd, ui.KeyZ)
					} else if !w.Command("undo") {
						t.Fatal("editor refused undo")
					}
					if got := w.source.Buffer.String(); got != "kept" {
						t.Fatalf("undo removed a prior edit: %q", got)
					}
					if client := w.TextInputState().Client; client == nil || !w.source.Focused() {
						t.Error("undo lost the source input")
					} else if _, marked := client.MarkedRange(); marked {
						t.Error("undo left a stale native composition")
					}
					w.Advance(time.Second)
					w.expect(t, []string{"kept"}, []string{"kept"})
					if via == "key" {
						w.Key(ui.Cmd|ui.Shift, ui.KeyZ)
					} else if !w.Command("redo") {
						t.Fatal("editor refused redo")
					}
					w.Type("!")
					w.Advance(time.Second)
					w.expect(t, []string{"kept", "keptx", "keptx!"}, []string{"kept", "keptx!"})
				})
			}
		}
	}
}

func TestFilesPanelKindSwitchDuringIMECompositionKeepsNewEditorAlive(t *testing.T) {
	var state threadpanel.FilesState
	t.Cleanup(state.Reset)
	const path = "page.html"
	data := threadpanel.FilesData{
		Document: &threadpanel.FileDocument{
			Path:     path,
			Revision: "r1",
			Kind:     threadpanel.FileKindCode,
			Content:  "hello",
		},
	}
	prefs := &threadpanel.FilesPrefs{TreeClosed: true, DisablePreview: true}
	var edits []string
	opts := threadpanel.FilesOptions{
		Width:    760,
		Prefs:    prefs,
		OnChange: func(_, text string) { edits = append(edits, text) },
	}
	show := ui.NewSignal(true)
	dataSig := ui.NewSignal(&data)
	tt := panelTester(t, func() {
		ui.Show(show.Get, func() {
			threadpanel.FilesPanel(&state, dataSig, opts)
		})
	}, 760, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	clickEditorBody(t, tt, path)
	oldBuf := state.Code.Buffer
	tt.Compose("文", 1)
	tt.Frame()
	if !state.HasUnsavedChanges(path) || !state.Code.Composing() {
		t.Fatal("expected active IME composition on initial Code editor")
	}

	// Same path and same revision switches kind from Code to HTML source mode while composing.
	data.Document = &threadpanel.FileDocument{
		Path:     path,
		Revision: "r1",
		Kind:     threadpanel.FileKindHTML,
		Content:  "<p>hello</p>",
	}
	state.Refresh()
	tt.Frame()
	tt.Frame()

	if state.Code.Focused() || state.Code.Composing() || state.HasUnsavedChanges(path) {
		t.Fatalf("kind switch leaked focus or composition state: focused=%v composing=%v unsaved=%v",
			state.Code.Focused(), state.Code.Composing(), state.HasUnsavedChanges(path))
	}
	newBuf := state.Code.Buffer
	if newBuf == nil || newBuf == oldBuf || newBuf.String() != "<p>hello</p>" {
		t.Fatalf("unexpected buffer after kind switch: same=%v content=%q", newBuf == oldBuf, newBuf.String())
	}

	// Mutating the retired buffer must not request a frame or emit stale edits (old unwatch released).
	oldBuf.Set("retired-mutation")
	if tt.FrameRequested() {
		t.Fatal("retired Code buffer still had an active editor watcher")
	}
	tt.Frame()
	if len(edits) != 0 {
		t.Fatalf("retired buffer emitted stale edits: %v", edits)
	}

	// Mutating the new buffer must wake the mounted HTML source editor (new unwatch stayed attached).
	newBuf.Set("<p>live</p>")
	if !tt.FrameRequested() {
		t.Fatal("new HTML source editor was detached from buffer watcher by old cleanup")
	}
	tt.Frame()
	if field, ok := tt.AccessByRole(ui.RoleTextField, path); !ok || field.Value != "<p>live</p>" {
		t.Fatalf("new HTML source editor did not reflect buffer update: ok=%v value=%q", ok, field.Value)
	}
	if len(edits) == 0 || edits[len(edits)-1] != "<p>live</p>" {
		t.Fatalf("new HTML source editor did not observe buffer edit: edits=%v", edits)
	}

	// The newly mounted HTML source editor must accept focus, keyboard typing, and OnChange.
	clickEditorBody(t, tt, path)
	if !state.Code.Focused() {
		t.Fatal("new HTML source editor refused focus after kind switch")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("<div>ok</div>")
	tt.Frame()
	if newBuf.String() != "<div>ok</div>" {
		t.Fatalf("new HTML source editor dropped typed text: got %q, want <div>ok</div>", newBuf.String())
	}
	if len(edits) == 0 || edits[len(edits)-1] != "<div>ok</div>" {
		t.Fatalf("new HTML source editor did not report OnChange: edits=%v", edits)
	}

	// Unmounting the panel releases blink timers, composition, and buffer watchers cleanly.
	show.Set(false)
	tt.Frame()
	if state.Code.Composing() || tt.Timers() != 0 {
		t.Fatalf("unmount left editor state active: composing=%v timers=%d",
			state.Code.Composing(), tt.Timers())
	}
	prevCount := len(edits)
	newBuf.Set("after-unmount")
	if tt.FrameRequested() {
		t.Fatal("unmounted editor still had an active buffer watcher")
	}
	tt.Frame()
	if len(edits) != prevCount {
		t.Fatalf("unmounted editor still watched buffer: edits=%v", edits)
	}
}
