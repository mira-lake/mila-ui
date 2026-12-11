package button_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestButtonCustomContentPreservesLabelAndClick(t *testing.T) {
	clicks := 0
	busy := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		tokens := theme.TokensOf()
		button.Button("Toggle viewer.go", button.Options{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				BusyFunc:     busy.Get,
				ReduceMotion: true,
			},
			Icon:     icons.File(), // replaced when Content is non-nil
			Progress: true,
			Content: func() {
				ui.Icon(icons.ChevronDown()).Style(s.Width(12), s.Height(12)).AccessHidden(true)
				ui.Text("viewer.go").Style(
					s.SingleLine(true),
					s.FontWeight(500),
					s.Dynamic(func() s.Attr { return s.FontSize(tokens.Get().Typography.Caption) }),
				)
				ui.Text("ui/diffviewer").Style(
					s.SingleLine(true),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
					}),
				)
			},
		}).OnClick(func() {
			clicks++
		})
	}, testkit.WithSize(320, 80), testkit.WithMode(theme.AppearanceLight))

	btn := tt.MustAccessByRole(ui.RoleButton, "Toggle viewer.go")
	if !tt.HasText("viewer.go") || !tt.HasText("ui/diffviewer") {
		t.Fatalf("expected custom content children rendered, got texts: %v", tt.Texts())
	}
	for _, a := range tt.AccessAll() {
		if a.Name == "Toggle viewer.go" && a.Role != ui.RoleButton {
			t.Fatalf("default text child should not render when Options.Content is provided: %+v", a)
		}
	}
	tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
	tt.Frame()
	if clicks != 1 {
		t.Fatalf("clicks = %d, want 1", clicks)
	}

	// Busy + Progress keeps custom content and paints outline cleanly.
	busy.Set(true)
	tt.Frame()
	_ = tt.Image()
	if !tt.HasText("viewer.go") {
		t.Fatal("custom content disappeared while busy with progress")
	}
}
