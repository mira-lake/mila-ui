package picker_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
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
			dialog := ui.NewSignal(true)
			value := ui.NewSignal("")
			query := ui.NewSignal("")
			changes := 0
			choices := []picker.SelectOption{
				{ID: "1", Label: "Option One"},
				{ID: "2", Label: "Option Two"},
				{ID: "3", Label: "Option Three"},
			}
			h := testkit.New(t, func() {
				ui.DialogBase(dialog, func(_, panel ui.Element) {
					panel.Style(s.Width(260))
					picker.Select(value, choices, picker.SelectOptions{
						Label:             prop.Str("Choice"),
						Query:             query,
						PopupSearch:       true,
						SearchPlaceholder: prop.Str("Find"),
						OnChange:          func() { changes++ },
					})
				})
			}, testkit.WithSize(480, 420))

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
			h.Type("O")
			h.Key(0, ui.KeyDown)
			if row, ok := h.AccessByRole(ui.RoleListItem, "Option Two"); !ok || !row.Focused {
				t.Fatalf("middle option did not receive the highlight: %+v", row)
			}
			h.Compose("p", 1)
			if tc.marked {
				h.Frame()
			}
			h.Key(0, tc.key)
			if !tc.marked {
				h.Compose("", 0)
			}
			h.Frame()
			row, ok := h.AccessByRole(ui.RoleListItem, "Option Two")
			if !dialog.Peek() || !h.Focused("Find") || !ok || !row.Focused || value.Peek() != "" || query.Peek() != "O" || changes != 0 {
				t.Fatalf("preedit key leaked: dialog=%t editing=%t middle highlighted=%t value=%q query=%q changes=%d",
					dialog.Peek(), h.Focused("Find"), ok && row.Focused, value.Peek(), query.Peek(), changes)
			}
			if !tc.marked {
				h.Compose("p", 1)
			}
			h.Type("p")
			if tc.key == ui.KeyEscape {
				h.Key(0, ui.KeyEscape)
			} else {
				h.Key(0, ui.KeyEnter)
			}
			h.Frame()
			want, wantChanges := "1", 1
			if tc.key == ui.KeyEscape {
				want, wantChanges = "", 0
			}
			trigger, _ := h.AccessByRole(ui.RolePopUpButton, "Choice")
			if !dialog.Peek() || !trigger.Focused || trigger.Expanded || value.Peek() != want || query.Peek() != "" || changes != wantChanges {
				t.Fatalf("after commit: dialog=%t trigger=%+v value=%q query=%q changes=%d", dialog.Peek(), trigger, value.Peek(), query.Peek(), changes)
			}
			h.Key(0, ui.KeyEscape)
			if dialog.Peek() {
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
	value := ui.NewSignal("beta")
	query := ui.NewSignal("")
	changes := 0
	choices := []picker.SelectOption{{ID: "alpha", Label: "Alpha"}, {ID: "beta", Label: "Beta"}}
	h := testkit.New(t, func() {
		picker.Select(value, choices, picker.SelectOptions{
			Label:             prop.Str("Model"),
			Variant:           picker.SelectMinimal,
			Query:             query,
			PopupSearch:       true,
			SearchPlaceholder: prop.Str("Filter models"),
			OnChange:          func() { changes++ },
		})
	}, testkit.WithSize(480, 320))

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Model")
	if !h.Focused("Filter models") {
		t.Fatal("search input did not receive focus")
	}
	h.Compose("Al", 2)
	h.Key(ui.Ctrl, ui.KeyEnter)
	h.Type("Al")
	if value.Peek() != "beta" || changes != 0 {
		t.Fatalf("candidate confirmation: value=%q changes=%d", value.Peek(), changes)
	}
	if rebuildBeforeEnter {
		h.Frame()
		if _, open := h.AccessByRole(ui.RoleList, "Model"); !open || value.Peek() != "beta" || query.Peek() != "Al" || changes != 0 {
			t.Fatalf("candidate commit: open=%t value=%q query=%q changes=%d", open, value.Peek(), query.Peek(), changes)
		}
	}
	h.Key(0, ui.KeyEnter)
	if _, open := h.AccessByRole(ui.RoleList, "Model"); open || value.Peek() != "alpha" || query.Peek() != "" || changes != 1 {
		t.Fatalf("Enter after candidate commit: open=%t value=%q query=%q changes=%d", open, value.Peek(), query.Peek(), changes)
	}
}

func TestPopupSearchCapturePhaseIMEGuard(t *testing.T) {
	for _, tc := range []struct {
		name  string
		key   ui.Key
		frame bool
	}{
		{"Enter", ui.KeyEnter, false},
		{"Enter after frame", ui.KeyEnter, true},
		{"Escape", ui.KeyEscape, false},
		{"Escape after frame", ui.KeyEscape, true},
		{"Down", ui.KeyDown, false},
		{"Up", ui.KeyUp, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal("")
			query := ui.NewSignal("")
			changes := 0
			var winCtx *ui.Context
			choices := []picker.SelectOption{
				{ID: "1", Label: "Option One"},
				{ID: "2", Label: "Option Two"},
				{ID: "3", Label: "Option Three"},
			}
			h := testkit.New(t, func() {
				winCtx = ui.Current()
				ui.Column().Children(func() {
					picker.Select(value, choices, picker.SelectOptions{
						Label:             prop.Str("Choice"),
						Query:             query,
						PopupSearch:       true,
						SearchPlaceholder: prop.Str("Find"),
						OnChange:          func() { changes++ },
					})
				})
			}, testkit.WithSize(480, 380))
			_ = ui.Untrack(winCtx.KeysDown)

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
			h.Type("O")
			h.Key(0, ui.KeyDown)
			if row, ok := h.AccessByRole(ui.RoleListItem, "Option Two"); !ok || !row.Focused {
				t.Fatalf("middle option did not receive highlight: %+v", row)
			}

			// Direct KeyPress during active composition bypasses Tester.Key's
			// preedit filter so the key genuinely enters the engine and the
			// component's own IME guards; winCtx.KeyDown proves arrival.
			h.Compose("p", 1)
			if tc.frame {
				h.Frame()
			}
			h.KeyPress(0, tc.key)
			if !ui.Untrack(func() bool { return winCtx.KeyDown(tc.key) }) {
				t.Fatalf("key %v did not enter engine during active composition", tc.key)
			}
			h.KeyRelease(0, tc.key)
			if ui.Untrack(func() bool { return winCtx.KeyDown(tc.key) }) {
				t.Fatalf("key %v remained down after KeyRelease", tc.key)
			}
			h.Frame()
			if row, ok := h.AccessByRole(ui.RoleListItem, "Option Two"); !ok || !row.Focused || !h.Focused("Find") || value.Peek() != "" || query.Peek() != "O" || changes != 0 {
				t.Fatalf("active-preedit %s leaked: focused=%t row=%+v value=%q query=%q changes=%d", tc.name, h.Focused("Find"), row, value.Peek(), query.Peek(), changes)
			}

			// Commit preedit and verify the very first key after commit works normally.
			h.Type("p")
			switch tc.key {
			case ui.KeyEscape:
				h.KeyPress(0, ui.KeyEscape)
				h.KeyRelease(0, ui.KeyEscape)
				h.Frame()
				if trigger, ok := h.AccessByRole(ui.RolePopUpButton, "Choice"); !ok || trigger.Expanded || value.Peek() != "" || changes != 0 {
					t.Fatalf("first Escape after commit failed: trigger=%+v value=%q changes=%d", trigger, value.Peek(), changes)
				}
			case ui.KeyDown:
				h.KeyPress(0, ui.KeyDown)
				h.KeyRelease(0, ui.KeyDown)
				h.Frame()
				if row, ok := h.AccessByRole(ui.RoleListItem, "Option Two"); !ok || !row.Focused {
					t.Fatalf("first Down after commit did not advance highlight: %+v", row)
				}
			case ui.KeyUp:
				h.KeyPress(0, ui.KeyDown)
				h.KeyRelease(0, ui.KeyDown)
				h.KeyPress(0, ui.KeyUp)
				h.KeyRelease(0, ui.KeyUp)
				h.Frame()
				if row, ok := h.AccessByRole(ui.RoleListItem, "Option One"); !ok || !row.Focused {
					t.Fatalf("first Up after commit did not return highlight: %+v", row)
				}
			case ui.KeyEnter:
				h.KeyPress(0, ui.KeyEnter)
				h.KeyRelease(0, ui.KeyEnter)
				h.Frame()
				if trigger, ok := h.AccessByRole(ui.RolePopUpButton, "Choice"); !ok || trigger.Expanded || value.Peek() != "1" || changes != 1 {
					t.Fatalf("first Enter after commit failed: trigger=%+v value=%q changes=%d", trigger, value.Peek(), changes)
				}
			}
		})
	}
}
