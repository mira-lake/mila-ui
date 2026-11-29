package input_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
)

func TestCodeInputCompositionBackspaceDoesNotClearPreviousCell(t *testing.T) {
	state := input.NewCodeInput(3)
	state.Cells[0] = "4"
	tt := ui.NewTester(func(c *ui.Context) {
		input.CodeInput(c, state, input.CodeInputOptions{Label: "Code", Uppercase: true})
	}, 200, 100)
	tt.SetLocale("en")
	if err := tt.Click("Code, digit 2"); err != nil {
		t.Fatal(err)
	}
	tt.Compose("a", 1)
	if state.Value() != "4" || !tt.Focused("Code, digit 2") {
		t.Fatal("preedit changed the committed code or focus")
	}
	tt.Key(0, ui.KeyBackspace)
	if state.Value() != "4" || !tt.Focused("Code, digit 2") {
		t.Fatalf("composition Backspace invoked empty-cell navigation: cells=%q", state.Cells)
	}
	tt.Compose("b", 1)
	tt.Type("b")
	if state.Cells[1] != "B" || !tt.Focused("Code, digit 3") {
		t.Fatalf("committed composition did not normalize and advance: cells=%q", state.Cells)
	}
}

func TestCodeInputCompositionArrowsLeavePreeditWithNativeEditor(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  ui.Key
	}{{name: "left", key: ui.KeyLeft}, {name: "right", key: ui.KeyRight}} {
		t.Run(tc.name, func(t *testing.T) {
			state := input.NewCodeInput(3)
			state.Cells[0] = "4"
			tt := ui.NewTester(func(c *ui.Context) {
				input.CodeInput(c, state, input.CodeInputOptions{Label: "Code", Uppercase: true})
			}, 200, 100)
			tt.SetLocale("en")
			if err := tt.Click("Code, digit 2"); err != nil {
				t.Fatal(err)
			}
			tt.Compose("a", 1)
			tt.Key(0, tc.key)
			if state.Value() != "4" || !tt.Focused("Code, digit 2") {
				t.Fatalf("composition arrow moved out of its cell: cells=%q", state.Cells)
			}
			tt.Type("a")
			if state.Value() != "4A" || !tt.Focused("Code, digit 3") {
				t.Fatalf("IME commit lost the code or focus: cells=%q", state.Cells)
			}
		})
	}
}

func TestCodeInputPastePreservesUnrelatedCellsAndRejectsAtomically(t *testing.T) {
	state := input.NewCodeInput(6)
	copy(state.Cells, []string{"1", "2", "3", "4", "5", "6"})
	tt := ui.NewTester(func(c *ui.Context) {
		input.CodeInput(c, state, input.CodeInputOptions{Label: "Code", Uppercase: true})
	}, 300, 100)
	tt.SetLocale("en")
	if err := tt.Click("Code, digit 3"); err != nil {
		t.Fatal(err)
	}
	tt.SetClipboard("a-b")
	tt.Command("paste")
	want := []string{"1", "2", "A", "B", "5", "6"}
	if !slices.Equal(state.Cells, want) || !tt.Focused("Code, digit 5") {
		t.Fatalf("short paste lost cells or focus: cells=%q", state.Cells)
	}
	// Focus selects the existing character for replacement, without Ctrl+A.
	tt.Type("c")
	want[4] = "C"
	if !slices.Equal(state.Cells, want) || !tt.Focused("Code, digit 6") {
		t.Fatalf("paste target was not selected for replacement: cells=%q", state.Cells)
	}
	for _, text := range []string{"ab!def", "ab界def", " -- \t"} {
		tt.SetClipboard(text)
		tt.Key(ui.Ctrl, ui.KeyV)
		if !slices.Equal(state.Cells, want) || !tt.Focused("Code, digit 6") {
			t.Fatalf("rejected paste %q changed cells or focus: cells=%q", text, state.Cells)
		}
	}
	// A full paste into a populated later slot still starts at the first cell.
	tt.SetClipboard("de-fg hi")
	tt.Command("paste")
	if state.Value() != "DEFGHI" || !tt.Focused("Code, digit 6") {
		t.Fatalf("full paste was overwritten by a native binding: cells=%q", state.Cells)
	}
	tt.Type("z")
	if state.Value() != "DEFGHZ" {
		t.Fatalf("paste into the focused final cell did not select it for replacement: cells=%q", state.Cells)
	}
}

func TestCodeInputReadonlyPreservesCopyAndSuppressesNavigation(t *testing.T) {
	state := input.NewCodeInput(3)
	copy(state.Cells, []string{"1", "2", "3"})
	readonly := false
	tt := ui.NewTester(func(c *ui.Context) {
		input.CodeInput(c, state, input.CodeInputOptions{Label: "Code", ReadOnly: readonly})
	}, 200, 100)
	tt.SetLocale("en")
	if err := tt.Click("Code, digit 2"); err != nil {
		t.Fatal(err)
	}
	readonly = true
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(ui.Ctrl, ui.KeyC)
	tt.SetClipboard("9")
	tt.Key(ui.Ctrl, ui.KeyV)
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyRight)
	tt.Type("8")
	if state.Value() != "123" || !tt.Focused("Code, digit 2") {
		t.Fatalf("read-only code changed cells or moved focus: cells=%q", state.Cells)
	}
	tt.Key(ui.Ctrl, ui.KeyC)
	if tt.Clipboard() != "2" {
		t.Fatal("read-only code lost native selection/copy")
	}
}

func TestCodeInputHorizontalKeysFollowVisualOrder(t *testing.T) {
	for _, tc := range []struct {
		name           string
		direction      ui.Direction
		next, previous ui.Key
	}{
		{"ltr", ui.LeftToRight, ui.KeyRight, ui.KeyLeft},
		{"rtl", ui.RightToLeft, ui.KeyLeft, ui.KeyRight},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := input.NewCodeInput(3)
			tt := ui.NewTester(func(c *ui.Context) {
				input.CodeInput(c, state, input.CodeInputOptions{Label: "Code"})
			}, 200, 100)
			tt.SetLocale("en")
			tt.SetDirection(tc.direction)
			if err := tt.Click("Code, digit 1"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, tc.next)
			if !tt.Focused("Code, digit 2") {
				t.Fatal("arrow did not focus the visually adjacent second cell")
			}
			tt.Key(ui.Shift, tc.next)
			if !tt.Focused("Code, digit 2") {
				t.Fatal("modified arrow invoked cross-cell navigation")
			}
			tt.Key(0, tc.previous)
			if !tt.Focused("Code, digit 1") {
				t.Fatal("reverse arrow did not return to the first cell")
			}
		})
	}
}

func TestCodeInputResizesWithinItsHandleHighWaterMark(t *testing.T) {
	state := input.NewCodeInput(5)
	var registered int
	tt := ui.NewTester(func(c *ui.Context) {
		input.CodeInput(c, state, input.CodeInputOptions{Label: "Code"})
		registered = reflect.ValueOf(c).Elem().FieldByName("rt").Elem().FieldByName("refs").Len()
	}, 390, 150)
	want := registered
	for i := range 10 {
		state.Cells = make([]string, 2+i%4)
		tt.Frame()
		if registered != want {
			t.Fatalf("resize to %d inputs registered %d handles, want %d", len(state.Cells), registered, want)
		}
	}
}

func TestCodeInputAppliesQueuedPasteToCurrentSlots(t *testing.T) {
	for _, tc := range []struct {
		name     string
		length   int
		disabled bool
		readOnly bool
		want     string
	}{
		{name: "empty", length: 0},
		{name: "shrunk", length: 3, want: "129"},
		{name: "disabled", length: 6, disabled: true, want: "123456"},
		{name: "readonly", length: 6, readOnly: true, want: "123456"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := input.NewCodeInput(6)
			copy(state.Cells, []string{"1", "2", "3", "4", "5", "6"})
			var disabled, readOnly bool
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Disabled(disabled).Children(func() {
					input.CodeInput(c, state, input.CodeInputOptions{Label: "Code", ReadOnly: readOnly})
				})
			}, 320, 120)
			tt.SetLocale("en")
			if err := tt.Click("Code, digit 6"); err != nil {
				t.Fatal(err)
			}
			tt.SetClipboard("9")
			state.Cells = state.Cells[:tc.length]
			disabled, readOnly = tc.disabled, tc.readOnly
			tt.Command("paste")
			if state.Value() != tc.want {
				t.Fatalf("paste produced %q, want %q", state.Value(), tc.want)
			}
		})
	}
}
