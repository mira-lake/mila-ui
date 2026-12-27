package toolcall_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func toolIconRegion(tt *ui.Tester, head ui.Rect) []byte {
	left := int(head.X) + 8
	top := int(head.Y + (head.H-14)/2 - 1)
	return regionPixels(tt, left, top, left+18, top+16)
}

func TestToolCallAnimatedIconIdleRunningAndSmoothSettle(t *testing.T) {
	open := ui.NewSignal(false)
	busy := ui.NewSignal(false)
	succeeded := ui.NewSignal(true)
	elapsed := ui.NewSignal("1.2 s")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(12)).Children(func() {
			toolcall.ToolCall(open, toolcall.Options{
				Style:              toolcall.Outlined,
				Name:               prop.Str("Compact"),
				NameWidth:          84,
				Icon:               icons.Layers(),
				Summary:            prop.Str("48k -> 14k tokens"),
				Elapsed:            elapsed.Get,
				Status:             prop.Str("Done"),
				HideStatusText:     prop.True,
				Busy:               busy.Get,
				Succeeded:          succeeded.Get,
				ActivityMarkerOnly: prop.True,
				Detail: func() {
					ui.Text("Compacted context")
				},
			})
		})
	}, testkit.WithSize(460, 120), testkit.WithMode(theme.AppearanceDark))
	tt := h.Tester

	// Allow the first paint to publish inherited availability.
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("resting ToolCall scheduled work on initial mount: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
	head, ok := tt.Find("Compact 48k -> 14k tokens Done 1.2 s")
	if !ok {
		t.Fatal("missing resting ToolCall header")
	}
	idlePixels := toolIconRegion(tt, head)

	// 2. Enter Running state: icon must animate continuously across frames.
	busy.Set(true)
	succeeded.Set(false)
	tt.Frame()
	if !tt.FrameRequested() && tt.Timers() == 0 {
		t.Fatal("running ToolCall with animated Layers icon did not schedule animation frames")
	}
	tt.Advance(560 * time.Millisecond)
	midRunningPixels := toolIconRegion(tt, head)
	if bytes.Equal(idlePixels, midRunningPixels) {
		t.Fatal("running Layers icon pixels did not change from idle frame")
	}

	elapsed.Set("1.8 s")
	tt.Frame()
	tt.Advance(220 * time.Millisecond)
	laterRunningPixels := toolIconRegion(tt, head)
	if bytes.Equal(midRunningPixels, laterRunningPixels) {
		t.Fatal("running Layers icon stopped advancing after elapsed update")
	}

	// 3. Stop Running at a non-rest phase: icon settles smoothly back to static.
	busy.Set(false)
	succeeded.Set(true)
	tt.Frame()
	if !tt.FrameRequested() && tt.Timers() == 0 {
		t.Fatal("stopping running ToolCall did not schedule smooth settle frames")
	}
	tt.Advance(800 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("ToolCall still had pending work after icon settle and check handoff: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
	headSettled, ok := tt.Find("Compact 48k -> 14k tokens Done 1.8 s")
	if !ok {
		t.Fatal("missing settled ToolCall header")
	}
	settledPixels := toolIconRegion(tt, headSettled)
	if !bytes.Equal(idlePixels, settledPixels) {
		t.Fatal("settled Layers icon did not return cleanly to its static rest frame")
	}
}

func TestToolCallStaticSettledCardHoverStaysStill(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(12)).Children(func() {
			toolcall.ToolCall(nil, toolcall.Options{
				Style:          toolcall.Outlined,
				Name:           prop.Str("Command"),
				NameWidth:      84,
				Icon:           icons.Terminal(),
				Summary:        prop.Str("go test ./x/toolcall"),
				Status:         prop.Str("Done"),
				HideStatusText: prop.True,
				Succeeded:      prop.True,
			})
		})
	}, testkit.WithSize(460, 100), testkit.WithMode(theme.AppearanceDark))
	tt := h.Tester

	head, ok := tt.Find("Command go test ./x/toolcall Done")
	if !ok {
		t.Fatal("missing static settled ToolCall")
	}
	restPixels := toolIconRegion(tt, head)

	tt.MoveTo(ui.Point{X: head.X + head.W/2, Y: head.Y + head.H/2})
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("static settled non-interactive ToolCall animated on hover: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
	tt.Advance(120 * time.Millisecond)
	if !bytes.Equal(restPixels, toolIconRegion(tt, head)) {
		t.Fatal("static settled Terminal icon changed pixels on hover")
	}
}

func TestToolCallAnimatedIconHoverOneShotStopsCleanly(t *testing.T) {
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(12)).Children(func() {
			toolcall.ToolCall(open, toolcall.Options{
				Style:          toolcall.Outlined,
				Name:           prop.Str("Command"),
				NameWidth:      84,
				Icon:           icons.Terminal(),
				Summary:        prop.Str("go test ./x/toolcall"),
				Status:         prop.Str("Done"),
				HideStatusText: prop.True,
				Succeeded:      prop.True,
				Detail:         func() { ui.Text("ok") },
			})
		})
	}, testkit.WithSize(460, 100), testkit.WithMode(theme.AppearanceDark))
	tt := h.Tester
	tt.Frame()

	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("resting header-only ToolCall scheduled frames before hover")
	}
	head, ok := tt.Find("Command go test ./x/toolcall Done")
	if !ok {
		t.Fatal("missing header-only ToolCall")
	}
	restPixels := toolIconRegion(tt, head)

	tt.MoveTo(ui.Point{X: head.X + head.W/2, Y: head.Y + head.H/2})
	if !tt.FrameRequested() && tt.Timers() == 0 {
		t.Fatal("hovering resting ToolCall with Terminal icon did not start one-shot micro-motion")
	}
	tt.Advance(120 * time.Millisecond)
	midHoverPixels := toolIconRegion(tt, head)
	if bytes.Equal(restPixels, midHoverPixels) {
		t.Fatal("hovering Terminal icon did not visibly animate mid-pulse")
	}

	tt.Advance(400 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("ToolCall kept scheduling work after hover one-shot finished: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
	afterHoverPixels := toolIconRegion(tt, head)
	if bytes.Equal(midHoverPixels, afterHoverPixels) {
		t.Fatal("Terminal icon stayed stuck at mid-pulse instead of settling after hover one-shot")
	}

	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("moving pointer away scheduled unexpected frames")
	}
	if !bytes.Equal(restPixels, toolIconRegion(tt, head)) {
		t.Fatal("Terminal icon did not return cleanly to rest after leaving hover")
	}
	tt.MoveTo(ui.Point{X: head.X + head.W/2, Y: head.Y + head.H/2})
	if !tt.FrameRequested() && tt.Timers() == 0 {
		t.Fatal("re-entering hover did not trigger a fresh one-shot micro-motion")
	}
	tt.Advance(500 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("second hover one-shot did not settle with zero pending frames")
	}
}

func TestToolCallAnimatedIconReduceMotionAndFallbackStayStatic(t *testing.T) {
	t.Run("ReduceMotion disables icon hover and running motion", func(t *testing.T) {
		busy := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(12)).Children(func() {
				theme.WithReducedMotion(ui.NewSignal(true), func() {
					toolcall.ToolCall(nil, toolcall.Options{
						Style:              toolcall.Outlined,
						Name:               prop.Str("Search"),
						Icon:               icons.Search(),
						Summary:            prop.Str("ToolCall"),
						Status:             prop.Str("Done"),
						HideStatusText:     prop.True,
						Busy:               busy.Get,
						Succeeded:          func() bool { return !busy.Get() },
						ActivityMarkerOnly: prop.True,
					})
				})
			})
		}, testkit.WithSize(460, 100), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester

		head, ok := tt.Find("Search ToolCall Done")
		if !ok {
			t.Fatal("missing Search card")
		}
		_ = toolIconRegion(tt, head)
		tt.MoveTo(ui.Point{X: head.X + head.W/2, Y: head.Y + head.H/2})
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatal("ReduceMotion card scheduled hover animation frames")
		}

		busy.Set(true)
		tt.Frame()
		run0 := toolIconRegion(tt, head)
		tt.Advance(350 * time.Millisecond)
		run1 := toolIconRegion(tt, head)
		if !bytes.Equal(run0, run1) {
			t.Fatal("ReduceMotion Search icon moved across running frames")
		}
	})

	t.Run("icon without recipe stays static on hover and running", func(t *testing.T) {
		busy := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(12)).Children(func() {
				toolcall.ToolCall(nil, toolcall.Options{
					Style:              toolcall.Outlined,
					Name:               prop.Str("Custom"),
					Icon:               icons.Box(),
					Summary:            prop.Str("fallback.tool"),
					Status:             prop.Str("Done"),
					HideStatusText:     prop.True,
					Busy:               busy.Get,
					Succeeded:          func() bool { return !busy.Get() },
					ActivityMarkerOnly: prop.True,
				})
			})
		}, testkit.WithSize(460, 100), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester

		head, ok := tt.Find("Custom fallback.tool Done")
		if !ok {
			t.Fatal("missing fallback card")
		}
		tt.MoveTo(ui.Point{X: head.X + head.W/2, Y: head.Y + head.H/2})
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatal("fallback Box icon scheduled hover animation frames")
		}

		busy.Set(true)
		tt.Frame()
		run0 := toolIconRegion(tt, head)
		tt.Advance(350 * time.Millisecond)
		run1 := toolIconRegion(tt, head)
		if !bytes.Equal(run0, run1) {
			t.Fatal("fallback Box icon moved during running state")
		}
	})
}

func TestToolCallAnimatedIconStopsWhenHiddenInactiveOrOffscreen(t *testing.T) {
	t.Run("hidden ancestor and inactive window stop frames", func(t *testing.T) {
		hidden := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(12)).Hidden(hidden).Children(func() {
				toolcall.ToolCall(nil, toolcall.Options{
					Style:              toolcall.Outlined,
					Name:               prop.Str("Approve"),
					Icon:               icons.Shield(),
					Summary:            prop.Str("go.mod"),
					Status:             prop.Str("Running"),
					HideStatusText:     prop.True,
					Busy:               prop.True,
					ActivityMarkerOnly: prop.True,
				})
			})
		}, testkit.WithSize(460, 100), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester

		if !tt.FrameRequested() && tt.Timers() == 0 {
			t.Fatal("visible active running card should schedule frames")
		}

		tt.SetWindowActive(false)
		tt.Frame()
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("inactive window still scheduled icon animation work: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
		}
		tt.SetWindowActive(true)
		tt.Frame()
		if !tt.FrameRequested() && tt.Timers() == 0 {
			t.Fatal("re-activated window did not resume icon animation")
		}

		tt.SetWindowHidden(true)
		tt.Frame()
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("hidden window still scheduled icon animation work: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
		}
		tt.SetWindowHidden(false)
		tt.Frame()

		hidden.Set(true)
		tt.Frame()
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("Hidden(true) subtree still scheduled icon animation work: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
		}
	})

	t.Run("offscreen card inside scroll viewport stops frames", func(t *testing.T) {
		sv := ui.NewScrollState()
		h := testkit.New(t, func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(sv).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Background(s.Palette.Background)).Children(func() {
					ui.Box().Style(s.Height(600))
					toolcall.ToolCall(nil, toolcall.Options{
						Style:              toolcall.Outlined,
						Name:               prop.Str("Web"),
						Icon:               icons.Globe(),
						Summary:            prop.Str("search docs"),
						Status:             prop.Str("Running"),
						HideStatusText:     prop.True,
						Busy:               prop.True,
						ActivityMarkerOnly: prop.True,
					})
				})
			})
		}, testkit.WithSize(460, 200), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester
		tt.Frame()
		tt.Frame()
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("offscreen running ToolCall below scroll fold scheduled work: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
		}
		before := tt.Stats()
		tt.Advance(250 * time.Millisecond)
		after := tt.Stats()
		if tt.FrameRequested() || tt.Timers() != 0 || after.Made != before.Made || after.Measured != before.Measured {
			t.Fatalf("offscreen running ToolCall renewed work: req=%v timers=%d Made=%d Measured=%d", tt.FrameRequested(), tt.Timers(), after.Made-before.Made, after.Measured-before.Measured)
		}
	})

	t.Run("folded Group stops child icon frames", func(t *testing.T) {
		group := toolcall.NewGroupState()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(12)).Children(func() {
				toolcall.Group(group, toolcall.GroupOptions{
					FollowingText: prop.True,
					Header: toolcall.Options{
						Name:           prop.Str("Tools"),
						Icon:           icons.Layers(),
						Succeeded:      prop.True,
						HideStatusText: prop.True,
					},
					Rows: func() {
						toolcall.ToolCall(nil, toolcall.Options{
							Name:               prop.Str("Command"),
							Icon:               icons.Terminal(),
							Summary:            prop.Str("go test ./..."),
							Status:             prop.Str("Running"),
							HideStatusText:     prop.True,
							Busy:               prop.True,
							ActivityMarkerOnly: prop.True,
						})
					},
				})
			})
		}, testkit.WithSize(460, 160), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester
		tt.Frame()
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("folded Group with running child scheduled work: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
		}
		before := tt.Stats()
		tt.Advance(250 * time.Millisecond)
		after := tt.Stats()
		if tt.FrameRequested() || tt.Timers() != 0 || after.Made != before.Made || after.Measured != before.Measured {
			t.Fatalf("folded Group renewed work: req=%v timers=%d Made=%d Measured=%d", tt.FrameRequested(), tt.Timers(), after.Made-before.Made, after.Measured-before.Measured)
		}
	})
}

func TestToolCallDynamicIconColor(t *testing.T) {
	base := s.RGB(80, 90, 100)
	color := ui.NewSignal(base)
	h := testkit.New(t, func() {
		toolcall.ToolCall(nil, toolcall.Options{
			Name: prop.Str("Read"), Status: prop.Str("Done"), Icon: icons.Layers(),
			IconColor: base, DynamicIconColor: color.Get,
		})
	}, testkit.WithSize(420, 100), testkit.WithReduceMotion(true))
	h.Frame()
	head := h.MustFind("Read  Done")
	before := toolIconRegion(h.Tester, head)
	color.Set(s.Palette.Accent)
	h.Frame()
	if bytes.Equal(before, toolIconRegion(h.Tester, head)) {
		t.Fatal("live color did not replace the static tint")
	}
	color.Set(base)
	h.Frame()
	if !bytes.Equal(before, toolIconRegion(h.Tester, head)) {
		t.Fatal("restoring the tint did not restore the leading icon")
	}
}
