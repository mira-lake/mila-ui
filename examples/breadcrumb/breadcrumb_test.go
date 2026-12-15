package breadcrumbexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	breadcrumbexamples "github.com/mira-lake/mila-ui/examples/breadcrumb"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBreadcrumbExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	for _, tc := range []struct {
		name string
		view func()
	}{
		{"Breadcrumb-01", breadcrumbexamples.Breadcrumb01},
		{"Breadcrumb-02", breadcrumbexamples.Breadcrumb02},
		{"Breadcrumb-03", breadcrumbexamples.Breadcrumb03},
		{"Breadcrumb-04", breadcrumbexamples.Breadcrumb04},
		{"Breadcrumb-05", breadcrumbexamples.Breadcrumb05},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(540), style.Padding(theme.SpaceGroup)).Children(tc.view)
			}, 600, 180)
			defer tt.Close()
			tt.SetLocale("en")

			if err := tt.Click("Home"); err != nil {
				t.Fatalf("click Home: %v", err)
			}
			if got := tt.OpenedURLs(); len(got) != 1 || got[0] != "https://github.com/mira-lake/mila-ui" {
				t.Fatalf("opened URLs = %v", got)
			}
		})
	}
}
