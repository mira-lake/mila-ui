package button_test

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestExpandingIconButtonSuppressesDuplicateTooltipWhenExpanded(t *testing.T) {
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16), s.Align(s.Start)).Children(func() {
			button.ExpandingIconButton("Archive", icons.Archive(), button.Style{Variant: button.Neutral})
		})
	}, testkit.WithSize(360, 160), testkit.WithMode(theme.AppearanceLight))
	tt.Frame()

	btn := tt.MustAccessByRole(ui.RoleButton, "Archive")
	// Hover the button and advance past standard tooltip delay; tooltip must stay suppressed while expanded.
	tt.MoveTo(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
	tt.Advance(800 * time.Millisecond)
	if _, hasTip := tt.AccessByRole(ui.RoleTooltip, ""); hasTip {
		t.Fatal("expanded icon button unexpectedly showed duplicate tooltip over its visible label")
	}
}

func TestCopyButtonExpandLabelSuppressesDuplicateTooltipWhenExpanded(t *testing.T) {
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16), s.Align(s.Start)).Children(func() {
			button.CopyButton("Copy reply", "hello", button.CopyButtonOptions{
				Style:       button.Style{Size: button.Small, Variant: button.Quiet},
				ExpandLabel: true,
			})
		})
	}, testkit.WithSize(360, 160), testkit.WithMode(theme.AppearanceLight))
	tt.Frame()

	btn := tt.MustAccessByRole(ui.RoleButton, "Copy reply")
	tt.MoveTo(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
	tt.Advance(800 * time.Millisecond)
	if _, hasTip := tt.AccessByRole(ui.RoleTooltip, ""); hasTip {
		t.Fatal("expanding copy button unexpectedly showed duplicate tooltip over its visible label")
	}
}

func TestToggleButtonOLEDActiveUsesBlackSurfaceAndCrispBorder(t *testing.T) {
	active := ui.NewSignal(true)
	inactive := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16), s.Align(s.Start)).Children(func() {
			button.ToggleButton(active, "Pinned", button.Options{})
			button.ToggleButton(inactive, "Muted", button.Options{})
		})
	}, testkit.WithSize(360, 120), testkit.WithMode(theme.AppearanceBlack))
	tok := tt.Tokens().Peek()
	tt.Frame()
	img := tt.Image()

	btnOn := tt.MustAccessByRole(ui.RoleToggleButton, "Pinned")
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
	bold := ui.NewSignal(true)
	italic := ui.NewSignal(true)
	underline := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Align(s.Start)).Children(func() {
			button.ToggleGroup([]button.ToggleItem{
				{ID: "b", Label: "Bold", On: bold},
				{ID: "i", Label: "Italic", On: italic},
				{ID: "u", Label: "Underline", On: underline},
			}, button.ToggleGroupOptions{
				Label: prop.Str("Formatting"),
			})
		})
	}, testkit.WithSize(420, 120), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
	tok := tt.Tokens().Peek()
	tt.Frame()
	img := tt.Image()

	bBtn := tt.MustAccessByRole(ui.RoleToggleButton, "Bold")
	iBtn := tt.MustAccessByRole(ui.RoleToggleButton, "Italic")
	uBtn := tt.MustAccessByRole(ui.RoleToggleButton, "Underline")

	wantWhite := testkit.ColorFromStyle(tok.Text.Primary)
	wantBlack := testkit.ColorFromStyle(tok.Surface.Canvas)
	wantSelected := testkit.ColorFromStyle(tok.Selection.Surface)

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
	if got := img.RGBAAt(seamX, midY); got != wantSelected {
		t.Fatalf("adjacent active ToggleGroup items painted interior seam pixel %v at (%d,%d), want seamless %v", got, seamX, midY, wantSelected)
	}

	// Only the selected face has a fill, even with the pointer and keyboard on different items.
	italic.Set(false)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.MoveTo(iBtn.Bounds.Center())
	tt.Frame()
	img = tt.Image()
	face := func(r ui.Rect) color.RGBA { return img.RGBAAt(int(r.X+6), int(r.Y+6)) }
	if !tt.Focused("Underline") {
		t.Fatal("End did not focus Underline")
	}
	if face(bBtn.Bounds) != wantSelected || face(iBtn.Bounds) != wantBlack || face(uBtn.Bounds) != wantBlack {
		t.Fatalf("selected=%v hovered=%v focused=%v", face(bBtn.Bounds), face(iBtn.Bounds), face(uBtn.Bounds))
	}
}

func TestExpandingIconButtonSelectedStaysExpanded(t *testing.T) {
	selected := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16), s.Align(s.Start)).Children(func() {
			button.ExpandingIconButton("Files", icons.FolderOpen(), button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				Selected: selected.Get,
			})
		})
	}, testkit.WithSize(360, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.Frame()

	expandedBtn := tt.MustAccessByRole(ui.RoleButton, "Files")
	if !expandedBtn.Checked {
		t.Fatalf("expected checked selected ExpandingIconButton: checked=%v", expandedBtn.Checked)
	}
	if expandedBtn.Bounds.W <= button.Compact.Height() {
		t.Fatalf("selected ExpandingIconButton did not stay expanded: width=%.1f height=%.1f", expandedBtn.Bounds.W, button.Compact.Height())
	}

	selected.Set(false)
	tt.Frame()
	collapsedBtn := tt.MustAccessByRole(ui.RoleButton, "Files")
	if collapsedBtn.Checked {
		t.Fatalf("expected unchecked ExpandingIconButton after deselection: checked=%v", collapsedBtn.Checked)
	}
	if collapsedBtn.Bounds.W >= expandedBtn.Bounds.W {
		t.Fatalf("deselected ExpandingIconButton did not collapse: collapsed=%.1f expanded=%.1f", collapsedBtn.Bounds.W, expandedBtn.Bounds.W)
	}
}
