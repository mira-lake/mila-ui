package card_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func toolIconRegion(tt *ui.Tester, head ui.Rect) []byte {
	// Leading 14 DIP icon sits at PaddingStart(10) inside the header.
	left := int(head.X) + 8
	top := int(head.Y + (head.H-14)/2 - 1)
	return regionPixels(tt, left, top, left+18, top+16)
}

func TestToolCallAnimatedIconIdleRunningAndSmoothSettle(t *testing.T) {
	open := false
	busy := false
	succeeded := true
	elapsed := "1.2 s"
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Background(c.Theme().Background).Padding(12).Children(func() {
			card.ToolCall(c.Key("compact"), &open, card.ToolCallOptions{
				Style:              card.ToolCallOutlined,
				Name:               "Compact",
				NameWidth:          84,
				Icon:               icons.Layers(),
				Summary:            "48k -> 14k tokens",
				Elapsed:            elapsed,
				Status:             "Done",
				HideStatusText:     true,
				Busy:               busy,
				Succeeded:          succeeded,
				ActivityMarkerOnly: true,
				Detail: func() {
					ui.Text(c, "Compacted context")
				},
			})
		})
	}, 460, 120)

	// 1. Resting state must request zero animation frames.
	if tt.FramePending() {
		t.Fatal("resting ToolCall scheduled animation frames on initial mount")
	}
	head, ok := tt.Find("Compact 48k -> 14k tokens Done 1.2 s")
	if !ok {
		t.Fatal("missing resting ToolCall header")
	}
	idlePixels := toolIconRegion(tt, head)

	// 2. Enter Running state: icon must animate continuously across frames.
	busy = true
	succeeded = false
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("running ToolCall with animated Layers icon did not schedule animation frames")
	}
	tt.Advance(560 * time.Millisecond)
	midRunningPixels := toolIconRegion(tt, head)
	if bytes.Equal(idlePixels, midRunningPixels) {
		t.Fatal("running Layers icon pixels did not change from idle frame")
	}

	// Rebuilds (e.g. elapsed updates) must keep the icon advancing smoothly.
	elapsed = "1.8 s"
	tt.Frame()
	tt.Advance(220 * time.Millisecond)
	laterRunningPixels := toolIconRegion(tt, head)
	if bytes.Equal(midRunningPixels, laterRunningPixels) {
		t.Fatal("running Layers icon stopped advancing after view rebuild")
	}

	// 3. Stop Running at a non-rest phase: icon settles smoothly back to static.
	busy = false
	succeeded = true
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("stopping running ToolCall did not schedule smooth settle frames")
	}
	// Let both the 210ms icon settle and 680ms Transition check handoff complete.
	tt.Advance(800 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("ToolCall still had pending frames after icon settle and Transition handoff completed")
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
	// Header-only resting card (expanded == nil) must still play a single hover pulse.
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Background(c.Theme().Background).Padding(12).Children(func() {
			card.ToolCall(c.Key("term"), nil, card.ToolCallOptions{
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
	}, 460, 100)

	if tt.FramePending() {
		t.Fatal("resting header-only ToolCall scheduled frames before hover")
	}
	head, ok := tt.Find("Command go test ./ui/card Done")
	if !ok {
		t.Fatal("missing header-only ToolCall")
	}
	restPixels := toolIconRegion(tt, head)

	// Move pointer onto header to trigger the single-shot hover animation.
	tt.Move(head.X+head.W/2, head.Y+head.H/2)
	if !tt.FramePending() {
		t.Fatal("hovering resting ToolCall with Terminal icon did not start one-shot micro-motion")
	}
	tt.Advance(120 * time.Millisecond)
	midHoverPixels := toolIconRegion(tt, head)
	if bytes.Equal(restPixels, midHoverPixels) {
		t.Fatal("hovering Terminal icon did not visibly animate mid-pulse")
	}

	// Once the ~420ms pulse completes, frames MUST stop even while pointer stays hovered.
	tt.Advance(400 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("ToolCall kept scheduling animation frames after hover one-shot finished")
	}
	afterHoverPixels := toolIconRegion(tt, head)
	if !bytes.Equal(restPixels, afterHoverPixels) {
		t.Fatal("Terminal icon did not return cleanly to rest after hover one-shot")
	}

	// Moving away and hovering again must trigger one fresh pulse.
	tt.Move(2, 2)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("moving pointer away scheduled unexpected frames")
	}
	tt.Move(head.X+head.W/2, head.Y+head.H/2)
	if !tt.FramePending() {
		t.Fatal("re-entering hover did not trigger a fresh one-shot micro-motion")
	}
	tt.Advance(500 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("second hover one-shot did not settle with zero pending frames")
	}
}

func TestToolCallAnimatedIconReduceMotionAndFallbackStayStatic(t *testing.T) {
	t.Run("ReduceMotion disables icon hover and running motion", func(t *testing.T) {
		busy := false
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Background(c.Theme().Background).Padding(12).Children(func() {
				card.ToolCall(c.Key("search"), nil, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Search",
					Icon:               icons.Search(),
					Summary:            "ToolCall",
					Status:             "Done",
					HideStatusText:     true,
					Busy:               busy,
					Succeeded:          !busy,
					ActivityMarkerOnly: true,
					ReduceMotion:       true,
				})
			})
		}, 460, 100)

		head, ok := tt.Find("Search ToolCall Done")
		if !ok {
			t.Fatal("missing Search card")
		}
		restPixels := toolIconRegion(tt, head)
		tt.Move(head.X+head.W/2, head.Y+head.H/2)
		if tt.FramePending() {
			t.Fatal("ReduceMotion card scheduled hover animation frames")
		}

		// Even when Busy, the left 14 DIP icon stays static (tint shifts to info mark,
		// and does not change between consecutive running frames).
		busy = true
		tt.Frame()
		run0 := toolIconRegion(tt, head)
		tt.Advance(350 * time.Millisecond)
		run1 := toolIconRegion(tt, head)
		if !bytes.Equal(run0, run1) {
			t.Fatal("ReduceMotion Search icon moved across running frames")
		}
		_ = restPixels
	})

	t.Run("icon without recipe stays static on hover and running", func(t *testing.T) {
		busy := false
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Background(c.Theme().Background).Padding(12).Children(func() {
				card.ToolCall(c.Key("box"), nil, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Custom",
					Icon:               icons.Box(),
					Summary:            "fallback.tool",
					Status:             "Done",
					HideStatusText:     true,
					Busy:               busy,
					Succeeded:          !busy,
					ActivityMarkerOnly: true,
				})
			})
		}, 460, 100)

		head, ok := tt.Find("Custom fallback.tool Done")
		if !ok {
			t.Fatal("missing fallback card")
		}
		tt.Move(head.X+head.W/2, head.Y+head.H/2)
		if tt.FramePending() {
			t.Fatal("fallback Box icon scheduled hover animation frames")
		}

		busy = true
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
		hidden := false
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			col := ui.Column(c).Fill().Background(c.Theme().Background).Padding(12)
			if hidden {
				col.Hidden(true)
			}
			col.Children(func() {
				card.ToolCall(c.Key("shield"), nil, card.ToolCallOptions{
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
		}, 460, 100)

		if !tt.FramePending() {
			t.Fatal("visible active running card should schedule frames")
		}

		tt.SetWindowActive(false)
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("inactive window still scheduled icon animation frames")
		}
		tt.SetWindowActive(true)
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("re-activated window did not resume icon animation")
		}

		tt.SetWindowHidden(true)
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("hidden window still scheduled icon animation frames")
		}
		tt.SetWindowHidden(false)
		tt.Frame()

		hidden = true
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("Hidden(true) subtree still scheduled icon animation frames")
		}
	})

	t.Run("offscreen card inside scroll viewport stops frames", func(t *testing.T) {
		var sv ui.ScrollState
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Scroll(c.Key("sc")).Fill().TrackScroll(&sv).Children(func() {
				ui.Column(c).FillWidth().Background(c.Theme().Background).Children(func() {
					ui.Box(c).Height(600)
					card.ToolCall(c.Key("offscreen"), nil, card.ToolCallOptions{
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
		}, 460, 200)

		if tt.FramePending() {
			t.Fatal("offscreen running ToolCall below scroll fold scheduled animation frames")
		}
	})

	t.Run("folded ToolGroup stops child icon frames", func(t *testing.T) {
		var group card.ToolGroupState
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Background(c.Theme().Background).Padding(12).Children(func() {
				card.ToolGroup(c.Key("grp"), &group, card.ToolGroupOptions{
					FollowingText: true,
					Header: card.ToolCallOptions{
						Name:           "Tools",
						Icon:           icons.Layers(),
						Succeeded:      true,
						HideStatusText: true,
					},
					Rows: func() {
						card.ToolCall(c.Key("child"), nil, card.ToolCallOptions{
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
		}, 460, 160)

		if tt.FramePending() {
			t.Fatal("folded ToolGroup with running child scheduled animation frames")
		}
	})
}

func TestToolCallAnimatedIconRetiresStateAcrossStaticOrNilFallback(t *testing.T) {
	t.Run("animated running -> static fallback idle -> animated idle has no stale settle", func(t *testing.T) {
		icon := icons.Terminal()
		busy := true
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Background(c.Theme().Background).Padding(12).Children(func() {
				card.ToolCall(c.Key("swap"), nil, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Command",
					Icon:               icon,
					Summary:            "go test",
					Status:             "Running",
					HideStatusText:     true,
					Busy:               busy,
					Succeeded:          !busy,
					ActivityMarkerOnly: true,
				})
			})
		}, 460, 100)

		if !tt.FramePending() {
			t.Fatal("initial running Terminal card did not schedule frames")
		}
		tt.Advance(420 * time.Millisecond)

		// Swap to non-animated icon and end busy; let Transition handoff finish cleanly.
		icon = icons.Box()
		busy = false
		tt.Frame()
		tt.Advance(800 * time.Millisecond)
		if tt.FramePending() {
			t.Fatal("settled static Box fallback still had pending frames")
		}

		// Swap back to Terminal while still idle: must NOT replay a stale settle.
		icon = icons.Terminal()
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("returning from static fallback to idle Terminal scheduled a stale settle animation")
		}
	})

	t.Run("animated running -> nil fallback -> animated running starts fresh phase", func(t *testing.T) {
		icon := icons.Terminal()
		busy := true
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Background(c.Theme().Background).Padding(12).Children(func() {
				card.ToolCall(c.Key("nil-swap"), nil, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Command",
					Icon:               icon,
					Summary:            "go test",
					Status:             "Running",
					HideStatusText:     true,
					Busy:               busy,
					Succeeded:          !busy,
					ActivityMarkerOnly: true,
				})
			})
		}, 460, 100)

		tt.Advance(450 * time.Millisecond)
		icon = nil
		busy = false
		tt.Frame()
		tt.Advance(800 * time.Millisecond)
		if tt.FramePending() {
			t.Fatal("settled nil fallback still had pending frames")
		}

		// Returning to idle Terminal must stay idle with zero frames.
		icon = icons.Terminal()
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("returning from nil fallback to idle Terminal scheduled stale frames")
		}

		// Re-entering running must start cleanly and advance.
		busy = true
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("re-entering running after nil fallback did not schedule frames")
		}
	})

	t.Run("hovering -> static fallback while hovered -> back to animated does not double-fire", func(t *testing.T) {
		icon := icons.Terminal()
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Background(c.Theme().Background).Padding(12).Children(func() {
				card.ToolCall(c.Key("hover-swap"), nil, card.ToolCallOptions{
					Style:          card.ToolCallOutlined,
					Name:           "Command",
					Icon:           icon,
					Summary:        "go test",
					Status:         "Done",
					HideStatusText: true,
					Succeeded:      true,
				})
			})
		}, 460, 100)

		head, ok := tt.Find("Command go test Done")
		if !ok {
			t.Fatal("missing card header")
		}
		tt.Move(head.X+head.W/2, head.Y+head.H/2)
		if !tt.FramePending() {
			t.Fatal("initial hover did not trigger pulse")
		}

		// Swap to Box mid-hover while pointer remains over the header.
		icon = icons.Box()
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("static Box fallback scheduled frames while hovered")
		}

		// Swap back to Terminal while pointer is still parked on header: must not re-fire.
		icon = icons.Terminal()
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("swapping back to Terminal while already hovered erroneously re-fired hover pulse")
		}

		// Leaving and re-entering must trigger one fresh pulse cleanly.
		tt.Move(2, 2)
		tt.Frame()
		tt.Move(head.X+head.W/2, head.Y+head.H/2)
		if !tt.FramePending() {
			t.Fatal("re-entering hover after fallback swap did not trigger fresh pulse")
		}
		tt.Advance(500 * time.Millisecond)
		if tt.FramePending() {
			t.Fatal("hover pulse did not stop cleanly")
		}
	})
}
