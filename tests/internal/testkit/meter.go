package testkit

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// AssertMeterThemeSwitch checks symbolic colors across live theme changes.
func AssertMeterThemeSwitch(t *testing.T, build func(), check func(*ui.Tester, string, *ui.Theme, s.Color)) {
	t.Helper()
	redAccent := s.RGB(220, 38, 38)
	greenAccent := s.RGB(22, 163, 74)
	blueAccent := s.RGB(37, 99, 235)

	lightTheme := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
	lightTheme.Accent = redAccent
	darkTheme := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Theme
	darkTheme.Accent = greenAccent
	oledTheme := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	oledTheme.Accent = blueAccent
	subTheme := ui.NewSignal(&lightTheme)

	h := New(t, func() {
		ui.Themed(subTheme).Children(func() {
			ui.Column().Style(s.Width(320), s.Gap(8), s.Padding(8)).Children(build)
		})
	}, WithSize(360, 300), WithMode(theme.AppearanceLight), WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")
	tt.Frame()

	// Initial light red Accent.
	check(tt, "light-initial", &lightTheme, redAccent)

	// Switch to dark green Accent: assert exact Accent on Frame 1, then Frame 2 stability.
	subTheme.Set(&darkTheme)
	tt.Frame()
	check(tt, "dark-frame-1", &darkTheme, greenAccent)
	tt.Frame()
	check(tt, "dark-frame-2", &darkTheme, greenAccent)

	// Switch to OLED blue Accent: assert exact Accent on Frame 1, then Frame 2 stability.
	subTheme.Set(&oledTheme)
	tt.Frame()
	check(tt, "oled-frame-1", &oledTheme, blueAccent)
	tt.Frame()
	check(tt, "oled-frame-2", &oledTheme, blueAccent)

	// Round-trip A -> B -> A back to light red Accent on Frame 1.
	subTheme.Set(&lightTheme)
	tt.Frame()
	check(tt, "light-return-frame-1", &lightTheme, redAccent)
}

// AssertMeterPixel checks a resolved meter accent at a point inside the fill.
func AssertMeterPixel(t *testing.T, tt *ui.Tester, stage, what string, x, y int, want s.Color) {
	t.Helper()
	px := tt.Image().RGBAAt(x, y)
	if px.R == 0 && px.G == 0 && px.B == 0 {
		t.Fatalf("%s %s: symbolic s.Palette.Accent quantized to black", stage, what)
	}
	if px.R != want.R || px.G != want.G || px.B != want.B {
		t.Fatalf("%s %s: pixel(%d,%d) = %v, want %v", stage, what, x, y, px, want)
	}
}

// AssertMeterAvailability exercises transitions during disable, hide and clipping.
func AssertMeterAvailability(t *testing.T, build, update func()) {
	t.Helper()
	disabled := ui.NewSignal(false)
	lateDisabled := ui.NewSignal(false)
	scroll := ui.NewScrollState()
	h := New(t, func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(scroll).Scrollbars(false).Children(func() {
			col := ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Disabled(disabled)
			col.Children(build)
			col.Disabled(func() bool { return disabled.Get() || lateDisabled.Get() })
			ui.Box().Style(s.Height(600), s.NoShrink(true))
		})
	}, WithSize(360, 500), WithMode(theme.AppearanceLight))
	tt := h.Tester
	tt.Frame()
	change := func(state string, moving bool) {
		t.Helper()
		update()
		tt.Frame()
		if HasPendingWork(tt) != moving {
			t.Fatalf("%s update: pending = %v, want %v (req=%v timers=%d anim=%v)", state, HasPendingWork(tt), moving, tt.FrameRequested(), tt.Timers(), tt.Animating())
		}
	}
	checkSettled := func(state string) {
		t.Helper()
		if HasPendingWork(tt) {
			t.Fatalf("%s retained a transition (req=%v timers=%d anim=%v)", state, tt.FrameRequested(), tt.Timers(), tt.Animating())
		}
	}
	change("visible", true)
	tt.Advance(50 * time.Millisecond)
	disabled.Set(true)
	tt.Frame()
	if tt.Timers() != 0 || tt.Animating() {
		t.Fatalf("disabled mid-transition frame 1: timers=%d animating=%v", tt.Timers(), tt.Animating())
	}
	tt.Frame()
	checkSettled("disabled mid-transition")
	change("disabled", false)
	disabled.Set(false)
	tt.Frame()
	checkSettled("enabled")
	change("enabled", true)
	lateDisabled.Set(true)
	tt.Frame()
	if tt.Timers() != 0 || tt.Animating() {
		t.Fatalf("disabled after children frame 1: timers=%d animating=%v", tt.Timers(), tt.Animating())
	}
	tt.Frame()
	checkSettled("disabled after children")
	change("disabled after children", false)
	lateDisabled.Set(false)
	tt.Frame()
	checkSettled("enabled after children")
	change("enabled after children", true)
	tt.SetWindowActive(false)
	checkSettled("inactive")
	change("inactive", false)
	tt.SetWindowActive(true)
	checkSettled("reactivated")
	tt.SetWindowHidden(true)
	change("hidden", false)
	tt.SetWindowHidden(false)
	checkSettled("shown")
	scroll.ScrollTo(0, scroll.MaxY())
	tt.Frame()
	change("offscreen", false)
	scroll.ScrollTo(0, 0)
	tt.Frame()
	checkSettled("back in view")
	change("back in view", true)
	tt.Advance(2 * time.Second)
	checkSettled("finished")
}

// AssertMeterRollStop checks numeric motion through suspension and unmount.
func AssertMeterRollStop(t *testing.T, settle time.Duration, build func(*ui.Signal[float64]) ui.Element) {
	t.Helper()
	dis := ui.NewSignal(false)
	show := ui.NewSignal(true)
	hidden := ui.NewSignal(false)
	used := ui.NewSignal(20.0)
	var instant func()
	h := New(t, func() {
		instant = ui.Current().DisableAnimations
		ui.Show(show.Get, func() {
			root := build(used)
			root.Disabled(dis).Hidden(hidden)
		})
	})
	tt := h.Tester
	tt.Frame()
	change := func() {
		t.Helper()
		used.Set(100 - used.Peek())
		tt.Frame()
		if !tt.Animating() {
			t.Fatal("reading did not animate")
		}
	}
	change()
	change()
	change()
	// Disable in the spring tail, allowing for Frame and Advance
	// each stepping the tester clock by a refresh.
	tt.Advance(settle - 4*16*time.Millisecond)
	if !tt.Animating() {
		t.Fatal("reading settled before the spring tail")
	}
	dis.Set(true)
	tt.Frame()
	// Layout disabled probe settles active transitions on Frame 1 and presents on Frame 2.
	if tt.Timers() != 0 || tt.Animating() {
		t.Fatalf("late disable frame 1: timers=%d animating=%t", tt.Timers(), tt.Animating())
	}
	tt.Frame()
	RequireMeterIdle(t, tt, "late disable")
	dis.Set(false)
	tt.Frame()
	RequireMeterIdle(t, tt, "reenable")
	change()
	tt.SetWindowHidden(true)
	RequireMeterIdle(t, tt, "hide")
	tt.SetWindowHidden(false)
	RequireMeterIdle(t, tt, "show")
	change()
	hidden.Set(true)
	tt.Frame()
	RequireMeterIdle(t, tt, "hidden element")
	hidden.Set(false)
	tt.Frame()
	RequireMeterIdle(t, tt, "visible element")
	change()
	instant()
	used.Set(50)
	tt.Frame()
	RequireMeterIdle(t, tt, "instant")
	used.Set(70)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("no motion after instant update")
	}
	show.Set(false)
	tt.Frame()
	RequireMeterIdle(t, tt, "unmount")
}

// AssertMeterTokenColor verifies that an explicit token reader follows the active theme.
func AssertMeterTokenColor(t *testing.T, read func(*theme.Tokens) s.Color) {
	t.Helper()
	opts := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	var got s.Color
	h := New(t, func() {
		theme.WithOptions(opts, func() {
			tokens := theme.TokensOf()
			color := ui.NewMemo(func() s.Color { return read(tokens.Get()) })
			ui.Effect(func() { got = color.Get() })
			ui.Box().Style(s.Width(10), s.Height(10))
		})
	}, WithSize(100, 100), WithReduceMotion(true))
	h.Frame()
	light := got
	opts.Set(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	h.Frame()
	if light == got {
		t.Fatalf("color did not update on dark theme switch: %+v", got)
	}
	opts.Set(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	h.Frame()
	if got == (s.Color{}) {
		t.Fatal("OLED theme produced a zero color")
	}
}
