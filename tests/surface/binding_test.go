package surface_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestMissingBindingAndConstantClosures(t *testing.T) {
	var typedNilAnchor *ui.Signal[ui.Element]
	open := ui.NewSignal(false)

	tt := testkit.New(t, func() {
		surface.Surface(nil, surface.Options{}, nil, nil, nil, nil)
		surface.Dialog(nil, surface.DialogOptions{}, nil, nil, nil)
		surface.AlertDialog(nil, surface.DialogOptions{}, nil, nil, nil)
		surface.Drawer(nil, surface.DrawerOptions{}, nil, nil, nil)
		surface.Popover(ui.Element{}, nil, nil)
		surface.PopoverWith(ui.Element{}, open, surface.PopoverOptions{
			AnchorReader: typedNilAnchor,
			LabelFunc:    func() string { return "Static popover" },
			WidthFunc:    func() float32 { return 240 },
		}, nil)

		// Constant-returning closures must not emit StaticEffects.
		surface.Banner(surface.BannerOptions{
			ToneFunc:     func() surface.BannerTone { return surface.BannerInfo },
			TitleFunc:    func() string { return "Constant title" },
			MessageFunc:  func() string { return "Constant message" },
			HideIconFunc: func() bool { return false },
		})
		surface.Dialog(open, surface.DialogOptions{
			TitleFunc:       func() string { return "Constant dialog" },
			DescriptionFunc: func() string { return "Constant desc" },
			WidthFunc:       func() float32 { return 420 },
		}, nil, nil, nil)
		surface.Drawer(open, surface.DrawerOptions{
			TitleFunc:        func() string { return "Constant drawer" },
			ReduceMotionFunc: func() bool { return true },
		}, nil, nil, nil)
	}, testkit.WithSize(320, 200))

	if tt.HasText("Constant dialog") || tt.HasText("Constant drawer") || tt.HasText("Static popover") {
		t.Fatal("unexpected open modal or popover rendered for nil/closed bindings")
	}
	if !tt.HasText("Constant title") || !tt.HasText("Constant message") {
		t.Fatalf("missing constant-closure banner texts: %v", tt.Texts())
	}
}
