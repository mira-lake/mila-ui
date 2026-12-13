package button_test

import (
	"bytes"
	"fmt"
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

func TestSplitButtonProgressRespectsMotionPreference(t *testing.T) {
	for _, mode := range []string{"animated", "local-reduced", "system-reduced"} {
		t.Run(mode, func(t *testing.T) {
			open := ui.NewSignal(false)
			opts := []testkit.Option{
				testkit.WithSize(300, 120),
				testkit.WithMode(theme.AppearanceDark),
			}
			if mode == "system-reduced" {
				opts = append(opts, testkit.WithReduceMotion(true))
			}
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(20)).Children(func() {
					mountSplit := func() {
						_, menu := button.SplitButton(open, "Save", button.SplitOptions{
							MenuLabel: prop.Str("Save options"),
							Button: button.Options{
								Style: button.Style{Busy: prop.True}, Progress: true,
							},
						})
						menu.Popup(func(ui.Element) {})
					}
					if mode == "local-reduced" {
						theme.WithReducedMotion(ui.NewSignal(true), mountSplit)
					} else {
						mountSplit()
					}
				})
			}, opts...)
			before := append([]byte(nil), tt.Image().Pix...)
			tt.Advance(150 * time.Millisecond)
			moved := !bytes.Equal(before, tt.Image().Pix)
			if moved != (mode == "animated") {
				t.Fatalf("progress animation=%v for %s", moved, mode)
			}
			main := tt.MustAccessNamed("Save")
			menu := tt.MustAccessNamed("Save options")
			if !main.Busy || !main.Disabled || main.Bounds.X+main.Bounds.W != menu.Bounds.X {
				t.Fatal("busy state or joined geometry lost")
			}
		})
	}
}

func TestLoadingButtonKeepsGeometryAndBlocksDuplicateActivation(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, iconOnly := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/icon=%v", mode, iconOnly), func(t *testing.T) {
				busy := ui.NewSignal(false)
				activations := 0
				tt := testkit.New(t, func() {
					button.LoadingButton("Submit", button.Options{
						Style: button.Style{Busy: busy.Get, IconOnly: iconOnly},
						Icon:  icons.Download,
					}).OnClick(func() {
						busy.Set(true)
						activations++
					})
				}, testkit.WithSize(390, 200), testkit.WithMode(mode), testkit.WithReduceMotion(true))
				before := tt.MustAccessByRole(ui.RoleButton, "Submit")
				tt.MustClick("Submit")
				after, ok := tt.AccessByRole(ui.RoleButton, "Submit")
				if !ok || !after.Busy || !after.Disabled || !busy.Peek() || activations != 1 {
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
				busy.Set(false)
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
	on := ui.NewSignal(false)
	second := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	changes := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Gap(16)).Children(func() {
			button.ToggleButton(on, "Fast", button.Options{
				Icon: icons.Zap,
			}).Disabled(disabled)
			button.ModeButton(second, [2]button.ButtonMode{
				{Label: prop.Str("Plan"), Icon: icons.Lightbulb},
				{Label: prop.Str("Build mode"), Icon: icons.Wrench, Variant: button.Primary},
			}, button.Style{}).Disabled(disabled).OnChange(func() { changes++ })
		})
	}, testkit.WithSize(390, 300), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.MustClick("Fast")
	fast := tt.MustAccessByRole(ui.RoleToggleButton, "Fast")
	if !on.Peek() || !fast.Checked {
		t.Fatal("toggle lacks persistent pressed semantics")
	}
	tt.Key(0, ui.KeySpace)
	if on.Peek() {
		t.Fatal("Space did not switch off")
	}
	tt.Key(0, ui.KeyTab)
	before := tt.MustAccessByRole(ui.RoleToggleButton, "Plan，切换到Build mode")
	tt.Key(0, ui.KeySpace)
	after, ok := tt.AccessByRole(ui.RoleToggleButton, "Build mode，切换到Plan")
	if !ok || !after.Checked || !after.Focused || !second.Peek() || changes != 1 {
		t.Fatalf("mode replacement lost native state/focus: %+v changes=%d", after, changes)
	}
	if before.Bounds.W != after.Bounds.W {
		t.Fatal("mode replacement moved neighboring content")
	}
	tt.Key(0, ui.KeySpace)
	if second.Peek() || changes != 2 {
		t.Fatal("second activation did not restore first mode")
	}
	pt := ui.Point{X: before.Bounds.X + before.Bounds.W/2, Y: before.Bounds.Y + before.Bounds.H/2}
	tt.Press(pt, 0)
	disabled.Set(true)
	tt.Release(pt)
	_ = tt.Click("Plan，切换到Build mode")
	if second.Peek() || changes != 2 {
		t.Fatal("disabled mode changed")
	}
}

func TestSplitButtonKeepsMainActionSeparateFromNativeMenu(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprint(rtl), func(t *testing.T) {
			open := ui.NewSignal(false)
			main, alternative := 0, 0
			tt := testkit.New(t, func() {
				tokens := theme.TokensOf()
				col := ui.Column().Style(s.Padding(20))
				if rtl {
					col.Direction(ui.RightToLeft)
				}
				col.Children(func() {
					action, menu := button.SplitButton(open, "Export", button.SplitOptions{
						MenuLabel: prop.Str("Export options"),
						Button:    button.Options{Icon: icons.Download},
					})
					action.OnClick(func() { main++ })
					menu.Popup(func(panel ui.Element) {
						panel.Style(s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Overlay) }))
						menu.Item().Label("JSON").Children(func() { ui.Text("JSON") }).OnClick(func() { alternative++ })
					})
				})
			}, testkit.WithSize(390, 400), testkit.WithMode(theme.AppearanceDark))
			tt.MustClick("Export")
			if main != 1 || open.Peek() || alternative != 0 {
				t.Fatal("main action opened/executed menu")
			}
			tt.MustClick("Export options")
			if !open.Peek() || main != 1 || alternative != 0 {
				t.Fatal("menu trigger executed main action")
			}
			tt.Key(0, ui.KeyEscape)
			if open.Peek() || !tt.Focused("Export options") {
				t.Fatal("Escape did not close menu and restore trigger focus")
			}
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if open.Peek() || main != 1 || alternative != 1 {
				t.Fatal("keyboard menu choice did not execute only the alternative")
			}
		})
	}
}

func TestSplitButtonKeepsJoinedFaceWithoutChangingStandaloneIcons(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			for _, variant := range []button.Variant{button.Neutral, button.Primary, button.Quiet, button.Danger} {
				t.Run(fmt.Sprintf("%s/direction=%v/variant=%v", mode, direction, variant), func(t *testing.T) {
					open := ui.NewSignal(false)
					disabled := ui.NewSignal(false)
					actions := 0
					tt := testkit.New(t, func() {
						tokens := theme.TokensOf()
						ui.Column().Style(
							s.Width(s.Fill), s.Height(s.Fill),
							s.Padding(20),
							s.Gap(16),
							s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
						).Children(func() {
							ui.Box().Disabled(disabled).Children(func() {
								action, menu := button.SplitButton(open, "Export", button.SplitOptions{
									MenuLabel: prop.Str("Export options"),
									Button: button.Options{
										Style: button.Style{Variant: variant},
										Icon:  icons.Download,
									},
								})
								action.OnClick(func() { actions++ })
								menu.Popup(func(panel ui.Element) {
									panel.Style(s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Overlay) }))
									menu.Item().Label("PDF").Children(func() { ui.Text("PDF") })
								})
							})
							button.IconButton("Standalone", icons.Download(), button.Style{}).Style(s.AlignSelf(s.Start))
						})
					}, testkit.WithSize(360, 240), testkit.WithMode(mode), testkit.WithReduceMotion(true))
					tt.SetDirection(direction)
					tt.Frame()
					checkFace := func() {
						action, aok := tt.AccessNamed("Export")
						menu, mok := tt.AccessNamed("Export options")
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
						left = tt.Image().RGBAAt(int(a.X+a.W/2), int(a.Y))
						right = tt.Image().RGBAAt(int(m.X+m.W/2), int(m.Y))
						if left != right {
							t.Fatalf("joined top border differs: main=%v menu=%v", left, right)
						}
					}
					checkFace()
					standalone := tt.MustFind("Standalone")
					rest := tt.Image().RGBAAt(int(standalone.X+4), int(standalone.Y+standalone.H/2))
					background := tt.Image().RGBAAt(2, 2)
					if rest != background {
						t.Fatal("standalone icon lost its transparent resting face")
					}
					disabled.Set(true)
					tt.Frame()
					checkFace()
					disabled.Set(false)
					tt.Frame()
					tt.MustClick("Export")
					if actions != 1 || open.Peek() {
						t.Fatal("main action incorrectly opened the menu")
					}
					tt.MustClick("Export options")
					if !open.Peek() || actions != 1 || !tt.HasText("PDF") {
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
			open := ui.NewSignal(false)
			unavailable := ui.NewSignal(false)
			var mainCalls, menuCalls int
			tt := testkit.New(t, func() {
				tokens := theme.TokensOf()
				ui.Column().Disabled(func() bool { return unavailable.Get() && mode == "ancestor" }).Children(func() {
					action, menu := button.SplitButton(open, "Export", button.SplitOptions{
						MenuLabel: prop.Str("Export options"),
						Button: button.Options{
							Style: button.Style{
								Busy: func() bool { return unavailable.Get() && mode == "busy" },
							},
						},
					})
					if mode == "disabled" {
						action.Disabled(unavailable)
						menu.Trigger.Disabled(unavailable)
					}
					action.OnClick(func() { mainCalls++ })
					menu.Popup(func(panel ui.Element) {
						panel.Style(s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Overlay) }))
						menu.Item().Label("JSON").Children(func() { ui.Text("JSON") }).OnClick(func() { menuCalls++ })
					})
				})
			}, testkit.WithSize(380, 240))
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Export") {
				t.Fatal("main action is not the first Tab stop")
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Export options") {
				t.Fatal("menu trigger is not the second Tab stop")
			}
			tt.Key(0, ui.KeyDown)
			if !open.Peek() || !tt.HasText("JSON") {
				t.Fatal("menu did not open")
			}

			unavailable.Set(true)
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			trigger, ok := tt.AccessByRole(ui.RoleMenuButton, "Export options")
			if open.Peek() || tt.HasText("JSON") || menuCalls != 0 || mainCalls != 0 || !ok || !trigger.Disabled || trigger.Expanded {
				t.Fatalf("unavailable split left an actionable menu: open=%v main=%d menu=%d trigger=%+v", open.Peek(), mainCalls, menuCalls, trigger)
			}

			unavailable.Set(false)
			tt.Frame()
			tt.MustClick("Export options")
			tt.MustClick("JSON")
			if open.Peek() || menuCalls != 1 || mainCalls != 0 {
				t.Fatalf("re-enabled split did not recover: open=%v main=%d menu=%d", open.Peek(), mainCalls, menuCalls)
			}
		})
	}
}
