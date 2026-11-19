package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/card"
)

func TestToolCallIconSettingsDefaultsAndInteractions(t *testing.T) {
	var s toolCallIconSettings
	tt := ui.NewTesterWith(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() { s.render(c) })
	}, 780, 1400, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("en")

	dark := ui.DarkTheme()
	light := ui.LightTheme()

	// Defaults: 13 canonical categories, 8 core categories in 4 quiet hue families, 5 neutral monochrome, 55% intensity.
	if len(toolSemanticCategories) != 13 {
		t.Fatalf("expected 13 canonical categories, got %d", len(toolSemanticCategories))
	}
	if !s.isDefault() || !s.globalEnabled || s.tintedCount() != 8 || s.intensity != defaultToolIconIntensity {
		t.Fatalf("unexpected initial state: default=%v global=%v tinted=%d intensity=%v",
			s.isDefault(), s.globalEnabled, s.tintedCount(), s.intensity)
	}
	if got, want := s.colorForCategory(dark, "read"), card.ToolIconTint(dark, card.ToolIconInspect, float32(defaultToolIconIntensity/100)); got != want {
		t.Fatalf("read tint = %v, want %v", got, want)
	}
	for _, neutralID := range []string{"mcp", "media", "interaction", "system", "other"} {
		if got := s.colorForCategory(dark, neutralID); got != (ui.Color{}) {
			t.Fatalf("%s should default to monochrome, got %v", neutralID, got)
		}
	}
	if !tt.HasText("On · 8/13 · 55%") || !tt.HasText("Tint intensity") || !tt.HasText("Core tool heads") {
		t.Fatalf("missing default settings copy: %v", tt.Texts())
	}

	// Adjusting global tint intensity scales resting colors down to 0% monochrome and up to 100% full tone.
	if _, ok := tt.AccessByRole(ui.RoleSlider, "Tint intensity"); !ok {
		t.Fatal("missing Tint intensity slider")
	}
	s.intensity = 100
	tt.Frame()
	if got, want := s.colorForCategory(dark, "read"), card.ToolIconColor(dark, card.ToolIconInspect); got != want {
		t.Fatalf("100%% intensity should equal full ToolIconColor, got %v want %v", got, want)
	}
	if s.isDefault() || !tt.HasText("100%") {
		t.Fatalf("100%% intensity should mark non-default and update readout: %v", tt.Texts())
	}
	s.intensity = 0
	tt.Frame()
	if got := s.colorForCategory(dark, "read"); got != (ui.Color{}) {
		t.Fatalf("0%% intensity should zero all category tints, got %v", got)
	}
	if !tt.HasText("Off · Monochrome") {
		t.Fatalf("0%% intensity should show Off · Monochrome preview state: %v", tt.Texts())
	}
	s.intensity = defaultToolIconIntensity
	tt.Frame()

	// Pick a curated swatch (Moss) for default-neutral MCP / Extension directly in one click.
	moss, ok := tt.AccessByRole(ui.RoleRadio, "MCP / Extension · Moss")
	if !ok {
		t.Fatal("missing Moss swatch radio for MCP / Extension")
	}
	tt.ClickAt(moss.Bounds.X+moss.Bounds.W/2, moss.Bounds.Y+moss.Bounds.H/2)
	mcpIdx := toolSemanticCategoryIndex("mcp")
	if s.tones[mcpIdx] != card.ToolIconMoss {
		t.Fatalf("mcp tone = %v, want ToolIconMoss", s.tones[mcpIdx])
	}
	if got, want := s.colorForCategory(light, "mcp"), card.ToolIconTint(light, card.ToolIconMoss, float32(defaultToolIconIntensity/100)); got != want {
		t.Fatalf("mcp light tint after swatch = %v, want %v", got, want)
	}
	if s.tintedCount() != 9 || !tt.HasText("On · 9/13 · 55%") {
		t.Fatalf("expected 9/13 tinted after tinting MCP, got %d (%v)", s.tintedCount(), tt.Texts())
	}

	// Turn off tinting for Thinking alone by clicking its Neutral ("None") swatch.
	thinkNone, ok := tt.AccessByRole(ui.RoleRadio, "Thinking · None")
	if !ok {
		t.Fatal("missing None swatch radio for Thinking")
	}
	tt.ClickAt(thinkNone.Bounds.X+thinkNone.Bounds.W/2, thinkNone.Bounds.Y+thinkNone.Bounds.H/2)
	if got := s.colorForCategory(dark, "think"); got != (ui.Color{}) {
		t.Fatalf("thinking should be monochrome after clicking None, got %v", got)
	}

	// Master switch turns all tinting off at once.
	master, ok := tt.AccessByRole(ui.RoleSwitch, "Enable tool icon tinting")
	if !ok {
		t.Fatal("missing global master switch")
	}
	tt.ClickAt(master.Bounds.X+master.Bounds.W/2, master.Bounds.Y+master.Bounds.H/2)
	if s.globalEnabled {
		t.Fatal("master switch did not disable tinting")
	}
	if !tt.HasText("Off · Monochrome") {
		t.Fatalf("preview did not reflect disabled state: %v", tt.Texts())
	}
	if got := s.colorForCategory(dark, "edit"); got != (ui.Color{}) {
		t.Fatalf("global off should zero every category tint, got %v", got)
	}

	// Reset defaults restores master toggle, 55% intensity, and all 13 default tones.
	mustClick(t, tt, "Reset defaults")
	if !s.isDefault() || !s.globalEnabled || s.intensity != defaultToolIconIntensity || s.tones[mcpIdx] != card.ToolIconNeutral || s.tintedCount() != 8 {
		t.Fatalf("reset did not restore defaults: default=%v global=%v intensity=%v mcp=%v tinted=%d",
			s.isDefault(), s.globalEnabled, s.intensity, s.tones[mcpIdx], s.tintedCount())
	}
}

func TestToolCallIconSettingsBilingualAndNarrowLayouts(t *testing.T) {
	if err := galleryfont.Register(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		locale string
		width  int
		dark   bool
		want   string
	}{
		{"en-wide-dark", "en", 780, true, "Tint intensity"},
		{"zh-wide-dark", "zh-Hans", 780, true, "染色浓度"},
		{"en-narrow-light", "en", 360, false, "Core tool heads"},
		{"zh-narrow-light", "zh-Hans", 360, false, "常用工具头"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s toolCallIconSettings
			theme := ui.LightTheme()
			if tc.dark {
				theme = ui.DarkTheme()
			}
			theme.Font = galleryfont.Family
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(theme)
				ui.Column(c).Fill().Background(theme.Background).Padding(16).Children(func() { s.render(c) })
			}, tc.width, 1400, ui.TesterOptions{
				Preferences: ui.Preferences{ReduceMotion: true},
			})
			tt.SetLocale(tc.locale)
			if !tt.HasText(tc.want) {
				t.Fatalf("missing %q in %s: %v", tc.want, tc.name, tt.Texts())
			}
			shot(t, tt, "toolcall06-"+tc.name)
		})
	}
}
