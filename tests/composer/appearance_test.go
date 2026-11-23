package composer_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Count bright, neutral pixels across the top edge, away from text and corners.
func topEdgePixels(img *image.RGBA, bounds ui.Rect) int {
	x, y := int(bounds.X+bounds.W/2), int(bounds.Y)
	var count int
	for offset := -5; offset <= 3; offset++ {
		p := img.RGBAAt(x, y+offset)
		if p.R >= 96 && p.R == p.G && p.G == p.B {
			count++
		}
	}
	return count
}

func TestBlackAppearancePopupRows(t *testing.T) {
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	state := composer.NewState()
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(appearance.Theme)
		ui.Column(c).Fill().Justify(ui.End).Padding(16).Children(func() {
			composer.Composer(c, state, composer.Options{
				Appearance: appearance,
				Completion: composer.CompletionOptions{Items: []composer.CompletionItem{
					{ID: "first", Trigger: composer.TriggerMention, Label: "first.go", RecentRank: 2},
					{ID: "next", Trigger: composer.TriggerMention, Label: "next.go", RecentRank: 1},
				}},
				Toolbar: composer.ToolbarOptions{Actions: []composer.ToolbarAction{
					{ID: "attach", Label: "Attach file", Description: "Choose a file"},
					{ID: "folder", Label: "Attach folder", Description: "Choose a directory", Pinnable: true},
				}},
			})
		})
	}, 640, 560)
	tt.SetLocale("en")
	tt.Frame()
	assertFace := func(name string, want ui.Color) {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleButton, name)
		if !ok {
			t.Fatalf("missing button %q", name)
		}
		r := info.Bounds
		// The trailing part of these text-only buttons has no glyphs or icons.
		pixel := tt.Image().RGBAAt(int(r.X+r.W-12), int(r.Y+r.H/2))
		if pixel.R != want.R || pixel.G != want.G || pixel.B != want.B {
			t.Errorf("%q row face = #%02x%02x%02x, want #%02x%02x%02x", name, pixel.R, pixel.G, pixel.B, want.R, want.G, want.B)
		}
	}
	assertCompletionEdge := func(name string, active bool) {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleButton, name)
		if !ok {
			t.Fatalf("missing completion %q", name)
		}
		// Sample across the leading padding at mid-height, clear of glyphs.
		r := info.Bounds
		img := tt.Image()
		var brightest uint8
		for x := int(r.X) - 10; x < int(r.X); x++ {
			pixel := img.RGBAAt(x, int(r.Y+r.H/2))
			if pixel.R == pixel.G && pixel.G == pixel.B {
				brightest = max(brightest, pixel.R)
			}
		}
		if (brightest >= 80) != active {
			t.Errorf("%q edge brightness %d, active=%v", name, brightest, active)
		}
	}
	black := ui.RGB(0, 0, 0)

	click(t, tt, "Message composer")
	tt.Type("@")
	assertFace("first.go", black)
	assertCompletionEdge("first.go", true)
	assertCompletionEdge("next.go", false)
	tt.Key(0, ui.KeyDown)
	assertFace("first.go", black)
	assertFace("next.go", black)
	assertCompletionEdge("first.go", false)
	assertCompletionEdge("next.go", true)
	tt.Key(0, ui.KeyEscape)

	click(t, tt, "More actions")
	row, ok := tt.AccessByRole(ui.RoleButton, "Attach folder")
	if !ok {
		t.Fatal("attachment actions did not open")
	}
	tt.Move(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
	assertFace("Attach folder", black)
	description, ok := tt.Find("Choose a directory")
	if !ok {
		t.Fatal("missing description on the highlighted action")
	}
	// Native text is antialiased. Use the brightest ink in the label itself.
	img := tt.Image()
	var brightest float64
	for y := int(description.Y); y < int(description.Y+description.H); y++ {
		for x := int(description.X); x < int(description.X+description.W); x++ {
			pixel := img.RGBAAt(x, y)
			brightest = max(brightest, theme.RelativeLuminance(ui.RGB(pixel.R, pixel.G, pixel.B)))
		}
	}
	if contrast := (brightest + .05) / (theme.RelativeLuminance(black) + .05); contrast < 4.5 {
		t.Errorf("highlighted description contrast = %.2f, want at least 4.5", contrast)
	}

	tt.Move(1, 1)
	for i := 0; i < 12 && !tt.Focused("Attach folder"); i++ {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("Attach folder") {
		t.Fatal("Tab did not reach the folder action")
	}
	if n := topEdgePixels(tt.Image(), row.Bounds); n != 1 {
		t.Errorf("keyboard action has %d bright edge pixels, want one", n)
	}
	tt.Key(0, ui.KeyTab)
	pin, ok := tt.AccessByRole(ui.RoleButton, "Pin Attach folder to toolbar")
	if !ok || !pin.Focused {
		t.Fatal("Tab did not reach the separate pin")
	}
	img = tt.Image()
	if main, button := topEdgePixels(img, row.Bounds), topEdgePixels(img, pin.Bounds); main != 0 || button != 1 {
		t.Errorf("pin focus edges: main=%d pin=%d, want 0 and 1", main, button)
	}
	appearance = theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true})
	tt.Frame()
	if n := topEdgePixels(tt.Image(), pin.Bounds); n != 3 {
		t.Errorf("high-contrast focus edge has %d bright pixels, want three", n)
	}
	tt.Key(0, ui.KeySpace)
	if !state.IsActionPinned("folder") {
		t.Error("Space on the pin did not pin the action")
	}
}

func TestBlackExecutionChoices(t *testing.T) {
	a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	state := &composer.ExecutionState{}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(a.Theme)
		composer.ExecutionPanel(c, state, composer.ExecutionOptions{
			Appearance:   a,
			Providers:    []composer.ExecutionProvider{{ID: "local", Label: "Local"}},
			Models:       []composer.ExecutionModel{{ID: "model", Label: "Standard", ProviderID: "local"}},
			ProviderID:   "local",
			ModelID:      "model",
			Permissions:  append(sampleExecutionPermissions(), composer.ExecutionPermission{ID: "custom", Label: "Custom"}),
			PermissionID: "ask",
		}, 560)
	}, 640, 480)
	for _, item := range []struct {
		role  ui.Role
		label string
	}{
		{ui.RoleButton, "Local"}, {ui.RoleOption, "Standard"}, {ui.RoleRadio, "Ask before edits"},
	} {
		node, ok := tt.AccessByRole(item.role, item.label)
		if !ok {
			t.Fatalf("missing %q", item.label)
		}
		r := node.Bounds
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		p := tt.Image().RGBAAt(int(r.X+4), int(r.Y+r.H/2))
		if p.R != 0 || p.G != 0 || p.B != 0 || p.A != 255 {
			t.Errorf("%q hover face = %v", item.label, p)
		}
	}
}

func TestBlackAttachmentScope(t *testing.T) {
	a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	state := composer.NewState()
	state.AddDraftAttachment(composer.QueuedAttachment{ID: "doc", Kind: "file", Name: "draft.md"})
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(a.Theme)
		composer.Composer(c, state, composer.Options{Appearance: a})
	}, 760, 480)
	tt.SetLocale("en")
	chip, ok := tt.AccessByRole(ui.RoleButton, "draft.md")
	if !ok {
		t.Fatal("draft attachment chip is missing")
	}
	tt.Move(chip.Bounds.X+chip.Bounds.W/2, chip.Bounds.Y+chip.Bounds.H/2)
	if n := topEdgePixels(tt.Image(), chip.Bounds); n != 1 {
		t.Errorf("hovered attachment chip has %d bright edge pixels, want one", n)
	}
	click(t, tt, "Select attachments and references for next send")
	for _, included := range []bool{true, false} {
		item, ok := tt.AccessByRole(ui.RoleCheckBox, "draft.md")
		if !ok || item.Checked != included {
			t.Fatalf("draft inclusion = %v, found=%v", item.Checked, ok)
		}
		r := item.Bounds
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		p := tt.Image().RGBAAt(int(r.X+r.W-10), int(r.Y+r.H/2))
		if p.R != 0 || p.G != 0 || p.B != 0 {
			t.Errorf("scope hover face = %v", p)
		}
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	}
}

func TestComposerSemanticSurfaces(t *testing.T) {
	for _, tc := range []struct {
		name    string
		options theme.AppearanceOptions
	}{
		{"Light", theme.AppearanceOptions{Mode: theme.AppearanceLight}},
		{"Dark", theme.AppearanceOptions{Mode: theme.AppearanceDark}},
		{"OLED", theme.AppearanceOptions{Mode: theme.AppearanceBlack}},
		{"OLEDHighContrast", theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true}},
		{"HighContrast", theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			appearance := theme.NewAppearance(tc.options)
			tok := theme.TokensForAppearance(appearance)
			state := composer.NewState()
			var editorBounds ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(appearance.Theme)
				ui.Column(c).Fill().Padding(16).Children(func() {
					composer.Composer(c, state, composer.Options{
						Appearance:   appearance,
						ReduceMotion: true,
						OnEditor:     func(editor ui.Element) { editorBounds = editor.Bounds() },
						Voice: composer.VoiceOptions{
							Enabled: true, Phase: recorder.Recording, OnConfirm: func() {},
						},
					})
				})
			}, 640, 300)
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			assertPixel := func(label string, x, y int, want ui.Color) {
				t.Helper()
				got := tt.Image().RGBAAt(x, y)
				if expected := (color.RGBA{R: want.R, G: want.G, B: want.B, A: want.A}); got != expected {
					t.Errorf("%s at (%d, %d) = %v, want %v", label, x, y, got, expected)
				}
			}
			assertPixel("shell face", 320, 20, tok.Surface.Raised)
			wantRestEdge := tok.Border.Control
			if tc.options.Mode == theme.AppearanceBlack {
				restSpec := tok.OLEDCornerSpec(true, theme.CornerBracketRest)
				wantRestEdge = restSpec.MidBorder
				assertPixel("OLED rest corner bracket", 24, 16, restSpec.Bracket)
			}
			assertPixel("shell boundary", 320, 16, wantRestEdge)
			if editorBounds.W <= 0 {
				t.Fatal("missing editor bounds")
			}
			x, y := int(editorBounds.X+editorBounds.W-12), int(editorBounds.Y+editorBounds.H/2)
			assertPixel("editor unified surface", x, y, tok.Surface.Raised)

			click(t, tt, "Message composer")
			tt.Frame()
			wantFocusEdge := tok.Focus.Ring
			if tc.options.Mode == theme.AppearanceBlack {
				focusSpec := tok.OLEDCornerSpec(true, theme.CornerBracketFocus)
				wantFocusEdge = focusSpec.MidBorder
				assertPixel("OLED focused corner bracket", 24, 16, focusSpec.Bracket)
			}
			assertPixel("focused shell boundary", 320, 16, wantFocusEdge)
			if tc.options.HighContrast {
				assertPixel("high-contrast focus width", 320, 18, tok.Focus.Ring)
			}

			voice, ok := tt.AccessByRole(ui.RoleButton, "Finish recording")
			if !ok {
				t.Fatal("missing recording confirmation")
			}
			// In-place Recorder uses calm Accent.Blue.Surface over Surface.Raised across all themes
			// (pure black at rest on OLED); allow +-1 LSB for alpha-premultiplication rounding.
			face := theme.Composite(tok.Accent.Blue.Surface, tok.Surface.Raised)
			vx, vy := int(voice.Bounds.X+voice.Bounds.W/2), int(voice.Bounds.Y+5)
			gotFace := tt.Image().RGBAAt(vx, vy)
			diff := func(a, b uint8) int {
				if a > b {
					return int(a - b)
				}
				return int(b - a)
			}
			if diff(gotFace.R, face.R) > 1 || diff(gotFace.G, face.G) > 1 || diff(gotFace.B, face.B) > 1 || gotFace.A != 255 {
				t.Errorf("recording face at (%d, %d) = %v, want %v (+/-1)", vx, vy, gotFace, face)
			}
		})
	}
}

func TestComposerPlanModeDistinctFromUltraAcrossAppearances(t *testing.T) {
	for _, tc := range []struct {
		name    string
		options theme.AppearanceOptions
	}{
		{"Light", theme.AppearanceOptions{Mode: theme.AppearanceLight}},
		{"Dark", theme.AppearanceOptions{Mode: theme.AppearanceDark}},
		{"OLED", theme.AppearanceOptions{Mode: theme.AppearanceBlack}},
		{"LightHC", theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true}},
		{"DarkHC", theme.AppearanceOptions{Mode: theme.AppearanceDark, HighContrast: true}},
		{"OLEDHC", theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			appearance := theme.NewAppearance(tc.options)
			tok := theme.TokensForAppearance(appearance)
			state := composer.NewState()
			state.PlanMode = true
			state.Text = "Plan this change carefully"

			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(appearance.Theme)
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(16).Children(func() {
					composer.Composer(c, state, composer.Options{
						Appearance:   appearance,
						ReduceMotion: true,
						OnSubmit:     func(composer.SubmitEvent) {},
						Toolbar: composer.ToolbarOptions{
							Execution: composer.ExecutionOptions{
								Models: []composer.ExecutionModel{{
									ID: "gpt-6.2-sol", Label: "GPT-6.2 Sol", ShortLabel: "GPT-6.2 Sol",
									SupportedEfforts: []slider.ReasoningLevel{{ID: "ultra", Label: "ultra", ShortLabel: "ultra", Ultra: true}},
									DefaultEffort:    "ultra",
								}},
								ModelID: "gpt-6.2-sol",
								Effort:  "ultra",
							},
						},
					})
				})
			}, 720, 260)
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			wantFace := theme.Composite(tok.Accent.Green.Surface, tok.Surface.Canvas)
			wantBorder := theme.Composite(tok.Accent.Green.Border, wantFace)
			switch tc.options.Mode {
			case theme.AppearanceDark:
				wantFace = tok.Surface.Raised
				wantBorder = theme.Composite(tok.Accent.Green.Border, wantFace)
			case theme.AppearanceBlack:
				wantFace = tok.Surface.Canvas
				wantBorder = tok.Accent.Green.Border
			}
			closeColor := func(got color.RGBA, want ui.Color) bool {
				diff := func(a, b uint8) int {
					if a > b {
						return int(a - b)
					}
					return int(b - a)
				}
				return diff(got.R, want.R) <= 2 && diff(got.G, want.G) <= 2 && diff(got.B, want.B) <= 2 && got.A == want.A
			}
			assertColor := func(label string, x, y int, want ui.Color) {
				t.Helper()
				got := tt.Image().RGBAAt(x, y)
				if !closeColor(got, want) {
					t.Errorf("%s at (%d,%d) = #%02x%02x%02x (a=%d), want #%02x%02x%02x (a=%d)", label, x, y, got.R, got.G, got.B, got.A, want.R, want.G, want.B, want.A)
				}
			}
			assertBandColor := func(label string, x, yStart, yEnd int, want ui.Color) {
				t.Helper()
				img := tt.Image()
				for y := yStart; y <= yEnd; y++ {
					if closeColor(img.RGBAAt(x, y), want) {
						return
					}
				}
				got := img.RGBAAt(x, yStart)
				t.Errorf("%s around (%d,%d..%d) did not contain #%02x%02x%02x (top=#%02x%02x%02x)", label, x, yStart, yEnd, want.R, want.G, want.B, got.R, got.G, got.B)
			}

			// Plan card uses Accent.Green (never Purple Ultra).
			assertColor("plan card face", 360, 20, wantFace)
			assertColor("plan card border", 360, 16, wantBorder)
			purpleFace := theme.Composite(tok.Accent.Purple.Surface, tok.Surface.Canvas)
			if wantBorder == theme.Composite(tok.Accent.Purple.Border, purpleFace) {
				t.Fatalf("plan card border unexpectedly matches Accent.Purple")
			}

			// Plan pill on OLED keeps true-black face with Accent.Green.Border outline.
			pill, ok := tt.AccessByRole(ui.RoleButton, "Plan mode active")
			if !ok {
				t.Fatal("missing Plan mode pill")
			}
			px := int(pill.Bounds.X + pill.Bounds.W/2)
			py := int(pill.Bounds.Y)
			if tc.options.Mode == theme.AppearanceBlack {
				assertBandColor("OLED plan pill border", px, py, py+2, tok.Accent.Green.Border)
				assertColor("OLED plan pill face", int(pill.Bounds.X+pill.Bounds.W-4), int(pill.Bounds.Y+pill.Bounds.H/2), tok.Surface.Canvas)
			}

			// Focusing editor shifts outer border to Focus.Ring while Plan face/pill stay distinct.
			click(t, tt, "Message composer")
			tt.Frame()
			assertColor("focused plan card border", 360, 16, tok.Focus.Ring)
			assertColor("focused plan card face", 360, 20, wantFace)
			if tc.options.Mode == theme.AppearanceBlack {
				assertBandColor("focused OLED plan pill border stays green", px, py, py+2, tok.Accent.Green.Border)
			}
		})
	}
}

func TestComposerOLEDPlanControlsHoverFocusAndUltraPixelDistinction(t *testing.T) {
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := theme.TokensForAppearance(appearance)

	closeColor := func(got color.RGBA, want ui.Color) bool {
		diff := func(a, b uint8) int {
			if a > b {
				return int(a - b)
			}
			return int(b - a)
		}
		return diff(got.R, want.R) <= 2 && diff(got.G, want.G) <= 2 && diff(got.B, want.B) <= 2 && got.A == want.A
	}
	hasColorInRect := func(img *image.RGBA, r ui.Rect, want ui.Color) bool {
		x0, y0 := max(0, int(r.X)), max(0, int(r.Y))
		x1, y1 := min(img.Bounds().Max.X-1, int(r.X+r.W)), min(img.Bounds().Max.Y-1, int(r.Y+r.H))
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				if closeColor(img.RGBAAt(x, y), want) {
					return true
				}
			}
		}
		return false
	}

	for _, pinned := range []bool{false, true} {
		name := "standalone-pill"
		if pinned {
			name = "pinned-action"
		}
		t.Run(name, func(t *testing.T) {
			state := composer.NewState()
			state.PlanMode = true
			if pinned {
				state.PinnedActions = []string{"plan"}
			}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(appearance.Theme)
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(16).Children(func() {
					composer.Composer(c, state, composer.Options{
						Appearance:   appearance,
						ReduceMotion: true,
						OnSubmit:     func(composer.SubmitEvent) {},
						Toolbar: composer.ToolbarOptions{
							Actions: []composer.ToolbarAction{{
								ID: "plan", Label: "Plan mode", ShortLabel: "Plan",
								Icon: icons.Compass(), Toggle: true, Pinnable: true, IsPlanMode: true,
							}},
							Execution: composer.ExecutionOptions{
								Models: []composer.ExecutionModel{{
									ID: "gpt-6.2-sol", Label: "GPT-6.2 Sol", ShortLabel: "GPT-6.2 Sol",
									SupportedEfforts: []slider.ReasoningLevel{{ID: "ultra", Label: "ultra", ShortLabel: "ultra", Ultra: true}},
									DefaultEffort:    "ultra",
								}},
								ModelID: "gpt-6.2-sol",
								Effort:  "ultra",
							},
						},
					})
				})
			}, 760, 260)
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			targetName := "Plan mode active"
			if pinned {
				targetName = "Plan mode"
			}
			btn, ok := tt.AccessByRole(ui.RoleButton, targetName)
			if !ok {
				t.Fatalf("missing OLED plan control %q", targetName)
			}
			// Rest: pure-black interior + Accent.Green.Border outline.
			if !hasColorInRect(tt.Image(), btn.Bounds, tok.Accent.Green.Border) {
				t.Fatalf("resting %s missing Accent.Green.Border outline", name)
			}
			// Rendered Ultra capsule uses Accent.Purple distinct from Accent.Green.
			execBtn, ok := tt.AccessByRole(ui.RoleButton, "GPT-6.2 Sol · ultra")
			if !ok {
				for _, cand := range []string{"GPT-6.2 Sol", "Model and reasoning"} {
					if b, found := tt.AccessByRole(ui.RoleButton, cand); found {
						execBtn, ok = b, true
						break
					}
				}
			}
			if !ok {
				// Fallback: locate via Find text on the execution capsule.
				if r, found := tt.Find("ultra"); found {
					execBtn.Bounds = ui.Rect{X: r.X - 6, Y: r.Y - 6, W: r.W + 12, H: r.H + 12}
					ok = true
				}
			}
			if !ok {
				t.Fatal("missing rendered Ultra execution control")
			}
			if !hasColorInRect(tt.Image(), execBtn.Bounds, tok.Accent.Purple.Text) && !hasColorInRect(tt.Image(), execBtn.Bounds, tok.Accent.Purple.Border) {
				t.Fatal("rendered Ultra control did not paint Accent.Purple pixels distinct from Plan Accent.Green")
			}

			// Hover strengthens OLED border from Border -> Mark while preserving black face.
			tt.Move(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
			tt.Frame()
			if !hasColorInRect(tt.Image(), btn.Bounds, tok.Accent.Green.Mark) {
				t.Fatalf("hovered %s did not strengthen OLED outline to Accent.Green.Mark", name)
			}
			facePx := tt.Image().RGBAAt(int(btn.Bounds.X+btn.Bounds.W-4), int(btn.Bounds.Y+btn.Bounds.H/2))
			if facePx.R != 0 || facePx.G != 0 || facePx.B != 0 {
				t.Fatalf("hovered %s face = %v, want pure black", name, facePx)
			}

			// Keyboard Tab focus switches outline to Focus.Ring.
			tt.Move(1, 1)
			focused := false
			for i := 0; i < 12; i++ {
				tt.Key(0, ui.KeyTab)
				if tt.Focused(targetName) {
					focused = true
					break
				}
			}
			if !focused {
				t.Fatalf("Tab did not reach %s", targetName)
			}
			if !hasColorInRect(tt.Image(), btn.Bounds, tok.Focus.Ring) {
				t.Fatalf("keyboard-focused %s did not switch OLED outline to Focus.Ring", name)
			}
		})
	}
}
