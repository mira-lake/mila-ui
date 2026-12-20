package workbench

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func clickWorkspaceFileEditor(t *testing.T, tt *ui.Tester, filePath string) {
	t.Helper()
	ed, ok := tt.AccessByRole(ui.RoleTextField, filePath)
	if !ok || ed.Offscreen || ed.Bounds.Empty() {
		t.Fatalf("missing visible editor %q: ok=%v node=%+v", filePath, ok, ed)
	}
	tt.ClickAt(ui.Point{X: ed.Bounds.X + 20, Y: ed.Bounds.Y + 20})
	if focused, ok := tt.AccessByRole(ui.RoleTextField, filePath); !ok || !focused.Focused {
		t.Fatalf("editor %q did not receive focus after click: ok=%v node=%+v", filePath, ok, focused)
	}
}

func TestWorkspaceFileSaveAndReplacement(t *testing.T) {
	var tab workspaceFile
	t.Cleanup(tab.close)
	first := &wbFileRecord{path: "one/file.go", revision: 1, content: "package first\n"}
	second := &wbFileRecord{path: first.path, revision: 1, content: "package second\n"}
	source := ui.NewSignal(first)
	prefs := threadpanel.FilesPrefs{}
	var saves int
	tt := newWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		tab.view(source.Get, threadpanel.FileViewOptions{
			Prefs: &prefs,
			OnSave: func(path, text string) {
				rec := source.Peek()
				if rec.path != path {
					t.Fatalf("save path %q, expected %q", path, rec.path)
				}
				rec.content = text
				rec.revision++
				saves++
				source.Notify()
			},
		})
	}, 820, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	clickWorkspaceFileEditor(t, tt, first.path)
	tt.Type("draft")
	buf := tab.fileView.Code.Buffer
	if buf == nil || !strings.Contains(buf.String(), "draft") {
		t.Fatal("typing did not reach the editor")
	}
	source.Notify()
	tt.Frame()
	tt.Type("more")
	if tab.fileView.Code.Buffer != buf || !strings.Contains(buf.String(), "more") {
		t.Fatal("unchanged snapshot interrupted editing")
	}
	tt.Key(ui.Ctrl, ui.KeyS)
	if saves != 1 || first.content != buf.String() || tab.fileView.Code.Buffer != buf || buf.Modified() {
		t.Fatalf("save replaced the buffer or failed to acknowledge it, saves=%d", saves)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if !buf.Modified() {
		t.Fatal("save reset undo or lost focus")
	}
	prefs.AutoSave = true
	source.Notify()
	tt.Frame()
	clickWorkspaceFileEditor(t, tt, first.path)
	tt.Type("pending")
	if !strings.Contains(buf.String(), "pending") {
		t.Fatalf("preedit setup typing did not reach focused editor: %q", buf.String())
	}
	tt.Compose("preedit", 7)
	tt.Key(ui.Ctrl, ui.KeyS)
	if saves != 1 {
		t.Fatal("preedit saved")
	}
	tt.Type("committed")
	source.Set(second)
	tt.Frame()
	if next := tab.fileView.Code.Buffer; next == nil || next == buf || next.String() != second.content || next.CanUndo() {
		t.Fatal("replacement inherited edits from a same-path source")
	}
	tt.Advance(time.Second)
	if saves != 1 || second.content != "package second\n" {
		t.Fatal("old save reached replacement")
	}
	clickWorkspaceFileEditor(t, tt, second.path)
	tt.Type("accepted")
	tt.Advance(1200 * time.Millisecond)
	if saves != 2 || !strings.Contains(second.content, "accepted") {
		t.Fatalf("new editor did not autosave, saves=%d content=%q", saves, second.content)
	}
}

func TestWorkspaceTabRetainsDraftAfterRelink(t *testing.T) {
	for _, path := range []string{"internal/review/view.go", "docs/review.md"} {
		t.Run(path, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			tt, step := mountNavWorkspace(t, s, theme.AppearanceDark, "en")
			step(func() { s.openFileInB1Tab("en", path) })
			p := s.panels()
			tab := s.findB1Tab("file:wb-sess-shell:" + path)
			if tab == nil {
				t.Fatal("missing file tab")
			}
			clickWorkspaceFileEditor(t, tt, path)
			tt.Type("draft")
			tt.Frame()
			if !p.hasFileDraft(path) {
				t.Fatal("edit did not register")
			}
			step(func() { s.openProjectsManager("en") })
			const directory = "~/workspaces/relinked"
			step(func() {
				id := p.location.parent.projectID
				if !upsertProjectNodeBindingWithFS(&s.projectRecords, id, p.location.node, directory, s.nodes, nil) {
					t.Fatal("could not move project")
				}
				project, _ := findProjectRecord(s.projectRecords, id)
				s.syncSavedProject("en", *project)
				s.leaveProjectsManager()
				s.workspaceChanged()
			})
			if s.panels() != p || p.location.directory != directory || !p.hasFileDraft(path) || !tab.fileView.HasUnsavedChanges() {
				t.Fatal("relink replaced the checkout or lost the tab draft")
			}
			clickWorkspaceFileEditor(t, tt, path)
			tt.Key(ui.Cmd, ui.KeyZ)
			tt.Frame()
			if p.hasFileDraft(path) || tab.fileView.HasUnsavedChanges() {
				t.Fatal("undo did not restore the pre-move baseline")
			}
		})
	}
}

func TestWorkspaceTabsKeepSeparateDrafts(t *testing.T) {
	for _, path := range []string{"same.go", "same.md"} {
		t.Run(path, func(t *testing.T) {
			var first, second workspaceFile
			t.Cleanup(first.close)
			t.Cleanup(second.close)
			source := ui.NewSignal(&wbFileRecord{path: path, revision: 1, content: "original\n"})
			selected := ui.NewSignal("first")
			var prefs threadpanel.FilesPrefs
			tt := newWorkbenchTester(t, func() {
				theme.Adopt(ui.NewSignal(theme.AppearanceLight))
				content := func(tab *workspaceFile) func() {
					return func() {
						tab.view(source.Get, threadpanel.FileViewOptions{Prefs: &prefs, OnSave: func(string, string) { t.Fatal("unexpected save") }})
					}
				}
				tabs.Tabs(selected, []tabs.Item{
					{ID: "first", Label: path, Content: content(&first)},
					{ID: "second", Label: path, Content: content(&second)},
				}, tabs.Options{FillContent: true, MountActiveOnly: true, Variant: tabs.Deck})
			}, 820, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()
			tt.Frame()
			text := func(tab *workspaceFile) string {
				if strings.HasSuffix(path, ".md") {
					return tab.fileView.Markdown.Markdown()
				}
				return tab.fileView.Code.Buffer.String()
			}
			clickWorkspaceFileEditor(t, tt, path)
			tt.Type("draft")
			if !strings.Contains(text(&first), "draft") {
				t.Fatal("first editor did not receive text")
			}
			selected.Set("second")
			tt.Frame()
			if text(&second) != source.Peek().content {
				t.Fatal("draft leaked to second tab")
			}
			source.Peek().content = "new baseline\n"
			source.Peek().revision++
			source.Notify()
			tt.Frame()
			if text(&second) != source.Peek().content {
				t.Fatal("clean tab missed the newer revision")
			}
			selected.Set("first")
			tt.Frame()
			if !strings.Contains(text(&first), "draft") {
				t.Fatalf("lost local changes after switching back: %q", text(&first))
			}
			clickWorkspaceFileEditor(t, tt, path)
			tt.Key(ui.Ctrl, ui.KeyZ)
			if strings.Contains(text(&first), "draft") {
				t.Fatal("undo history did not survive switching tabs")
			}
		})
	}
}
