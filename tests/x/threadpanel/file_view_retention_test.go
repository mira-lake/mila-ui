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
