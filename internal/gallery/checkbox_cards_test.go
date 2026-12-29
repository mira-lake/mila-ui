package gallery

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCheckboxCardsCatalogUsageAndStateIsolation(t *testing.T) {
	for index, id := range checkboxCardIDs {
		entry, ok := lookupCatalogKeyForTest(id)
		if !ok || entry.Code == "" || entry.Topic != "checkbox-cards" || navigationGroup(entry) == pendingGroup {
			t.Fatalf("incomplete registration: %+v", entry)
		}
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + entry.Code)
		tt := newGalleryTester(t, s.View, 1280, 1000)
		if !tt.HasText(entry.Code) {
			t.Fatal("detail route failed")
		}
		mustClick(t, tt, checkboxCardCopy("zh-Hans", "Desktop"))
		d := &s.CheckboxCards.Forms[index]
		if d.Desktop.Peek() || !d.Email.Peek() || !s.CheckboxCards.Previews[index].Desktop.Peek() {
			t.Fatal("selection crossed detail/preview")
		}
		mustClick(t, tt, checkboxCardCopy("zh-Hans", "Email"))
		if !tt.HasText(checkboxCardCopy("zh-Hans", "None")) {
			t.Fatal("all-off result missing")
		}
		mustClick(t, tt, checkboxCardCopy("zh-Hans", "Reverse"))
		if d.Desktop.Peek() || d.Email.Peek() {
			t.Fatal("reordering changed values")
		}
		want := compiledExample(checkboxCardCodes[index])
		detail := s.checkboxCardSections(index)
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("%s expected static compiled example, dynamic=%v", entry.Code, detail.BuildCode != nil)
		}
		d.Desktop.Set(true)
		d.Disabled.Set(true)
		d.Reduced.Set(true)
		tt.Frame()
		if card, ok := tt.AccessByRole(ui.RoleCheckBox, checkboxCardCopy("zh-Hans", "Desktop")); !ok || !card.Disabled {
			t.Fatalf("%s live preview did not respond to Disabled setting: ok=%v card=%+v", entry.Code, ok, card)
		}
		if got := s.checkboxCardSections(index).resolveCode(); got != want {
			t.Fatalf("%s compiled snippet changed after settings toggle", entry.Code)
		}
		s.locale = "en"
		tt.SetLocale("en")
		tt.Frame()
		if got := s.checkboxCardSections(index).resolveCode(); got != want {
			t.Fatalf("%s compiled snippet changed under English locale", entry.Code)
		}
		if !strings.Contains(want, "model.Desktop") || !strings.Contains(want, "model.Email") || !strings.Contains(want, "model.Mobile") {
			t.Fatal("compiled usage missing signal binding")
		}
		if index == 2 && !strings.Contains(want, "Layout: checkboxcard.List") {
			t.Fatal("list usage missing list layout")
		}
		tt.Close()
		s.Close()
	}
}

func TestCheckboxCardsDetailRejectsInputWhenHostDisables(t *testing.T) {
	for index, id := range checkboxCardIDs {
		t.Run(id, func(t *testing.T) {
			entry, _ := lookupCatalogKeyForTest(id)
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + entry.Code)
			tt := newGalleryTester(t, s.View, 1280, 1000)
			label := checkboxCardCopy("zh-Hans", "Desktop")
			mustClick(t, tt, label)
			d := &s.CheckboxCards.Forms[index]
			if d.Desktop.Peek() || !tt.Focused(label) {
				t.Fatal("detail card did not take the edit and focus")
			}

			d.Disabled.Set(true)
			tt.Key(0, ui.KeySpace)
			card, ok := tt.AccessByRole(ui.RoleCheckBox, label)
			if !ok || !card.Disabled || card.Checked || card.Focused || d.Desktop.Peek() || !d.Email.Peek() {
				t.Fatalf("disabled detail accepted a stale key: desktop=%t, email=%t, access=%+v", d.Desktop.Peek(), d.Email.Peek(), card)
			}
			s.RestoreBrowserLocation("#components?q=" + entry.Code)
			tt.Frame()
			mustClick(t, tt, label)
			if s.CheckboxCards.Previews[index].Desktop.Peek() || d.Desktop.Peek() || !d.Disabled.Peek() {
				t.Fatal("catalog preview did not edit its own enabled value")
			}
		})
	}
}
