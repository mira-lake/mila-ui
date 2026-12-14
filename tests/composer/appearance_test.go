package composer_test

import (
	"image"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	active := ui.NewSignal(appearance)
	state := composer.NewState()
	tt := newTester(t, func() {
		theme.AdoptAppearance(active)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(16)).Children(func() {
			composer.Composer(state, composer.Options{
				Completion: composer.CompletionOptions{Items: itemsVal([]composer.CompletionItem{
					{ID: "first", Trigger: composer.TriggerMention, Label: "first.go", RecentRank: 2},
					{ID: "next", Trigger: composer.TriggerMention, Label: "next.go", RecentRank: 1},
				})},
				Toolbar: composer.ToolbarOptions{Actions: actionsVal([]composer.ToolbarAction{
					{ID: "attach", Label: "Attach file", Description: "Choose a file"},
					{ID: "folder", Label: "Attach folder", Description: "Choose a directory", Pinnable: true},
				})},
			})
		})
	}, 640, 560)
	tt.SetLocale("en")
	tt.Frame()
	assertFace := func(name string, want s.Color) {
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
	black := s.RGB(0, 0, 0)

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
	tt.MoveTo(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2})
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
			brightest = max(brightest, theme.RelativeLuminance(s.RGB(pixel.R, pixel.G, pixel.B)))
		}
	}
	if contrast := (brightest + .05) / (theme.RelativeLuminance(black) + .05); contrast < 4.5 {
		t.Errorf("highlighted description contrast = %.2f, want at least 4.5", contrast)
	}

	tt.MoveTo(ui.Point{X: 1, Y: 1})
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
	active.Set(appearance)
	tt.SettleFrames(2)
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
	tt := newTester(t, func() {
		theme.AdoptAppearance(a)
		composer.ExecutionPanel(state, composer.ExecutionOptions{
			Providers:    providersVal([]composer.ExecutionProvider{{ID: "local", Label: "Local"}}),
			Models:       modelsVal([]composer.ExecutionModel{{ID: "model", Label: "Standard", ProviderID: "local"}}),
			ProviderID:   prop.Str("local"),
			ModelID:      prop.Str("model"),
			Permissions:  permsVal(append(sampleExecutionPermissions(), composer.ExecutionPermission{ID: "custom", Label: "Custom"})),
			PermissionID: prop.Str("ask"),
		}, 560)
	}, 640, 480)
	for _, item := range []struct {
		role  ui.AccessRole
		label string
	}{
		{ui.RoleButton, "Local"}, {ui.RoleListItem, "Standard"}, {ui.RoleRadio, "Ask before edits"},
	} {
		node, ok := tt.AccessByRole(item.role, item.label)
		if !ok {
			t.Fatalf("missing %q", item.label)
		}
		r := node.Bounds
		tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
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
	tt := newTester(t, func() {
		theme.AdoptAppearance(a)
		composer.Composer(state, composer.Options{})
	}, 760, 480)
	tt.SetLocale("en")
	chip, ok := tt.AccessByRole(ui.RoleButton, "draft.md")
	if !ok {
		t.Fatal("draft attachment chip is missing")
	}
	tt.MoveTo(ui.Point{X: chip.Bounds.X + chip.Bounds.W/2, Y: chip.Bounds.Y + chip.Bounds.H/2})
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
		tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		p := tt.Image().RGBAAt(int(r.X+r.W-10), int(r.Y+r.H/2))
		if p.R != 0 || p.G != 0 || p.B != 0 {
			t.Errorf("scope hover face = %v", p)
		}
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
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
			tok := appearance.Tokens()
			state := composer.NewState()
			var editorBounds ui.Rect
			tt := newTester(t, func() {
				theme.AdoptAppearance(appearance)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					composer.Composer(state, composer.Options{
						OnEditor: func(editor *ui.TextAreaElement) {
							ui.Watch(editor.Size().Get, func(_, _ ui.Size) { editorBounds = editor.Bounds() })
						},
						Voice: composer.VoiceOptions{
							Enabled: true, Phase: phaseVal(recorder.Recording), OnConfirm: func() {},
						},
					})
				})
			}, 640, 300, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			assertPixel := func(label string, x, y int, want s.Color) {
				t.Helper()
				got := tt.Image().RGBAAt(x, y)
				if expected := (color.RGBA{R: want.R, G: want.G, B: want.B, A: want.A}); got != expected {
					t.Errorf("%s at (%d, %d) = %v, want %v", label, x, y, got, expected)
				}
			}
			assertPixel("shell face", 320, 20, tok.Surface.Raised)
			wantRestEdge := tok.Border.Control
			if tc.options.Mode == theme.AppearanceBlack {
				wantRestEdge = tok.OLEDFrameBorder(theme.OLEDFrameRest)
				assertPixel("OLED rest near-corner edge", 24, 16, wantRestEdge)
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
				wantFocusEdge = tok.OLEDFrameBorder(theme.OLEDFrameFocus)
				assertPixel("OLED focused near-corner edge", 24, 16, wantFocusEdge)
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
			tok := appearance.Tokens()
			state := composer.NewState()
			state.PlanMode = true
			state.Text = "Plan this change carefully"

			tt := newTester(t, func() {
				theme.AdoptAppearance(appearance)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
					composer.Composer(state, composer.Options{
						PlanTint: tintVal(theme.TintPercent(100)),
						OnSubmit: func(composer.SubmitEvent) {},
						Toolbar: composer.ToolbarOptions{
							Execution: composer.ExecutionOptions{
								Models: modelsVal([]composer.ExecutionModel{{
									ID: "row-6.2-sol", Label: "Row-6.2 Sol", ShortLabel: "Row-6.2 Sol",
									SupportedEfforts: []slider.ReasoningLevel{{ID: "ultra", Label: "ultra", ShortLabel: "ultra", Ultra: true}},
									DefaultEffort:    "ultra",
								}}),
								ModelID: prop.Str("row-6.2-sol"),
								Effort:  prop.Str("ultra"),
							},
						},
					})
				})
			}, 720, 260, testkit.WithReduceMotion(true))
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
			closeColor := func(got color.RGBA, want s.Color) bool {
				diff := func(a, b uint8) int {
					if a > b {
						return int(a - b)
					}
					return int(b - a)
				}
				return diff(got.R, want.R) <= 2 && diff(got.G, want.G) <= 2 && diff(got.B, want.B) <= 2 && got.A == want.A
			}
			assertColor := func(label string, x, y int, want s.Color) {
				t.Helper()
				got := tt.Image().RGBAAt(x, y)
				if !closeColor(got, want) {
					t.Errorf("%s at (%d,%d) = #%02x%02x%02x (a=%d), want #%02x%02x%02x (a=%d)", label, x, y, got.R, got.G, got.B, got.A, want.R, want.G, want.B, want.A)
				}
			}
			assertBandColor := func(label string, x, yStart, yEnd int, want s.Color) {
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
	tok := appearance.Tokens()

	closeColor := func(got color.RGBA, want s.Color) bool {
		diff := func(a, b uint8) int {
			if a > b {
				return int(a - b)
			}
			return int(b - a)
		}
		return diff(got.R, want.R) <= 2 && diff(got.G, want.G) <= 2 && diff(got.B, want.B) <= 2 && got.A == want.A
	}
	hasColorInRect := func(img *image.RGBA, r ui.Rect, want s.Color) bool {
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
			tt := newTester(t, func() {
				theme.AdoptAppearance(appearance)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
					composer.Composer(state, composer.Options{
						PlanTint: tintVal(theme.TintPercent(100)),
						OnSubmit: func(composer.SubmitEvent) {},
						Toolbar: composer.ToolbarOptions{
							Actions: actionsVal([]composer.ToolbarAction{{
								ID: "plan", Label: "Plan mode", ShortLabel: "Plan",
								Icon: icons.Compass(), Toggle: true, Pinnable: true, IsPlanMode: true,
							}}),
							Execution: composer.ExecutionOptions{
								Models: modelsVal([]composer.ExecutionModel{{
									ID: "row-6.2-sol", Label: "Row-6.2 Sol", ShortLabel: "Row-6.2 Sol",
									SupportedEfforts: []slider.ReasoningLevel{{ID: "ultra", Label: "ultra", ShortLabel: "ultra", Ultra: true}},
									DefaultEffort:    "ultra",
								}}),
								ModelID: prop.Str("row-6.2-sol"),
								Effort:  prop.Str("ultra"),
							},
						},
					})
				})
			}, 760, 260, testkit.WithReduceMotion(true))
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
			execBtn, ok := tt.AccessByRole(ui.RoleButton, "Row-6.2 Sol · ultra")
			if !ok {
				for _, cand := range []string{"Row-6.2 Sol", "Model and reasoning"} {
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
			tt.MoveTo(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
			tt.Frame()
			if !hasColorInRect(tt.Image(), btn.Bounds, tok.Accent.Green.Mark) {
				t.Fatalf("hovered %s did not strengthen OLED outline to Accent.Green.Mark", name)
			}
			facePx := tt.Image().RGBAAt(int(btn.Bounds.X+btn.Bounds.W-4), int(btn.Bounds.Y+btn.Bounds.H/2))
			if facePx.R != 0 || facePx.G != 0 || facePx.B != 0 {
				t.Fatalf("hovered %s face = %v, want pure black", name, facePx)
			}

			// Keyboard Tab focus switches outline to Focus.Ring.
			tt.MoveTo(ui.Point{X: 1, Y: 1})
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

func TestOrchestrationMergedPillSilhouette(t *testing.T) {
	newMergedState := func() *composer.State {
		state := composer.NewState()
		b1 := state.EnqueueBlock("Merged alpha", nil, nil)
		b2 := state.EnqueueBlock("Merged beta", nil, nil)
		if !state.MergeBlocks(b2.ID, b1.ID) {
			t.Fatal("failed to merge first two blocks")
		}
		state.EnqueueBlock("Single turn", nil, nil)
		return state
	}

	pxColor := func(img *image.RGBA, x, y int) s.Color {
		p := img.RGBAAt(x, y)
		return s.RGBA(p.R, p.G, p.B, float32(p.A)/255)
	}
	approxEqual := func(a, b s.Color, tol int) bool {
		diff := func(u, v uint8) int {
			d := int(u) - int(v)
			if d < 0 {
				return -d
			}
			return d
		}
		return diff(a.R, b.R) <= tol && diff(a.G, b.G) <= tol && diff(a.B, b.B) <= tol
	}

	black := s.RGB(0, 0, 0)

	// 1. OLED Pure Black (standard & High Contrast): zero gray elevation fill,
	// 1-DIP true-black gap channel, crisp 1-DIP offset stroke on merged pill only.
	var standardOLEDStroke uint8
	for _, tc := range []struct {
		name string
		hc   bool
	}{
		{"OLEDStandard", false},
		{"OLEDHighContrast", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			appearance := theme.NewAppearance(theme.AppearanceOptions{
				Mode:         theme.AppearanceBlack,
				HighContrast: tc.hc,
			})
			tok := appearance.Tokens()
			state := newMergedState()
			tt := newTester(t, func() {
				theme.AdoptAppearance(appearance)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(16)).Children(func() {
					composer.Composer(state, composer.Options{
						Orchestration: composer.OrchestrationOptions{
							Enabled:   true,
							Placement: composer.OrchestrationInsideCardTop,
						},
					})
				})
			}, 760, 320, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			merged, ok := tt.AccessByRole(ui.RoleGroup, "#1 Merged alpha")
			if !ok {
				t.Fatal("missing merged pill #1")
			}
			single, ok := tt.AccessByRole(ui.RoleGroup, "#2 Single turn")
			if !ok {
				t.Fatal("missing single pill #2")
			}
			img := tt.Image()
			mr := merged.Bounds
			sr := single.Bounds

			// Merged pill 1-DIP gap channel immediately outside the ENTIRE bottom &
			// trailing edges (including near the upper-right and lower-left rounded
			// corners) must stay pure #000000 so the back outline never joins the front border.
			for y := int(mr.Y); y <= int(mr.Y+mr.H); y++ {
				if gap := pxColor(img, int(mr.X+mr.W), y); gap != black {
					t.Fatalf("%s: expected pure black 1-DIP trailing gap at (%d,%d), got %v", tc.name, int(mr.X+mr.W), y, gap)
				}
			}
			for x := int(mr.X); x <= int(mr.X+mr.W); x++ {
				if gap := pxColor(img, x, int(mr.Y+mr.H)); gap != black {
					t.Fatalf("%s: expected pure black 1-DIP bottom gap at (%d,%d), got %v", tc.name, x, int(mr.Y+mr.H), gap)
				}
			}

			// 2-DIP offset stroke on bottom and right edges must match tok.Border.Subtle.
			strokeBottom := pxColor(img, int(mr.X+mr.W/2), int(mr.Y+mr.H+1))
			strokeRight := pxColor(img, int(mr.X+mr.W+1), int(mr.Y+mr.H/2))
			if !approxEqual(strokeBottom, tok.Border.Subtle, 3) || !approxEqual(strokeRight, tok.Border.Subtle, 3) {
				t.Fatalf("%s: merged offset stroke bottom=%v right=%v, want ~%v", tc.name, strokeBottom, strokeRight, tok.Border.Subtle)
			}

			// Single pill must NOT paint any offset stroke at the same coordinates.
			singleBottom := pxColor(img, int(sr.X+sr.W/2), int(sr.Y+sr.H+1))
			singleRight := pxColor(img, int(sr.X+sr.W+1), int(sr.Y+sr.H/2))
			if singleBottom != black || singleRight != black {
				t.Fatalf("%s: single pill unexpectedly painted offset pixels bottom=%v right=%v", tc.name, singleBottom, singleRight)
			}

			if !tc.hc {
				standardOLEDStroke = strokeBottom.R
			} else {
				if strokeBottom.R <= standardOLEDStroke {
					t.Fatalf("OLED High Contrast stroke R=%d should exceed standard OLED R=%d", strokeBottom.R, standardOLEDStroke)
				}
				if ratio := theme.ContrastRatio(strokeBottom, black); ratio < 3.0 {
					t.Fatalf("OLED High Contrast merged-pill stroke contrast = %.2f, want >= 3.0", ratio)
				}
			}
		})
	}

	// 2. OLED RTL: offset stroke mirrors to visual left (-2 DIP) instead of right.
	t.Run("OLEDRTL", func(t *testing.T) {
		appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
		tok := appearance.Tokens()
		state := newMergedState()
		tt := newTester(t, func() {
			theme.AdoptAppearance(appearance)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(16)).Children(func() {
				composer.Composer(state, composer.Options{
					Orchestration: composer.OrchestrationOptions{
						Enabled:   true,
						Placement: composer.OrchestrationInsideCardTop,
					},
				})
			})
		}, 760, 320, testkit.WithReduceMotion(true))
		tt.SetDirection(ui.RightToLeft)
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		merged, ok := tt.AccessByRole(ui.RoleGroup, "#1 Merged alpha")
		if !ok {
			t.Fatal("missing RTL merged pill #1")
		}
		img := tt.Image()
		mr := merged.Bounds
		// Entire visual-left (logical trailing) 1-DIP gap including upper-left corner
		// and bottom 1-DIP gap must remain pure #000000 in RTL.
		for y := int(mr.Y); y <= int(mr.Y+mr.H); y++ {
			if gap := pxColor(img, int(mr.X-1), y); gap != black {
				t.Fatalf("RTL merged pill 1-DIP trailing gap at (%d,%d) = %v, want pure black", int(mr.X-1), y, gap)
			}
		}
		for x := int(mr.X - 1); x < int(mr.X+mr.W); x++ {
			if gap := pxColor(img, x, int(mr.Y+mr.H)); gap != black {
				t.Fatalf("RTL merged pill 1-DIP bottom gap at (%d,%d) = %v, want pure black", x, int(mr.Y+mr.H), gap)
			}
		}
		leftStroke := pxColor(img, int(mr.X-2), int(mr.Y+mr.H/2))
		rightOutside := pxColor(img, int(mr.X+mr.W+1), int(mr.Y+mr.H/2))
		if !approxEqual(leftStroke, tok.Border.Subtle, 3) {
			t.Fatalf("RTL merged pill visual-left stroke = %v, want ~%v", leftStroke, tok.Border.Subtle)
		}
		if rightOutside != black {
			t.Fatalf("RTL merged pill should not paint visual-right offset stroke, got %v", rightOutside)
		}
	})

	// 2b. OLED Ghost Rail (28 DIP tall): verify the +2 DIP bottom stroke fits
	// cleanly inside the 28-DIP ghost rail without vertical clipping, and hides
	// while the merged pill is lifted for dragging.
	t.Run("OLEDGhostRailAndDrag", func(t *testing.T) {
		appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
		tok := appearance.Tokens()
		state := newMergedState()
		tt := newTester(t, func() {
			theme.AdoptAppearance(appearance)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(16)).Children(func() {
				composer.Composer(state, composer.Options{
					Orchestration: composer.OrchestrationOptions{
						Enabled:   true,
						Placement: composer.OrchestrationAboveTopTray,
					},
				})
			})
		}, 760, 320, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		merged, ok := tt.AccessByRole(ui.RoleGroup, "#1 Merged alpha")
		if !ok {
			t.Fatal("missing ghost-rail merged pill #1")
		}
		mr := merged.Bounds
		img := tt.Image()
		if gap := pxColor(img, int(mr.X+mr.W/2), int(mr.Y+mr.H)); gap != black {
			t.Fatalf("ghost-rail 1-DIP gap channel = %v, want pure black", gap)
		}
		// Ghost rail rests at 0.92 opacity over the OLED canvas; both bottom and
		// trailing offset strokes must render without clipping at the 28-DIP rail edge.
		wantGhostEdge := theme.Composite(tok.Border.Subtle.Alpha(0.92), black)
		if edge := pxColor(img, int(mr.X+mr.W/2), int(mr.Y+mr.H+1)); !approxEqual(edge, wantGhostEdge, 3) {
			t.Fatalf("ghost-rail bottom offset stroke = %v, want ~%v (must not clip at 28 DIP rail bottom)", edge, wantGhostEdge)
		}
		if edge := pxColor(img, int(mr.X+mr.W+1), int(mr.Y+mr.H/2)); !approxEqual(edge, wantGhostEdge, 3) {
			t.Fatalf("ghost-rail right offset stroke = %v, want ~%v", edge, wantGhostEdge)
		}

		// Lift the merged pill horizontally past orchDragThreshold (2 moves:
		// press capture + lift): while lifted, the trailing stacked stroke hides.
		cx, cy := mr.X+mr.W/2, mr.Y+mr.H/2
		tt.Press(ui.Point{X: cx, Y: cy}, 0)
		tt.MoveTo(ui.Point{X: cx + 4, Y: cy})
		tt.MoveTo(ui.Point{X: cx + 18, Y: cy})
		tt.Frame()
		lifted, ok := tt.AccessByRole(ui.RoleGroup, "#1 Merged alpha")
		if !ok {
			t.Fatal("missing lifted merged pill #1")
		}
		lr := lifted.Bounds
		dragRight := pxColor(tt.Image(), int(lr.X+lr.W+1), int(lr.Y+lr.H/2))
		if dragRight != black {
			t.Fatalf("lifted dragged pill should hide stacked back-card stroke, got right=%v", dragRight)
		}
		tt.Release(ui.Point{X: cx + 18, Y: cy})
	})

	// 3. Moon Light & Moon Dark: merged pill clearly distinguishes from single pill
	// with layered offset card geometry without relying on Element.Shadow.
	for _, tc := range []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"MoonLight", theme.AppearanceLight},
		{"MoonDark", theme.AppearanceDark},
	} {
		t.Run(tc.name, func(t *testing.T) {
			appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			state := newMergedState()
			tt := newTester(t, func() {
				theme.AdoptAppearance(appearance)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(16)).Children(func() {
					composer.Composer(state, composer.Options{
						Orchestration: composer.OrchestrationOptions{
							Enabled:   true,
							Placement: composer.OrchestrationInsideCardTop,
						},
					})
				})
			}, 760, 320, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			merged, ok := tt.AccessByRole(ui.RoleGroup, "#1 Merged alpha")
			if !ok {
				t.Fatal("missing merged pill #1")
			}
			single, ok := tt.AccessByRole(ui.RoleGroup, "#2 Single turn")
			if !ok {
				t.Fatal("missing single pill #2")
			}
			img := tt.Image()
			mr, sr := merged.Bounds, single.Bounds
			mergedEdge := pxColor(img, int(mr.X+mr.W/2), int(mr.Y+mr.H+1))
			singleEdge := pxColor(img, int(sr.X+sr.W/2), int(sr.Y+sr.H+1))
			if mergedEdge == singleEdge {
				t.Fatalf("%s: merged pill bottom offset edge (%v) indistinguishable from single pill (%v)", tc.name, mergedEdge, singleEdge)
			}
		})
	}
}
