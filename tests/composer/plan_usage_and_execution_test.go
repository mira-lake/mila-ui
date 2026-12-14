package composer_test

import (
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestComposerPlanTintDefaultOffAndOverridesUsageBorder(t *testing.T) {
	closeColor := func(got color.RGBA, want s.Color) bool {
		diff := func(a, b uint8) int {
			if a > b {
				return int(a - b)
			}
			return int(b - a)
		}
		return diff(got.R, want.R) <= 4 && diff(got.G, want.G) <= 4 && diff(got.B, want.B) <= 4 && got.A == want.A
	}

	// 1. Default PlanTint (zero value) leaves card face/border neutral while Plan pill stays active.
	t.Run("DefaultPlanTintNeutral", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		tok := app.Tokens()
		state := composer.NewState()
		state.PlanMode = true
		tt := newTester(t, func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
				composer.Composer(state, composer.Options{
					OnSubmit: func(composer.SubmitEvent) {},
				})
			})
		}, 640, 260, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		gotFace := tt.Image().RGBAAt(320, 20)
		if !closeColor(gotFace, tok.Surface.Raised) {
			t.Fatalf("default PlanMode card face = #%02x%02x%02x, want neutral #%02x%02x%02x",
				gotFace.R, gotFace.G, gotFace.B, tok.Surface.Raised.R, tok.Surface.Raised.G, tok.Surface.Raised.B)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Plan mode active"); !ok {
			t.Fatal("missing Plan mode active pill")
		}
	})

	// 2. Explicit PlanTint + UsageBorder overrides semantic danger/warning arc color with Plan green.
	for _, style := range []composer.UsageBorderStyle{composer.UsageBorderMonochrome, composer.UsageBorderSemantic} {
		t.Run(fmt.Sprintf("PlanTintOverridesUsageBorder_%d", style), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			tok := app.Tokens()
			state := composer.NewState()
			state.PlanMode = true
			tt := newTester(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
					composer.Composer(state, composer.Options{
						PlanTint: tintVal(theme.TintPercent(100)),
						UsageBorder: composer.UsageBorderOptions{
							Enabled:   true,
							Remaining: floatVal(80), // Top edge is inside the active arc.
							Style:     style,
						},
						OnSubmit: func(composer.SubmitEvent) {},
					})
				})
			}, 640, 260, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			// Sample along the top border band (y=15..18) at the horizontal midpoint.
			img := tt.Image()
			wantGreen := tok.Accent.Green.Border
			foundGreen := false
			for y := 15; y <= 18; y++ {
				p := img.RGBAAt(320, y)
				if int(p.G) > int(p.R)+10 && int(p.G) >= int(p.B) {
					foundGreen = true
					break
				}
			}
			if !foundGreen {
				p := img.RGBAAt(320, 16)
				t.Fatalf("PlanTint + UsageBorder (style=%d) top arc at (320,16) = #%02x%02x%02x, expected green Plan tint near #%02x%02x%02x",
					style, p.R, p.G, p.B, wantGreen.R, wantGreen.G, wantGreen.B)
			}
		})
	}
}

func TestComposerSingleButtonStopSendRule(t *testing.T) {
	state := composer.NewState()
	tt := newComposerTester(t, 680, 260, false, func() {
		withReducedMotion(func() {
			composer.Composer(state, composer.Options{
				Status:   statusVal(composer.StatusStreaming),
				OnSubmit: func(composer.SubmitEvent) {},
				OnStop:   func() {},
			})
		})
	})

	// Running + empty draft -> Stop button only (no separate Send button).
	if _, ok := tt.AccessByRole(ui.RoleButton, "Stop"); !ok {
		t.Fatal("expected Stop button when streaming with empty draft")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Send"); ok {
		t.Fatal("unexpected second Send button while streaming with empty draft")
	}

	// Running + non-empty draft -> single button switches to Send/Queue (no second Stop button).
	state.ReplaceDraft("follow-up task")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Stop"); ok {
		t.Fatal("must not keep a second Stop button when draft is non-empty")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Queue message"); !ok {
		t.Fatal("expected single button to switch to Queue message when streaming with non-empty draft")
	}
}

func TestExecutionPickerNudgeLaneAndSearchNameWidth(t *testing.T) {
	var providers []composer.ExecutionProvider
	for i := range 12 {
		id := fmt.Sprintf("p-%02d", i)
		providers = append(providers, composer.ExecutionProvider{ID: id, Label: fmt.Sprintf("Provider %d", i)})
	}
	models := []composer.ExecutionModel{
		{ID: "p-00/flash", Label: "Sample 3.8 Flash", ProviderID: "p-00", Provider: "Provider 0", Meta: "1M"},
		{ID: "p-01/flash", Label: "Sample 3.8 Flash", ProviderID: "p-01", Provider: "Provider 1", Meta: "1M"},
	}
	state := &composer.ExecutionState{}
	selectedProvider := ui.NewSignal("p-00")
	tt := newComposerTester(t, 720, 500, false, func() {
		withReducedMotion(func() {
			composer.ExecutionPanel(state, composer.ExecutionOptions{
				Providers:        providersVal(providers),
				ProviderID:       selectedProvider.Get,
				OnProviderChange: selectedProvider.Set,
				Models:           modelsVal(models),
				ModelID:          prop.Str("p-00/flash"),
			}, 608)
		})
	})

	// Hover the first provider so the bottom scroll nudge chevron renders.
	firstProv, ok := tt.AccessByRole(ui.RoleButton, "Provider 0")
	if !ok {
		t.Fatal("missing Provider 0 button")
	}
	tt.MoveTo(ui.Point{X: firstProv.Bounds.X + firstProv.Bounds.W/2, Y: firstProv.Bounds.Y + firstProv.Bounds.H/2})
	tt.Frame()

	downBtn, ok := tt.AccessByRole(ui.RoleButton, "Scroll providers down")
	if !ok {
		t.Fatal("expected scroll-down nudge button on overflowing provider rail")
	}
	// Clicking the scroll-down chevron must scroll the provider rail without
	// selecting any provider icon.
	prevY := firstProv.Bounds.Y
	tt.ClickAt(ui.Point{X: downBtn.Bounds.X + downBtn.Bounds.W/2, Y: downBtn.Bounds.Y + downBtn.Bounds.H/2})
	tt.Frame()
	if selectedProvider.Peek() != "p-00" {
		t.Fatalf("clicking scroll-down chevron accidentally changed provider to %q", selectedProvider.Peek())
	}
	afterProv, ok := tt.AccessByRole(ui.RoleButton, "Provider 0")
	if !ok {
		t.Fatal("missing Provider 0 after scroll nudge")
	}
	if afterProv.Bounds.Y >= prevY {
		t.Fatalf("clicking scroll-down chevron did not scroll provider rail: before=%v after=%v", prevY, afterProv.Bounds.Y)
	}

	// Cross-provider search keeps model rows wide enough without collapsing names.
	state.Query = "flash"
	state.Refresh()
	tt.Frame()
	if !tt.HasText("Sample 3.8 Flash") {
		t.Fatal("expected full model name in search results")
	}
	if !tt.HasText("Provider 0 · 1M") {
		t.Fatal("expected disambiguated provider meta in cross-provider search")
	}
}
