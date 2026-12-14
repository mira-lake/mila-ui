package surface_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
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
			Label:        prop.Str("Static popover"),
			Width:        240,
		}, nil)

		// Constant-returning closures must not emit StaticEffects.
		surface.Banner(surface.BannerOptions{
			Tone:    func() surface.BannerTone { return surface.BannerInfo },
			Title:   prop.Str("Constant title"),
			Message: prop.Str("Constant message"),
		})
		surface.Dialog(open, surface.DialogOptions{
			Title:       prop.Str("Constant dialog"),
			Description: prop.Str("Constant desc"),
			Width:       420,
		}, nil, nil, nil)
		theme.WithReducedMotion(ui.NewSignal(true), func() {
			surface.Drawer(open, surface.DrawerOptions{
				Title: prop.Str("Constant drawer"),
			}, nil, nil, nil)
		})
	}, testkit.WithSize(320, 200))

	if tt.HasText("Constant dialog") || tt.HasText("Constant drawer") || tt.HasText("Static popover") {
		t.Fatal("unexpected open modal or popover rendered for nil/closed bindings")
	}
	if !tt.HasText("Constant title") || !tt.HasText("Constant message") {
		t.Fatalf("missing constant-closure banner texts: %v", tt.Texts())
	}
}

func TestSurfaceDisabledContract(t *testing.T) {
	t.Run("PanelHeader", func(t *testing.T) {
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return surface.PanelHeader(surface.PanelHeaderOptions{
					Title:    prop.Str("Inspector"),
					Status:   prop.Str("Ready"),
					OnExpand: func() { fires++ },
					OnClose:  func() { fires++ },
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				h.SetMode(theme.AppearanceDark)
			},
			Trigger: func(h *testkit.Harness) {
				h.MustClickRole(ui.RoleButton, "关闭面板")
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("Banner", func(t *testing.T) {
		fires := 0
		tone := ui.NewSignal(surface.BannerInfo)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return surface.Banner(surface.BannerOptions{
					Tone:    tone.Get,
					Title:   prop.Str("Notice"),
					Message: prop.Str("Action required"),
					Actions: func() {
						ui.Button("Retry").OnClick(func() { fires++ })
					},
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				tone.Set(surface.BannerWarning)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				h.MustClickRole(ui.RoleButton, "Retry")
			},
			Fires: func() int { return fires },
		})
	})
}
