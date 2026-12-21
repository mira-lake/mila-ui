package workbench

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSettingsSwitchRetainsDragAcrossPresetNotifications(t *testing.T) {
	revision := ui.NewSignal(0)
	hidden, blocked, revert := false, false, false
	changes := 0
	tt := newWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		settings.Section(settings.SectionOptions{Surface: settings.SurfaceFlat}, func(sc *settings.Scope) {
			settingsSwitch{
				key: "tree", title: "Tree", defaultOn: true,
				read:     func() bool { revision.Get(); return !hidden },
				disabled: func() bool { revision.Get(); return blocked },
				change: func(on bool) {
					changes++
					hidden = !on
					if revert {
						hidden = false
					}
					revision.Set(changes)
				},
			}.mount(sc)
		})
	}, 540, 180, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	sw := func() ui.AccessInfo {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleSwitch, "Tree")
		if !ok {
			t.Fatal("missing tree switch")
		}
		return info
	}
	bounds := sw().Bounds
	start, end := bounds.Center(), bounds.Center()
	start.X = bounds.X + bounds.W - 4
	end.X = bounds.X + 2
	tt.Press(start, 0)
	tt.MoveTo(ui.Point{X: start.X - 10, Y: start.Y})
	revision.Set(10)
	tt.Frame()
	tt.MoveTo(end)
	tt.Release(end)
	if changes != 1 || !hidden || sw().Checked {
		t.Fatalf("drag changes=%d hidden=%v checked=%v", changes, hidden, sw().Checked)
	}
	hidden = false
	revision.Set(20)
	tt.Frame()
	if !sw().Checked || changes != 1 {
		t.Fatal("external reset failed or committed twice")
	}
	tt.Press(start, 0)
	blocked = true
	revision.Set(21)
	tt.Release(end)
	if !sw().Disabled || !sw().Checked || changes != 1 {
		t.Fatal("disabled switch accepted a stale drag")
	}
	blocked = false
	revision.Set(22)
	tt.Frame()
	for _, button := range []int{1, 2} {
		tt.Press(start, 0)
		tt.MoveTo(end)
		tt.PressButton(end, button, 0)
		tt.Release(end)
		tt.ReleaseButton(end, button)
		if changes != 1 || !sw().Checked {
			t.Fatalf("button %d committed a displaced drag", button)
		}
	}
	revert = true
	tt.ClickAt(bounds.Center())
	if changes != 2 || !sw().Checked {
		t.Fatal("switch did not follow synchronous preference restoration")
	}
	revert = false
	tt.Key(0, ui.KeySpace)
	if changes != 3 || sw().Checked {
		t.Fatal("focused switch lost keyboard activation")
	}
}

func TestSettingsPreviewPlaybackLifetime(t *testing.T) {
	var demo settingsDemo
	demo.init()
	mounted := ui.NewSignal(true)
	collapse := ui.NewSignal(true)
	mode := ui.NewSignal(theme.AppearanceDark)
	direction := ui.NewSignal(ui.LeftToRight)
	tt := newWorkbenchTester(t, func() {
		theme.Adopt(mode)
		ui.DynamicOn(direction.Get, func(dir ui.Direction) {
			ui.Column().Direction(dir).Children(func() {
				ui.Button("Play").OnClick(func() { demo.play() })
				ui.Show(mounted, func() {
					demo.bind(true)
					renderDragCollapseMicroDemo(func(_, en string) string { return en }, collapse, &demo)
				})
			})
		})
	}, 480, 320)
	find := func(text string) ui.Rect {
		t.Helper()
		r, ok := tt.Find(text)
		if !ok {
			t.Fatalf("missing %s in %v", text, tt.Texts())
		}
		return r
	}
	play := func() {
		t.Helper()
		if err := tt.Click("Play"); err != nil {
			t.Fatal(err)
		}
	}
	idle := func() {
		t.Helper()
		if tt.Timers() != 0 || demo.run.Peek() != nil {
			t.Fatalf("playback still active with %d timers", tt.Timers())
		}
	}
	closedX := find("Conversation").Center().X
	play()
	start := find("Conversation").Center().X
	title := find("Sidebar")
	tt.Advance(600 * time.Millisecond)
	run := demo.run.Peek()
	x := find("Conversation").Center().X
	if run == nil || !run.pulse.Peek() || x >= start || x <= closedX+31 || title != find("Sidebar") {
		t.Fatal("missing preview pulse or divider motion")
	}
	before := tt.Stats()
	tt.Advance(100 * time.Millisecond)
	after := tt.Stats()
	if after.Made != before.Made || after.Measured != before.Measured {
		t.Fatal("moving divider rebuilt or measured layout")
	}
	play()
	tt.Advance(1800 * time.Millisecond)
	if next := demo.run.Peek(); next == nil || !next.released.Peek() || find("Conversation").Center().X != closedX || !tt.HasText("Sidebar collapsed") {
		t.Fatal("replay expired early or did not collapse")
	}
	tt.Advance(time.Second)
	idle()
	if workbenchPending(tt) {
		t.Fatal("preview did not settle")
	}
	collapse.Set(false)
	play()
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	idle()
	if delta := find("Conversation").Center().X - closedX; delta < 45 || delta > 47 {
		t.Fatal("reduced motion did not clamp the divider")
	}
	play()
	idle()
	tt.SetPreferences(ui.Preferences{})
	direction.Set(ui.RightToLeft)
	mode.Set(theme.AppearanceBlack)
	tt.Frame()
	play()
	rightStart := find("Conversation").Center().X
	tt.Advance(600 * time.Millisecond)
	if x := find("Conversation").Center().X; x <= rightStart {
		t.Fatalf("divider did not mirror in RTL, start %v current %v, playing %v", rightStart, x, demo.run.Peek() != nil)
	}
	mode.Set(theme.AppearanceLight)
	tt.Frame()
	tt.SetWindowHidden(true)
	idle()
	tt.SetWindowHidden(false)
	play()
	mounted.Set(false)
	idle()
	mounted.Set(true)
	tt.Frame()
	idle()
}

func TestSettingsDemoRepeatedReplayDoesNotLeakMotionScopes(t *testing.T) {
	beforeScopes := motion.ActiveScopeCount()

	var demo settingsDemo
	demo.init()
	mounted := ui.NewSignal(true)
	collapse := ui.NewSignal(true)

	tt := newWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		ui.Column().Children(func() {
			ui.Button("Replay").OnClick(func() { demo.play() })
			ui.Show(mounted, func() {
				demo.bind(true)
				renderDragCollapseMicroDemo(func(_, en string) string { return en }, collapse, &demo)
			})
		})
	}, 480, 320)

	for i := range 10 {
		if err := tt.Click("Replay"); err != nil {
			t.Fatalf("replay click %d: %v", i, err)
		}
		tt.Advance(50 * time.Millisecond)
	}

	mounted.Set(false)
	tt.Frame()
	if demo.run.Peek() != nil {
		t.Fatal("demo playback remained active after unmount")
	}

	// Clicking Replay while unmounted must not start playback or leak motion readers.
	if err := tt.Click("Replay"); err != nil {
		t.Fatalf("unmounted replay click: %v", err)
	}
	tt.Frame()
	if demo.run.Peek() != nil {
		t.Fatal("unmounted replay started playback")
	}

	tt.Close()
	if got := motion.ActiveScopeCount(); got != beforeScopes {
		t.Fatalf("repeated settingsDemo.play() leaked motion scopes: before=%d after=%d", beforeScopes, got)
	}
}
