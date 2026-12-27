package gallery

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestToolCallIconSettingsDefaultsAndInteractions(t *testing.T) {
	var s toolCallIconSettings
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { s.render() })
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
	if !s.isDefault() || !s.globalEnabled.Peek() || s.busyIconAccentEnabled() || s.tintedCount() != 8 || s.tint.Peek().IsSet() ||
		s.selectedCardStyle() != toolcall.Outlined || s.selectedGroupStyle() != toolcall.GroupContained {
		t.Fatalf("unexpected initial state: default=%v global=%v tinted=%d tint=%v card=%v group=%v",
			s.isDefault(), s.globalEnabled.Peek(), s.tintedCount(), s.tint.Peek(), s.cardStyle.Peek(), s.groupStyle.Peek())
	}
	if got, want := categoryColor(t, &s, dark, "read"), testIconTint(t, dark, toolcall.IconInspect, float32(defaultToolIconIntensity/100)); got != want {
		t.Fatalf("read tint = %v, want %v", got, want)
	}
	for _, neutralID := range []string{"mcp", "media", "interaction", "system", "other"} {
		if got := categoryColor(t, &s, dark, neutralID); got != (style.Color{}) {
			t.Fatalf("%s should default to monochrome, got %v", neutralID, got)
		}
	}
	if !tt.HasText("On · 8/13 tinted · 40%") || !tt.HasText("Tint intensity") || !tt.HasText("Vivid 100%") || !tt.HasText("Core tool heads") {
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

	tt.ClickAt(ui.Point{X: quiet.Bounds.X + quiet.Bounds.W/2, Y: quiet.Bounds.Y + quiet.Bounds.H/2})
	if s.selectedCardStyle() != toolcall.Quiet || s.isDefault() {
		t.Fatalf("expected Quiet style to activate and mark non-default, got %v (default=%v)", s.cardStyle.Peek(), s.isDefault())
	}
	separated, _ = tt.AccessByRole(ui.RoleRadio, "Separated")
	tt.ClickAt(ui.Point{X: separated.Bounds.X + separated.Bounds.W/2, Y: separated.Bounds.Y + separated.Bounds.H/2})
	if s.selectedGroupStyle() != toolcall.GroupSeparated {
		t.Fatalf("expected Separated group style, got %v", s.groupStyle.Peek())
	}

	// The slider ranges from neutral to full category ink.
	sl, ok := tt.AccessByRole(ui.RoleSlider, "Tint intensity")
	if !ok {
		t.Fatal("missing Tint intensity elastic slider")
	}
	tt.ClickAt(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.98, Y: sl.Bounds.Y + sl.Bounds.H/2})
	if !s.tint.Peek().IsSet() || s.tint.Peek().Percent(theme.DefaultTintAmount) != 100 {
		t.Fatalf("clicking right end of intensity slider set %v, want 100%%", s.tint.Peek())
	}
	if got, want := categoryColor(t, &s, dark, "read"), testIconTint(t, dark, toolcall.IconInspect, 1); got != want {
		t.Fatalf("100%% intensity should equal full IconTint, got %v want %v", got, want)
	}
	if !tt.HasText("100%") {
		t.Fatalf("100%% intensity should update readout: %v", tt.Texts())
	}
	tt.ClickAt(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.02, Y: sl.Bounds.Y + sl.Bounds.H/2})
	if !s.tint.Peek().IsSet() || s.tint.Peek().Percent(theme.DefaultTintAmount) != minToolIconIntensity {
		t.Fatalf("clicking left end of intensity slider set %v, want %v%%", s.tint.Peek(), minToolIconIntensity)
	}
	if got, want := categoryColor(t, &s, dark, "read"), testIconTint(t, dark, toolcall.IconInspect, float32(minToolIconIntensity/100)); got != want {
		t.Fatalf("0%% intensity = %v, want %v", got, want)
	}
	s.tint.Set(theme.Tint{})
	tt.Frame()

	// Pick a curated swatch (Moss) for default-neutral MCP / Extension directly in one click.
	moss, ok := tt.AccessByRole(ui.RoleRadio, "MCP / Extension · Moss")
	if !ok {
		t.Fatal("missing Moss swatch radio for MCP / Extension")
	}
	tt.ClickAt(ui.Point{X: moss.Bounds.X + moss.Bounds.W/2, Y: moss.Bounds.Y + moss.Bounds.H/2})
	mcpIdx := toolSemanticCategoryIndex("mcp")
	if toolcall.IconTone(s.tones[mcpIdx].Peek()) != toolcall.IconMoss {
		t.Fatalf("mcp tone = %v, want IconMoss", toolcall.IconTone(s.tones[mcpIdx].Peek()))
	}
	if got, want := categoryColor(t, &s, light, "mcp"), testIconTint(t, light, toolcall.IconMoss, float32(defaultToolIconIntensity/100)); got != want {
		t.Fatalf("mcp light tint after swatch = %v, want %v", got, want)
	}
	if s.tintedCount() != 9 || !tt.HasText("On · 9/13 tinted · 40%") {
		t.Fatalf("expected 9/13 tinted after tinting MCP, got %d (%v)", s.tintedCount(), tt.Texts())
	}

	// Turn off tinting for Thinking alone by clicking its Neutral ("None") swatch.
	thinkNone, ok := tt.AccessByRole(ui.RoleRadio, "Thinking · None")
	if !ok {
		t.Fatal("missing None swatch radio for Thinking")
	}
	tt.ClickAt(ui.Point{X: thinkNone.Bounds.X + thinkNone.Bounds.W/2, Y: thinkNone.Bounds.Y + thinkNone.Bounds.H/2})
	if got := categoryColor(t, &s, dark, "think"); got != (style.Color{}) {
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
	tt.ClickAt(ui.Point{X: mcpReset.Bounds.X + mcpReset.Bounds.W/2, Y: mcpReset.Bounds.Y + mcpReset.Bounds.H/2})
	if toolcall.IconTone(s.tones[mcpIdx].Peek()) != toolcall.IconNeutral || s.sectionModifiedCount(toolSectionCore) != 1 {
		t.Fatalf("inline MCP reset failed: tone=%v count=%d", toolcall.IconTone(s.tones[mcpIdx].Peek()), s.sectionModifiedCount(toolSectionCore))
	}
	mustClick(t, tt, "Reset (1)")
	if s.sectionModifiedCount(toolSectionCore) != 0 {
		t.Fatalf("core section Reset (1) did not restore Thinking: count=%d", s.sectionModifiedCount(toolSectionCore))
	}

	if _, ok := tt.AccessByRole(ui.RoleButton, "Unpin preview"); ok {
		t.Fatal("an unbounded preview must flow with the settings")
	}

	// Busy icon accent toggle defaults off (preserve category tint) and toggles cleanly.
	busyAccent, ok := tt.AccessByRole(ui.RoleSwitch, "Use running accent while busy")
	if !ok {
		t.Fatal("missing Use running accent while busy switch")
	}
	tt.ClickAt(ui.Point{X: busyAccent.Bounds.X + busyAccent.Bounds.W/2, Y: busyAccent.Bounds.Y + busyAccent.Bounds.H/2})
	if !s.busyIconAccentEnabled() || s.tintingModifiedCount() != 1 {
		t.Fatalf("busy accent switch did not enable: enabled=%v mod=%d", s.busyIconAccent.Peek(), s.tintingModifiedCount())
	}
	tt.ClickAt(ui.Point{X: busyAccent.Bounds.X + busyAccent.Bounds.W/2, Y: busyAccent.Bounds.Y + busyAccent.Bounds.H/2})
	if s.busyIconAccentEnabled() {
		t.Fatal("second click did not restore busy accent switch to off")
	}

	// Master switch turns all tinting off at once (the sole off-switch).
	master, ok := tt.AccessByRole(ui.RoleSwitch, "Enable tool icon tinting")
	if !ok {
		t.Fatal("missing global master switch")
	}
	tt.ClickAt(ui.Point{X: master.Bounds.X + master.Bounds.W/2, Y: master.Bounds.Y + master.Bounds.H/2})
	if s.globalEnabled.Peek() {
		t.Fatal("master switch did not disable tinting")
	}
	if !tt.HasText("Off · Monochrome") {
		t.Fatalf("preview did not reflect disabled state: %v", tt.Texts())
	}
	if got := categoryColor(t, &s, dark, "edit"); got != (style.Color{}) {
		t.Fatalf("global off should zero every category tint, got %v", got)
	}

	// Reset defaults restores outlined/contained styles, master toggle, unset (follow-global 40%) tint, and all 13 default tones.
	mustClick(t, tt, "Reset defaults")
	if !s.isDefault() || !s.globalEnabled.Peek() || s.tint.Peek().IsSet() ||
		s.selectedCardStyle() != toolcall.Outlined || s.selectedGroupStyle() != toolcall.GroupContained ||
		toolcall.IconTone(s.tones[mcpIdx].Peek()) != toolcall.IconNeutral || s.tintedCount() != 8 {
		t.Fatalf("reset did not restore defaults: default=%v global=%v tint=%v card=%v group=%v mcp=%v tinted=%d",
			s.isDefault(), s.globalEnabled.Peek(), s.tint.Peek(), s.cardStyle.Peek(), s.groupStyle.Peek(), toolcall.IconTone(s.tones[mcpIdx].Peek()), s.tintedCount())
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
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme)
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(theme.Background), style.Padding(16)).Children(func() { s.render() })
			}, float32(tc.width), 2200, ui.TesterOptions{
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
	if nilPrefs.selectedCardStyle() != toolcall.Outlined ||
		nilPrefs.selectedGroupStyle() != toolcall.GroupContained ||
		nilPrefs.effectiveIntensity() != float32(defaultToolIconIntensity/100) ||
		categoryColor(t, nilPrefs, ui.DarkTheme(), "read") == (style.Color{}) ||
		categoryColor(t, nilPrefs, ui.DarkTheme(), "system") != (style.Color{}) {
		t.Fatal("nil toolCallIconSettings did not return default values")
	}

	var src toolCallIconSettings
	src.ensureInit()
	src.globalEnabled.Set(false)
	src.busyIconAccent.Set(true)
	src.tint.Set(theme.TintPercent(85))
	src.cardStyle.Set("quiet")
	src.groupStyle.Set("separated")
	src.tones[toolSemanticCategoryIndex("system")].Set(uint8(toolcall.IconIndigo))
	src.tones[toolSemanticCategoryIndex("mcp")].Set(uint8(toolcall.IconTeal))
	src.tones[toolSemanticCategoryIndex("read")].Set(uint8(toolcall.IconNeutral))

	raw, err := src.encodeSnapshot()
	if err != nil {
		t.Fatalf("encodeSnapshot failed: %v", err)
	}

	var dst toolCallIconSettings
	if !dst.applySnapshot(raw) {
		t.Fatalf("applySnapshot rejected valid payload: %s", string(raw))
	}
	if dst.globalEnabled.Peek() != false || !dst.busyIconAccent.Peek() || !dst.tint.Peek().IsSet() || dst.tint.Peek().Percent(theme.DefaultTintAmount) != 85 ||
		dst.selectedCardStyle() != toolcall.Quiet ||
		dst.selectedGroupStyle() != toolcall.GroupSeparated ||
		toolcall.IconTone(dst.tones[toolSemanticCategoryIndex("system")].Peek()) != toolcall.IconIndigo ||
		toolcall.IconTone(dst.tones[toolSemanticCategoryIndex("mcp")].Peek()) != toolcall.IconTeal ||
		toolcall.IconTone(dst.tones[toolSemanticCategoryIndex("read")].Peek()) != toolcall.IconNeutral {
		t.Fatalf("round-trip mismatch: %+v", &dst)
	}

	// Clamping and resilience against malformed/unknown fields.
	var clamped toolCallIconSettings
	if clamped.applySnapshot([]byte(`{not-json`)) {
		t.Fatal("applySnapshot accepted invalid JSON")
	}
	if !clamped.applySnapshot([]byte(`{"intensity":-5,"cardStyle":"bogus","groupStyle":"bogus","tones":{"system":"moss","unknown":"slate","edit":"nope"}}`)) {
		t.Fatal("applySnapshot failed on partial payload")
	}
	if !clamped.tint.Peek().IsSet() || clamped.tint.Peek().Percent(theme.DefaultTintAmount) != minToolIconIntensity ||
		clamped.selectedCardStyle() != toolcall.Outlined ||
		clamped.selectedGroupStyle() != toolcall.GroupContained ||
		toolcall.IconTone(clamped.tones[toolSemanticCategoryIndex("system")].Peek()) != toolcall.IconMoss ||
		toolcall.IconTone(clamped.tones[toolSemanticCategoryIndex("edit")].Peek()) != toolcall.IconMutate {
		t.Fatalf("unexpected clamped state: %+v", &clamped)
	}
	if !clamped.applySnapshot([]byte(`{"intensity":180}`)) || clamped.tint.Peek().Percent(theme.DefaultTintAmount) != 100 {
		t.Fatalf("intensity above 100 did not clamp to 100: %v", clamped.tint.Peek())
	}
}

func TestToolCallPrefsPropagateAcrossPages(t *testing.T) {
	dark := ui.DarkTheme()
	renderStates := func(prefs *toolCallIconSettings) []byte {
		tt := newGalleryTester(t, func() {
			c := ui.Current()
			c.SetTheme(dark)
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(dark.Background), style.Padding(12)).Children(func() {
				renderToolCallStates(prefs)
			})
		}, 680, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		return append([]byte(nil), tt.Image().Pix...)
	}
	renderGroup := func(prefs *toolCallIconSettings) []byte {
		d := executionGroupDemo{source: "approval"}
		tt := newGalleryTester(t, func() {
			c := ui.Current()
			c.SetTheme(dark)
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(dark.Background), style.Padding(12)).Children(func() {
				d.render(prefs, true)
			})
		}, 680, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		return append([]byte(nil), tt.Image().Pix...)
	}
	renderCompaction := func(prefs *toolCallIconSettings) []byte {
		var r compactionReplay
		m := inventoryMaterials["callHeadCompact"]
		tt := newGalleryTester(t, func() {
			c := ui.Current()
			c.SetTheme(dark)
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(dark.Background), style.Padding(12)).Children(func() {
				r.render(88, m, prefs, new(toolReplayClock).toolFrame(true))
			})
		}, 680, 120, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		return append([]byte(nil), tt.Image().Pix...)
	}
	renderEffects := func(prefs *toolCallIconSettings) []byte {
		var d executionEffectsDemo
		tt := newGalleryTester(t, func() {
			c := ui.Current()
			c.SetTheme(dark)
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(dark.Background), style.Padding(12)).Children(func() {
				d.render(prefs, true)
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

	prefs.cardStyle.Set("quiet")
	if string(renderStates(&prefs)) == string(statesDefault) {
		t.Fatal("ToolCall-01 states did not update when switching card style to quiet")
	}
	if string(renderCompaction(&prefs)) == string(compactionDefault) {
		t.Fatal("Compaction card did not update when switching card style to quiet")
	}
	if string(renderEffects(&prefs)) == string(effectsDefault) {
		t.Fatal("ToolCall-06 effects did not update when switching card style to quiet")
	}

	prefs.cardStyle.Set(defaultToolCardStyle)
	prefs.groupStyle.Set("separated")
	if string(renderGroup(&prefs)) == string(groupContained) {
		t.Fatal("ToolCall-03 execution group did not update when switching group style to separated")
	}

	// Category tint propagation on Compaction ("system" category).
	prefs.groupStyle.Set("contained")
	prefs.tones[toolSemanticCategoryIndex("system")].Set(uint8(toolcall.IconIndigo))
	if string(renderCompaction(&prefs)) == string(compactionDefault) {
		t.Fatal("Compaction card did not update when tinting system category")
	}
}

func categoryColor(t *testing.T, s *toolCallIconSettings, native *ui.Theme, id string) style.Color {
	var ink style.Color
	newGalleryTester(t, func() { c := ui.Current(); c.SetTheme(native); ink = ui.Untrack(s.iconColor(id)) }, 40, 40)
	return ink
}

func testIconTint(t *testing.T, native *ui.Theme, tone toolcall.IconTone, amount float32) style.Color {
	var ink style.Color
	newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(native)
		ink = ui.Untrack(func() style.Color { return toolcall.IconTint(theme.TokensOf().Get(), tone, theme.TintAmount(amount)) })
	}, 40, 40)
	return ink
}

func TestToolCallSettingsMountedPreview(t *testing.T) {
	var prefs toolCallIconSettings
	prefs.ensureInit()
	builds := 0
	tt := newGalleryTester(t, func() {
		builds++
		ui.Column().Style(style.Width(style.Fill)).Children(prefs.renderLivePreviewBody)
	}, 720, 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	initial := bytes.Clone(tt.Image().Pix)
	mounted := builds
	for _, change := range []struct {
		name  string
		apply func()
	}{
		{"card", func() { prefs.cardStyle.Set("quiet") }},
		{"group", func() { prefs.groupStyle.Set("separated") }},
		{"tint", func() { prefs.globalEnabled.Set(false) }},
	} {
		change.apply()
		tt.Frame()
		if bytes.Equal(tt.Image().Pix, initial) {
			t.Fatalf("mounted preview ignored %s change", change.name)
		}
		prefs.reset()
		tt.Frame()
		if builds != mounted || !bytes.Equal(tt.Image().Pix, initial) {
			t.Fatalf("mounted preview did not restore %s in place", change.name)
		}
	}
}

func TestToolCallIconSettingsQuietPreviewRowsHaveDetail(t *testing.T) {
	var prefs toolCallIconSettings
	prefs.ensureInit()
	prefs.cardStyle.Set("quiet")
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill), style.Padding(16)).Children(prefs.renderLivePreviewBody)
	}, 760, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	// Preview rows demonstrating Quiet hover framing must be disclosable with Detail.
	cmdHead, ok := tt.AccessByRole(ui.RoleDisclosure, "Run command go test ./tests/x/toolcall Done 1.4s")
	if !ok {
		t.Fatalf("expected Run command preview row to expose RoleDisclosure with Detail; texts=%v", tt.Texts())
	}
	beforeHover := bytes.Clone(tt.Image().Pix)
	tt.MoveTo(cmdHead.Bounds.Center())
	tt.Frame()
	if bytes.Equal(beforeHover, tt.Image().Pix) {
		t.Fatal("hovering disclosable Quiet Run command preview row produced no visual frame feedback")
	}
	tt.ClickAt(cmdHead.Bounds.Center())
	tt.Frame()
	if !tt.HasText("PASS") {
		t.Fatalf("clicking Run command preview row did not expand its Detail output; texts=%v", tt.Texts())
	}
}
