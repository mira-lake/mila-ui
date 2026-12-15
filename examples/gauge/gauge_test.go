package gaugeexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	gaugeexamples "github.com/mira-lake/mila-ui/examples/gauge"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestGaugeExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	cases := []struct {
		name      string
		role      ui.AccessRole
		label     string
		wantValue string
		mount     func()
	}{
		{"Gauge-01", ui.RoleMeter, "Usage percentage", "67%", gaugeexamples.Gauge01},
		{"Gauge-02", ui.RoleMeter, "Disk usage", "72% · Near the limit", gaugeexamples.Gauge02},
		{"Gauge-03", ui.RoleMeter, "Sensor temperature", "36°C", gaugeexamples.Gauge03},
		{"Gauge-04", ui.RoleMeter, "Usage percentage", "67% · Plenty of space", gaugeexamples.Gauge04},
		{"Gauge-05", ui.RoleGroup, "Usage percentage", "", gaugeexamples.Gauge05},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(tc.mount)
			}, 960, 640)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Advance(time.Second)

			node, ok := tt.AccessByRole(tc.role, tc.label)
			if !ok || node.Bounds.W <= 0 {
				t.Fatalf("%s: missing %v %q: %+v", tc.name, tc.role, tc.label, node)
			}
			if tc.wantValue != "" && node.Value != tc.wantValue {
				t.Fatalf("%s: value = %q, want %q", tc.name, node.Value, tc.wantValue)
			}
		})
	}
}
