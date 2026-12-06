package button_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestButtonCustomContentPreservesLabelAndClick(t *testing.T) {
	clicks := 0
	busy := false
	tt := ui.NewTester(func(c *ui.Context) {
		tok := theme.TokensOf(c)
		button.Button(c.Key("custom-trigger"), "Toggle viewer.go", button.Options{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				Busy:         busy,
				ReduceMotion: true,
			},
			Icon:     icons.File(), // replaced when Content is non-nil
			Progress: true,
			Content: func() {
				ui.Icon(c, icons.ChevronDown()).Size(12, 12).AccessHidden(true)
				ui.Text(c, "viewer.go").FontSize(tok.Typography.Caption).FontWeight(500).SingleLine()
				ui.Text(c, "ui/diffviewer").FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine()
			},
		}).OnClick(func() {
			clicks++
		})
	}, 320, 80)

	btn, ok := tt.AccessByRole(ui.RoleButton, "Toggle viewer.go")
	if !ok {
		t.Fatal("expected accessible button label to match caller label")
	}
	if !tt.HasText("viewer.go") || !tt.HasText("ui/diffviewer") {
		t.Fatalf("expected custom content children rendered, got texts: %v", tt.Texts())
	}
	for _, a := range tt.AccessAll() {
		if a.Name == "Toggle viewer.go" && a.Role != ui.RoleButton {
			t.Fatalf("default text child should not render when Options.Content is provided: %+v", a)
		}
	}
	tt.ClickAt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
	tt.Frame()
	if clicks != 1 {
		t.Fatalf("clicks = %d, want 1", clicks)
	}

	// Busy + Progress keeps custom content and paints outline cleanly.
	busy = true
	tt.Frame()
	_ = tt.Image()
	if !tt.HasText("viewer.go") {
		t.Fatal("custom content disappeared while busy with progress")
	}
}
