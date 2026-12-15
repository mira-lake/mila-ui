package sidebarexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	sidebarexamples "github.com/mira-lake/mila-ui/examples/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSidebarExamplesSmoke(t *testing.T) {
	cases := []struct {
		name      string
		clickText string
		wantID    string
		mount     func(*sidebarexamples.Model, *ui.Signal[string], func(string))
	}{
		{"Sidebar-01", "Icon and text button", "fields", sidebarexamples.Sidebar01},
		{"Sidebar-02", "Code display", "code", sidebarexamples.Sidebar02},
		{"Sidebar-03", "Menus", "menus", sidebarexamples.Sidebar03},
		{"Sidebar-04", "Preview branches", "preview", sidebarexamples.Sidebar04},
		{"Sidebar-05", "Files", "files", sidebarexamples.Sidebar05},
		{"Sidebar-06", "Text fields", "fields", sidebarexamples.Sidebar06},
		{"Sidebar-07", "Text fields", "fields", sidebarexamples.Sidebar07},
		{"Sidebar-08", "Text fields", "fields", sidebarexamples.Sidebar08},
		{"Sidebar-09", "Text fields", "fields", sidebarexamples.Sidebar09},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			model := &sidebarexamples.Model{Scroll: ui.NewScrollState()}
			selectedID := ui.NewSignal("buttons")

			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(model, selectedID, selectedID.Set)
				})
			}, 960, 640)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()

			if err := tt.Click(tc.clickText); err != nil {
				t.Fatalf("%s: click %q: %v", tc.name, tc.clickText, err)
			}
			if got := selectedID.Peek(); got != tc.wantID {
				t.Fatalf("%s: selectedID = %q, want %q", tc.name, got, tc.wantID)
			}
		})
	}
}
