package sliderexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	sliderexamples "github.com/mira-lake/mila-ui/examples/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func newModel() *sliderexamples.Model {
	return &sliderexamples.Model{
		Value: ui.NewSignal(60.0),
		Low:   ui.NewSignal(20.0),
		High:  ui.NewSignal(80.0),
	}
}

func TestSliderExamplesSmoke(t *testing.T) {
	cases := []struct {
		name  string
		role  ui.AccessRole
		label string
		mount func(*sliderexamples.Model)
	}{
		{"Slider01", ui.RoleSlider, "Volume", sliderexamples.Slider01},
		{"Slider02", ui.RoleSlider, "Volume", sliderexamples.Slider02},
		{"Slider03", ui.RoleSlider, "Volume", sliderexamples.Slider03},
		{"Slider04", ui.RoleSlider, "Volume", sliderexamples.Slider04},
		{"Slider05", ui.RoleGroup, "Usage range", sliderexamples.Slider05},
		{"Slider06", ui.RoleTextField, "Volume value", sliderexamples.Slider06},
		{"Slider07", ui.RoleSlider, "Volume", sliderexamples.Slider07},
		{"Slider08", ui.RoleSlider, "Volume", sliderexamples.Slider08},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			model := newModel()
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(320), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(model)
				})
			}, 400, 180)
			defer tt.Close()

			if _, ok := tt.AccessByRole(tc.role, tc.label); !ok {
				t.Fatalf("%s: missing %v %q", tc.name, tc.role, tc.label)
			}
		})
	}
}

func TestSlider03StepAndSlider05RangeInteraction(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := newModel()
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(320), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceGroup)).Children(func() {
			sliderexamples.Slider03(model)
			sliderexamples.Slider05(model)
		})
	}, 400, 260)
	defer tt.Close()

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if got := model.Value.Peek(); got != 70 {
		t.Fatalf("stepped value = %g, want 70", got)
	}

	tt.SetLocale("zh-Hans")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSlider, "Usage range 最小值"); !ok {
		t.Fatal("missing zh-Hans range minimum thumb")
	}
	if _, ok := tt.AccessByRole(ui.RoleSlider, "Usage range 最大值"); !ok {
		t.Fatal("missing zh-Hans range maximum thumb")
	}

	tt.SetLocale("en")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSlider, "Usage range minimum"); !ok {
		t.Fatal("missing en range minimum thumb")
	}
	if _, ok := tt.AccessByRole(ui.RoleSlider, "Usage range maximum"); !ok {
		t.Fatal("missing en range maximum thumb")
	}
}
