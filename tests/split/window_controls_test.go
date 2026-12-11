package split_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestWindowControlsLabelsCallbacksAndDisabled(t *testing.T) {
	var minCalls, maxCalls, closeCalls int
	maximized := ui.NewSignal(false)
	minDisabled := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(240), s.Height(38), s.Justify(s.End)).Children(func() {
			split.WindowControls(split.WindowControlsOptions{
				MaximizedFunc:        maximized.Get,
				MinimizeDisabledFunc: minDisabled.Get,
				OnMinimize:           func() { minCalls++ },
				OnToggleMaximize:     func() { maxCalls++; maximized.Set(!maximized.Peek()) },
				OnClose:              func() { closeCalls++ },
			})
		})
	}, testkit.WithSize(260, 80), testkit.WithMode(theme.AppearanceLight))

	h.MustClick("最小化")
	h.MustClick("最大化")
	h.MustClick("关闭")
	if minCalls != 1 || maxCalls != 1 || closeCalls != 1 || !maximized.Peek() {
		t.Fatalf("calls min=%d max=%d close=%d maximized=%v", minCalls, maxCalls, closeCalls, maximized.Peek())
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "还原"); !ok {
		t.Fatal("expected Restore label after maximizing")
	}

	// Disabling Minimize disables the corresponding caption button cleanly.
	minDisabled.Set(true)
	h.Frame()
	minBtn, ok := h.AccessByRole(ui.RoleButton, "最小化")
	if !ok || !minBtn.Disabled {
		t.Fatalf("expected disabled Minimize button, got %+v", minBtn)
	}
	_ = h.Click("最小化")
	if minCalls != 1 {
		t.Fatalf("disabled Minimize button fired callback (%d)", minCalls)
	}
}

func TestWindowControlsLateDisabledAndNonFiniteWidth(t *testing.T) {
	var closeCalls int
	lateDisabled := ui.NewSignal(false)
	var barEl ui.Element

	h := testkit.New(t, func() {
		host := ui.Row().Style(s.Width(240), s.Height(38), s.Justify(s.End))
		host.Children(func() {
			split.WindowControls(split.WindowControlsOptions{
				ButtonWidth: float32(math.NaN()),
				CloseLabel:  "Close",
				OnClose:     func() { closeCalls++ },
			}).Ref(&barEl)
		})
		host.Disabled(lateDisabled)
	}, testkit.WithSize(260, 80), testkit.WithMode(theme.AppearanceLight))
	h.Frame()

	// NaN ButtonWidth falls back to 3 * 46 = 138 DIP.
	barBounds := barEl.Bounds()
	if !(math.Abs(float64(barBounds.W-138)) <= 0.5) {
		t.Fatalf("NaN ButtonWidth total width = %v, want 138", barBounds.W)
	}
	h.MustClick("Close")
	if closeCalls != 1 {
		t.Fatalf("enabled closeCalls = %d, want 1", closeCalls)
	}

	// Late-disabling the enclosing host during click release suppresses OnClose.
	closeBtn, ok := h.AccessByRole(ui.RoleButton, "Close")
	if !ok || closeBtn.Disabled {
		t.Fatalf("expected enabled Close button before press, got ok=%v %+v", ok, closeBtn)
	}
	cx := closeBtn.Bounds.X + closeBtn.Bounds.W/2
	cy := closeBtn.Bounds.Y + closeBtn.Bounds.H/2
	h.Press(ui.Point{X: cx, Y: cy}, 0)
	lateDisabled.Set(true)
	h.Frame()
	h.Release(ui.Point{X: cx, Y: cy})
	h.Frame()
	if closeCalls != 1 {
		t.Fatalf("late-disabled Close fired callback on release: closeCalls=%d", closeCalls)
	}
	closeBtn, ok = h.AccessByRole(ui.RoleButton, "Close")
	if !ok || !closeBtn.Disabled {
		t.Fatalf("expected late-disabled Close button to remain accessible and disabled, got ok=%v %+v", ok, closeBtn)
	}
}

func TestWindowControlsOffButtonDisabledReleasePreservesFirstEnterAndSpace(t *testing.T) {
	type btnCase struct {
		name string
		hits *int
	}
	var minHits, maxHits, closeHits int
	cases := []btnCase{
		{name: "Minimize", hits: &minHits},
		{name: "Maximize", hits: &maxHits},
		{name: "Close", hits: &closeHits},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			minHits, maxHits, closeHits = 0, 0, 0
			lateDisabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Row().
					Style(s.Width(260), s.Height(38), s.Justify(s.End)).
					Disabled(lateDisabled).
					Children(func() {
						split.WindowControls(split.WindowControlsOptions{
							OnMinimize:       func() { minHits++ },
							OnToggleMaximize: func() { maxHits++ },
							OnClose:          func() { closeHits++ },
						})
					})
			}, testkit.WithSize(280, 100), testkit.WithMode(theme.AppearanceLight))
			h.SetLocale("en")

			focusButton := func() {
				t.Helper()
				for range 6 {
					if h.Focused(tc.name) {
						return
					}
					h.Key(0, ui.KeyTab)
				}
				t.Fatalf("could not focus %q via Tab", tc.name)
			}

			for i, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
				btn, ok := h.AccessByRole(ui.RoleButton, tc.name)
				if !ok || btn.Disabled {
					t.Fatalf("step %d: expected enabled %q button, got ok=%v %+v", i, tc.name, ok, btn)
				}
				inside := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
				outside := ui.Point{X: 8, Y: 90}

				// Press inside, disable ancestor and paint, move outside and release.
				h.Press(inside, 0)
				lateDisabled.Set(true)
				h.Frame()
				h.MoveTo(outside)
				h.Release(outside)
				h.Frame()
				if *tc.hits != i {
					t.Fatalf("step %d: off-button disabled release fired %q (%d)", i, tc.name, *tc.hits)
				}

				// Re-enable, focus button via Tab, and verify the VERY FIRST Enter/Space fires once.
				lateDisabled.Set(false)
				h.Frame()
				focusButton()
				h.Key(0, key)
				h.Frame()
				if *tc.hits != i+1 {
					t.Fatalf("step %d (%v): first keyboard activation on %q swallowed: got %d, want %d", i, key, tc.name, *tc.hits, i+1)
				}
			}
		})
	}
}
