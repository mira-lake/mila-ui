package composer_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestExecutionPanelProviderRailOverflowScroll(t *testing.T) {
	providers := []composer.ExecutionProvider{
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
	models := []composer.ExecutionModel{
		{ID: "m1", Label: "Row-6.2 Sol", ProviderID: "p1", Icon: icons.Layers(), Favorite: true},
		{ID: "m2", Label: "Row-6.2 Extra", ProviderID: "p1", Icon: icons.Layers()},
		{ID: "m11", Label: "Sample 4 Bucket", ProviderID: "p11", Icon: icons.Cloud()},
	}

	execState := &composer.ExecutionState{}
	providerID := "p1"
	modelID := "m1"

	rev := ui.NewSignal(0)
	tt := newTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		ui.Column().Style(style.Width(style.Fill), style.Padding(16)).Children(func() {
			composer.ExecutionPanel(execState, composer.ExecutionOptions{
				Providers:        providersVal(providers),
				ProviderID:       func() string { rev.Get(); return providerID },
				OnProviderChange: func(id string) { providerID = id; rev.Set(rev.Peek() + 1) },
				Models:           modelsVal(models),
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

func TestExecutionPanelProviderRevealHonorsReducedMotion(t *testing.T) {
	providers := make([]composer.ExecutionProvider, 14)
	models := make([]composer.ExecutionModel, len(providers))
	for i := range providers {
		provider := fmt.Sprintf("Provider %02d", i+1)
		providers[i] = composer.ExecutionProvider{ID: provider, Label: provider}
		models[i] = composer.ExecutionModel{ID: provider, Label: "Model " + provider, ProviderID: provider}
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
			var state composer.ExecutionState
			active := providers[0].ID
			local := ui.NewSignal(mode.local && !mode.midway)
			var levelRendered, levelReduced bool
			rev := ui.NewSignal(0)
			tt := newTester(t, func() {
				theme.WithReducedMotion(local, func() {
					composer.ExecutionPanel(&state, composer.ExecutionOptions{
						Providers:  providersVal(providers),
						ProviderID: func() string { rev.Get(); return active },
						Models:     modelsVal(models),
						ModelID:    func() string { rev.Get(); return active },
						RenderLevel: func(ctx ui.Reader[*composer.ExecutionLevelContext]) {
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

func TestExecutionPickerSpeedResolution(t *testing.T) {
	standard := composer.ExecutionSpeedMode{ID: "standard", Label: "Standard"}
	fast := composer.ExecutionSpeedMode{ID: "fast", Label: "Rush", Speed: slider.ReasoningSpeedFast}
	ultra := composer.ExecutionSpeedMode{ID: "ultra", Label: "Ultra", Speed: slider.ReasoningSpeedUltrafast}
	disabledUltra := ultra
	disabledUltra.Disabled = true
	tests := []struct {
		name         string
		modes        []composer.ExecutionSpeedMode
		effort       string
		speed        string
		defaultSpeed string
		fast         bool
		supportsFast bool
		want         composer.ExecutionSpeedMode
		wantSupport  bool
	}{
		{name: "no tiers", effort: "obsolete", speed: "ultra", defaultSpeed: "ultra", fast: true},
		{name: "sole disabled tier", modes: []composer.ExecutionSpeedMode{disabledUltra}},
		{name: "all tiers disabled", modes: []composer.ExecutionSpeedMode{
			disabledUltra,
			{ID: "standard", Label: "Standard", Disabled: true},
		}, speed: "ultra", defaultSpeed: "standard", fast: true, supportsFast: true},
		{name: "sole enabled booster", modes: []composer.ExecutionSpeedMode{ultra}, want: ultra, wantSupport: true},
		{name: "explicit standard takes precedence", modes: []composer.ExecutionSpeedMode{fast, ultra, standard},
			speed: "standard", defaultSpeed: "ultra", fast: true, want: standard, wantSupport: true},
		{name: "explicit booster takes precedence", modes: []composer.ExecutionSpeedMode{standard, fast, ultra},
			speed: "ultra", defaultSpeed: "standard", fast: true, want: ultra, wantSupport: true},
		{name: "legacy Fast resolves an enabled tier before default", modes: []composer.ExecutionSpeedMode{ultra, fast, standard},
			speed: "stale", defaultSpeed: "ultra", fast: true, want: fast, wantSupport: true},
		{name: "enabled default beats catalog order", modes: []composer.ExecutionSpeedMode{fast, ultra, standard},
			defaultSpeed: "ultra", want: ultra, wantSupport: true},
		{name: "disabled default and selection skip to enabled tier", modes: []composer.ExecutionSpeedMode{disabledUltra, fast, standard},
			speed: "ultra", defaultSpeed: "ultra", want: fast, wantSupport: true},
		{name: "unknown default falls back in catalog order", modes: []composer.ExecutionSpeedMode{disabledUltra, standard, fast},
			defaultSpeed: "obsolete", want: standard, wantSupport: true},
		{name: "binary Fast off", supportsFast: true, wantSupport: true},
		{name: "binary Fast on", supportsFast: true, fast: true, wantSupport: true,
			want: composer.ExecutionSpeedMode{ID: "fast", Label: "Quick", Speed: slider.ReasoningSpeedFast}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			model := composer.ExecutionModel{
				ID: "atlas", Label: "Atlas", DefaultEffort: "high",
				SupportedEfforts: []slider.ReasoningLevel{{ID: "high", Label: "High"}},
			}
			var picker, panel composer.ExecutionState
			var level composer.ExecutionLevelContext
			var callbacks int
			rev := ui.NewSignal(0)
			tt := newComposerTester(t, 780, 590, false, func() {
				withReducedMotion(func() {
					opts := composer.ExecutionOptions{
						Models:         func() []composer.ExecutionModel { rev.Get(); return []composer.ExecutionModel{model} },
						ModelID:        prop.Str("atlas"),
						Effort:         prop.Str(tc.effort),
						Speed:          prop.Str(tc.speed),
						Fast:           prop.Flag(tc.fast),
						FastLabel:      prop.Str("Quick"),
						OnSpeedChange:  func(string) { callbacks++ },
						OnFastChange:   func(bool) { callbacks++ },
						OnEffortChange: func(string) { callbacks++ },
						RenderLevel: func(ctx ui.Reader[*composer.ExecutionLevelContext]) {
							ui.Effect(func() { level = *ctx.Get() })
						},
					}
					ui.Row().Children(func() {
						composer.ExecutionPicker(&picker, opts)
					})

					composer.ExecutionPanel(&panel, opts, 520)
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
			boosted := tc.want.Speed != slider.ReasoningSpeedStandard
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
				if mode.Speed == slider.ReasoningSpeedStandard {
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

func TestExecutionPanelThreeTierSpeedModes(t *testing.T) {
	if composer.UltrafastIcon() == nil {
		t.Fatalf("expected non-nil UltrafastIcon SVG")
	}
	execState := &composer.ExecutionState{}
	pickerState := &composer.ExecutionState{}
	rowSpeeds := []composer.ExecutionSpeedMode{
		{ID: "standard", Label: "Standard", Speed: slider.ReasoningSpeedStandard},
		{ID: "fast", Label: "Fast", Speed: slider.ReasoningSpeedFast},
		{ID: "ultrafast", Label: "Ultrafast", Speed: slider.ReasoningSpeedUltrafast},
	}
	models := []composer.ExecutionModel{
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
	var ctxSpeed slider.ReasoningSpeed
	var events []string
	adopt := false

	rev := ui.NewSignal(0)
	tt := newTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		opts := composer.ExecutionOptions{
			Models:         modelsVal(models),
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
			RenderLevel: func(ctx ui.Reader[*composer.ExecutionLevelContext]) {
				sel := ui.NewSignal(ctx.Peek().SelectedID).OwnedWrite()
				ui.Effect(func() {
					cur := ctx.Get()
					ctxSpeed = cur.Speed
					sel.Set(cur.SelectedID)
				})
				slider.ReasoningSlider(sel, func() []slider.ReasoningLevel { return ctx.Get().Levels }, slider.ReasoningSliderOptions{
					Label:    prop.Str("Effort"),
					Speed:    func() slider.ReasoningSpeed { return ctx.Get().Speed },
					OnChange: func(id string) { ctx.Peek().OnSelect(id) },
				})
			},
		}
		ui.Column().Style(style.Width(style.Fill), style.Padding(12), style.Gap(12)).Children(func() {
			composer.ExecutionPicker(pickerState, opts)

			composer.ExecutionPanel(execState, opts, 520)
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
	if fastSwitch.Checked || speedID != "standard" || ctxSpeed != slider.ReasoningSpeedStandard {
		t.Fatalf("switch must keep the host selection when the host declines the change")
	}
	adopt = true
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if speedID != "fast" || !lastFast || ctxSpeed != slider.ReasoningSpeedFast {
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
	if ctxSpeed != slider.ReasoningSpeedUltrafast {
		t.Fatalf("expected ExecutionLevelContext.Speed == ReasoningSpeedUltrafast, got %v", ctxSpeed)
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
	if speedID != "standard" || lastFast || ctxSpeed != slider.ReasoningSpeedStandard {
		t.Fatalf("expected toggling active Ultrafast off to reset to Standard: speedID=%q lastFast=%v ctxSpeed=%v", speedID, lastFast, ctxSpeed)
	}
}

func TestExecutionPickerTypeToSearchAndHeaderCollapse(t *testing.T) {
	execState := &composer.ExecutionState{}
	models := sampleExecutionModels()
	perms := sampleExecutionPermissions()
	modelID := "row-5.4"
	effort := "high"
	permID := "ask"

	tt := newComposerTester(t, 820, 560, true, func() {
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.End)).Children(func() {

			composer.ExecutionPicker(execState, composer.ExecutionOptions{
				Models:             modelsVal(models),
				ModelID:            func() string { return modelID },
				OnModelChange:      func(id string) { modelID = id },
				Effort:             func() string { return effort },
				OnEffortChange:     func(id string) { effort = id },
				Permissions:        permsVal(perms),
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
	clearBtn, ok := tt.AccessByRole(ui.RoleButton, "Clear selection")
	if !ok {
		t.Fatalf("expected Clear button while inline search is expanded")
	}
	tt.ClickAt(ui.Point{X: clearBtn.Bounds.X + clearBtn.Bounds.W/2, Y: clearBtn.Bounds.Y + clearBtn.Bounds.H/2})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Search models…"); !ok {
		t.Fatalf("expected Clear button to collapse search header back to icon button")
	}
}

func TestExecutionPanelCrossProviderDuplicateSourceDisambiguation(t *testing.T) {
	execState := &composer.ExecutionState{}
	providers := []composer.ExecutionProvider{
		{ID: "groupset", Label: "GroupSet"},
		{ID: "sample-pro", Label: "Sample Pro (Personal)", Badge: "GP"},
	}
	models := []composer.ExecutionModel{
		{ID: "groupset/sol", Label: "Row-6.2 Sol", ProviderID: "groupset", Provider: "GroupSet", Meta: "1M"},
		{ID: "groupset/sample-flash", Label: "Sample 3.8 Flash", ProviderID: "groupset", Provider: "GroupSet", Meta: "1M"},
		{ID: "gp/sample-flash", Label: "Sample 3.8 Flash", ProviderID: "sample-pro", Provider: "Sample Pro (Personal)", Meta: "1M"},
	}
	providerID := "groupset"
	modelID := "groupset/sol"

	tt := newComposerTester(t, 640, 420, true, func() {
		composer.ExecutionPanel(execState, composer.ExecutionOptions{
			Providers:        providersVal(providers),
			ProviderID:       func() string { return providerID },
			Models:           modelsVal(models),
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

func TestExecutionPanelStarRestoresMetaOnPointerLeave(t *testing.T) {
	execState := &composer.ExecutionState{}
	providers := []composer.ExecutionProvider{
		{ID: "group", Label: "Group"},
	}
	models := []composer.ExecutionModel{
		{ID: "row-extra", Label: "Row-6.2 Extra", ProviderID: "group", Meta: "400k", Favorite: true},
		{ID: "row-terra", Label: "Row-6.1 Terra", ProviderID: "group", Meta: "256k"},
	}
	providerID := "group"
	modelID := "row-extra"

	tt := newComposerTester(t, 640, 420, true, func() {
		composer.ExecutionPanel(execState, composer.ExecutionOptions{
			Providers:     providersVal(providers),
			ProviderID:    func() string { return providerID },
			Models:        modelsVal(models),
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
	if tt.HasText("256k") {
		t.Fatalf("expected hovered Row-6.1 Terra row to swap 256k spec for favorite star")
	}

	// Move pointer away and navigate via keyboard Tab: FocusVisible should still expose the star.
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	tt.Frame()
	foundKeyboardStar := false
	for i := 0; i < 12; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "Unfavorite Row-6.2 Extra"); ok {
			foundKeyboardStar = true
			break
		}
	}
	if !foundKeyboardStar {
		t.Fatalf("expected keyboard Tab focus on Row-6.2 Extra to expose favorite star button")
	}
}

func TestExecutionPickerAndPanelSiblingKeysIsolated(t *testing.T) {
	stateA := &composer.ExecutionState{}
	stateB := &composer.ExecutionState{}
	panelA := &composer.ExecutionState{}
	panelB := &composer.ExecutionState{}
	models := sampleExecutionModels()
	perms := sampleExecutionPermissions()
	modelA, modelB := "row-5.4", "second-full-4-6"

	tt := newComposerTester(t, 920, 760, true, func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
			ui.Row().Style(style.Gap(12)).Children(func() {
				composer.ExecutionPicker(stateA, composer.ExecutionOptions{
					Models:        modelsVal(models),
					ModelID:       func() string { return modelA },
					Effort:        prop.Str("high"),
					OnModelChange: func(id string) { modelA = id },
					Permissions:   permsVal(perms),
					PermissionID:  prop.Str("ask"),
				})

				composer.ExecutionPicker(stateB, composer.ExecutionOptions{
					Models:        modelsVal(models),
					ModelID:       func() string { return modelB },
					Effort:        prop.Str("medium"),
					OnModelChange: func(id string) { modelB = id },
					Permissions:   permsVal(perms),
					PermissionID:  prop.Str("readonly"),
				})
			})
			ui.Row().Style(style.Gap(12)).Children(func() {
				composer.ExecutionPanel(panelA, composer.ExecutionOptions{
					Models:  modelsVal(models),
					ModelID: func() string { return modelA },
				}, 320)

				composer.ExecutionPanel(panelB, composer.ExecutionOptions{
					Models:  modelsVal(models),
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
