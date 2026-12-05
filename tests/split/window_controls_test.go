package split_test

import (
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
