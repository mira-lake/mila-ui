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
	}, 780, 1080, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("en")

	dark := ui.DarkTheme()
	light := ui.LightTheme()

	// Defaults: 4 built-in semantic groups active, system unassigned (monochrome).
	if !s.isDefault() || !s.globalEnabled || len(s.groups) != 4 {
		t.Fatalf("unexpected initial state: default=%v global=%v groups=%d", s.isDefault(), s.globalEnabled, len(s.groups))
	}
	if got, want := s.colorForCategory(dark, "read"), card.ToolIconColor(dark, card.ToolIconInspect); got != want {
		t.Fatalf("read tint = %v, want %v", got, want)
	}
	if got := s.colorForCategory(dark, "system"); got != (ui.Color{}) {
		t.Fatalf("unassigned system category should stay monochrome, got %v", got)
	}
	if !tt.HasText("Tinting on") || !tt.HasText("Inspect & read") || !tt.HasText("Unassigned (monochrome): Approval & system") {
		t.Fatalf("missing default colors-tab copy: %v", tt.Texts())
	}

	// Pick a different curated swatch (Teal) for Inspect & read.
	swatch, ok := tt.AccessByRole(ui.RoleRadio, "Inspect & read · Teal")
	if !ok {
		t.Fatalf("missing Teal swatch radio for Inspect & read")
	}
	tt.ClickAt(swatch.Bounds.X+swatch.Bounds.W/2, swatch.Bounds.Y+swatch.Bounds.H/2)
	if s.groups[0].tone != card.ToolIconTeal {
		t.Fatalf("group tone = %v, want ToolIconTeal", s.groups[0].tone)
	}
	if got, want := s.colorForCategory(light, "read"), card.ToolIconColor(light, card.ToolIconTeal); got != want {
		t.Fatalf("read light tint after swatch = %v, want %v", got, want)
	}
	if s.isDefault() {
		t.Fatal("settings should no longer report default after swatch change")
	}

	// Pause just the Inspect & read group while leaving other groups active.
	grpSwitch, ok := tt.AccessByRole(ui.RoleSwitch, "Enable tinting for Inspect & read")
	if !ok {
		t.Fatal("missing per-group switch")
	}
	tt.ClickAt(grpSwitch.Bounds.X+grpSwitch.Bounds.W/2, grpSwitch.Bounds.Y+grpSwitch.Bounds.H/2)
	if s.groups[0].enabled {
		t.Fatal("per-group switch did not pause Inspect & read")
	}
	if got := s.colorForCategory(dark, "read"); got != (ui.Color{}) {
		t.Fatalf("paused group should render monochrome, got %v", got)
	}
	if got := s.colorForCategory(dark, "edit"); got == (ui.Color{}) {
		t.Fatal("other active groups should remain tinted")
	}

	// Picking a tinted swatch re-enables the paused group.
	indigo, ok := tt.AccessByRole(ui.RoleRadio, "Inspect & read · Indigo")
	if !ok {
		t.Fatal("missing Indigo swatch")
	}
	tt.ClickAt(indigo.Bounds.X+indigo.Bounds.W/2, indigo.Bounds.Y+indigo.Bounds.H/2)
	if !s.groups[0].enabled || s.groups[0].tone != card.ToolIconIndigo {
		t.Fatalf("picking color swatch should re-enable group, got enabled=%v tone=%v", s.groups[0].enabled, s.groups[0].tone)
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
	// Turn master back on for Tab 2 checks.
	tt.ClickAt(master.Bounds.X+master.Bounds.W/2, master.Bounds.Y+master.Bounds.H/2)
	if !s.globalEnabled {
		t.Fatal("master switch did not re-enable tinting")
	}

	// Switch to Tab 2: Semantic groups.
	mustClick(t, tt, "Semantic groups")
	if s.tab != "groups" {
		t.Fatalf("tab = %q, want groups", s.tab)
	}

	// Create a new custom group and verify it auto-picks an unused curated tone.
	nameField, ok := tt.AccessByRole(ui.RoleTextField, "New semantic group")
	if !ok {
		t.Fatal("missing new semantic group input")
	}
	tt.ClickAt(nameField.Bounds.X+12, nameField.Bounds.Y+nameField.Bounds.H/2)
	tt.Type("High risk")
	mustClick(t, tt, "Add group")
	if len(s.groups) != 5 {
		t.Fatalf("expected 5 groups after add, got %d", len(s.groups))
	}
	custom := s.groups[4]
	if custom.customName != "High risk" || custom.tone == card.ToolIconNeutral || !custom.enabled {
		t.Fatalf("unexpected custom group: %+v", custom)
	}
	if !tt.HasText("High risk · 0") {
		t.Fatalf("missing custom group chip: %v", tt.Texts())
	}

	// Reassign Shell command into the new High risk group via native picker.Select.
	cmdPicker, ok := tt.AccessByRole(ui.RoleGroup, "Assign group for Shell command")
	if !ok {
		t.Fatal("missing Shell command assignment picker")
	}
	tt.ClickAt(cmdPicker.Bounds.X+cmdPicker.Bounds.W/2, cmdPicker.Bounds.Y+cmdPicker.Bounds.H/2)
	tt.Frame()
	opt, ok := tt.AccessByRole(ui.RoleOption, "High risk")
	if !ok {
		t.Fatalf("missing High risk option in select popup: %v", tt.Texts())
	}
	tt.ClickAt(opt.Bounds.X+opt.Bounds.W/2, opt.Bounds.Y+opt.Bounds.H/2)
	tt.Frame()
	cmdIdx := toolSemanticCategoryIndex("command")
	if s.assignments[cmdIdx] != custom.id {
		t.Fatalf("command assignment = %q, want %q", s.assignments[cmdIdx], custom.id)
	}
	if got, want := s.colorForCategory(dark, "command"), card.ToolIconColor(dark, custom.tone); got != want {
		t.Fatalf("command tint = %v, want %v", got, want)
	}

	// Delete the custom group and confirm Shell command safely returns to unassigned neutral.
	mustClick(t, tt, "Delete High risk group")
	if len(s.groups) != 4 {
		t.Fatalf("expected 4 groups after delete, got %d", len(s.groups))
	}
	if s.assignments[cmdIdx] != toolIconGroupNone {
		t.Fatalf("deleted group member should reset to %q, got %q", toolIconGroupNone, s.assignments[cmdIdx])
	}
	if got := s.colorForCategory(dark, "command"); got != (ui.Color{}) {
		t.Fatalf("unassigned command should be monochrome, got %v", got)
	}

	// Reset defaults restores all groups, tones, and assignments.
	mustClick(t, tt, "Reset defaults")
	if !s.isDefault() || s.assignments[cmdIdx] != "execute" || s.groups[0].tone != card.ToolIconInspect {
		t.Fatalf("reset did not restore defaults: default=%v cmd=%q firstTone=%v", s.isDefault(), s.assignments[cmdIdx], s.groups[0].tone)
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
		{"en-narrow-light", "en", 360, false, "Group colors"},
		{"zh-narrow-light", "zh-Hans", 360, false, "分组上色"},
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
			}, tc.width, 980, ui.TesterOptions{
				Preferences: ui.Preferences{ReduceMotion: true},
			})
			tt.SetLocale(tc.locale)
			if !tt.HasText(tc.want) {
				t.Fatalf("missing %q in %s: %v", tc.want, tc.name, tt.Texts())
			}
			shot(t, tt, "toolcall06-"+tc.name+"-colors")
			s.tab = "groups"
			tt.Frame()
			if len(tt.Texts()) == 0 {
				t.Fatalf("empty groups tab in %s", tc.name)
			}
			shot(t, tt, "toolcall06-"+tc.name+"-groups")
		})
	}
}
