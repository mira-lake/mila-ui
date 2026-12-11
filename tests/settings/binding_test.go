package settings_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/slider"
)

func TestMissingBindingRendersNoControl(t *testing.T) {
	testkit.New(t, func() {
		v := ui.NewSignal(0.0)
		if (*settings.SliderEdit)(nil).ElasticSlider(v, 0, 1, slider.ElasticSliderOptions{}).Valid() {
			t.Error("unexpected control for nil SliderEdit")
		}
		if new(settings.SliderEdit).ElasticSlider(nil, 0, 1, slider.ElasticSliderOptions{}).Valid() {
			t.Error("unexpected control for nil value signal")
		}
		if settings.TintRow(nil, nil, settings.TintRowOptions{}).Valid() {
			t.Error("unexpected control for nil TintRow signal")
		}
	}, testkit.WithSize(200, 120))
}
