package sparklineexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	sparklineexamples "github.com/mira-lake/mila-ui/examples/sparkline"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSparklineExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	cases := []struct {
		name      string
		wantText  string
		groupName string
		mount     func(*sparklineexamples.Model)
	}{
		{"Sparkline-01", "Generation speed", "Generation speed", sparklineexamples.Sparkline01},
		{"Sparkline-02", "64 tok/s", "", sparklineexamples.Sparkline02},
		{"Sparkline-03", "+8.5% vs prior 14d", "Daily token usage", sparklineexamples.Sparkline03},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var model sparklineexamples.Model
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(420), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(&model)
				})
			}, 960, 640)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Advance(500 * time.Millisecond)

			if !model.Initialized {
				t.Fatalf("%s: model did not initialize", tc.name)
			}
			if !tt.HasText(tc.wantText) {
				t.Fatalf("%s: missing text %q in %v", tc.name, tc.wantText, tt.Texts())
			}
			if tc.groupName != "" {
				group, ok := tt.AccessByRole(ui.RoleGroup, tc.groupName)
				if !ok || group.Bounds.W < 80 {
					t.Fatalf("%s: missing sparkline group %q: %+v", tc.name, tc.groupName, group)
				}
			}
		})
	}
}
