package threadpanel_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func fileViewText(state *threadpanel.FileViewState, path string) string {
	if strings.HasSuffix(path, ".md") {
		return state.Markdown.Markdown()
	}
	if state.Code.Buffer == nil {
		return ""
	}
	return state.Code.Buffer.String()
}

func TestFileViewRetainsSeparateTabDrafts(t *testing.T) {
	for _, path := range []string{"same.go", "same.md"} {
		t.Run(path, func(t *testing.T) {
			var first, second threadpanel.FileViewState
			t.Cleanup(first.Close)
			t.Cleanup(second.Close)
			selected := ui.NewSignal("first")
			source := ui.NewSignal(&threadpanel.FileDocument{Path: path, Revision: "1", Content: "original\n"})
			prefs := threadpanel.FilesPrefs{}
			content := func(state *threadpanel.FileViewState) func() {
				return func() {
					threadpanel.FileView(state, nil, threadpanel.FileViewOptions{RetainOnUnmount: true,
						Snapshot: func() (*threadpanel.FileDocument, threadpanel.FileViewOptions) {
							return source.Get(), threadpanel.FileViewOptions{
								Prefs:  &prefs,
								OnSave: func(string, string) { t.Fatal("switching tabs saved a draft") },
							}
						},
					})
				}
			}
			tt := panelTester(t, func() {
				tabs.Tabs(selected, []tabs.Item{
					{ID: "first", Label: path, Content: content(&first)},
					{ID: "second", Label: path, Content: content(&second)},
				}, tabs.Options{FillContent: true, MountActiveOnly: true, Variant: tabs.Deck})
			}, 820, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()
			tt.Frame()
			point := ui.Point{X: 180, Y: 135}
			tt.ClickAt(point)
			tt.Type("draft")
			draft := fileViewText(&first, path)
			if !strings.Contains(draft, "draft") {
				t.Fatal("first tab did not receive input")
			}
			selected.Set("second")
			tt.Frame()
			if fileViewText(&second, path) != source.Peek().Content {
				t.Fatal("draft leaked to second tab")
			}
			source.Set(&threadpanel.FileDocument{Path: path, Revision: "2", Content: "new baseline\n"})
			tt.Frame()
			if fileViewText(&second, path) != source.Peek().Content {
				t.Fatal("clean tab missed the new revision")
			}
			selected.Set("first")
			tt.Frame()
			if got := fileViewText(&first, path); got != draft {
				t.Fatalf("lost local changes after switching back: got %q, want %q", got, draft)
			}
			tt.ClickAt(point)
			tt.Key(ui.Cmd, ui.KeyZ)
			if got := fileViewText(&first, path); got != "original\n" {
				t.Fatalf("undo did not restore the first tab's baseline: %q", got)
			}
		})
	}
}

func TestFileViewDefaultUnmountDiscardsDraft(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		t.Run(path, func(t *testing.T) {
			var state threadpanel.FileViewState
			show := ui.NewSignal(true)
			doc := &threadpanel.FileDocument{Path: path, Revision: "1", Content: "original"}
			tt := panelTester(t, func() {
				ui.Show(show.Get, func() {
					threadpanel.FileView(&state, nil, threadpanel.FileViewOptions{
						Snapshot: func() (*threadpanel.FileDocument, threadpanel.FileViewOptions) {
							return doc, threadpanel.FileViewOptions{RetainOnUnmount: true, ReduceMotion: true}
						},
					})
				})
			}, 720, 420)
			tt.Frame()
			tt.ClickAt(ui.Point{X: 163, Y: 100})
			tt.Type("transient")
			if !strings.Contains(fileViewText(&state, path), "transient") {
				t.Fatal("editor did not receive input")
			}
			show.Set(false)
			tt.Frame()
			if tt.Timers() != 0 || state.Code.Buffer != nil {
				t.Fatal("default unmount retained editor resources")
			}
			show.Set(true)
			tt.Frame()
			if got := fileViewText(&state, path); got != doc.Content {
				t.Fatalf("snapshot opted in to retention: %q", got)
			}
		})
	}
}

func TestFileViewRetainedUnmountReleasesHost(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		t.Run(path, func(t *testing.T) {
			var state threadpanel.FileViewState
			show := ui.NewSignal(true)
			source := ui.NewSignal(&threadpanel.FileDocument{Path: path, Revision: "1", Content: "original"})
			root := ui.NewSignal("first")
			prefs := threadpanel.FilesPrefs{AutoSave: true}
			var changes, saves []string
			owner := "first"
			reads := 0
			tt := panelTester(t, func() {
				ui.Show(show.Get, func() {
					id := owner
					threadpanel.FileView(&state, nil, threadpanel.FileViewOptions{
						RetainOnUnmount: true,
						Snapshot: func() (*threadpanel.FileDocument, threadpanel.FileViewOptions) {
							reads++
							return source.Get(), threadpanel.FileViewOptions{
								Prefs: &prefs, RootPath: root.Get(), ReduceMotion: true,
								OnChange: func(p, text string) { changes = append(changes, id+" "+p+" "+text) },
								OnSave:   func(p, text string) { saves = append(saves, id+" "+p+" "+text) },
							}
						},
					})
				})
			}, 720, 420)
			tt.Frame()
			point := ui.Point{X: 163, Y: 100}
			tt.ClickAt(point)
			tt.Type("draft")
			tt.Frame()
			draft := fileViewText(&state, path)
			if len(changes) != 1 || !strings.Contains(draft, "draft") || tt.Timers() == 0 {
				t.Fatalf("expected a pending draft: %v timers %d", changes, tt.Timers())
			}
			buf, doc := state.Code.Buffer, state.Markdown.Document()
			show.Set(false)
			tt.Frame()
			if tt.Timers() != 0 || state.Code.Focused() || state.ImageViewer.IsOpen() {
				t.Fatalf("resources left on unmount, timers %d", tt.Timers())
			}
			before := reads
			source.Notify()
			tt.Type("stale")
			tt.Advance(2 * time.Second)
			if reads != before || len(changes) != 1 || len(saves) != 0 || tt.FrameRequested() {
				t.Fatalf("retired delivery reads=%d changes=%v saves=%v requested=%t", reads-before, changes, saves, tt.FrameRequested())
			}
			owner = "second"
			show.Set(true)
			tt.Frame()
			tt.Advance(2 * time.Second)
			if fileViewText(&state, path) != draft || state.Code.Buffer != buf || state.Markdown.Document() != doc || len(changes) != 1 || len(saves) != 0 {
				t.Fatalf("resume replaced or replayed draft %q changes=%v saves=%v", fileViewText(&state, path), changes, saves)
			}
			tt.ClickAt(point)
			tt.Type("next")
			tt.Advance(2 * time.Second)
			if len(saves) != 1 || !strings.HasPrefix(saves[0], "second "+path+" ") || !strings.Contains(saves[0], "next") || len(changes) != 2 {
				t.Fatalf("delivery after reactivation: changes=%v saves=%v", changes, saves)
			}
			tt.Type("unsaved")
			tt.Frame()
			show.Set(false)
			tt.Frame()
			root.Set("second")
			source.Set(&threadpanel.FileDocument{Path: path, Revision: "1", Content: "new root"})
			show.Set(true)
			tt.Frame()
			if fileViewText(&state, path) != "new root" {
				t.Fatal("draft crossed roots")
			}
			if buf != nil {
				buf.Set("old source")
			} else {
				doc.InsertText("old source")
			}
			tt.Advance(2 * time.Second)
			if len(saves) != 1 || fileViewText(&state, path) != "new root" {
				t.Fatal("retired source reached the new document")
			}
			tt.ClickAt(point)
			tt.Type("discard")
			show.Set(false)
			tt.Frame()
			state.Close()
			state.Close()
			if state.Code.Buffer != nil || state.Markdown.Dirty() || state.Markdown.Markdown() != "" {
				t.Fatal("explicit close kept the draft")
			}
			show.Set(true)
			tt.Frame()
			tt.Advance(time.Second)
			if fileViewText(&state, path) != "new root" || len(saves) != 1 {
				t.Fatal("explicitly closed draft revived")
			}
		})
	}
}

func TestFileViewRetainedPreedit(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "source.md"} {
		t.Run(path, func(t *testing.T) {
			var state threadpanel.FileViewState
			if path == "source.md" {
				state.Markdown.SetMode(markdowneditor.ModeSource)
			}
			show := ui.NewSignal(true)
			var changes, saves []string
			doc := &threadpanel.FileDocument{Path: path, Revision: "1", Content: "start"}
			tt := panelTester(t, func() {
				ui.Show(show.Get, func() {
					threadpanel.FileView(&state, doc, threadpanel.FileViewOptions{
						RetainOnUnmount: true, ReduceMotion: true,
						OnChange: func(_, text string) { changes = append(changes, text) },
						OnSave:   func(_, text string) { saves = append(saves, text) },
					})
				})
			}, 720, 420)
			tt.Frame()
			point := ui.Point{X: 163, Y: 100}
			tt.ClickAt(point)
			tt.Type("committed")
			tt.Frame()
			draft := fileViewText(&state, path)
			if path != "doc.md" {
				tt.Compose("x", 1)
				tt.Compose("x", 1)
				tt.Key(ui.Cmd, ui.KeyZ)
				show.Set(false)
				tt.Frame()
				show.Set(true)
				tt.Frame()
				if got := fileViewText(&state, path); got != draft {
					t.Fatalf("unmount repeated undo: %q, want %q", got, draft)
				}
				tt.ClickAt(point)
			}
			tt.Compose("pend", 4)
			tt.Compose("pending", 7)
			show.Set(false)
			tt.Frame()
			if tt.Timers() != 0 || len(changes) != 1 || len(saves) > 0 {
				t.Fatalf("preedit leaked from retired editor, timers=%d changes=%v saves=%v", tt.Timers(), changes, saves)
			}
			show.Set(true)
			tt.Frame()
			tt.Type("detached")
			tt.Frame()
			if got := fileViewText(&state, path); got != draft {
				t.Fatalf("composition became part of the draft: %q, want %q", got, draft)
			}
			tt.ClickAt(point)
			tt.Type("live")
			tt.Key(ui.Cmd, ui.KeyS)
			if len(saves) != 1 || !strings.Contains(saves[0], "live") || strings.Contains(saves[0], "pending") {
				t.Fatalf("wrong retained input: %v", saves)
			}
		})
	}
}

func TestFileViewRetainedSourceAndOverlays(t *testing.T) {
	var state threadpanel.FileViewState
	show := ui.NewSignal(true)
	source := ui.NewSignal(&threadpanel.FileDocument{Path: "source.go", Revision: "1", Content: "first"})
	prefs := threadpanel.FilesPrefs{AutoSave: true}
	tt := panelTester(t, func() {
		ui.Show(show.Get, func() {
			threadpanel.FileView(&state, nil, threadpanel.FileViewOptions{
				RetainOnUnmount: true,
				Snapshot: func() (*threadpanel.FileDocument, threadpanel.FileViewOptions) {
					return source.Get(), threadpanel.FileViewOptions{Prefs: &prefs, ReduceMotion: true, OnSave: func(p, _ string) { t.Fatalf("retired draft saved to %s", p) }}
				},
			})
		})
	}, 760, 540)
	tt.SetLocale("en")
	tt.Frame()
	first := state.Code.Buffer
	first.Set("draft")
	tt.Frame()
	if err := tt.Click("File view options"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Auto save") {
		t.Fatal("options did not open")
	}
	state.ImageViewer.Open(imageviewer.Item{Origin: imageviewer.Origin{Source: "files", Item: "image"}})
	show.Set(false)
	tt.Frame()
	if state.ImageViewer.IsOpen() || tt.Timers() != 0 || tt.HasText("Auto save") {
		t.Fatal("unmount retained transient overlays or timers")
	}
	show.Set(true)
	tt.Frame()
	if tt.HasText("Auto save") || state.Code.Buffer != first || !first.Modified() {
		t.Fatal("resume restored the menu or discarded the dirty buffer")
	}
	tt.ClickAt(ui.Point{X: 152, Y: 165})
	tt.Type("edit")
	source.Set(&threadpanel.FileDocument{Path: "other.go", Revision: "1", Content: "other"})
	tt.Frame()
	if state.Code.Buffer == first || state.Code.Buffer.String() != "other" || state.Code.Buffer.CanUndo() {
		t.Fatal("different file inherited the retained buffer")
	}
	state.Code.Buffer.Set("different draft")
	source.Set(&threadpanel.FileDocument{Path: "other.go", Kind: threadpanel.FileKindMarkdown, Revision: "1", Content: "changed kind"})
	tt.Frame()
	if state.Code.Buffer != nil || state.Markdown.Markdown() != "changed kind" || state.Markdown.Dirty() {
		t.Fatal("changing the editor kind kept the prior draft")
	}
	state.Markdown.Document().InsertText("active")
	tt.Frame()
	state.Close()
	show.Set(false)
	tt.Frame()
	tt.Advance(2 * time.Second)
	if tt.Timers() != 0 || state.Markdown.Dirty() || state.Markdown.Markdown() != "" {
		t.Fatal("closing the active document left work or a draft")
	}
}

func TestFileViewImageAcceptsFirstClickAfterMount(t *testing.T) {
	var state threadpanel.FileViewState
	show := ui.NewSignal(false)
	doc := threadpanel.FileDocument{Path: "diagram.svg", Image: icons.Image()}
	tt := panelTester(t, func() {
		ui.Show(show.Get, func() {
			threadpanel.FileView(&state, &doc, threadpanel.FileViewOptions{ReduceMotion: true})
		})
	}, 960, 680)
	tt.SetLocale("en")
	show.Set(true)
	tt.Frame()
	button, ok := tt.AccessByRole(ui.RoleButton, "Inspect image: diagram.svg")
	if !ok || button.Bounds.W <= 0 || button.Bounds.H <= 0 {
		t.Fatalf("thumbnail has no hit target on the first frame: %+v", button)
	}
	tt.ClickAt(button.Bounds.Center())
	if !state.ImageViewer.IsOpen() {
		t.Fatal("first click did not open the viewer")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Resize(400, 340)
	tt.Frame()
	small, ok := tt.AccessByRole(ui.RoleButton, "Inspect image: diagram.svg")
	if !ok || small.Bounds.W <= 0 || small.Bounds.H <= 0 || small.Bounds.W >= button.Bounds.W || small.Bounds.H >= button.Bounds.H {
		t.Fatalf("thumbnail did not fit the smaller pane: %+v", small)
	}
}

func TestFileViewRestoresDraftOnce(t *testing.T) {
	for _, path := range []string{"main.go", "notes.md"} {
		t.Run(path, func(t *testing.T) {
			var state threadpanel.FileViewState
			t.Cleanup(state.Close)
			draft := "unfinished"
			doc := ui.NewSignal(&threadpanel.FileDocument{Path: path, Revision: "1", Content: "saved", Draft: &draft})
			tt := panelTester(t, func() {
				threadpanel.FileView(&state, nil, threadpanel.FileViewOptions{Snapshot: func() (*threadpanel.FileDocument, threadpanel.FileViewOptions) {
					return doc.Get(), threadpanel.FileViewOptions{}
				}})
			}, 820, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()
			if fileViewText(&state, path) != draft {
				t.Fatal("draft not restored")
			}
			doc.Set(&threadpanel.FileDocument{Path: path, Revision: "2", Content: "later"})
			tt.Frame()
			if fileViewText(&state, path) != draft {
				t.Fatal("clean revision overwrote an unsaved draft")
			}
		})
	}
}
