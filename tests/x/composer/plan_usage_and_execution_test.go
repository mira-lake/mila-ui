package composer_test

import (
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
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

func TestComposerPlanAndPauseTonedFillAndHoverInLightAndDark(t *testing.T) {
	closeRGBA := func(got color.RGBA, want s.Color) bool {
		diff := func(a, b uint8) int {
			if a > b {
				return int(a - b)
			}
			return int(b - a)
		}
		return diff(got.R, want.R) <= 5 && diff(got.G, want.G) <= 5 && diff(got.B, want.B) <= 5
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		t.Run(fmt.Sprintf("%v", mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			state := composer.NewState()
			t.Cleanup(state.Close)
			state.PlanMode = true
			paused := ui.NewSignal(true)

			tt := newTester(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
					composer.Composer(state, composer.Options{
						Label:  prop.Str("Prompt"),
						Status: statusVal(composer.StatusStreaming),
						Orchestration: composer.OrchestrationOptions{
							Enabled:        true,
							Paused:         paused.Get,
							OnPausedChange: paused.Set,
						},
						OnSubmit: func(composer.SubmitEvent) {},
						OnStop:   func() {},
					})
				})
			}, 720, 320, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			railBackdrop := theme.Composite(tok.Status.Warning.Surface, tok.Surface.Canvas)
			checks := []struct {
				label    string
				wantFill s.Color
				backdrop s.Color
			}{
				{
					label:    "Plan mode active",
					wantFill: theme.Composite(tok.Accent.Green.Surface, tok.Surface.Raised),
					backdrop: tok.Surface.Raised,
				},
				{
					label:    "Resume queue dispatch",
					wantFill: theme.Composite(tok.Status.Warning.Surface, railBackdrop),
					backdrop: railBackdrop,
				},
			}

			for _, tc := range checks {
				tt.MoveTo(ui.Point{})
				tt.Frame()
				btn, ok := tt.AccessByRole(ui.RoleButton, tc.label)
				if !ok {
					t.Fatalf("%v: missing button %q", mode, tc.label)
				}
				restImg := testkit.CropRGBA(tt.Image(), btn.Bounds)
				// Sample top-center interior below the 1px border and away from rounded pill endcaps or glyphs.
				sx := int(btn.Bounds.X + btn.Bounds.W/2)
				sy := int(btn.Bounds.Y + 3)
				gotRest := tt.Image().RGBAAt(sx, sy)
				if closeRGBA(gotRest, tc.backdrop) && !closeRGBA(testkit.ColorFromStyle(tc.wantFill), tc.backdrop) {
					t.Fatalf("%v %q interior fill #%02x%02x%02x collapsed to backdrop #%02x%02x%02x (want tinted #%02x%02x%02x)",
						mode, tc.label, gotRest.R, gotRest.G, gotRest.B, tc.backdrop.R, tc.backdrop.G, tc.backdrop.B,
						tc.wantFill.R, tc.wantFill.G, tc.wantFill.B)
				}
				if !closeRGBA(gotRest, tc.wantFill) {
					t.Fatalf("%v %q resting fill = #%02x%02x%02x, want #%02x%02x%02x",
						mode, tc.label, gotRest.R, gotRest.G, gotRest.B, tc.wantFill.R, tc.wantFill.G, tc.wantFill.B)
				}

				tt.MoveTo(btn.Bounds.Center())
				tt.Frame()
				hoverImg := testkit.CropRGBA(tt.Image(), btn.Bounds)
				if testkit.ImagesEqual(restImg, hoverImg) {
					t.Fatalf("%v %q showed no visual hover feedback", mode, tc.label)
				}
			}
		})
	}
}

func TestDraftBoxActiveBadgeHasNoTransparentBorderInLightAndDark(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(fmt.Sprintf("%v", mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			state := composer.NewState()
			t.Cleanup(state.Close)

			tt := newTester(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
					composer.Composer(state, composer.Options{
						Label:    prop.Str("Prompt"),
						DraftBox: composer.DraftBoxOptions{Slots: 2},
					})
				})
			}, 680, 360, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			click(t, tt, "Prompt")
			tt.Type("slot one")
			tt.Key(ui.Alt, ui.KeyDown)
			tt.Frame()

			numBox, ok := tt.Find("2")
			if !ok {
				t.Fatalf("%v: missing active draft slot number badge", mode)
			}
			// The 15x15 badge is centered around the "2" glyph. Check the top-center
			// perimeter pixel: Light/Dark has no SelectionOutline border (solid Selection.Mark),
			// whereas OLED Pure Black paints tok.Selection.Border.
			img := tt.Image()
			cx := int(numBox.X + numBox.W/2)
			topY := int(numBox.Y + numBox.H/2 - 7)
			got := img.RGBAAt(cx, topY)
			if tok.SelectionOutline().A == 0 {
				want := tok.Selection.Mark
				// Without a transparent layout border, the badge perimeter is painted with Selection.Mark.
				diff := func(a, b uint8) int {
					if a > b {
						return int(a - b)
					}
					return int(b - a)
				}
				if diff(got.R, want.R) > 12 || diff(got.G, want.G) > 12 || diff(got.B, want.B) > 12 {
					t.Fatalf("%v: active slot badge top edge = #%02x%02x%02x, want solid Selection.Mark #%02x%02x%02x (no transparent border)",
						mode, got.R, got.G, got.B, want.R, want.G, want.B)
				}
			} else {
				want := tok.Selection.Border
				diff := func(a, b uint8) int {
					if a > b {
						return int(a - b)
					}
					return int(b - a)
				}
				if diff(got.R, want.R) > 12 || diff(got.G, want.G) > 12 || diff(got.B, want.B) > 12 {
					t.Fatalf("%v: OLED active slot badge top edge = #%02x%02x%02x, want Selection.Border #%02x%02x%02x",
						mode, got.R, got.G, got.B, want.R, want.G, want.B)
				}
			}
		})
	}
}
