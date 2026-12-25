package menu_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
)

func TestStyleMenuItemFirstPressAway(t *testing.T) {
	for _, end := range []string{"release", "cancel", "blur"} {
		t.Run(end, func(t *testing.T) {
			var btn ui.Element
			var presses []bool
			var events []ui.PointerEventKind
			clicks, observed := 0, 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(20), s.Gap(12)).Children(func() {
					ui.Button("Original")
					btn = ui.ButtonBase().Style(s.Size(200, 36)).Label("Command").
						OnClick(func() { clicks++ }).
						OnPress(func(on bool) { presses = append(presses, on) }).
						OnPointer(func(ev ui.PointerEvent) { events = append(events, ev.Kind) }).
						ObserveInput(func(ev ui.InputEvent) {
							if ev.Kind == ui.InputPointerDown {
								observed++
							}
						})
					menu.StyleMenuItem(btn)
				})
			}, testkit.WithSize(400, 240), testkit.WithReduceMotion(true))
			tt := h.Tester
			h.MustFocus("Original")
			p := btn.Bounds().Center()
			x, y := int(p.X), int(p.Y)
			rest := tt.Image().RGBAAt(x, y)
			tt.Press(p, 0)
			if tt.Image().RGBAAt(x, y) == rest || !tt.Focused("Original") {
				t.Fatal("press did not provide feedback while keeping focus")
			}
			away := ui.Point{X: 355, Y: 210}
			tt.MoveTo(away)
			switch end {
			case "release":
				tt.Release(away)
			case "cancel":
				tt.CancelPress()
			case "blur":
				tt.SetFocused(false)
				tt.SetFocused(true)
			}
			if got := tt.Image().RGBAAt(x, y); got != rest || !tt.Focused("Original") || clicks != 0 {
				t.Errorf("after drag: face=%v want %v, focus=%v clicks=%d", got, rest, tt.Focused("Original"), clicks)
			}
			if len(events) < 2 || events[0] != ui.PointerPress || !slices.Equal(presses, []bool{true, false}) || observed != 1 {
				t.Errorf("caller input handlers changed: events=%v presses=%v observed=%d", events, presses, observed)
			}
			tt.ClickAt(p)
			if clicks != 1 || !tt.Focused("Original") {
				t.Fatal("fresh click did not preserve caller behavior")
			}
		})
	}
}

func TestStyleMenuItemKeepsFingerScrolling(t *testing.T) {
	scroll := ui.NewScrollState()
	var row ui.Element
	h := testkit.New(t, func() {
		ui.ScrollView().TrackScroll(scroll).Style(s.Size(s.Fill, s.Fill)).Children(func() {
			ui.Box().Style(s.Height(120), s.NoShrink(true))
			// A wide row can pan vertically even with a pointer handler.
			// A square one reveals whether styling took the gesture.
			row = ui.Box().Style(s.Size(120, 120), s.NoShrink(true)).Focusable().Label("Passive")
			menu.StyleMenuItem(row)
			row.Children(func() { ui.Text("Passive label") })
			ui.Box().Style(s.Height(600), s.NoShrink(true))
		})
	}, testkit.WithSize(460, 320), testkit.WithReduceMotion(true))
	tt := h.Tester
	h.MustFocus("Passive")
	pt := row.Bounds().Center()
	tt.FingerDown(pt)
	pt.Y -= 40
	tt.FingerMove(pt)
	pt.Y -= 40
	tt.FingerMove(pt)
	tt.FingerUp(pt)
	if scroll.Y() == 0 {
		t.Fatal("styling a passive focusable row blocked scrolling")
	}
}

func TestStyleMenuItemPressAtRestingPointer(t *testing.T) {
	open := ui.NewSignal(true)
	var row ui.Element
	clicks := 0
	h := testkit.New(t, func() {
		m := ui.MenuBase(open)
		m.Trigger.Style(s.Size(160, 40)).Label("More")
		m.Popup(func(panel ui.Element) {
			menu.StyleMenuPanel(panel).Label("Commands")
			row = menu.StyleMenuItem(m.Item().KeepOpen()).Label("Run").Style(s.Size(160, 34)).OnClick(func() { clicks++ })
		})
	}, testkit.WithSize(460, 320), testkit.WithReduceMotion(true))
	tt := h.Tester
	pt := row.Bounds().Center()
	open.Set(false)
	tt.Frame()
	tt.MoveTo(pt)
	open.Set(true)
	tt.Frame()
	x, y := int(pt.X), int(pt.Y)
	rest := tt.Image().RGBAAt(x, y)
	tt.Press(pt, 0)
	if !tt.Focused("Commands") || tt.Image().RGBAAt(x, y) == rest {
		t.Fatal("expected primary feedback while focus remained on the panel")
	}
	away := ui.Point{X: 400, Y: 240}
	tt.MoveTo(away)
	tt.Release(away)
	if clicks != 0 || !open.Peek() || tt.Image().RGBAAt(x, y) != rest {
		t.Fatal("releasing outside after a direct press left the item pressed")
	}
	tt.ClickAt(pt)
	if clicks != 1 || !open.Peek() {
		t.Fatal("subsequent click did not run exactly once")
	}
}
