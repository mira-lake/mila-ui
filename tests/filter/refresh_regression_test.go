package filter_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filter"
)

func TestClickMenuReanchorKeepsNavigatedChoice(t *testing.T) {
	var st filter.State
	fs := []filter.Field{{
		ID: "f", Label: "Status", Kind: filter.Choice,
		Operators: []filter.Operator{{ID: "eq"}},
		Options:   []filter.Option{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}},
	}}
	width := ui.NewSignal[float32](600)
	v := ui.NewSignalFunc([]filter.Condition{{
		ID: "c", Field: "f", Operator: "eq", Values: []string{"a"},
	}}, nil)
	calls := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(width)).Children(func() {
			filter.Editor(&st, v, fs, filter.Options{
				OnChange: func(next []filter.Condition) {
					calls++
					v.Set(next)
				},
			})
		})
	}, testkit.WithSize(900, 550), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	h.MustFocus("Add filter")
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyRight)
	h.Key(0, ui.KeyEnd)

	width.Set(320)
	h.SettleFrames(3)
	if !st.Open() || calls != 0 {
		t.Fatal("resize changed menu or emitted")
	}

	h.Key(0, ui.KeyEnter)
	got := v.Peek()
	if calls != 1 || len(got) != 1 || got[0].ID != "c" ||
		len(got[0].Values) != 1 || got[0].Values[0] != "b" {
		t.Fatalf("calls=%d got=%+v, want b", calls, got)
	}
}
