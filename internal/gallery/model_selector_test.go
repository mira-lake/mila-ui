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
			tt := newGalleryTester(t, s.View, 390, float32(height))
			tt.SetLocale(locale)
			tt.Frame()
			label := "GPT-6.2 Sol · Codex · xhigh · " + composerToolbarCopy(locale, "PermAuto")
			trigger, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok {
				t.Fatalf("missing first model action %q", label)
			}
			x, y := trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2
			t.Logf("model trigger center at %.0f DIP", y)
			if height-y < height/3 {
				t.Errorf("too little of the first viewport remains for the model panel below the trigger")
			}
			tt.ClickAt(ui.Point{X: x, Y: y})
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
	if entry.NavigationGroup != "AI 对话与执行" || entry.NavigationModule != "模型选择器" {
		t.Fatalf("unexpected ModelSelector-01 navigation: %s / %s", entry.NavigationGroup, entry.NavigationModule)
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	tt := newGalleryTester(t, func() { s.View() }, 1280, 1200)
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
	if !ok || gpBtn.Offscreen {
		t.Fatal("missing Gemini Pro (Personal) provider button in ModelSelector-01")
	}
	tt.MoveTo(ui.Point{X: gpBtn.Bounds.X + gpBtn.Bounds.W/2, Y: gpBtn.Bounds.Y + gpBtn.Bounds.H/2})
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || tip.Offscreen || tip.Bounds.W <= 0 || tip.Bounds.H <= 0 {
		t.Fatalf("missing visible provider tooltip for %q: %+v", gpBtn.Name, tip)
	}
	if tip.Name != gpBtn.Name {
		label, ok := tt.AccessByRole(ui.RoleText, gpBtn.Name)
		if !ok || label.Offscreen || !tip.Bounds.Contains(label.Bounds.Center()) {
			t.Fatalf("tooltip %+v does not show the hovered provider %q", tip, gpBtn.Name)
		}
	}
	if tip.Bounds.X < gpBtn.Bounds.X+gpBtn.Bounds.W {
		t.Fatalf("expected provider rail tooltip to open to the right of button %+v, got tooltip %+v", gpBtn.Bounds, tip.Bounds)
	}
	shot(t, tt, "model_selector_01_dark_ultrafast")

	// Switch to Claude provider -> generic modelpicker.BasicSlider on Claude Opus 5.5 -> auto card on Claude Haiku 5.5.
	if err := tt.Click("Claude"); err != nil {
		t.Fatalf("switch provider rail to Claude in ModelSelector-01: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Claude Opus 5.5"); err != nil {
		t.Fatalf("select Claude Opus 5.5 in ModelSelector-01: %v", err)
	}
	tt.Frame()
	claudeSl, ok := tt.AccessByRole(ui.RoleSlider, "Reasoning effort")
	if !ok || claudeSl.Max != 5 || claudeSl.Bounds.H != 36 {
		t.Fatalf("expected 6-stop 36-DIP modelpicker.BasicSlider for Claude Opus 5.5, got %+v (ok=%v)", claudeSl, ok)
	}
	claudePerm, ok := tt.AccessByRole(ui.RoleRadio, "Full Access")
	if !ok {
		t.Fatal("missing Full Access radio under Claude Opus 5.5")
	}
	if err := tt.Click("Claude Haiku 5.5"); err != nil {
		t.Fatalf("select Claude Haiku 5.5 in ModelSelector-01: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSlider, "Reasoning effort"); ok {
		t.Fatalf("expected no-effort model Claude Haiku 5.5 to hide reasoning slider")
	}
	haikuPerm, ok := tt.AccessByRole(ui.RoleRadio, "Full Access")
	if !ok || haikuPerm.Bounds.Y != claudePerm.Bounds.Y {
		t.Fatalf("switching to auto-reasoning shifted permission Y: haiku=%.1f claude=%.1f", haikuPerm.Bounds.Y, claudePerm.Bounds.Y)
	}
	// Return to Codex provider and GPT-6.2 Sol and verify exact height/position parity.
	if err := tt.Click("Codex"); err != nil {
		t.Fatalf("switch back to Codex in ModelSelector-01: %v", err)
	}
	tt.Frame()
	if err := tt.Click("GPT-6.2 Sol"); err != nil {
		t.Fatalf("select GPT-6.2 Sol in ModelSelector-01: %v", err)
	}
	tt.Frame()
	if got := s.ModelSelectors.SessionForm.Speed; got != "ultrafast" {
		t.Fatalf("restored Sol speed = %q, want ultrafast", got)
	}
	codexSl, ok := tt.AccessByRole(ui.RoleSlider, "Reasoning effort")
	if !ok || codexSl.Bounds.H != claudeSl.Bounds.H || codexSl.Bounds.Y != claudeSl.Bounds.Y {
		t.Fatalf("Codex and Basic sliders diverged vertically: codex=%+v claude=%+v", codexSl.Bounds, claudeSl.Bounds)
	}
	codexPerm, ok := tt.AccessByRole(ui.RoleRadio, "Full Access")
	if !ok || codexPerm.Bounds.Y != claudePerm.Bounds.Y {
		t.Fatalf("switching between Codex and Basic shifted permission Y: codex=%.1f claude=%.1f", codexPerm.Bounds.Y, claudePerm.Bounds.Y)
	}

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
	if s.ModelSelectors.SessionForm.LevelSlotKey.Peek() != "custom" {
		t.Fatalf("SessionForm.LevelSlotKey = %q, want custom", s.ModelSelectors.SessionForm.LevelSlotKey.Peek())
	}
	if err := tt.Click("medium"); err != nil {
		t.Fatalf("click custom medium effort block: %v", err)
	}
	if got := s.ModelSelectors.SessionForm.Effort; got != "medium" {
		t.Fatalf("custom effort = %q, want medium", got)
	}

	// Preview owner renders independently in light theme.
	previewTT := newGalleryTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		s.browserPreview(entry)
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
		t.Fatalf("preview click mutated Form owner: got %q, want ultrafast", s.ModelSelectors.SessionForm.Speed)
	}

	// Capture light-theme ModelSelector-01 detail screenshot when MILA_EVIDENCE is set.
	sLight := New()
	t.Cleanup(sLight.Close)
	sLight.ComponentsOnly = true
	sLight.Dark = false
	lightTT := newGalleryTester(t, func() { sLight.View() }, 1280, 1080)
	lightTT.SetLocale("zh-Hans")
	sLight.RestoreBrowserLocation("#components/ModelSelector-01")
	lightTT.Frame()
	shot(t, lightTT, "model_selector_01_light_zh")
}

func TestModelSelectorBasicReasoningBarRegistrationAndIsolation(t *testing.T) {
	entry, ok := LookupCatalogCode("ModelSelector-02")
	if !ok {
		t.Fatal("ModelSelector-02 not registered")
	}
	if entry.ID != modelSelectorBasicID || entry.Index != 783 || !entry.LivePreview {
		t.Fatalf("unexpected ModelSelector-02 identity: %+v", entry)
	}
	if entry.NavigationGroup != "AI 对话与执行" || entry.NavigationModule != "模型选择器" {
		t.Fatalf("unexpected ModelSelector-02 navigation: %s / %s", entry.NavigationGroup, entry.NavigationModule)
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	tt := newGalleryTester(t, func() { s.View() }, 1280, 1200)
	tt.SetLocale("en")
	s.RestoreBrowserLocation("#components/ModelSelector-02")
	tt.Frame()

	// Click "low" stop on the default 4-stop modelpicker.BasicSlider without leaking to Module or Preview owners.
	if err := tt.Click("Low"); err != nil {
		t.Fatalf("click Low stop in ModelSelector-02: %v", err)
	}
	if s.ModelSelectors.BasicForm.Effort.Peek() != "low" {
		t.Fatalf("BasicForm.Effort = %q, want low", s.ModelSelectors.BasicForm.Effort.Peek())
	}
	s.ModelSelectors.BasicModule.seed()
	s.ModelSelectors.BasicPreview.seed()
	if s.ModelSelectors.BasicModule.Effort.Peek() == "low" || s.ModelSelectors.BasicPreview.Effort.Peek() == "low" {
		t.Fatal("BasicForm effort leaked into Module or Preview owners")
	}

	// Switch to Long-label 5 stops preset and Narrow (220 DIP) width.
	if err := tt.Click("Long-label 5 stops"); err != nil {
		t.Fatalf("select Long-label 5 stops in ModelSelector-02: %v", err)
	}
	tt.Frame()
	if s.ModelSelectors.BasicForm.PresetKey.Peek() != "long" {
		t.Fatalf("BasicForm.PresetKey = %q, want long", s.ModelSelectors.BasicForm.PresetKey.Peek())
	}
	if err := tt.Click("Narrow (220 DIP)"); err != nil {
		t.Fatalf("select Narrow (220 DIP) in ModelSelector-02: %v", err)
	}
	tt.Frame()
	if s.ModelSelectors.BasicForm.WidthKey.Peek() != "narrow" {
		t.Fatalf("BasicForm.WidthKey = %q, want narrow", s.ModelSelectors.BasicForm.WidthKey.Peek())
	}
	if sl, ok := tt.AccessByRole(ui.RoleSlider, "Basic Reasoning Bar"); !ok {
		t.Fatalf("missing Basic Reasoning Bar slider in narrow mode")
	} else if sl.Bounds.W < 219 || sl.Bounds.W > 221 {
		t.Fatalf("narrow mode slider width = %.1f, want 220 DIP", sl.Bounds.W)
	}
	if !tt.HasText("3 / 5") {
		t.Fatalf("expected narrow 220 DIP long-label preset to render compact readout 3 / 5")
	}
	shot(t, tt, "model_selector_02_basic_dark_narrow")

	// Preview owner renders independently in light theme.
	previewTT := newGalleryTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		s.browserPreview(entry)
	}, 420, 220)
	previewTT.SetLocale("en")
	previewTT.Frame()
	if err := previewTT.Click("Medium"); err != nil {
		t.Fatalf("click Medium in ModelSelector-02 preview: %v", err)
	}
	if s.ModelSelectors.BasicPreview.Effort.Peek() != "medium" {
		t.Fatalf("BasicPreview.Effort = %q, want medium", s.ModelSelectors.BasicPreview.Effort.Peek())
	}

	// Verify zh-Hans localization has no leaked i18n keys.
	sLight := New()
	t.Cleanup(sLight.Close)
	sLight.ComponentsOnly = true
	sLight.Dark = false
	lightTT := newGalleryTester(t, func() { sLight.View() }, 1280, 1200)
	lightTT.SetLocale("zh-Hans")
	sLight.RestoreBrowserLocation("#components/ModelSelector-02")
	lightTT.Frame()
	if !lightTT.HasText("通用基础思考条") {
		t.Fatalf("expected ModelSelector-02 zh-Hans workbench to render localized 通用基础思考条 heading")
	}
	if lightTT.HasText("modelSelectorBasicTitle") {
		t.Fatalf("ModelSelector-02 leaked raw i18n key modelSelectorBasicTitle")
	}
	shot(t, lightTT, "model_selector_02_basic_light_zh")
}

func TestModelSelectorCodexUltraBarRegistrationAndIsolation(t *testing.T) {
	entry, ok := LookupCatalogCode("ModelSelector-03")
	if !ok {
		t.Fatal("ModelSelector-03 not registered")
	}
	if entry.ID != modelSelectorCodexID || entry.Index != 748 || !entry.LivePreview {
		t.Fatalf("unexpected ModelSelector-03 identity: %+v", entry)
	}
	if entry.NavigationGroup != "AI 对话与执行" || entry.NavigationModule != "模型选择器" {
		t.Fatalf("unexpected ModelSelector-03 navigation: %s / %s", entry.NavigationGroup, entry.NavigationModule)
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	tt := newGalleryTester(t, func() { s.View() }, 1280, 1200)
	tt.SetLocale("en")
	s.RestoreBrowserLocation("#components/ModelSelector-03")
	tt.Frame()

	checkPreset := func(want string) {
		t.Helper()
		for _, label := range []string{"Ultra · Standard", "High · Fast", "High · Ultrafast", "Ultra · Ultrafast"} {
			if b, ok := tt.AccessByRole(ui.RoleButton, label); !ok || b.Checked != (label == want) {
				t.Fatalf("preset %q present=%t checked=%t, want selected %q", label, ok, b.Checked, want)
			}
		}
	}
	checkPreset("Ultra · Standard")
	// Select Ultrafast speed tier and verify stop independence & owner isolation.
	if err := tt.Click("Ultrafast"); err != nil {
		t.Fatalf("select Ultrafast in ModelSelector-03: %v", err)
	}
	if s.ModelSelectors.CodexForm.Speed.Peek() != "ultrafast" {
		t.Fatalf("CodexForm.Speed = %q, want ultrafast", s.ModelSelectors.CodexForm.Speed.Peek())
	}
	if s.ModelSelectors.CodexForm.Effort.Peek() != "ultra" {
		t.Fatalf("switching speed tier altered CodexForm.Effort: %q", s.ModelSelectors.CodexForm.Effort.Peek())
	}
	s.ModelSelectors.CodexModule.seed()
	s.ModelSelectors.CodexPreview.seed()
	if s.ModelSelectors.CodexModule.Speed.Peek() == "ultrafast" || s.ModelSelectors.CodexPreview.Speed.Peek() == "ultrafast" {
		t.Fatal("CodexForm speed leaked into Module or Preview owners")
	}
	tt.Frame()
	checkPreset("Ultra · Ultrafast")
	shot(t, tt, "model_selector_03_dark_ultrafast")

	// Click "high" stop label on the Codex Ultra slider.
	if err := tt.Click("high"); err != nil {
		t.Fatalf("click high stop in ModelSelector-03: %v", err)
	}
	if s.ModelSelectors.CodexForm.Effort.Peek() != "high" {
		t.Fatalf("CodexForm.Effort = %q, want high", s.ModelSelectors.CodexForm.Effort.Peek())
	}
	checkPreset("High · Ultrafast")
	mustClick(t, tt, "High · Fast")
	checkPreset("High · Fast")
	mustClick(t, tt, "low")
	checkPreset("")

	// Capture light-theme ModelSelector-03 detail screenshot when MILA_EVIDENCE is set.
	sLight := New()
	t.Cleanup(sLight.Close)
	sLight.ComponentsOnly = true
	sLight.Dark = false
	lightTT := newGalleryTester(t, func() { sLight.View() }, 1280, 1200)
	lightTT.SetLocale("zh-Hans")
	sLight.RestoreBrowserLocation("#components/ModelSelector-03")
	lightTT.Frame()
	if !lightTT.HasText("思考等级") {
		t.Fatalf("expected ModelSelector-03 zh-Hans workbench to render localized 思考等级 heading")
	}
	if lightTT.HasText("modelSelectorFieldEffort") {
		t.Fatalf("ModelSelector-03 leaked raw i18n key modelSelectorFieldEffort")
	}
	shot(t, lightTT, "model_selector_03_light_zh")

	// Module view route #components/module/model-selector loads cleanly.
	s.RestoreBrowserLocation("#components/module/model-selector")
	tt.Frame()
	shot(t, tt, "model_selector_module_dark")
}

func TestModelSelectorSpeedRequiresOwnPrimaryPress(t *testing.T) {
	var d codexUltraBarDemo
	disabled := ui.NewSignal(false)
	tt := newGalleryTester(t, func() {
		ui.Column().Disabled(disabled).Children(func() { renderCodexUltraBar(&d, false) })
	}, 720, 480, reducedMotionTesterOptions)
	tt.SetLocale("en")
	tt.Frame()
	center := func(label string) ui.Point {
		t.Helper()
		b, ok := tt.Find(label)
		if !ok || b.W <= 0 || b.H <= 0 {
			t.Fatalf("missing control %q", label)
		}
		return ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	}
	fast, ultra := center("Fast"), center("Ultrafast")
	for _, button := range []int{1, 2} {
		tt.Press(fast, 0)
		tt.PressButton(ultra, button, 1)
		tt.Release(ultra)
		tt.ReleaseButton(ultra, button)
		if d.Speed.Peek() != "standard" {
			t.Fatalf("button %d moved speed selection to %q", button, d.Speed.Peek())
		}
	}
	tt.Press(ultra, 0)
	disabled.Set(true)
	tt.Release(ultra)
	disabled.Set(false)
	d.Disabled.Set(true)
	tt.ClickAt(ultra)
	d.Disabled.Set(false)
	if d.Speed.Peek() != "standard" {
		t.Fatal("disabled speed toggle accepted input")
	}
	tt.Frame()
	tt.ClickAt(ultra)
	if d.Speed.Peek() != "ultrafast" || !tt.Checked("Ultrafast") {
		t.Fatal("speed toggle did not recover after re-enabling")
	}
	track, ok := tt.AccessByRole(ui.RoleSlider, "Codex Ultra Reasoning Bar")
	if !ok || track.Max != 5 {
		t.Fatalf("missing reasoning slider %+v", track)
	}
	r := track.Bounds
	tt.Press(ui.Point{X: r.X + r.W - 16, Y: r.Y + r.H/2}, 0)
	tt.MoveTo(ui.Point{X: r.X + 16, Y: r.Y - 8})
	tt.Release(ui.Point{X: r.X + 16, Y: r.Y - 8})
	if d.Effort.Peek() != "low" || d.Speed.Peek() != "ultrafast" {
		t.Fatal("adjusting effort interrupted the speed selection")
	}
	if err := tt.Focus("Fast"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeySpace)
	if d.Speed.Peek() != "fast" || !tt.Checked("Fast") || tt.Checked("Ultrafast") {
		t.Fatal("keyboard activation did not update the speed switches")
	}
}

func TestModelSelectorFormsUseCompiledCanonicalCode(t *testing.T) {
	s := New()
	defer s.Close()
	for _, tc := range []struct {
		code    string
		section func() documentDetail
	}{
		{"ModelSelector-01", s.modelSelectorSessionSections},
		{"ModelSelector-02", s.modelSelectorBasicSections},
		{"ModelSelector-03", s.modelSelectorCodexSections},
	} {
		want := compiledExample(tc.code)
		for _, lang := range []string{"zh-Hans", "en"} {
			s.locale = lang
			detail := tc.section()
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("%s (%s): expected static compiled example, dynamic=%v", tc.code, lang, detail.BuildCode != nil)
			}
		}
	}
}

func TestModelSelectorBasicFeedbackLabelAndToggleStates(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ModelSelector-02")
	tt := newGalleryTester(t, s.View, 1280, 1200, reducedMotionTesterOptions)
	tt.SetLocale("en")
	tt.Frame()

	// Feedback should match the human stop label shown in the header badge rather than raw internal IDs.
	mustClick(t, tt, "Extra High")
	if !tt.HasText("Current stop: Extra High · 4 stops.") {
		t.Fatalf("ModelSelector-02 feedback did not use display label Extra High: %v", tt.Texts())
	}

	// Demo toggle buttons must expose switch role and checked state when active.
	for _, label := range []string{modelSelectorCopy("en", "ToggleDisabled"), modelSelectorCopy("en", "ToggleReduceMotion")} {
		sw, ok := tt.AccessByRole(ui.RoleSwitch, label)
		if !ok || sw.Checked {
			t.Fatalf("demo toggle %q before click: ok=%v checked=%v", label, ok, sw.Checked)
		}
		tt.ClickAt(sw.Bounds.Center())
		sw, ok = tt.AccessByRole(ui.RoleSwitch, label)
		if !ok || !sw.Checked {
			t.Fatalf("demo toggle %q after click did not become checked: ok=%v checked=%v", label, ok, sw.Checked)
		}
		tt.ClickAt(sw.Bounds.Center())
		sw, ok = tt.AccessByRole(ui.RoleSwitch, label)
		if !ok || sw.Checked {
			t.Fatalf("demo toggle %q second click did not uncheck: ok=%v checked=%v", label, ok, sw.Checked)
		}
	}
}
