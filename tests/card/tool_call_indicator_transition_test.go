package card_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func regionPixels(tt *ui.Tester, left, top, right, bottom int) []byte {
	im := tt.Image()
	left = max(0, min(left, im.Rect.Dx()))
	right = max(left, min(right, im.Rect.Dx()))
	top = max(0, min(top, im.Rect.Dy()))
	bottom = max(top, min(bottom, im.Rect.Dy()))
	out := make([]byte, 0, (bottom-top)*(right-left)*4)
	for y := top; y < bottom; y++ {
		i, j := im.PixOffset(left, y), im.PixOffset(right, y)
		out = append(out, im.Pix[i:j]...)
	}
	return out
}

func TestToolCallDotMatrixMarkerOnlyVisibilityAndSemantics(t *testing.T) {
	t.Run("marker-only keeps motion in trailing 16-DIP slot and respects reduced/inactive", func(t *testing.T) {
		for _, reduced := range []bool{false, true} {
			builds := 0
			tt := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Fill().Background(c.Theme().Background).Padding(12).Children(func() {
					card.ToolCall(c.Key("cmd"), nil, card.ToolCallOptions{
						Style:              card.ToolCallOutlined,
						Name:               "Command",
						Icon:               icons.Terminal(),
						Summary:            "go test ./ui/card",
						Status:             "Running",
						HideStatusText:     true,
						Busy:               true,
						ActivityIndicator:  spinner.DotMatrix,
						ActivityMarkerOnly: true,
					})
				})
			}, 420, 80, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})

			head, ok := tt.Find("Command go test ./ui/card Running")
			if !ok {
				t.Fatal("missing running header")
			}
			leftIconBefore := regionPixels(tt, int(head.X)+6, int(head.Y)+4, int(head.X)+28, int(head.Y+head.H)-4)
			topEdgeBefore := regionPixels(tt, int(head.X)+16, int(head.Y)-1, int(head.X+head.W)-32, int(head.Y)+2)
			slotBefore := regionPixels(tt, int(head.X+head.W)-45, int(head.Y)+4, int(head.X+head.W)-25, int(head.Y+head.H)-4)
			beforeBuilds := builds

			tt.Advance(300 * time.Millisecond)
			if builds != beforeBuilds {
				t.Fatalf("reduced=%v: DotMatrix paint frames rebuilt view (%d -> %d)", reduced, beforeBuilds, builds)
			}
			leftIconAfter := regionPixels(tt, int(head.X)+6, int(head.Y)+4, int(head.X)+28, int(head.Y+head.H)-4)
			topEdgeAfter := regionPixels(tt, int(head.X)+16, int(head.Y)-1, int(head.X+head.W)-32, int(head.Y)+2)
			slotAfter := regionPixels(tt, int(head.X+head.W)-45, int(head.Y)+4, int(head.X+head.W)-25, int(head.Y+head.H)-4)

			if !bytes.Equal(leftIconBefore, leftIconAfter) {
				t.Fatal("left 14-DIP tool icon changed pixels during running state")
			}
			if !bytes.Equal(topEdgeBefore, topEdgeAfter) {
				t.Fatal("ActivityMarkerOnly painted perimeter outline motion")
			}
			if reduced {
				if !bytes.Equal(slotBefore, slotAfter) || tt.FramePending() {
					t.Fatalf("reduced-motion DotMatrix animated or scheduled frames (pending=%v)", tt.FramePending())
				}
				continue
			}
			if bytes.Equal(slotBefore, slotAfter) || !tt.FramePending() {
				t.Fatalf("regular DotMatrix did not animate in trailing slot (pending=%v)", tt.FramePending())
			}

			// Window inactive & hidden must stop frame scheduling completely.
			for _, pause := range []func(){func() { tt.SetWindowActive(false) }, func() { tt.SetWindowHidden(true) }} {
				pause()
				tt.Advance(300 * time.Millisecond)
				if tt.FramePending() {
					t.Fatal("hidden/inactive ToolCall DotMatrix kept scheduling frames")
				}
				tt.SetWindowActive(true)
				tt.SetWindowHidden(false)
				tt.Frame()
				if !tt.FramePending() {
					t.Fatal("restored ToolCall DotMatrix did not resume")
				}
			}
		}
	})

	t.Run("scrolled offscreen stops scheduling frames", func(t *testing.T) {
		var scroll ui.ScrollState
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Scroll(c).Fill().TrackScroll(&scroll).Children(func() {
				ui.Column(c).FillWidth().Padding(8).Gap(8).Children(func() {
					card.ToolCall(c.Key("top-running"), nil, card.ToolCallOptions{
						Style:              card.ToolCallOutlined,
						Name:               "Command",
						Icon:               icons.Terminal(),
						Summary:            "go test ./ui/spinner",
						Status:             "Running",
						HideStatusText:     true,
						Busy:               true,
						ActivityIndicator:  spinner.DotMatrix,
						ActivityMarkerOnly: true,
					})
					ui.Box(c).FillWidth().Height(900)
				})
			})
		}, 380, 120)
		tt.Advance(120 * time.Millisecond)
		if !tt.FramePending() {
			t.Fatal("visible DotMatrix card should schedule frames")
		}
		// Scroll completely past the running card.
		scroll.Y = 400
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		if tt.FramePending() {
			t.Fatal("offscreen DotMatrix card kept scheduling frames")
		}
		// Scroll back into view and verify animation resumes.
		scroll.Y = 0
		tt.Frame()
		tt.Advance(120 * time.Millisecond)
		if !tt.FramePending() {
			t.Fatal("scrolled-back DotMatrix card did not resume")
		}
	})

	t.Run("folded ToolGroup stops child DotMatrix frames", func(t *testing.T) {
		var group card.ToolGroupState
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(8).Children(func() {
				card.ToolGroup(c.Key("grp"), &group, card.ToolGroupOptions{
					Header: card.ToolCallOptions{
						Name:           "Execution",
						Succeeded:      true,
						HideStatusText: true,
					},
					Rows: func() {
						card.ToolCall(c.Key("child"), nil, card.ToolCallOptions{
							Name:               "Command",
							Icon:               icons.Terminal(),
							Summary:            "go test",
							Busy:               true,
							ActivityIndicator:  spinner.DotMatrix,
							ActivityMarkerOnly: true,
							HideStatusText:     true,
						})
					},
				})
			})
		}, 400, 160)
		tt.Advance(120 * time.Millisecond)
		if !tt.FramePending() {
			t.Fatal("expanded group child DotMatrix should schedule frames")
		}
		// Fold the group via its header disclosure.
		mark, ok := tt.AccessByRole(ui.RoleDisclosure, "Execution")
		if !ok {
			t.Fatal("missing group header")
		}
		tt.ClickAt(mark.Bounds.X+16, mark.Bounds.Y+mark.Bounds.H/2)
		tt.Advance(400 * time.Millisecond)
		if tt.FramePending() {
			t.Fatal("folded ToolGroup kept scheduling frames for hidden child DotMatrix")
		}
	})

	t.Run("dedicated retry, compaction and attention semantics remain unchanged", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			opt  card.ToolCallOptions
		}{
			{"retry", card.ToolCallOptions{Name: "Retry", Summary: "Attempt 2", Status: "Retrying", Busy: true, RetryField: true, HideStatusText: true}},
			{"compaction", card.ToolCallOptions{Name: "Compact", Summary: "Context", Status: "Running", Busy: true, CompactionField: true, HideStatusText: true}},
			{"attention", card.ToolCallOptions{Name: "Permission", Summary: "rm -rf tmp", Status: "Waiting", Attention: true}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				var variant spinner.Variant
				tt := ui.NewTesterWith(func(c *ui.Context) {
					o := tc.opt
					o.ActivityIndicator = variant
					ui.Column(c).Fill().Padding(12).Children(func() {
						card.ToolCall(c.Key("row"), nil, o)
					})
				}, 360, 72, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				variant = spinner.Arc
				tt.Frame()
				arcPix := bytes.Clone(tt.Image().Pix)
				variant = spinner.DotMatrix
				tt.Frame()
				if !bytes.Equal(arcPix, tt.Image().Pix) {
					t.Fatalf("%s card changed pixels when ActivityIndicator=DotMatrix was passed", tc.name)
				}
			})
		}
	})
}

func TestToolCallTransitionStatusHandoffAndSummaryRoll(t *testing.T) {
	for _, startVariant := range []spinner.Variant{spinner.DotMatrix, spinner.Arc} {
		t.Run(fmt.Sprintf("from-variant=%d/success-check-handoff-and-roll", startVariant), func(t *testing.T) {
			open := true
			busy := true
			succeeded := false
			summary := "Running tests..."
			elapsed := "1.0 s"
			output := "line 1"
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Fill().Background(c.Theme().Background).Padding(12).Children(func() {
					card.ToolCall(c.Key("run"), &open, card.ToolCallOptions{
						Style:              card.ToolCallOutlined,
						Name:               "Command",
						NameWidth:          84,
						Icon:               icons.Terminal(),
						Summary:            summary,
						Elapsed:            elapsed,
						Status:             "Running",
						HideStatusText:     true,
						Busy:               busy,
						Succeeded:          succeeded,
						ActivityIndicator:  startVariant,
						ActivityMarkerOnly: true,
						Detail: func() {
							ui.Text(c, output).Height(48)
						},
					})
				})
			}, 460, 150)

			nameBefore, ok1 := tt.Find("Command")
			elapsedBefore, ok2 := tt.Find("1.0 s")
			if !ok1 || !ok2 {
				t.Fatalf("missing initial header elements: name=%v elapsed=%v", ok1, ok2)
			}
			// Streaming detail + elapsed ticks while running must NOT trigger summary roll.
			elapsed = "1.4 s"
			output = "line 1\nline 2"
			tt.Frame()
			tt.Advance(80 * time.Millisecond)

			// Capture running status slot before completion.
			headRect, ok := tt.Find("Command Running tests... Running 1.4 s")
			if !ok {
				t.Fatal("missing running header")
			}
			slotRunning := regionPixels(tt, int(headRect.X+headRect.W)-44, int(headRect.Y)+2, int(headRect.X+headRect.W)-22, int(headRect.Y+headRect.H)-2)

			// Complete with new summary text.
			busy = false
			succeeded = true
			summary = "Tests passed · 49 checks"
			elapsed = "2.0 s"
			tt.Frame()
			if !open {
				t.Fatal("completing a running card collapsed its open detail")
			}

			// Mid-roll (~90 ms): summary is mid-transition, accessibility still exposes new label once.
			tt.Advance(90 * time.Millisecond)
			summaryMid := regionPixels(tt, int(nameBefore.X+nameBefore.W), int(headRect.Y)+2, int(elapsedBefore.X)-6, int(headRect.Y+headRect.H)-2)
			if !tt.HasText("Tests passed · 49 checks") {
				t.Fatal("missing new summary during roll")
			}
			if _, ok := tt.Access("Running tests..."); ok {
				t.Fatal("outgoing ghost summary remained exposed in accessibility tree")
			}
			if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Command Tests passed · 49 checks Running 2.0 s"); !ok {
				t.Fatal("missing updated disclosure accessibility label during roll")
			}
			// Name and elapsed must stay anchored (no layout shift).
			nameMid, _ := tt.Find("Command")
			elapsedMid, _ := tt.Find("2.0 s")
			if nameMid != nameBefore {
				t.Fatalf("tool name shifted during roll: before=%v mid=%v", nameBefore, nameMid)
			}
			if elapsedMid.Y != elapsedBefore.Y || elapsedMid.X+elapsedMid.W != elapsedBefore.X+elapsedBefore.W {
				t.Fatalf("elapsed trailing edge/baseline shifted: before=%v mid=%v", elapsedBefore, elapsedMid)
			}

			// Hold beat (~280 ms total): green check beat visible in status slot.
			tt.Advance(190 * time.Millisecond)
			slotCheck := regionPixels(tt, int(headRect.X+headRect.W)-44, int(headRect.Y)+2, int(headRect.X+headRect.W)-22, int(headRect.Y+headRect.H)-2)

			// Settle completely (~850 ms total).
			tt.Advance(580 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("completed ToolCall kept scheduling frames after Transition handoff")
			}
			summarySettled := regionPixels(tt, int(nameBefore.X+nameBefore.W), int(headRect.Y)+2, int(elapsedBefore.X)-6, int(headRect.Y+headRect.H)-2)
			slotSettled := regionPixels(tt, int(headRect.X+headRect.W)-44, int(headRect.Y)+2, int(headRect.X+headRect.W)-22, int(headRect.Y+headRect.H)-2)

			if bytes.Equal(summaryMid, summarySettled) {
				t.Fatal("summary roll did not animate between mid-frame and settled")
			}
			if bytes.Equal(slotCheck, slotRunning) || bytes.Equal(slotCheck, slotSettled) {
				t.Fatal("success status handoff did not display the intermediate check beat before settling")
			}

			// Plain repaints and elapsed updates after settling must NOT re-trigger rolling.
			still := bytes.Clone(tt.Image().Pix)
			tt.Frame()
			if tt.FramePending() || !bytes.Equal(still, tt.Image().Pix) {
				t.Fatal("plain repaint re-triggered summary roll or status handoff")
			}

			// Replay (Busy -> Succeeded again) must run handoff cleanly a second time.
			busy = true
			succeeded = false
			summary = "Running tests..."
			tt.Frame()
			tt.Advance(120 * time.Millisecond)
			busy = false
			succeeded = true
			summary = "Tests passed · 49 checks"
			tt.Frame()
			tt.Advance(260 * time.Millisecond)
			slotReplayCheck := regionPixels(tt, int(headRect.X+headRect.W)-44, int(headRect.Y)+2, int(headRect.X+headRect.W)-22, int(headRect.Y+headRect.H)-2)
			if bytes.Equal(slotReplayCheck, slotSettled) {
				t.Fatal("replayed completion did not play the check handoff")
			}
			tt.Advance(600 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("replayed completion did not settle")
			}
		})
	}

	t.Run("identical summary settles in place without rolling", func(t *testing.T) {
		busy := true
		succeeded := false
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Background(c.Theme().Background).Padding(12).Children(func() {
				card.ToolCall(c.Key("same"), nil, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Command",
					NameWidth:          84,
					Icon:               icons.Terminal(),
					Summary:            "go test ./ui/card",
					HideStatusText:     true,
					Busy:               busy,
					Succeeded:          succeeded,
					ActivityIndicator:  spinner.DotMatrix,
					ActivityMarkerOnly: true,
				})
			})
		}, 420, 80)
		nameRect, _ := tt.Find("Command")
		headRect, _ := tt.Find("Command go test ./ui/card")
		summaryBefore := regionPixels(tt, int(nameRect.X+nameRect.W), int(headRect.Y)+2, int(headRect.X+headRect.W)-44, int(headRect.Y+headRect.H)-2)

		busy = false
		succeeded = true
		tt.Frame()
		tt.Advance(80 * time.Millisecond)
		summaryDuring := regionPixels(tt, int(nameRect.X+nameRect.W), int(headRect.Y)+2, int(headRect.X+headRect.W)-44, int(headRect.Y+headRect.H)-2)
		if !bytes.Equal(summaryBefore, summaryDuring) {
			t.Fatal("identical summary text rolled when it should have updated in place")
		}
		tt.Advance(750 * time.Millisecond)
		if tt.FramePending() {
			t.Fatal("identical-summary completion did not settle")
		}
	})

	t.Run("failed, canceled and interrupted handoff directly and roll status text", func(t *testing.T) {
		for _, tc := range []struct {
			name       string
			failed     bool
			statusIcon *ui.SVG
			endStatus  string
			endSummary string
		}{
			{"failed", true, nil, "Failed", "2 fixtures failed"},
			{"canceled", false, icons.CircleSlash(), "Canceled", "Canceled by user"},
			{"interrupted", false, icons.CirclePause(), "Interrupted", "Interrupted before completion on a very long narrow path"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				busy := true
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(true))
					ui.Column(c).Fill().Background(c.Theme().Background).Padding(8).Children(func() {
						o := card.ToolCallOptions{
							Style:              card.ToolCallOutlined,
							Name:               "Command",
							NameWidth:          72,
							Icon:               icons.Terminal(),
							Elapsed:            "1.2 s",
							Busy:               busy,
							ActivityIndicator:  spinner.DotMatrix,
							ActivityMarkerOnly: true,
						}
						if busy {
							o.Summary = "Running narrow workspace operation..."
							o.Status = "Running"
						} else {
							o.Summary = tc.endSummary
							o.Status = tc.endStatus
							o.Failed = tc.failed
							o.StatusIcon = tc.statusIcon
						}
						card.ToolCall(c.Key("term"), nil, o)
					})
				}, 340, 72)

				busy = false
				tt.Frame()
				tt.Advance(90 * time.Millisecond)
				if !tt.HasText(tc.endStatus) {
					t.Fatalf("missing new status %q during roll, got texts=%v", tc.endStatus, tt.Texts())
				}
				if _, ok := tt.Access("Running"); ok {
					t.Fatalf("outgoing ghost status %q remained exposed in accessibility tree", "Running")
				}
				if _, ok := tt.Access("Running narrow workspace operation..."); ok {
					t.Fatal("outgoing ghost summary remained exposed in accessibility tree")
				}
				tt.Advance(260 * time.Millisecond)
				if tt.FramePending() {
					t.Fatalf("%s direct handoff did not settle within 350 ms", tc.name)
				}
			})
		}
	})

	t.Run("reduced motion switches directly with zero pending frames", func(t *testing.T) {
		busy := true
		succeeded := false
		summary := "Running tests..."
		tt := ui.NewTesterWith(func(c *ui.Context) {
			card.ToolCall(c.Key("reduced"), nil, card.ToolCallOptions{
				Style:              card.ToolCallOutlined,
				Name:               "Command",
				Icon:               icons.Terminal(),
				Summary:            summary,
				HideStatusText:     true,
				Busy:               busy,
				Succeeded:          succeeded,
				ActivityIndicator:  spinner.DotMatrix,
				ActivityMarkerOnly: true,
			})
		}, 420, 72, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		if tt.FramePending() {
			t.Fatal("reduced motion running DotMatrix scheduled frames")
		}
		busy = false
		succeeded = true
		summary = "Tests passed"
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("reduced motion scheduled handoff or summary-roll frames on completion")
		}
		settled := bytes.Clone(tt.Image().Pix)
		tt.Advance(time.Second)
		if !bytes.Equal(settled, tt.Image().Pix) || tt.FramePending() {
			t.Fatal("reduced motion changed pixels after direct switch")
		}
	})
}
