package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestModelSelectorNarrowFirstAction(t *testing.T) {
	const height = 844
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/ModelSelector-01")
			tt := ui.NewTester(s.View, 390, height)
			tt.SetLocale(locale)
			tt.Frame()
			label := "GPT-6.2 Sol · xhigh · " + composerToolbarCopy(locale, "PermAuto")
			trigger, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok {
				t.Fatalf("missing first model action %q", label)
			}
			x, y := trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2
			t.Logf("model trigger center at %.0f DIP", y)
			if height-y < height/3 {
				t.Errorf("too little of the first viewport remains for the model panel below the trigger")
			}
			tt.ClickAt(x, y)
			if !s.ModelSelectors.SessionForm.Trigger.Open {
				t.Fatal("pressing the model trigger did not open the picker")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if s.ModelSelectors.SessionForm.Trigger.Open || !tt.Focused(label) {
				t.Fatal("Escape did not return to the first model action")
			}
		})
	}
}

func TestModelSelectorSessionRegistrationAndIsolation(t *testing.T) {
	entry, ok := LookupCatalogCode("ModelSelector-01")
	if !ok {
		t.Fatal("ModelSelector-01 not registered")
	}
	if entry.ID != modelSelectorSessionID || entry.Index != 747 || !entry.LivePreview {
		t.Fatalf("unexpected ModelSelector-01 identity: %+v", entry)
	}
	if entry.NavigationGroup != "AI 组件" || entry.NavigationModule != "模型选择器" {
		t.Fatalf("unexpected ModelSelector-01 navigation: %s / %s", entry.NavigationGroup, entry.NavigationModule)
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 1280, 1200)
	tt.SetLocale("en")
	s.RestoreBrowserLocation("#components/ModelSelector-01")
	tt.Frame()

	// Select Ultrafast on GPT-6.2 Sol without leaking to Module or Preview owners.
	if err := tt.Click("Ultrafast"); err != nil {
		t.Fatalf("select Ultrafast in ModelSelector-01: %v", err)
	}
	if s.ModelSelectors.SessionForm.Speed != "ultrafast" || !s.ModelSelectors.SessionForm.Fast {
		t.Fatalf("expected SessionForm Speed=ultrafast Fast=true, got speed=%q fast=%v", s.ModelSelectors.SessionForm.Speed, s.ModelSelectors.SessionForm.Fast)
	}
	if s.ModelSelectors.SessionModule.Fast || s.ModelSelectors.SessionPreview.Fast {
		t.Fatal("SessionForm speed state leaked into Module or Preview owners")
	}
	tt.Frame()
	// Hover Gemini Pro (Personal) on the left vertical provider rail and verify its tooltip opens to the right of the rail.
	gpBtn, ok := tt.AccessByRole(ui.RoleButton, "Gemini Pro (Personal)")
	if !ok {
		t.Fatal("missing Gemini Pro (Personal) provider button in ModelSelector-01")
	}
	tt.Move(gpBtn.Bounds.X+gpBtn.Bounds.W/2, gpBtn.Bounds.Y+gpBtn.Bounds.H/2)
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		if tip.Bounds.X < gpBtn.Bounds.X+gpBtn.Bounds.W {
			t.Fatalf("expected provider rail tooltip to open to the right of button %+v, got tooltip %+v", gpBtn.Bounds, tip.Bounds)
		}
	}
	shot(t, tt, "model_selector_01_dark_ultrafast")

	// Switch permission, provider, and custom RenderLevel slot.
	if err := tt.Click("Full Access"); err != nil {
		t.Fatalf("select Full Access in ModelSelector-01: %v", err)
	}
	if s.ModelSelectors.SessionForm.Permission != "full-access" {
		t.Fatalf("SessionForm.Permission = %q, want full-access", s.ModelSelectors.SessionForm.Permission)
	}
	if err := tt.Click("OpenCode"); err != nil {
		t.Fatalf("switch provider rail to OpenCode in ModelSelector-01: %v", err)
	}
	if s.ModelSelectors.SessionForm.Provider != "opencode" {
		t.Fatalf("SessionForm.Provider = %q, want opencode", s.ModelSelectors.SessionForm.Provider)
	}
	tt.Frame()
	shot(t, tt, "model_selector_01_dark_opencode")
	// Expand inline search via compact header icon button and filter across all providers.
	if err := tt.Click("Search models…"); err != nil {
		t.Fatalf("click compact search icon in ModelSelector-01: %v", err)
	}
	tt.Type("kimi")
	tt.Frame()
	shot(t, tt, "model_selector_01_dark_search")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if err := tt.Click("Custom step blocks"); err != nil {
		t.Fatalf("switch Level Slot to custom step blocks in ModelSelector-01: %v", err)
	}
	if s.ModelSelectors.SessionForm.LevelSlotKey != "custom" {
		t.Fatalf("SessionForm.LevelSlotKey = %q, want custom", s.ModelSelectors.SessionForm.LevelSlotKey)
	}
	if err := tt.Click("medium"); err != nil {
		t.Fatalf("click custom medium effort block: %v", err)
	}
	if got := s.ModelSelectors.SessionForm.Effort; got != "medium" {
		t.Fatalf("custom effort = %q, want medium", got)
	}

	// Preview owner renders independently in light theme.
	previewTT := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		s.browserPreview(c, entry)
	}, 420, 260)
	previewTT.SetLocale("en")
	previewTT.Frame()
	if err := previewTT.Click("Fast"); err != nil {
		t.Fatalf("click Fast in ModelSelector-01 preview: %v", err)
	}
	if s.ModelSelectors.SessionPreview.Speed != "fast" {
		t.Fatalf("SessionPreview.Speed = %q, want fast", s.ModelSelectors.SessionPreview.Speed)
	}
	if s.ModelSelectors.SessionForm.Speed != "ultrafast" {
		t.Fatalf("preview click mutated Form owner: %q", s.ModelSelectors.SessionForm.Speed)
	}

	// Capture light-theme ModelSelector-01 detail screenshot when MILA_EVIDENCE is set.
	sLight := New()
	t.Cleanup(sLight.Close)
	sLight.ComponentsOnly = true
	sLight.Dark = false
	lightTT := ui.NewTester(func(c *ui.Context) { sLight.View(c) }, 1280, 1080)
	lightTT.SetLocale("zh-Hans")
	sLight.RestoreBrowserLocation("#components/ModelSelector-01")
	lightTT.Frame()
	shot(t, lightTT, "model_selector_01_light_zh")
}

func TestModelSelectorCodexUltraBarRegistrationAndIsolation(t *testing.T) {
	entry, ok := LookupCatalogCode("ModelSelector-02")
	if !ok {
		t.Fatal("ModelSelector-02 not registered")
	}
	if entry.ID != modelSelectorCodexID || entry.Index != 748 || !entry.LivePreview {
		t.Fatalf("unexpected ModelSelector-02 identity: %+v", entry)
	}
	if entry.NavigationGroup != "AI 组件" || entry.NavigationModule != "模型选择器" {
		t.Fatalf("unexpected ModelSelector-02 navigation: %s / %s", entry.NavigationGroup, entry.NavigationModule)
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 1280, 1200)
	tt.SetLocale("en")
	s.RestoreBrowserLocation("#components/ModelSelector-02")
	tt.Frame()

	// Select Ultrafast speed tier and verify stop independence & owner isolation.
	if err := tt.Click("Ultrafast"); err != nil {
		t.Fatalf("select Ultrafast in ModelSelector-02: %v", err)
	}
	if s.ModelSelectors.CodexForm.Speed != "ultrafast" {
		t.Fatalf("CodexForm.Speed = %q, want ultrafast", s.ModelSelectors.CodexForm.Speed)
	}
	if s.ModelSelectors.CodexForm.Effort != "ultra" {
		t.Fatalf("switching speed tier altered CodexForm.Effort: %q", s.ModelSelectors.CodexForm.Effort)
	}
	if s.ModelSelectors.CodexModule.Speed == "ultrafast" || s.ModelSelectors.CodexPreview.Speed == "ultrafast" {
		t.Fatal("CodexForm speed leaked into Module or Preview owners")
	}
	tt.Frame()
	shot(t, tt, "model_selector_02_dark_ultrafast")

	// Click "high" stop label on the Codex Ultra slider.
	if err := tt.Click("high"); err != nil {
		t.Fatalf("click high stop in ModelSelector-02: %v", err)
	}
	if s.ModelSelectors.CodexForm.Effort != "high" {
		t.Fatalf("CodexForm.Effort = %q, want high", s.ModelSelectors.CodexForm.Effort)
	}

	// Capture light-theme ModelSelector-02 detail screenshot when MILA_EVIDENCE is set.
	sLight := New()
	t.Cleanup(sLight.Close)
	sLight.ComponentsOnly = true
	sLight.Dark = false
	lightTT := ui.NewTester(func(c *ui.Context) { sLight.View(c) }, 1280, 1200)
	lightTT.SetLocale("zh-Hans")
	sLight.RestoreBrowserLocation("#components/ModelSelector-02")
	lightTT.Frame()
	if !lightTT.HasText("思考等级") {
		t.Fatalf("expected ModelSelector-02 zh-Hans workbench to render localized 思考等级 heading")
	}
	if lightTT.HasText("modelSelectorFieldEffort") {
		t.Fatalf("ModelSelector-02 leaked raw i18n key modelSelectorFieldEffort")
	}
	shot(t, lightTT, "model_selector_02_light_zh")

	// Module view route #components/module/model-selector loads cleanly.
	s.RestoreBrowserLocation("#components/module/model-selector")
	tt.Frame()
	shot(t, tt, "model_selector_module_dark")
}
