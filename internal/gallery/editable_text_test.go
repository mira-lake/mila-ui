package gallery

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/editabletext"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestEditableTextHostRejectsStaleObjectRevision(t *testing.T) {
	var d editableTextDemo
	d.ensure(0, "en")
	q := editabletext.Change{ID: d.Sources[0].ID, Revision: d.Sources[0].Revision, Value: "Updated name"}
	d.Sources[0].Revision++
	if d.confirm(0, "en", q) == nil || d.Sources[0].Value == q.Value {
		t.Fatal("stale revision adopted")
	}
	q.Revision = d.Sources[0].Revision
	d.Sources[0].ID = "another-thread/title"
	if d.confirm(0, "en", q) == nil {
		t.Fatal("result retargeted to current object")
	}
	q.ID = d.Sources[1].ID
	q.Revision = d.Sources[1].Revision
	if err := d.confirm(0, "en", q); err != nil || d.Sources[1].Value != q.Value {
		t.Fatal("matching field was not adopted")
	}
	q.ID = d.Sources[0].ID
	q.Revision = d.Sources[0].Revision
	q.Value = ""
	if d.confirm(0, "en", q) == nil {
		t.Fatal("blank name accepted")
	}
	if d.confirm(1, "en", q) != nil {
		t.Fatal("empty description rejected")
	}
}

func TestEditableTextCatalogUsesBothLanguages(t *testing.T) {
	for i, id := range editableTextIDs {
		entry := editableTextCatalogEntry(i)
		if entry.ID != id {
			t.Fatal("wrong form")
		}
		for _, language := range []string{"en", "zh-Hans"} {
			if got, want := catalogText(language, entry, "purpose"), editableCopy(language, fmt.Sprintf("Purpose%d", i)); got != want {
				t.Fatalf("%s purpose: %q != %q", language, got, want)
			}
		}
	}
}

func TestEditableTextValidationCapturesRenderLocale(t *testing.T) {
	var d editableTextDemo
	tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(theme.Theme(false)); renderEditableText(c, 0, &d) }, 650, 300)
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
		original := s.EditableTexts[index].Sources[0]
		both := false
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Width(540).Children(func() {
				if both {
					c.Key("detail")
					ui.Column(c).Children(func() { renderEditableText(c, index, &s.EditableTexts[index]) })
				}
				c.Key("card")
				ui.Column(c).Children(func() { s.browserPreview(c, editableTextCatalogEntry(index)) })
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
		if s.EditablePreviews[index].Sources[0].Value != "Card-only value" || s.EditablePreviews[index].Fields[0].Editing() {
			t.Fatalf("index=%d value=%q editing=%v draft=%q error=%q texts=%v", index, s.EditablePreviews[index].Sources[0].Value, s.EditablePreviews[index].Fields[0].Editing(), s.EditablePreviews[index].Fields[0].Draft(), s.EditablePreviews[index].Fields[0].Error(), tt.Texts())
		}
		if s.EditableTexts[index].Sources[0] != original {
			t.Fatal("card edit changed the detail's business value")
		}
		both = true
		tt.Frame() // Building both must not bind one retained Handle twice.
		s.Close()
	}
}
