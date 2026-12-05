package button_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestButtonSelectedSemanticsAndSurfaceAcrossAppearances(t *testing.T) {
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	for _, mode := range modes {
		selected := false
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
			ui.Row(c).Padding(16).Gap(12).Children(func() {
				c.Key("rail-home")
				button.IconButton(c, "Home", icons.Home(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Medium,
					Selected:     selected,
					ReduceMotion: true,
				}).OnClick(func() { selected = !selected })
			})
		}, 160, 100)

		node, ok := tt.AccessByRole(ui.RoleButton, "Home")
		if !ok || node.Checked {
			t.Fatalf("mode=%v expected unselected button, got %+v", mode, node)
		}
		imgOff := tt.Image()
		offPix := make([]byte, len(imgOff.Pix))
		copy(offPix, imgOff.Pix)

		if err := tt.Click("Home"); err != nil {
			t.Fatalf("mode=%v click Home: %v", mode, err)
		}
		node, ok = tt.AccessByRole(ui.RoleButton, "Home")
		if !ok || !node.Checked {
			t.Fatalf("mode=%v expected Checked=true after toggle, got %+v", mode, node)
		}
		if bytes.Equal(offPix, tt.Image().Pix) {
			t.Fatalf("mode=%v Selected=true rendered identically to unselected Quiet IconButton", mode)
		}

		// Clearing Selected resets accessibility state cleanly.
		selected = false
		tt.Frame()
		node, ok = tt.AccessByRole(ui.RoleButton, "Home")
		if !ok || node.Checked {
			t.Fatalf("mode=%v expected Checked=false after reset, got %+v", mode, node)
		}
	}
}

func TestToggleButtonAndModeButtonIgnoreStyleSelectedOverride(t *testing.T) {
	onOff := false
	onTrue := true
	modeOff := false
	modeOn := true

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).Padding(16).Gap(12).Children(func() {
			c.Key("toggle-off-sel")
			button.ToggleButton(c, &onOff, "OffToggle", button.Options{
				Style: button.Style{Selected: true, ReduceMotion: true},
			})
			c.Key("toggle-on-nosel")
			button.ToggleButton(c, &onTrue, "OnToggle", button.Options{
				Style: button.Style{Selected: false, ReduceMotion: true},
			})
			c.Key("mode-off-sel")
			button.ModeButton(c, &modeOff,
				button.ButtonMode{Label: "Edit"},
				button.ButtonMode{Label: "Preview"},
				button.Style{Selected: true, ReduceMotion: true},
			)
			c.Key("mode-on-nosel")
			button.ModeButton(c, &modeOn,
				button.ButtonMode{Label: "Split"},
				button.ButtonMode{Label: "Unified"},
				button.Style{Selected: false, ReduceMotion: true},
			)
		})
	}, 480, 120)

	if node, ok := tt.AccessByRole(ui.RoleToggleButton, "OffToggle"); !ok || node.Checked {
		t.Fatalf("ToggleButton(on=false, Style.Selected=true) reported ok=%v checked=%v, want (true, false)", ok, node.Checked)
	}
	if node, ok := tt.AccessByRole(ui.RoleToggleButton, "OnToggle"); !ok || !node.Checked {
		t.Fatalf("ToggleButton(on=true, Style.Selected=false) reported ok=%v checked=%v, want (true, true)", ok, node.Checked)
	}
	if node, ok := tt.AccessByRole(ui.RoleToggleButton, "Edit，切换到Preview"); !ok || node.Checked {
		t.Fatalf("ModeButton(second=false, Style.Selected=true) reported ok=%v checked=%v, want (true, false)", ok, node.Checked)
	}
	if node, ok := tt.AccessByRole(ui.RoleToggleButton, "Unified，切换到Split"); !ok || !node.Checked {
		t.Fatalf("ModeButton(second=true, Style.Selected=false) reported ok=%v checked=%v, want (true, true)", ok, node.Checked)
	}
}
