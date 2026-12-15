package drawerexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	drawerexamples "github.com/mira-lake/mila-ui/examples/drawer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDrawerExamplesSmoke(t *testing.T) {
	cases := []struct {
		name      string
		rightEdge bool
		mount     func(*drawerexamples.Model)
	}{
		{"Drawer-01", true, drawerexamples.Drawer01},
		{"Drawer-02", false, drawerexamples.Drawer02},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			model := drawerexamples.NewModel()
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(model)
				})
			}, 960, 640)
			defer tt.Close()
			tt.SetLocale("en")

			if err := tt.Click("Open panel"); err != nil {
				t.Fatalf("click Open panel: %v", err)
			}
			tt.Advance(time.Second)
			panel, ok := tt.AccessByRole(ui.RoleDialog, "Reading preferences")
			if !ok {
				t.Fatalf("%s: drawer did not open", tc.name)
			}
			if tc.rightEdge && panel.Bounds.X < 400 {
				t.Fatalf("Drawer-01 expected right edge, got bounds %+v", panel.Bounds)
			}
			if !tc.rightEdge && panel.Bounds.X > 100 {
				t.Fatalf("Drawer-02 expected left edge, got bounds %+v", panel.Bounds)
			}
			tt.Type("Night reading")
			if err := tt.Click("Save preferences"); err != nil {
				t.Fatalf("click Save preferences: %v", err)
			}
			tt.Advance(time.Second)
			if model.Open.Peek() || !model.Saved.Peek() || model.Draft.Peek() != "Night reading" {
				t.Fatalf("%s state: open=%v saved=%v draft=%q", tc.name, model.Open.Peek(), model.Saved.Peek(), model.Draft.Peek())
			}
		})
	}
}
