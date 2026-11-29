package settings_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/slider"
)

func TestMissingBindingRendersNoControl(t *testing.T) {
	ui.NewTester(func(c *ui.Context) {
		if (*settings.SliderEdit)(nil).ElasticSlider(c, new(float64), 0, 1, slider.ElasticSliderOptions{}).Valid() {
			t.Error("unexpected control for missing binding")
		}
		if new(settings.SliderEdit).ElasticSlider(c, nil, 0, 1, slider.ElasticSliderOptions{}).Valid() {
			t.Error("unexpected control for missing binding")
		}
	}, 200, 120)
}
