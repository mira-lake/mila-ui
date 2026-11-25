package button_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	menuui "github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSplitButtonProgressRespectsMotionPreference(t *testing.T) {
	for _, mode := range []string{"animated", "local-reduced", "system-reduced"} {
		t.Run(mode, func(t *testing.T) {
			open := false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Padding(20).Children(func() {
					_, menu := button.SplitButton(c, &open, "Save", "Save options", button.Options{
						Style: button.Style{Busy: true, ReduceMotion: mode == "local-reduced"}, Progress: true,
					})
					menu.Popup(func(ui.Element) {})
				})
			}, 300, 120)
			if mode == "system-reduced" {
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			}
			before := append([]byte(nil), tt.Image().Pix...)
			tt.Advance(150 * time.Millisecond)
			moved := !bytes.Equal(before, tt.Image().Pix)
			if moved != (mode == "animated") {
				t.Fatalf("progress animation=%v for %s", moved, mode)
			}
			main, _ := tt.Access("Save")
			menu, _ := tt.Access("Save options")
			if !main.Busy || !main.Disabled || main.Bounds.X+main.Bounds.W != menu.Bounds.X {
				t.Fatal("busy state or joined geometry lost")
			}
		})
	}
}

func TestLoadingButtonKeepsGeometryAndBlocksDuplicateActivation(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, iconOnly := range []bool{false, true} {
			t.Run(fmt.Sprintf("dark=%v/icon=%v", dark, iconOnly), func(t *testing.T) {
				busy, activations := false, 0
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					c.Key("submit")
					button.LoadingButton(c, "Submit", button.Options{Style: button.Style{Busy: busy, IconOnly: iconOnly, ReduceMotion: true}, Icon: icons.Download()}).
						OnClick(func() { busy = true; activations++ })
				}, 390, 200)
				before, _ := tt.AccessByRole(ui.RoleButton, "Submit")
				if err := tt.Click("Submit"); err != nil {
					t.Fatal(err)
				}
				after, ok := tt.AccessByRole(ui.RoleButton, "Submit")
				if !ok || !after.Busy || !after.Disabled || !busy || activations != 1 {
					t.Fatal("busy state not exposed or applied")
				}
				if before.Bounds.W != after.Bounds.W || before.Bounds.H != after.Bounds.H {
					t.Fatalf("loading changed geometry: %v -> %v", before.Bounds, after.Bounds)
				}
				_ = tt.Click("Submit")
				tt.Key(0, ui.KeySpace)
				if activations != 1 {
					t.Fatal("busy button dispatched again")
				}
				busy = false
				tt.Frame()
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyEnter)
				if activations != 2 {
					t.Fatal("button did not recover after host cleared busy")
				}
			})
		}
	}
}

func TestButtonToggleAndInPlaceModePreserveNativeStateAndFocus(t *testing.T) {
	on, second, disabled := false, false, false
	var mode ui.Handle
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Gap(16).Children(func() {
			c.Key("fast")
			button.ToggleButton(c, &on, "Fast", button.Options{Icon: icons.Zap(), Style: button.Style{Disabled: disabled, ReduceMotion: true}})
			c.Key("mode")
			button.ModeButton(c, &second,
				button.ButtonMode{Label: "Plan", Icon: icons.Lightbulb()},
				button.ButtonMode{Label: "Build mode", Icon: icons.Wrench(), Variant: button.Primary},
				button.Style{Disabled: disabled, ReduceMotion: true},
			).Bind(&mode).OnChange(func() { changes++ })
		})
	}, 390, 300)
	if err := tt.Click("Fast"); err != nil {
		t.Fatal(err)
	}
	fast, _ := tt.AccessByRole(ui.RoleToggleButton, "Fast")
	if !on || !fast.Checked {
		t.Fatal("toggle lacks persistent pressed semantics")
	}
	tt.Key(0, ui.KeySpace)
	if on {
		t.Fatal("Space did not switch off")
	}
	tt.Key(0, ui.KeyTab)
	before, _ := tt.AccessByRole(ui.RoleToggleButton, "Plan，切换到Build mode")
	tt.Key(0, ui.KeySpace)
	after, ok := tt.AccessByRole(ui.RoleToggleButton, "Build mode，切换到Plan")
	if !ok || !after.Checked || !after.Focused || !second || changes != 1 {
		t.Fatalf("mode replacement lost native state/focus: %+v changes=%d", after, changes)
	}
	if before.Bounds.W != after.Bounds.W {
		t.Fatal("mode replacement moved neighboring content")
	}
	tt.Key(0, ui.KeySpace)
	if second || changes != 2 {
		t.Fatal("second activation did not restore first mode")
	}
	x, y := before.Bounds.X+before.Bounds.W/2, before.Bounds.Y+before.Bounds.H/2
	tt.Press(x, y)
	disabled = true
	tt.Release(x, y)
	_ = tt.Click("Plan，切换到Build mode")
	if second || changes != 2 {
		t.Fatal("disabled mode changed")
	}
}

func TestSplitButtonKeepsMainActionSeparateFromNativeMenu(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprint(rtl), func(t *testing.T) {
			open, main, alternative := false, 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				direction := ui.LeftToRight
				if rtl {
					direction = ui.RightToLeft
				}
				ui.Column(c).Direction(direction).Padding(20).Children(func() {
					c.Key("export")
					action, menu := button.SplitButton(c, &open, "Export", "Export options", button.Options{Icon: icons.Download()})
					action.OnClick(func() { main++ })
					menu.Popup(func(panel ui.Element) {
						menuui.StyleMenuPanel(c, panel)
						menuui.StyleMenuItem(c, menu.Item()).Label("JSON").Children(func() { ui.Text(c, "JSON") }).OnClick(func() { alternative++ })
					})
				})
			}, 390, 400)
			if err := tt.Click("Export"); err != nil {
				t.Fatal(err)
			}
			if main != 1 || open || alternative != 0 {
				t.Fatal("main action opened/executed menu")
			}
			if err := tt.Click("Export options"); err != nil {
				t.Fatal(err)
			}
			if !open || main != 1 || alternative != 0 {
				t.Fatal("menu trigger executed main action")
			}
			tt.Key(0, ui.KeyEscape)
			if open || !tt.Focused("Export options") {
				t.Fatal("Escape did not close menu and restore trigger focus")
			}
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if open || main != 1 || alternative != 1 {
				t.Fatal("keyboard menu choice did not execute only the alternative")
			}
		})
	}
}

func TestSplitButtonKeepsJoinedFaceWithoutChangingStandaloneIcons(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			for _, variant := range []button.Variant{button.Neutral, button.Primary, button.Quiet, button.Danger} {
				t.Run(fmt.Sprintf("dark=%v/direction=%v/variant=%v", dark, direction, variant), func(t *testing.T) {
					open, disabled := false, false
					actions := 0
					var bg ui.Color
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(dark))
						bg = c.Theme().Background
						ui.Column(c).Fill().Background(bg).Padding(20).Gap(16).Children(func() {
							c.Key("split")
							action, menu := button.SplitButton(c, &open, "Export", "Export options", button.Options{Style: button.Style{Variant: variant, Disabled: disabled, ReduceMotion: true}, Icon: icons.Download()})
							action.OnClick(func() { actions++ })
							menu.Popup(func(panel ui.Element) {
								menuui.StyleMenuPanel(c, panel)
								menu.Item().Label("PDF").Children(func() { ui.Text(c, "PDF") })
							})
							c.Key("standalone")
							button.IconButton(c, "Standalone", icons.Download(), button.Style{ReduceMotion: true}).AlignSelf(ui.Start)
						})
					}, 360, 240)
					tt.SetDirection(direction)
					checkFace := func() {
						action, aok := tt.Access("Export")
						menu, mok := tt.Access("Export options")
						if !aok || !mok {
							t.Fatal("split targets missing")
						}
						a, m := action.Bounds, menu.Bounds
						if a.H != m.H || (direction == ui.LeftToRight && a.X+a.W != m.X) || (direction == ui.RightToLeft && m.X+m.W != a.X) {
							t.Fatalf("split seam moved: %v %v", a, m)
						}
						ax, mx := a.X+a.W-7, m.X+6
						if direction == ui.RightToLeft {
							ax, mx = a.X+6, m.X+m.W-7
						}
						y := int(a.Y + a.H/2)
						left := tt.Image().RGBAAt(int(ax), y)
						right := tt.Image().RGBAAt(int(mx), y)
						if left != right {
							t.Fatalf("joined faces differ: main=%v menu=%v", left, right)
						}
						// The top edge on each half must continue across the whole control.
						left = tt.Image().RGBAAt(int(a.X+a.W/2), int(a.Y))
						right = tt.Image().RGBAAt(int(m.X+m.W/2), int(m.Y))
						if left != right {
							t.Fatalf("joined top border differs: main=%v menu=%v", left, right)
						}
					}
					checkFace()
					standalone, _ := tt.Find("Standalone")
					rest := tt.Image().RGBAAt(int(standalone.X+4), int(standalone.Y+standalone.H/2))
					background := tt.Image().RGBAAt(2, 2)
					if rest != background {
						t.Fatal("standalone icon lost its transparent resting face")
					}
					disabled = true
					tt.Frame()
					checkFace()
					disabled = false
					tt.Frame()
					if err := tt.Click("Export"); err != nil {
						t.Fatal(err)
					}
					if actions != 1 || open {
						t.Fatal("main action incorrectly opened the menu")
					}
					if err := tt.Click("Export options"); err != nil {
						t.Fatal(err)
					}
					if !open || actions != 1 || !tt.HasText("PDF") {
						t.Fatal("menu trigger no longer opens independently")
					}
				})
			}
		}
	}
}

func TestSplitButtonAvailabilityClosesOpenMenuBeforeDispatch(t *testing.T) {
	for _, mode := range []string{"busy", "disabled", "ancestor"} {
		t.Run(mode, func(t *testing.T) {
			var open, unavailable bool
			var mainCalls, menuCalls int
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Disabled(unavailable && mode == "ancestor").Children(func() {
					action, menu := button.SplitButton(c, &open, "Export", "Export options", button.Options{
						Style: button.Style{
							Busy: unavailable && mode == "busy", Disabled: unavailable && mode == "disabled",
						},
					})
					action.OnClick(func() { mainCalls++ })
					menu.Popup(func(panel ui.Element) {
						menuui.StyleMenuPanel(c, panel)
						menu.Item().Label("JSON").Children(func() { ui.Text(c, "JSON") }).OnClick(func() { menuCalls++ })
					})
				})
			}, 380, 240)
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Export") {
				t.Fatal("main action is not the first Tab stop")
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Export options") {
				t.Fatal("menu trigger is not the second Tab stop")
			}
			tt.Key(0, ui.KeyDown)
			if !open || !tt.HasText("JSON") {
				t.Fatal("menu did not open")
			}

			unavailable = true
			tt.Key(0, ui.KeyEnter)
			trigger, ok := tt.AccessByRole(ui.RoleMenuButton, "Export options")
			if open || tt.HasText("JSON") || menuCalls != 0 || mainCalls != 0 || !ok || !trigger.Disabled || trigger.Expanded {
				t.Fatalf("unavailable split left an actionable menu: open=%v main=%d menu=%d trigger=%+v", open, mainCalls, menuCalls, trigger)
			}

			unavailable = false
			tt.Frame()
			if err := tt.Click("Export options"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("JSON"); err != nil {
				t.Fatal(err)
			}
			if open || menuCalls != 1 || mainCalls != 0 {
				t.Fatalf("re-enabled split did not recover: open=%v main=%d menu=%d", open, mainCalls, menuCalls)
			}
		})
	}
}
