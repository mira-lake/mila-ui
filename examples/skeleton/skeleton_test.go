package skeletonexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	skeletonexamples "github.com/mira-lake/mila-ui/examples/skeleton"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSkeletonExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	cases := []struct {
		name  string
		build func()
	}{
		{"Skeleton-01", skeletonexamples.Skeleton01},
		{"Skeleton-02", skeletonexamples.Skeleton02},
		{"Skeleton-03", skeletonexamples.Skeleton03},
		{"Skeleton-04", skeletonexamples.Skeleton04},
		{"Skeleton-05", skeletonexamples.Skeleton05},
		{"Skeleton-06", skeletonexamples.Skeleton06},
		{"Skeleton-07", skeletonexamples.Skeleton07},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(420), style.Padding(theme.SpaceGroup)).Children(tc.build)
			}, 480, 420)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()

			if node, ok := tt.AccessByRole(ui.RoleStatus, "Loading content"); !ok || node.Bounds.Empty() {
				t.Fatalf("missing loading status region: ok=%v node=%+v", ok, node)
			}
		})
	}

	t.Run("Skeleton-08", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := &skeletonexamples.Model{Loaded: ui.NewSignal(false)}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(420), style.Padding(theme.SpaceGroup)).Children(func() {
				skeletonexamples.Skeleton08(model)
			})
		}, 480, 240)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if _, ok := tt.AccessByRole(ui.RoleStatus, "Loading content"); !ok {
			t.Fatal("missing initial loading skeleton")
		}
		model.Loaded.Set(true)
		tt.Frame()
		if !tt.HasText("Quarterly report") {
			t.Fatalf("loaded content missing: %v", tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleStatus, "Loading content"); ok {
			t.Fatal("loading skeleton stayed visible after content loaded")
		}
	})
}
