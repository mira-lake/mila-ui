package settings_test

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDisclosureRowLocalReduceMotion(t *testing.T) {
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		theme.WithReducedMotion(ui.NewSignal(true), func() {
			settings.DisclosureRow(open, settings.DisclosureRowOptions{Title: prop.Str("Advanced")}, func() {
				ui.Text("Details")
			})
		})
	}, testkit.WithSize(320, 200))
	h.SettleFrames(2)
	h.Key(0, ui.KeyTab)
	h.Frame()
	for _, want := range []bool{true, false} {
		h.Key(0, ui.KeySpace)
		h.Frame()
		if open.Peek() != want || h.HasText("Details") != want || h.FrameRequested() || h.Animating() || h.Timers() != 0 {
			t.Fatalf("toggle to %t: open=%t visible=%t frame=%t anim=%t timers=%d",
				want, open.Peek(), h.HasText("Details"), h.FrameRequested(), h.Animating(), h.Timers())
		}
	}
}

func TestDisclosureRowScaledOpeningHeight(t *testing.T) {
	open := ui.NewSignal(false)
	var rows [2]ui.Element
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(60), s.Gap(80), s.Align(s.Start)).Children(func() {
			for i, scale := range []float32{1, 1.5} {
				idx := i
				ui.Column().Style(s.Width(200), s.Scale(scale)).Children(func() {
					rows[idx] = settings.DisclosureRow(open, settings.DisclosureRowOptions{Title: prop.Str("Options")}, func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(120))
					})
				})
			}
		})
	}, testkit.WithSize(640, 400))
	h.SettleFrames(2)
	closed := rows[0].LayoutBounds().H
	open.Set(true)
	h.Frame()
	h.Advance(80 * time.Millisecond)
	mid0 := rows[0].LayoutBounds().H
	mid1 := rows[1].LayoutBounds().H
	assertNear(t, "mid-opening layout height under scale", mid1, mid0)
	h.Advance(300 * time.Millisecond)
	full0 := rows[0].LayoutBounds().H
	full1 := rows[1].LayoutBounds().H
	assertNear(t, "expanded layout height under scale", full1, full0)
	if mid0 <= closed || mid0 >= full0 || full0-closed < 120 || h.FrameRequested() || h.Animating() {
		t.Fatalf("opening heights %.1f -> %.1f -> %.1f, frame=%t anim=%t", closed, mid0, full0, h.FrameRequested(), h.Animating())
	}
}

type motionHost struct {
	disabled     *ui.Signal[bool]
	lateDisabled *ui.Signal[bool]
	top          *ui.Signal[float32]
}

func newMotionHost() *motionHost {
	return &motionHost{
		disabled:     ui.NewSignal(false),
		lateDisabled: ui.NewSignal(false),
		top:          ui.NewSignal[float32](0),
	}
}

func (m *motionHost) build(content func()) {
	parent := ui.Column().
		Style(
			s.Position(s.Absolute),
			s.Top(func() s.Length { return s.Px(m.top.Get()) }),
			s.Width(340),
		).
		Disabled(func() bool { return m.disabled.Get() || m.lateDisabled.Get() }).
		DimDisabled(false)
	parent.Children(content)
}

func (m *motionHost) set(h *testkit.Harness, guard string, on bool) {
	switch guard {
	case "inactive":
		h.SetWindowActive(!on)
	case "hidden":
		h.SetWindowHidden(on)
	case "disabled":
		m.disabled.Set(on)
	case "late disabled":
		m.lateDisabled.Set(on)
	case "offscreen":
		if on {
			m.top.Set(400)
		} else {
			m.top.Set(0)
		}
	}
	h.SettleFrames(2)
}

func TestDisclosureRowStopsInFlight(t *testing.T) {
	for _, guard := range []string{"inactive", "hidden", "disabled", "late disabled", "offscreen"} {
		t.Run(guard, func(t *testing.T) {
			host := newMotionHost()
			open := ui.NewSignal(false)
			var rowEl ui.Element
			h := testkit.New(t, func() {
				host.build(func() {
					rowEl = settings.DisclosureRow(open, settings.DisclosureRowOptions{Title: prop.Str("Options")}, func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(100))
					})
				})
			}, testkit.WithSize(360, 240))
			h.SettleFrames(2)
			closed := rowEl.LayoutBounds().H
			open.Set(true)
			h.Frame()
			h.Advance(50 * time.Millisecond)
			if !h.Animating() && !h.FrameRequested() {
				t.Fatal("visible disclosure did not begin animating")
			}
			host.set(h, guard, true)
			if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
				t.Fatalf("opening continued under guard: anim=%v frame=%v timers=%d", h.Animating(), h.FrameRequested(), h.Timers())
			}
			if rowEl.LayoutBounds().H < closed+100 {
				t.Fatalf("opening stopped short at %.1f (closed %.1f)", rowEl.LayoutBounds().H, closed)
			}
			open.Set(false)
			h.SettleFrames(2)
			if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
				t.Fatal("closing under guard scheduled motion")
			}
			host.set(h, guard, false)
			assertNear(t, "closed height on return", rowEl.LayoutBounds().H, closed)
			if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
				t.Fatal("previous disclosure motion resumed")
			}
		})
	}
}

func TestSubNavPillStopsInFlight(t *testing.T) {
	for _, guard := range []string{"inactive", "hidden", "disabled", "late disabled", "offscreen"} {
		t.Run(guard, func(t *testing.T) {
			host := newMotionHost()
			items := []settings.SubNavItem{{ID: "one", Label: "General"}, {ID: "two", Label: "Appearance"}}
			active := ui.NewSignal(items[0].ID)
			tok := theme.Resolve(theme.AppearanceBlack, false)
			edge := tok.Selection.Border
			outline := color.RGBA{R: edge.R, G: edge.G, B: edge.B, A: edge.A}
			h := testkit.New(t, func() {
				host.build(func() {
					settings.SubNavLayout(active, items, settings.SubNavOptions{Orientation: settings.SubNavHorizontal}, nil)
				})
			}, testkit.WithSize(360, 180), testkit.WithMode(theme.AppearanceBlack))
			h.SettleFrames(2)
			active.Set(items[1].ID)
			h.Frame()
			h.Advance(50 * time.Millisecond)
			if !h.Animating() && !h.FrameRequested() {
				t.Fatal("visible selection did not begin animating")
			}
			host.set(h, guard, true)
			if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
				t.Fatalf("selection spring continued under guard: anim=%v frame=%v timers=%d", h.Animating(), h.FrameRequested(), h.Timers())
			}
			for _, item := range items {
				active.Set(item.ID)
				h.SettleFrames(2)
				if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
					t.Fatalf("selecting %q under guard scheduled motion", active.Peek())
				}
			}
			host.set(h, guard, false)
			tab, ok := h.AccessByRole(ui.RoleTab, items[1].Label)
			if !ok || !tab.Selected {
				t.Fatalf("lost selection: %+v", tab)
			}
			if pixel := h.Image().RGBAAt(int(tab.Bounds.X+tab.Bounds.W/2), int(tab.Bounds.Y)); pixel != outline || h.Animating() || h.FrameRequested() {
				t.Fatalf("returning to selection: outline=%v want %v, anim=%t frame=%t", pixel, outline, h.Animating(), h.FrameRequested())
			}
			active.Set(items[0].ID)
			h.Frame()
			if !h.Animating() && !h.FrameRequested() {
				t.Fatal("new selection did not animate after the guard cleared")
			}
		})
	}
}

func TestNewMotionWhenSettingsBecomeEnabled(t *testing.T) {
	for _, kind := range []string{"disclosure root", "disclosure ancestor", "subnav ancestor"} {
		t.Run(kind, func(t *testing.T) {
			host := newMotionHost()
			host.lateDisabled.Set(true)
			localDisabled := ui.NewSignal(false)
			open := ui.NewSignal(false)
			active := ui.NewSignal("one")
			h := testkit.New(t, func() {
				host.build(func() {
					if kind == "subnav ancestor" {
						settings.SubNavLayout(active, []settings.SubNavItem{{ID: "one", Label: "One"}, {ID: "two", Label: "Two"}},
							settings.SubNavOptions{Orientation: settings.SubNavHorizontal}, nil)
					} else {
						settings.DisclosureRow(open, settings.DisclosureRowOptions{Title: prop.Str("Options")},
							func() { ui.Box().Style(s.Width(s.Fill), s.Height(100)) }).Disabled(localDisabled)
					}
				})
			}, testkit.WithSize(360, 240))
			h.SettleFrames(2)

			host.lateDisabled.Set(false)
			if kind == "disclosure root" {
				localDisabled.Set(true)
			} else {
				host.disabled.Set(true)
			}
			h.SettleFrames(2)

			host.disabled.Set(false)
			localDisabled.Set(false)
			active.Set("two")
			open.Set(true)
			h.Frame()
			if !h.Animating() && !h.FrameRequested() {
				t.Fatal("fresh change snapped on the frame the host enabled the control")
			}
			h.Advance(time.Second)
			if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
				t.Fatalf("new motion did not settle: anim=%v frame=%v timers=%d", h.Animating(), h.FrameRequested(), h.Timers())
			}
		})
	}
}

func TestScaledSubNavPillSettles(t *testing.T) {
	items := []settings.SubNavItem{{ID: "one", Label: "General"}, {ID: "two", Label: "Appearance"}}
	active := ui.NewSignal(items[0].ID)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(80)).Children(func() {
			ui.Column().Style(s.Width(280), s.Scale(1.5)).Children(func() {
				settings.SubNavLayout(active, items, settings.SubNavOptions{Orientation: settings.SubNavHorizontal}, nil)
			})
		})
	}, testkit.WithSize(560, 300))
	h.SettleFrames(2)
	for _, item := range items {
		active.Set(item.ID)
		h.Frame()
		h.Advance(time.Second)
		tab, ok := h.AccessByRole(ui.RoleTab, item.Label)
		if !ok || !tab.Selected || h.Animating() || h.FrameRequested() {
			t.Fatalf("scaled selection %q: selected=%t anim=%t frame=%t", item.Label, tab.Selected, h.Animating(), h.FrameRequested())
		}
	}
}

func TestScrolledSubNavDeckStopsWhilePanelRemainsVisible(t *testing.T) {
	items := []settings.SubNavItem{{ID: "one", Label: "General"}, {ID: "two", Label: "Appearance"}}
	active := ui.NewSignal(items[0].ID)
	scroll := ui.NewScrollState()
	var rootInView ui.Reader[bool]
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(scroll).Children(func() {
			root := settings.SubNavLayout(active, items, settings.SubNavOptions{Orientation: settings.SubNavHorizontal}, func(string) {
				ui.Box().Style(s.Height(760), s.NoShrink(true))
			})
			rootInView = root.InView(ui.InViewOptions{})
		})
	}, testkit.WithSize(360, 180))
	h.SettleFrames(2)
	h.Scroll(ui.Point{X: 150, Y: 100}, 0, 240)
	h.Advance(time.Second)
	if scroll.Y() < 100 || !rootInView.Peek() || h.Animating() || h.FrameRequested() {
		t.Fatalf("page scroll=%.1f root visible=%t anim=%t frame=%t", scroll.Y(), rootInView.Peek(), h.Animating(), h.FrameRequested())
	}
	active.Set(items[1].ID)
	h.SettleFrames(2)
	if h.Animating() || h.FrameRequested() {
		t.Fatal("offscreen navigation animated while only the panel was visible")
	}
	h.Scroll(ui.Point{X: 150, Y: 100}, 0, -240)
	h.Advance(time.Second)
	tab, ok := h.AccessByRole(ui.RoleTab, items[1].Label)
	if !ok || !tab.Selected || scroll.Y() != 0 || h.Animating() || h.FrameRequested() {
		t.Fatalf("returning to navigation: tab=%+v scroll=%.1f anim=%t frame=%t", tab, scroll.Y(), h.Animating(), h.FrameRequested())
	}
}

func TestSubNavDisabledResizeDoesNotStartPillMotion(t *testing.T) {
	host := newMotionHost()
	items := []settings.SubNavItem{{ID: "one", Label: "General"}, {ID: "two", Label: "Appearance"}}
	active := ui.NewSignal(items[0].ID)
	tok := theme.Resolve(theme.AppearanceBlack, false)
	edge := tok.Selection.Border
	outline := color.RGBA{R: edge.R, G: edge.G, B: edge.B, A: edge.A}
	h := testkit.New(t, func() {
		host.build(func() {
			settings.SubNavLayout(active, items, settings.SubNavOptions{Orientation: settings.SubNavHorizontal}, nil)
		})
	}, testkit.WithSize(360, 180), testkit.WithMode(theme.AppearanceBlack))
	h.SettleFrames(2)

	host.disabled.Set(true)
	h.SettleFrames(2)
	for _, w := range []float32{480, 300, 420} {
		h.Resize(w, 180)
		if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
			t.Fatalf("disabled resize to %.0f scheduled pill motion: anim=%v req=%v timers=%d",
				w, h.Animating(), h.FrameRequested(), h.Timers())
		}
	}

	host.disabled.Set(false)
	h.SettleFrames(2)
	tab := h.MustAccessByRole(ui.RoleTab, items[0].Label)
	if pixel := h.Image().RGBAAt(int(tab.Bounds.X+tab.Bounds.W/2), int(tab.Bounds.Y)); pixel != outline || h.Animating() || h.FrameRequested() {
		t.Fatalf("re-enabled pill after disabled resize: outline=%v want %v anim=%v req=%v",
			pixel, outline, h.Animating(), h.FrameRequested())
	}

	active.Set(items[1].ID)
	h.Frame()
	if !h.Animating() && !h.FrameRequested() {
		t.Fatal("selection after re-enable did not animate pill")
	}
	h.Advance(time.Second)
	if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("pill did not settle: anim=%v req=%v timers=%d", h.Animating(), h.FrameRequested(), h.Timers())
	}
}
