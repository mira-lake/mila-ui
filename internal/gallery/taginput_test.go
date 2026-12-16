package gallery

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTagInputRoutesAndHostActions(t *testing.T) {
	for _, route := range []string{"#components/TagInput-01", "#components/tag-input", "#components/459", "#components/TagInput-02", "#components/tag-input-suggestions", "#components/461"} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation(route)
		tt := newGalleryTester(t, s.View, 1100, 900)
		tt.SetLocale("en")
		_, textField := tt.AccessByRole(ui.RoleTextField, "Project tags")
		_, combo := tt.AccessByRole(ui.RoleComboBox, "Project tags")
		if !textField && !combo {
			t.Fatalf("missing editor at %s", route)
		}
		if err := tt.Click("Apply release tags"); err != nil {
			t.Fatal(err)
		}
		if !tt.HasText("this-release") || tt.HasText("本周发布") {
			t.Fatal("host replacement did not use localized English tag")
		}
		if err := tt.Click("Clear tags and text"); err != nil {
			t.Fatal(err)
		}
		if tt.HasText("this-release") {
			t.Fatal("host clear failed")
		}
		wantCode := "TagInput-01"
		suggestions := false
		if s.Page == 461 {
			wantCode, suggestions = "TagInput-02", true
		}
		detail := s.tagInputSections(suggestions)
		if detail.BuildCode != nil || detail.resolveCode() != compiledExample(wantCode) {
			t.Fatalf("%s expected static compiled example, dynamic=%v", wantCode, detail.BuildCode != nil)
		}
		tt.Close()
		s.Close()
	}
}

func TestTagInputSuggestionsCatalogTranslation(t *testing.T) {
	entry := tagSuggestionsCatalogEntry()
	if got := rawCatalogText("en", entry, "purpose"); got != "Choose existing tags or create a new one while typing." {
		t.Fatalf("purpose = %q", got)
	}
}

func TestTagInputSuggestionsPreviewRetainsUndo(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components?q=TagInput-02")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	mustClick(t, tt, "项目标签")
	tt.Type("unfinished")
	if s.TagInputs.SuggestionsPreview.State.Draft.Peek() != "unfinished" {
		t.Fatal("preview input missing")
	}
	if _, ok := tt.AccessByRole(ui.RoleList, ""); !ok {
		t.Fatal("preview popup did not open")
	}
	s.RestoreBrowserLocation("#components?q=no-such-component")
	for range 3 {
		tt.Frame()
	}
	if s.Browser.LastFrameHiddenPreviews != 1 {
		t.Fatal("interacted candidate preview not retained")
	}
	if _, ok := tt.AccessByRole(ui.RoleList, ""); ok {
		t.Fatal("hidden preview retained its popup")
	}
	s.RestoreBrowserLocation("#components/button")
	tt.Frame()
	s.RestoreBrowserLocation("#components?q=TagInput-02")
	tt.Frame()
	mustClick(t, tt, "项目标签")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if s.TagInputs.SuggestionsPreview.State.Draft.Peek() != "" {
		t.Fatal("preview round trip discarded native undo")
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyZ)
	if s.TagInputs.SuggestionsPreview.State.Draft.Peek() != "unfinished" {
		t.Fatal("preview round trip discarded native redo")
	}
}

func TestTagInputCanCreateTagNamedEditor(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TagInput-02")
	tt := newGalleryTester(t, s.View, 1100, 900)
	tt.SetLocale("en")
	mustClick(t, tt, "Project tags")
	tt.Type("editor")
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("editor") || !tt.Focused("Project tags") {
		t.Fatal("creating a tag named editor changed input identity")
	}
	tt.Type("follow-up")
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("follow-up") {
		t.Fatal("could not continue typing after creating editor")
	}
	mustClick(t, tt, "Remove editor")
	if tt.HasText("editor") || !tt.Focused("Project tags") {
		t.Fatal("removing editor tag changed input identity")
	}
}

func TestTagInputRetainedDraftAcrossWidthAndLocale(t *testing.T) {
	var d tagInputDemo
	tt := newGalleryTester(t, func() { renderTagInputMode(&d, true) }, 520, 600)
	tt.SetLocale("en")
	mustClick(t, tt, "Project tags")
	tt.Type("access")
	d.Narrow.Set(true)
	tt.Frame()
	tt.Compose("候", 1)
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if d.State.Draft.Peek() != "access" || !slices.Equal(d.Values.Peek(), []string{"release", "web"}) {
		t.Fatal("IME confirmation committed a tag")
	}
	tt.Compose("", 0)
	tt.SetLocale("zh-Hans")
	if !tt.Focused("项目标签") || d.State.Draft.Peek() != "access" {
		t.Fatal("draft or focus lost on locale change")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if d.State.Draft.Peek() != "" {
		t.Fatal("native undo lost on width or locale change")
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyZ)
	if d.State.Draft.Peek() != "access" {
		t.Fatal("native redo lost on width or locale change")
	}
	d.ReadOnly.Set(true)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleList, ""); ok {
		t.Fatal("read-only field kept suggestions open")
	}
}

func TestTagInputSuggestionsHelpStaysVisibleAboveOpenPopup(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TagInput-02")
	tt := newGalleryTester(t, s.View, 1100, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	helpText := galleryText("en", "tagInputSuggestionsHelp")
	help, ok := tt.AccessNamed(helpText)
	if !ok {
		t.Fatalf("missing suggestion help text %q", helpText)
	}
	mustClick(t, tt, "Project tags")
	tt.Type("d")
	panel, ok := tt.AccessByRole(ui.RoleList, "")
	if !ok {
		t.Fatal("suggestions popup did not open on TagInput-02")
	}
	if help.Bounds.Y+help.Bounds.H > panel.Bounds.Y {
		t.Fatalf("suggestion help %v was covered by or placed below popup %v", help.Bounds, panel.Bounds)
	}

	// Ordinary free-entry TagInput-01 retains its help text below the field.
	s.RestoreBrowserLocation("#components/TagInput-01")
	tt.Frame()
	freeHelpText := galleryText("en", "tagInputHelp")
	freeHelp, ok := tt.AccessNamed(freeHelpText)
	if !ok {
		t.Fatalf("missing free tag input help text %q", freeHelpText)
	}
	editor, ok := tt.AccessByRole(ui.RoleTextField, "Project tags")
	if !ok {
		t.Fatal("missing free tag input editor")
	}
	if freeHelp.Bounds.Y <= editor.Bounds.Y+editor.Bounds.H {
		t.Fatalf("free tag input help %v should remain below editor %v", freeHelp.Bounds, editor.Bounds)
	}
}
