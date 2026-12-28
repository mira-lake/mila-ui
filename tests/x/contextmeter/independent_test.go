package contextmeter_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func TestContextUsageIndependentEstimatesDisclosureAndUpdates(t *testing.T) {
	v := ui.NewSignalFunc(contextmeter.ContextSnapshot{
		Used:                 contextmeter.ContextAmount{Known: true, Amount: 67, Text: "67"},
		Window:               contextmeter.ContextAmount{Known: true, Amount: 100, Text: "100"},
		CategoriesComparable: true,
		Categories: []contextmeter.ContextCategory{
			{ID: "tools", Name: "Tools", Value: contextmeter.ContextAmount{Known: true, Amount: 15, Text: "15", Quality: "≈"}},
			{ID: "messages", Name: "Messages", Value: contextmeter.ContextAmount{Known: true, Amount: 40, Text: "40", Quality: "≈"}},
		},
	}, nil)
	expanded := ui.NewSignal(true)
	h := testkit.New(t, func() {
		contextmeter.ContextUsage(v.Get, expanded)
	}, testkit.WithSize(340, 650), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	if !tt.HasText("67.0%") || !tt.HasText("≈ 15") || !tt.HasText("分类与总量未对齐") {
		t.Fatal("missing separate observed and estimated scopes")
	}
	if err := tt.Click("上下文"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if expanded.Peek() {
		t.Fatal("native disclosure did not close")
	}
	next := v.Peek()
	next.Used.Amount = 20
	next.Used.Text = "20"
	v.Set(next)
	tt.Frame()
	if expanded.Peek() || !tt.HasText("20.0%") {
		t.Fatal("numeric update replaced presentation state")
	}
	if err := tt.Click("上下文"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !expanded.Peek() || !tt.HasText("≈ 40") {
		t.Fatal("category values changed with observed usage")
	}
	next = v.Peek()
	next.CategoriesComparable = false
	v.Set(next)
	tt.Frame()
	if !tt.HasText("分类与总量未对齐") || !tt.HasText("≈ 40") {
		t.Fatal("incomparable estimates hidden or charted")
	}
	next = v.Peek()
	next.Used.Known = false
	v.Set(next)
	tt.Frame()
	if !tt.HasText("总量未知") || !tt.HasText("≈ 40") {
		t.Fatal("unknown total removed independent categories")
	}
}

func TestAsyncContextRing(t *testing.T) {
	var src *ui.AsyncSource[contextmeter.ContextSnapshot]
	h := testkit.New(t, func() {
		input, supply := ui.NewAsyncSource[contextmeter.ContextSnapshot]()
		src = supply
		contextmeter.ContextRing(input.Get)
	}, testkit.WithSize(80, 80), testkit.WithReduceMotion(true))
	h.Frame()
	empty := contextmeter.ContextSnapshot{Used: contextmeter.ContextAmount{Known: true}, Window: contextmeter.ContextAmount{Known: true, Amount: 100}}
	src.Resolve(empty)
	h.Frame()
	first := bytes.Clone(h.Image().Pix)
	src.Resolve(contextmeter.ContextSnapshot{})
	h.Frame()
	src.Resolve(empty)
	h.Frame()
	if !bytes.Equal(first, h.Image().Pix) {
		t.Fatal("first known empty ring differs")
	}
}

func TestAsyncWindowReserveLabel(t *testing.T) {
	var src *ui.AsyncSource[string]
	st := newWindowState(false, true)
	h := testkit.New(t, func() {
		input, supply := ui.NewAsyncSource[string]()
		src = supply
		contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{ReserveLabel: input.Get})
	}, testkit.WithSize(360, 900), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.Frame()
	src.Resolve("Reserve")
	h.Frame()
	grid := h.MustAccessByRole(ui.RoleMeter, "").Bounds
	windowGridRow(t, h.Tester, grid, 1)
}
