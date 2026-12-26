package codeinput_test

import (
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
