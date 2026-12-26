package codeinput_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeinput"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCodeInputCompositionBackspaceDoesNotClearPreviousCell(t *testing.T) {
	state := codeinput.NewState(3)
	state.SetCell(0, "4")
	h := testkit.New(t, func() {
		codeinput.Input(state, codeinput.Options{Label: prop.Str("Code"), Uppercase: true})
	}, testkit.WithSize(200, 100))
	h.SetLocale("en")
	if err := h.Click("Code, digit 2"); err != nil {
		t.Fatal(err)
	}
	h.Compose("a", 1)
	if state.Value() != "4" || !h.Focused("Code, digit 2") {
		t.Fatal("preedit changed the committed code or focus")
	}
	h.Key(0, ui.KeyBackspace)
	if state.Value() != "4" || !h.Focused("Code, digit 2") {
		t.Fatalf("composition Backspace invoked empty-cell navigation: cells=%q", state.Cells())
	}
	h.Compose("b", 1)
	h.Type("b")
	if state.Cell(1) != "B" || !h.Focused("Code, digit 3") {
		t.Fatalf("committed composition did not normalize and advance: cells=%q", state.Cells())
	}
}

func TestCodeInputCompositionArrowsLeavePreeditWithNativeEditor(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  ui.Key
	}{{name: "left", key: ui.KeyLeft}, {name: "right", key: ui.KeyRight}} {
		t.Run(tc.name, func(t *testing.T) {
			state := codeinput.NewState(3)
			state.SetCell(0, "4")
			h := testkit.New(t, func() {
				codeinput.Input(state, codeinput.Options{Label: prop.Str("Code"), Uppercase: true})
			}, testkit.WithSize(200, 100))
			h.SetLocale("en")
			if err := h.Click("Code, digit 2"); err != nil {
				t.Fatal(err)
			}
			h.Compose("a", 1)
			h.Key(0, tc.key)
			if state.Value() != "4" || !h.Focused("Code, digit 2") {
				t.Fatalf("composition arrow moved out of its cell: cells=%q", state.Cells())
			}
			h.Type("a")
			if state.Value() != "4A" || !h.Focused("Code, digit 3") {
				t.Fatalf("IME commit lost the code or focus: cells=%q", state.Cells())
			}
		})
	}
}

func TestCodeInputPastePreservesUnrelatedCellsAndRejectsAtomically(t *testing.T) {
	state := codeinput.NewState(6)
	state.SetCells([]string{"1", "2", "3", "4", "5", "6"})
	h := testkit.New(t, func() {
		codeinput.Input(state, codeinput.Options{Label: prop.Str("Code"), Uppercase: true})
	}, testkit.WithSize(300, 100))
	h.SetLocale("en")
	if err := h.Click("Code, digit 3"); err != nil {
		t.Fatal(err)
	}
	h.SetClipboard("a-b")
	h.Command("paste")
	want := []string{"1", "2", "A", "B", "5", "6"}
	if !slices.Equal(state.Cells(), want) || !h.Focused("Code, digit 5") {
		t.Fatalf("short paste lost cells or focus: cells=%q", state.Cells())
	}
	// Focus selects the existing character for replacement, without Ctrl+A.
	h.Type("c")
	want[4] = "C"
	if !slices.Equal(state.Cells(), want) || !h.Focused("Code, digit 6") {
		t.Fatalf("paste target was not selected for replacement: cells=%q", state.Cells())
	}
	for _, text := range []string{"ab!def", "ab界def", " -- \t"} {
		h.SetClipboard(text)
		h.Key(ui.Ctrl, ui.KeyV)
		if !slices.Equal(state.Cells(), want) || !h.Focused("Code, digit 6") {
			t.Fatalf("rejected paste %q changed cells or focus: cells=%q", text, state.Cells())
		}
	}
	// A full paste into a populated later slot still starts at the first cell.
	h.SetClipboard("de-fg hi")
	h.Command("paste")
	if state.Value() != "DEFGHI" || !h.Focused("Code, digit 6") {
		t.Fatalf("full paste was overwritten by a native binding: cells=%q", state.Cells())
	}
	h.Type("z")
	if state.Value() != "DEFGHZ" {
		t.Fatalf("paste into the focused final cell did not select it for replacement: cells=%q", state.Cells())
	}
}

func TestCodeInputReadonlyPreservesCopyAndSuppressesNavigation(t *testing.T) {
	state := codeinput.NewState(3)
	state.SetCells([]string{"1", "2", "3"})
	readonly := ui.NewSignal(false)
	h := testkit.New(t, func() {
		codeinput.Input(state, codeinput.Options{Label: prop.Str("Code"), ReadOnly: readonly.Get})
	}, testkit.WithSize(200, 100))
	h.SetLocale("en")
	if err := h.Click("Code, digit 2"); err != nil {
		t.Fatal(err)
	}
	readonly.Set(true)
	h.Frame()
	h.Key(ui.Ctrl, ui.KeyA)
	h.Key(ui.Ctrl, ui.KeyC)
	h.SetClipboard("9")
	h.Key(ui.Ctrl, ui.KeyV)
	h.Key(0, ui.KeyBackspace)
	h.Key(0, ui.KeyLeft)
	h.Key(0, ui.KeyRight)
	h.Type("8")
	if state.Value() != "123" || !h.Focused("Code, digit 2") {
		t.Fatalf("read-only code changed cells or moved focus: cells=%q", state.Cells())
	}
	h.Key(ui.Ctrl, ui.KeyC)
	if h.Clipboard() != "2" {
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
			state := codeinput.NewState(3)
			h := testkit.New(t, func() {
				codeinput.Input(state, codeinput.Options{Label: prop.Str("Code")})
			}, testkit.WithSize(200, 100))
			h.SetLocale("en")
			h.SetDirection(tc.direction)
			if err := h.Click("Code, digit 1"); err != nil {
				t.Fatal(err)
			}
			h.Key(0, tc.next)
			if !h.Focused("Code, digit 2") {
				t.Fatal("arrow did not focus the visually adjacent second cell")
			}
			h.Key(ui.Shift, tc.next)
			if !h.Focused("Code, digit 2") {
				t.Fatal("modified arrow invoked cross-cell navigation")
			}
			h.Key(0, tc.previous)
			if !h.Focused("Code, digit 1") {
				t.Fatal("reverse arrow did not return to the first cell")
			}
		})
	}
}

func TestCodeInputResizesCleanlyWithoutLeakingCells(t *testing.T) {
	state := codeinput.NewState(5)
	h := testkit.New(t, func() {
		codeinput.Input(state, codeinput.Options{Label: prop.Str("Code")})
	}, testkit.WithSize(390, 150))
	h.SetLocale("en")
	for i := range 10 {
		wantLen := 2 + i%4
		state.Resize(wantLen)
		h.Frame()
		count := 0
		for _, info := range h.AccessAll() {
			if info.Role == ui.RoleTextField {
				count++
			}
		}
		if count != wantLen {
			t.Fatalf("resize to %d rendered %d text fields, want %d", wantLen, count, wantLen)
		}
	}
}

func TestCodeInputAppliesPasteToCurrentSlots(t *testing.T) {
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
			state := codeinput.NewState(6)
			state.SetCells([]string{"1", "2", "3", "4", "5", "6"})
			disabled := ui.NewSignal(false)
			readOnly := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Disabled(disabled).Children(func() {
					codeinput.Input(state, codeinput.Options{Label: prop.Str("Code"), ReadOnly: readOnly.Get})
				})
			}, testkit.WithSize(320, 120))
			h.SetLocale("en")
			if err := h.Click("Code, digit 6"); err != nil {
				t.Fatal(err)
			}
			h.SetClipboard("9")
			state.Resize(tc.length)
			disabled.Set(tc.disabled)
			readOnly.Set(tc.readOnly)
			h.Frame()
			if tc.length > 0 && !tc.disabled && !tc.readOnly {
				if err := h.Click("Code, digit 3"); err != nil {
					t.Fatal(err)
				}
			}
			h.Command("paste")
			if state.Value() != tc.want {
				t.Fatalf("paste produced %q, want %q", state.Value(), tc.want)
			}
		})
	}
}

func TestCodeFinalCellMultiCharacterCommit(t *testing.T) {
	for _, tc := range []struct {
		name       string
		key        ui.Key
		text, want string
	}{
		{"selected", ui.KeyA, "7123", "7123"},
		{"selectedSuffix", ui.KeyA, "1237", "1237"},
		{"clipboardCRLF", ui.KeyV, "1237\r\n", "1237"},
		{"selectedCRLF", ui.KeyA, "1237\r\n", "1237"},
		{"prependCRLF", ui.KeyHome, "123\r\n", "4821"},
		{"prepend", ui.KeyHome, "123", "4821"},
		{"prependMatchingPrefix", ui.KeyHome, "7123", "7123"},
		{"append", ui.KeyEnd, "123", "4821"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := codeinput.NewState(4)
			state.SetCells([]string{"4", "8", "2", "7"})
			h := testkit.New(t, func() { codeinput.Input(state, codeinput.Options{Label: prop.Str("Code")}) }, testkit.WithSize(300, 100))
			h.SetLocale("en")
			if err := h.Click("Code, digit 4"); err != nil {
				t.Fatal(err)
			}
			if tc.key == ui.KeyV {
				h.SetClipboard(tc.text)
				h.Command("paste")
			} else {
				var mods ui.Modifiers
				if tc.key == ui.KeyA {
					mods = ui.Ctrl
				}
				h.Key(mods, tc.key)
				h.Type(tc.text)
			}
			if state.Value() != tc.want {
				t.Fatalf("got %q want %q", state.Value(), tc.want)
			}
		})
	}
}

func TestCodeFinalCellBatchedText(t *testing.T) {
	for _, tc := range []struct {
		name                string
		prepend             bool
		first, second, want string
	}{
		{"replacePrefix", false, "71", "23", "7123"},
		{"replaceSuffix", false, "12", "37", "1237"},
		{"prepend", true, "7", "123", "7123"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := codeinput.NewState(4)
			state.SetCells([]string{"4", "8", "2", "7"})
			var h *testkit.Harness
			pending := false
			h = testkit.New(t, func() {
				// Deliver the second event before posted normalization, even
				// when the first input leaves the accepted digit unchanged.
				c := ui.Current()
				codeinput.Input(state, codeinput.Options{Label: prop.Str("Code")}).ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputText && pending {
						pending = false
						c.Post(func() { h.Type(tc.second) })
					}
				})
			}, testkit.WithSize(300, 100))
			h.SetLocale("en")
			if err := h.Click("Code, digit 4"); err != nil {
				t.Fatal(err)
			}
			if tc.prepend {
				h.Key(0, ui.KeyHome)
			} else {
				h.Key(ui.Ctrl, ui.KeyA)
			}
			pending = true
			h.Type(tc.first)
			h.Frame()
			if pending || state.Value() != tc.want {
				t.Fatalf("got %q want %q (second pending=%v)", state.Value(), tc.want, pending)
			}
		})
	}
}
