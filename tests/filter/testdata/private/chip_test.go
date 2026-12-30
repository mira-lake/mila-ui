package filter

import (
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func chipTester(t *testing.T, n int) (*ui.Tester, *State, []Field) {
	t.Helper()
	st := new(State)
	fs := []Field{{ID: "status", Label: "Status", Kind: Choice, Operators: []Operator{{ID: "is"}}, Options: []Option{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}}}
	cs := make([]Condition, n)
	for i := range cs {
		cs[i] = Condition{ID: strconv.Itoa(i), Field: "status", Operator: "is", Values: []string{"a"}}
	}
	app := theme.NewAppearance(theme.AppearanceOptions{ReduceMotion: true})
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		Editor(st, cs, fs, Options{OnChange: func([]Condition) {}})
	}, 1000, 840)
	tt.SetLocale("en")
	tt.Frame()
	t.Cleanup(tt.Close)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Status · A") {
		t.Fatal("chip missing focus")
	}
	return tt, st, fs
}

func TestChipRechecksFieldBeforeOpening(t *testing.T) {
	ui.TakeTurn(t)
	tt, st, fs := chipTester(t, 1)
	// A synchronized snapshot can precede disposal of the old button.
	fs[0].Kind = Text
	st.env.fieldsSnap = cloneFields(fs)
	tt.Key(0, ui.KeyDown)
	if st.Open() {
		t.Fatal("stale chip opened a non-choice field")
	}
}

func TestChipConfirmationBeforeFirstMenuPaint(t *testing.T) {
	ui.TakeTurn(t)
	tt, st, _ := chipTester(t, 1)
	tt.Key(0, ui.KeyDown)
	target := st.env.edit.Peek()
	tt.Key(0, ui.KeyEscape)
	st.env.openClickMenu(target, false)
	ui.Flush()
	if !st.Open() {
		t.Fatal("reopen failed")
	}
	tt.Key(0, ui.KeyEnter)
	if st.Open() {
		t.Fatal("confirmation before first paint was dropped")
	}
}

func TestChipMenuUpdateAllocations(t *testing.T) {
	ui.TakeTurn(t)
	measure := func(n int) float64 {
		tt, st, _ := chipTester(t, n)
		return testing.AllocsPerRun(10, func() {
			tt.Key(0, ui.KeyDown)
			if !st.Open() {
				t.Fatal("menu did not open")
			}
			tt.Key(0, ui.KeyEscape)
		})
	}
	small, large := measure(10), measure(100)
	t.Logf("allocations per toggle for 10 and 100 chips: %.0f, %.0f", small, large)
	if large > small+25 {
		t.Error("opening one menu invalidated unrelated chips")
	}
}

func TestChipSwitchStartsNewSession(t *testing.T) {
	ui.TakeTurn(t)
	tt, st, _ := chipTester(t, 2)
	tt.Key(0, ui.KeyDown)
	env := st.env
	previous, gen := env.edit.Peek(), env.menuSessionGen
	for key, buttons := range env.chips {
		if key != previous.key {
			buttons.body.Focus()
		}
	}
	tt.Key(0, ui.KeyDown)
	if !st.Open() || env.edit.Peek() == previous || env.menuSessionGen == gen {
		t.Fatal("direct switch retained old menu session")
	}
}
