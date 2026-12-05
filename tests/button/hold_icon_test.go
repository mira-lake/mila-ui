package button_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHoldButtonIconOnlySquareGeometryAndConfirm(t *testing.T) {
	confirmed := false
	commits := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).Padding(16).Children(func() {
			c.Key("hold-delete")
			button.HoldButton(c, &confirmed, "长按删除", button.HoldButtonOptions{
				Icon:     icons.Trash2(),
				Duration: 300 * time.Millisecond,
				Style: button.Style{
					Variant:      button.Danger,
					Size:         button.Small,
					IconOnly:     true,
					ReduceMotion: true,
				},
				OnConfirm: func() { commits++ },
			})
		})
	}, 200, 100)

	btn, ok := tt.AccessByRole(ui.RoleButton, "长按删除")
	if !ok {
		t.Fatal("missing IconOnly HoldButton")
	}
	if btn.Bounds.W != theme.ControlHeightSmall || btn.Bounds.H != theme.ControlHeightSmall {
		t.Fatalf("IconOnly HoldButton bounds = %.0fx%.0f, want 28x28", btn.Bounds.W, btn.Bounds.H)
	}

	// Quick click cancels without confirming.
	if err := tt.Click("长按删除"); err != nil {
		t.Fatalf("quick click: %v", err)
	}
	if confirmed || commits != 0 {
		t.Fatalf("quick click must not confirm HoldButton: confirmed=%v commits=%d", confirmed, commits)
	}

	// Sustained hold past threshold confirms once.
	cx := btn.Bounds.X + btn.Bounds.W/2
	cy := btn.Bounds.Y + btn.Bounds.H/2
	tt.Press(cx, cy)
	tt.Advance(350 * time.Millisecond)
	tt.Release(cx, cy)
	tt.Frame()
	if !confirmed || commits != 1 {
		t.Fatalf("sustained hold did not confirm: confirmed=%v commits=%d", confirmed, commits)
	}
}
