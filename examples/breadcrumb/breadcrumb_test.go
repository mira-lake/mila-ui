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

			if tc.name == "Breadcrumb-01" {
				if !tt.HasText("Current path: /components/breadcrumb") {
					t.Fatalf("initial path text missing: %v", tt.Texts())
				}
				if err := tt.Click("Components"); err != nil {
					t.Fatalf("click Components: %v", err)
				}
				if !tt.HasText("Current path: /components") {
					t.Fatalf("after clicking Components, texts = %v", tt.Texts())
				}
				if err := tt.Click("Home"); err != nil {
					t.Fatalf("click Home: %v", err)
				}
				if !tt.HasText("Current path: /") {
					t.Fatalf("after clicking Home, texts = %v", tt.Texts())
				}
				if got := tt.OpenedURLs(); len(got) != 0 {
					t.Fatalf("local router example opened external URLs = %v", got)
				}
				return
			}

			if err := tt.Click("Home"); err != nil {
				t.Fatalf("click Home: %v", err)
			}
			if got := tt.OpenedURLs(); len(got) != 1 || got[0] != "https://github.com/mira-lake/mila-ui" {
				t.Fatalf("opened URLs = %v", got)
			}
		})
	}
}
