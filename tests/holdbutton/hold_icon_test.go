package holdbutton_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/holdbutton"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHoldButtonIconOnlySquareGeometryAndConfirm(t *testing.T) {
	confirmed := ui.NewSignal(false)
	commits := 0
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Padding(16)).Children(func() {
			holdbutton.Button(confirmed, "长按删除", holdbutton.Options{
				Icon:     icons.Trash2,
				Duration: 300 * time.Millisecond,
				Style: button.Style{
					Variant:  button.Danger,
					Size:     button.Small,
					IconOnly: true,
				},
				OnConfirm: func() { commits++ },
			})
		})
	}, testkit.WithSize(200, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	btn := tt.MustAccessByRole(ui.RoleButton, "长按删除")
	if btn.Bounds.W != theme.ControlHeightSmall || btn.Bounds.H != theme.ControlHeightSmall {
		t.Fatalf("IconOnly Button bounds = %.0fx%.0f, want 28x28", btn.Bounds.W, btn.Bounds.H)
	}

	// Quick click cancels without confirming.
	tt.MustClick("长按删除")
	if confirmed.Peek() || commits != 0 {
		t.Fatalf("quick click must not confirm Button: confirmed=%v commits=%d", confirmed.Peek(), commits)
	}

	// Sustained hold past threshold confirms once.
	pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
	tt.Press(pt, 0)
	tt.Advance(350 * time.Millisecond)
	tt.Release(pt)
	tt.Frame()
	if !confirmed.Peek() || commits != 1 {
		t.Fatalf("sustained hold did not confirm: confirmed=%v commits=%d", confirmed.Peek(), commits)
	}
}
