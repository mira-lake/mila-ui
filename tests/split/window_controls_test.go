package split_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestWindowControlsLabelsCallbacksAndDisabled(t *testing.T) {
	var minCalls, maxCalls, closeCalls int
	maximized := false
	enableMin := true

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).Width(240).Height(38).Justify(ui.End).Children(func() {
			var onMin func()
			if enableMin {
				onMin = func() { minCalls++ }
			}
			split.WindowControls(c, split.WindowControlsOptions{
				Maximized:        maximized,
				OnMinimize:       onMin,
				OnToggleMaximize: func() { maxCalls++; maximized = !maximized },
				OnClose:          func() { closeCalls++ },
			})
		})
	}, 260, 80)

	if err := tt.Click("最小化"); err != nil {
		t.Fatalf("click Minimize: %v", err)
	}
	if err := tt.Click("最大化"); err != nil {
		t.Fatalf("click Maximize: %v", err)
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("click Close: %v", err)
	}
	if minCalls != 1 || maxCalls != 1 || closeCalls != 1 || !maximized {
		t.Fatalf("calls min=%d max=%d close=%d maximized=%v", minCalls, maxCalls, closeCalls, maximized)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "还原"); !ok {
		t.Fatal("expected Restore label after maximizing")
	}

	// Nil callback disables the corresponding caption button cleanly.
	enableMin = false
	tt.Frame()
	minBtn, ok := tt.AccessByRole(ui.RoleButton, "最小化")
	if !ok || !minBtn.Disabled {
		t.Fatalf("expected disabled Minimize button when callback is nil, got %+v", minBtn)
	}
	_ = tt.Click("最小化")
	if minCalls != 1 {
		t.Fatalf("disabled Minimize button fired callback (%d)", minCalls)
	}
}

func TestWindowControlsLateDisabledAndNonFiniteWidth(t *testing.T) {
	var closeCalls int
	lateDisabled := false
	var barHandle ui.Handle
	var barBounds ui.Rect

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		host := ui.Row(c).Width(240).Height(38).Justify(ui.End)
		host.Children(func() {
			split.WindowControls(c, split.WindowControlsOptions{
				ButtonWidth: float32(math.NaN()),
				CloseLabel:  "Close",
				OnClose:     func() { closeCalls++ },
			}).Bind(&barHandle)
		})
		if lateDisabled {
			host.Disabled(true)
		}
		barBounds = barHandle.Bounds(c)
	}, 260, 80)
	tt.Frame()

	// NaN ButtonWidth falls back to 3 * 46 = 138 DIP (positive tolerance check fails if W is NaN).
	if !(math.Abs(float64(barBounds.W-138)) <= 0.5) {
		t.Fatalf("NaN ButtonWidth total width = %v, want 138", barBounds.W)
	}
	if err := tt.Click("Close"); err != nil {
		t.Fatalf("click enabled Close: %v", err)
	}
	if closeCalls != 1 {
		t.Fatalf("enabled closeCalls = %d, want 1", closeCalls)
	}

	// Late-disabling the enclosing host during click release suppresses OnClose.
	closeBtn, ok := tt.AccessByRole(ui.RoleButton, "Close")
	if !ok || closeBtn.Disabled {
		t.Fatalf("expected enabled Close button before press, got ok=%v %+v", ok, closeBtn)
	}
	cx := closeBtn.Bounds.X + closeBtn.Bounds.W/2
	cy := closeBtn.Bounds.Y + closeBtn.Bounds.H/2
	tt.Press(cx, cy)
	lateDisabled = true
	tt.Release(cx, cy)
	tt.Frame()
	if closeCalls != 1 {
		t.Fatalf("late-disabled Close fired callback on release: closeCalls=%d", closeCalls)
	}
	closeBtn, ok = tt.AccessByRole(ui.RoleButton, "Close")
	if !ok || !closeBtn.Disabled {
		t.Fatalf("expected late-disabled Close button to remain accessible and disabled, got ok=%v %+v", ok, closeBtn)
	}
}
