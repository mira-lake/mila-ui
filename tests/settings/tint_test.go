package settings_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTintRowLocalFollowsGlobalOverridesAndResets(t *testing.T) {
	globalTint := theme.TintPercent(75)
	var localTint theme.Tint
	var edit settings.SliderEdit
	changes, commits, resets := 0, 0, 0

	tt := ui.NewTester(func(c *ui.Context) {
		app := theme.NewAppearance(theme.AppearanceOptions{Tint: globalTint})
		theme.Adopt(c, app)
		settings.Section(c.Key("local"), settings.SectionOptions{Title: "Appearance"}, func(s *settings.Scope) {
			s.TintRow(c.Key("tint"), &edit, &localTint, settings.TintRowOptions{
				Title:      "Icon concentration",
				ResetLabel: "Reset tint",
				OnChange:   func() { changes++ },
				OnCommit:   func() { commits++ },
				OnReset:    func() { resets++ },
			})
		})
	}, 640, 320)
	tt.SetLocale("en")

	// Unset local tint tracks tok.DefaultTint (75%) and displays "Follow global 75%".
	if !tt.HasText("Follow global 75%") {
		t.Fatalf("expected Follow global 75%% readout, got %v", tt.Texts())
	}
	if !tt.HasText("Monochrome 0%") || !tt.HasText("Default 40%") || !tt.HasText("Vivid 100%") {
		t.Fatalf("expected 3-stop reference scale, got %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Icon concentration · Reset tint"); ok {
		t.Fatal("reset button should be hidden while local tint is unset")
	}

	// Updating global tint immediately updates the unset local tint readout.
	globalTint = theme.TintPercent(25)
	tt.Frame()
	if !tt.HasText("Follow global 25%") {
		t.Fatalf("expected unset local tint to track global 25%%, got %v", tt.Texts())
	}
	if localTint.IsSet() {
		t.Fatal("local tint should remain unset while tracking global")
	}

	// Dragging the slider writes an explicit theme.TintPercent(v) and shows Reset.
	a, ok := tt.AccessByRole(ui.RoleSlider, "Icon concentration")
	if !ok {
		t.Fatal("missing tint slider")
	}
	r := a.Bounds
	x := func(pct float32) float32 { return r.X + r.W*pct/100 }
	y := r.Y + r.H/2

	tt.Press(x(25), y)
	tt.Move(x(60), y)
	if !localTint.IsSet() || localTint != theme.TintPercent(60) {
		t.Fatalf("during drag localTint = %+v (%.0f%%), want explicit 60%%", localTint, localTint.Percent(0))
	}
	if !tt.HasText("60%") {
		t.Fatalf("expected explicit 60%% readout during drag, got %v", tt.Texts())
	}
	tt.Release(x(80), y)
	if !localTint.IsSet() || localTint != theme.TintPercent(80) {
		t.Fatalf("after release localTint = %+v (%.0f%%), want explicit 80%%", localTint, localTint.Percent(0))
	}
	if !tt.HasText("80%") {
		t.Fatalf("expected explicit 80%% readout after release, got %v", tt.Texts())
	}
	if changes == 0 || commits == 0 {
		t.Fatalf("expected OnChange (%d) and OnCommit (%d) to fire", changes, commits)
	}

	// Changing global tint does NOT overwrite the explicit local override.
	globalTint = theme.TintPercent(15)
	tt.Frame()
	if !tt.HasText("80%") || localTint != theme.TintPercent(80) {
		t.Fatalf("explicit local tint should stay 80%% when global changes, got %v", tt.Texts())
	}

	// Clicking Reset clears *tint back to theme.Tint{} and re-links immediately to global (15%).
	resetBtn, ok := tt.AccessByRole(ui.RoleButton, "Icon concentration · Reset tint")
	if !ok {
		t.Fatal("expected reset button when local tint is explicit")
	}
	tt.ClickAt(resetBtn.Bounds.X+resetBtn.Bounds.W/2, resetBtn.Bounds.Y+resetBtn.Bounds.H/2)
	if localTint.IsSet() {
		t.Fatalf("expected localTint cleared to unset after reset, got %+v", localTint)
	}
	if resets != 1 {
		t.Fatalf("resets = %d, want 1", resets)
	}
	if !tt.HasText("Follow global 15%") {
		t.Fatalf("expected immediate re-link to Follow global 15%%, got %v", tt.Texts())
	}
}

func TestTintRowGlobalDefaultReadoutBilingualAndReset(t *testing.T) {
	var globalTint theme.Tint
	var edit settings.SliderEdit
	resets := 0

	tt := ui.NewTester(func(c *ui.Context) {
		app := theme.NewAppearance(theme.AppearanceOptions{Tint: globalTint})
		theme.Adopt(c, app)
		settings.TintRow(c.Key("global-tint"), &edit, &globalTint, settings.TintRowOptions{
			Global:     true,
			ResetLabel: "Reset default",
			OnReset:    func() { resets++ },
		})
	}, 640, 320)
	tt.SetLocale("en")

	// Global unset tracks 40% and shows "Default 40%" (never "Follow global").
	if !tt.HasText("Color concentration") {
		t.Fatalf("expected default English title, got %v", tt.Texts())
	}
	if !tt.HasText("Default 40%") {
		t.Fatalf("expected Default 40%% readout in Global mode, got %v", tt.Texts())
	}
	if tt.HasText("Follow global 40%") {
		t.Fatalf("Global mode must never display Follow global, got %v", tt.Texts())
	}

	// Switch to Simplified Chinese locale.
	tt.SetLocale("zh-Hans")
	if !tt.HasText("染色浓度") || !tt.HasText("默认 40%") || !tt.HasText("单色 0%") || !tt.HasText("鲜明 100%") {
		t.Fatalf("expected zh-Hans default strings, got %v", tt.Texts())
	}
	if tt.HasText("跟随全局 40%") {
		t.Fatalf("Global mode must never display 跟随全局, got %v", tt.Texts())
	}

	// Click slider track to write explicit 90%, then reset back to unset.
	a, ok := tt.AccessByRole(ui.RoleSlider, "染色浓度")
	if !ok {
		t.Fatal("missing global tint slider")
	}
	r := a.Bounds
	tt.ClickAt(r.X+r.W*0.90, r.Y+r.H/2)
	if !globalTint.IsSet() || globalTint != theme.TintPercent(90) {
		t.Fatalf("globalTint = %+v (%.0f%%), want explicit 90%%", globalTint, globalTint.Percent(0))
	}
	if !tt.HasText("90%") {
		t.Fatalf("expected 90%% readout, got %v", tt.Texts())
	}

	resetBtn, ok := tt.AccessByRole(ui.RoleButton, "染色浓度 · Reset default")
	if !ok {
		t.Fatal("expected reset button for explicit global tint")
	}
	tt.ClickAt(resetBtn.Bounds.X+resetBtn.Bounds.W/2, resetBtn.Bounds.Y+resetBtn.Bounds.H/2)
	if globalTint.IsSet() || resets != 1 {
		t.Fatalf("expected globalTint cleared and resets=1, got %+v resets=%d", globalTint, resets)
	}
	if !tt.HasText("默认 40%") {
		t.Fatalf("expected 默认 40%% after reset, got %v", tt.Texts())
	}
}

func TestTintRowDisabledStateBlocksEdits(t *testing.T) {
	tint := theme.TintPercent(60)
	var edit settings.SliderEdit
	changes, resets := 0, 0

	tt := ui.NewTester(func(c *ui.Context) {
		app := theme.NewAppearance(theme.AppearanceOptions{})
		theme.Adopt(c, app)
		settings.Section(c.Key("sec"), settings.SectionOptions{Title: "Disabled"}, func(s *settings.Scope) {
			s.TintRow(c.Key("tint"), &edit, &tint, settings.TintRowOptions{
				Title:      "Disabled tint",
				Disabled:   true,
				ResetLabel: "Reset disabled",
				OnChange:   func() { changes++ },
				OnReset:    func() { resets++ },
			})
		})
	}, 640, 320)

	a, ok := tt.AccessByRole(ui.RoleSlider, "Disabled tint")
	if !ok {
		t.Fatal("missing disabled tint slider")
	}
	if !a.Disabled {
		t.Fatal("expected tint slider to be disabled")
	}
	tt.ClickAt(a.Bounds.X+a.Bounds.W*0.2, a.Bounds.Y+a.Bounds.H/2)
	if tint != theme.TintPercent(60) || changes != 0 {
		t.Fatalf("disabled tint slider should ignore pointer input, got %.0f%% changes=%d", tint.Percent(0), changes)
	}

	resetBtn, ok := tt.AccessByRole(ui.RoleButton, "Disabled tint · Reset disabled")
	if !ok || !resetBtn.Disabled {
		t.Fatalf("expected disabled reset button, got ok=%t disabled=%t", ok, resetBtn.Disabled)
	}
	tt.ClickAt(resetBtn.Bounds.X+resetBtn.Bounds.W/2, resetBtn.Bounds.Y+resetBtn.Bounds.H/2)
	if !tint.IsSet() || resets != 0 {
		t.Fatalf("disabled reset button should not clear tint, got %+v resets=%d", tint, resets)
	}
}
