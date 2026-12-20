package workbench

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func stashMenu(t *testing.T, p *c1PanelsState, id string, enabled bool) {
	t.Helper()
	for _, a := range p.gitData("en").MenuActions {
		if a.ID == id {
			if a.Disabled == enabled || (a.Reason != "") != a.Disabled {
				t.Fatalf("expected %s enabled=%t, got disabled=%t reason=%q", id, enabled, a.Disabled, a.Reason)
			}
			return
		}
	}
	t.Fatalf("missing menu action %s", id)
}

func TestInspectorStashRestoresWorkingCopies(t *testing.T) {
	p := testCheckoutPanels(t)
	const path = "README.md"
	original := p.files[path].content
	p.saveFile(path, "saved change")
	before := p.changesData("en")
	head := p.gitData("en").Commits[0].SHA
	stashMenu(t, p, "stash", true)
	p.gitAction("stash")
	if git := p.gitData("en"); git.ChangedCount != 0 || git.Commits[0].SHA != head {
		t.Fatal("stashing left changes or created a commit")
	}
	checkWorkspaceMarkers(t, p)
	for _, f := range before.Files {
		if p.files[f.Path].content != f.OldText {
			t.Errorf("%s still shows stashed text", f.Path)
		}
	}
	stashMenu(t, p, "stash", false)
	p.gitAction("stash")
	stashMenu(t, p, "stash-pop", true)
	p.saveFile(path, "next edit")
	stashMenu(t, p, "stash-pop", false)
	p.gitAction("stash-pop")
	if got := p.changeFiles(); len(got) != 1 || got[0].OldText != original || got[0].NewText != "next edit" || p.files[path].content != "next edit" {
		t.Fatal("restore replaced a newer edit or a new edit used the wrong baseline")
	}

	p.gitAction("stash")
	p.gitAction("stash-pop")
	if got := p.changeFiles(); len(got) != 1 || got[0].NewText != "next edit" {
		t.Fatal("restore did not use the most recent stash")
	}
	p.gitAction("discard")
	stashMenu(t, p, "stash-pop", true)
	p.gitAction("stash-pop")
	checkWorkspaceMarkers(t, p)
	got := p.changesData("en").Files
	if len(got) != len(before.Files) || p.gitData("en").Commits[0].SHA != head {
		t.Fatal("restore lost files or changed history")
	}
	for i, f := range got {
		want := before.Files[i]
		if f.Revision == want.Revision || p.discardFileMatching(f.Path, want.Revision, f.Staged) {
			t.Errorf("old discard still applies to restored file %s", f.Path)
		}
		want.Revision = f.Revision
		if f != want {
			t.Errorf("restore lost contents or staging for %s", f.Path)
		}
	}
	if slices.ContainsFunc(p.gitData("en").MenuActions, func(a threadpanel.GitMenuAction) bool { return a.ID == "stash-pop" }) {
		t.Error("the menu still offers the consumed stash")
	}
}

func TestInspectorStashChecksWholeBaseline(t *testing.T) {
	p := testCheckoutPanels(t)
	before := p.changesData("en").Files
	last := before[len(before)-1]
	p.gitAction("stash")
	p.saveFile(last.Path, "later version")
	p.commitChanges("en", "new baseline")
	stashMenu(t, p, "stash-pop", false)
	p.gitAction("stash-pop")
	if len(p.changeFiles()) != 0 || p.files[last.Path].content != "later version" {
		t.Fatal("restore overwrote a later commit")
	}
	for _, f := range before[:len(before)-1] {
		if p.files[f.Path].content != f.OldText {
			t.Errorf("%s was partially restored", f.Path)
		}
	}
	p.saveFile(last.Path, last.OldText)
	p.commitChanges("en", "return to original text")
	stashMenu(t, p, "stash-pop", true)
	p.gitAction("stash-pop")
	if len(p.changeFiles()) != len(before) || p.files[last.Path].content != last.NewText {
		t.Fatal("blocked restore consumed the stash")
	}
}

func TestStashProtectsFilePanelDraft(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	tt, step := mountNavWorkspace(t, s, theme.AppearanceDark, "en")
	p := s.panels()
	const path = "internal/review/view.go"
	step(func() {
		p.gitAction("stash")
		p.openFile(path)
		s.showInspectorPanel(c1PanelFiles)
	})
	clickWorkspaceFileEditor(t, tt, path)
	tt.Type("local edit")
	buf := p.filesPanel.Code.Buffer
	draft := buf.String()
	step(func() { s.showInspectorPanel(c1PanelGit) })
	stashMenu(t, p, "stash-pop", false)
	step(func() {
		p.gitAction("stash-pop")
		s.showInspectorPanel(c1PanelFiles)
	})
	if p.filesPanel.Code.Buffer != buf || !buf.Modified() || buf.String() != draft || len(p.changeFiles()) != 0 {
		t.Fatal("restore replaced the unmounted file panel's draft")
	}
	clickWorkspaceFileEditor(t, tt, path)
	tt.Key(ui.Ctrl, ui.KeyZ)
	step(func() { s.showInspectorPanel(c1PanelGit) })
	stashMenu(t, p, "stash-pop", true)
}

func TestStashProtectsInactiveInspectorFile(t *testing.T) {
	for _, path := range []string{"internal/review/view.go", "docs/review.md"} {
		t.Run(path, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			tt, step := mountNavWorkspace(t, s, theme.AppearanceLight, "en")
			p := s.panels()
			text := func() string {
				if path == "docs/review.md" {
					return p.filesPanel.Markdown.Markdown()
				}
				return p.filesPanel.Code.Buffer.String()
			}
			step(func() {
				p.gitAction("stash")
				p.openFile(path)
				s.showInspectorPanel(c1PanelFiles)
			})
			clickWorkspaceFileEditor(t, tt, path)
			tt.Type("unfinished")
			tt.Frame()
			draft := text()
			if draft == p.files[path].content || !p.filesPanel.HasUnsavedChanges(path) {
				t.Fatal("expected an unsaved edit")
			}
			step(func() { p.openFile("README.md") })
			step(func() { s.showInspectorPanel(c1PanelGit) })
			stashMenu(t, p, "stash-pop", false)
			step(func() {
				p.gitAction("stash-pop")
				p.openFile(path)
				s.showInspectorPanel(c1PanelFiles)
			})
			if text() != draft || !p.filesPanel.HasUnsavedChanges(path) || len(p.changeFiles()) != 0 {
				t.Fatal("switching inspector files lost a draft or restored over it")
			}
			clickWorkspaceFileEditor(t, tt, path)
			tt.Key(ui.Ctrl, ui.KeyS)
			tt.Frame()
			if p.files[path].content != draft || p.filesPanel.HasUnsavedChanges(path) {
				t.Fatal("saving the restored draft did not update the working copy")
			}
			stashMenu(t, p, "stash", true)
		})
	}
}

func TestStashProtectsRetainedTabDraft(t *testing.T) {
	for _, path := range []string{"internal/review/view.go", "docs/review.md"} {
		t.Run(path, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			tt, step := mountNavWorkspace(t, s, theme.AppearanceLight, "en")
			p := s.panels()
			step(func() {
				p.gitAction("stash")
				s.showInspectorPanel(c1PanelGit)
				s.openFileInB1Tab("en", path)
				s.workspaceChanged()
			})
			tab := s.findB1Tab("file:wb-sess-shell:" + path)
			if tab == nil {
				t.Fatal("missing file tab")
			}
			clickWorkspaceFileEditor(t, tt, path)
			tt.Type("draft")
			tt.Frame()
			stashMenu(t, p, "stash-pop", false)
			tt.Key(ui.Ctrl, ui.KeyZ)
			tt.Frame()
			stashMenu(t, p, "stash-pop", true)
			tt.Type("saved")
			tt.Key(ui.Ctrl, ui.KeyS)
			tt.Frame()
			if len(p.changeFiles()) != 1 {
				t.Fatal("save failed")
			}
			stashMenu(t, p, "stash", true)
			tt.Type("newer")
			tt.Frame()
			stashMenu(t, p, "stash", false)
			step(func() {
				s.openFileInB1Tab("en", "README.md")
				s.workspaceChanged()
			})
			stashMenu(t, p, "stash", false)
			step(func() {
				p.gitAction("stash")
				projected, ctx, _ := s.syncB1View("en")
				s.closeB1Tab(ctx, projected, tab.id)
			})
			stashMenu(t, p, "stash", true)
		})
	}
}

func TestInspectorDraftSavedFromTab(t *testing.T) {
	for _, path := range []string{"internal/review/view.go", "docs/review.md"} {
		t.Run(path, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			tt, step := mountNavWorkspace(t, s, theme.AppearanceLight, "en")
			p := s.panels()
			step(func() {
				p.openFile(path)
				s.showInspectorPanel(c1PanelFiles)
			})
			replace := func() {
				clickWorkspaceFileEditor(t, tt, path)
				tt.Key(ui.Ctrl, ui.KeyA)
				tt.Type("draft")
				tt.Frame()
			}
			replace()
			draft := p.filesData("en").Document.Draft
			if draft == nil {
				t.Fatal("inspector did not retain an edit")
			}
			step(func() {
				s.showInspectorPanel(c1PanelGit)
				s.openFileInB1Tab("en", path)
				s.workspaceChanged()
			})
			stashMenu(t, p, "stash", false)
			replace()
			tt.Key(ui.Ctrl, ui.KeyS)
			tt.Frame()
			if p.files[path].content != *draft {
				t.Fatalf("unexpected saved text: %q", p.files[path].content)
			}
			stashMenu(t, p, "stash", true)
			step(func() {
				p.gitAction("stash")
				s.showInspectorPanel(c1PanelFiles)
			})
			if p.hasFileDraft(path) || len(p.changeFiles()) != 0 {
				t.Fatal("the inspector restored a draft already saved by the tab")
			}
		})
	}
}

func TestInspectorDraftBelongsToOpenFile(t *testing.T) {
	p := testCheckoutPanels(t)
	const first, second = "internal/review/view.go", "docs/review.md"
	p.openFile(first)
	p.editInspectorFile(first, func() string { return "draft" })
	doc := p.filesData("en").Document
	before, git := p.observeFiles(), p.observeGit()
	p.editInspectorFile(first, func() string { return "" })
	if doc.Draft == nil || *doc.Draft != "draft" || p.observeFiles() != before || p.observeGit() != git {
		t.Fatal("typing replaced a published snapshot or refreshed unrelated views")
	}
	p.openFile(second)
	p.editInspectorFile(second, func() string { return "other draft" })
	p.saveFile(first, "saved elsewhere")
	p.openFile(first)
	rec := p.files[first]
	doc = p.filesData("en").Document
	if doc.Content != "saved elsewhere" || doc.Draft == nil || *doc.Draft != "" || rec.document("tab").Draft != nil {
		t.Fatal("an empty draft must survive an external save and stay local to the inspector")
	}
	p.closeFile(second)
	if p.activeFilePath != first || p.hasFileDraft(second) || !p.hasFileDraft(first) {
		t.Fatal("closing a background file released the wrong draft")
	}
	p.closeFiles([]string{first, "README.md"})
	stashMenu(t, p, "stash", true)
	checkWorkspaceMarkers(t, p)
}

func TestStashAfterTabComposition(t *testing.T) {
	for _, input := range []string{"", "retained"} {
		t.Run("initial="+input, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			tt, step := mountNavWorkspace(t, s, theme.AppearanceLight, "en")
			p := s.panels()
			const path = "internal/review/view.go"
			step(func() {
				s.openFileInB1Tab("en", path)
				s.workspaceChanged()
			})
			clickWorkspaceFileEditor(t, tt, path)
			if input != "" {
				tt.Type(input)
			}
			tab := s.findB1Tab("file:wb-sess-shell:" + path)
			before := tab.fileView.Code.Buffer.String()
			tt.Compose("preedit", 7)
			tt.Frame()
			step(func() {
				s.openFileInB1Tab("en", "README.md")
				s.workspaceChanged()
			})
			if buf := tab.fileView.Code.Buffer; buf.String() != before {
				t.Fatalf("unmount retained the composition or discarded the draft: %q", buf.String())
			}
			stashMenu(t, p, "stash", input == "")
		})
	}
}

func TestWorkingActionsProtectPreviewSource(t *testing.T) {
	for _, path := range []string{"assets/diagram.svg", "preview/summary.html"} {
		for _, action := range []string{"stash", "stash-pop", "discard"} {
			t.Run(path+"/"+action, func(t *testing.T) {
				s := New()
				t.Cleanup(s.Close)
				tt, step := mountNavWorkspace(t, s, theme.AppearanceLight, "en")
				p := s.panels()
				rec := p.files[path]
				step(func() {
					p.saveFile(path, rec.content+"\n")
					if action == "stash-pop" {
						p.gitAction("stash")
					}
					s.showInspectorPanel(c1PanelGit)
					s.openFileInB1Tab("en", path)
					s.workspaceChanged()
				})
				if err := tt.Click("View source"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				stashMenu(t, p, action, true)
				clickWorkspaceFileEditor(t, tt, path)
				tt.Type("unsaved")
				tt.Frame()
				stashMenu(t, p, action, false)
				before := rec.revision
				step(func() { p.gitAction(action) })
				if rec.revision != before {
					t.Fatal("delayed action replaced an edited document")
				}
				tt.Key(ui.Ctrl, ui.KeyZ)
				tt.Frame()
				stashMenu(t, p, action, true)
			})
		}
	}
}

func TestStashDuringRichComposition(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	tt, step := mountNavWorkspace(t, s, theme.AppearanceLight, "en")
	p := s.panels()
	const path = "docs/review.md"
	step(func() {
		s.openFileInB1Tab("en", path)
		s.workspaceChanged()
	})
	clickWorkspaceFileEditor(t, tt, path)
	tt.Compose("wen", 3)
	tt.Frame()
	stashMenu(t, p, "stash", false)
	tt.Compose("", 0)
	tt.Frame()
	stashMenu(t, p, "stash", true)
	tt.Compose("wen", 3)
	tt.Frame()
	step(func() {
		s.openFileInB1Tab("en", "README.md")
		s.workspaceChanged()
	})
	stashMenu(t, p, "stash", true)
}

func TestStashSkipsUnrelatedDraft(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	tt, step := mountNavWorkspace(t, s, theme.AppearanceLight, "en")
	p := s.panels()
	step(func() {
		s.openFileInB1Tab("en", "README.md")
		s.workspaceChanged()
	})
	clickWorkspaceFileEditor(t, tt, "README.md")
	tt.Type("local edit")
	tab := s.findB1Tab("file:wb-sess-shell:README.md")
	before := tab.fileView.Markdown.Markdown()
	for _, id := range []string{"stash", "stash-pop"} {
		stashMenu(t, p, id, true)
		step(func() {
			p.gitAction(id)
			s.workspaceChanged()
		})
		if !tab.fileView.Markdown.Dirty() || tab.fileView.Markdown.Markdown() != before {
			t.Fatalf("%s touched an unrelated draft", id)
		}
	}
}
