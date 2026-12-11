package button_test

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestButtonSelectedSemanticsAndSurfaceAcrossAppearances(t *testing.T) {
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	for _, mode := range modes {
		selected := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Row().Style(s.Padding(16), s.Gap(12)).Children(func() {
				button.IconButton("Home", icons.Home(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Medium,
					SelectedFunc: selected.Get,
					ReduceMotion: true,
				}).OnClick(func() { selected.Set(!selected.Peek()) })
			})
		}, testkit.WithSize(160, 100), testkit.WithMode(mode))

		node := tt.MustAccessByRole(ui.RoleButton, "Home")
		if node.Checked {
			t.Fatalf("mode=%v expected unselected button, got %+v", mode, node)
		}
		imgOff := tt.Image()
		offPix := make([]byte, len(imgOff.Pix))
		copy(offPix, imgOff.Pix)

		tt.MustClick("Home")
		node = tt.MustAccessByRole(ui.RoleButton, "Home")
		if !node.Checked {
			t.Fatalf("mode=%v expected Checked=true after toggle, got %+v", mode, node)
		}
		if bytes.Equal(offPix, tt.Image().Pix) {
			t.Fatalf("mode=%v Selected=true rendered identically to unselected Quiet IconButton", mode)
		}

		// Clearing Selected resets accessibility state cleanly.
		selected.Set(false)
		tt.Frame()
		node = tt.MustAccessByRole(ui.RoleButton, "Home")
		if node.Checked {
			t.Fatalf("mode=%v expected Checked=false after reset, got %+v", mode, node)
		}
	}
}

func TestToggleButtonAndModeButtonIgnoreStyleSelectedOverride(t *testing.T) {
	onOff := ui.NewSignal(false)
	onTrue := ui.NewSignal(true)
	modeOff := ui.NewSignal(false)
	modeOn := ui.NewSignal(true)

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Padding(16), s.Gap(12)).Children(func() {
			button.ToggleButton(onOff, "OffToggle", button.Options{
				Style: button.Style{Selected: true, ReduceMotion: true},
			})
			button.ToggleButton(onTrue, "OnToggle", button.Options{
				Style: button.Style{Selected: false, ReduceMotion: true},
			})
			button.ModeButton(modeOff,
				button.ButtonMode{Label: "Edit"},
				button.ButtonMode{Label: "Preview"},
				button.Style{Selected: true, ReduceMotion: true},
			)
			button.ModeButton(modeOn,
				button.ButtonMode{Label: "Split"},
				button.ButtonMode{Label: "Unified"},
				button.Style{Selected: false, ReduceMotion: true},
			)
		})
	}, testkit.WithSize(480, 120), testkit.WithMode(theme.AppearanceLight))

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
