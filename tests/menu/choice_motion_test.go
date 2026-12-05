package menu_test

import (
	"bytes"
	"fmt"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func menuColorDist(a color.RGBA, b ui.Color) int {
	abs := func(v int) int {
		if v < 0 {
			return -v
		}
		return v
	}
	return abs(int(a.R)-int(b.R)) + abs(int(a.G)-int(b.G)) + abs(int(a.B)-int(b.B))
}

func TestMenuInlineControlsUseSharedSpringMotionAndRespectReduceMotion(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			open := true
			swOn := false
			cbOn := false
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(16).Children(func() {
					menu.DropdownMenu(c, &open, []menu.MenuGroup{{
						ID: "controls",
						Items: []menu.Entry{
							{ID: "sw", Label: "Compact view", Checked: &swOn, Control: menu.MenuControlSwitch},
							{ID: "cb", Label: "Include draft", Checked: &cbOn, Control: menu.MenuControlCheckbox},
						},
					}}, menu.Options{Label: "View"})
				})
			}, 360, 260)
			tt.Frame()

			swBounds := menuAccess(t, tt, ui.RoleMenuItemCheckBox, "Compact view").Bounds
			cbBounds := menuAccess(t, tt, ui.RoleMenuItemCheckBox, "Include draft").Bounds
			restImg := bytes.Clone(tt.Image().Pix)

			// Click inline switch: animates smoothly across mid-flight and settles with zero pending frames.
			tt.ClickAt(swBounds.X+swBounds.W/2, swBounds.Y+swBounds.H/2)
			if !swOn {
				t.Fatal("menu inline switch click did not toggle")
			}
			tt.Advance(60 * time.Millisecond)
			midSw := bytes.Clone(tt.Image().Pix)
			tt.Advance(time.Second)
			afterSw := bytes.Clone(tt.Image().Pix)
			if bytes.Equal(midSw, restImg) || bytes.Equal(midSw, afterSw) {
				t.Fatalf("mode %s menu inline switch did not animate through mid-flight", mode)
			}
			if tt.FramePending() {
				t.Fatalf("mode %s menu inline switch did not settle cleanly", mode)
			}

			// Click inline checkbox: verify checkmark stroke traces progressively inside the 16x16 box.
			tt.ClickAt(cbBounds.X+cbBounds.W/2, cbBounds.Y+cbBounds.H/2)
			if !cbOn {
				t.Fatal("menu inline checkbox click did not toggle")
			}
			tt.Advance(35 * time.Millisecond)
			earlyCbImg := tt.Image()
			tt.Advance(time.Second)
			settledCbImg := tt.Image()
			if tt.FramePending() {
				t.Fatalf("mode %s menu inline checkbox did not settle cleanly", mode)
			}
			// Inline 16x16 box sits in the 16x16 leading slot after 10 DIP horizontal item padding.
			boxX := cbBounds.X + 10
			boxY := cbBounds.Y + (cbBounds.H-16)/2
			markInk := tok.Action.OnPrimary
			if mode == theme.AppearanceBlack {
				markInk = tok.Surface.Canvas
			}
			minPatchDist := func(img interface{ RGBAAt(x, y int) color.RGBA }, cx, cy int) int {
				best := 999
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						if d := menuColorDist(img.RGBAAt(cx+dx, cy+dy), markInk); d < best {
							best = d
						}
					}
				}
				return best
			}
			vx, vy := int(boxX+16*0.42+0.5), int(boxY+16*0.68+0.5)
			tx, ty := int(boxX+16*0.72+0.5), int(boxY+16*0.37+0.5)
			earlyTip := minPatchDist(earlyCbImg, tx, ty)
			settledTip := minPatchDist(settledCbImg, tx, ty)
			settledVertex := minPatchDist(settledCbImg, vx, vy)
			if earlyTip <= settledTip+80 {
				t.Fatalf("mode %s menu inline checkmark tip painted immediately instead of tracing progressively: earlyDist=%d settledDist=%d",
					mode, earlyTip, settledTip)
			}
			if settledVertex > 45 || settledTip > 45 {
				t.Fatalf("mode %s menu inline settled checkmark missing mark ink: vertexDist=%d tipDist=%d",
					mode, settledVertex, settledTip)
			}

			// ReduceMotion snaps both inline controls immediately with zero pending frames.
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.ClickAt(swBounds.X+swBounds.W/2, swBounds.Y+swBounds.H/2)
			tt.ClickAt(cbBounds.X+cbBounds.W/2, cbBounds.Y+cbBounds.H/2)
			if swOn || cbOn || tt.FramePending() {
				t.Fatalf("mode %s reduced motion left sw=%v cb=%v pending=%v", mode, swOn, cbOn, tt.FramePending())
			}
		})
	}
}
