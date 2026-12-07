package button_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestExpandingIconButtonSuppressesDuplicateTooltipWhenExpanded(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).Fill().Padding(24).Gap(16).AlignItems(ui.Start).Children(func() {
			button.ExpandingIconButton(c, "Archive", icons.Archive(), button.Style{Variant: button.Neutral})
		})
	}, 360, 160)
	tt.Frame()

	btn, ok := tt.AccessByRole(ui.RoleButton, "Archive")
	if !ok {
		t.Fatal("missing expanding icon button")
	}
	// Hover the button and advance past standard tooltip delay; tooltip must stay suppressed while expanded.
	tt.Move(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
	tt.Advance(800 * time.Millisecond)
	if _, hasTip := tt.AccessByRole(ui.RoleTooltip, ""); hasTip {
		t.Fatal("expanded icon button unexpectedly showed duplicate tooltip over its visible label")
	}
}

func TestCopyButtonExpandLabelSuppressesDuplicateTooltipWhenExpanded(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).Fill().Padding(24).Gap(16).AlignItems(ui.Start).Children(func() {
			c.Key("copy-expand")
			button.CopyButton(c, "Copy reply", "hello", button.CopyButtonOptions{
				Style:       button.Style{Size: button.Small, Variant: button.Quiet},
				ExpandLabel: true,
			})
		})
	}, 360, 160)
	tt.Frame()

	btn, ok := tt.AccessByRole(ui.RoleButton, "Copy reply")
	if !ok {
		t.Fatal("missing expanding copy button")
	}
	tt.Move(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
	tt.Advance(800 * time.Millisecond)
	if _, hasTip := tt.AccessByRole(ui.RoleTooltip, ""); hasTip {
		t.Fatal("expanding copy button unexpectedly showed duplicate tooltip over its visible label")
	}
}

func TestToggleButtonOLEDActiveUsesBlackSurfaceAndCrispBorder(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	active, inactive := true, false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Row(c).Fill().Padding(24).Gap(16).AlignItems(ui.Start).Children(func() {
			button.ToggleButton(c, &active, "Pinned", button.Options{})
			button.ToggleButton(c, &inactive, "Muted", button.Options{})
		})
	}, 360, 120)
	tt.Frame()
	img := tt.Image()

	btnOn, ok := tt.AccessByRole(ui.RoleToggleButton, "Pinned")
	if !ok {
		t.Fatal("missing active toggle button")
	}
	wantBlack := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
	wantWhite := color.RGBA{R: tok.Text.Primary.R, G: tok.Text.Primary.G, B: tok.Text.Primary.B, A: 255}

	if got := img.RGBAAt(int(btnOn.Bounds.X+4), int(btnOn.Bounds.Y+4)); got != wantBlack {
		t.Fatalf("OLED active toggle button interior = %v, want pure black %v", got, wantBlack)
	}
	if got := img.RGBAAt(int(btnOn.Bounds.X+btnOn.Bounds.W/2), int(btnOn.Bounds.Y)); got != wantWhite {
		t.Fatalf("OLED active toggle button top border = %v, want %v", got, wantWhite)
	}
}

func TestToggleGroupOLEDSelectedUsesBorderedCapsuleWithoutBottomBar(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	bold, italic, underline := true, true, false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Row(c).Fill().Padding(24).AlignItems(ui.Start).Children(func() {
			button.ToggleGroup(c, []button.ToggleItem{
				{ID: "b", Label: "Bold", On: &bold},
				{ID: "i", Label: "Italic", On: &italic},
				{ID: "u", Label: "Underline", On: &underline},
			}, button.ToggleGroupOptions{
				Label:        "Formatting",
				ReduceMotion: true,
			})
		})
	}, 420, 120)
	tt.Frame()
	img := tt.Image()

	bBtn, ok := tt.AccessByRole(ui.RoleToggleButton, "Bold")
	if !ok {
		t.Fatal("missing Bold toggle item")
	}
	iBtn, ok := tt.AccessByRole(ui.RoleToggleButton, "Italic")
	if !ok {
		t.Fatal("missing Italic toggle item")
	}

	wantWhite := color.RGBA{R: tok.Text.Primary.R, G: tok.Text.Primary.G, B: tok.Text.Primary.B, A: 255}
	wantBlack := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}

	// Selected capsule paints crisp 1px top border, not a bottom-only horizontal bar.
	midX := int(bBtn.Bounds.X + bBtn.Bounds.W/2)
	foundTopStroke := false
	for y := int(bBtn.Bounds.Y); y <= int(bBtn.Bounds.Y+2); y++ {
		if img.RGBAAt(midX, y) == wantWhite {
			foundTopStroke = true
			break
		}
	}
	if !foundTopStroke {
		t.Fatalf("OLED ToggleGroup active capsule missing top white border near (%d,%d)", midX, int(bBtn.Bounds.Y))
	}

	// Joined adjacent active items (Bold + Italic) bridge cleanly without a vertical seam wall at mid-height.
	seamX := int((bBtn.Bounds.X + bBtn.Bounds.W + iBtn.Bounds.X) / 2)
	midY := int(bBtn.Bounds.Y + bBtn.Bounds.H/2)
	if got := img.RGBAAt(seamX, midY); got != wantBlack {
		t.Fatalf("adjacent active ToggleGroup items painted interior seam pixel %v at (%d,%d), want seamless %v", got, seamX, midY, wantBlack)
	}
}

func TestExpandingIconButtonSelectedStaysExpanded(t *testing.T) {
	selected := true
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).Fill().Padding(24).Gap(16).AlignItems(ui.Start).Children(func() {
			c.Key("tab-files")
			button.ExpandingIconButton(c, "Files", icons.FolderOpen(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				Selected:     selected,
				ReduceMotion: true,
			})
		})
	}, 360, 160, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	expandedBtn, ok := tt.AccessByRole(ui.RoleButton, "Files")
	if !ok || !expandedBtn.Checked {
		t.Fatalf("expected checked selected ExpandingIconButton: ok=%v checked=%v", ok, expandedBtn.Checked)
	}
	if expandedBtn.Bounds.W <= button.Compact.Height() {
		t.Fatalf("selected ExpandingIconButton did not stay expanded: width=%.1f height=%.1f", expandedBtn.Bounds.W, button.Compact.Height())
	}

	selected = false
	tt.Frame()
	collapsedBtn, ok := tt.AccessByRole(ui.RoleButton, "Files")
	if !ok || collapsedBtn.Checked {
		t.Fatalf("expected unchecked ExpandingIconButton after deselection: ok=%v checked=%v", ok, collapsedBtn.Checked)
	}
	if collapsedBtn.Bounds.W >= expandedBtn.Bounds.W {
		t.Fatalf("deselected ExpandingIconButton did not collapse: collapsed=%.1f expanded=%.1f", collapsedBtn.Bounds.W, expandedBtn.Bounds.W)
	}
}
