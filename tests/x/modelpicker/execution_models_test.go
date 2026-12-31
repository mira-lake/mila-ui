package modelpicker_test

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestModelPanelProviderTooltipsDismissOnLeave(t *testing.T) {
	for _, width := range []float32{600, 460} {
		var state modelpicker.State
		providers := []modelpicker.Provider{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}}
		models := []modelpicker.Model{{ID: "m", Label: "Model", ProviderID: "a"}}
		h := testkit.New(t, func() {
			ui.Column().Style(style.Padding(48)).Children(func() {
				modelpicker.Panel(&state, modelpicker.Options{
					Providers:  testkit.Fixed(providers),
					Models:     testkit.Fixed(models),
					ProviderID: prop.Str("a"), ModelID: prop.Str("m"),
				}, width)
			})
		}, testkit.WithSize(780, 630), testkit.WithReduceMotion(true))
		for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			h.SetDirection(dir)
			for _, label := range []string{"First", "Second"} {
				btn := h.MustAccessByRole(ui.RoleButton, label).Bounds
				h.MoveTo(btn.Center())
				h.Advance(time.Second)
				tip := h.MustAccessByRole(ui.RoleTooltip, "").Bounds
				if tip.Empty() || !tip.Contains(h.MustFind(label).Center()) {
					t.Fatalf("missing tooltip for %q at %v: %v", label, btn, tip)
				}
				if width == 460 {
					if tip.Y+tip.H > btn.Y {
						t.Fatalf("horizontal bar tooltip should be above its anchor: %v vs %v", tip, btn)
					}
				} else if (dir == ui.LeftToRight && tip.X < btn.X+btn.W) || (dir == ui.RightToLeft && tip.X+tip.W > btn.X) {
					t.Fatalf("%v provider tooltip should be beside its anchor: %v vs %v", dir, tip, btn)
				}
				h.MoveTo(ui.Point{})
				if left, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
					t.Fatalf("tooltip %q at %v remained after leaving %q", left.Name, left.Bounds, label)
				}
			}

			// Moving directly between buttons should replace the tip without another dwell.
			h.MoveTo(h.MustAccessByRole(ui.RoleButton, "First").Bounds.Center())
			h.Advance(time.Second)
			h.MustAccessByRole(ui.RoleTooltip, "First")
			h.MoveTo(h.MustAccessByRole(ui.RoleButton, "Second").Bounds.Center())
			h.Frame()
			h.MustAccessByRole(ui.RoleTooltip, "Second")
			if _, ok := h.AccessByRole(ui.RoleTooltip, "First"); ok {
				t.Fatal("previous provider tooltip remained after moving to the next button")
			}
			h.MoveTo(ui.Point{})
			if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
				t.Fatal("provider tooltip remained after leaving the rail")
			}
		}
	}
}

func TestModelPanelProviderRailOverflowScroll(t *testing.T) {
	providers := []modelpicker.Provider{
		{ID: "p1", Label: "Group", Icon: icons.Layers()},
		{ID: "p2", Label: "Second", Icon: icons.Compass()},
		{ID: "p3", Label: "GroupSet", Icon: icons.Code()},
		{ID: "p4", Label: "Sample GP", Badge: "GP", Icon: icons.Cloud()},
		{ID: "p5", Label: "Sample GU", Badge: "GU", Icon: icons.Cloud()},
		{ID: "p6", Label: "Desk", Icon: icons.Circle()},
		{ID: "p7", Label: "Grid", Icon: icons.Star()},
		{ID: "p8", Label: "Collection", Icon: icons.Box()},
		{ID: "p9", Label: "Group Work", Badge: "CW", Icon: icons.Layers()},
		{ID: "p10", Label: "Second Team", Badge: "CT", Icon: icons.Compass()},
		{ID: "p11", Label: "Sample Bucket", Badge: "GV", Icon: icons.Cloud()},
	}
	models := []modelpicker.Model{
		{ID: "m1", Label: "Row-6.2 Sol", ProviderID: "p1", Icon: icons.Layers(), Favorite: true},
		{ID: "m2", Label: "Row-6.2 Extra", ProviderID: "p1", Icon: icons.Layers()},
		{ID: "m11", Label: "Sample 4 Bucket", ProviderID: "p11", Icon: icons.Cloud()},
	}

	execState := &modelpicker.State{}
	providerID := "p1"
	modelID := "m1"

	rev := ui.NewSignal(0)
	tt := testkit.NewDeferred(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		ui.Column().Style(style.Width(style.Fill), style.Padding(16)).Children(func() {
			modelpicker.Panel(execState, modelpicker.Options{
				Providers:        testkit.Fixed(providers),
				ProviderID:       func() string { rev.Get(); return providerID },
				OnProviderChange: func(id string) { providerID = id; rev.Set(rev.Peek() + 1) },
				Models:           testkit.Fixed(models),
				ModelID:          func() string { rev.Get(); return modelID },
				OnModelChange:    func(id string) { modelID = id; rev.Set(rev.Peek() + 1) },
				OnToggleFavorite: func(string) {},
			}, 600)
		})
	}, 660, 480, testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Hover the leftmost provider rail to reveal the bottom micro-nudge chevron.
	p1Btn, ok := tt.AccessByRole(ui.RoleButton, "Group")
	if !ok {
		t.Fatalf("missing Group provider button")
	}
	tt.MoveTo(ui.Point{X: p1Btn.Bounds.X + p1Btn.Bounds.W/2, Y: p1Btn.Bounds.Y + p1Btn.Bounds.H/2})
	tt.Frame()

	downBtn, ok := tt.AccessByRole(ui.RoleButton, "Scroll providers down")
	if !ok {
		t.Fatalf("expected Scroll providers down micro-arrow on hovered 11-provider rail")
	}
	tt.ClickAt(ui.Point{X: downBtn.Bounds.X + downBtn.Bounds.W/2, Y: downBtn.Bounds.Y + downBtn.Bounds.H/2})
	tt.Frame()
	tt.Frame()

	// After scrolling down, the upward micro-nudge chevron becomes available.
	if _, ok := tt.AccessByRole(ui.RoleButton, "Scroll providers up"); !ok {
		t.Fatalf("expected Scroll providers up micro-arrow after scrolling down")
	}

	// Favorites star stays pinned at the top of the rail regardless of scroll offset.
	favBtn, ok := tt.AccessByRole(ui.RoleButton, "Favorites")
	if !ok {
		t.Fatalf("missing sticky Favorites button")
	}
	if favBtn.Bounds.Y > 40 {
		t.Fatalf("Favorites button did not stay pinned near top of rail: %+v", favBtn.Bounds)
	}

	// Programmatically switching to the 11th provider auto-scrolls it into view.
	providerID = "p11"
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	tt.Frame()
	p11Btn, ok := tt.AccessByRole(ui.RoleButton, "Sample Bucket")
	if !ok {
		t.Fatalf("missing 11th provider button")
	}
	if p11Btn.Bounds.Y+p11Btn.Bounds.H > 320 {
		t.Fatalf("expected 11th provider auto-scrolled into visible rail area, got bounds=%+v", p11Btn.Bounds)
	}
}

func TestModelPanelProviderRevealHonorsReducedMotion(t *testing.T) {
	providers := make([]modelpicker.Provider, 14)
	models := make([]modelpicker.Model, len(providers))
	for i := range providers {
		provider := fmt.Sprintf("Provider %02d", i+1)
		providers[i] = modelpicker.Provider{ID: provider, Label: provider}
		models[i] = modelpicker.Model{ID: provider, Label: "Model " + provider, ProviderID: provider}
	}
	for _, mode := range []struct {
		name                  string
		local, system, midway bool
	}{
		{name: "normal"},
		{name: "instance", local: true},
		{name: "system", system: true},
		{name: "instance enabled during scroll", local: true, midway: true},
		{name: "system enabled during scroll", system: true, midway: true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			var state modelpicker.State
			active := providers[0].ID
			local := ui.NewSignal(mode.local && !mode.midway)
			var levelRendered, levelReduced bool
			rev := ui.NewSignal(0)
			tt := testkit.NewDeferred(t, func() {
				theme.WithReducedMotion(local, func() {
					modelpicker.Panel(&state, modelpicker.Options{
						Providers:  testkit.Fixed(providers),
						ProviderID: func() string { rev.Get(); return active },
						Models:     testkit.Fixed(models),
						ModelID:    func() string { rev.Get(); return active },
						RenderLevel: func(ctx ui.Reader[*modelpicker.LevelContext]) {
							red := motion.Reduced()
							ui.Effect(func() {
								_ = ctx.Get()
								levelRendered, levelReduced = true, red.Get()
							})
							ui.Box().Style(style.Height(56))
						},
					}, 600)
				})
			}, 660, 480, testkit.WithReduceMotion(mode.system && !mode.midway))
			tt.SetLocale("en")
			tt.Advance(time.Second)
			firstProvider, ok := tt.AccessByRole(ui.RoleButton, active)
			if !ok {
				t.Fatal("missing initial provider")
			}
			tt.MoveTo(ui.Point{X: firstProvider.Bounds.X + firstProvider.Bounds.W/2, Y: firstProvider.Bounds.Y + firstProvider.Bounds.H/2})
			active = providers[len(providers)-1].ID
			levelRendered = false
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			if mode.midway {
				tt.Advance(65 * time.Millisecond)
				levelRendered = false
				if mode.system {
					tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				} else {
					local.Set(true)
					rev.Set(rev.Peek() + 1)
					tt.Frame()
				}
			}
			tt.Frame()
			initial, _ := tt.AccessByRole(ui.RoleButton, active)
			_, immediatelyCanScrollBack := tt.AccessByRole(ui.RoleButton, "Scroll providers up")
			reduced := mode.local || mode.system
			if !levelRendered || levelReduced != reduced {
				t.Errorf("custom level renderer got reduced motion %t, want %t", levelReduced, reduced)
			}
			tt.Advance(time.Second)
			settled, ok := tt.AccessByRole(ui.RoleButton, active)
			if !ok || settled.Bounds.Y+settled.Bounds.H > 300 {
				t.Fatal("selected provider never scrolled into view")
			}
			if (initial.Bounds == settled.Bounds) != reduced || immediatelyCanScrollBack != reduced {
				t.Fatalf("initial provider reveal: bounds=%v settled=%v can scroll up=%t, reduced=%t", initial.Bounds, settled.Bounds, immediatelyCanScrollBack, reduced)
			}
		})
	}
}

func TestModelPickerSpeedResolution(t *testing.T) {
	standard := modelpicker.SpeedMode{ID: "standard", Label: "Standard"}
	fast := modelpicker.SpeedMode{ID: "fast", Label: "Rush", Speed: modelpicker.SpeedFast}
	ultra := modelpicker.SpeedMode{ID: "ultra", Label: "Ultra", Speed: modelpicker.SpeedUltrafast}
	disabledUltra := ultra
	disabledUltra.Disabled = true
	tests := []struct {
		name         string
		modes        []modelpicker.SpeedMode
		effort       string
		speed        string
		defaultSpeed string
		fast         bool
		supportsFast bool
		want         modelpicker.SpeedMode
		wantSupport  bool
	}{
		{name: "no tiers", effort: "obsolete", speed: "ultra", defaultSpeed: "ultra", fast: true},
		{name: "sole disabled tier", modes: []modelpicker.SpeedMode{disabledUltra}},
		{name: "all tiers disabled", modes: []modelpicker.SpeedMode{
			disabledUltra,
			{ID: "standard", Label: "Standard", Disabled: true},
		}, speed: "ultra", defaultSpeed: "standard", fast: true, supportsFast: true},
		{name: "sole enabled booster", modes: []modelpicker.SpeedMode{ultra}, want: ultra, wantSupport: true},
		{name: "explicit standard takes precedence", modes: []modelpicker.SpeedMode{fast, ultra, standard},
			speed: "standard", defaultSpeed: "ultra", fast: true, want: standard, wantSupport: true},
		{name: "explicit booster takes precedence", modes: []modelpicker.SpeedMode{standard, fast, ultra},
			speed: "ultra", defaultSpeed: "standard", fast: true, want: ultra, wantSupport: true},
		{name: "legacy Fast resolves an enabled tier before default", modes: []modelpicker.SpeedMode{ultra, fast, standard},
			speed: "stale", defaultSpeed: "ultra", fast: true, want: fast, wantSupport: true},
		{name: "enabled default beats catalog order", modes: []modelpicker.SpeedMode{fast, ultra, standard},
			defaultSpeed: "ultra", want: ultra, wantSupport: true},
		{name: "disabled default and selection skip to enabled tier", modes: []modelpicker.SpeedMode{disabledUltra, fast, standard},
			speed: "ultra", defaultSpeed: "ultra", want: fast, wantSupport: true},
		{name: "unknown default falls back in catalog order", modes: []modelpicker.SpeedMode{disabledUltra, standard, fast},
			defaultSpeed: "obsolete", want: standard, wantSupport: true},
		{name: "binary Fast off", supportsFast: true, wantSupport: true},
		{name: "binary Fast on", supportsFast: true, fast: true, wantSupport: true,
			want: modelpicker.SpeedMode{ID: "fast", Label: "Quick", Speed: modelpicker.SpeedFast}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			model := modelpicker.Model{
				ID: "atlas", Label: "Atlas", DefaultEffort: "high",
				SupportedEfforts: []modelpicker.Level{{ID: "high", Label: "High"}},
			}
			var picker, panel modelpicker.State
			var level modelpicker.LevelContext
			var callbacks int
			rev := ui.NewSignal(0)
			tt := testkit.NewToolbar(t, 780, 590, false, func() {
				testkit.WithReducedMotion(func() {
					opts := modelpicker.Options{
						Models:         func() []modelpicker.Model { rev.Get(); return []modelpicker.Model{model} },
						ModelID:        prop.Str("atlas"),
						Effort:         prop.Str(tc.effort),
						Speed:          prop.Str(tc.speed),
						Fast:           prop.Flag(tc.fast),
						FastLabel:      prop.Str("Quick"),
						OnSpeedChange:  func(string) { callbacks++ },
						OnFastChange:   func(bool) { callbacks++ },
						OnEffortChange: func(string) { callbacks++ },
						RenderLevel: func(ctx ui.Reader[*modelpicker.LevelContext]) {
							ui.Effect(func() { level = *ctx.Get() })
						},
					}
					ui.Row().Children(func() {
						modelpicker.Picker(&picker, opts)
					})

					modelpicker.Panel(&panel, opts, 520)
				})
			})
			neutral, ok := tt.AccessByRole(ui.RoleButton, "Atlas")
			if !ok {
				t.Fatal("missing neutral picker trigger")
			}

			model.SupportedSpeeds = tc.modes
			model.DefaultSpeed = tc.defaultSpeed
			model.SupportsFast = tc.supportsFast
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			boosted := tc.want.Speed != modelpicker.SpeedStandard
			label := "Atlas"
			if boosted {
				label += " · " + tc.want.Label
			}
			trigger, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok {
				t.Fatalf("missing trigger accessible name %q", label)
			}
			if boosted && trigger.Bounds.W <= neutral.Bounds.W || !boosted && trigger.Bounds.W != neutral.Bounds.W {
				t.Fatalf("trigger width = %v, neutral = %v, boosted = %t", trigger.Bounds.W, neutral.Bounds.W, boosted)
			}
			if level.SpeedID != tc.want.ID || level.ActiveSpeed.ID != tc.want.ID ||
				level.HasActiveSpeed != (tc.want.ID != "") || level.Speed != tc.want.Speed ||
				level.Fast != boosted || level.SupportsFast != tc.wantSupport {
				t.Fatalf("level speed = %q/%v, has active = %v, Fast = %v, SupportsFast = %v; want %+v, SupportsFast = %v",
					level.SpeedID, level.Speed, level.HasActiveSpeed, level.Fast, level.SupportsFast, tc.want, tc.wantSupport)
			}
			if level.SelectedID != tc.effort || level.HasActiveLevel {
				t.Fatalf("picker applied host effort default: selected=%q, active=%v", level.SelectedID, level.HasActiveLevel)
			}
			for _, mode := range tc.modes {
				if mode.Speed == modelpicker.SpeedStandard {
					continue
				}
				node, ok := tt.AccessByRole(ui.RoleSwitch, mode.Label)
				if !ok || node.Checked != (mode.ID == tc.want.ID) || node.Disabled != mode.Disabled {
					t.Errorf("tier %q: got %+v (found=%v)", mode.ID, node, ok)
				}
			}
			binary, hasBinary := tt.AccessByRole(ui.RoleSwitch, "Quick")
			if hasBinary != (len(tc.modes) == 0) ||
				hasBinary && (binary.Checked != boosted || binary.Disabled == tc.supportsFast) {
				t.Errorf("legacy Fast switch = %+v (found=%v)", binary, hasBinary)
			}
			if callbacks != 0 {
				t.Errorf("rendering emitted %d selection callbacks", callbacks)
			}
		})
	}
}

func TestModelPanelThreeTierSpeedModes(t *testing.T) {
	if modelpicker.UltrafastIcon() == nil {
		t.Fatalf("expected non-nil UltrafastIcon SVG")
	}
	execState := &modelpicker.State{}
	pickerState := &modelpicker.State{}
	rowSpeeds := []modelpicker.SpeedMode{
		{ID: "standard", Label: "Standard", Speed: modelpicker.SpeedStandard},
		{ID: "fast", Label: "Fast", Speed: modelpicker.SpeedFast},
		{ID: "ultrafast", Label: "Ultrafast", Speed: modelpicker.SpeedUltrafast},
	}
	models := []modelpicker.Model{
		{
			ID:               "row-6.2-sol",
			Label:            "Row-6.2 Sol",
			ShortLabel:       "Row-6.2 Sol",
			Provider:         "Group",
			Meta:             "1M ctx",
			Icon:             icons.Layers(),
			SupportedEfforts: sampleExecutionModels()[0].SupportedEfforts,
			DefaultEffort:    "high",
			SupportedSpeeds:  rowSpeeds,
			DefaultSpeed:     "standard",
		},
	}
	effort := "high"
	speedID := "standard"
	var lastFast bool
	var ctxSpeed modelpicker.Speed
	var events []string
	adopt := false

	rev := ui.NewSignal(0)
	tt := testkit.NewDeferred(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		opts := modelpicker.Options{
			Models:         testkit.Fixed(models),
			ModelID:        prop.Str("row-6.2-sol"),
			Effort:         func() string { rev.Get(); return effort },
			OnEffortChange: func(id string) { effort = id; rev.Set(rev.Peek() + 1) },
			Speed:          func() string { rev.Get(); return speedID },
			OnSpeedChange: func(id string) {
				events = append(events, "speed="+id)
				if adopt {
					speedID = id
				}
			},
			OnFastChange: func(on bool) {
				events = append(events, fmt.Sprintf("fast=%t", on))
				if adopt {
					lastFast = on
					rev.Set(rev.Peek() + 1)
				}
			},
			RenderLevel: func(ctx ui.Reader[*modelpicker.LevelContext]) {
				sel := ui.NewSignal(ctx.Peek().SelectedID).OwnedWrite()
				ui.Effect(func() {
					cur := ctx.Get()
					ctxSpeed = cur.Speed
					sel.Set(cur.SelectedID)
				})
				modelpicker.ReasoningSlider(sel, func() []modelpicker.Level { return ctx.Get().Levels }, modelpicker.ReasoningSliderOptions{
					Label:    prop.Str("Effort"),
					Speed:    func() modelpicker.Speed { return ctx.Get().Speed },
					OnChange: func(id string) { ctx.Peek().OnSelect(id) },
				})
			},
		}
		ui.Column().Style(style.Width(style.Fill), style.Padding(12), style.Gap(12)).Children(func() {
			modelpicker.Picker(pickerState, opts)

			modelpicker.Panel(execState, opts, 520)
		})
	}, 620, 440, testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// Both Fast and Ultrafast render as lightweight mutually-exclusive header switches (no redundant Standard button).
	if _, ok := tt.AccessByRole(ui.RoleRadio, "Standard"); ok {
		t.Fatalf("did not expect bulky Standard radio button in lightweight header toggle layout")
	}
	fastSwitch, ok := tt.AccessByRole(ui.RoleSwitch, "Fast")
	if !ok {
		t.Fatalf("missing Fast header speed switch")
	}
	ultraSwitch, ok := tt.AccessByRole(ui.RoleSwitch, "Ultrafast")
	if !ok {
		t.Fatalf("missing Ultrafast header speed switch")
	}

	// Tab to Fast and activate it with the native switch keyboard action.
	for i := 0; i < 12 && !fastSwitch.Focused; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		fastSwitch, _ = tt.AccessByRole(ui.RoleSwitch, "Fast")
	}
	if !fastSwitch.Focused {
		t.Fatal("Fast switch is unreachable by Tab")
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	tt.Frame()
	if len(events) != 2 || events[0] != "speed=fast" || events[1] != "fast=true" {
		t.Fatalf("keyboard activation emitted %v", events)
	}
	fastSwitch, _ = tt.AccessByRole(ui.RoleSwitch, "Fast")
	if fastSwitch.Checked || speedID != "standard" || ctxSpeed != modelpicker.SpeedStandard {
		t.Fatalf("switch must keep the host selection when the host declines the change")
	}
	adopt = true
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if speedID != "fast" || !lastFast || ctxSpeed != modelpicker.SpeedFast {
		t.Fatalf("activating Fast: speedID=%q lastFast=%v ctxSpeed=%v", speedID, lastFast, ctxSpeed)
	}

	// 2. Clicking Ultrafast while Fast is active mutually excludes Fast and activates Ultrafast without altering effort.
	ultraSwitch, _ = tt.AccessByRole(ui.RoleSwitch, "Ultrafast")
	tt.ClickAt(ui.Point{X: ultraSwitch.Bounds.X + ultraSwitch.Bounds.W/2, Y: ultraSwitch.Bounds.Y + ultraSwitch.Bounds.H/2})
	tt.Frame()
	if speedID != "ultrafast" {
		t.Fatalf("clicking Ultrafast: got speedID=%q want ultrafast", speedID)
	}
	if !lastFast {
		t.Fatalf("expected OnFastChange(true) when selecting Ultrafast")
	}
	if ctxSpeed != modelpicker.SpeedUltrafast {
		t.Fatalf("expected modelpicker.LevelContext.Speed == modelpicker.SpeedUltrafast, got %v", ctxSpeed)
	}
	if effort != "high" {
		t.Fatalf("changing speed tier must not alter reasoning effort, got %q", effort)
	}

	// Trigger capsule tooltip/accessible label should include Ultrafast.
	if _, ok := tt.AccessByRole(ui.RoleButton, "Row-6.2 Sol · High · Ultrafast"); !ok {
		t.Fatalf("expected trigger accessible label to reflect Ultrafast speed tier")
	}

	// 3. Clicking the active Ultrafast switch again toggles off cleanly back to Standard.
	ultraSwitch, _ = tt.AccessByRole(ui.RoleSwitch, "Ultrafast")
	tt.ClickAt(ui.Point{X: ultraSwitch.Bounds.X + ultraSwitch.Bounds.W/2, Y: ultraSwitch.Bounds.Y + ultraSwitch.Bounds.H/2})
	tt.Frame()
	if speedID != "standard" || lastFast || ctxSpeed != modelpicker.SpeedStandard {
		t.Fatalf("expected toggling active Ultrafast off to reset to Standard: speedID=%q lastFast=%v ctxSpeed=%v", speedID, lastFast, ctxSpeed)
	}
}

func TestExecutionModelSettingsShortcut(t *testing.T) {
	const label = "Open model settings"
	var state modelpicker.State
	disabled := ui.NewSignal(false)
	opens := 0
	tt := testkit.NewToolbar(t, 820, 560, false, func() {
		testkit.WithReducedMotion(func() {
			modelpicker.Picker(&state, modelpicker.Options{
				Models:        testkit.Fixed(sampleExecutionModels()),
				ModelID:       prop.Str("row-5.4"),
				OnModelChange: func(string) { t.Error("settings changed the selected model") },
				OnOpenModelSettings: func() {
					if state.Open {
						t.Error("settings opened before the picker closed")
					}
					opens++
				},
			}).Disabled(disabled)
		})
	})
	tt.MustClick("Row-5.4")
	settings, found := tt.AccessByRole(ui.RoleButton, label)
	search, ok := tt.AccessByRole(ui.RoleButton, "Search models…")
	if !found || !ok || settings.Bounds.X+settings.Bounds.W > search.Bounds.X || settings.Bounds.Y != search.Bounds.Y {
		t.Fatalf("expected adjacent settings and search buttons: %v, %v", settings.Bounds, search.Bounds)
	}
	tt.MustClick(label)
	if opens != 1 || state.Open {
		t.Fatalf("click: opens=%d, picker open=%t", opens, state.Open)
	}
	tt.MustClick("Row-5.4")
	tt.MustFocus(label)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if opens != 2 || state.Open {
		t.Fatalf("Enter: opens=%d, picker open=%t", opens, state.Open)
	}
	tt.MustClick("Row-5.4")
	pt := tt.MustFind(label).Center()
	tt.Press(pt, 0)
	disabled.Set(true)
	tt.Release(pt)
	tt.Frame()
	if opens != 2 || state.Open {
		t.Fatalf("disabled before release: opens=%d, picker open=%t", opens, state.Open)
	}
}

func TestModelPanelSettingsAndSearch(t *testing.T) {
	const label = "Open model settings"
	var state modelpicker.State
	opens := 0
	tt := testkit.NewToolbar(t, 400, 740, true, func() {
		modelpicker.Panel(&state, modelpicker.Options{
			Models:              testkit.Fixed(sampleExecutionModels()),
			ModelID:             prop.Str("row-5.4"),
			OnOpenModelSettings: func() { opens++ },
		}, 320)
	})
	tt.MustFocus(label)
	tt.Key(0, ui.KeySpace)
	if opens != 1 {
		t.Fatalf("inline settings opened %d times", opens)
	}
	tt.MustFocus("Search models…")
	tt.Key(0, ui.KeyEnter)
	tt.Type("sample")
	if _, ok := tt.AccessNamed(label); ok || state.Query != "sample" || opens != 1 {
		t.Fatalf("expected search to replace the header, query=%q opens=%d", state.Query, opens)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.MustFind(label)
}

func TestModelPickerTypeToSearchAndHeaderCollapse(t *testing.T) {
	execState := &modelpicker.State{}
	models := sampleExecutionModels()
	perms := sampleExecutionPermissions()
	modelID := "row-5.4"
	effort := "high"
	permID := "ask"

	tt := testkit.NewToolbar(t, 820, 560, true, func() {
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.End)).Children(func() {

			modelpicker.Picker(execState, modelpicker.Options{
				Models:             testkit.Fixed(models),
				ModelID:            func() string { return modelID },
				OnModelChange:      func(id string) { modelID = id },
				Effort:             func() string { return effort },
				OnEffortChange:     func(id string) { effort = id },
				Permissions:        testkit.Fixed(perms),
				PermissionID:       func() string { return permID },
				OnPermissionChange: func(id string) { permID = id },
			})
		})
	})

	// Open the popover; header starts collapsed with a compact search icon button.
	trigger, ok := tt.AccessByRole(ui.RoleButton, "Row-5.4 · High · Ask before edits")
	if !ok {
		t.Fatalf("missing execution picker trigger")
	}
	tt.ClickAt(ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Search models…"); !ok {
		t.Fatalf("expected collapsed header to expose compact search trigger button")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Open model settings"); ok {
		t.Fatal("unexpected settings shortcut without a host callback")
	}

	// Typing directly after opening the popover auto-expands inline search without clicking the icon.
	tt.Type("sample")
	tt.Frame()
	if execState.Query != "sample" {
		t.Fatalf("expected type-to-search query=sample, got %q", execState.Query)
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Sample 2.5 Flash"); !ok {
		t.Fatalf("expected Sample 2.5 Flash to match type-to-search")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Row-5.4"); ok {
		t.Fatalf("expected Row-5.4 to be filtered out")
	}

	// Escape clears the query and collapses the search header back to the icon trigger.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if execState.Query != "" {
		t.Fatalf("expected Escape to clear search query, got %q", execState.Query)
	}
	if !execState.Open {
		t.Fatalf("first Escape should collapse search while keeping popover open")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Search models…"); !ok {
		t.Fatalf("expected header to collapse back to search trigger button")
	}

	// Pressing '/' expands empty inline search; clicking clear collapses it again.
	tt.Type("/")
	tt.Frame()
	if execState.Query != "" {
		t.Fatalf("pressing '/' should expand empty search without inserting '/', got %q", execState.Query)
	}
	clearBtn, ok := tt.AccessByRole(ui.RoleButton, "Clear search")
	if !ok {
		t.Fatalf("expected Clear button while inline search is expanded")
	}
	tt.ClickAt(ui.Point{X: clearBtn.Bounds.X + clearBtn.Bounds.W/2, Y: clearBtn.Bounds.Y + clearBtn.Bounds.H/2})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Search models…"); !ok {
		t.Fatalf("expected Clear button to collapse search header back to icon button")
	}
}

func TestModelPanelCrossProviderDuplicateSourceDisambiguation(t *testing.T) {
	execState := &modelpicker.State{}
	providers := []modelpicker.Provider{
		{ID: "groupset", Label: "GroupSet"},
		{ID: "sample-pro", Label: "Sample Pro (Personal)", Badge: "GP"},
	}
	models := []modelpicker.Model{
		{ID: "groupset/sol", Label: "Row-6.2 Sol", ProviderID: "groupset", Provider: "GroupSet", Meta: "1M"},
		{ID: "groupset/sample-flash", Label: "Sample 3.8 Flash", ProviderID: "groupset", Provider: "GroupSet", Meta: "1M"},
		{ID: "gp/sample-flash", Label: "Sample 3.8 Flash", ProviderID: "sample-pro", Provider: "Sample Pro (Personal)", Meta: "1M"},
	}
	providerID := "groupset"
	modelID := "groupset/sol"

	tt := testkit.NewToolbar(t, 640, 420, true, func() {
		modelpicker.Panel(execState, modelpicker.Options{
			Providers:        testkit.Fixed(providers),
			ProviderID:       func() string { return providerID },
			Models:           testkit.Fixed(models),
			ModelID:          func() string { return modelID },
			OnModelChange:    func(id string) { modelID = id },
			OnProviderChange: func(id string) { providerID = id },
		}, 600)
	})

	// Single-provider GroupSet view stays compact without redundant provider prefix.
	if tt.HasText("GroupSet · 1M") {
		t.Fatalf("single-provider GroupSet list should not show provider prefix")
	}

	// Cross-provider search matching duplicate model names disambiguates the unbadged provider.
	execState.Query = "sample"
	execState.Refresh()
	tt.Frame()
	if !tt.HasText("GroupSet · 1M") {
		t.Fatalf("expected duplicate cross-provider result to show GroupSet · 1M")
	}
	if !tt.HasText("GP · 1M") {
		t.Fatalf("expected badged duplicate cross-provider result to show GP · 1M")
	}

	// Cross-provider search matching a unique model name keeps compact capacity only.
	execState.Query = "sol"
	execState.Refresh()
	tt.Frame()
	if tt.HasText("GroupSet · 1M") {
		t.Fatalf("unique cross-provider result without Badge should stay compact (1M)")
	}
	if !tt.HasText("1M") {
		t.Fatalf("expected unique cross-provider result to display 1M")
	}
}

func TestModelPanelStarRestoresMetaOnPointerLeave(t *testing.T) {
	execState := &modelpicker.State{}
	providers := []modelpicker.Provider{
		{ID: "group", Label: "Group"},
	}
	models := []modelpicker.Model{
		{ID: "row-extra", Label: "Row-6.2 Extra", ProviderID: "group", Meta: "400k", Favorite: true},
		{ID: "row-terra", Label: "Row-6.1 Terra", ProviderID: "group", Meta: "256k"},
	}
	providerID := "group"
	modelID := "row-extra"

	tt := testkit.NewToolbar(t, 640, 420, true, func() {
		modelpicker.Panel(execState, modelpicker.Options{
			Providers:     testkit.Fixed(providers),
			ProviderID:    func() string { return providerID },
			Models:        testkit.Fixed(models),
			ModelID:       func() string { return modelID },
			OnModelChange: func(id string) { modelID = id },
			OnToggleFavorite: func(id string) {
				for i := range models {
					if models[i].ID == id {
						models[i].Favorite = !models[i].Favorite
					}
				}
			},
		}, 600)
	})

	extra, ok := tt.AccessByRole(ui.RoleListItem, "Row-6.2 Extra")
	if !ok {
		t.Fatal("missing Row-6.2 Extra option")
	}
	terra, ok := tt.AccessByRole(ui.RoleListItem, "Row-6.1 Terra")
	if !ok {
		t.Fatal("missing Row-6.1 Terra option")
	}

	// Click Extra (pointer focus) then move pointer to Terra: Extra must immediately restore 400k.
	tt.ClickAt(ui.Point{X: extra.Bounds.X + extra.Bounds.W/2, Y: extra.Bounds.Y + extra.Bounds.H/2})
	tt.Frame()
	tt.MoveTo(ui.Point{X: terra.Bounds.X + terra.Bounds.W/2, Y: terra.Bounds.Y + terra.Bounds.H/2})
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleButton, "Unfavorite Row-6.2 Extra"); ok {
		t.Fatalf("clicked row should not keep favorite star visible after pointer moves away")
	}
	if !tt.HasText("400k") {
		t.Fatalf("expected 400k capacity spec to restore on Row-6.2 Extra after pointer leave")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Favorite Row-6.1 Terra"); !ok {
		t.Fatalf("expected hovered Row-6.1 Terra row to show favorite star button")
	}
	if !tt.HasText("256k") {
		t.Fatalf("expected hovered Row-6.1 Terra row to keep 256k capacity visible alongside favorite star")
	}

	// Move pointer away and navigate via keyboard Tab: FocusVisible should expose the star
	// while keeping 400k capacity visible.
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	tt.Frame()
	foundKeyboardStar := false
	for i := 0; i < 12; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "Unfavorite Row-6.2 Extra"); ok {
			if !tt.HasText("400k") {
				t.Fatalf("expected focused Row-6.2 Extra row to keep 400k capacity visible alongside star")
			}
			foundKeyboardStar = true
			break
		}
	}
	if !foundKeyboardStar {
		t.Fatalf("expected keyboard Tab focus on Row-6.2 Extra to expose favorite star button")
	}
}

type modelRowFixture struct {
	models   []modelpicker.Model
	modelID  string
	rev      *ui.Signal[int]
	reorder  bool
	toggled  string
	afterFav func()
}

func (f *modelRowFixture) opts(withFav bool, providers ...modelpicker.Provider) modelpicker.Options {
	o := modelpicker.Options{
		Models:        func() []modelpicker.Model { f.rev.Get(); return slices.Clone(f.models) },
		ModelID:       func() string { f.rev.Get(); return f.modelID },
		OnModelChange: func(id string) { f.modelID = id; f.rev.Set(f.rev.Peek() + 1) },
	}
	if len(providers) > 0 {
		o.Providers = testkit.Fixed(providers)
		if len(providers) == 1 {
			o.ProviderID = prop.Str(providers[0].ID)
		}
	}
	if withFav {
		o.OnToggleFavorite = func(id string) {
			f.toggled = id
			if i := slices.IndexFunc(f.models, func(m modelpicker.Model) bool { return m.ID == id }); i >= 0 {
				f.models[i].Favorite = !f.models[i].Favorite
				if f.reorder && i > 0 {
					moved := f.models[i]
					copy(f.models[1:i+1], f.models[:i])
					f.models[0] = moved
				}
			}
			f.rev.Set(f.rev.Peek() + 1)
			if f.afterFav != nil {
				f.afterFav()
			}
		}
	}
	return o
}

func rowGapPixel(tt *testkit.Harness, row, meta ui.Rect) color.RGBA {
	return tt.Image().RGBAAt(max(int(row.X+4), int(meta.X-6)), int(row.Y+row.H/2))
}

func hasRectColor(tt *testkit.Harness, r ui.Rect, want style.Color) bool {
	img, b := tt.Image(), tt.Image().Bounds()
	for y := max(0, int(math.Floor(float64(r.Y)))); y < min(b.Max.Y, int(math.Ceil(float64(r.Y+r.H)))); y++ {
		for x := max(0, int(math.Floor(float64(r.X)))); x < min(b.Max.X, int(math.Ceil(float64(r.X+r.W)))); x++ {
			if testkit.ColorNear(img.RGBAAt(x, y), want) {
				return true
			}
		}
	}
	return false
}

func assertMetaX(t *testing.T, tt *testkit.Harness, text string, wantX float32, step string) ui.Rect {
	t.Helper()
	r := tt.MustFind(text)
	if math.Abs(float64(r.X-wantX)) > 0.5 {
		t.Fatalf("%s: %q shifted to %+v, want X=%.1f", step, text, r, wantX)
	}
	return r
}

func TestExecutionModelRowHoverClickAndStarStability(t *testing.T) {
	modes := []struct {
		name    string
		mode    theme.AppearanceMode
		withFav bool
	}{
		{"Light", theme.AppearanceLight, true},
		{"Dark", theme.AppearanceDark, true},
		{"OLED", theme.AppearanceBlack, true},
		{"NoFavorite", theme.AppearanceDark, false},
	}
	backdrop := func(tok theme.Tokens, fill style.Color) style.Color {
		return tok.RestingSurface(theme.Composite(fill, theme.Composite(tok.Surface.Subtle, tok.Surface.Canvas)))
	}
	for _, entry := range []string{"panel", "picker"} {
		for _, tc := range modes {
			t.Run(entry+"/"+tc.name, func(t *testing.T) {
				var state modelpicker.State
				t.Cleanup(state.Dismiss)
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode, ReduceMotion: true})
				tok := app.Tokens()
				fx := &modelRowFixture{modelID: "m1", rev: ui.NewSignal(0), models: []modelpicker.Model{
					{ID: "m1", Label: "Model One", ProviderID: "p1", Meta: "1M", Icon: icons.Layers(), Favorite: tc.withFav},
					{ID: "m2", Label: "Model Two", ProviderID: "p1", Meta: "400k", Icon: icons.Layers()},
					{ID: "m3", Label: "Model Three", ProviderID: "p1", Meta: "256k", Icon: icons.Layers()},
					{ID: "m4", Label: "Model Locked", ProviderID: "p1", Meta: "128k", Icon: icons.Layers(), Disabled: true},
				}}
				opts := fx.opts(tc.withFav, modelpicker.Provider{ID: "p1", Label: "Primary", Icon: icons.Layers()})
				tt := testkit.NewDeferred(t, func() {
					theme.AdoptAppearance(app)
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16), style.Justify(style.End)).Children(func() {
						if entry == "panel" {
							modelpicker.Panel(&state, opts, 600)
						} else {
							modelpicker.Picker(&state, opts)
						}
					})
				}, 680, 560, testkit.WithReduceMotion(true))
				if entry == "picker" {
					tt.MustClick("Model One")
					tt.MoveTo(ui.Point{X: 1, Y: 1})
				}

				m1, m2Rest, m3Rest, m4Rest := tt.MustFind("1M"), tt.MustFind("400k"), tt.MustFind("256k"), tt.MustFind("128k")
				if math.Abs(float64((m1.X+m1.W)-(m2Rest.X+m2Rest.W))) > 1 || math.Abs(float64((m2Rest.X+m2Rest.W)-(m3Rest.X+m3Rest.W))) > 1 {
					t.Fatalf("resting capacities misaligned: 1M=%+v 400k=%+v 256k=%+v", m1, m2Rest, m3Rest)
				}
				row4 := testkit.Bounds(t, tt, ui.RoleListItem, "Model Locked")
				rest4Bg := rowGapPixel(tt, row4, m4Rest)
				tt.MoveTo(testkit.RectCenter(row4))
				if _, ok := tt.AccessByRole(ui.RoleButton, "Favorite Model Locked"); ok || rowGapPixel(tt, row4, m4Rest) != rest4Bg {
					t.Fatal("disabled row reacted on hover")
				}

				row2 := testkit.Bounds(t, tt, ui.RoleListItem, "Model Two")
				clickPt := ui.Point{X: row2.X + 40, Y: row2.Y + row2.H/2}
				tt.MoveTo(clickPt)
				m2Hover := assertMetaX(t, tt, "400k", m2Rest.X, "hover")
				assertMetaX(t, tt, "256k", m3Rest.X, "hover sibling")
				endSlot := ui.Rect{X: row2.X + row2.W - 23, Y: row2.Y, W: 20, H: row2.H}
				if tc.withFav {
					endSlot = testkit.Bounds(t, tt, ui.RoleButton, "Favorite Model Two")
				} else if _, ok := tt.AccessByRole(ui.RoleButton, "Favorite Model Two"); ok {
					t.Fatal("row exposed star when OnToggleFavorite is nil")
				}
				unselectedHoverBg := rowGapPixel(tt, row2, m2Hover)

				tt.ClickAt(clickPt)
				assertMetaX(t, tt, "400k", m2Rest.X, "stationary click")
				if _, ok := tt.AccessByRole(ui.RoleButton, "Favorite Model Two"); fx.modelID != "m2" || ok != tc.withFav {
					t.Fatalf("stationary click: id=%q star=%v want=%v", fx.modelID, ok, tc.withFav)
				}
				selHoverBg := rowGapPixel(tt, row2, m2Rest)
				if tc.mode == theme.AppearanceBlack {
					if edge := tt.Image().RGBAAt(int(row2.X+row2.W/2), int(row2.Y)); selHoverBg.R|selHoverBg.G|selHoverBg.B != 0 || !testkit.ColorNear(edge, tok.Selection.Border) {
						t.Fatalf("OLED stationary-clicked face=%v border=%v", selHoverBg, edge)
					}
				} else if want := backdrop(tok, tok.Selection.SurfaceHover); !testkit.ColorNear(selHoverBg, want) || selHoverBg == unselectedHoverBg {
					t.Fatalf("stationary-clicked fill=%v want=%v (unselected=%v)", selHoverBg, want, unselectedHoverBg)
				}
				if !tc.withFav {
					if !hasRectColor(tt, endSlot, tok.Selection.Mark) {
						t.Fatal("missing immediate check mark when OnToggleFavorite is nil")
					}
					return
				}

				tt.MoveTo(ui.Point{X: 1, Y: 1})
				assertMetaX(t, tt, "400k", m2Rest.X, "pointer leave")
				if _, ok := tt.AccessByRole(ui.RoleButton, "Favorite Model Two"); ok || !hasRectColor(tt, endSlot, tok.Selection.Mark) {
					t.Fatalf("after leave: star=%v check=%v", ok, hasRectColor(tt, endSlot, tok.Selection.Mark))
				}
				if restBg, want := rowGapPixel(tt, row2, m2Rest), backdrop(tok, tok.Selection.Surface); tc.mode != theme.AppearanceBlack && !testkit.ColorNear(restBg, want) {
					t.Fatalf("selected resting fill=%v want=%v", restBg, want)
				}

				row3 := testkit.Bounds(t, tt, ui.RoleListItem, "Model Three")
				tt.MoveTo(testkit.RectCenter(row3))
				star3 := testkit.Bounds(t, tt, ui.RoleButton, "Favorite Model Three")
				tt.ClickAt(testkit.RectCenter(star3))
				assertMetaX(t, tt, "256k", m3Rest.X, "star toggle")
				if fx.modelID != "m2" || !fx.models[2].Favorite {
					t.Fatalf("star click: id=%q fav=%v", fx.modelID, fx.models[2].Favorite)
				}
				fx.reorder = true
				tt.ClickAt(testkit.RectCenter(star3))
				_, staleStar := tt.AccessByRole(ui.RoleButton, "Favorite Model Three")
				_, movedStar := tt.AccessByRole(ui.RoleButton, "Favorite Model Two")
				if fx.modelID != "m2" || staleStar || !movedStar || !tt.HasText("1M") || !tt.HasText("400k") || !tt.HasText("256k") {
					t.Fatalf("reorder star click: id=%q stale=%v moved=%v", fx.modelID, staleStar, movedStar)
				}
			})
		}
	}
}

func TestExecutionModelRowNarrowStyleKeyboardAndPerf(t *testing.T) {
	t.Run("FirstFrameNarrowAndInheritedStyle", func(t *testing.T) {
		provs := []modelpicker.Provider{
			{ID: "groupset", Label: "GroupSet", Icon: icons.Code()},
			{ID: "sample-pro", Label: "Sample Pro", Badge: "GP", Icon: icons.Cloud()},
		}
		for _, tc := range []struct {
			name            string
			width, minMetaW float32
			provs           []modelpicker.Provider
			inherited       bool
		}{
			{"desktop-rail", 600, 70, provs, false},
			{"tight-180", 180, 40, nil, false},
			{"extreme-148", 148, 30, nil, false},
			{"inherited-style-148", 148, 30, nil, true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				state := modelpicker.State{Query: "same"}
				fx := &modelRowFixture{modelID: "g1", rev: ui.NewSignal(0), models: []modelpicker.Model{
					{ID: "g1", Label: "Same Name Model", ProviderID: "groupset", Provider: "GroupSet", Meta: "1M", Icon: icons.Code()},
					{ID: "g2", Label: "Same Name Model", ProviderID: "sample-pro", Provider: "GP", Meta: "400k", Icon: icons.Cloud()},
				}}
				tt := testkit.NewDeferred(t, func() {
					ui.Current().SetTheme(theme.Theme(true))
					col := ui.Column().Style(style.Width(tc.width))
					if tc.inherited {
						col.Style(style.LetterSpacing(3), style.Italic(true))
					}
					col.Children(func() { modelpicker.Panel(&state, fx.opts(true, tc.provs...), tc.width) })
				}, max(float32(220), tc.width+40), 440, testkit.WithReduceMotion(true))

				checkFrame := func(stage string) (ui.Rect, ui.Rect) {
					t.Helper()
					listBox, row := testkit.Bounds(t, tt, ui.RoleList, "Model"), testkit.Bounds(t, tt, ui.RoleListItem, "Same Name Model")
					m1, m2 := tt.MustFind("GroupSet · 1M"), tt.MustFind("GP · 400k")
					// Check actual name ink above the metadata. The option has the
					// same accessible label as its hidden text node.
					firstLine := ui.Rect{X: m1.X, Y: row.Y + 2, W: row.X + row.W - 26 - m1.X, H: m1.Y - row.Y - 2}
					bg := tt.Image().RGBAAt(int(m1.X), int(row.Y+2))
					name, ok := testkit.PaintedBoundsIn(tt.Image(), firstLine, style.RGB(bg.R, bg.G, bg.B), 12)
					if m1.W < tc.minMetaW || m2.W < 24 || m1.X+m1.W > listBox.X+listBox.W+1 || m2.X+m2.W > listBox.X+listBox.W+1 ||
						!ok || name.Dx() < 24 || m1.X != row.X+29 || m1.Y+m1.H > row.Y+row.H {
						t.Fatalf("%s (%s): name=%+v m1=%+v m2=%+v list=%+v", tc.name, stage, name, m1, m2, listBox)
					}
					return listBox, row
				}
				listBox, opt := checkFrame("initial")
				if tc.name == "extreme-148" {
					fx.modelID = "g2"
					fx.rev.Set(fx.rev.Peek() + 1)
					tt.Frame()
					checkFrame("after-select")
					state.Query = "model"
					state.Refresh()
					tt.Frame()
					checkFrame("after-filter")
					fx.modelID = "g1"
					fx.rev.Set(fx.rev.Peek() + 1)
					tt.Frame()
					listBox, opt = checkFrame("restored")
				}
				tt.MoveTo(ui.Point{X: opt.X + 20, Y: opt.Y + opt.H/2})
				star := testkit.Bounds(t, tt, ui.RoleButton, "Favorite Same Name Model")
				if m := tt.MustFind("GroupSet · 1M"); m.W < tc.minMetaW || star.W < 19 || star.X+star.W > listBox.X+listBox.W+1 {
					t.Fatalf("%s hover: meta=%+v star=%+v list=%+v", tc.name, m, star, listBox)
				}
				tt.ClickAt(testkit.RectCenter(star))
				if fx.toggled != "g1" || fx.modelID != "g1" {
					t.Fatalf("%s: star click toggled=%q modelID=%q", tc.name, fx.toggled, fx.modelID)
				}
			})
		}
	})

	t.Run("KeyboardStarFocusAndGuards", func(t *testing.T) {
		var state modelpicker.State
		fx := &modelRowFixture{modelID: "m1", rev: ui.NewSignal(0), models: []modelpicker.Model{
			{ID: "", Label: "Blank ID", Meta: "64k"},
			{ID: "m1", Label: "Model One", Meta: "1M", Icon: icons.Layers(), Favorite: true},
			{ID: "m2", Label: "Model Two", Meta: "400k", Icon: icons.Layers()},
		}}
		outsideVal := ui.NewSignal("")
		var outsideEl ui.Element
		var ctx *ui.Context
		tt := testkit.NewToolbar(t, 640, 460, true, func() {
			ctx = ui.Current()
			ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
				outsideEl = ui.TextInputBase(outsideVal).Label("Host Input")
				modelpicker.Panel(&state, fx.opts(true), 560)
			})
		})
		focusStar := func(label string) {
			t.Helper()
			for range 12 {
				tt.Key(0, ui.KeyTab)
				if _, ok := tt.AccessByRole(ui.RoleButton, label); ok {
					tt.Key(0, ui.KeyTab)
					return
				}
			}
			t.Fatalf("Tab never exposed %q", label)
		}
		tt.MoveTo(ui.Point{X: 1, Y: 1})
		if _, ok := tt.AccessByRole(ui.RoleButton, "Favorite Blank ID"); ok {
			t.Fatal("empty-ID model triggered star restore at rest")
		}
		metaRest := tt.MustFind("1M")
		focusStar("Unfavorite Model One")
		assertMetaX(t, tt, "1M", metaRest.X, "keyboard focus")

		tt.Key(0, ui.KeyEnter)
		if star, ok := tt.AccessByRole(ui.RoleButton, "Favorite Model One"); fx.models[1].Favorite || fx.modelID != "m1" || !ok || !star.Focused {
			t.Fatalf("first Enter on star: fav=%v id=%q ok=%v focused=%v", fx.models[1].Favorite, fx.modelID, ok, star.Focused)
		}
		tt.Key(0, ui.KeyEnter)
		if !fx.models[1].Favorite || fx.modelID != "m1" {
			t.Fatalf("second Enter on star: fav=%v id=%q", fx.models[1].Favorite, fx.modelID)
		}

		// Sync or posted host focus handoff prevents deferred star restore from stealing focus.
		for i, handoff := range []func(){func() { outsideEl.Focus() }, func() { ctx.Post(func() { outsideEl.Focus() }) }} {
			fx.afterFav = handoff
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			inp, ok := tt.AccessByRole(ui.RoleTextField, "Host Input")
			_, favShown := tt.AccessByRole(ui.RoleButton, "Favorite Model One")
			_, unfavShown := tt.AccessByRole(ui.RoleButton, "Unfavorite Model One")
			if !ok || !inp.Focused || favShown || unfavShown {
				t.Fatalf("handoff %d: inputOk=%v focused=%v star=%v/%v", i, ok, inp.Focused, favShown, unfavShown)
			}
			tt.Type("a")
			if i == 0 {
				focusStar("Favorite Model One")
			}
		}
		if outsideVal.Peek() != "aa" {
			t.Fatalf("host input received %q, want aa", outsideVal.Peek())
		}
		fx.afterFav, fx.toggled = nil, ""

		// Enter checks live disabled state; ArrowDown+Enter selects Model Two.
		focusStar("Unfavorite Model One")
		fx.models[1].Disabled = true
		tt.Key(0, ui.KeyEnter)
		if fx.toggled != "" {
			t.Fatalf("Enter on star fired %q for live-disabled model", fx.toggled)
		}
		fx.models[1].Disabled = false
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyEnter)
		if fx.modelID != "m2" || !tt.HasText("400k") || !tt.HasText("1M") {
			t.Fatalf("ArrowDown+Enter: id=%q has400k=%v has1M=%v", fx.modelID, tt.HasText("400k"), tt.HasText("1M"))
		}
		// A favorite change that filters out every row consumes the focus request.
		focusStar("Unfavorite Model One")
		fx.afterFav = func() { state.Query = "no such model" }
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if tt.HasText("1M") || fx.toggled != "m1" {
			t.Fatal("favorite action did not produce the empty search result")
		}
		state.Query = ""
		state.Refresh()
		tt.Frame()
		if star, ok := tt.AccessByRole(ui.RoleButton, "Favorite Model One"); !tt.HasText("1M") || ok && star.Focused {
			t.Fatal("a later filter change restored stale favorite focus")
		}
	})

	t.Run("HoverAvoidsTextReshaping", func(t *testing.T) {
		var state modelpicker.State
		models := make([]modelpicker.Model, 18)
		for i := range models {
			models[i] = modelpicker.Model{ID: fmt.Sprintf("m-%02d", i), Label: fmt.Sprintf("Model Candidate %02d", i), Meta: fmt.Sprintf("%dk", 128+i*64), Icon: icons.Layers()}
		}
		tt := testkit.NewToolbar(t, 640, 440, true, func() {
			modelpicker.Panel(&state, modelpicker.Options{
				Models: testkit.Fixed(models), ModelID: prop.Str("m-00"),
				OnModelChange: func(string) {}, OnToggleFavorite: func(string) {},
			}, 600)
		})
		tt.SettleFrames(2)
		rects := [3]ui.Rect{
			testkit.Bounds(t, tt, ui.RoleListItem, "Model Candidate 00"),
			testkit.Bounds(t, tt, ui.RoleListItem, "Model Candidate 01"),
			testkit.Bounds(t, tt, ui.RoleListItem, "Model Candidate 02"),
		}
		tt.MoveTo(testkit.RectCenter(rects[0]))
		before := tt.Stats().Shaped
		for _, i := range []int{1, 2, 0, 1} {
			tt.MoveTo(testkit.RectCenter(rects[i]))
		}
		if delta := tt.Stats().Shaped - before; delta != 0 || tt.FrameRequested() || tt.Animating() {
			t.Fatalf("hover sweep shaped=%d frameReq=%v anim=%v", delta, tt.FrameRequested(), tt.Animating())
		}
	})
}

func TestModelPickerAndPanelSiblingKeysIsolated(t *testing.T) {
	stateA := &modelpicker.State{}
	stateB := &modelpicker.State{}
	panelA := &modelpicker.State{}
	panelB := &modelpicker.State{}
	models := sampleExecutionModels()
	perms := sampleExecutionPermissions()
	modelA, modelB := "row-5.4", "second-full-4-6"

	tt := testkit.NewToolbar(t, 920, 760, true, func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
			ui.Row().Style(style.Gap(12)).Children(func() {
				modelpicker.Picker(stateA, modelpicker.Options{
					Models:        testkit.Fixed(models),
					ModelID:       func() string { return modelA },
					Effort:        prop.Str("high"),
					OnModelChange: func(id string) { modelA = id },
					Permissions:   testkit.Fixed(perms),
					PermissionID:  prop.Str("ask"),
				})

				modelpicker.Picker(stateB, modelpicker.Options{
					Models:        testkit.Fixed(models),
					ModelID:       func() string { return modelB },
					Effort:        prop.Str("medium"),
					OnModelChange: func(id string) { modelB = id },
					Permissions:   testkit.Fixed(perms),
					PermissionID:  prop.Str("readonly"),
				})
			})
			ui.Row().Style(style.Gap(12)).Children(func() {
				modelpicker.Panel(panelA, modelpicker.Options{
					Models:  testkit.Fixed(models),
					ModelID: func() string { return modelA },
				}, 320)

				modelpicker.Panel(panelB, modelpicker.Options{
					Models:  testkit.Fixed(models),
					ModelID: func() string { return modelB },
				}, 320)
			})
		})
	})

	// Opening picker-a must not open or collide with picker-b.
	trigA, ok := tt.AccessByRole(ui.RoleButton, "Row-5.4 · High · Ask before edits")
	if !ok {
		t.Fatal("missing picker-a trigger")
	}
	tt.ClickAt(ui.Point{X: trigA.Bounds.X + trigA.Bounds.W/2, Y: trigA.Bounds.Y + trigA.Bounds.H/2})
	tt.Frame()
	if !stateA.Open || stateB.Open {
		t.Fatalf("expected stateA.Open=true stateB.Open=false, got %v/%v", stateA.Open, stateB.Open)
	}
	stateA.Dismiss()
	tt.Frame()

	trigB, ok := tt.AccessByRole(ui.RoleButton, "Second Full 4.6 · Medium · Read-only")
	if !ok {
		t.Fatal("missing picker-b trigger")
	}
	tt.ClickAt(ui.Point{X: trigB.Bounds.X + trigB.Bounds.W/2, Y: trigB.Bounds.Y + trigB.Bounds.H/2})
	tt.Frame()
	if stateA.Open || !stateB.Open {
		t.Fatalf("expected stateA.Open=false stateB.Open=true, got %v/%v", stateA.Open, stateB.Open)
	}
}

func TestClippedModelHintIdentifiesProvider(t *testing.T) {
	var state modelpicker.State
	const label = "A very long model name that cannot fit in the available space on this row"
	providers := ui.NewSignalFunc([]modelpicker.Provider{{ID: "a", Label: "Shared", Badge: "AA"}, {ID: "b", Label: "Shared", Badge: "BB"}}, nil)
	h := testkit.New(t, func() {
		modelpicker.Panel(&state, modelpicker.Options{Providers: providers.Get, Models: testkit.Fixed([]modelpicker.Model{{ID: "m", Label: label, ProviderID: "a"}}), ProviderID: prop.Str("a"), ModelID: prop.Str("m")}, 460)
	}, testkit.WithSize(780, 630), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	check := func(source string) {
		h.Frame()
		r := h.MustAccessByRole(ui.RoleListItem, label).Bounds
		h.MoveTo(ui.Point{X: r.X + 32, Y: r.Center().Y})
		h.Advance(time.Second)
		if tip := h.MustAccessByRole(ui.RoleTooltip, ""); tip.Name != label+" · "+source {
			t.Errorf("got %q, want source %q", tip.Name, source)
		}
		h.MoveTo(ui.Point{})
	}
	check("Shared · AA")
	h.MustClick("Search models…")
	h.Type("very")
	h.Frame()
	h.Key(0, ui.KeyEscape)
	h.Frame()
	providers.Set([]modelpicker.Provider{{ID: "b", Badge: "BB"}, {ID: "a", Badge: "AA"}})
	check("AA")
}

func TestModelKeyboardStepClearsStationaryNameTip(t *testing.T) {
	for _, target := range []string{"name", "star"} {
		t.Run(target, func(t *testing.T) {
			var state modelpicker.State
			t.Cleanup(state.Dismiss)
			const long = "Third model with a name too long for the column"
			models := []modelpicker.Model{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}, {ID: "c", Label: long}}
			opts := modelpicker.Options{Models: testkit.Fixed(models), ModelID: prop.Str("a")}
			if target == "star" {
				opts.OnToggleFavorite = func(string) {}
			}
			h := testkit.NewToolbar(t, 700, 520, true, func() {
				modelpicker.Panel(&state, opts, 520)
			})
			h.MustClick("Search models…")
			row := h.MustAccessByRole(ui.RoleListItem, long).Bounds
			point := ui.Point{X: row.X + 24, Y: row.Center().Y}
			h.MoveTo(point)
			want := long
			if target == "star" {
				want = "Favorite " + long
				point = h.MustAccessByRole(ui.RoleButton, want).Bounds.Center()
				h.MoveTo(point)
			}
			h.Advance(time.Second)
			h.MustAccessByRole(ui.RoleTooltip, want)
			h.Key(0, ui.KeyDown)
			h.Advance(time.Second)
			if tip, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
				t.Errorf("stationary tooltip still covers keyboard results: %v", tip.Bounds)
			}
			if target == "star" {
				h.MoveTo(ui.Point{})
				for range 12 {
					h.Key(0, ui.KeyTab)
					if star, ok := h.AccessByRole(ui.RoleButton, want); ok && star.Focused {
						break
					}
				}
				if !h.MustAccessByRole(ui.RoleButton, want).Focused {
					t.Fatal("Tab did not focus the star")
				}
				h.MustAccessByRole(ui.RoleTooltip, want)
				return
			}
			point.X++
			h.MoveTo(point)
			h.Advance(time.Second)
			h.MustAccessByRole(ui.RoleTooltip, want)
		})
	}
}

func TestModelCandidateClearsWhenFocusLeaves(t *testing.T) {
	var state modelpicker.State
	t.Cleanup(state.Dismiss)
	models := []modelpicker.Model{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}}
	h := testkit.NewToolbar(t, 700, 520, true, func() {
		testkit.WithReducedMotion(func() {
			modelpicker.Panel(&state, modelpicker.Options{Models: testkit.Fixed(models), ModelID: prop.Str("a")}, 520)
			ui.Button("Next")
		})
	})
	h.MoveTo(ui.Point{})
	row := h.MustAccessByRole(ui.RoleListItem, "Second").Bounds
	fill := func() color.RGBA { return h.Image().RGBAAt(int(row.X+6), int(row.Center().Y)) }
	idle := fill()
	h.ClickAt(h.MustAccessByRole(ui.RoleListItem, "First").Bounds.Center())
	h.MoveTo(ui.Point{})
	h.Key(0, ui.KeyTab)
	if !h.MustAccessByRole(ui.RoleListItem, "Second").Focused || fill() == idle {
		t.Fatal("second row was not highlighted")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Next") || fill() != idle {
		t.Fatalf("focus outside=%t, row fill %v, want %v", h.Focused("Next"), fill(), idle)
	}
}
