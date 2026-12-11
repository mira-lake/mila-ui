package card_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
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
			card.ToolCall(open, card.ToolCallOptions{
				Style:              card.ToolCallOutlined,
				Name:               "Compact",
				NameWidth:          84,
				Icon:               icons.Layers(),
				Summary:            "48k -> 14k tokens",
				ElapsedFunc:        elapsed.Get,
				Status:             "Done",
				HideStatusText:     true,
				BusyFunc:           busy.Get,
				SucceededFunc:      succeeded.Get,
				ActivityMarkerOnly: true,
				Detail: func() {
					ui.Text("Compacted context")
				},
			})
		})
	}, testkit.WithSize(460, 120), testkit.WithMode(theme.AppearanceDark))
	tt := h.Tester

	// 1. Resting state must request zero animation frames.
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

func TestToolCallAnimatedIconHoverOneShotStopsCleanly(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(12)).Children(func() {
			card.ToolCall(nil, card.ToolCallOptions{
				Style:          card.ToolCallOutlined,
				Name:           "Command",
				NameWidth:      84,
				Icon:           icons.Terminal(),
				Summary:        "go test ./ui/card",
				Status:         "Done",
				HideStatusText: true,
				Succeeded:      true,
			})
		})
	}, testkit.WithSize(460, 100), testkit.WithMode(theme.AppearanceDark))
	tt := h.Tester

	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("resting header-only ToolCall scheduled frames before hover")
	}
	head, ok := tt.Find("Command go test ./ui/card Done")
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
	if !bytes.Equal(restPixels, afterHoverPixels) {
		t.Fatal("Terminal icon did not return cleanly to rest after hover one-shot")
	}

	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("moving pointer away scheduled unexpected frames")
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
				card.ToolCall(nil, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Search",
					Icon:               icons.Search(),
					Summary:            "ToolCall",
					Status:             "Done",
					HideStatusText:     true,
					BusyFunc:           busy.Get,
					SucceededFunc:      func() bool { return !busy.Get() },
					ActivityMarkerOnly: true,
					ReduceMotion:       true,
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
				card.ToolCall(nil, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Custom",
					Icon:               icons.Box(),
					Summary:            "fallback.tool",
					Status:             "Done",
					HideStatusText:     true,
					BusyFunc:           busy.Get,
					SucceededFunc:      func() bool { return !busy.Get() },
					ActivityMarkerOnly: true,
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
				card.ToolCall(nil, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Approve",
					Icon:               icons.Shield(),
					Summary:            "go.mod",
					Status:             "Running",
					HideStatusText:     true,
					Busy:               true,
					ActivityMarkerOnly: true,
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
					card.ToolCall(nil, card.ToolCallOptions{
						Style:              card.ToolCallOutlined,
						Name:               "Web",
						Icon:               icons.Globe(),
						Summary:            "search docs",
						Status:             "Running",
						HideStatusText:     true,
						Busy:               true,
						ActivityMarkerOnly: true,
					})
				})
			})
		}, testkit.WithSize(460, 200), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester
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

	t.Run("folded ToolGroup stops child icon frames", func(t *testing.T) {
		group := card.NewToolGroupState()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(12)).Children(func() {
				card.ToolGroup(group, card.ToolGroupOptions{
					FollowingText: true,
					Header: card.ToolCallOptions{
						Name:           "Tools",
						Icon:           icons.Layers(),
						Succeeded:      true,
						HideStatusText: true,
					},
					Rows: func() {
						card.ToolCall(nil, card.ToolCallOptions{
							Name:               "Command",
							Icon:               icons.Terminal(),
							Summary:            "go test ./...",
							Status:             "Running",
							HideStatusText:     true,
							Busy:               true,
							ActivityMarkerOnly: true,
						})
					},
				})
			})
		}, testkit.WithSize(460, 160), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester
		tt.Frame()
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("folded ToolGroup with running child scheduled work: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
		}
		before := tt.Stats()
		tt.Advance(250 * time.Millisecond)
		after := tt.Stats()
		if tt.FrameRequested() || tt.Timers() != 0 || after.Made != before.Made || after.Measured != before.Measured {
			t.Fatalf("folded ToolGroup renewed work: req=%v timers=%d Made=%d Measured=%d", tt.FrameRequested(), tt.Timers(), after.Made-before.Made, after.Measured-before.Measured)
		}
	})
}

func TestToolCallAnimatedIconRetiresStateAcrossStaticOrNilFallback(t *testing.T) {
	t.Run("animated running -> static fallback idle -> animated idle has no stale settle", func(t *testing.T) {
		icon := ui.NewSignal(icons.Terminal())
		busy := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(12)).Children(func() {
				card.ToolCall(nil, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Command",
					IconFunc:           icon.Get,
					Summary:            "go test",
					Status:             "Running",
					HideStatusText:     true,
					BusyFunc:           busy.Get,
					SucceededFunc:      func() bool { return !busy.Get() },
					ActivityMarkerOnly: true,
				})
			})
		}, testkit.WithSize(460, 100), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester

		if !tt.FrameRequested() && tt.Timers() == 0 {
			t.Fatal("initial running Terminal card did not schedule frames")
		}
		tt.Advance(420 * time.Millisecond)

		icon.Set(icons.Box())
		busy.Set(false)
		tt.Frame()
		tt.Advance(800 * time.Millisecond)
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("settled static Box fallback still had pending work: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
		}

		icon.Set(icons.Terminal())
		tt.Frame()
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("returning from static fallback to idle Terminal scheduled a stale settle animation: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
		}
	})

	t.Run("animated running -> nil fallback -> animated running starts fresh phase", func(t *testing.T) {
		icon := ui.NewSignal(icons.Terminal())
		busy := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(12)).Children(func() {
				card.ToolCall(nil, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Command",
					IconFunc:           icon.Get,
					Summary:            "go test",
					Status:             "Running",
					HideStatusText:     true,
					BusyFunc:           busy.Get,
					SucceededFunc:      func() bool { return !busy.Get() },
					ActivityMarkerOnly: true,
				})
			})
		}, testkit.WithSize(460, 100), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester

		tt.Advance(450 * time.Millisecond)
		icon.Set(nil)
		busy.Set(false)
		tt.Frame()
		tt.Advance(800 * time.Millisecond)
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatal("settled nil fallback still had pending frames")
		}

		icon.Set(icons.Terminal())
		tt.Frame()
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatal("returning from nil fallback to idle Terminal scheduled stale frames")
		}

		busy.Set(true)
		tt.Frame()
		if !tt.FrameRequested() && tt.Timers() == 0 {
			t.Fatal("re-entering running after nil fallback did not schedule frames")
		}
	})

	t.Run("hovering -> static fallback while hovered -> back to animated does not double-fire", func(t *testing.T) {
		icon := ui.NewSignal(icons.Terminal())
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(12)).Children(func() {
				card.ToolCall(nil, card.ToolCallOptions{
					Style:          card.ToolCallOutlined,
					Name:           "Command",
					IconFunc:       icon.Get,
					Summary:        "go test",
					Status:         "Done",
					HideStatusText: true,
					Succeeded:      true,
				})
			})
		}, testkit.WithSize(460, 100), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester

		head, ok := tt.Find("Command go test Done")
		if !ok {
			t.Fatal("missing card header")
		}
		tt.MoveTo(ui.Point{X: head.X + head.W/2, Y: head.Y + head.H/2})
		if !tt.FrameRequested() && tt.Timers() == 0 {
			t.Fatal("initial hover did not trigger pulse")
		}

		icon.Set(icons.Box())
		tt.Frame()
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatal("static Box fallback scheduled frames while hovered")
		}

		icon.Set(icons.Terminal())
		tt.Frame()
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatal("swapping back to Terminal while already hovered erroneously re-fired hover pulse")
		}

		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Frame()
		tt.MoveTo(ui.Point{X: head.X + head.W/2, Y: head.Y + head.H/2})
		if !tt.FrameRequested() && tt.Timers() == 0 {
			t.Fatal("re-entering hover after fallback swap did not trigger fresh pulse")
		}
		tt.Advance(500 * time.Millisecond)
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatal("hover pulse did not stop cleanly")
		}
	})
}
