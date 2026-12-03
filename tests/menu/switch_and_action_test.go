package menu_test

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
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
				open := true
				offVal := false
				onVal := true
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, app)
					ui.Column(c).Fill().Padding(16).Children(func() {
						menu.DropdownMenu(c, &open, []menu.MenuGroup{{
							ID: "switches",
							Items: []menu.Entry{
								{ID: "off", Label: "Quiet mode", Checked: &offVal, Control: menu.MenuControlSwitch},
								{ID: "on", Label: "Live sync", Checked: &onVal, Control: menu.MenuControlSwitch},
							},
						}}, menu.Options{
							Label: "Settings",
						})
					})
				}, 420, 320)
				tt.SetPreferences(ui.Preferences{ReduceMotion: reduceMotion})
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
					tt.Move(400, 300)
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
					// Switch track sits in the trailing 48px of the row.
					x0 := int(row.X + row.W - 44)
					x1 := int(row.X + row.W - 8)
					for y := int(row.Y); y < int(row.Y+row.H); y++ {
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
					onThumb = color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
				} else {
					offThumb = color.RGBA{R: tok.Surface.Overlay.R, G: tok.Surface.Overlay.G, B: tok.Surface.Overlay.B, A: 255}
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
					// OLED ON track must use pure-white minimalist fill (tok.Text.Primary) with pure-black thumb.
					wantTrack := color.RGBA{R: tok.Text.Primary.R, G: tok.Text.Primary.G, B: tok.Text.Primary.B, A: 255}
					foundWhiteTrack := false
					for y := int(onItem.Bounds.Y); y < int(onItem.Bounds.Y+onItem.Bounds.H); y++ {
						for x := int(onItem.Bounds.X + onItem.Bounds.W - 44); x < int(onItem.Bounds.X+onItem.Bounds.W-8); x++ {
							if img.RGBAAt(x, y) == wantTrack {
								foundWhiteTrack = true
								break
							}
						}
						if foundWhiteTrack {
							break
						}
					}
					if !foundWhiteTrack {
						t.Fatalf("OLED menu inline switch ON track did not paint %v", wantTrack)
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
			actions[0].Icon = func(c *ui.Context) { ui.Icon(c, icons.Pin()).Size(16, 16) }
		}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Padding(20).Children(func() {
				row := ui.Row(c).Focusable().Label("Target")
				row.Children(func() {
					ui.Text(c, "Target")
					menu.ActionMenu(c, &st, menu.ActionMenuOptions{
						ObjectID:     "item-1",
						Title:        "Target",
						TriggerLabel: "Actions",
						Actions:      actions,
					}, row)
				})
			})
		}, 420, 360)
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
