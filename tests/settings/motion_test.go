package settings_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDisclosureRowLocalReduceMotion(t *testing.T) {
	var open bool
	tt := ui.NewTester(func(c *ui.Context) {
		settings.DisclosureRow(c, &open, settings.DisclosureRowOptions{Title: "Advanced", ReduceMotion: true}, func() {
			ui.Text(c, "Details")
		})
	}, 320, 200)
	tt.Key(0, ui.KeyTab)
	for _, want := range []bool{true, false} {
		tt.Key(0, ui.KeySpace)
		if open != want || tt.HasText("Details") != want || tt.FramePending() {
			t.Fatalf("toggle to %t: open=%t visible=%t pending=%t", want, open, tt.HasText("Details"), tt.FramePending())
		}
	}
}

func TestDisclosureRowScaledOpeningHeight(t *testing.T) {
	var open bool
	var heights [2]float32
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Padding(60).Gap(80).AlignItems(ui.Start).Children(func() {
			for i, scale := range []float32{1, 1.5} {
				ui.Column(c.Key(i)).Width(200).Scale(scale, scale).Children(func() {
					row := settings.DisclosureRow(c, &open, settings.DisclosureRowOptions{Title: "Options"}, func() {
						ui.Box(c).FillWidth().Height(120)
					})
					heights[i] = row.LayoutBounds().H
				})
			}
		})
	}, 640, 400)
	tt.Frame()
	closed := heights[0]
	open = true
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	mid := heights[0]
	assertNear(t, "mid-opening layout height under scale", heights[1], mid)
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	assertNear(t, "expanded layout height under scale", heights[1], heights[0])
	if mid <= closed || mid >= heights[0] || heights[0]-closed < 120 || tt.FramePending() {
		t.Fatalf("opening heights %.1f -> %.1f -> %.1f, pending=%t", closed, mid, heights[0], tt.FramePending())
	}
}

type motionHost struct {
	disabled, lateDisabled bool
	top                    float32
}

func (h *motionHost) build(c *ui.Context, content func()) {
	parent := ui.Column(c).Absolute().Top(h.top).Width(340).Disabled(h.disabled).DimDisabled(false).Children(content)
	if h.lateDisabled {
		parent.Disabled(true)
	}
}

func (h *motionHost) set(tt *ui.Tester, guard string, on bool) {
	switch guard {
	case "inactive":
		tt.SetWindowActive(!on)
	case "hidden":
		tt.SetWindowHidden(on)
	case "disabled":
		h.disabled = on
	case "late disabled":
		h.lateDisabled = on
	case "offscreen":
		h.top = 0
		if on {
			h.top = 400
		}
	}
	tt.Frame()
}

func TestDisclosureRowStopsInFlight(t *testing.T) {
	for _, guard := range []string{"inactive", "hidden", "disabled", "late disabled", "offscreen"} {
		t.Run(guard, func(t *testing.T) {
			var host motionHost
			var open bool
			var height float32
			tt := ui.NewTester(func(c *ui.Context) {
				host.build(c, func() {
					row := settings.DisclosureRow(c, &open, settings.DisclosureRowOptions{Title: "Options"}, func() {
						ui.Box(c).FillWidth().Height(100)
					})
					height = row.LayoutBounds().H
				})
			}, 360, 240)
			tt.Frame()
			closed := height
			open = true
			tt.Frame()
			tt.Advance(50 * time.Millisecond)
			if !tt.FramePending() {
				t.Fatal("visible disclosure did not begin animating")
			}
			host.set(tt, guard, true)
			if tt.FramePending() {
				t.Fatal("opening continued under guard")
			}
			tt.Frame()
			if height < closed+100 {
				t.Fatalf("opening stopped short at %.1f (closed %.1f)", height, closed)
			}
			open = false
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("closing under guard scheduled motion")
			}
			host.set(tt, guard, false)
			assertNear(t, "closed height on return", height, closed)
			if tt.FramePending() {
				t.Fatal("previous disclosure motion resumed")
			}
		})
	}
}

func TestSubNavPillStopsInFlight(t *testing.T) {
	for _, guard := range []string{"inactive", "hidden", "disabled", "late disabled", "offscreen"} {
		t.Run(guard, func(t *testing.T) {
			var host motionHost
			items := []settings.SubNavItem{{ID: "one", Label: "General"}, {ID: "two", Label: "Appearance"}}
			active := items[0].ID
			appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
			edge := theme.TokensForAppearance(appearance).Selection.Border
			outline := color.RGBA{R: edge.R, G: edge.G, B: edge.B, A: edge.A}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(appearance.Theme)
				host.build(c, func() {
					settings.SubNavLayout(c, &active, items, settings.SubNavOptions{Orientation: settings.SubNavHorizontal}, nil)
				})
			}, 360, 180)
			active = items[1].ID
			tt.Frame()
			tt.Advance(50 * time.Millisecond)
			if !tt.FramePending() {
				t.Fatal("visible selection did not begin animating")
			}
			host.set(tt, guard, true)
			if tt.FramePending() {
				t.Fatal("selection spring continued under guard")
			}
			for _, item := range items {
				active = item.ID
				tt.Frame()
				if tt.FramePending() {
					t.Fatalf("selecting %q under guard scheduled motion", active)
				}
			}
			host.set(tt, guard, false)
			tab, ok := tt.AccessByRole(ui.RoleTab, items[1].Label)
			if !ok || !tab.Selected {
				t.Fatalf("lost selection: %+v", tab)
			}
			if pixel := tt.Image().RGBAAt(int(tab.Bounds.X+tab.Bounds.W/2), int(tab.Bounds.Y)); pixel != outline || tt.FramePending() {
				t.Fatalf("returning to selection: outline=%v want %v, pending=%t", pixel, outline, tt.FramePending())
			}
			active = items[0].ID
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("new selection did not animate after the guard cleared")
			}
		})
	}
}

func TestNewMotionWhenSettingsBecomeEnabled(t *testing.T) {
	for _, kind := range []string{"disclosure option", "disclosure ancestor", "subnav ancestor"} {
		t.Run(kind, func(t *testing.T) {
			host := motionHost{lateDisabled: true}
			var localDisabled, open bool
			active := "one"
			tt := ui.NewTester(func(c *ui.Context) {
				host.build(c, func() {
					if kind == "subnav ancestor" {
						settings.SubNavLayout(c, &active, []settings.SubNavItem{{ID: "one", Label: "One"}, {ID: "two", Label: "Two"}},
							settings.SubNavOptions{Orientation: settings.SubNavHorizontal}, nil)
					} else {
						settings.DisclosureRow(c, &open, settings.DisclosureRowOptions{Title: "Options", Disabled: localDisabled},
							func() { ui.Box(c).FillWidth().Height(100) })
					}
				})
			}, 360, 240)
			host.lateDisabled = false
			localDisabled = kind == "disclosure option"
			host.disabled = !localDisabled
			tt.Frame()
			host.disabled, localDisabled = false, false
			active, open = "two", true
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("fresh change snapped on the frame the host enabled the control")
			}
			tt.Advance(time.Second)
			if tt.FramePending() {
				t.Fatal("new motion did not settle")
			}
		})
	}
}

func TestScaledSubNavPillSettles(t *testing.T) {
	items := []settings.SubNavItem{{ID: "one", Label: "General"}, {ID: "two", Label: "Appearance"}}
	active := items[0].ID
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(80).Children(func() {
			ui.Column(c).Width(280).Scale(1.5, 1.5).Children(func() {
				settings.SubNavLayout(c, &active, items, settings.SubNavOptions{Orientation: settings.SubNavHorizontal}, nil)
			})
		})
	}, 560, 300)
	for _, item := range items {
		active = item.ID
		tt.Frame()
		tt.Advance(time.Second)
		tab, ok := tt.AccessByRole(ui.RoleTab, item.Label)
		if !ok || !tab.Selected || tt.FramePending() {
			t.Fatalf("scaled selection %q: selected=%t pending=%t", item.Label, tab.Selected, tt.FramePending())
		}
	}
}

func TestScrolledSubNavDeckStopsWhilePanelRemainsVisible(t *testing.T) {
	items := []settings.SubNavItem{{ID: "one", Label: "General"}, {ID: "two", Label: "Appearance"}}
	active := items[0].ID
	var scroll ui.ScrollState
	var rootVisible bool
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Fill().TrackScroll(&scroll).Children(func() {
			root := settings.SubNavLayout(c, &active, items, settings.SubNavOptions{Orientation: settings.SubNavHorizontal}, func(string) {
				ui.Box(c).Height(760).Shrink(0)
			})
			rootVisible = root.InView()
		})
	}, 360, 180)
	tt.Scroll(150, 100, 0, 240)
	tt.Advance(time.Second)
	if scroll.Y < 100 || !rootVisible || tt.FramePending() {
		t.Fatalf("page scroll=%.1f root visible=%t pending=%t", scroll.Y, rootVisible, tt.FramePending())
	}
	active = items[1].ID
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("offscreen navigation animated while only the panel was visible")
	}
	tt.Scroll(150, 100, 0, -240)
	tt.Advance(time.Second)
	tab, ok := tt.AccessByRole(ui.RoleTab, items[1].Label)
	if !ok || !tab.Selected || scroll.Y != 0 || tt.FramePending() {
		t.Fatalf("returning to navigation: tab=%+v scroll=%.1f pending=%t", tab, scroll.Y, tt.FramePending())
	}
}
