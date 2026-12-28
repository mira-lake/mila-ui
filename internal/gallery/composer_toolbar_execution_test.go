package gallery

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestComposerToolbarExecutionRemembersEachModel(t *testing.T) {
	var d composerToolbarDemo
	d.seed("en")
	t.Cleanup(d.close)
	opts := d.executionOptions(func() string { return "en" })
	selectModel := func(id, effort, speed string, fast bool, permission string) {
		t.Helper()
		opts.OnModelChange(id)
		if opts.ModelID() != id || opts.Effort() != effort || opts.Speed() != speed || opts.Fast() != fast || opts.PermissionID() != permission {
			t.Errorf("selected %q: got (%q, %q, %q, %t, %q), want (%q, %q, %q, %t, %q)",
				id, opts.ModelID(), opts.Effort(), opts.Speed(), opts.Fast(), opts.PermissionID(), id, effort, speed, fast, permission)
		}
	}

	opts.OnEffortChange("max")
	opts.OnSpeedChange("fast")
	opts.OnProviderChange("claudeAgent")
	selectModel("claude-opus-5-5", "high", "", false, "auto-review")
	opts.OnEffortChange("medium")
	opts.OnFastChange(true)
	selectModel("claude-haiku-5-5", "", "", false, "auto-review")
	opts.OnPermissionChange("read-only")
	selectModel("gpt-6.2-sol", "max", "fast", true, "read-only")
	opts.OnSpeedChange("ultrafast")
	selectModel("gpt-6.2-sol", "max", "ultrafast", true, "read-only")
	selectModel("claude-opus-5-5", "medium", "", true, "read-only")
	opts.OnFastChange(false)
	selectModel("gpt-6.2-sol", "max", "ultrafast", true, "read-only")
	selectModel("claude-opus-5-5", "medium", "", false, "read-only")

	d.composerExecutionSettings.reset()
	selectModel("claude-opus-5-5", "high", "", false, "auto-review")
	selectModel("gpt-6.2-sol", "xhigh", "standard", false, "auto-review")
}

func TestGalleryExecutionUsesModelIDsAcrossProviders(t *testing.T) {
	var d modelSelectorSessionDemo
	d.seed()
	t.Cleanup(d.close)
	panel := d.executionOptions(func() string { return "en" }, false, false)
	panel.OnProviderChange("opencode")
	panel.OnToggleFavorite("gpt-6.2-sol")
	panel.OnEffortChange("low")
	panel.OnSpeedChange("ultrafast")
	if panel.ModelID() != "gpt-6.2-sol" {
		t.Fatalf("browsing changed the active model to %q", panel.ModelID())
	}
	panel.OnModelChange("openai/gpt-6.2-sol")
	if panel.Effort() != "high" || panel.Speed() != "standard" || panel.Fast() {
		t.Errorf("OpenCode Sol inherited effort=%q speed=%q fast=%t", panel.Effort(), panel.Speed(), panel.Fast())
	}
	panel.OnEffortChange("medium")
	panel.OnSpeedChange("fast")
	trigger := d.executionOptions(func() string { return "zh-Hans" }, true, true)
	trigger.OnModelChange("gpt-6.2-sol")
	if panel.Effort() != "low" || panel.Speed() != "ultrafast" || !panel.Fast() {
		t.Errorf("Codex Sol restored effort=%q speed=%q fast=%t", panel.Effort(), panel.Speed(), panel.Fast())
	}
	trigger.OnModelChange("openai/gpt-6.2-astra-ultrafast")
	if trigger.Effort() != "low" || trigger.Speed() != "ultrafast" || !trigger.Fast() {
		t.Errorf("Astra Ultrafast default effort=%q speed=%q fast=%t", trigger.Effort(), trigger.Speed(), trigger.Fast())
	}
	trigger.OnSpeedChange("standard")
	panel.OnModelChange("openai/gpt-6.2-sol")
	if trigger.Effort() != "medium" || trigger.Speed() != "fast" || !trigger.Fast() {
		t.Errorf("OpenCode Sol restored effort=%q speed=%q fast=%t", trigger.Effort(), trigger.Speed(), trigger.Fast())
	}
	panel.OnModelChange("openai/gpt-6.2-astra-ultrafast")
	if panel.Speed() != "standard" || panel.Fast() {
		t.Errorf("explicit standard lost: speed=%q fast=%t", panel.Speed(), panel.Fast())
	}
}

func TestGalleryExecutionRevalidatesCapabilities(t *testing.T) {
	var d composerExecutionSettings
	d.reset()
	opts := d.options(func() string { return "en" }, nil)
	opts.OnEffortChange("max")
	opts.OnSpeedChange("fast")
	opts.OnModelChange("claude-haiku-5-5")
	sol := modelpicker.Model{
		ID:               "gpt-6.2-sol",
		SupportedEfforts: []modelpicker.Level{{ID: "low"}, {ID: "high"}},
		DefaultEffort:    "high",
		SupportedSpeeds:  []modelpicker.SpeedMode{{ID: "fast", Disabled: true}, {ID: "standard"}},
		DefaultSpeed:     "fast",
	}
	d.selectModel(sol)
	if d.Effort != "high" || d.Speed != "standard" || d.Fast {
		t.Errorf("reduced capabilities restored effort=%q speed=%q fast=%t", d.Effort, d.Speed, d.Fast)
	}
}

func TestModelSelectorSearchAndPresetsKeepModelSettings(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ModelSelector-01")
	tt := newGalleryTester(t, s.View, 1440, 1200)
	tt.SetLocale("en")
	tt.Frame()
	d := &s.ModelSelectors.SessionForm
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %q: %v", label, err)
		}
		tt.Frame()
	}
	click("Search models…")
	tt.Type("Astra Pro")
	tt.Frame()
	click("GPT-6.2 Astra Pro")
	if d.Model != "openai/gpt-6.2-astra-pro" || d.Provider != "opencode" {
		t.Fatalf("cross-provider search selected %q while browsing %q", d.Model, d.Provider)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	click("Ultrafast")
	click("Ultra + Fast")
	if d.Model != "gpt-6.2-sol" || d.Effort != "ultra" || d.Speed != "fast" {
		t.Fatalf("preset selected %q effort=%q speed=%q", d.Model, d.Effort, d.Speed)
	}
	click("Search models…")
	tt.Type("Astra Pro")
	tt.Frame()
	click("GPT-6.2 Astra Pro")
	if d.Speed != "ultrafast" {
		t.Errorf("Astra Pro speed after preset = %q, want ultrafast", d.Speed)
	}
}

func TestComposerToolbarExecutionFollowsConfirmedModelOutsideFavorites(t *testing.T) {
	var d composerExecutionSettings
	d.reset()
	var changes []string
	opts := d.options(func() string { return "en" }, func(field, _, _ string) { changes = append(changes, field) })
	opts.OnProviderChange(modelpicker.ProviderFavorites)
	opts.OnModelChange("claude-opus-5-5")
	if d.Provider != modelpicker.ProviderFavorites || d.Model != "claude-opus-5-5" {
		t.Fatalf("favorite selection left the list: provider=%q model=%q", d.Provider, d.Model)
	}
	opts.OnModelChange("openai/gpt-6.2-sol")
	if d.Provider != "opencode" || d.Model != "openai/gpt-6.2-sol" {
		t.Fatalf("non-favorite selection: provider=%q model=%q", d.Provider, d.Model)
	}
	opts.OnProviderChange("claudeAgent")
	if d.Provider != "claudeAgent" || d.Model != "openai/gpt-6.2-sol" {
		t.Fatalf("browsing: provider=%q model=%q", d.Provider, d.Model)
	}
	opts.OnModelChange("openai/gpt-6.2-sol")
	if d.Provider != "opencode" {
		t.Errorf("reconfirming the same model left provider=%q", d.Provider)
	}
	if !slices.Equal(changes, []string{"provider", "model", "model", "provider", "model"}) {
		t.Errorf("unexpected settings callbacks: %v", changes)
	}
}

func TestComposerToolbarExecutionIncludesKimiK32Flash(t *testing.T) {
	var d composerExecutionSettings
	d.reset()
	if d.Provider != "codex" || d.Model != "gpt-6.2-sol" {
		t.Fatalf("default selection changed: provider=%q model=%q", d.Provider, d.Model)
	}

	find := func(locale string) modelpicker.Model {
		t.Helper()
		for _, m := range composerToolbarExecutionModels(locale, nil) {
			if m.ID == kimiK32FlashModelID {
				return m
			}
		}
		t.Fatalf("missing %q in %s execution models", kimiK32FlashModelID, locale)
		return modelpicker.Model{}
	}

	zh := find("zh-Hans")
	if zh.ProviderID != "kimi31pro" || zh.Label != "月亮牌快模型" || zh.ShortLabel != "月亮牌快模型" || zh.Meta != "K3.2 · 1M" {
		t.Fatalf("unexpected zh-Hans Kimi K3.2 Flash model: %+v", zh)
	}
	en := find("en")
	if en.ProviderID != "kimi31pro" || en.Label != "Kimi K3.2 Flash" || en.ShortLabel != "Kimi K3.2 Flash" || en.Meta != "1M" {
		t.Fatalf("unexpected en Kimi K3.2 Flash model: %+v", en)
	}
	if zh.Icon == nil || zh.Icon != en.Icon {
		t.Fatalf("expected shared non-nil Kimi icon")
	}

	var effortIDs []string
	for _, lvl := range en.SupportedEfforts {
		if lvl.Ultra {
			t.Errorf("Kimi K3.2 Flash effort %q unexpectedly marked Ultra", lvl.ID)
		}
		effortIDs = append(effortIDs, lvl.ID)
	}
	if !slices.Equal(effortIDs, []string{"low", "high", "max"}) {
		t.Fatalf("Kimi K3.2 Flash SupportedEfforts = %v, want [low high max]", effortIDs)
	}

	opts := d.options(func() string { return "zh-Hans" }, nil)
	opts.OnModelChange(kimiK32FlashModelID)
	if d.Provider != "kimi31pro" || d.Model != kimiK32FlashModelID || d.Effort != "high" {
		t.Fatalf("selecting Kimi K3.2 Flash got provider=%q model=%q effort=%q", d.Provider, d.Model, d.Effort)
	}
	opts.OnEffortChange("max")
	if d.Effort != "max" {
		t.Fatalf("setting Kimi K3.2 Flash effort to max got %q", d.Effort)
	}
}
