package settings_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPageHeaderBackNavigation(t *testing.T) {
	backed := 0
	saved := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(16).Children(func() {
			settings.PageHeader(c, settings.PageHeaderOptions{
				BackLabel: "Projects",
				OnBack:    func() { backed++ },
				Title:     "studio-app",
				Context:   "Global · 3 nodes",
				Divider:   true,
				Actions: func() {
					c.Key("save")
					button.Button(c, "Save", button.Options{
						Style: button.Style{Variant: button.Primary, Size: button.Small, ReduceMotion: true},
					}).OnClick(func() { saved++ })
				},
			})
		})
	}, 720, 180)

	if !tt.HasText("Projects") || !tt.HasText("studio-app") || !tt.HasText("Global · 3 nodes") {
		t.Fatalf("missing PageHeader drill-down content: %v", tt.Texts())
	}
	if err := tt.Click("Projects"); err != nil {
		t.Fatalf("click Back button: %v", err)
	}
	if backed != 1 {
		t.Fatalf("OnBack fired %d times, want 1", backed)
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatalf("click Save action: %v", err)
	}
	if saved != 1 {
		t.Fatalf("Save fired %d times, want 1", saved)
	}
}

func TestPageHeaderBackNavigationRTL(t *testing.T) {
	backed := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Direction(ui.RightToLeft).Padding(16).Children(func() {
			settings.PageHeader(c, settings.PageHeaderOptions{
				BackLabel: "Projects",
				OnBack:    func() { backed++ },
				Title:     "studio-app",
			})
		})
	}, 640, 140)
	backBtn, ok := tt.AccessByRole(ui.RoleButton, "Projects")
	if !ok {
		t.Fatal("missing RTL Back button")
	}
	if backBtn.Bounds.X < 300 {
		t.Fatalf("expected RTL back button anchored on right side, got bounds=%+v", backBtn.Bounds)
	}
	if err := tt.Click("Projects"); err != nil {
		t.Fatalf("click RTL Back button: %v", err)
	}
	if backed != 1 {
		t.Fatalf("RTL OnBack fired %d times, want 1", backed)
	}
}
