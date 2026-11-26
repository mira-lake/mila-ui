package picker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
)

func TestPopupSearchEnterAfterCandidateConfirmationBeforeRebuild(t *testing.T) {
	testPopupSearchEnterAfterCandidateConfirmation(t, false)
}

func TestPopupSearchEnterAfterCandidateConfirmationWithRebuild(t *testing.T) {
	testPopupSearchEnterAfterCandidateConfirmation(t, true)
}

func testPopupSearchEnterAfterCandidateConfirmation(t *testing.T, rebuildBeforeEnter bool) {
	t.Helper()
	value, query := "beta", ""
	changes := 0
	choices := []picker.SelectOption{{ID: "alpha", Label: "Alpha"}, {ID: "beta", Label: "Beta"}}
	var tt *ui.Tester
	batch := false
	builds := 0
	tt = ui.NewTester(func(c *ui.Context) {
		builds++
		picker.Select(c, &value, choices, picker.SelectOptions{
			Label: "Model", Variant: picker.SelectMinimal, Query: &query,
			PopupSearch: true, SearchPlaceholder: "Filter models",
			OnChange: func() { changes++ },
		})
		if batch {
			batch = false
			frame := builds
			c.WriteClipboardThen("", func(error) { tt.Compose("Al", 2) })
			c.WriteClipboardThen("", func(error) { tt.Key(ui.Ctrl, ui.KeyEnter) })
			c.WriteClipboardThen("", func(error) { tt.Type("Al") })
			c.WriteClipboardThen("", func(error) {
				if frame != builds {
					t.Fatal("unexpected build during candidate confirmation")
				}
				if value != "beta" || changes != 0 {
					t.Fatalf("candidate confirmation: value=%q changes=%d", value, changes)
				}
				if !rebuildBeforeEnter {
					tt.Key(0, ui.KeyEnter)
				}
			})
		}
	}, 480, 320)
	pickerClickRole(t, tt, ui.RolePopUpButton, "Model")
	if !tt.Focused("Filter models") {
		t.Fatal("search input did not receive focus")
	}
	batch = true
	tt.Frame()
	if rebuildBeforeEnter {
		if _, open := tt.AccessByRole(ui.RoleListBox, "Model"); !open || value != "beta" || query != "Al" || changes != 0 {
			t.Fatalf("candidate commit: open=%t value=%q query=%q changes=%d", open, value, query, changes)
		}
		tt.Key(0, ui.KeyEnter)
	}
	if _, open := tt.AccessByRole(ui.RoleListBox, "Model"); open || value != "alpha" || query != "" || changes != 1 {
		t.Fatalf("Enter after candidate commit: open=%t value=%q query=%q changes=%d", open, value, query, changes)
	}
}
