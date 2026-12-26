package contextmeter_test

import (
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func TestContextUsageReservationRoundingAtWindow(t *testing.T) {
	for _, advanced := range []bool{false, true} {
		name := "panel"
		if advanced {
			name = "shared-window-budget"
		}
		t.Run(name, func(t *testing.T) {
			initBuf := contextmeter.ContextAmount{Known: true, Amount: .2, Text: "0.2"}
			v := contextmeter.ContextSnapshot{
				Used:      contextmeter.ContextAmount{Known: true, Amount: .1, Text: "0.1"},
				Window:    contextmeter.ContextAmount{Known: true, Amount: .3, Text: "0.3"},
				Remaining: contextmeter.ContextAmount{Known: true},
				Buffer:    &initBuf,
			}
			buf := ui.NewSignal(initBuf)
			st := contextmeter.NewContextCapacityState(v)
			readSnap := func() contextmeter.ContextSnapshot {
				snap := v
				b := buf.Get()
				snap.Buffer = &b
				return snap
			}
			h := testkit.New(t, func() {
				if advanced {
					contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{})
				} else {
					contextmeter.ContextUsage(readSnap, nil)
				}
			}, testkit.WithSize(360, 600), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
			if tt.HasText("留白不代表实际余量") {
				t.Fatal("rounding in a complete used/reserved partition made its budget unknown")
			}
			if _, ok := tt.AccessByRole(ui.RoleToggleButton, "预留缓冲, 0.2, 66.7%"); !ok && !advanced {
				t.Fatal("known reservation was omitted from native inspection")
			}
			nextBuf := contextmeter.ContextAmount{Known: true, Amount: .21, Text: "0.21"}
			if advanced {
				updateState(t, st, func(s *contextmeter.ContextSnapshot) { s.Buffer = &nextBuf })
			} else {
				buf.Set(nextBuf)
			}
			tt.Frame()
			if !tt.HasText("留白不代表实际余量") {
				t.Fatal("a genuinely overcommitted reservation was accepted")
			}
		})
	}
}

func TestContextUsageIndependentInvalidAmounts(t *testing.T) {
	for _, amount := range []float64{-1, math.NaN(), math.Inf(1)} {
		v := contextPanelSnapshot()
		v.Categories[0].Value.Amount = amount
		v.Categories[0].Value.Text = "stale category"
		v.Remaining.Amount = amount
		v.Remaining.Text = "stale remainder"
		buffer := contextmeter.ContextAmount{Known: true, Amount: amount, Text: "stale reservation"}
		v.Buffer = &buffer
		h := testkit.New(t, func() {
			contextmeter.ContextUsage(snapConst(v), nil)
		}, testkit.WithSize(360, 600), testkit.WithMode(theme.AppearanceLight))
		tt := h.Tester
		if !tt.HasText("分类与总量未对齐") || !tt.HasText("留白不代表实际余量") || !tt.HasText("60 / 100") || !tt.HasText("20") {
			t.Fatal("invalid estimates corrupted the independent total or known category")
		}
		for _, stale := range []string{"stale category", "stale remainder", "stale reservation"} {
			if tt.HasText(stale) {
				t.Fatalf("invalid amount retained its apparently known formatting: %q", stale)
			}
		}
	}
}

func TestContextUsagePreservesIndependentFormattingAndZero(t *testing.T) {
	initSnap := contextPanelSnapshot()
	initSnap.Used.Quality, initSnap.Window.Quality = "≈", "≤"
	initSnap.Categories[0].Value.Text, initSnap.Categories[0].Value.Quality = "forty", "≈"
	initSnap.Categories[0].Percent = "40%"
	v := ui.NewSignalFunc(initSnap, nil)
	buf := ui.NewSignal(contextmeter.ContextAmount{Known: true, Amount: 10, Text: "ten", Quality: "≤"})
	readSnap := func() contextmeter.ContextSnapshot {
		snap := v.Get()
		b := buf.Get()
		snap.Buffer = &b
		return snap
	}
	h := testkit.New(t, func() {
		contextmeter.ContextUsage(readSnap, nil)
	}, testkit.WithSize(360, 600), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	for _, text := range []string{"≈ 60 / ≤ 100", "≈ forty", "40%", "≤ ten"} {
		if !tt.HasText(text) {
			t.Fatalf("lost caller formatting or precision: %q", text)
		}
	}
	next := v.Peek()
	next.CategoriesComparable = false
	v.Set(next)
	tt.Frame()
	if !tt.HasText("分类与总量未对齐") || tt.HasText("40%") || !tt.HasText("≈ forty") {
		t.Fatal("independently scoped estimates acquired a common-window share")
	}
	v.Set(contextmeter.ContextSnapshot{
		Used: contextmeter.ContextAmount{Known: true}, Window: contextmeter.ContextAmount{Known: true, Amount: 100},
		Remaining: contextmeter.ContextAmount{Known: true, Amount: 100}, CategoriesComparable: true,
		Categories: []contextmeter.ContextCategory{{ID: "zero", Name: "Zero category", Value: contextmeter.ContextAmount{Known: true}}},
	})
	buf.Set(contextmeter.ContextAmount{Known: true})
	tt.Frame()
	if !tt.HasText("0 / 100") {
		t.Fatal("explicit zero total became unknown")
	}
	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Zero category, 0, 0.0%"); !ok {
		t.Fatal("explicit zero category became unknown")
	}
	nextZero := v.Peek()
	nextZero.Categories = slices.Clone(nextZero.Categories)
	nextZero.Categories[0].Value.Known = false
	nextZero.Categories[0].Value.Text = "stale"
	v.Set(nextZero)
	tt.Frame()
	if !tt.HasText("分类与总量未对齐") || !tt.HasText("0 / 100") || tt.HasText("stale") {
		t.Fatal("unavailable category became zero or erased known total")
	}
}

func BenchmarkContextUsagePresentation(b *testing.B) {
	for _, expanded := range []bool{true, false} {
		name := "open"
		if !expanded {
			name = "folded"
		}
		b.Run(name, func(b *testing.B) {
			v := contextPanelSnapshot()
			buffer := contextmeter.ContextAmount{Known: true, Amount: 10}
			v.Buffer = &buffer
			expSig := ui.NewSignal(expanded)
			tt := ui.NewTester(func() {
				theme.Adopt(ui.NewSignal(theme.AppearanceLight))
				ui.Column().Style(s.Width(360)).Children(func() { contextmeter.ContextUsage(snapConst(v), expSig) })
			}, 500, 600)
			tt.Advance(time.Second)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}

// BenchmarkUsageMeterCompactWarmFrame measures steady-state warm frames for the
// compact UsageMeter presentation.
