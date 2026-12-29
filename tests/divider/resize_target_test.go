package divider_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/divider"
)

func TestResizeTarget(t *testing.T) {
	var preview, publish int
	h := testkit.New(t, func() {
		size := ui.Current().Size()
		ui.DynamicOn(func() divider.Alignment {
			if size.Get().Width < 500 {
				return divider.End
			}
			return divider.Start
		}, func(a divider.Alignment) {
			divider.Divider(divider.Options{
				Align: a,
				Content: func() {
					ui.Button("Preview").Key("preview").OnClick(func() { preview++ })
				},
				Actions: func() {
					ui.Button("Publish").Key("publish").OnClick(func() { publish++ })
				},
			}).Key("section")
		})
	}, testkit.WithSize(640, 160))
	h.Key(0, ui.KeyTab)
	if !h.Focused("Preview") {
		t.Fatal("Tab missed Preview")
	}
	for i, width := range []float32{400, 640} {
		h.Resize(width, 160)
		h.Key(0, ui.KeyEnter)
		if !h.Focused("Preview") || preview != i+1 || publish != 0 {
			t.Errorf("width=%v Preview=%d Publish=%d", width, preview, publish)
		}
	}
	for _, width := range []float32{400, 640} {
		h.MustFocus("Publish")
		h.Resize(width, 160)
		h.Key(0, ui.KeyEnter)
		if h.Focused("Preview") || h.Focused("Publish") || preview != 2 || publish != 0 {
			t.Errorf("width=%v preview=%d publish=%d", width, preview, publish)
		}
	}
}

func TestVariantKeepsActionFocus(t *testing.T) {
	variant := ui.NewSignal(divider.Single)
	h := testkit.New(t, func() {
		ui.DynamicOn(variant.Get, func(v divider.Variant) {
			divider.Divider(divider.Options{
				Variant: v, Align: divider.Start,
				Actions: func() { ui.Button("Publish") },
			})
		})
	})
	h.MustFocus("Publish")
	for _, v := range []divider.Variant{divider.Double, divider.Single, divider.Filled} {
		variant.Set(v)
		h.Frame()
		if !h.Focused("Publish") {
			t.Fatalf("variant %v lost action focus", v)
		}
	}
}
