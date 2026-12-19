package descriptionsexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	descriptionsexamples "github.com/mira-lake/mila-ui/examples/descriptions"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDescriptionsExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	cases := []struct {
		name  string
		label string
		text  string
		fn    func()
	}{
		{"Descriptions-01", "Application profile", "Editor", descriptionsexamples.Descriptions01},
		{"Descriptions-02", "Session measurements", "24,800 Token", descriptionsexamples.Descriptions02},
		{"Descriptions-03", "Application profile", "US West", descriptionsexamples.Descriptions03},
		{"Descriptions-04", "Application", "Build", descriptionsexamples.Descriptions04},
		{"Descriptions-05", "Application profile", "v0.10.0", descriptionsexamples.Descriptions05},
		{"Descriptions-06", "Application profile", "Sol", descriptionsexamples.Descriptions06},
		{"Descriptions-07", "Environment", "local-worker", descriptionsexamples.Descriptions07},
		{"Descriptions-08", "Collection details", "Northstar Archive", descriptionsexamples.Descriptions08},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(tc.fn)
			}, 720, 480)
			defer tt.Close()

			if _, ok := tt.AccessByRole(ui.RoleList, tc.label); !ok {
				t.Fatalf("missing descriptions list %q", tc.label)
			}
			if !tt.HasText(tc.text) {
				t.Fatalf("missing expected value text %q", tc.text)
			}
		})
	}
}

func TestDescriptions09InteractiveSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := &descriptionsexamples.Model{Selected: ui.NewSignal("stable")}
	changes := 0
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
			descriptionsexamples.Descriptions09(model, func() { changes++ })
		})
	}, 720, 480)
	defer tt.Close()

	if err := tt.Click("Copy full path"); err != nil {
		t.Fatalf("click Copy full path: %v", err)
	}
	if tt.Clipboard() == "" {
		t.Fatal("copy button did not copy path to clipboard")
	}
	if _, ok := tt.AccessByRole(ui.RolePopUpButton, "Channel"); !ok {
		t.Fatal("missing inline Channel selector")
	}
	if changes != 0 {
		t.Fatalf("unexpected channel changes before selection: %d", changes)
	}
}

func TestStatisticExample(t *testing.T) {
	ui.TakeTurn(t)
	tt := ui.NewTester(descriptionsexamples.Statistic01, 420, 220)
	defer tt.Close()
	for _, text := range []string{"Requests", "24,800", "Last 24h", "Cache hit rate", "96.8%", "24,006 hits", "Actual", "14.2×", "Projected", "22.8×"} {
		if !tt.HasText(text) {
			t.Errorf("missing %q", text)
		}
	}
}
