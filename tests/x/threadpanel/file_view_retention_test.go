package threadpanel_test

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/x/threadpanel"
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
			t.Cleanup(first.Reset)
			t.Cleanup(second.Reset)
			selected := ui.NewSignal("first")
			source := ui.NewSignal(&threadpanel.FileDocument{Path: path, Revision: "1", Content: "original\n"})
			prefs := threadpanel.FilesPrefs{}
			content := func(state *threadpanel.FileViewState) func() {
				return func() {
					threadpanel.FileView(state, source, threadpanel.FileViewOptions{
						RetainOnUnmount: true,
						Prefs:           &prefs,
						OnSave:          func(string, string) { t.Fatal("switching tabs saved a draft") },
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

func TestFileViewRevisionDuringComposition(t *testing.T) {
	for _, mode := range []string{"rich", "source", "code"} {
		for _, finish := range []string{"commit", "cancel"} {
			t.Run(mode+"/"+finish, func(t *testing.T) {
				var state threadpanel.FileViewState
				path := "doc.md"
				marked := state.Markdown.Composing
				if mode == "source" {
					state.Markdown.SetMode(markdowneditor.ModeSource)
				} else if mode == "code" {
					path = "doc.go"
					marked = state.Code.Composing
				}
				doc := ui.NewSignal(&threadpanel.FileDocument{Path: path, Revision: "1", Content: "first"})
				tt := panelTester(t, func() {
					threadpanel.FileView(&state, doc, threadpanel.FileViewOptions{})
				}, 800, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.Frame()
				clickEditorBody(t, tt, path)
				tt.Compose("wen", 3)
				tt.Frame()
				if !marked() || mode == "rich" && state.Markdown.Dirty() {
					t.Fatal("expected composition on the original document")
				}
				doc.Set(&threadpanel.FileDocument{Path: path, Revision: "2", Content: "second"})
				tt.Frame()
				if !marked() || fileViewText(&state, path) == "second" {
					t.Fatal("external revision interrupted the composition")
				}
				doc.Set(&threadpanel.FileDocument{Path: path, Revision: "3", Content: "third"})
				tt.Frame()
				if finish == "commit" {
					tt.Type("文")
					tt.Frame()
					if !state.HasUnsavedChanges() || !strings.Contains(fileViewText(&state, path), "文") {
						t.Fatal("external revision replaced the committed input")
					}
				} else {
					tt.Compose("", 0)
					tt.Frame()
					if state.HasUnsavedChanges() || fileViewText(&state, path) != "third" {
						t.Fatal("canceling the composition did not apply the latest revision")
					}
				}
			})
		}
	}
}

func TestFileViewDraftBindingFollowsEditor(t *testing.T) {
	var state threadpanel.FileViewState
	t.Cleanup(state.Reset)
	show := ui.NewSignal(true)
	const path = "diagram.svg"
	doc := ui.NewSignal(&threadpanel.FileDocument{Path: path, Revision: "1", Content: "<svg/>", Image: icons.Image()})
	var dirty bool
	var saved string
	tt := panelTester(t, func() {
		ui.Watch(state.HasUnsavedChanges, func(next, _ bool) { dirty = next })
		ui.Show(show.Get, func() {
			threadpanel.FileView(&state, doc, threadpanel.FileViewOptions{
				RetainOnUnmount: true,
				OnSave:          func(_ string, text string) { saved = text },
			})
		})
	}, 800, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	check := func(want bool) {
		t.Helper()
		tt.Frame()
		if got := state.HasUnsavedChanges(); dirty != want || got != want {
			t.Fatalf("dirty binding=%v, direct=%v, want %v", dirty, got, want)
		}
	}
	check(false)
	if err := tt.Click("View source"); err != nil {
		t.Fatal(err)
	}
	check(false)
	clickEditorBody(t, tt, path)
	tt.Compose("ni", 2)
	check(true)
	tt.Compose("", 0)
	check(false)
	tt.Type("draft")
	check(true)
	show.Set(false)
	check(true)
	show.Set(true)
	check(true)
	// A save in another control can acknowledge the same buffer version.
	state.Code.Buffer.MarkSaved()
	state.Refresh()
	check(false)
	clickEditorBody(t, tt, path)
	tt.Type("more")
	check(true)
	tt.Key(ui.Cmd, ui.KeyS)
	if !strings.Contains(saved, "more") {
		t.Fatal("save missed the retained source")
	}
	check(false)
	tt.Key(ui.Cmd, ui.KeyZ)
	check(true)
	show.Set(false)
	check(true)
	state.Reset()
	check(false)
}

func TestFileViewDefaultUnmountDiscardsDraft(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		t.Run(path, func(t *testing.T) {
			var state threadpanel.FileViewState
			show := ui.NewSignal(true)
			doc := &threadpanel.FileDocument{Path: path, Revision: "1", Content: "original"}
			docSig := ui.NewSignal(doc)
			tt := panelTester(t, func() {
				ui.Show(show.Get, func() {
					threadpanel.FileView(&state, docSig, threadpanel.FileViewOptions{})
				})
			}, 720, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()
			clickEditorBody(t, tt, path)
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
			tt := panelTester(t, func() {
				ui.Show(show.Get, func() {
					id := owner
					threadpanel.FileView(&state, source, threadpanel.FileViewOptions{
						RetainOnUnmount: true,
						Prefs:           &prefs,
						RootPath:        root.Get,
						OnChange:        func(p, text string) { changes = append(changes, id+" "+p+" "+text) },
						OnSave:          func(p, text string) { saves = append(saves, id+" "+p+" "+text) },
					})
				})
			}, 720, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()
			clickEditorBody(t, tt, path)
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
			source.Notify()
			tt.Type("stale")
			tt.Advance(2 * time.Second)
			if len(changes) != 1 || len(saves) != 0 || tt.FrameRequested() {
				t.Fatalf("retired delivery changes=%v saves=%v requested=%t", changes, saves, tt.FrameRequested())
			}
			owner = "second"
			show.Set(true)
			tt.Frame()
			tt.Advance(2 * time.Second)
			if fileViewText(&state, path) != draft || state.Code.Buffer != buf || state.Markdown.Document() != doc || len(changes) != 1 || len(saves) != 0 {
				t.Fatalf("resume replaced or replayed draft %q changes=%v saves=%v", fileViewText(&state, path), changes, saves)
			}
			clickEditorBody(t, tt, path)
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
			clickEditorBody(t, tt, path)
			tt.Type("discard")
			show.Set(false)
			tt.Frame()
			state.Reset()
			state.Reset()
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

func TestFileViewWorkspaceMoves(t *testing.T) {
	for _, path := range []string{"same.go", "same.md"} {
		t.Run(path, func(t *testing.T) {
			var state threadpanel.FileViewState
			t.Cleanup(state.Reset)
			source := ui.NewSignal(&threadpanel.FileDocument{Path: path, Revision: "1", Content: "original"})
			root := ui.NewSignal("first")
			show := ui.NewSignal(true)
			scope := "workspace"
			prefs := threadpanel.FilesPrefs{AutoSave: true}
			tt := panelTester(t, func() {
				ui.Show(show.Get, func() {
					threadpanel.FileView(&state, source, threadpanel.FileViewOptions{
						RetainOnUnmount: true, RootPath: root.Get, ScopeKey: scope, Prefs: &prefs,
						OnSave: func(string, string) { t.Fatal("pending save followed a move") },
					})
				})
			}, 720, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()
			clickEditorBody(t, tt, path)
			tt.Type("draft")
			tt.Frame()
			draft := fileViewText(&state, path)
			if !strings.Contains(draft, "draft") || tt.Timers() == 0 {
				t.Fatal("expected a pending save before the move")
			}
			root.Set("second")
			tt.Frame()
			tt.Advance(2 * time.Second)
			if fileViewText(&state, path) != draft || !state.HasUnsavedChanges() {
				t.Fatal("the move discarded the draft")
			}
			show.Set(false)
			tt.Frame()
			scope = "other"
			show.Set(true)
			tt.Frame()
			if fileViewText(&state, path) != source.Peek().Content || state.HasUnsavedChanges() {
				t.Fatal("same path and revision leaked a draft across workspaces")
			}
		})
	}
}

func TestFileViewAutoSaveAfterInterruption(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "source.md"} {
		for _, action := range []string{"hidden", "hiddenMove", "hiddenRemount", "compose", "composeMove"} {
			t.Run(path+"/"+action, func(t *testing.T) {
				var state threadpanel.FileViewState
				t.Cleanup(state.Reset)
				marked := state.Markdown.Composing
				if path == "doc.go" {
					marked = state.Code.Composing
				} else if path == "source.md" {
					state.Markdown.SetMode(markdowneditor.ModeSource)
				}
				doc := ui.NewSignal(&threadpanel.FileDocument{Path: path, Revision: "1", Content: "saved"})
				root := ui.NewSignal("first")
				show := ui.NewSignal(true)
				prefs := threadpanel.FilesPrefs{AutoSave: true}
				var saves []string
				tt := panelTester(t, func() {
					ui.Show(show.Get, func() {
						threadpanel.FileView(&state, doc, threadpanel.FileViewOptions{
							RetainOnUnmount: true, RootPath: root.Get, ScopeKey: "workspace", Prefs: &prefs,
							OnSave: func(_, text string) { saves = append(saves, text) },
						})
					})
				}, 720, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.Frame()
				clickEditorBody(t, tt, path)
				tt.Type("draft")
				tt.Frame()
				before := fileViewText(&state, path)
				if !strings.Contains(before, "draft") || tt.Timers() == 0 {
					t.Fatal("expected a pending save")
				}
				composing := strings.HasPrefix(action, "compose")
				if composing {
					tt.Compose("wen", 3)
				} else {
					tt.SetWindowHidden(true)
				}
				tt.Frame()
				switch action {
				case "hiddenRemount":
					show.Set(false)
					tt.Frame()
					show.Set(true)
				case "hiddenMove", "composeMove":
					root.Set("second")
				}
				tt.Frame()
				tt.Advance(2 * time.Second)
				if len(saves) > 0 {
					t.Fatalf("saved while interrupted: %q", saves)
				}
				if composing {
					if !marked() {
						t.Fatal("the editor lost the active composition")
					}
					tt.Compose("", 0)
				} else {
					tt.SetWindowHidden(false)
				}
				tt.Frame()
				tt.Advance(2 * time.Second)
				if action == "hidden" || action == "compose" {
					if len(saves) != 1 || saves[0] != before {
						t.Fatalf("expected a single resumed save: %q", saves)
					}
					return
				}
				if len(saves) != 0 || !state.HasUnsavedChanges() || fileViewText(&state, path) != before {
					t.Fatalf("owner change replayed or lost a draft: saves=%q draft=%q", saves, fileViewText(&state, path))
				}
				clickEditorBody(t, tt, path)
				tt.Type("next")
				tt.Frame()
				tt.Advance(2 * time.Second)
				if len(saves) != 1 || !strings.Contains(saves[0], "next") {
					t.Fatalf("a new edit did not start a new save: %q", saves)
				}
			})
		}
	}
}

func TestFileViewSaveMovingRoot(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		t.Run(path, func(t *testing.T) {
			var state threadpanel.FileViewState
			t.Cleanup(state.Reset)
			doc := ui.NewSignal(&threadpanel.FileDocument{Path: path, Revision: "1", Content: "saved"})
			root := ui.NewSignal("first")
			var saved []string
			tt := panelTester(t, func() {
				threadpanel.FileView(&state, doc, threadpanel.FileViewOptions{
					RootPath: root.Get, ScopeKey: "workspace",
					OnSave: func(_, _ string) {
						saved = append(saved, root.Peek())
						root.Set("second")
					},
				})
			}, 720, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()
			clickEditorBody(t, tt, path)
			tt.Type("draft")
			tt.Frame()
			tt.Key(ui.Cmd, ui.KeyS)
			tt.Frame()
			if len(saved) != 1 || saved[0] != "first" || !state.HasUnsavedChanges() {
				t.Fatalf("the old directory acknowledged the new draft: %v", saved)
			}
			tt.Key(ui.Cmd, ui.KeyS)
			tt.Frame()
			if len(saved) != 2 || saved[1] != "second" || state.HasUnsavedChanges() {
				t.Fatalf("the editor lost focus or saved to the old directory: %v", saved)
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
			docSig := ui.NewSignal(doc)
			tt := panelTester(t, func() {
				ui.Show(show.Get, func() {
					threadpanel.FileView(&state, docSig, threadpanel.FileViewOptions{
						RetainOnUnmount: true,
						OnChange:        func(_, text string) { changes = append(changes, text) },
						OnSave:          func(_, text string) { saves = append(saves, text) },
					})
				})
			}, 720, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()
			clickEditorBody(t, tt, path)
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
				clickEditorBody(t, tt, path)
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
			clickEditorBody(t, tt, path)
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
			threadpanel.FileView(&state, source, threadpanel.FileViewOptions{
				RetainOnUnmount: true,
				Prefs:           &prefs,
				OnSave:          func(p, _ string) { t.Fatalf("retired draft saved to %s", p) },
			})
		})
	}, 760, 540, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
	clickEditorBody(t, tt, "source.go")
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
	state.Reset()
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
	docSig := ui.NewSignal(&doc)
	tt := panelTester(t, func() {
		ui.Show(show.Get, func() {
			threadpanel.FileView(&state, docSig, threadpanel.FileViewOptions{})
		})
	}, 960, 680, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
			t.Cleanup(state.Reset)
			draft := "unfinished"
			doc := ui.NewSignal(&threadpanel.FileDocument{Path: path, Revision: "1", Content: "saved", Draft: &draft})
			tt := panelTester(t, func() {
				threadpanel.FileView(&state, doc, threadpanel.FileViewOptions{})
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

func makeLongCodeDocument(lines int) string {
	var b strings.Builder
	for i := 1; i <= lines; i++ {
		if i%17 == 0 {
			fmt.Fprintf(&b, "const line%03d = %q // wide horizontal line padding %s\n", i, "value", strings.Repeat("abcdefghij", 14))
		} else {
			fmt.Fprintf(&b, "func step%03d() int { return %d }\n", i, i)
		}
	}
	return b.String()
}

func makeLongMarkdownDocument(paragraphs int) string {
	var b strings.Builder
	b.WriteString("# Long Document\n\n")
	for i := 1; i <= paragraphs; i++ {
		fmt.Fprintf(&b, "Paragraph %03d with enough words to keep clear vertical layout and distinct lines across the reading viewport.\n\n", i)
	}
	return b.String()
}

func makeLongSVGDocument(lines int) string {
	var b strings.Builder
	b.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"120\" height=\"80\">\n")
	for i := 1; i <= lines; i++ {
		fmt.Fprintf(&b, "  <rect id=\"item-%03d\" x=\"%d\" y=\"%d\" width=\"10\" height=\"10\"/>\n", i, i%80, i%40)
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func TestFileViewRetainsCodeAndSourcePositionAcrossTabs(t *testing.T) {
	for _, tc := range []struct {
		name     string
		path     string
		content  string
		markdown bool
		svg      bool
		softWrap bool
	}{
		{"code-wrap", "long.go", makeLongCodeDocument(180), false, false, true},
		{"code-nowrap", "wide.go", makeLongCodeDocument(180), false, false, false},
		{"markdown-source", "notes.md", makeLongMarkdownDocument(100), true, false, true},
		{"svg-source", "diagram.svg", makeLongSVGDocument(140), false, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var first, second threadpanel.FileViewState
			t.Cleanup(first.Reset)
			t.Cleanup(second.Reset)
			if tc.markdown {
				first.Markdown.SetMode(markdowneditor.ModeSource)
			}
			prefs := threadpanel.FilesPrefs{
				DisablePreview: tc.svg,
				Editor:         threadpanel.FilesEditorPrefs{DisableSoftWrap: !tc.softWrap},
			}
			selected := ui.NewSignal("first")
			firstDoc := ui.NewSignal(&threadpanel.FileDocument{
				Path:     tc.path,
				Revision: "1",
				Content:  tc.content,
				Image:    icons.Image(),
			})
			secondDoc := ui.NewSignal(&threadpanel.FileDocument{
				Path:     "other.go",
				Revision: "1",
				Content:  "package other\n",
			})
			var externalBtn ui.Element
			var saves int
			tt := panelTester(t, func() {
				ui.Column().Style(style.Size(style.Fill)).Children(func() {
					externalBtn = button.Button("External", button.Options{}).Key("ext-btn")
					tabs.Tabs(selected, []tabs.Item{
						{ID: "first", Label: tc.path, Content: func() {
							threadpanel.FileView(&first, firstDoc, threadpanel.FileViewOptions{
								RetainOnUnmount: true,
								Prefs:           &prefs,
								OnSave:          func(string, string) { saves++ },
							})
						}},
						{ID: "second", Label: "other.go", Content: func() {
							threadpanel.FileView(&second, secondDoc, threadpanel.FileViewOptions{
								RetainOnUnmount: true,
								Prefs:           &prefs,
							})
						}},
					}, tabs.Options{FillContent: true, MountActiveOnly: true, Variant: tabs.Deck})
				})
			}, 760, 460, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			ed := &first.Code
			if tc.markdown {
				ed = first.Markdown.SourceState()
			}
			if ed.Buffer == nil {
				t.Fatal("expected initialized source buffer")
			}

			// 1. Move cursor to end of file, edit there, verify scroll & cursor survive tab switch without stealing focus.
			endOff := ed.Buffer.Len()
			ed.Select(endOff, endOff)
			tt.Frame()
			tt.Frame()
			clickEditorBody(t, tt, tc.path)
			tt.Type("// tail")
			tt.Frame()
			tt.Frame()

			wantPos := ed.CursorPos()
			wantScrollY := ed.ScrollY()
			wantFirst, wantLast := ed.VisibleLines()
			draft := fileViewText(&first, tc.path)
			if wantPos.Line < 100 || wantScrollY <= 0 {
				t.Fatalf("expected cursor near end of long file, got pos=%+v scrollY=%v visible=[%d,%d]", wantPos, wantScrollY, wantFirst, wantLast)
			}

			selected.Set("second")
			tt.Frame()
			if tt.Timers() != 0 || ed.Focused() || ed.Composing() {
				t.Fatalf("unmount left host state active: timers=%d focused=%v composing=%v", tt.Timers(), ed.Focused(), ed.Composing())
			}
			externalBtn.Focus(ui.FocusOptions{})
			tt.Frame()
			if !externalBtn.Focused() {
				t.Fatal("external button did not receive focus")
			}

			selected.Set("first")
			tt.Frame()
			tt.Frame()

			if got := ed.CursorPos(); got != wantPos {
				t.Fatalf("cursor reset after tab return: got %+v, want %+v", got, wantPos)
			}
			if got := ed.ScrollY(); math.Abs(got-wantScrollY) > 2 {
				t.Fatalf("scrollY drifted after tab return: got %v, want %v", got, wantScrollY)
			}
			gotFirst, gotLast := ed.VisibleLines()
			if gotFirst > wantPos.Line || gotLast < wantPos.Line {
				t.Fatalf("cursor line %d not visible after tab return: [%d, %d]", wantPos.Line, gotFirst, gotLast)
			}
			if !externalBtn.Focused() {
				t.Fatal("remounting retained tab stole focus from external button")
			}
			if fileViewText(&first, tc.path) != draft || !first.HasUnsavedChanges() || saves != 0 {
				t.Fatalf("tab return altered draft or save state: dirty=%v saves=%d", first.HasUnsavedChanges(), saves)
			}

			// Undo must still restore the exact baseline after returning.
			clickEditorBody(t, tt, tc.path)
			tt.Key(ui.Cmd, ui.KeyZ)
			tt.Frame()
			if got := fileViewText(&first, tc.path); got != tc.content {
				t.Fatalf("undo after tab return failed: len=%d want %d", len(got), len(tc.content))
			}

			// 2. Preserve multi-cursor / reversed selection AND independent scrolled reading position
			// (including horizontal scroll when SoftWrap is off, and mid-wrapped-line scroll when SoftWrap is on)
			// across a double round-trip.
			bufText := ed.Buffer.String()
			bufLen := len(bufText)
			line17Start := strings.Index(bufText, "line017")
			if line17Start < 0 {
				line17Start = min(bufLen, 120)
			}
			line17End := line17Start
			if relEnd := strings.IndexByte(bufText[line17Start:], '\n'); relEnd > 0 {
				line17End = line17Start + relEnd
			}
			sels := []editor.Selection{
				{Anchor: min(bufLen, line17Start+10), Head: min(bufLen, line17Start+2)}, // reversed selection
				{Anchor: max(0, bufLen-30), Head: max(0, bufLen-12)},
			}
			// Make the reversed selection the primary (newest) one.
			ed.SetSelections(sels[1], sels[0])
			tt.Frame()
			targetScrollY := ed.LineTop(65) + 11
			if tc.softWrap && tc.name == "code-wrap" {
				// Line 17 (0-based 16) is a long line that wraps across multiple visual rows;
				// offset +24 lands past the first row height to exercise post-layout wrap refinement.
				targetScrollY = ed.LineTop(16) + 24
			}
			ed.SetScrollY(targetScrollY)
			var targetScrollX float32
			if !tc.softWrap && line17End-line17Start > 40 {
				ed.SetScrollY(ed.LineTop(15))
				tt.Frame()
				targetScrollY = ed.ScrollY()
				targetScrollX = 96
				ed.SetScrollX(targetScrollX)
			}
			tt.Frame()
			tt.Frame()
			wantSels := ed.Selections()
			wantPrimary := ed.Selection()
			wantScrollY = ed.ScrollY()
			wantScrollX := ed.ScrollX()

			for round := range 2 {
				selected.Set("second")
				tt.Frame()
				selected.Set("first")
				tt.Frame()
				tt.Frame()
				if got := ed.Selections(); !slices.Equal(got, wantSels) {
					t.Fatalf("round %d: selections = %+v, want %+v", round, got, wantSels)
				}
				if got := ed.Selection(); got != wantPrimary {
					t.Fatalf("round %d: primary selection = %+v, want %+v", round, got, wantPrimary)
				}
				if got := ed.ScrollY(); math.Abs(got-wantScrollY) > 2 {
					t.Fatalf("round %d: scrollY = %v, want %v", round, got, wantScrollY)
				}
				if !tc.softWrap {
					if got := ed.ScrollX(); math.Abs(float64(got-wantScrollX)) > 2 {
						t.Fatalf("round %d: scrollX = %v, want %v", round, got, wantScrollX)
					}
				}
			}
		})
	}
}

func TestFileViewRetainsMarkdownRichSelectionAndScroll(t *testing.T) {
	var first, second threadpanel.FileViewState
	t.Cleanup(first.Reset)
	t.Cleanup(second.Reset)
	content := makeLongMarkdownDocument(110)
	selected := ui.NewSignal("first")
	firstDoc := ui.NewSignal(&threadpanel.FileDocument{Path: "guide.md", Revision: "1", Content: content})
	secondDoc := ui.NewSignal(&threadpanel.FileDocument{Path: "other.go", Revision: "1", Content: "package other\n"})
	var externalBtn ui.Element
	tt := panelTester(t, func() {
		ui.Column().Style(style.Size(style.Fill)).Children(func() {
			externalBtn = button.Button("External", button.Options{}).Key("ext-btn")
			tabs.Tabs(selected, []tabs.Item{
				{ID: "first", Label: "guide.md", Content: func() {
					threadpanel.FileView(&first, firstDoc, threadpanel.FileViewOptions{RetainOnUnmount: true})
				}},
				{ID: "second", Label: "other.go", Content: func() {
					threadpanel.FileView(&second, secondDoc, threadpanel.FileViewOptions{RetainOnUnmount: true})
				}},
			}, tabs.Options{FillContent: true, MountActiveOnly: true, Variant: tabs.Deck})
		})
	}, 760, 440, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	doc := first.Markdown.Document()
	// Select a reversed range near the bottom and scroll independently to a reading position.
	n := doc.Text().Len()
	wantAnchor, wantCaret := n-12, n-34
	doc.SetSelection(wantAnchor, wantCaret)
	tt.Frame()
	doc.ScrollToParagraph(55, style.Start)
	tt.Frame()
	doc.ScrollBy(14)
	tt.Frame()
	tt.Frame()

	beforeVisible := doc.VisibleParagraphs()
	if len(beforeVisible) == 0 || beforeVisible[0].Index < 50 {
		t.Fatalf("expected rich viewport around paragraph 55, got %+v", beforeVisible)
	}
	wantPara := beforeVisible[0]

	selected.Set("second")
	tt.Frame()
	externalBtn.Focus(ui.FocusOptions{})
	tt.Frame()

	selected.Set("first")
	tt.Frame()
	tt.Frame()

	gotAnchor, gotCaret := first.Markdown.Document().Selection()
	if gotAnchor != wantAnchor || gotCaret != wantCaret {
		t.Fatalf("rich selection = (%d, %d), want (%d, %d)", gotAnchor, gotCaret, wantAnchor, wantCaret)
	}
	afterVisible := first.Markdown.Document().VisibleParagraphs()
	if len(afterVisible) == 0 || afterVisible[0].Index != wantPara.Index || math.Abs(float64(afterVisible[0].Top-wantPara.Top)) > 4 {
		t.Fatalf("rich viewport did not return to saved paragraph: got %+v, want first=%+v", afterVisible, wantPara)
	}
	if !externalBtn.Focused() {
		t.Fatal("remounting retained rich markdown tab stole focus")
	}
	// Double round-trip without interaction must stay at the exact same position with zero idle work.
	selected.Set("second")
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatalf("unmounted rich tab left %d timers", tt.Timers())
	}
	selected.Set("first")
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("settled retained rich markdown tab requested an idle frame")
	}
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("settled retained rich markdown tab kept work alive: frameRequested=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
	afterSecond := first.Markdown.Document().VisibleParagraphs()
	if len(afterSecond) == 0 || afterSecond[0].Index != wantPara.Index || math.Abs(float64(afterSecond[0].Top-wantPara.Top)) > 4 {
		t.Fatalf("rich viewport drifted on second return: got %+v, want first=%+v", afterSecond, wantPara)
	}
}

func TestFileViewRetainedPositionRevealPrecedenceAndIsolation(t *testing.T) {
	t.Run("explicit-reveal-wins", func(t *testing.T) {
		for _, mode := range []string{"code", "markdown-source", "markdown-rich"} {
			t.Run(mode, func(t *testing.T) {
				var state threadpanel.FileViewState
				t.Cleanup(state.Reset)
				path := "long.go"
				content := makeLongCodeDocument(160)
				if mode != "code" {
					path = "long.md"
					content = makeLongMarkdownDocument(100)
				}
				if mode == "markdown-source" {
					state.Markdown.SetMode(markdowneditor.ModeSource)
				}
				show := ui.NewSignal(true)
				docSig := ui.NewSignal(&threadpanel.FileDocument{Path: path, Revision: "1", Content: content})
				var externalBtn ui.Element
				tt := panelTester(t, func() {
					ui.Column().Style(style.Size(style.Fill)).Children(func() {
						externalBtn = button.Button("External", button.Options{}).Key("ext-btn")
						ui.Show(show.Get, func() {
							threadpanel.FileView(&state, docSig, threadpanel.FileViewOptions{RetainOnUnmount: true})
						})
					})
				}, 760, 440, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.Frame()
				tt.Frame()

				// Position at end before unmounting.
				if mode == "markdown-rich" {
					doc := state.Markdown.Document()
					end := doc.Text().Len()
					doc.SetSelection(end, end)
					doc.ScrollToParagraph(80, style.Start)
				} else {
					ed := &state.Code
					if mode == "markdown-source" {
						ed = state.Markdown.SourceState()
					}
					end := ed.Buffer.Len()
					ed.Select(end, end)
					ed.SetScrollY(ed.LineTop(120))
				}
				tt.Frame()
				tt.Frame()

				show.Set(false)
				tt.Frame()
				externalBtn.Focus(ui.FocusOptions{})
				tt.Frame()

				// Remount with an explicit Reveal target near the top (odd line is non-empty in both fixtures).
				loc := &threadpanel.FileLocation{Line: 11, Column: 3}
				docSig.Set(&threadpanel.FileDocument{Path: path, Revision: "1", Content: content, Reveal: loc})
				show.Set(true)
				tt.Frame()
				tt.Frame()

				ed := &state.Code
				if mode != "code" {
					if state.Markdown.Mode() != markdowneditor.ModeSource {
						t.Fatal("explicit reveal did not switch markdown to source")
					}
					ed = state.Markdown.SourceState()
				}
				want := editor.Pos{Line: 10, Col: 2}
				if got := ed.CursorPos(); got != want {
					t.Fatalf("retained position overrode explicit Reveal: got %+v, want %+v", got, want)
				}
				if !externalBtn.Focused() {
					t.Fatal("remount with Reveal stole focus")
				}

				// After Reveal has been handled, moving away and switching tabs keeps the new user position.
				end := ed.Buffer.Len()
				ed.Select(end, end)
				tt.Frame()
				wantEnd := ed.CursorPos()
				show.Set(false)
				tt.Frame()
				show.Set(true)
				tt.Frame()
				tt.Frame()
				if got := ed.CursorPos(); got != wantEnd {
					t.Fatalf("already-handled Reveal overrode user position: got %+v, want %+v", got, wantEnd)
				}
			})
		}
	})

	t.Run("reset-replace-path-scope-and-non-retain", func(t *testing.T) {
		longA := makeLongCodeDocument(150)
		longB := makeLongCodeDocument(150)
		for _, scenario := range []string{"reset", "revision", "path", "scope", "non-retain"} {
			t.Run(scenario, func(t *testing.T) {
				var state threadpanel.FileViewState
				t.Cleanup(state.Reset)
				show := ui.NewSignal(true)
				root := ui.NewSignal("/ws/one")
				docSig := ui.NewSignal(&threadpanel.FileDocument{Path: "a.go", Revision: "1", Content: longA})
				retain := scenario != "non-retain"
				tt := panelTester(t, func() {
					ui.Show(show.Get, func() {
						threadpanel.FileView(&state, docSig, threadpanel.FileViewOptions{
							RetainOnUnmount: retain,
							RootPath:        root.Get,
						})
					})
				}, 760, 440, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.Frame()
				tt.Frame()

				end := state.Code.Buffer.Len()
				state.Code.Select(end, end)
				tt.Frame()
				if state.Code.CursorPos().Line < 100 || state.Code.ScrollY() <= 0 {
					t.Fatalf("failed to position at end: pos=%+v scrollY=%v", state.Code.CursorPos(), state.Code.ScrollY())
				}

				show.Set(false)
				tt.Frame()

				switch scenario {
				case "reset":
					state.Reset()
				case "revision":
					docSig.Set(&threadpanel.FileDocument{Path: "a.go", Revision: "2", Content: longB})
				case "path":
					docSig.Set(&threadpanel.FileDocument{Path: "b.go", Revision: "1", Content: longB})
				case "scope":
					root.Set("/ws/two")
					docSig.Set(&threadpanel.FileDocument{Path: "a.go", Revision: "1", Content: longB})
				case "non-retain":
					// Same document, but RetainOnUnmount is false.
				}

				show.Set(true)
				tt.Frame()
				tt.Frame()

				if got := state.Code.CursorPos(); got != (editor.Pos{Line: 0, Col: 0}) {
					t.Fatalf("%s polluted new document cursor: got %+v, want {0 0}", scenario, got)
				}
				if got := state.Code.ScrollY(); got != 0 {
					t.Fatalf("%s polluted new document scrollY: got %v, want 0", scenario, got)
				}
			})
		}
	})

	t.Run("reset-replace-path-scope-and-non-retain-markdown", func(t *testing.T) {
		longA := makeLongMarkdownDocument(100)
		longB := makeLongMarkdownDocument(100)
		for _, mode := range []string{"rich", "source"} {
			for _, scenario := range []string{"reset", "revision", "path", "scope", "non-retain"} {
				t.Run(mode+"/"+scenario, func(t *testing.T) {
					var state threadpanel.FileViewState
					t.Cleanup(state.Reset)
					if mode == "source" {
						state.Markdown.SetMode(markdowneditor.ModeSource)
					}
					show := ui.NewSignal(true)
					root := ui.NewSignal("/ws/one")
					docSig := ui.NewSignal(&threadpanel.FileDocument{Path: "a.md", Revision: "1", Content: longA})
					retain := scenario != "non-retain"
					tt := panelTester(t, func() {
						ui.Show(show.Get, func() {
							threadpanel.FileView(&state, docSig, threadpanel.FileViewOptions{
								RetainOnUnmount: retain,
								RootPath:        root.Get,
							})
						})
					}, 760, 440, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
					tt.Frame()
					tt.Frame()

					if mode == "rich" {
						doc := state.Markdown.Document()
						end := doc.Text().Len()
						doc.SetSelection(end, end)
						doc.ScrollToParagraph(70, style.Start)
					} else {
						ed := state.Markdown.SourceState()
						end := ed.Buffer.Len()
						ed.Select(end, end)
					}
					tt.Frame()
					tt.Frame()

					show.Set(false)
					tt.Frame()

					switch scenario {
					case "reset":
						state.Reset()
						if mode == "source" {
							state.Markdown.SetMode(markdowneditor.ModeSource)
						}
					case "revision":
						docSig.Set(&threadpanel.FileDocument{Path: "a.md", Revision: "2", Content: longB})
					case "path":
						docSig.Set(&threadpanel.FileDocument{Path: "b.md", Revision: "1", Content: longB})
					case "scope":
						root.Set("/ws/two")
						docSig.Set(&threadpanel.FileDocument{Path: "a.md", Revision: "1", Content: longB})
					case "non-retain":
						if mode == "source" {
							state.Markdown.SetMode(markdowneditor.ModeSource)
						}
					}

					show.Set(true)
					tt.Frame()
					tt.Frame()

					if mode == "rich" {
						a, c := state.Markdown.Document().Selection()
						if a != 0 || c != 0 {
							t.Fatalf("%s/%s polluted rich selection: (%d, %d), want (0, 0)", mode, scenario, a, c)
						}
						if vis := state.Markdown.Document().VisibleParagraphs(); len(vis) == 0 || vis[0].Index != 0 {
							t.Fatalf("%s/%s polluted rich scroll: %+v", mode, scenario, vis)
						}
					} else {
						ed := state.Markdown.SourceState()
						if got := ed.CursorPos(); got != (editor.Pos{Line: 0, Col: 0}) {
							t.Fatalf("%s/%s polluted source cursor: %+v", mode, scenario, got)
						}
						if got := ed.ScrollY(); got != 0 {
							t.Fatalf("%s/%s polluted source scrollY: %v", mode, scenario, got)
						}
					}
				})
			}
		}
	})

	t.Run("ime-preedit-unmount-keeps-tail-position", func(t *testing.T) {
		var state threadpanel.FileViewState
		t.Cleanup(state.Reset)
		content := makeLongCodeDocument(140)
		show := ui.NewSignal(true)
		docSig := ui.NewSignal(&threadpanel.FileDocument{Path: "ime.go", Revision: "1", Content: content})
		tt := panelTester(t, func() {
			ui.Show(show.Get, func() {
				threadpanel.FileView(&state, docSig, threadpanel.FileViewOptions{RetainOnUnmount: true})
			})
		}, 760, 440, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		tt.Frame()

		end := state.Code.Buffer.Len()
		state.Code.Select(end, end)
		tt.Frame()
		clickEditorBody(t, tt, "ime.go")
		state.Code.Select(end, end)
		tt.Frame()
		wantPos := state.Code.CursorPos()
		wantScrollY := state.Code.ScrollY()

		tt.Compose("pend", 4)
		tt.Frame()
		show.Set(false)
		tt.Frame()
		if state.Code.Composing() || state.Code.Focused() || tt.Timers() != 0 {
			t.Fatalf("unmount left IME/focus/timer state: composing=%v focused=%v timers=%d", state.Code.Composing(), state.Code.Focused(), tt.Timers())
		}
		if got := state.Code.Buffer.String(); got != content {
			t.Fatalf("unmount kept uncommitted preedit in buffer")
		}

		show.Set(true)
		tt.Frame()
		tt.Frame()
		if got := state.Code.CursorPos(); got != wantPos {
			t.Fatalf("cursor after preedit unmount = %+v, want %+v", got, wantPos)
		}
		if got := state.Code.ScrollY(); math.Abs(got-wantScrollY) > 2 {
			t.Fatalf("scrollY after preedit unmount = %v, want %v", got, wantScrollY)
		}
	})

	t.Run("markdown-source-tail-compose-unmount-keeps-confirmed-edit-and-position", func(t *testing.T) {
		var state threadpanel.FileViewState
		t.Cleanup(state.Reset)
		state.Markdown.SetMode(markdowneditor.ModeSource)
		content := makeLongMarkdownDocument(100)
		show := ui.NewSignal(true)
		docSig := ui.NewSignal(&threadpanel.FileDocument{Path: "tail.md", Revision: "1", Content: content})
		tt := panelTester(t, func() {
			ui.Show(show.Get, func() {
				threadpanel.FileView(&state, docSig, threadpanel.FileViewOptions{RetainOnUnmount: true})
			})
		}, 760, 440, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		tt.Frame()

		src := state.Markdown.SourceState()
		end := src.Buffer.Len()
		src.Select(end, end)
		tt.Frame()
		clickEditorBody(t, tt, "tail.md")
		src.Select(end, end)
		tt.Frame()
		tt.Type(" confirmed")
		tt.Frame()
		wantText := src.Buffer.String()
		wantPos := src.CursorPos()
		wantScrollY := src.ScrollY()
		if wantPos.Line < 80 || wantScrollY <= 100 {
			t.Fatalf("setup did not land at tail: pos=%+v scrollY=%v", wantPos, wantScrollY)
		}

		// Start IME preedit at the tail, then unmount immediately without committing.
		tt.Compose("临", 1)
		tt.Frame()
		show.Set(false)
		tt.Frame()
		if state.Markdown.SourceState().Composing() || tt.Timers() != 0 {
			t.Fatalf("unmount left markdown IME or timer active: composing=%v timers=%d",
				state.Markdown.SourceState().Composing(), tt.Timers())
		}
		if got := state.Markdown.SourceState().Buffer.String(); got != wantText {
			t.Fatalf("unmount did not discard provisional IME text: got tail=%q, want tail=%q",
				got[max(0, len(got)-30):], wantText[max(0, len(wantText)-30):])
		}

		show.Set(true)
		tt.Frame()
		tt.Frame()
		src = state.Markdown.SourceState()
		if got := src.Buffer.String(); got != wantText {
			t.Fatalf("remount changed confirmed markdown text")
		}
		if got := src.CursorPos(); got != wantPos {
			t.Fatalf("markdown source cursor after IME unmount = %+v, want %+v", got, wantPos)
		}
		if got := src.ScrollY(); math.Abs(got-wantScrollY) > 4 {
			t.Fatalf("markdown source scrollY after IME unmount = %v, want %v", got, wantScrollY)
		}
	})

	t.Run("code-reversed-selection-compose-unmount-restores-selection", func(t *testing.T) {
		var state threadpanel.FileViewState
		t.Cleanup(state.Reset)
		content := makeLongCodeDocument(140)
		show := ui.NewSignal(true)
		docSig := ui.NewSignal(&threadpanel.FileDocument{Path: "rev.go", Revision: "1", Content: content})
		tt := panelTester(t, func() {
			ui.Show(show.Get, func() {
				threadpanel.FileView(&state, docSig, threadpanel.FileViewOptions{RetainOnUnmount: true})
			})
		}, 760, 440, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		tt.Frame()

		idx := strings.Index(content, "step125")
		if idx < 0 {
			t.Fatal("missing target anchor in fixture")
		}
		wantSel := editor.Selection{Anchor: idx + 18, Head: idx + 4} // reversed selection
		state.Code.SetSelections(wantSel)
		state.Code.ScrollTo(118)
		tt.Frame()
		clickEditorBody(t, tt, "rev.go")
		state.Code.SetSelections(wantSel)
		state.Code.ScrollTo(118)
		tt.Frame()
		wantScrollY := state.Code.ScrollY()

		tt.Compose("临", 1)
		tt.Frame()
		show.Set(false)
		tt.Frame()
		if got := state.Code.Buffer.String(); got != content {
			t.Fatal("unmount kept uncommitted preedit over reversed selection")
		}

		show.Set(true)
		tt.Frame()
		tt.Frame()
		if got := state.Code.Selection(); got != wantSel {
			t.Fatalf("reversed selection after IME unmount = %+v, want %+v", got, wantSel)
		}
		if got := state.Code.ScrollY(); math.Abs(got-wantScrollY) > 2 {
			t.Fatalf("scrollY after reversed IME unmount = %v, want %v", got, wantScrollY)
		}
	})
}

func TestFileViewRetainedLongLineAndParagraphClampOnWidenOrUnwrap(t *testing.T) {
	makeLongWrappedCode := func() string {
		var b strings.Builder
		for i := range 8 {
			fmt.Fprintf(&b, "package demo // header line %d\n", i)
		}
		// Line 8: very long line that wraps into many visual rows in a narrow viewport.
		b.WriteString("const longWrappedLine = \"")
		for i := range 90 {
			fmt.Fprintf(&b, "segment-%02d ", i)
		}
		b.WriteString("\"\n")
		for i := 9; i < 60; i++ {
			fmt.Fprintf(&b, "func tailLine%02d() int { return %d }\n", i, i)
		}
		return b.String()
	}

	makeLongRichMarkdown := func() string {
		var b strings.Builder
		for i := range 6 {
			fmt.Fprintf(&b, "Short intro paragraph %d.\n\n", i)
		}
		// Paragraph 6: very long prose paragraph that wraps tall in a narrow viewport.
		for i := range 70 {
			fmt.Fprintf(&b, "Clause %02d explains how narrow columns wrap prose across many visual lines. ", i)
		}
		b.WriteString("\n\n")
		for i := 7; i < 40; i++ {
			fmt.Fprintf(&b, "Following paragraph %02d after the long block.\n\n", i)
		}
		return b.String()
	}

	t.Run("code-narrow-wrap-widened-stays-on-same-logical-line", func(t *testing.T) {
		var state threadpanel.FileViewState
		t.Cleanup(state.Reset)
		prefs := &threadpanel.FilesPrefs{}
		content := makeLongWrappedCode()
		show := ui.NewSignal(true)
		width := ui.NewSignal(float32(300))
		docSig := ui.NewSignal(&threadpanel.FileDocument{Path: "wrap.go", Revision: "1", Content: content})
		tt := panelTester(t, func() {
			ui.Column().Style(style.Width(func() style.Length { return style.Px(width.Get()) }), style.Height(style.Fill)).Children(func() {
				ui.Show(show.Get, func() {
					threadpanel.FileView(&state, docSig, threadpanel.FileViewOptions{
						RetainOnUnmount: true,
						Prefs:           prefs,
					})
				})
			})
		}, 1000, 440, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		tt.Frame()

		const targetLine = 8
		state.Code.ScrollTo(targetLine)
		tt.Frame()
		narrowTop := state.Code.LineTop(targetLine)
		narrowNext := state.Code.LineTop(targetLine + 1)
		narrowH := narrowNext - narrowTop
		if narrowH < 180 {
			t.Fatalf("expected wrapped line %d height >= 180 in narrow view, got %.1f", targetLine, narrowH)
		}
		// Scroll deep into the middle of wrapped line 8.
		midOff := narrowH * 0.65
		state.Code.SetScrollY(narrowTop + midOff)
		tt.Frame()
		firstBefore, _ := state.Code.VisibleLines()
		if firstBefore != targetLine {
			t.Fatalf("before unmount first visible line = %d, want %d", firstBefore, targetLine)
		}

		// Unmount, widen substantially so line 8's wrapped height shrinks below midOff, then remount.
		show.Set(false)
		tt.Frame()
		width.Set(960)
		show.Set(true)
		tt.Frame()
		tt.Frame()

		wideTop := state.Code.LineTop(targetLine)
		wideNext := state.Code.LineTop(targetLine + 1)
		wideH := wideNext - wideTop
		if wideH >= midOff {
			t.Fatalf("expected widened line height < %.1f, got %.1f", midOff, wideH)
		}
		gotY := state.Code.ScrollY()
		firstAfter, _ := state.Code.VisibleLines()
		if firstAfter != targetLine || gotY < wideTop-0.5 || gotY >= wideNext {
			t.Fatalf("widened return overshot logical line %d: first=%d scrollY=%.1f line=[%.1f, %.1f)",
				targetLine, firstAfter, gotY, wideTop, wideNext)
		}

		// Subsequent real user scroll must take precedence and stay where scrolled.
		userY := state.Code.LineTop(25)
		state.Code.SetScrollY(userY)
		tt.Frame()
		if math.Abs(state.Code.ScrollY()-userY) > 1 {
			t.Fatalf("user scroll was overridden: got %.1f, want %.1f", state.Code.ScrollY(), userY)
		}
	})

	t.Run("code-narrow-wrap-to-nowrap-stays-on-same-logical-line", func(t *testing.T) {
		var state threadpanel.FileViewState
		t.Cleanup(state.Reset)
		prefs := &threadpanel.FilesPrefs{}
		content := makeLongWrappedCode()
		show := ui.NewSignal(true)
		docSig := ui.NewSignal(&threadpanel.FileDocument{Path: "unwrap.go", Revision: "1", Content: content})
		tt := panelTester(t, func() {
			ui.Column().Style(style.Width(300), style.Height(style.Fill)).Children(func() {
				ui.Show(show.Get, func() {
					threadpanel.FileView(&state, docSig, threadpanel.FileViewOptions{
						RetainOnUnmount: true,
						Prefs:           prefs,
					})
				})
			})
		}, 900, 440, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		tt.Frame()

		const targetLine = 8
		state.Code.ScrollTo(targetLine)
		tt.Frame()
		narrowTop := state.Code.LineTop(targetLine)
		narrowNext := state.Code.LineTop(targetLine + 1)
		if narrowNext-narrowTop < 180 {
			t.Fatalf("expected tall wrapped line, got %.1f", narrowNext-narrowTop)
		}
		state.Code.SetScrollY(narrowTop + 140)
		tt.Frame()

		// Unmount, disable SoftWrap while unmounted, and remount.
		show.Set(false)
		tt.Frame()
		prefs.Editor.SetSoftWrap(false)
		show.Set(true)
		tt.Frame()
		tt.Frame()

		nowrapTop := state.Code.LineTop(targetLine)
		nowrapNext := state.Code.LineTop(targetLine + 1)
		gotY := state.Code.ScrollY()
		firstAfter, _ := state.Code.VisibleLines()
		if firstAfter != targetLine || gotY < nowrapTop-0.5 || gotY >= nowrapNext {
			t.Fatalf("disabling SoftWrap jumped past logical line %d: first=%d scrollY=%.1f line=[%.1f, %.1f)",
				targetLine, firstAfter, gotY, nowrapTop, nowrapNext)
		}
	})

	t.Run("markdown-rich-narrow-to-wide-clamps-paragraph-offset", func(t *testing.T) {
		var state threadpanel.FileViewState
		t.Cleanup(state.Reset)
		content := makeLongRichMarkdown()
		show := ui.NewSignal(true)
		width := ui.NewSignal(float32(320))
		docSig := ui.NewSignal(&threadpanel.FileDocument{Path: "prose.md", Revision: "1", Content: content})
		tt := panelTester(t, func() {
			ui.Column().Style(style.Width(func() style.Length { return style.Px(width.Get()) }), style.Height(style.Fill)).Children(func() {
				ui.Show(show.Get, func() {
					threadpanel.FileView(&state, docSig, threadpanel.FileViewOptions{
						RetainOnUnmount: true,
					})
				})
			})
		}, 1000, 440, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		tt.Frame()

		const targetPara = 6
		doc := state.Markdown.Document()
		doc.ScrollToParagraph(targetPara, style.Start)
		tt.Frame()
		boxes := doc.VisibleParagraphs()
		var narrowBox *richtext.ParagraphBox
		for i := range boxes {
			if boxes[i].Index == targetPara {
				narrowBox = &boxes[i]
				break
			}
		}
		if narrowBox == nil || narrowBox.Height < 180 {
			t.Fatalf("expected tall wrapped paragraph %d in narrow view, got %+v", targetPara, boxes)
		}
		midScroll := narrowBox.Height * 0.7
		doc.ScrollBy(midScroll)
		tt.Frame()
		tt.Frame()
		before := doc.VisibleParagraphs()
		if len(before) == 0 || before[0].Index != targetPara || before[0].Top > -80 {
			t.Fatalf("setup did not scroll into middle of paragraph %d: %+v", targetPara, before)
		}

		// Switch away, widen so paragraph 6 is much shorter than midScroll, then return.
		show.Set(false)
		tt.Frame()
		width.Set(960)
		show.Set(true)
		tt.Frame()
		tt.Frame()
		tt.Frame()

		after := state.Markdown.Document().VisibleParagraphs()
		if len(after) == 0 || after[0].Index != targetPara {
			t.Fatalf("widened rich return overshot paragraph %d: got %+v", targetPara, after)
		}
		if after[0].Top+after[0].Height <= 0 {
			t.Fatalf("paragraph %d is scrolled completely above viewport: %+v", targetPara, after[0])
		}
	})
}
