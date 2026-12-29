package gallery

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/editabletext"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestEditableTextHostRejectsStaleObjectRevision(t *testing.T) {
	var d editableTextDemo
	d.ensure(0, "en")
	q := editabletext.Change{ID: d.Sources[0].Get().ID, Revision: d.Sources[0].Get().Revision, Value: "Updated name"}
	current := *d.Sources[0].Peek()
	current.Revision++
	d.Sources[0].Set(new(current))
	if d.confirm(0, "en", q) == nil || d.Sources[0].Get().Value == q.Value {
		t.Fatal("stale revision adopted")
	}
	q.Revision = d.Sources[0].Get().Revision
	current.ID = "another-thread/title"
	d.Sources[0].Set(new(current))
	if d.confirm(0, "en", q) == nil {
		t.Fatal("result retargeted to current object")
	}
	q.ID = d.Sources[1].Get().ID
	q.Revision = d.Sources[1].Get().Revision
	if err := d.confirm(0, "en", q); err != nil || d.Sources[1].Get().Value != q.Value {
		t.Fatal("matching field was not adopted")
	}
	q.ID = d.Sources[0].Get().ID
	q.Revision = d.Sources[0].Get().Revision
	q.Value = ""
	if d.confirm(0, "en", q) == nil {
		t.Fatal("blank name accepted")
	}
	if d.confirm(1, "en", q) != nil {
		t.Fatal("empty description rejected")
	}
}

func TestEditableTextCatalogUsesBothLanguages(t *testing.T) {
	s := New()
	defer s.Close()
	for i, id := range editableTextIDs {
		entry := editableTextCatalogEntry(i)
		if entry.key != id {
			t.Fatal("wrong form")
		}
		wantCode := compiledExample(fmt.Sprintf("EditableText-%02d", i+1))
		for _, language := range []string{"en", "zh-Hans"} {
			if got, want := catalogText(language, entry, "purpose"), editableCopy(language, fmt.Sprintf("Purpose%d", i)); got != want {
				t.Fatalf("%s purpose: %q != %q", language, got, want)
			}
			s.locale = language
			detail := s.editableTextSections(i)
			if detail.BuildCode != nil || detail.resolveCode() != wantCode {
				t.Fatalf("EditableText-%02d (%s) expected static compiled example, dynamic=%v", i+1, language, detail.BuildCode != nil)
			}
		}
	}
}

func TestEditableTextValidationCapturesRenderLocale(t *testing.T) {
	var d editableTextDemo
	tt := newGalleryTester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		renderEditableText(0, &d)
	}, 650, 300)
	tt.SetLocale("en")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !d.Fields[0].Editing() {
		t.Fatal("keyboard activation failed")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyEnter)
	if got := d.Fields[0].Error(); got != "Enter a name." {
		t.Fatalf("English validation used %q", got)
	}
	tt.Type(strings.Repeat("x", 161))
	tt.Key(0, ui.KeyEnter)
	if got := d.Fields[0].Error(); got != "Use 160 characters or fewer." {
		t.Fatalf("English length error used %q", got)
	}
	tt.SetLocale("zh-Hans")
	tt.Key(0, ui.KeyEnter)
	if got := d.Fields[0].Error(); got != "请控制在 160 个字符以内。" {
		t.Fatalf("Chinese length error used %q", got)
	}
}

func TestEditableTextLivePreviewEditsIndependentlyFromDetail(t *testing.T) {
	for index := range editableTextIDs {
		s := New()
		s.EditableTexts[index].ensure(index, "en")
		original := *s.EditableTexts[index].Sources[0].Get()
		both := ui.NewSignal(false)
		tt := newGalleryTester(t, func() {
			c := ui.Current()
			c.SetTheme(theme.Theme(false))
			ui.Column().Style(style.Width(540)).Children(func() {
				ui.Show(both, func() {
					ui.Column().Children(func() { renderEditableText(index, &s.EditableTexts[index]) })
				})
				ui.Column().Children(func() { s.browserPreview(editableTextCatalogEntry(index)) })
			})
		}, 600, 600)
		tt.SetLocale("en")
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnter)
		tt.Type("Card-only value")
		mods := ui.Modifiers(0)
		if index == 1 {
			mods = ui.Ctrl
		}
		tt.Key(mods, ui.KeyEnter)
		if s.EditablePreviews[index].Sources[0].Get().Value != "Card-only value" || s.EditablePreviews[index].Fields[0].Editing() {
			t.Fatalf("index=%d value=%q editing=%v draft=%q error=%q texts=%v", index, s.EditablePreviews[index].Sources[0].Get().Value, s.EditablePreviews[index].Fields[0].Editing(), s.EditablePreviews[index].Fields[0].Draft(), s.EditablePreviews[index].Fields[0].Error(), tt.Texts())
		}
		if *s.EditableTexts[index].Sources[0].Get() != original {
			t.Fatal("card edit changed the detail's business value")
		}
		both.Set(true)
		tt.Frame() // Both mounted editors must keep independent fields.
		s.Close()
	}
}

func TestEditableTextGalleryRoutesKeepSeparateOwners(t *testing.T) {
	for index, id := range editableTextIDs {
		t.Run(id, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			entry, ok := lookupCatalogKeyForTest(id)
			if !ok {
				t.Fatal("form missing from catalog")
			}
			catalog := "#components?q=" + entry.Code
			s.RestoreBrowserLocation(catalog)
			tt := newGalleryTester(t, s.View, 1440, 1050)
			tt.SetLocale("en")
			label := editableCopy("en", "NameLabel")
			mods := ui.Modifiers(0)
			if index == 1 {
				label, mods = editableCopy("en", "DescriptionLabel"), ui.Ctrl
			}
			edit := func(label, value string, d *editableTextDemo, field int) {
				t.Helper()
				mustClick(t, tt, "Edit text: "+label)
				if !d.Fields[field].Editing() {
					t.Fatalf("could not edit %s in %s", label, s.Mode)
				}
				tt.Type(value)
				tt.Key(mods, ui.KeyEnter)
				if got := d.Sources[field].Get().Value; got != value {
					t.Fatalf("%s adoption got %q, want %q", label, got, value)
				}
			}

			preview, detail, module := &s.EditablePreviews[index], &s.EditableTexts[index], &s.EditableModules[index]
			edit(label, "Value in the card", preview, 0)
			if index == 0 {
				edit(editableCopy("en", "ProjectLabel"), "Project in the card", preview, 1)
			}
			s.RestoreBrowserLocation("#components/" + codeForKeyForTest(id))
			tt.Frame()
			edit(label, "Value in the detail", detail, 0)
			mustClick(t, tt, "Edit text: "+label)
			tt.Type("Unconfirmed detail draft")

			s.RestoreBrowserLocation("#components/module/input")
			tt.Frame()
			title := sidebarBadge(entry) + " · " + sidebarLabel("en", entry)
			mustClick(t, tt, galleryText("en", "browserContents01", map[string]any{"section": title}))
			edit(label, "Value in the module", module, 0)
			s.RestoreBrowserLocation("#components/" + codeForKeyForTest(id))
			tt.Frame()
			if detail.Fields[0].Editing() || detail.Fields[0].Draft() != "Value in the detail" {
				t.Fatalf("return to detail resurrected departed draft: %q", detail.Fields[0].Draft())
			}

			s.RestoreBrowserLocation(catalog)
			tt.Frame()
			if preview.Sources[0].Get().Value != "Value in the card" || detail.Sources[0].Get().Value != "Value in the detail" || module.Sources[0].Get().Value != "Value in the module" {
				t.Fatal("catalog, detail and module shared adoption state")
			}
		})
	}
}

func TestEditableTextUntouchedInitialValuesFollowLocaleSwitch(t *testing.T) {
	for index := range editableTextIDs {
		t.Run(editableTextIDs[index], func(t *testing.T) {
			var d editableTextDemo
			tt := newGalleryTester(t, func() {
				ui.Current().SetTheme(theme.Theme(false))
				renderEditableText(index, &d)
			}, 650, 320)
			tt.SetLocale("zh-Hans")
			tt.Frame()

			wantKey0 := "NameValue"
			if index == 1 {
				wantKey0 = "DescriptionValue"
			}
			if got := d.Sources[0].Peek().Value; got != editableCopy("zh-Hans", wantKey0) {
				t.Fatalf("initial zh-Hans value = %q, want %q", got, editableCopy("zh-Hans", wantKey0))
			}

			// Switching locale before user edits must update untouched sample values.
			tt.SetLocale("en")
			tt.Frame()
			if got := d.Sources[0].Peek().Value; got != editableCopy("en", wantKey0) {
				t.Fatalf("untouched primary value after zh->en switch = %q, want %q", got, editableCopy("en", wantKey0))
			}
			if index == 0 {
				if got := d.Sources[1].Peek().Value; got != editableCopy("en", "ProjectValue") {
					t.Fatalf("untouched secondary value after zh->en switch = %q, want %q", got, editableCopy("en", "ProjectValue"))
				}
			}

			// User-edited values must survive subsequent locale switches untouched.
			editLabel := "Edit text: " + editableFieldLabel(index, 0, "en")
			mustClick(t, tt, editLabel)
			tt.Type("Custom release note")
			mods := ui.Modifiers(0)
			if index == 1 {
				mods = ui.Ctrl
			}
			tt.Key(mods, ui.KeyEnter)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			if got := d.Sources[0].Peek().Value; got != "Custom release note" {
				t.Fatalf("user edit overwritten on en->zh switch: got %q", got)
			}
			if index == 0 {
				if got := d.Sources[1].Peek().Value; got != editableCopy("zh-Hans", "ProjectValue") {
					t.Fatalf("untouched second field did not follow en->zh switch: got %q", got)
				}
			}
		})
	}
}

func TestEditableTextEditSwitchCancelReswitchUpdatesDefault(t *testing.T) {
	var d editableTextDemo
	tt := newGalleryTester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		renderEditableText(0, &d)
	}, 650, 320)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// Enter edit mode on field 0 while in zh-Hans.
	mustClick(t, tt, "编辑文字: "+editableFieldLabel(0, 0, "zh-Hans"))
	if !ui.Untrack(d.Fields[0].Editing) {
		t.Fatal("field 0 did not enter edit mode")
	}

	// Switch locale while editing: field 0 stays on its editing draft while untouched field 1 updates.
	tt.SetLocale("en")
	tt.Frame()
	if got := d.Sources[1].Peek().Value; got != editableCopy("en", "ProjectValue") {
		t.Fatalf("untouched field 1 did not switch to en while field 0 was editing: got %q", got)
	}

	// Cancel editing in en: untouched field 0 must sync to en instead of staying stuck in zh-Hans.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if ui.Untrack(d.Fields[0].Editing) {
		t.Fatal("Escape did not cancel edit mode on field 0")
	}
	if got := d.Sources[0].Peek().Value; got != editableCopy("en", "NameValue") {
		t.Fatalf("canceled untouched field 0 stayed stale after edit-time locale switch: got %q, want %q", got, editableCopy("en", "NameValue"))
	}

	// Subsequent locale round-trip must still translate the untouched default.
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if got := d.Sources[0].Peek().Value; got != editableCopy("zh-Hans", "NameValue") {
		t.Fatalf("field 0 failed en->zh switch after cancel: got %q", got)
	}
	tt.SetLocale("en")
	tt.Frame()
	if got := d.Sources[0].Peek().Value; got != editableCopy("en", "NameValue") {
		t.Fatalf("field 0 failed zh->en switch after cancel: got %q", got)
	}
}
