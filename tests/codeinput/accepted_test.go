package codeinput_test

import (
	"runtime"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/codeinput"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCodePublishesAcceptedCells(t *testing.T) {
	st := codeinput.NewState(4)
	st.SetCells([]string{"1", "", "3", "4"})
	ro := ui.NewSignal(false)
	f := newCompositionTest(t, "Code, digit 2", func() {
		codeinput.Input(st, codeinput.Options{Label: prop.Str("Code"), ReadOnly: ro.Get})
		ui.Watch(st.Complete, func(full, _ bool) {
			if full {
				t.Errorf("observed invalid code %q", st.Value())
				ro.Set(true)
			}
		})
	})
	f.Type("x")
	if st.Value() != "134" {
		t.Fatal(st.Cells())
	}
}

func TestOccupiedCellInput(t *testing.T) {
	for _, mode := range []string{"click", "home", "end", "same", "multi"} {
		t.Run(mode, func(t *testing.T) {
			st := codeinput.NewState(4)
			st.SetCells([]string{"1", "2", "3", "4"})
			f := newCompositionTest(t, "Code, digit 2", func() { codeinput.Input(st, codeinput.Options{Label: prop.Str("Code")}) })
			text, want, focus := "9", "1934", "Code, digit 3"
			switch mode {
			case "home":
				f.Key(0, ui.KeyHome)
			case "end":
				f.Key(0, ui.KeyEnd)
			case "click":
				f.MustClick("Code, digit 2")
			case "same":
				text, want = "2", "1234"
			case "multi":
				f.Key(0, ui.KeyEnd)
				text, want, focus = "98", "1984", "Code, digit 4"
			}
			f.Type(text)
			if st.Value() != want || !f.Focused(focus) {
				t.Fatalf("got %q, want %q with focus on %s", st.Value(), want, focus)
			}
		})
	}
}

func BenchmarkCodeRead(b *testing.B) {
	st := codeinput.NewState(6)
	st.SetCells([]string{"1", "2", "3", "4", "5", "6"})
	b.Run("Complete", func(b *testing.B) {
		for b.Loop() {
			st.Complete()
		}
	})
	b.Run("Value", func(b *testing.B) {
		for b.Loop() {
			st.Value()
		}
	})
}

func TestCodeHistoryUpdatesAcceptedValue(t *testing.T) {
	st := codeinput.NewState(4)
	f := newCompositionTest(t, "Code, digit 1", func() { codeinput.Input(st, codeinput.Options{Label: prop.Str("Code")}) })
	f.Type("4")
	f.MustClick("Code, digit 1")
	f.Key(ui.Ctrl, ui.KeyZ)
	if st.Value() != "" || !f.Focused("Code, digit 1") {
		t.Fatalf("after undo got %q", st.Value())
	}
	f.Key(ui.Ctrl|ui.Shift, ui.KeyZ)
	if st.Value() != "4" || !f.Focused("Code, digit 1") {
		t.Fatalf("after redo got %q", st.Value())
	}
}

func TestOccupiedCellRejectsInvalidInsertion(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyHome, ui.KeyEnd} {
		for _, text := range []string{"x", " ", "-"} {
			st := codeinput.NewState(4)
			st.SetCells([]string{"1", "2", "3", "4"})
			f := newCompositionTest(t, "Code, digit 2", func() { codeinput.Input(st, codeinput.Options{Label: prop.Str("Code")}) })
			f.Key(0, key)
			f.Type(text)
			if st.Value() != "1234" || !f.Focused("Code, digit 2") {
				t.Errorf("key %v then %q: got %q", key, text, st.Value())
			}
		}
	}
}

// A sibling row observes the cell at the same owner depth as the input,
// so a host write can land between the accepted and draft watchers.
func watchFirstCell(st *codeinput.State, change func(string)) {
	ui.For[int, int](func() []int { return []int{0} }, func(i int) int { return i }, func(i int) {
		ui.Watch(func() string { return st.Cell(i) }, func(value, _ string) { change(value) })
	})
}

func TestCodeNormalizesBeforeHostReaction(t *testing.T) {
	for _, mode := range []string{"same", "resize", "type", "typeFromParent", "repeat"} {
		t.Run(mode, func(t *testing.T) {
			st := codeinput.NewState(4)
			st.SetCells([]string{"1", "2", "3", "4"})
			var f *compositionTest
			f = newCompositionTest(t, "Code, digit 1", func() {
				codeinput.Input(st, codeinput.Options{Label: prop.Str("Code"), Uppercase: true})
				react := func(value string) {
					if value != "A" {
						return
					}
					switch mode {
					case "same":
						st.SetCell(0, value)
					case "resize":
						st.Resize(4)
					case "repeat":
						f.Type("a")
					default:
						f.Type("8")
					}
				}
				if mode == "typeFromParent" || mode == "repeat" {
					ui.Watch(func() string { return st.Cell(0) }, func(value, _ string) { react(value) })
				} else {
					watchFirstCell(st, react)
				}
			})
			f.Key(0, ui.KeyEnd)
			f.Type("a")
			f.Frame()
			want := "A234"
			if mode == "type" || mode == "typeFromParent" {
				want = "8234"
			}
			if mode == "repeat" {
				if !f.Focused("Code, digit 2") {
					t.Error("repeat did not advance")
				}
				st.SetCell(0, "Z")
				f.Frame()
				want = "Z234"
			}
			visible := f.MustAccessByRole(ui.RoleTextField, "Code, digit 1").Value
			if st.Value() != want || visible != want[:1] {
				t.Fatalf("got code %q and first field %q, want %q", st.Value(), visible, want)
			}
		})
	}
}

func TestHostCellRewriteIsNotHistory(t *testing.T) {
	for _, replacement := range []string{"AB", "12"} {
		t.Run(replacement, func(t *testing.T) {
			st := codeinput.NewState(4)
			var c *ui.Context
			var rewritten bool
			f := newCompositionTest(t, "Code, digit 1", func() {
				c = ui.Current()
				codeinput.Input(st, codeinput.Options{Label: prop.Str("Code")})
				watchFirstCell(st, func(value string) {
					if value == "1" && !rewritten {
						rewritten = true
						st.SetCell(0, replacement)
					}
				})
			})
			c.Post(func() { st.SetCell(0, "1") })
			f.Frame()
			f.Frame()
			if st.Cell(0) != replacement || st.Cell(1) != "" {
				t.Fatalf("host rewrite to %q yielded %q", replacement, st.Cells())
			}
		})
	}
}

func TestCodeHistoryCommandsRetainFocus(t *testing.T) {
	st := codeinput.NewState(4)
	f := newCompositionTest(t, "Code, digit 1", func() { codeinput.Input(st, codeinput.Options{Label: prop.Str("Code")}) })
	f.Type("4")
	f.MustClick("Code, digit 1")
	if !f.Command("undo") || st.Value() != "" || !f.Focused("Code, digit 1") {
		t.Fatalf("after undo got %q", st.Value())
	}
	if !f.Command("redo") || st.Value() != "4" || !f.Focused("Code, digit 1") {
		t.Fatalf("after redo got %q", st.Value())
	}
}

func TestCodeHistoryMenuAndEmptyUndo(t *testing.T) {
	st := codeinput.NewState(4)
	f := newCompositionTest(t, "Code, digit 1", func() { codeinput.Input(st, codeinput.Options{Label: prop.Str("Code")}) })
	f.Key(ui.Cmd, ui.KeyZ)
	f.Type("4")
	if st.Value() != "4" || !f.Focused("Code, digit 2") {
		t.Fatalf("input after empty undo: %q", st.Value())
	}
	f.MustClick("Code, digit 1")
	f.Key(ui.Cmd, ui.KeyA)
	f.Type("5")
	f.MustClick("Code, digit 1")
	if err := f.RightClick("Code, digit 1"); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		if err := f.ChooseMenuItem("Undo"); err != nil {
			t.Fatal(err)
		}
	} else {
		// On platforms without Undo in the text menu, invoke the Edit command.
		f.CloseMenu()
		if !f.Command("undo") {
			t.Fatal("missing undo")
		}
	}
	f.SettleFrames(2)
	if st.Value() != "4" || !f.Focused("Code, digit 1") {
		t.Fatalf("menu undo: %q", st.Value())
	}
}

func TestCodeTextClientInputAdvancesFocus(t *testing.T) {
	st := codeinput.NewState(4)
	f := newCompositionTest(t, "Code, digit 1", func() { codeinput.Input(st, codeinput.Options{Label: prop.Str("Code")}) })
	f.TextInputState().Client.ReplaceText(nil, "4")
	f.SettleFrames(2)
	if st.Value() != "4" || !f.Focused("Code, digit 2") {
		t.Fatalf("replacement: %q", st.Value())
	}
}

func TestCodeUnmarkWithoutTextKeepsFocus(t *testing.T) {
	st := codeinput.NewState(4)
	f := newCompositionTest(t, "Code, digit 1", func() { codeinput.Input(st, codeinput.Options{Label: prop.Str("Code")}) })
	f.Compose("4", 1)
	f.TextInputState().Client.UnmarkText()
	f.SettleFrames(2)
	if st.Value() != "4" || !f.Focused("Code, digit 1") {
		t.Fatalf("unmark: %q, focused=%v", st.Value(), f.Focused("Code, digit 1"))
	}
}

func TestCodeReadOnlyCancelsComposition(t *testing.T) {
	st := codeinput.NewState(4)
	ro := ui.NewSignal(false)
	f := newCompositionTest(t, "Code, digit 1", func() {
		codeinput.Input(st, codeinput.Options{Label: prop.Str("Code"), ReadOnly: ro.Get})
	})
	f.Compose("4", 1)
	ro.Set(true)
	f.Frame()
	ro.Set(false)
	f.Frame()
	f.MustClick("Code, digit 2")
	f.SettleFrames(2)
	if st.Value() != "" {
		t.Fatalf("retired composition committed %q", st.Value())
	}
}
