package composer_test

import (
	"image/color"
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func composerColorNear(got color.RGBA, want ui.Color) bool {
	return got.A == want.A &&
		math.Abs(float64(got.R)-float64(want.R)) <= 2 &&
		math.Abs(float64(got.G)-float64(want.G)) <= 2 &&
		math.Abs(float64(got.B)-float64(want.B)) <= 2
}

func countNonSurfacePixels(t *testing.T, tt *ui.Tester, bounds ui.Rect, surface ui.Color) int {
	t.Helper()
	img := tt.Image()
	x0, y0 := max(0, int(bounds.X)), max(0, int(bounds.Y))
	x1, y1 := min(img.Bounds().Max.X, int(bounds.X+bounds.W)), min(img.Bounds().Max.Y, int(bounds.Y+bounds.H))
	count := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if !composerColorNear(img.RGBAAt(x, y), surface) {
				count++
			}
		}
	}
	return count
}

func TestComposerUnifiedSurfaceAcrossModesAndPlanMode(t *testing.T) {
	for _, tc := range []struct {
		name     string
		mode     theme.AppearanceMode
		planMode bool
	}{
		{"Light", theme.AppearanceLight, false},
		{"Dark", theme.AppearanceDark, false},
		{"OLED", theme.AppearanceBlack, false},
		{"LightPlan", theme.AppearanceLight, true},
		{"DarkPlan", theme.AppearanceDark, true},
		{"OLEDPlan", theme.AppearanceBlack, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			tok := appearance.Tokens()
			state := composer.NewState()
			state.PlanMode = tc.planMode
			var editorBounds ui.Rect

			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, appearance)
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(16).Children(func() {
					var planTint theme.Tint
					if tc.planMode {
						planTint = theme.TintPercent(100)
					}
					composer.Composer(c, state, composer.Options{
						PlanTint:     planTint,
						ReduceMotion: true,
						OnEditor:     func(ed ui.Element) { editorBounds = ed.Bounds() },
						OnSubmit:     func(composer.SubmitEvent) {},
					})
				})
			}, 640, 320)
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			wantFace := tok.Surface.Raised
			if tc.planMode && tc.mode != theme.AppearanceDark {
				wantFace = theme.Composite(tok.Accent.Green.Surface, tok.Surface.Canvas)
			}
			if editorBounds.W <= 0 || editorBounds.H <= 0 {
				t.Fatalf("missing editor bounds: %+v", editorBounds)
			}

			// Sample card face above editor, right side of editor (clear of placeholder),
			// and toolbar gap below editor — all must share the exact unified card plane.
			img := tt.Image()
			samples := []struct {
				name string
				x, y int
			}{
				{"card top padding", 320, 20},
				{"editor trailing interior", int(editorBounds.X + editorBounds.W - 24), int(editorBounds.Y + editorBounds.H/2)},
				{"editor bottom-right", int(editorBounds.X + editorBounds.W - 6), int(editorBounds.Y + editorBounds.H - 4)},
			}
			for _, s := range samples {
				got := img.RGBAAt(s.x, s.y)
				if !composerColorNear(got, wantFace) {
					t.Errorf("%s at (%d,%d) = #%02x%02x%02x, want unified face #%02x%02x%02x",
						s.name, s.x, s.y, got.R, got.G, got.B, wantFace.R, wantFace.G, wantFace.B)
				}
			}
		})
	}
}

func TestComposerFullWidthEditorAndHoverRevealExpandBadge(t *testing.T) {
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := appearance.Tokens()
	state := composer.NewState()
	disableExpand := false
	var editorBounds ui.Rect

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, appearance)
		ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(16).Children(func() {
			composer.Composer(c, state, composer.Options{

				DisableExpand: disableExpand,
				ReduceMotion:  true,
				OnEditor:      func(ed ui.Element) { editorBounds = ed.Bounds() },
				OnSubmit:      func(composer.SubmitEvent) {},
			})
		})
	}, 640, 420)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// 1. Editor fills 100% of card inner width, aligned with the trailing Send button,
	// with zero column reserved for the expand toggle.
	send, ok := tt.AccessByRole(ui.RoleButton, "Send")
	if !ok {
		t.Fatal("missing Send button")
	}
	widthWithExpand := editorBounds.W
	if math.Abs(float64((editorBounds.X+editorBounds.W)-(send.Bounds.X+send.Bounds.W))) > 1 {
		t.Fatalf("editor right edge %.1f does not align with toolbar Send right edge %.1f",
			editorBounds.X+editorBounds.W, send.Bounds.X+send.Bounds.W)
	}
	disableExpand = true
	tt.Frame()
	if math.Abs(float64(editorBounds.W-widthWithExpand)) > 0.5 {
		t.Fatalf("expand toggle stole editor width: with=%.1f without=%.1f", widthWithExpand, editorBounds.W)
	}
	disableExpand = false
	tt.Frame()

	// 2. At rest (pointer outside card, focus elsewhere), expand badge paints zero pixels.
	badge, ok := tt.AccessByRole(ui.RoleButton, "Expand composer")
	if !ok {
		t.Fatal("missing Expand composer accessibility button")
	}
	if badge.Bounds.W > 24 || badge.Bounds.H > 24 {
		t.Fatalf("expand badge is oversized: %+v", badge.Bounds)
	}
	if math.Abs(float64((badge.Bounds.X+badge.Bounds.W)-(editorBounds.X+editorBounds.W))) > 1 {
		t.Fatalf("expand badge not anchored to trailing top corner: badge=%+v editor=%+v", badge.Bounds, editorBounds)
	}
	tt.Move(4, 4)
	tt.Frame()
	if px := countNonSurfacePixels(t, tt, badge.Bounds, tok.Surface.Raised); px != 0 {
		t.Fatalf("resting expand badge should paint 0 pixels, got %d non-surface pixels", px)
	}

	// 3. Hovering editor reveals the subtle translucent corner badge.
	tt.Move(editorBounds.X+40, editorBounds.Y+16)
	tt.Frame()
	if px := countNonSurfacePixels(t, tt, badge.Bounds, tok.Surface.Raised); px == 0 {
		t.Fatal("hovering editor did not reveal the floating expand corner badge")
	}

	// 4. Moving pointer away hides the corner badge again.
	tt.Move(4, 4)
	tt.Frame()
	if px := countNonSurfacePixels(t, tt, badge.Bounds, tok.Surface.Raised); px != 0 {
		t.Fatalf("moving pointer away did not hide expand badge: %d pixels remained", px)
	}

	// 5. Clicking badge expands while keeping editor focus, and moving away hides collapse badge at rest.
	click(t, tt, "Message composer")
	tttText := strings.Repeat("Full width prose reaches the trailing edge. ", 4)
	tt.Type(tttText)
	click(t, tt, "Expand composer")
	if !state.Expanded {
		t.Fatal("clicking floating badge did not expand composer")
	}
	if !tt.Focused("Message composer") {
		t.Fatal("expanding via floating badge stole focus from editor")
	}
	collapseBadge, ok := tt.AccessByRole(ui.RoleButton, "Collapse composer")
	if !ok {
		t.Fatal("missing Collapse composer badge when expanded")
	}
	// Clear text temporarily to inspect resting collapse badge pixels cleanly at top-right.
	saved := state.Text
	state.ReplaceDraft("")
	tt.Move(4, 4)
	tt.Frame()
	if px := countNonSurfacePixels(t, tt, collapseBadge.Bounds, tok.Surface.Raised); px != 0 {
		t.Fatalf("resting expanded collapse badge should paint 0 pixels when pointer is away, got %d", px)
	}
	tt.Move(editorBounds.X+40, editorBounds.Y+40)
	tt.Frame()
	if px := countNonSurfacePixels(t, tt, collapseBadge.Bounds, tok.Surface.Raised); px == 0 {
		t.Fatal("hovering expanded editor did not reveal collapse badge")
	}

	// 6. Escape collapses expanded composer while keeping focus and draft text intact.
	state.ReplaceDraft(saved)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if state.Expanded {
		t.Fatal("Escape did not collapse expanded composer")
	}
	if !tt.Focused("Message composer") || state.Text != saved {
		t.Fatalf("Escape collapse lost focus or draft: focused=%v textLen=%d", tt.Focused("Message composer"), len(state.Text))
	}
}
