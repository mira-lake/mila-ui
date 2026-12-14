package settings_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPageHeaderBackNavigation(t *testing.T) {
	backed := 0
	saved := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			settings.PageHeader(settings.PageHeaderOptions{
				BackLabel: prop.Str("Projects"),
				OnBack:    func() { backed++ },
				Title:     prop.Str("studio-app"),
				Context:   prop.Str("Global · 3 nodes"),
				Divider:   true,
				Actions: func() {
					button.Button("Save", button.Options{
						Style: button.Style{Variant: button.Primary, Size: button.Small},
					}).OnClick(func() { saved++ })
				},
			})
		})
	}, testkit.WithSize(720, 180), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	if !h.HasText("Projects") || !h.HasText("studio-app") || !h.HasText("Global · 3 nodes") {
		t.Fatalf("missing PageHeader drill-down content: %v", h.Texts())
	}
	h.MustClick("Projects")
	if backed != 1 {
		t.Fatalf("OnBack fired %d times, want 1", backed)
	}
	h.MustClick("Save")
	if saved != 1 {
		t.Fatalf("Save fired %d times, want 1", saved)
	}
}

func TestPageHeaderBackNavigationRTL(t *testing.T) {
	backed := 0
	h := testkit.New(t, func() {
		ui.Column().Direction(ui.RightToLeft).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			settings.PageHeader(settings.PageHeaderOptions{
				BackLabel: prop.Str("Projects"),
				OnBack:    func() { backed++ },
				Title:     prop.Str("studio-app"),
			})
		})
	}, testkit.WithSize(640, 140), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	backBtn, ok := h.AccessByRole(ui.RoleButton, "Projects")
	if !ok {
		t.Fatal("missing RTL Back button")
	}
	if backBtn.Bounds.X < 300 {
		t.Fatalf("expected RTL back button anchored on right side, got bounds=%+v", backBtn.Bounds)
	}
	h.MustClick("Projects")
	if backed != 1 {
		t.Fatalf("RTL OnBack fired %d times, want 1", backed)
	}
}
