package card_test

import (
	"bytes"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func arcRegionsMatch(a, b []byte, maxChannelDiff, maxDiffPixels int) (ok bool, diffPixels, maxDiff int) {
	if len(a) == 0 || len(a) != len(b) || len(a)%4 != 0 {
		return false, 0, 0
	}
	nonUniform := false
	for i := 0; i < len(a); i += 4 {
		if i > 0 && !nonUniform && (a[i] != a[0] || a[i+1] != a[1] || a[i+2] != a[2] || a[i+3] != a[3]) {
			nonUniform = true
		}
		pxDiff := 0
		for k := 0; k < 4; k++ {
			d := int(a[i+k]) - int(b[i+k])
			if d < 0 {
				d = -d
			}
			if d > pxDiff {
				pxDiff = d
			}
		}
		if pxDiff > 0 {
			diffPixels++
			if pxDiff > maxDiff {
				maxDiff = pxDiff
			}
		}
	}
	return nonUniform && maxDiff <= maxChannelDiff && diffPixels <= maxDiffPixels, diffPixels, maxDiff
}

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

func countDominantGreenPixels(im *image.RGBA, left, top, right, bottom int) int {
	left = max(0, min(left, im.Rect.Dx()))
	right = max(0, min(right, im.Rect.Dx()))
	top = max(0, min(top, im.Rect.Dy()))
	bottom = max(top, min(bottom, im.Rect.Dy()))
	n := 0
	for y := top; y < bottom; y++ {
		for x := left; x < right; x++ {
			px := im.RGBAAt(x, y)
			if int(px.G) > int(px.R)+25 && int(px.G) > int(px.B)+10 {
				n++
			}
		}
	}
	return n
}

func TestToolCallStatusHandoffAndSummaryRoll(t *testing.T) {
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

		// Mid-roll (~90 ms): summary is mid-transition, accessibility exposes disclosure label once.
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
			t.Fatal("completed ToolCall kept scheduling frames after status handoff")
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
					Summary:            "go test ./tests/card",
					HideStatusText:     true,
					Busy:               busy,
					Succeeded:          succeeded,
					ActivityMarkerOnly: true,
				})
			})
		}, 420, 80)
		nameRect, _ := tt.Find("Command")
		headRect, _ := tt.Find("Command go test ./tests/card")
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

	t.Run("failed, canceled and interrupted handoff directly and animate status pill roll", func(t *testing.T) {
		for _, tc := range []struct {
			name       string
			failed     bool
			statusIcon *ui.SVG
			endStatus  string
			endSummary string
		}{
			{"failed", true, nil, "Failed", "2 fixtures failed"},
			{"denied", false, icons.ShieldBan(), "Denied", "Permission denied"},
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
				}, 380, 72)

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
				statusRect, ok := tt.Find(tc.endStatus)
				if !ok {
					t.Fatalf("could not locate status text %q at mid-roll", tc.endStatus)
				}
				pillMid := regionPixels(tt, int(statusRect.X)-2, int(statusRect.Y)-4, int(statusRect.X+statusRect.W)+2, int(statusRect.Y+statusRect.H)+4)

				tt.Advance(260 * time.Millisecond)
				if tt.FramePending() {
					t.Fatalf("%s direct handoff did not settle within 350 ms", tc.name)
				}
				pillSettled := regionPixels(tt, int(statusRect.X)-2, int(statusRect.Y)-4, int(statusRect.X+statusRect.W)+2, int(statusRect.Y+statusRect.H)+4)
				if bytes.Equal(pillMid, pillSettled) {
					t.Fatalf("%s status pill did not visibly animate between mid-roll and settled baseline", tc.name)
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

func TestToolCallReceiptIntegrityAndReclassification(t *testing.T) {
	t.Run("clearing Busy before receipt arrives waits for real outcome without consuming transition", func(t *testing.T) {
		busy := true
		failed := false
		summary := "Running build..."
		status := "Running"
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Background(c.Theme().Background).Padding(8).Children(func() {
				card.ToolCall(c.Key("split-receipt"), nil, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Command",
					NameWidth:          76,
					Icon:               icons.Terminal(),
					Summary:            summary,
					Status:             status,
					Busy:               busy,
					Failed:             failed,
					ActivityMarkerOnly: true,
				})
			})
		}, 420, 72)

		// Frame 2: Busy clears before any receipt is known.
		busy = false
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("clearing Busy without a known outcome prematurely scheduled handoff frames")
		}

		// 350 ms later: real failure receipt and new summary arrive.
		tt.Advance(350 * time.Millisecond)
		failed = true
		summary = "Build failed · exit 1"
		status = "Failed"
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("real failure receipt arriving after Busy cleared did not trigger status transition")
		}
		tt.Advance(90 * time.Millisecond)
		sumRect, ok := tt.Find("Build failed · exit 1")
		if !ok {
			t.Fatal("missing failure summary during delayed receipt roll")
		}
		mid := regionPixels(tt, int(sumRect.X)-2, int(sumRect.Y)-4, int(sumRect.X+sumRect.W)+2, int(sumRect.Y+sumRect.H)+4)

		tt.Advance(300 * time.Millisecond)
		if tt.FramePending() {
			t.Fatal("delayed failure receipt did not settle")
		}
		settled := regionPixels(tt, int(sumRect.X)-2, int(sumRect.Y)-4, int(sumRect.X+sumRect.W)+2, int(sumRect.Y+sumRect.H)+4)
		if bytes.Equal(mid, settled) {
			t.Fatal("delayed failure receipt summary did not animate on receipt arrival")
		}
	})

	t.Run("entering Attention does not trigger completion handoff", func(t *testing.T) {
		busy := true
		attention := false
		status := "Running"
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Background(c.Theme().Background).Padding(8).Children(func() {
				card.ToolCall(c.Key("attn"), nil, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Command",
					Icon:               icons.Terminal(),
					Summary:            "rm -rf dist",
					Status:             status,
					Busy:               busy,
					Attention:          attention,
					ActivityMarkerOnly: true,
				})
			})
		}, 420, 72)

		busy = false
		attention = true
		status = "Approval needed"
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("entering Attention prematurely scheduled completion handoff frames")
		}
	})

	t.Run("non-terminal StatusIcon or decorative StatusColor does not consume completion event", func(t *testing.T) {
		cases := []struct {
			name  string
			icon  *ui.SVG
			color bool
		}{
			{name: "Clock", icon: icons.Clock()},
			{name: "CircleDashed", icon: icons.CircleDashed()},
			{name: "Circle", icon: icons.Circle()},
			{name: "LoaderCircle", icon: icons.LoaderCircle()},
			{name: "StatusColor", color: true},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				busy := true
				succeeded := false
				useDecor := false
				summary := "Running build..."
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(true))
					tok := theme.TokensOf(c)
					ui.Column(c).Fill().Background(c.Theme().Background).Padding(8).Children(func() {
						o := card.ToolCallOptions{
							Style:              card.ToolCallOutlined,
							Name:               "Command",
							NameWidth:          76,
							Icon:               icons.Terminal(),
							Summary:            summary,
							HideStatusText:     true,
							Busy:               busy,
							Succeeded:          succeeded,
							ActivityMarkerOnly: true,
						}
						if useDecor {
							o.StatusIcon = tc.icon
							if tc.color {
								o.StatusColor = tok.Text.Secondary
							}
						}
						card.ToolCall(c.Key("decor-split"), nil, o)
					})
				}, 420, 72)

				// Busy clears with non-terminal icon or decorative color: MUST NOT trigger handoff.
				busy = false
				useDecor = true
				tt.Frame()
				if tt.FramePending() {
					t.Fatalf("%s: clearing Busy with non-terminal decoration prematurely scheduled handoff frames", tc.name)
				}

				// 350 ms later: real Succeeded receipt arrives and MUST trigger handoff/roll.
				tt.Advance(350 * time.Millisecond)
				useDecor = false
				succeeded = true
				summary = "Build succeeded"
				tt.Frame()
				if !tt.FramePending() {
					t.Fatalf("%s: real Succeeded receipt did not trigger status transition after decorative clear", tc.name)
				}
				tt.Advance(90 * time.Millisecond)
				sumRect, ok := tt.Find("Build succeeded")
				if !ok {
					t.Fatalf("%s: missing settled summary during delayed roll", tc.name)
				}
				mid := regionPixels(tt, int(sumRect.X)-2, int(sumRect.Y)-4, int(sumRect.X+sumRect.W)+2, int(sumRect.Y+sumRect.H)+4)
				tt.Advance(700 * time.Millisecond)
				if tt.FramePending() {
					t.Fatalf("%s: transition did not settle", tc.name)
				}
				settled := regionPixels(tt, int(sumRect.X)-2, int(sumRect.Y)-4, int(sumRect.X+sumRect.W)+2, int(sumRect.Y+sumRect.H)+4)
				if bytes.Equal(mid, settled) {
					t.Fatalf("%s: summary did not animate on real completion receipt", tc.name)
				}
			})
		}
	})

	t.Run("expanding a running ToolGroup does not trigger spurious header completion handoff", func(t *testing.T) {
		var gs card.ToolGroupState
		following := true
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Background(c.Theme().Background).Padding(8).Children(func() {
				card.ToolGroup(c.Key("grp"), &gs, card.ToolGroupOptions{
					FollowingText: following,
					Header: card.ToolCallOptions{
						Name:               "Process",
						Icon:               icons.Layers(),
						Summary:            "1 running",
						Status:             "Working",
						Busy:               true,
						HideStatusText:     true,
						ActivityMarkerOnly: true,
					},
					Rows: func() {
						ui.Text(c, "Child task")
					},
				})
			})
		}, 420, 120)

		// Group starts collapsed (FollowingText=true) and running; click header to expand.
		if err := tt.Click("Process 1 running Working"); err != nil {
			t.Fatal(err)
		}
		// Let disclosure open (180 ms) and check header status slot has zero green check pixels.
		tt.Advance(260 * time.Millisecond)
		headRect, ok := tt.Find("Process 1 running Working")
		if !ok {
			t.Fatal("missing expanded running ToolGroup header")
		}
		greens := countDominantGreenPixels(tt.Image(), int(headRect.X+headRect.W)-46, int(headRect.Y), int(headRect.X+headRect.W)-18, int(headRect.Y+headRect.H))
		if greens > 0 {
			t.Fatalf("expanding a running ToolGroup flashed %d green check pixels in the group header", greens)
		}
	})

	t.Run("reclassifying success to failed mid-check clears green check immediately", func(t *testing.T) {
		busy := true
		succeeded := false
		failed := false
		summary := "Running checks..."
		status := "Running"
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Background(c.Theme().Background).Padding(8).Children(func() {
				card.ToolCall(c.Key("reclass"), nil, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Command",
					NameWidth:          76,
					Icon:               icons.Terminal(),
					Summary:            summary,
					Status:             status,
					HideStatusText:     succeeded,
					Busy:               busy,
					Succeeded:          succeeded,
					Failed:             failed,
					ActivityMarkerOnly: true,
				})
			})
		}, 420, 72)

		// Transition to Succeeded and advance into the green check hold beat (~260 ms).
		busy = false
		succeeded = true
		summary = "Checks passed"
		status = "Done"
		tt.Frame()
		tt.Advance(260 * time.Millisecond)
		headRect, ok := tt.Find("Command Checks passed Done")
		if !ok {
			t.Fatal("missing succeeded header")
		}
		slotL, slotT, slotR, slotB := int(headRect.X+headRect.W)-46, int(headRect.Y)+2, int(headRect.X+headRect.W)-18, int(headRect.Y+headRect.H)-2
		if greens := countDominantGreenPixels(tt.Image(), slotL, slotT, slotR, slotB); greens == 0 {
			t.Fatal("expected green check pixels during success hold beat")
		}

		// Reclassify to Failed on the very next frame: green check MUST vanish immediately.
		succeeded = false
		failed = true
		summary = "Post-check failed"
		status = "Failed"
		tt.Frame()
		if greens := countDominantGreenPixels(tt.Image(), slotL, slotT, slotR, slotB); greens != 0 {
			t.Fatalf("stale green check persisted (%d green pixels) on same frame after reclassification to Failed", greens)
		}
		if tt.FramePending() {
			t.Fatal("reclassification to Failed kept stale check animation running")
		}
	})

	t.Run("queued question card spins with visible status pill and settles cleanly on delivery", func(t *testing.T) {
		busy := true
		succeeded := false
		status := "Next turn"
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Background(c.Theme().Background).Padding(8).Children(func() {
				o := card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Question",
					NameWidth:          76,
					Icon:               icons.MessageCircle(),
					Summary:            "Send the report after review",
					Status:             status,
					Busy:               busy,
					Succeeded:          succeeded,
					ActivityMarkerOnly: true,
				}
				if busy {
					o.StatusColor = c.Theme().Focus
				}
				card.ToolCall(c.Key("queued-question"), nil, o)
			})
		}, 460, 72)

		if !tt.FramePending() || !tt.HasText("Next turn") {
			t.Fatal("queued question card must spin continuously with its visible status pill")
		}
		headRect, ok := tt.Find("Question Send the report after review Next turn")
		if !ok {
			t.Fatal("missing queued question header")
		}
		slotSpin1 := regionPixels(tt, int(headRect.X+headRect.W)-44, int(headRect.Y)+2, int(headRect.X+headRect.W)-22, int(headRect.Y+headRect.H)-2)
		tt.Advance(180 * time.Millisecond)
		slotSpin2 := regionPixels(tt, int(headRect.X+headRect.W)-44, int(headRect.Y)+2, int(headRect.X+headRect.W)-22, int(headRect.Y+headRect.H)-2)
		if bytes.Equal(slotSpin1, slotSpin2) {
			t.Fatal("queued question status slot did not animate its spinner")
		}

		// Delivery confirmed at start of Turn 2: spinner stops and runs check -> idle dot handoff.
		busy = false
		succeeded = true
		status = "Replied later"
		tt.Frame()
		tt.Advance(260 * time.Millisecond)
		settledRect, ok := tt.Find("Question Send the report after review Replied later")
		if !ok {
			t.Fatal("missing delivered question header")
		}
		if greens := countDominantGreenPixels(tt.Image(), int(settledRect.X+settledRect.W)-46, int(settledRect.Y)+2, int(settledRect.X+settledRect.W)-18, int(settledRect.Y+settledRect.H)-2); greens == 0 {
			t.Fatal("delivered question did not display green check handoff beat")
		}
		tt.Advance(650 * time.Millisecond)
		if tt.FramePending() {
			t.Fatal("delivered question did not settle to zero pending frames")
		}
	})
}

func TestToolCallStabilityIdentityAccessibilityAndArcContinuity(t *testing.T) {
	t.Run("adding TrailingAction on completion preserves handoff and ResultMark never remounts", func(t *testing.T) {
		busy := true
		succeeded := false
		withTrailing := false
		summary := "Editing file..."
		resultMarkMounts := 0
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Background(c.Theme().Background).Padding(8).Children(func() {
				o := card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Edit",
					NameWidth:          72,
					Icon:               icons.FilePenLine(),
					Summary:            summary,
					HideStatusText:     true,
					Busy:               busy,
					Succeeded:          succeeded,
					ActivityMarkerOnly: true,
					ResultMark: func() {
						box := ui.Box(c.Key("custom-mark")).Size(10, 10).Radius(5).Background(c.Theme().Accent)
						ui.Local(box, "mount-counter", func() int {
							resultMarkMounts++
							return resultMarkMounts
						})
					},
				}
				if withTrailing {
					o.TrailingAction = &card.ToolCallAction{
						Icon:    icons.FileDiff(),
						Label:   "Open diff",
						OnClick: func() {},
					}
				}
				card.ToolCall(c.Key("call-1"), nil, o)
			})
		}, 420, 72)

		// Completion frame simultaneously adds TrailingAction for the first time.
		busy = false
		succeeded = true
		withTrailing = true
		summary = "ui/card/tool_call.go"
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("adding TrailingAction on completion frame dropped status handoff/roll")
		}
		tt.Advance(90 * time.Millisecond)
		if resultMarkMounts != 1 {
			t.Fatalf("ResultMark mounted %d times during handoff, want 1", resultMarkMounts)
		}
		tt.Advance(300 * time.Millisecond)
		if tt.FramePending() {
			t.Fatal("completion with TrailingAction and ResultMark did not settle")
		}
		if resultMarkMounts != 1 {
			t.Fatalf("ResultMark remounted on settle (%d instances, want 1)", resultMarkMounts)
		}
	})

	t.Run("narrow 390 DIP summary link keeps width and DiffStats anchored during roll and cancels on ExpandedSummary", func(t *testing.T) {
		open := false
		busy := true
		succeeded := false
		opened := 0
		summary := "internal/gallery/very_long_component_filename.go"
		expandedSummary := "Expanded summary view"
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Background(c.Theme().Background).Padding(8).Children(func() {
				card.ToolCall(c.Key("narrow-link"), &open, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Edit",
					NameWidth:          64,
					Icon:               icons.FilePenLine(),
					Summary:            summary,
					ExpandedSummary:    expandedSummary,
					OnOpenSummary:      func() { opened++ },
					OpenSummaryLabel:   "Open file",
					DiffStats:          &card.ToolCallDiffStats{Added: 12},
					TrailingAction:     &card.ToolCallAction{Icon: icons.FileDiff(), Label: "Open diff", OnClick: func() {}},
					Elapsed:            "0.4 s",
					HideStatusText:     true,
					Busy:               busy,
					Succeeded:          succeeded,
					ActivityMarkerOnly: true,
					Detail:             func() { ui.Text(c, "diff body") },
				})
			})
		}, 390, 120)

		btnBefore, ok1 := tt.AccessByRole(ui.RoleButton, "Open file")
		statBefore, ok2 := tt.Find("+12")
		if !ok1 || !ok2 {
			t.Fatalf("missing narrow link elements: btn=%v stat=%v", ok1, ok2)
		}
		clickX := btnBefore.Bounds.X + btnBefore.Bounds.W - 4
		clickY := btnBefore.Bounds.Y + btnBefore.Bounds.H/2
		tt.ClickAt(clickX, clickY)
		if opened != 1 {
			t.Fatalf("click before handoff did not hit summary button: opened=%d", opened)
		}

		// Complete with a much shorter summary "a.go".
		busy = false
		succeeded = true
		summary = "a.go"
		tt.Frame()
		tt.Advance(80 * time.Millisecond)

		btnMid, _ := tt.AccessByRole(ui.RoleButton, "Open file")
		statMid, _ := tt.Find("+12")
		if btnMid.Bounds.W < btnBefore.Bounds.W {
			t.Fatalf("summary button shrunk mid-roll: before=%.1f mid=%.1f", btnBefore.Bounds.W, btnMid.Bounds.W)
		}
		if statMid.X != statBefore.X {
			t.Fatalf("+12 shifted mid-roll: before=%.1f mid=%.1f", statBefore.X, statMid.X)
		}
		tt.ClickAt(clickX, clickY)
		if opened != 2 || open {
			t.Fatalf("original click coordinate at 80ms missed summary button or toggled card: opened=%d open=%v", opened, open)
		}

		// Advance into the second half of the roll (150ms, where outgoing exitAlpha == 0):
		// button width, +12 X, and original right-edge click MUST still stay anchored.
		tt.Advance(70 * time.Millisecond)
		btnLate, _ := tt.AccessByRole(ui.RoleButton, "Open file")
		statLate, _ := tt.Find("+12")
		if btnLate.Bounds.W < btnBefore.Bounds.W {
			t.Fatalf("summary button shrunk at 150ms: before=%.1f late=%.1f", btnBefore.Bounds.W, btnLate.Bounds.W)
		}
		if statLate.X != statBefore.X {
			t.Fatalf("+12 shifted at 150ms: before=%.1f late=%.1f", statBefore.X, statLate.X)
		}
		tt.ClickAt(clickX, clickY)
		if opened != 3 || open {
			t.Fatalf("original click coordinate at 150ms missed summary button or expanded card: opened=%d open=%v", opened, open)
		}

		// Expand card mid-roll so ExpandedSummary swaps in: old roll must cancel cleanly.
		open = true
		tt.Frame()
		if !tt.HasText(expandedSummary) {
			t.Fatal("missing ExpandedSummary after expanding mid-roll")
		}
		if tt.HasText("internal/gallery/very_long_component_filename.go") {
			t.Fatal("in-flight old summary kept rolling after ExpandedSummary took over")
		}
	})

	t.Run("accessibility exposes single stable semantic source across plain, disclosure and link rows", func(t *testing.T) {
		for _, mode := range []string{"plain", "disclosure", "link"} {
			t.Run(mode, func(t *testing.T) {
				open := false
				busy := true
				failed := false
				summary := "Running step"
				status := "Running"
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(true))
					ui.Column(c).Fill().Background(c.Theme().Background).Padding(8).Children(func() {
						o := card.ToolCallOptions{
							Style:              card.ToolCallOutlined,
							Name:               "Command",
							Icon:               icons.Terminal(),
							Summary:            summary,
							Status:             status,
							Busy:               busy,
							Failed:             failed,
							ActivityMarkerOnly: true,
						}
						var exp *bool
						if mode == "disclosure" || mode == "link" {
							exp = &open
							o.Detail = func() { ui.Text(c, "body") }
						}
						if mode == "link" {
							o.OnOpenSummary = func() {}
							o.OpenSummaryLabel = "Open result"
						}
						card.ToolCall(c.Key("a11y"), exp, o)
					})
				}, 420, 96)

				busy = false
				failed = true
				summary = "A result"
				status = "Fail"
				tt.Frame()
				tt.Advance(90 * time.Millisecond)

				checkNoDuplicatePassiveText := func(stage string) {
					if _, dup := tt.AccessByRole(ui.RoleText, "A result"); dup {
						t.Fatalf("%s (%s): passive summary duplicated as RoleText in accessibility tree", mode, stage)
					}
					if _, dup := tt.AccessByRole(ui.RoleText, "Fail"); dup {
						t.Fatalf("%s (%s): passive status duplicated as RoleText in accessibility tree", mode, stage)
					}
					if _, ghost := tt.Access("Running step"); ghost {
						t.Fatalf("%s (%s): ghost summary leaked into accessibility tree", mode, stage)
					}
					if mode == "plain" {
						if _, ok := tt.Access("Command A result Fail"); !ok {
							t.Fatalf("%s (%s): missing row group accessible label", mode, stage)
						}
					} else {
						if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Command A result Fail"); !ok {
							t.Fatalf("%s (%s): missing disclosure accessible label", mode, stage)
						}
					}
					if mode == "link" {
						if _, ok := tt.AccessByRole(ui.RoleButton, "Open result"); !ok {
							t.Fatalf("%s (%s): missing independent summary link button", mode, stage)
						}
					}
				}
				checkNoDuplicatePassiveText("mid-roll")
				tt.Advance(300 * time.Millisecond)
				if tt.FramePending() {
					t.Fatalf("%s did not settle", mode)
				}
				checkNoDuplicatePassiveText("settled")
			})
		}
	})

	t.Run("frame-0 frozen Arc matches public Spinner Arc at identical phase", func(t *testing.T) {
		busy := true
		var statusIcon *ui.SVG
		var slotRect, refRect ui.Rect
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			tok := theme.TokensOf(c)
			ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(8).Gap(12).Children(func() {
				card.ToolCall(c.Key("arc-card"), nil, card.ToolCallOptions{
					Style:              card.ToolCallQuiet,
					Name:               "Command",
					Icon:               icons.Terminal(),
					Summary:            "Check arc",
					Status:             "Running",
					HideStatusText:     true,
					Busy:               busy,
					StatusIcon:         statusIcon,
					ActivityMarkerOnly: true,
				})
				spinner.Spinner(c.Key("arc-ref"), spinner.Options{
					Size:  spinner.Small,
					Color: tok.Status.Info.Mark,
					Label: "ArcRef",
				})
			})
		}, 420, 120)

		// Advance to a non-trivial Arc phase, then transition ToolCall on the exact
		// same timestamp so handoff progress == 0 renders the frozen Arc at opacity 1, scale 1.
		tt.Advance(240 * time.Millisecond)
		busy = false
		statusIcon = icons.CircleSlash()
		tt.Frame()

		headRect, ok1 := tt.Find("Command Check arc Running")
		refNode, ok2 := tt.AccessByRole(ui.RoleProgress, "ArcRef")
		if !ok1 || !ok2 {
			t.Fatalf("missing elements for Arc parity check: head=%v ref=%v", ok1, ok2)
		}
		refRect = refNode.Bounds
		// Status slot sits in the 16x16 box before the 13px chevron placeholder + 6px gap + 8px right padding.
		slotX := int(headRect.X+headRect.W) - 8 - 13 - 6 - 16
		slotY := int(headRect.Y + (headRect.H-16)/2)
		slotRect = ui.Rect{X: float32(slotX), Y: float32(slotY), W: 16, H: 16}

		got := regionPixels(tt, int(slotRect.X), int(slotRect.Y), int(slotRect.X+16), int(slotRect.Y+16))
		want := regionPixels(tt, int(refRect.X), int(refRect.Y), int(refRect.X+16), int(refRect.Y+16))
		// Identical Arc polylines at shifted screen coordinates can differ slightly on
		// antialiased edges from float32 vertex rounding while staying visually identical.
		if ok, diffPx, maxDiff := arcRegionsMatch(got, want, 8, 16); !ok {
			t.Fatalf("frame-0 frozen Arc pixels differed from public Spinner Arc at identical phase (slot=%v ref=%v diffPx=%d maxDiff=%d)", slotRect, refRect, diffPx, maxDiff)
		}
	})

	t.Run("late TrailingAction 80ms mid-handoff keeps ResultMark mounted once and standalone ToolCallHeader preserves handoff", func(t *testing.T) {
		busy := true
		succeeded := false
		withTrailing := false
		summary := "Editing file..."
		resultMarkMounts := 0
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Background(c.Theme().Background).Padding(8).Children(func() {
				o := card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Edit",
					NameWidth:          72,
					Icon:               icons.FilePenLine(),
					Summary:            summary,
					HideStatusText:     true,
					Busy:               busy,
					Succeeded:          succeeded,
					ActivityMarkerOnly: true,
					ResultMark: func() {
						box := ui.Box(c.Key("custom-mark")).Size(10, 10).Radius(5).Background(c.Theme().Accent)
						ui.Local(box, "mount-counter", func() int {
							resultMarkMounts++
							return resultMarkMounts
						})
					},
				}
				if withTrailing {
					o.TrailingAction = &card.ToolCallAction{
						Icon:    icons.FileDiff(),
						Label:   "Open diff",
						OnClick: func() {},
					}
				}
				card.ToolCall(c.Key("late-tail"), nil, o)
			})
		}, 420, 72)

		// Complete first without TrailingAction, then add TrailingAction 80 ms later.
		busy = false
		succeeded = true
		summary = "ui/card/tool_call.go"
		tt.Frame()
		tt.Advance(80 * time.Millisecond)
		if resultMarkMounts != 1 {
			t.Fatalf("ResultMark mounted %d times before late TrailingAction, want 1", resultMarkMounts)
		}
		withTrailing = true
		tt.Frame()
		if resultMarkMounts != 1 {
			t.Fatalf("adding TrailingAction 80ms mid-handoff remounted ResultMark (%d mounts, want 1)", resultMarkMounts)
		}
		tt.Advance(300 * time.Millisecond)
		if tt.FramePending() || resultMarkMounts != 1 {
			t.Fatalf("late TrailingAction did not settle cleanly (pending=%v mounts=%d)", tt.FramePending(), resultMarkMounts)
		}

		// Standalone ToolCallHeader with ResultMark adding TrailingAction 80ms mid-handoff
		// preserves both status handoff and the mounted ResultMark instance.
		hdrBusy := true
		hdrSucceeded := false
		hdrTrailing := false
		hdrSummary := "Running standalone..."
		hdrOpen := false
		hdrResultMarkMounts := 0
		hdrTT := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Background(c.Theme().Background).Padding(8).Children(func() {
				o := card.ToolCallOptions{
					Name:               "Command",
					NameWidth:          72,
					Icon:               icons.Terminal(),
					Summary:            hdrSummary,
					HideStatusText:     true,
					Busy:               hdrBusy,
					Succeeded:          hdrSucceeded,
					ActivityMarkerOnly: true,
					ResultMark: func() {
						box := ui.Box(c.Key("standalone-mark")).Size(10, 10).Radius(5).Background(c.Theme().Accent)
						ui.Local(box, "mount-counter", func() int {
							hdrResultMarkMounts++
							return hdrResultMarkMounts
						})
					},
				}
				if hdrTrailing {
					o.TrailingAction = &card.ToolCallAction{
						Icon:    icons.FileDiff(),
						Label:   "Open diff",
						OnClick: func() {},
					}
				}
				card.ToolCallHeader(c.Key("standalone"), &hdrOpen, o)
			})
		}, 420, 72)
		hdrBusy = false
		hdrSucceeded = true
		hdrSummary = "Standalone done"
		hdrTT.Frame()
		if !hdrTT.FramePending() {
			t.Fatal("standalone ToolCallHeader dropped status handoff on completion")
		}
		hdrTT.Advance(80 * time.Millisecond)
		if hdrResultMarkMounts != 1 {
			t.Fatalf("standalone ResultMark mounted %d times before late TrailingAction, want 1", hdrResultMarkMounts)
		}
		hdrTrailing = true
		hdrTT.Frame()
		if hdrResultMarkMounts != 1 {
			t.Fatalf("standalone ToolCallHeader remounted ResultMark when TrailingAction was added 80ms mid-handoff (%d mounts, want 1)", hdrResultMarkMounts)
		}
		hdrTT.Advance(700 * time.Millisecond)
		if hdrTT.FramePending() || hdrResultMarkMounts != 1 {
			t.Fatalf("standalone ToolCallHeader did not settle cleanly (pending=%v mounts=%d)", hdrTT.FramePending(), hdrResultMarkMounts)
		}
	})

	t.Run("late ExpandedSummary on an already-open card cancels an in-flight summary roll", func(t *testing.T) {
		open := true
		busy := true
		succeeded := false
		summary := "Running long summary..."
		expandedSummary := ""
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Background(c.Theme().Background).Padding(8).Children(func() {
				card.ToolCall(c.Key("late-exp"), &open, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Command",
					Icon:               icons.Terminal(),
					Summary:            summary,
					ExpandedSummary:    expandedSummary,
					HideStatusText:     true,
					Busy:               busy,
					Succeeded:          succeeded,
					ActivityMarkerOnly: true,
					Detail:             func() { ui.Text(c, "detail") },
				})
			})
		}, 420, 100)

		busy = false
		succeeded = true
		summary = "Short done"
		tt.Frame()
		tt.Advance(80 * time.Millisecond)
		// Host supplies ExpandedSummary mid-roll while card is already open.
		expandedSummary = "Expanded detail summary"
		tt.Frame()
		if !tt.HasText("Expanded detail summary") {
			t.Fatal("missing late ExpandedSummary on already-open card")
		}
		if tt.HasText("Running long summary...") {
			t.Fatal("old summary kept rolling after late ExpandedSummary arrived on already-open card")
		}
	})

	t.Run("always-open card with Detail and ExpandedSummary exposes visible ExpandedSummary in accessibility tree", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Background(c.Theme().Background).Padding(8).Children(func() {
				card.ToolCall(c.Key("always-open"), nil, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Command",
					Icon:               icons.Terminal(),
					Summary:            "Short summary",
					ExpandedSummary:    "Visible expanded summary",
					Status:             "Done",
					Succeeded:          true,
					ActivityMarkerOnly: true,
					Detail:             func() { ui.Text(c, "body") },
				})
			})
		}, 420, 100)

		if _, ok := tt.Access("Command Visible expanded summary Done"); !ok {
			t.Fatalf("always-open card accessibility label did not include visible ExpandedSummary")
		}
	})

	t.Run("offscreen header of scrolled open ToolCall schedules zero rebuilds on completion", func(t *testing.T) {
		open := true
		busy := true
		succeeded := false
		summary := "Running..."
		builds := 0
		var sv ui.ScrollState
		sv.Y = 180
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			c.SetTheme(theme.Theme(true))
			ui.Scroll(c.Key("sc")).Fill().TrackScroll(&sv).Children(func() {
				ui.Column(c).FillWidth().Padding(8).Children(func() {
					card.ToolCall(c.Key("tall"), &open, card.ToolCallOptions{
						Style:              card.ToolCallOutlined,
						Name:               "Command",
						Icon:               icons.Terminal(),
						Summary:            summary,
						HideStatusText:     true,
						Busy:               busy,
						Succeeded:          succeeded,
						ActivityMarkerOnly: true,
						Detail: func() {
							ui.Box(c.Key("tall-body")).FillWidth().Height(480)
						},
					})
				})
			})
		}, 420, 160)

		tt.Frame()
		busy = false
		succeeded = true
		summary = "Completed offscreen"
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("completion with offscreen header (body still in view) scheduled animation frames")
		}
		buildsAfter := builds
		tt.Advance(250 * time.Millisecond)
		if builds != buildsAfter {
			t.Fatalf("completion with offscreen header rebuilt view %d times over 250ms", builds-buildsAfter)
		}
	})
}
