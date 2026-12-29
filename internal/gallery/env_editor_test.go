package gallery

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestEnvEditorCatalogAndIndependentPreview(t *testing.T) {
	s := New()
	defer s.Close()
	e := catalogEntry("EnvEditor-01")
	if e.key != "env-editor" || e.Code != "EnvEditor-01" || !e.LivePreview {
		t.Fatalf("registration: %+v", e)
	}
	for _, language := range []string{"en", "zh-Hans"} {
		if got := catalogText(language, e, "purpose"); got != envCopy(language, "Purpose") {
			t.Fatalf("%s purpose: %q", language, got)
		}
	}
	tt := newGalleryTester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		s.browserPreview(e)
	}, 720, 500)
	tt.SetLocale("en")
	if err := tt.Click("Add variable"); err != nil {
		t.Fatal(err)
	}
	tt.Type("NEW_VALUE")
	if len(s.EnvEditors.Preview.values()) != 4 || s.EnvEditors.Preview.values()[3].Key != "NEW_VALUE" || s.EnvEditors.Form.Seeded {
		t.Fatal("preview does not independently consume public editor")
	}
	if err := tt.Click("Paste .env"); err != nil {
		t.Fatal(err)
	}
	tt.SetClipboard("REPORT_MODE=简洁\r\nREPORT_LABEL=Ready")
	tt.Command("paste")
	if len(s.EnvEditors.Preview.values()) != 4 {
		t.Fatal("pasting into the preview submitted before confirmation")
	}
	if err := tt.Click("Import variables"); err != nil {
		t.Fatal(err)
	}
	values := s.EnvEditors.Preview.values()
	if len(values) != 6 || values[4].Value != "简洁" || values[5].Key != "REPORT_LABEL" ||
		!tt.Focused("Paste .env") || s.EnvEditors.Form.Seeded {
		t.Fatalf("preview failed to adopt the pasted batch independently: %+v", values)
	}
	want := compiledExample("EnvEditor-01")
	for _, lang := range []string{"zh-Hans", "en"} {
		s.locale = lang
		detail := s.envEditorSections()
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("EnvEditor-01 (%s) expected static compiled example, dynamic=%v", lang, detail.BuildCode != nil)
		}
	}
}

func TestEnvEditorDraftFollowsRowAcrossReorder(t *testing.T) {
	var d envEditorDemo
	tt := newGalleryTester(t, func() { renderEnvEditor(&d) }, 760, 600)
	tt.SetLocale("zh-Hans")
	mustClick(t, tt, "变量值 2")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("edited")
	tt.Compose("zhong", 5)
	owner := tt.TextInputState().Client
	checkComposition := func() {
		t.Helper()
		client := tt.TextInputState().Client
		if client == nil || client != owner {
			t.Fatal("missing or replaced native input client")
		}
		marked, ok := client.MarkedRange()
		if !ok || marked.Start != len("edited") || marked.End-marked.Start != len("zhong") {
			t.Fatalf("expected preedit after the draft, got %+v, marked=%t", marked, ok)
		}
		if text, _ := client.TextForRange(marked); text != "zhong" {
			t.Fatalf("unexpected preedit %q", text)
		}
	}
	checkComposition()
	next := slices.Clone(*d.Values.Peek())
	next[1], next[2] = next[2], next[1]
	d.Values.Set(new(next))
	d.Narrow.Set(true)
	tt.Frame()
	if !tt.Focused("变量值 3") {
		t.Fatal("focus did not follow the region row")
	}
	checkComposition()
	tt.Type("中")
	if got := d.values(); got[2].ID != "region" || got[2].Value != "edited中" || got[1].Value != "info" {
		t.Fatalf("composition was delivered to a different row: %+v", got)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if got := d.values()[2].Value; got != "edited" {
		t.Fatalf("lost native undo while reordering rows: %q", got)
	}
	tt.SetLocale("en")
	if !tt.HasText(envCopy("en", "Heading")) || d.values()[2].Value != "edited" {
		t.Fatal("locale switch lost the heading or caller's draft")
	}
}

func TestEnvEditorLocaleKeepsNativeUndoAndSiblingFocus(t *testing.T) {
	var d envEditorDemo
	plain := newInputExample("plain")
	builds := 0
	tt := newGalleryTester(t, func() {
		builds++
		ui.Column().Children(func() {
			renderInputExample("plain", plain)
			renderEnvEditor(&d)
		})
	}, 760, 720)
	tt.SetLocale("zh-Hans")
	before := builds
	mustClick(t, tt, "变量值 2")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("edited")
	tt.SetLocale("en")
	if !tt.HasText(envCopy("en", "Heading")) || !tt.HasText(envCopy("en", "Description")) || !tt.Focused("Variable value 2") || d.values()[1].Value != "edited" {
		t.Fatal("translating the editor lost the current value, focus or header")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if got := d.values()[1].Value; got != "eu-west" {
		t.Fatalf("translated variable lost native undo: %q", got)
	}
	mustClick(t, tt, "Project name")
	tt.Type("shared")
	tt.SetLocale("zh-Hans")
	if !tt.Focused("项目名称") || plain.Value.Get() != "shared" || !tt.HasText(envCopy("zh-Hans", "Heading")) || !tt.HasText(envCopy("zh-Hans", "Description")) {
		t.Fatal("translating the header interrupted the adjacent editor")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if plain.Value.Get() != "" || builds != before {
		t.Fatalf("sibling undo left %q, root builds changed from %d to %d", plain.Value.Get(), before, builds)
	}
}
