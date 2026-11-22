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

func regionPixels(tt *ui.Tester, left, top, right, bottom int) []byte {
	im := tt.Image()
	left = max(0, min(left, im.Rect.Dx()))
	right = max(0, min(right, im.Rect.Dx()))
	top = max(0, min(top, im.Rect.Dy()))
	bottom = max(top, min(bottom, im.Rect.Dy()))
	out := make([]byte, 0, (bottom-top)*(right-left)*4)
	for y := top; y < bottom; y++ {
		i, j := im.PixOffset(left, y), im.PixOffset(right, y)
		out = append(out, im.Pix[i:j]...)
	}
	return out
}

func TestToolCallTransitionStatusHandoffAndSummaryRoll(t *testing.T) {
	t.Run("success check handoff and summary roll preserve layout and open detail", func(t *testing.T) {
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

		// Mid-roll (~90 ms): summary is mid-transition, accessibility exposes new label once.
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

		// Plain repaints after settling must NOT re-trigger rolling.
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
				ActivityMarkerOnly: true,
			})
		}, 420, 72, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
