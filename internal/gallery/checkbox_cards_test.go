package gallery

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCheckboxCardsCatalogUsageAndStateIsolation(t *testing.T) {
	for index, id := range checkboxCardIDs {
		entry, ok := LookupCatalogID(id)
		if !ok || entry.Code == "" || entry.Doc != "docs/components/checkbox-cards.md" || navigationGroup(entry) == pendingGroup {
			t.Fatalf("incomplete registration: %+v", entry)
		}
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + entry.Code)
		tt := ui.NewTester(s.View, 1280, 1000)
		if !tt.HasText(entry.Code) {
			t.Fatal("detail route failed")
		}
		mustClick(t, tt, checkboxCardCopy("zh-Hans", "Desktop"))
		d := &s.CheckboxCards.Forms[index]
		if d.Desktop || !d.Email || !s.CheckboxCards.Previews[index].Desktop {
			t.Fatal("selection crossed detail/preview")
		}
		mustClick(t, tt, checkboxCardCopy("zh-Hans", "Email"))
		if !tt.HasText(checkboxCardCopy("zh-Hans", "None")) {
			t.Fatal("all-off result missing")
		}
		mustClick(t, tt, checkboxCardCopy("zh-Hans", "Reverse"))
		if d.Desktop || d.Email {
			t.Fatal("reordering changed values")
		}
		sourceBefore := checkboxCardCode(index, d, "en")
		d.Desktop = true
		if sourceBefore != checkboxCardCode(index, d, "en") {
			t.Fatal("value edits regenerated source")
		}
		d.Disabled = true
		d.Reduced = true
		source := checkboxCardCode(index, d, "en")
		if !strings.Contains(source, "Disabled: true") || !strings.Contains(source, "ReduceMotion: true") || !strings.Contains(source, "Checked: &model.") {
			t.Fatal("usage stale")
		}
		if index == 2 && !strings.Contains(source, "Layout: checkboxcard.List") {
			t.Fatal("list usage stale")
		}
		s.Close()
	}
}

func TestCheckboxCardsDetailRejectsInputWhenHostDisables(t *testing.T) {
	for index, id := range checkboxCardIDs {
		t.Run(id, func(t *testing.T) {
			entry, _ := LookupCatalogID(id)
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + entry.Code)
			tt := ui.NewTester(s.View, 1280, 1000)
			label := checkboxCardCopy("zh-Hans", "Desktop")
			mustClick(t, tt, label)
			d := &s.CheckboxCards.Forms[index]
			if d.Desktop || !tt.Focused(label) {
				t.Fatal("detail card did not take the edit and focus")
			}

			d.Disabled = true
			tt.Key(0, ui.KeySpace)
			card, ok := tt.AccessByRole(ui.RoleCheckBox, label)
			if !ok || !card.Disabled || card.Checked || card.Focused || d.Desktop || !d.Email {
				t.Fatalf("disabled detail accepted a stale key: desktop=%t, email=%t, access=%+v", d.Desktop, d.Email, card)
			}
			s.RestoreBrowserLocation("#components?q=" + entry.Code)
			tt.Frame()
			mustClick(t, tt, label)
			if s.CheckboxCards.Previews[index].Desktop || d.Desktop || !d.Disabled {
				t.Fatal("catalog preview did not edit its own enabled value")
			}
		})
	}
}
