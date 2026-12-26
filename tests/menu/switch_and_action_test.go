package menu_test

import (
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMenuInlineSwitchThumbCenteredAndOLEDContrast(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, reduceMotion := range []bool{true, false} {
			name := string(mode) + "/animated"
			if reduceMotion {
				name = string(mode) + "/reduced"
			}
			t.Run(name, func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
				tok := app.Tokens()
				open := ui.NewSignal(true)
				offVal := ui.NewSignal(false)
				onVal := ui.NewSignal(true)
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
						menu.DropdownMenu(open, []menu.MenuGroup{{
							ID: "switches",
							Items: []menu.Entry{
								{ID: "off", Label: "Quiet mode", Checked: offVal, Control: menu.ControlSwitch},
								{ID: "on", Label: "Live sync", Checked: onVal, Control: menu.ControlSwitch},
							},
						}}, menu.Options{
							Label: prop.Str("Settings"),
						})
					})
				}, testkit.WithSize(420, 320), testkit.WithMode(mode), testkit.WithReduceMotion(reduceMotion))
				tt := h.Tester
				tt.Frame()
				if !reduceMotion {
					// Toggle both switches back and forth and let the transition settle.
					if err := tt.Click("Quiet mode"); err != nil {
						t.Fatal(err)
					}
					if err := tt.Click("Quiet mode"); err != nil {
						t.Fatal(err)
					}
					if err := tt.Click("Live sync"); err != nil {
						t.Fatal(err)
					}
					if err := tt.Click("Live sync"); err != nil {
						t.Fatal(err)
					}
					tt.MoveTo(ui.Point{X: 400, Y: 300})
					tt.Advance(600 * time.Millisecond)
				}
				img := tt.Image()

				offItem, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Quiet mode")
				if !ok {
					t.Fatal("missing Quiet mode switch row")
				}
				onItem, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Live sync")
				if !ok {
					t.Fatal("missing Live sync switch row")
				}

				// Measure vertical bounds of the painted thumb inside the 17px track on the trailing side.
				measureThumbCenter := func(row ui.Rect, thumbColor color.RGBA) (minY, maxY int) {
					minY, maxY = 1<<30, -1
					// Switch track sits in the trailing 40px of the row, vertically centered (height 17).
					x0 := int(row.X + row.W - 40)
					x1 := int(row.X + row.W - 10)
					y0 := int(row.Y + (row.H-17)/2)
					y1 := int(row.Y + (row.H+17)/2)
					for y := y0; y <= y1; y++ {
						for x := x0; x < x1; x++ {
							if img.RGBAAt(x, y) == thumbColor {
								if y < minY {
									minY = y
								}
								if y > maxY {
									maxY = y
								}
							}
						}
					}
					return minY, maxY
				}

				var offThumb, onThumb color.RGBA
				if mode == theme.AppearanceBlack {
					offThumb = color.RGBA{R: tok.Text.Muted.R, G: tok.Text.Muted.G, B: tok.Text.Muted.B, A: 255}
					onThumb = color.RGBA{R: tok.Border.Hairline.R, G: tok.Border.Hairline.G, B: tok.Border.Hairline.B, A: 255}
				} else {
					offThumb = color.RGBA{R: tok.Border.Control.R, G: tok.Border.Control.G, B: tok.Border.Control.B, A: 255}
					onThumb = color.RGBA{R: tok.Action.OnPrimary.R, G: tok.Action.OnPrimary.G, B: tok.Action.OnPrimary.B, A: 255}
				}

				offMinY, offMaxY := measureThumbCenter(offItem.Bounds, offThumb)
				onMinY, onMaxY := measureThumbCenter(onItem.Bounds, onThumb)
				if offMaxY < offMinY {
					t.Fatalf("off switch thumb (%v) not found in row %+v", offThumb, offItem.Bounds)
				}
				if onMaxY < onMinY {
					t.Fatalf("on switch thumb (%v) not found in row %+v", onThumb, onItem.Bounds)
				}

				offCenterOffset := (float64(offMinY+offMaxY)/2 - float64(offItem.Bounds.Y)) - float64(offItem.Bounds.H)/2
				onCenterOffset := (float64(onMinY+onMaxY)/2 - float64(onItem.Bounds.Y)) - float64(onItem.Bounds.H)/2
				if math.Abs(offCenterOffset) > 1.0 {
					t.Fatalf("off thumb not vertically centered in row: offOffset=%.2f ([%d..%d]) row=%+v", offCenterOffset, offMinY, offMaxY, offItem.Bounds)
				}
				if math.Abs(onCenterOffset) > 1.0 {
					t.Fatalf("on thumb not vertically centered in row: onOffset=%.2f ([%d..%d]) row=%+v", onCenterOffset, onMinY, onMaxY, onItem.Bounds)
				}
				if math.Abs(offCenterOffset-onCenterOffset) > 1.0 {
					t.Fatalf("off thumb shifted vertically vs on thumb: offOffset=%.2f ([%d..%d]) onOffset=%.2f ([%d..%d])",
						offCenterOffset, offMinY, offMaxY, onCenterOffset, onMinY, onMaxY)
				}

				if mode == theme.AppearanceBlack {
					// OLED ON track uses tok.Selection.ControlFill with dark charcoal thumb,
					// and OFF track uses the recessed tok.Surface.Hover well.
					wantOnTrack := color.RGBA{R: tok.Selection.ControlFill.R, G: tok.Selection.ControlFill.G, B: tok.Selection.ControlFill.B, A: 255}
					wantOffTrack := color.RGBA{R: tok.Surface.Hover.R, G: tok.Surface.Hover.G, B: tok.Surface.Hover.B, A: 255}
					hasColor := func(row ui.Rect, want color.RGBA) bool {
						for y := int(row.Y); y < int(row.Y+row.H); y++ {
							for x := int(row.X + row.W - 44); x < int(row.X+row.W-8); x++ {
								if img.RGBAAt(x, y) == want {
									return true
								}
							}
						}
						return false
					}
					if !hasColor(onItem.Bounds, wantOnTrack) {
						t.Fatalf("OLED menu inline switch ON track did not paint %v", wantOnTrack)
					}
					if !hasColor(offItem.Bounds, wantOffTrack) {
						t.Fatalf("OLED menu inline switch OFF track did not paint %v", wantOffTrack)
					}
					if reduceMotion {
						// Hovering an OLED menu row raises its backing to Surface.Hover;
						// the ON switch thumb must stay identical to its resting color.
						row := onItem.Bounds
						hoverFill := color.RGBA{R: tok.Surface.Hover.R, G: tok.Surface.Hover.G, B: tok.Surface.Hover.B, A: 255}
						restCenter := img.RGBAAt(int(row.X+row.W-10-9), int(row.Y+row.H/2))
						if restCenter != onThumb {
							t.Fatalf("OLED resting ON switch thumb center = %v, want %v", restCenter, onThumb)
						}
						tt.MoveTo(ui.Point{X: row.X + 24, Y: row.Y + row.H/2})
						tt.Frame()
						hoverImg := tt.Image()
						if gotBg := hoverImg.RGBAAt(int(row.X+4), int(row.Y+4)); gotBg != hoverFill {
							t.Fatalf("OLED hovered menu row background = %v, want %v", gotBg, hoverFill)
						}
						hoverCenter := hoverImg.RGBAAt(int(row.X+row.W-10-9), int(row.Y+row.H/2))
						if hoverCenter != restCenter {
							t.Fatalf("OLED hovered ON switch thumb center = %v, want resting color %v", hoverCenter, restCenter)
						}
					}
				}
			})
		}
	}
}

func TestActionMenuCollapsesEmptyLeadingIconGutter(t *testing.T) {
	openMenu := func(withIcon bool) float32 {
		t.Helper()
		var st menu.ActionMenuState
		actions := []menu.ActionItem{
			{ID: "pin", Label: "Pin item"},
			{ID: "rename", Label: "Rename item"},
		}
		if withIcon {
			actions[0].Icon = icons.Pin()
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
				row := ui.Row().TabStop(true).Label("Target")
				row.Children(func() {
					ui.Text("Target")
					menu.ActionMenu(&st, menu.ActionMenuOptions{
						ObjectID:     prop.Str("item-1"),
						Title:        prop.Str("Target"),
						TriggerLabel: prop.Str("Actions"),
						Actions:      func() []menu.ActionItem { return actions },
					}, row)
				})
			})
		}, testkit.WithSize(420, 360), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester
		if err := tt.Click("Actions"); err != nil {
			t.Fatal(err)
		}
		item, ok := tt.AccessByRole(ui.RoleMenuItem, "Rename item")
		if !ok {
			t.Fatal("missing Rename item row")
		}
		// Find the first painted text ink pixel in the un-iconed Rename item row.
		img := tt.Image()
		bg := img.RGBAAt(int(item.Bounds.X+2), int(item.Bounds.Y+2))
		for x := int(item.Bounds.X + 4); x < int(item.Bounds.X+item.Bounds.W-4); x++ {
			for y := int(item.Bounds.Y + 4); y < int(item.Bounds.Y+item.Bounds.H-4); y++ {
				if img.RGBAAt(x, y) != bg {
					return float32(x) - item.Bounds.X
				}
			}
		}
		t.Fatal("no painted label ink in Rename item row")
		return 0
	}

	plainX := openMenu(false)
	iconedX := openMenu(true)
	if iconedX-plainX < 16 {
		t.Fatalf("text-only action menu kept empty leading icon gutter: plainDx=%.1f iconedDx=%.1f", plainX, iconedX)
	}
}
