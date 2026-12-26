package menu_test

import (
	"bytes"
	"fmt"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func menuColorDist(a color.RGBA, b s.Color) int {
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
			open := ui.NewSignal(true)
			swOn := ui.NewSignal(false)
			cbOn := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					menu.DropdownMenu(open, []menu.MenuGroup{{
						ID: "controls",
						Items: []menu.Entry{
							{ID: "sw", Label: "Compact view", Checked: swOn, Control: menu.ControlSwitch},
							{ID: "cb", Label: "Include draft", Checked: cbOn, Control: menu.ControlCheckbox},
						},
					}}, menu.Options{Label: prop.Str("View")})
				})
			}, testkit.WithSize(360, 260), testkit.WithMode(mode))
			tt := h.Tester
			tt.Frame()

			swBounds := menuAccess(t, tt, ui.RoleMenuItemCheckBox, "Compact view").Bounds
			cbBounds := menuAccess(t, tt, ui.RoleMenuItemCheckBox, "Include draft").Bounds
			restImg := bytes.Clone(tt.Image().Pix)

			// Click inline switch: animates smoothly across mid-flight and settles with zero pending frames.
			tt.ClickAt(ui.Point{X: swBounds.X + swBounds.W/2, Y: swBounds.Y + swBounds.H/2})
			if !swOn.Peek() {
				t.Fatal("menu inline switch click did not toggle")
			}
			tt.Advance(60 * time.Millisecond)
			midSw := bytes.Clone(tt.Image().Pix)
			tt.Advance(time.Second)
			afterSw := bytes.Clone(tt.Image().Pix)
			if bytes.Equal(midSw, restImg) || bytes.Equal(midSw, afterSw) {
				t.Fatalf("mode %s menu inline switch did not animate through mid-flight", mode)
			}
			if tt.FrameRequested() || tt.Animating() {
				t.Fatalf("mode %s menu inline switch did not settle cleanly", mode)
			}

			// Click inline checkbox: verify checkmark stroke traces progressively inside the 16x16 box.
			tt.ClickAt(ui.Point{X: cbBounds.X + cbBounds.W/2, Y: cbBounds.Y + cbBounds.H/2})
			if !cbOn.Peek() {
				t.Fatal("menu inline checkbox click did not toggle")
			}
			tt.Advance(35 * time.Millisecond)
			earlyCbImg := tt.Image()
			tt.Advance(time.Second)
			settledCbImg := tt.Image()
			if tt.FrameRequested() || tt.Animating() {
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
			tt.ClickAt(ui.Point{X: swBounds.X + swBounds.W/2, Y: swBounds.Y + swBounds.H/2})
			tt.ClickAt(ui.Point{X: cbBounds.X + cbBounds.W/2, Y: cbBounds.Y + cbBounds.H/2})
			if swOn.Peek() || cbOn.Peek() || tt.FrameRequested() || tt.Animating() {
				t.Fatalf("mode %s reduced motion left sw=%v cb=%v frame=%v anim=%v", mode, swOn.Peek(), cbOn.Peek(), tt.FrameRequested(), tt.Animating())
			}
		})
	}
}

func TestDropdownMenuOptionsReduceMotionPropagatesToTriggerAndInlineControls(t *testing.T) {
	t.Run("trigger-motion-propagation", func(t *testing.T) {
		open := ui.NewSignal(false)
		reduceMotion := ui.NewSignal(false)
		angle := ui.NewSignal[float32](0)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				theme.WithReducedMotion(reduceMotion, func() {
					menu.DropdownMenu(open, []menu.MenuGroup{{
						ID:    "actions",
						Items: []menu.Entry{{ID: "run", Label: "Run"}},
					}}, menu.Options{
						Label:   prop.Str("Actions"),
						Trigger: button.Options{Icon: icons.ChevronDown, IconAngle: angle.Get},
					})
				})
			})
		}, testkit.WithSize(240, 120))
		tt := h.Tester
		tt.Frame()

		// With scoped ReduceMotion=false, trigger icon rotation animates.
		angle.Set(180)
		tt.Frame()
		if !tt.FrameRequested() && !tt.Animating() {
			t.Fatal("expected trigger button motion when ReduceMotion=false")
		}
		tt.Advance(time.Second)

		// With scoped ReduceMotion=true (and OS ReduceMotion still false),
		// trigger button inherits true and snaps immediately.
		reduceMotion.Set(true)
		angle.Set(0)
		tt.Frame()
		if tt.FrameRequested() || tt.Animating() {
			t.Fatal("scoped ReduceMotion=true did not propagate to trigger button motion")
		}
	})

	for _, tc := range []struct {
		name     string
		identity *menu.MenuIdentity
	}{
		{name: "standard-trigger"},
		{name: "identity-trigger", identity: &menu.MenuIdentity{Name: "Workspace", Detail: "Active"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			swOn := ui.NewSignal(false)
			cbOn := ui.NewSignal(false)
			reduceMotion := ui.NewSignal(false)
			var trigID func() *menu.MenuIdentity
			if tc.identity != nil {
				id := tc.identity
				trigID = func() *menu.MenuIdentity { return id }
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					theme.WithReducedMotion(reduceMotion, func() {
						menu.DropdownMenu(open, []menu.MenuGroup{{
							ID: "controls",
							Items: []menu.Entry{
								{ID: "sw", Label: "Compact view", Checked: swOn, Control: menu.ControlSwitch},
								{ID: "cb", Label: "Include draft", Checked: cbOn, Control: menu.ControlCheckbox},
							},
						}}, menu.Options{
							Label:           prop.Str("View"),
							TriggerIdentity: trigID,
						})
					})
				})
			}, testkit.WithSize(360, 260))
			tt := h.Tester
			tt.Frame()

			swBounds := menuAccess(t, tt, ui.RoleMenuItemCheckBox, "Compact view").Bounds
			cbBounds := menuAccess(t, tt, ui.RoleMenuItemCheckBox, "Include draft").Bounds

			// With Options.ReduceMotion false, toggling inline controls animates.
			tt.ClickAt(ui.Point{X: swBounds.X + swBounds.W/2, Y: swBounds.Y + swBounds.H/2})
			if !swOn.Peek() || (!tt.FrameRequested() && !tt.Animating()) {
				t.Fatalf("%s: expected inline switch animation when Options.ReduceMotion=false (sw=%v frame=%v anim=%v)", tc.name, swOn.Peek(), tt.FrameRequested(), tt.Animating())
			}
			tt.Advance(time.Second)

			// With Options.ReduceMotion true (and OS ReduceMotion still false),
			// both inline controls snap immediately with zero pending frames.
			reduceMotion.Set(true)
			tt.Frame()
			tt.ClickAt(ui.Point{X: swBounds.X + swBounds.W/2, Y: swBounds.Y + swBounds.H/2})
			tt.ClickAt(ui.Point{X: cbBounds.X + cbBounds.W/2, Y: cbBounds.Y + cbBounds.H/2})
			if swOn.Peek() || !cbOn.Peek() || tt.FrameRequested() || tt.Animating() {
				t.Fatalf("%s: Options.ReduceMotion=true left sw=%v cb=%v frame=%v anim=%v", tc.name, swOn.Peek(), cbOn.Peek(), tt.FrameRequested(), tt.Animating())
			}
		})
	}
}

func TestMenuCheckboxRefreshZeroAllocs(t *testing.T) {
	open := ui.NewSignal(true)
	checked := ui.NewSignal(false)
	h := testkit.New(t, func() {
		menu.DropdownMenu(open, []menu.MenuGroup{{Items: []menu.Entry{
			{ID: "draft", Label: "Draft", Checked: checked, Control: menu.ControlCheckbox},
		}}}, menu.Options{Label: prop.Str("View")})
	}, testkit.WithSize(360, 260))
	testkit.Settle(t, h, 120)
	menuAccess(t, h.Tester, ui.RoleMenuItemCheckBox, "Draft")
	if n := testing.AllocsPerRun(32, func() {
		checked.Notify()
		h.Frame()
	}); n != 0 {
		t.Fatalf("unchanged checkbox refresh allocated %v times per frame", n)
	}
}
