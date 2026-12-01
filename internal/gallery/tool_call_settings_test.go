package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToolCallIconSettingsDefaultsAndInteractions(t *testing.T) {
	var s toolCallIconSettings
	tt := ui.NewTesterWith(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() { s.render(c) })
	}, 780, 2200, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("en")

	dark := ui.DarkTheme()
	light := ui.LightTheme()

	// Defaults: outlined single cards, contained group, 13 categories, 8 tinted, 40% intensity.
	if len(toolSemanticCategories) != 13 {
		t.Fatalf("expected 13 canonical categories, got %d", len(toolSemanticCategories))
	}
	if !s.isDefault() || !s.globalEnabled || s.busyIconAccentEnabled() || s.tintedCount() != 8 || s.tint.IsSet() ||
		s.selectedCardStyle() != card.ToolCallOutlined || s.selectedGroupStyle() != card.ToolGroupContained {
		t.Fatalf("unexpected initial state: default=%v global=%v tinted=%d tint=%v card=%v group=%v",
			s.isDefault(), s.globalEnabled, s.tintedCount(), s.tint, s.cardStyle, s.groupStyle)
	}
	if got, want := categoryColor(&s, dark, "read"), testIconTint(dark, card.ToolIconInspect, float32(defaultToolIconIntensity/100)); got != want {
		t.Fatalf("read tint = %v, want %v", got, want)
	}
	for _, neutralID := range []string{"mcp", "media", "interaction", "system", "other"} {
		if got := categoryColor(&s, dark, neutralID); got != (ui.Color{}) {
			t.Fatalf("%s should default to monochrome, got %v", neutralID, got)
		}
	}
	if !tt.HasText("On · 8/13 · 40%") || !tt.HasText("Tint intensity") || !tt.HasText("Vivid 100%") || !tt.HasText("Core tool heads") {
		t.Fatalf("missing default settings copy: %v", tt.Texts())
	}

	// Both defaults lead their RadioCards groups.
	outlined, ok := tt.AccessByRole(ui.RoleRadio, "Outlined")
	quiet, quietOK := tt.AccessByRole(ui.RoleRadio, "Quiet")
	if !ok || !quietOK || !outlined.Checked || outlined.Bounds.X >= quiet.Bounds.X {
		t.Fatalf("Outlined should be selected before Quiet: outlined=%+v quiet=%+v", outlined, quiet)
	}
	contained, ok := tt.AccessByRole(ui.RoleRadio, "Contained")
	separated, separatedOK := tt.AccessByRole(ui.RoleRadio, "Separated")
	if !ok || !separatedOK || !contained.Checked || contained.Bounds.X >= separated.Bounds.X {
		t.Fatalf("Contained should be selected before Separated: contained=%+v separated=%+v", contained, separated)
	}

	tt.ClickAt(quiet.Bounds.X+quiet.Bounds.W/2, quiet.Bounds.Y+quiet.Bounds.H/2)
	if s.selectedCardStyle() != card.ToolCallQuiet || s.isDefault() {
		t.Fatalf("expected Quiet style to activate and mark non-default, got %v (default=%v)", s.cardStyle, s.isDefault())
	}
	separated, _ = tt.AccessByRole(ui.RoleRadio, "Separated")
	tt.ClickAt(separated.Bounds.X+separated.Bounds.W/2, separated.Bounds.Y+separated.Bounds.H/2)
	if s.selectedGroupStyle() != card.ToolGroupSeparated {
		t.Fatalf("expected Separated group style, got %v", s.groupStyle)
	}

	// The slider ranges from neutral to full category ink.
	sl, ok := tt.AccessByRole(ui.RoleSlider, "Tint intensity")
	if !ok {
		t.Fatal("missing Tint intensity elastic slider")
	}
	tt.ClickAt(sl.Bounds.X+sl.Bounds.W*0.98, sl.Bounds.Y+sl.Bounds.H/2)
	if !s.tint.IsSet() || s.tint.Percent(theme.DefaultTintAmount) != 100 {
		t.Fatalf("clicking right end of intensity slider set %v, want 100%%", s.tint)
	}
	if got, want := categoryColor(&s, dark, "read"), card.ToolIconColor(dark, card.ToolIconInspect); got != want {
		t.Fatalf("100%% intensity should equal full ToolIconColor, got %v want %v", got, want)
	}
	if !tt.HasText("100%") {
		t.Fatalf("100%% intensity should update readout: %v", tt.Texts())
	}
	tt.ClickAt(sl.Bounds.X+sl.Bounds.W*0.02, sl.Bounds.Y+sl.Bounds.H/2)
	if !s.tint.IsSet() || s.tint.Percent(theme.DefaultTintAmount) != minToolIconIntensity {
		t.Fatalf("clicking left end of intensity slider set %v, want %v%%", s.tint, minToolIconIntensity)
	}
	if got, want := categoryColor(&s, dark, "read"), testIconTint(dark, card.ToolIconInspect, float32(minToolIconIntensity/100)); got != want {
		t.Fatalf("0%% intensity = %v, want %v", got, want)
	}
	s.tint = theme.Tint{}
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
	if got, want := categoryColor(&s, light, "mcp"), testIconTint(light, card.ToolIconMoss, float32(defaultToolIconIntensity/100)); got != want {
		t.Fatalf("mcp light tint after swatch = %v, want %v", got, want)
	}
	if s.tintedCount() != 9 || !tt.HasText("On · 9/13 · 40%") {
		t.Fatalf("expected 9/13 tinted after tinting MCP, got %d (%v)", s.tintedCount(), tt.Texts())
	}

	// Turn off tinting for Thinking alone by clicking its Neutral ("None") swatch.
	thinkNone, ok := tt.AccessByRole(ui.RoleRadio, "Thinking · None")
	if !ok {
		t.Fatal("missing None swatch radio for Thinking")
	}
	tt.ClickAt(thinkNone.Bounds.X+thinkNone.Bounds.W/2, thinkNone.Bounds.Y+thinkNone.Bounds.H/2)
	if got := categoryColor(&s, dark, "think"); got != (ui.Color{}) {
		t.Fatalf("thinking should be monochrome after clicking None, got %v", got)
	}

	// Both MCP and Thinking are modified in Core tool heads -> per-row inline reset and section Reset (N).
	if s.sectionModifiedCount(toolSectionCore) != 2 || !tt.HasText("Reset (2)") {
		t.Fatalf("expected Core section Reset (2), count=%d texts=%v", s.sectionModifiedCount(toolSectionCore), tt.Texts())
	}
	mcpReset, ok := tt.AccessByRole(ui.RoleButton, "MCP / Extension · Reset to default")
	if !ok {
		t.Fatal("missing inline reset button for modified MCP / Extension row")
	}
	tt.ClickAt(mcpReset.Bounds.X+mcpReset.Bounds.W/2, mcpReset.Bounds.Y+mcpReset.Bounds.H/2)
	if s.tones[mcpIdx] != card.ToolIconNeutral || s.sectionModifiedCount(toolSectionCore) != 1 {
		t.Fatalf("inline MCP reset failed: tone=%v count=%d", s.tones[mcpIdx], s.sectionModifiedCount(toolSectionCore))
	}
	mustClick(t, tt, "Reset (1)")
	if s.sectionModifiedCount(toolSectionCore) != 0 {
		t.Fatalf("core section Reset (1) did not restore Thinking: count=%d", s.sectionModifiedCount(toolSectionCore))
	}

	// Live preview is pinned by default and releases into scroll flow in one click without altering persisted defaults.
	if !s.previewPinned {
		t.Fatal("expected ToolCall-07 preview stage to start pinned")
	}
	unpinBtn, ok := tt.AccessByRole(ui.RoleButton, "Unpin preview")
	if !ok {
		t.Fatal("missing Unpin preview toggle on ToolCall-07 PinnedStage")
	}
	tt.ClickAt(unpinBtn.Bounds.X+unpinBtn.Bounds.W/2, unpinBtn.Bounds.Y+unpinBtn.Bounds.H/2)
	if s.previewPinned {
		t.Fatal("clicking Unpin preview should release preview into scroll flow")
	}

	// Busy icon accent toggle defaults off (preserve category tint) and toggles cleanly.
	busyAccent, ok := tt.AccessByRole(ui.RoleSwitch, "Use running accent while busy")
	if !ok {
		t.Fatal("missing Use running accent while busy switch")
	}
	tt.ClickAt(busyAccent.Bounds.X+busyAccent.Bounds.W/2, busyAccent.Bounds.Y+busyAccent.Bounds.H/2)
	if !s.busyIconAccentEnabled() || s.tintingModifiedCount() != 1 {
		t.Fatalf("busy accent switch did not enable: enabled=%v mod=%d", s.busyIconAccent, s.tintingModifiedCount())
	}
	tt.ClickAt(busyAccent.Bounds.X+busyAccent.Bounds.W/2, busyAccent.Bounds.Y+busyAccent.Bounds.H/2)
	if s.busyIconAccentEnabled() {
		t.Fatal("second click did not restore busy accent switch to off")
	}

	// Master switch turns all tinting off at once (the sole off-switch).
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
	if got := categoryColor(&s, dark, "edit"); got != (ui.Color{}) {
		t.Fatalf("global off should zero every category tint, got %v", got)
	}

	// Reset defaults restores outlined/contained styles, master toggle, unset (follow-global 40%) tint, and all 13 default tones.
	mustClick(t, tt, "Reset defaults")
	if !s.isDefault() || !s.globalEnabled || s.tint.IsSet() ||
		s.selectedCardStyle() != card.ToolCallOutlined || s.selectedGroupStyle() != card.ToolGroupContained ||
		s.tones[mcpIdx] != card.ToolIconNeutral || s.tintedCount() != 8 {
		t.Fatalf("reset did not restore defaults: default=%v global=%v tint=%v card=%v group=%v mcp=%v tinted=%d",
			s.isDefault(), s.globalEnabled, s.tint, s.cardStyle, s.groupStyle, s.tones[mcpIdx], s.tintedCount())
	}
}

func TestToolCallIconSettingsBilingualAndNarrowLayouts(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	for _, tc := range []struct {
		name   string
		locale string
		width  int
		dark   bool
		want   string
	}{
		{"en-wide-dark", "en", 780, true, "Tool card framing"},
		{"zh-wide-dark", "zh-Hans", 780, true, "单张工具卡外观"},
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
			}, tc.width, 2200, ui.TesterOptions{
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

func TestToolCallPrefsSnapshotRoundTripAndValidation(t *testing.T) {
	// Nil receiver falls back to defaults cleanly.
	var nilPrefs *toolCallIconSettings
	if nilPrefs.selectedCardStyle() != card.ToolCallOutlined ||
		nilPrefs.selectedGroupStyle() != card.ToolGroupContained ||
		nilPrefs.effectiveIntensity() != float32(defaultToolIconIntensity/100) ||
		categoryColor(nilPrefs, ui.DarkTheme(), "read") == (ui.Color{}) ||
		categoryColor(nilPrefs, ui.DarkTheme(), "system") != (ui.Color{}) {
		t.Fatal("nil toolCallIconSettings did not return default values")
	}

	var src toolCallIconSettings
	src.ensureInit()
	src.globalEnabled = false
	src.busyIconAccent = true
	src.tint = theme.TintPercent(85)
	src.cardStyle = "quiet"
	src.groupStyle = "separated"
	src.tones[toolSemanticCategoryIndex("system")] = card.ToolIconIndigo
	src.tones[toolSemanticCategoryIndex("mcp")] = card.ToolIconTeal
	src.tones[toolSemanticCategoryIndex("read")] = card.ToolIconNeutral

	raw, err := src.encodeSnapshot()
	if err != nil {
		t.Fatalf("encodeSnapshot failed: %v", err)
	}

	var dst toolCallIconSettings
	if !dst.applySnapshot(raw) {
		t.Fatalf("applySnapshot rejected valid payload: %s", string(raw))
	}
	if dst.globalEnabled != false || !dst.busyIconAccent || !dst.tint.IsSet() || dst.tint.Percent(theme.DefaultTintAmount) != 85 ||
		dst.selectedCardStyle() != card.ToolCallQuiet ||
		dst.selectedGroupStyle() != card.ToolGroupSeparated ||
		dst.tones[toolSemanticCategoryIndex("system")] != card.ToolIconIndigo ||
		dst.tones[toolSemanticCategoryIndex("mcp")] != card.ToolIconTeal ||
		dst.tones[toolSemanticCategoryIndex("read")] != card.ToolIconNeutral {
		t.Fatalf("round-trip mismatch: %+v", dst)
	}

	// Clamping and resilience against malformed/unknown fields.
	var clamped toolCallIconSettings
	if clamped.applySnapshot([]byte(`{not-json`)) {
		t.Fatal("applySnapshot accepted invalid JSON")
	}
	if !clamped.applySnapshot([]byte(`{"intensity":-5,"cardStyle":"bogus","groupStyle":"bogus","tones":{"system":"moss","unknown":"slate","edit":"nope"}}`)) {
		t.Fatal("applySnapshot failed on partial payload")
	}
	if !clamped.tint.IsSet() || clamped.tint.Percent(theme.DefaultTintAmount) != minToolIconIntensity ||
		clamped.selectedCardStyle() != card.ToolCallOutlined ||
		clamped.selectedGroupStyle() != card.ToolGroupContained ||
		clamped.tones[toolSemanticCategoryIndex("system")] != card.ToolIconMoss ||
		clamped.tones[toolSemanticCategoryIndex("edit")] != card.ToolIconMutate {
		t.Fatalf("unexpected clamped state: %+v", clamped)
	}
	if !clamped.applySnapshot([]byte(`{"intensity":180}`)) || clamped.tint.Percent(theme.DefaultTintAmount) != 100 {
		t.Fatalf("intensity above 100 did not clamp to 100: %v", clamped.tint)
	}
}

func TestToolCallPrefsPropagateAcrossPages(t *testing.T) {
	dark := ui.DarkTheme()
	renderStates := func(prefs *toolCallIconSettings) []byte {
		tt := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(dark)
			ui.Column(c).Fill().Background(dark.Background).Padding(12).Children(func() {
				renderToolCallStates(c, prefs)
			})
		}, 680, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		return append([]byte(nil), tt.Image().Pix...)
	}
	renderGroup := func(prefs *toolCallIconSettings) []byte {
		d := executionGroupDemo{source: "approval"}
		tt := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(dark)
			ui.Column(c).Fill().Background(dark.Background).Padding(12).Children(func() {
				d.render(c, prefs, true)
			})
		}, 680, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		return append([]byte(nil), tt.Image().Pix...)
	}
	renderCompaction := func(prefs *toolCallIconSettings) []byte {
		var r compactionReplay
		m := inventoryMaterials["callHeadCompact"]
		tt := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(dark)
			ui.Column(c).Fill().Background(dark.Background).Padding(12).Children(func() {
				r.render(c, 88, m, prefs, toolReplayFrame{c.Now(), !c.WindowHidden()})
			})
		}, 680, 120, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		return append([]byte(nil), tt.Image().Pix...)
	}
	renderEffects := func(prefs *toolCallIconSettings) []byte {
		var d executionEffectsDemo
		tt := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(dark)
			ui.Column(c).Fill().Background(dark.Background).Padding(12).Children(func() {
				d.render(c, prefs, true)
			})
		}, 680, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		return append([]byte(nil), tt.Image().Pix...)
	}

	var prefs toolCallIconSettings
	prefs.ensureInit()

	statesDefault := renderStates(&prefs)
	groupContained := renderGroup(&prefs)
	compactionDefault := renderCompaction(&prefs)
	effectsDefault := renderEffects(&prefs)

	prefs.cardStyle = "quiet"
	if string(renderStates(&prefs)) == string(statesDefault) {
		t.Fatal("ToolCall-01 states did not update when switching card style to quiet")
	}
	if string(renderCompaction(&prefs)) == string(compactionDefault) {
		t.Fatal("Compaction card did not update when switching card style to quiet")
	}
	if string(renderEffects(&prefs)) == string(effectsDefault) {
		t.Fatal("ToolCall-06 effects did not update when switching card style to quiet")
	}

	prefs.cardStyle = defaultToolCardStyle
	prefs.groupStyle = "separated"
	if string(renderGroup(&prefs)) == string(groupContained) {
		t.Fatal("ToolCall-03 execution group did not update when switching group style to separated")
	}

	// Category tint propagation on Compaction ("system" category).
	prefs.groupStyle = "contained"
	prefs.tones[toolSemanticCategoryIndex("system")] = card.ToolIconIndigo
	if string(renderCompaction(&prefs)) == string(compactionDefault) {
		t.Fatal("Compaction card did not update when tinting system category")
	}
}

func categoryColor(s *toolCallIconSettings, native *ui.Theme, id string) ui.Color {
	var ink ui.Color
	ui.NewTester(func(c *ui.Context) { c.SetTheme(native); ink = s.colorForCategory(c, id) }, 40, 40)
	return ink
}

func testIconTint(native *ui.Theme, tone card.ToolIconTone, amount float32) ui.Color {
	var ink ui.Color
	ui.NewTester(func(c *ui.Context) { c.SetTheme(native); ink = card.ToolIconTint(c, tone, theme.TintAmount(amount)) }, 40, 40)
	return ink
}
