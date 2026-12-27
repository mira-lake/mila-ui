package menu

import (
	"runtime"
	"testing"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMenuHoldWindowReclaimedAfterClose(t *testing.T) {
	ui.TakeTurn(t)
	openAndClose := func() weak.Pointer[ui.Context] {
		var wp weak.Pointer[ui.Context]
		st := NewActionMenuState()
		tt := ui.NewTester(func() {
			wp = weak.Make(ui.Current())
			ActionMenu(st, ActionMenuOptions{
				ObjectID:     prop.Str("row-1"),
				TriggerLabel: prop.Str("Actions"),
				Actions: func() []ActionItem {
					return []ActionItem{{
						ID:           "purge",
						Label:        "Purge",
						HoldDuration: 300 * time.Millisecond,
						OnInvoke:     func(string) {},
					}}
				},
			}, ui.Element{})
		}, 320, 240)
		st.Open.Set(true)
		tt.Frame()
		if !tt.HasText("Purge") {
			t.Fatal("hold item did not mount")
		}
		tt.Close()
		return wp
	}

	wp := openAndClose()
	for range 12 {
		runtime.GC()
		if wp.Value() == nil {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if wp.Value() != nil {
		t.Fatal("closed window with hold menu item was retained by menu hold hub")
	}
}

func TestMenuHoldHubSurvivesFirstRowUnmountAndRemount(t *testing.T) {
	ui.TakeTurn(t)
	showA := ui.NewSignal(true)
	showB := ui.NewSignal(true)
	showC := ui.NewSignal(false)
	invokedB := 0
	invokedC := 0
	var panel, outside, itemB, itemC ui.Element

	tt := ui.NewTester(func() {
		tok := theme.TokensOf()
		reduced := ui.NewSignal(true)
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			panel = ui.Box().Focusable().Style(
				s.Position(s.Absolute), s.Left(10), s.Top(10), s.Size(180, 120),
			)
			hub := &menuHoldPanelHub{}
			panel.OnKey(func(ev ui.KeyEvent) bool { return hub.onKey(ev) })
			panel.OnPressOutside(func() { hub.onPressOutside() })
			panel.ObserveInput(func(ev ui.InputEvent) { hub.onObserve(ev) })
			panel.Children(func() {
				mountHold := func(label string, onConfirm func()) ui.Element {
					it := ui.ButtonBase().Label(label).Style(s.Size(160, 28))
					spec := ui.NewSignal(&holdItemSpec{duration: 300 * time.Millisecond})
					pressed := ui.NewSignal(false)
					bindHoldMenuItem(ui.Current(), it, panel, hub, spec, pressed, tok, reduced, func() bool { return true }, onConfirm)
					return it
				}
				ui.Show(showA, func() { mountHold("Hold A", func() {}) })
				ui.Show(showB, func() { itemB = mountHold("Hold B", func() { invokedB++ }) })
				ui.Show(showC, func() { itemC = mountHold("Hold C", func() { invokedC++ }) })
			})
			outside = ui.Box().KeepFocus().Style(s.Position(s.Absolute), s.Left(260), s.Top(10), s.Size(80, 80))
		})
	}, 400, 200)
	t.Cleanup(tt.Close)

	// Unmount the first hold row while Hold B remains mounted in the same panel.
	showA.Set(false)
	tt.Frame()

	itemB.Focus()
	tt.Frame()
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(100 * time.Millisecond)
	// Pressing outside panel must cancel Hold B even after Hold A unmounted.
	outPt := outside.Bounds().Center()
	tt.PressButton(outPt, 0, 1)
	tt.ReleaseButton(outPt, 0)
	tt.Advance(350 * time.Millisecond)
	tt.KeyRelease(0, ui.KeySpace)
	if invokedB != 0 {
		t.Fatalf("outside press failed to cancel remaining hold item after first row unmounted: invokedB=%d", invokedB)
	}

	// Emptying all hold rows and remounting a new hold row on the same panel
	// must remain usable.
	showB.Set(false)
	tt.Frame()
	showC.Set(true)
	tt.Frame()

	itemC.Focus()
	tt.Frame()
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(350 * time.Millisecond)
	tt.KeyRelease(0, ui.KeySpace)
	if invokedC != 1 {
		t.Fatalf("remounted hold item after emptying hub invoked %d times, want 1", invokedC)
	}
}

func TestHoldFocusWithoutScrolling(t *testing.T) {
	ui.TakeTurn(t)
	var item ui.Element
	calls := 0
	tt := ui.NewTester(func() {
		m := ui.MenuBase(ui.NewSignal(true))
		m.Trigger.Label("Actions").Style(s.Size(80, 32))
		m.Popup(func(panel ui.Element) {
			panel.Style(s.Size(180, 60), s.Overflow(s.Scroll))
			hub := &menuHoldPanelHub{}
			panel.OnKey(func(ev ui.KeyEvent) bool { return hub.onKey(ev) })
			panel.ObserveInput(func(ev ui.InputEvent) { hub.onObserve(ev) })
			m.Item().Label("First").Style(s.Size(160, 80), s.NoShrink(true))
			item = m.Item().Label("Hold").Style(s.Size(160, 32), s.NoShrink(true))
			spec := ui.NewSignal(&holdItemSpec{duration: time.Second})
			bindHoldMenuItem(ui.Current(), item, panel, hub, spec, ui.NewSignal(false), theme.TokensOf(), ui.NewSignal(true), func() bool { return true }, func() { calls++ })
		})
	}, 400, 240)
	t.Cleanup(tt.Close)
	tt.Frame()
	item.Focus(ui.FocusOptions{PreventScroll: true, FocusVisible: true})
	tt.Frame()
	if a, ok := tt.AccessByRole(ui.RoleMenuItem, "Hold"); !ok || !a.Focused || !a.Offscreen {
		t.Fatalf("expected focused offscreen item: %+v", a)
	}
	hold := func() {
		tt.KeyPress(0, ui.KeySpace)
		tt.Advance(time.Second)
		tt.KeyRelease(0, ui.KeySpace)
	}
	hold()
	if calls != 0 {
		t.Fatal("offscreen hold invoked")
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if a, ok := tt.AccessByRole(ui.RoleMenuItem, "Hold"); !ok || !a.Focused || a.Offscreen {
		t.Fatalf("expected revealed item: %+v", a)
	}
	hold()
	if calls != 1 {
		t.Fatalf("visible hold invoked %d times", calls)
	}
}
