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
	}, 780, 1280, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("en")

	dark := ui.DarkTheme()
	light := ui.LightTheme()

	// Defaults: 13 canonical categories, 9 core categories tinted, 4 neutral event categories monochrome.
	if len(toolSemanticCategories) != 13 {
		t.Fatalf("expected 13 canonical categories, got %d", len(toolSemanticCategories))
	}
	if !s.isDefault() || !s.globalEnabled || s.tintedCount() != 9 {
		t.Fatalf("unexpected initial state: default=%v global=%v tinted=%d", s.isDefault(), s.globalEnabled, s.tintedCount())
	}
	if got, want := s.colorForCategory(dark, "read"), card.ToolIconColor(dark, card.ToolIconInspect); got != want {
		t.Fatalf("read tint = %v, want %v", got, want)
	}
	if got, want := s.colorForCategory(dark, "web"), card.ToolIconColor(dark, card.ToolIconTeal); got != want {
		t.Fatalf("web tint = %v, want %v", got, want)
	}
	if got, want := s.colorForCategory(dark, "mcp"), card.ToolIconColor(dark, card.ToolIconIndigo); got != want {
		t.Fatalf("mcp tint = %v, want %v", got, want)
	}
	for _, neutralID := range []string{"media", "interaction", "system", "other"} {
		if got := s.colorForCategory(dark, neutralID); got != (ui.Color{}) {
			t.Fatalf("%s should default to monochrome, got %v", neutralID, got)
		}
	}
	if !tt.HasText("On · 9/13 tinted") || !tt.HasText("Core tool heads") || !tt.HasText("Media, interaction & system events") {
		t.Fatalf("missing default flat settings copy: %v", tt.Texts())
	}

	// Pick a different curated swatch (Moss) for MCP / Extension directly in one click.
	moss, ok := tt.AccessByRole(ui.RoleRadio, "MCP / Extension · Moss")
	if !ok {
		t.Fatal("missing Moss swatch radio for MCP / Extension")
	}
	tt.ClickAt(moss.Bounds.X+moss.Bounds.W/2, moss.Bounds.Y+moss.Bounds.H/2)
	mcpIdx := toolSemanticCategoryIndex("mcp")
	if s.tones[mcpIdx] != card.ToolIconMoss {
		t.Fatalf("mcp tone = %v, want ToolIconMoss", s.tones[mcpIdx])
	}
	if got, want := s.colorForCategory(light, "mcp"), card.ToolIconColor(light, card.ToolIconMoss); got != want {
		t.Fatalf("mcp light tint after swatch = %v, want %v", got, want)
	}
	if s.isDefault() {
		t.Fatal("settings should no longer report default after swatch change")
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
	if s.tintedCount() != 8 || !tt.HasText("On · 8/13 tinted") {
		t.Fatalf("expected 8/13 tinted after clearing Thinking, got %d (%v)", s.tintedCount(), tt.Texts())
	}

	// Tint a default-neutral category (Media & artifact -> Sand).
	mediaSand, ok := tt.AccessByRole(ui.RoleRadio, "Media & artifact · Sand")
	if !ok {
		t.Fatal("missing Sand swatch radio for Media & artifact")
	}
	tt.ClickAt(mediaSand.Bounds.X+mediaSand.Bounds.W/2, mediaSand.Bounds.Y+mediaSand.Bounds.H/2)
	if got, want := s.colorForCategory(dark, "media"), card.ToolIconColor(dark, card.ToolIconSand); got != want {
		t.Fatalf("media tint = %v, want %v", got, want)
	}
	if s.tintedCount() != 9 {
		t.Fatalf("expected 9/13 tinted after tinting Media, got %d", s.tintedCount())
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

	// Reset defaults restores master toggle and all 13 default tones.
	mustClick(t, tt, "Reset defaults")
	if !s.isDefault() || !s.globalEnabled || s.tones[mcpIdx] != card.ToolIconIndigo || s.tintedCount() != 9 {
		t.Fatalf("reset did not restore defaults: default=%v global=%v mcp=%v tinted=%d",
			s.isDefault(), s.globalEnabled, s.tones[mcpIdx], s.tintedCount())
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
		{"en-wide-dark", "en", 780, true, "Enable tool icon tinting"},
		{"zh-wide-dark", "zh-Hans", 780, true, "启用工具卡图标染色"},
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
			}, tc.width, 1280, ui.TesterOptions{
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
