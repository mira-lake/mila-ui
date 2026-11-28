package picker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
)

func TestPopupSearchPreeditInDialog(t *testing.T) {
	for _, tc := range []struct {
		name   string
		key    ui.Key
		marked bool
	}{
		{"Escape", ui.KeyEscape, false},
		{"Escape after composing build", ui.KeyEscape, true},
		{"Up", ui.KeyUp, false},
		{"Down", ui.KeyDown, false},
		{"Enter", ui.KeyEnter, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dialog := true
			value, query, changes := "", "", 0
			choices := []picker.SelectOption{
				{ID: "1", Label: "Option One"}, {ID: "2", Label: "Option Two"}, {ID: "3", Label: "Option Three"},
			}
			var tt *ui.Tester
			var batch func()
			markOnKey := false
			tt = ui.NewTester(func(c *ui.Context) {
				if send := batch; send != nil {
					batch = nil
					send()
				}
				c.Root().ObserveInput(func(ev ui.InputEvent) {
					if markOnKey && ev.Kind == ui.InputKeyDown {
						// Deliver preedit after the platform filter, before the editor handles the key.
						markOnKey = false
						tt.Compose("p", 1)
					}
				})
				ui.DialogBase(c, &dialog, func(_, panel ui.Element) {
					panel.Width(260)
					picker.Select(c, &value, choices, picker.SelectOptions{
						Label: "Choice", Query: &query, PopupSearch: true, SearchPlaceholder: "Find",
						OnChange: func() { changes++ },
					})
				})
			}, 480, 420)
			pickerClickRole(t, tt, ui.RolePopUpButton, "Choice")
			tt.Type("O")
			tt.Key(0, ui.KeyDown)
			if row, ok := tt.AccessByRole(ui.RoleOption, "Option Two"); !ok || !row.Focused {
				t.Fatal("middle option did not receive the highlight")
			}
			if tc.marked {
				tt.Compose("p", 1)
			}
			batch = func() {
				if tc.marked {
					tt.Compose("", 0)
				}
				markOnKey = true
				tt.Key(0, tc.key)
				if !tc.marked {
					tt.Compose("", 0)
				}
			}
			tt.Frame()
			tt.Frame()
			row, ok := tt.AccessByRole(ui.RoleOption, "Option Two")
			if markOnKey || !dialog || !tt.Focused("Find") || !ok || !row.Focused || value != "" || query != "O" || changes != 0 {
				t.Fatalf("candidate key delivered=%t dialog=%t editing=%t middle highlighted=%t value=%q query=%q changes=%d",
					!markOnKey, dialog, tt.Focused("Find"), ok && row.Focused, value, query, changes)
			}
			// A committed query resets the highlight. The next ordinary key
			// either confirms its first match or dismisses only the picker.
			batch = func() {
				if !tc.marked {
					tt.Compose("p", 1)
				}
				tt.Type("p")
				if tc.key == ui.KeyEscape {
					tt.Key(0, ui.KeyEscape)
				} else {
					tt.Key(0, ui.KeyEnter)
				}
			}
			tt.Frame()
			tt.Frame()
			want, wantChanges := "1", 1
			if tc.key == ui.KeyEscape {
				want, wantChanges = "", 0
			}
			trigger, _ := tt.AccessByRole(ui.RolePopUpButton, "Choice")
			if !dialog || !trigger.Focused || trigger.Expanded || value != want || query != "" || changes != wantChanges {
				t.Fatalf("after commit: dialog=%t trigger=%+v value=%q query=%q changes=%d", dialog, trigger, value, query, changes)
			}
			tt.Key(0, ui.KeyEscape)
			if dialog {
				t.Fatal("dialog did not regain Escape after confirmation")
			}
		})
	}
}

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
