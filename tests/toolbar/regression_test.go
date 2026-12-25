package toolbar_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestToolbarSubmenuAutoWidthDoesNotLeakTriggerProbes(t *testing.T) {
	var state toolbar.State
	itemLabel := ui.NewSignal("Export report")
	disabled := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Disabled(disabled).Children(func() {
			toolbar.Toolbar(&state, func() []toolbar.Group {
				return []toolbar.Group{{
					ID: "g",
					Items: []toolbar.Item{{
						ID:        "sub",
						Label:     "Actions",
						Icon:      icons.ChevronDown(),
						ShowLabel: true,
						Children: []menu.MenuGroup{{
							Items: []menu.Entry{{
								ID:    "item",
								Label: itemLabel.Get(),
							}},
						}},
					}},
				}}
			}, toolbar.Options{Label: prop.Str("Bar")})
		})
	}, testkit.WithSize(600, 240), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	measureDisableToggle := func() int {
		b := h.Stats()
		disabled.Set(true)
		h.Frame()
		disabled.Set(false)
		h.Frame()
		return h.Stats().Restyled - b.Restyled
	}

	baseline := measureDisableToggle()
	for i := range 20 {
		if i%2 == 0 {
			itemLabel.Set("Export current workspace report")
		} else {
			itemLabel.Set("Export report")
		}
		h.Frame()
	}
	after := measureDisableToggle()
	if after != baseline {
		t.Fatalf("auto-width submenu leaked trigger probes across label changes: restyled before=%d after=%d", baseline, after)
	}

	// Keep the submenu open while updating label and zoom; panel width must react live.
	itemLabel.Set("Export report")
	h.Frame()
	mustClick(t, h.Tester, "Actions")
	shortW := mustAccess(t, h.Tester, ui.RoleMenu, "Actions").Bounds.W

	itemLabel.Set("Export current workspace report")
	h.SettleFrames(2)
	wideW := mustAccess(t, h.Tester, ui.RoleMenu, "Actions").Bounds.W
	if wideW <= shortW {
		t.Fatalf("open auto-measured submenu width did not track wider label live: short=%.1f wide=%.1f", shortW, wideW)
	}

	h.SetZoom(2.0)
	h.SettleFrames(2)
	zoomedPanel, ok := h.AccessByRole(ui.RoleMenu, "Actions")
	if !ok {
		t.Fatal("submenu closed unexpectedly on zoom change")
	}
	// Tester.Access reports window DIPs (zoom * view DIPs); in view DIPs the
	// clamped panel width must shrink to fit the zoomed 300-DIP viewport.
	if zoomedViewW := zoomedPanel.Bounds.W / 2.0; zoomedViewW >= wideW {
		t.Fatalf("open auto-measured submenu view width did not update live on zoom change: wide=%.1f zoomedView=%.1f", wideW, zoomedViewW)
	}
	h.SetZoom(1.0)
	h.SettleFrames(2)
}

func TestToolbarSubmenuNarrowViewportHonorsMenuCoreFloorAndGutter(t *testing.T) {
	t.Run("nested-wide-prefix-keeps-command-floor", func(t *testing.T) {
		var state toolbar.State
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Children(func() {
				toolbar.Toolbar(&state, func() []toolbar.Group {
					return []toolbar.Group{{
						ID: "g",
						Items: []toolbar.Item{{
							ID:        "sub",
							Label:     "Commands",
							Icon:      icons.ChevronDown(),
							ShowLabel: true,
							Children: []menu.MenuGroup{{
								Items: []menu.Entry{
									{
										ID:     "cmd",
										Prefix: "/workspace-sync-release-artifacts",
										Label:  "Run release sync",
									},
									{
										ID:    "nested",
										Label: "More",
										Children: []menu.MenuGroup{{
											Items: []menu.Entry{{ID: "leaf", Label: "Nested item"}},
										}},
									},
								},
							}},
						}},
					}}
				}, toolbar.Options{Label: prop.Str("Bar")})
			})
		}, testkit.WithSize(480, 260), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		mustClick(t, h.Tester, "Commands")
		panel := mustAccess(t, h.Tester, ui.RoleMenu, "Commands")
		// Without menucore.CommandMinPanelWidth + PanelWidthWithFloor, narrow
		// 480w viewport clamps nested submenus down to (480-28)/2 = 226 DIP,
		// crushing the label beside the wide command prefix.
		if panel.Bounds.W <= 260 {
			t.Fatalf("narrow nested submenu with wide prefix crushed to %.1f DIP (want command floor > 260)", panel.Bounds.W)
		}
	})

	t.Run("nested-without-prefix-uses-menucore-gutter", func(t *testing.T) {
		var state toolbar.State
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Children(func() {
				toolbar.Toolbar(&state, func() []toolbar.Group {
					return []toolbar.Group{{
						ID: "g",
						Items: []toolbar.Item{{
							ID:        "sub",
							Label:     "Actions",
							Icon:      icons.ChevronDown(),
							ShowLabel: true,
							Children: []menu.MenuGroup{{
								Items: []menu.Entry{
									{
										ID:    "wide",
										Label: "Export complete workspace diagnostics archive report",
									},
									{
										ID:    "nested",
										Label: "More",
										Children: []menu.MenuGroup{{
											Items: []menu.Entry{{ID: "leaf", Label: "Nested item"}},
										}},
									},
								},
							}},
						}},
					}}
				}, toolbar.Options{Label: prop.Str("Bar")})
			})
		}, testkit.WithSize(480, 260), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		mustClick(t, h.Tester, "Actions")
		panel := mustAccess(t, h.Tester, ui.RoleMenu, "Actions")
		// menucore reserves 48 DIP nested gutter: (480-48)/2 = 216 DIP.
		if panel.Bounds.W > 217 {
			t.Fatalf("nested submenu ignored menucore 48 DIP gutter: got %.1f DIP, want <= 216", panel.Bounds.W)
		}
	})
}

func TestToolbarInlineButtonUpdatesFaceOnCompactionAndVariantChange(t *testing.T) {
	var state toolbar.State
	showLabel := ui.NewSignal(false)
	variantSig := ui.NewSignal(toolbar.VariantDanger)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Children(func() {
			toolbar.Toolbar(&state, func() []toolbar.Group {
				return []toolbar.Group{{
					ID: "g",
					Items: []toolbar.Item{{
						ID:        "first",
						Label:     "Delete Release",
						Icon:      icons.Trash(),
						ShowLabel: showLabel.Get(),
						Variant:   variantSig.Get(),
					}},
				}}
			}, toolbar.Options{Label: prop.Str("Bar"), Width: 480})
		})
	}, testkit.WithSize(600, 180), testkit.WithReduceMotion(true))
	settleLayout(t, h.Tester)

	// Confirm the button mounted inline in IconOnly mode first.
	compactBtn := mustAccess(t, h.Tester, ui.RoleButton, "Delete Release")
	if compactBtn.Bounds.W > 44 {
		t.Fatalf("expected Delete Release to mount icon-only first, got bounds=%+v", compactBtn.Bounds)
	}

	// Expand the retained inline button to show its label (IconOnly -> false).
	showLabel.Set(true)
	settleLayout(t, h.Tester)

	btn := mustAccess(t, h.Tester, ui.RoleButton, "Delete Release")
	tok := h.Tokens().Peek()
	bgPix := h.Image().RGBAAt(int(btn.Bounds.X+btn.Bounds.W/2), int(btn.Bounds.Y-4))
	gotBorder := h.Image().RGBAAt(int(btn.Bounds.X+btn.Bounds.W/2), int(btn.Bounds.Y))
	if gotBorder == bgPix {
		t.Fatalf("expanded VariantDanger button kept stale icon-only transparent border: border=%v canvas=%v (bounds=%+v)",
			gotBorder, bgPix, btn.Bounds)
	}

	// Switch VariantDanger -> VariantPrimary dynamically on the retained element.
	variantSig.Set(toolbar.VariantPrimary)
	settleLayout(t, h.Tester)
	btn = mustAccess(t, h.Tester, ui.RoleButton, "Delete Release")
	wantPrimary := color.RGBA{R: tok.Action.Primary.R, G: tok.Action.Primary.G, B: tok.Action.Primary.B, A: tok.Action.Primary.A}
	gotFill := h.Image().RGBAAt(int(btn.Bounds.X+4), int(btn.Bounds.Y+4))
	if gotFill != wantPrimary {
		t.Fatalf("dynamically switched VariantPrimary button kept stale VariantDanger fill: got=%v want=%v",
			gotFill, wantPrimary)
	}
}
