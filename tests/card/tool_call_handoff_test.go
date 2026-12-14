package card_test

import (
	"bytes"
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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
		open := ui.NewSignal(true)
		busy := ui.NewSignal(true)
		succeeded := ui.NewSignal(false)
		summary := ui.NewSignal("Running tests...")
		elapsed := ui.NewSignal("1.0 s")
		output := ui.NewSignal("line 1")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(12)).Children(func() {
				card.ToolCall(open, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Command",
					NameWidth:          84,
					Icon:               icons.Terminal(),
					SummaryFunc:        summary.Get,
					ElapsedFunc:        elapsed.Get,
					Status:             "Running",
					HideStatusText:     true,
					BusyFunc:           busy.Get,
					SucceededFunc:      succeeded.Get,
					ActivityMarkerOnly: true,
					Detail: func() {
						ui.Text(output).Style(s.Height(48))
					},
				})
			})
		}, testkit.WithSize(460, 150), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester

		nameBefore, ok1 := tt.Find("Command")
		elapsedBefore, ok2 := tt.Find("1.0 s")
		if !ok1 || !ok2 {
			t.Fatalf("missing initial header elements: name=%v elapsed=%v", ok1, ok2)
		}
		elapsed.Set("1.4 s")
		output.Set("line 1\nline 2")
		tt.Frame()
		tt.Advance(80 * time.Millisecond)

		headRect, ok := tt.Find("Command Running tests... Running 1.4 s")
		if !ok {
			t.Fatal("missing running header")
		}
		slotRunning := regionPixels(tt, int(headRect.X+headRect.W)-44, int(headRect.Y)+2, int(headRect.X+headRect.W)-22, int(headRect.Y+headRect.H)-2)

		busy.Set(false)
		succeeded.Set(true)
		summary.Set("Tests passed · 49 checks")
		elapsed.Set("2.0 s")
		tt.Frame()
		if !open.Peek() {
			t.Fatal("completing a running card collapsed its open detail")
		}

		tt.Advance(90 * time.Millisecond)
		summaryMid := regionPixels(tt, int(nameBefore.X+nameBefore.W), int(headRect.Y)+2, int(elapsedBefore.X)-6, int(headRect.Y+headRect.H)-2)
		if !tt.HasText("Tests passed · 49 checks") {
			t.Fatal("missing new summary during roll")
		}
		if _, ok := tt.AccessNamed("Running tests..."); ok {
			t.Fatal("outgoing ghost summary remained exposed in accessibility tree")
		}
		if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Command Tests passed · 49 checks Running 2.0 s"); !ok {
			t.Fatal("missing updated disclosure accessibility label during roll")
		}
		nameMid, _ := tt.Find("Command")
		elapsedMid, _ := tt.Find("2.0 s")
		if nameMid != nameBefore {
			t.Fatalf("tool name shifted during roll: before=%v mid=%v", nameBefore, nameMid)
		}
		if elapsedMid.Y != elapsedBefore.Y || elapsedMid.X+elapsedMid.W != elapsedBefore.X+elapsedBefore.W {
			t.Fatalf("elapsed trailing edge/baseline shifted: before=%v mid=%v", elapsedBefore, elapsedMid)
		}

		tt.Advance(190 * time.Millisecond)
		slotCheck := regionPixels(tt, int(headRect.X+headRect.W)-44, int(headRect.Y)+2, int(headRect.X+headRect.W)-22, int(headRect.Y+headRect.H)-2)

		tt.Advance(580 * time.Millisecond)
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("completed ToolCall kept scheduling work after status handoff: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
		}
		summarySettled := regionPixels(tt, int(nameBefore.X+nameBefore.W), int(headRect.Y)+2, int(elapsedBefore.X)-6, int(headRect.Y+headRect.H)-2)
		slotSettled := regionPixels(tt, int(headRect.X+headRect.W)-44, int(headRect.Y)+2, int(headRect.X+headRect.W)-22, int(headRect.Y+headRect.H)-2)

		if bytes.Equal(summaryMid, summarySettled) {
			t.Fatal("summary roll did not animate between mid-frame and settled")
		}
		if bytes.Equal(slotCheck, slotRunning) || bytes.Equal(slotCheck, slotSettled) {
			t.Fatal("success status handoff did not display the intermediate check beat before settling")
		}

		still := bytes.Clone(tt.Image().Pix)
		tt.Frame()
		if tt.FrameRequested() || tt.Timers() != 0 || !bytes.Equal(still, tt.Image().Pix) {
			t.Fatal("plain repaint re-triggered summary roll or status handoff")
		}

		busy.Set(true)
		succeeded.Set(false)
		summary.Set("Running tests...")
		tt.Frame()
		tt.Advance(120 * time.Millisecond)
		busy.Set(false)
		succeeded.Set(true)
		summary.Set("Tests passed · 49 checks")
		tt.Frame()
		tt.Advance(260 * time.Millisecond)
		slotReplayCheck := regionPixels(tt, int(headRect.X+headRect.W)-44, int(headRect.Y)+2, int(headRect.X+headRect.W)-22, int(headRect.Y+headRect.H)-2)
		if bytes.Equal(slotReplayCheck, slotSettled) {
			t.Fatal("replayed completion did not play the check handoff")
		}
		tt.Advance(600 * time.Millisecond)
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatal("replayed completion did not settle")
		}
	})

	t.Run("identical summary settles in place without rolling", func(t *testing.T) {
		busy := ui.NewSignal(true)
		succeeded := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(12)).Children(func() {
				card.ToolCall(nil, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Command",
					NameWidth:          84,
					Icon:               icons.Terminal(),
					Summary:            "go test ./tests/card",
					HideStatusText:     true,
					BusyFunc:           busy.Get,
					SucceededFunc:      succeeded.Get,
					ActivityMarkerOnly: true,
				})
			})
		}, testkit.WithSize(420, 80), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester
		nameRect, _ := tt.Find("Command")
		headRect, _ := tt.Find("Command go test ./tests/card")
		summaryBefore := regionPixels(tt, int(nameRect.X+nameRect.W), int(headRect.Y)+2, int(headRect.X+headRect.W)-44, int(headRect.Y+headRect.H)-2)

		busy.Set(false)
		succeeded.Set(true)
		tt.Frame()
		tt.Advance(80 * time.Millisecond)
		summaryDuring := regionPixels(tt, int(nameRect.X+nameRect.W), int(headRect.Y)+2, int(headRect.X+headRect.W)-44, int(headRect.Y+headRect.H)-2)
		if !bytes.Equal(summaryBefore, summaryDuring) {
			t.Fatal("identical summary text rolled when it should have updated in place")
		}
		tt.Advance(750 * time.Millisecond)
		if tt.FrameRequested() || tt.Timers() != 0 {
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
				busy := ui.NewSignal(true)
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(8)).Children(func() {
						card.ToolCall(nil, card.ToolCallOptions{
							Style:              card.ToolCallOutlined,
							Name:               "Command",
							NameWidth:          72,
							Icon:               icons.Terminal(),
							Elapsed:            "1.2 s",
							BusyFunc:           busy.Get,
							ActivityMarkerOnly: true,
							SummaryFunc: func() string {
								if busy.Get() {
									return "Running narrow workspace operation..."
								}
								return tc.endSummary
							},
							StatusFunc: func() string {
								if busy.Get() {
									return "Running"
								}
								return tc.endStatus
							},
							FailedFunc: func() bool {
								return !busy.Get() && tc.failed
							},
							StatusIconFunc: func() *ui.SVG {
								if busy.Get() {
									return nil
								}
								return tc.statusIcon
							},
						})
					})
				}, testkit.WithSize(380, 72), testkit.WithMode(theme.AppearanceDark))
				tt := h.Tester

				busy.Set(false)
				tt.Frame()
				tt.Advance(90 * time.Millisecond)
				if !tt.HasText(tc.endStatus) {
					t.Fatalf("missing new status %q during roll, got texts=%v", tc.endStatus, tt.Texts())
				}
				if _, ok := tt.AccessNamed("Running"); ok {
					t.Fatalf("outgoing ghost status %q remained exposed in accessibility tree", "Running")
				}
				if _, ok := tt.AccessNamed("Running narrow workspace operation..."); ok {
					t.Fatal("outgoing ghost summary remained exposed in accessibility tree")
				}
				statusRect, ok := tt.Find(tc.endStatus)
				if !ok {
					t.Fatalf("could not locate status text %q at mid-roll", tc.endStatus)
				}
				pillMid := regionPixels(tt, int(statusRect.X)-2, int(statusRect.Y)-4, int(statusRect.X+statusRect.W)+2, int(statusRect.Y+statusRect.H)+4)

				tt.Advance(260 * time.Millisecond)
				if tt.FrameRequested() || tt.Timers() != 0 {
					t.Fatalf("%s direct handoff did not settle within 350 ms: req=%v timers=%d", tc.name, tt.FrameRequested(), tt.Timers())
				}
				pillSettled := regionPixels(tt, int(statusRect.X)-2, int(statusRect.Y)-4, int(statusRect.X+statusRect.W)+2, int(statusRect.Y+statusRect.H)+4)
				if bytes.Equal(pillMid, pillSettled) {
					t.Fatalf("%s status pill did not visibly animate between mid-roll and settled baseline", tc.name)
				}
			})
		}
	})

	t.Run("reduced motion switches directly with zero pending frames", func(t *testing.T) {
		busy := ui.NewSignal(true)
		succeeded := ui.NewSignal(false)
		summary := ui.NewSignal("Running tests...")
		h := testkit.New(t, func() {
			card.ToolCall(nil, card.ToolCallOptions{
				Style:              card.ToolCallOutlined,
				Name:               "Command",
				Icon:               icons.Terminal(),
				SummaryFunc:        summary.Get,
				HideStatusText:     true,
				BusyFunc:           busy.Get,
				SucceededFunc:      succeeded.Get,
				ActivityMarkerOnly: true,
			})
		}, testkit.WithSize(420, 72), testkit.WithReduceMotion(true))
		tt := h.Tester
		busy.Set(false)
		succeeded.Set(true)
		summary.Set("Tests passed")
		tt.Frame()
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatal("reduced motion scheduled handoff or summary-roll frames on completion")
		}
		settled := bytes.Clone(tt.Image().Pix)
		tt.Advance(time.Second)
		if !bytes.Equal(settled, tt.Image().Pix) || tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatal("reduced motion changed pixels after direct switch")
		}
	})
}

func TestToolCallReceiptIntegrityAndReclassification(t *testing.T) {
	// Isolate receipt timing from the leading icon's own settle animation.
	staticIcon := icons.SquareTerminal()
	t.Run("clearing Busy before receipt arrives waits for real outcome without consuming transition", func(t *testing.T) {
		busy := ui.NewSignal(true)
		failed := ui.NewSignal(false)
		summary := ui.NewSignal("Running build...")
		status := ui.NewSignal("Running")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(8)).Children(func() {
				card.ToolCall(nil, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Command",
					NameWidth:          76,
					Icon:               staticIcon,
					SummaryFunc:        summary.Get,
					StatusFunc:         status.Get,
					BusyFunc:           busy.Get,
					FailedFunc:         failed.Get,
					ActivityMarkerOnly: true,
				})
			})
		}, testkit.WithSize(420, 72), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester

		busy.Set(false)
		tt.Frame()
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("clearing Busy without a known outcome prematurely scheduled handoff: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
		}

		tt.Advance(350 * time.Millisecond)
		failed.Set(true)
		summary.Set("Build failed · exit 1")
		status.Set("Failed")
		tt.Frame()
		if !tt.FrameRequested() && tt.Timers() == 0 && !tt.Animating() {
			t.Fatal("real failure receipt arriving after Busy cleared did not trigger status transition")
		}
		tt.Advance(90 * time.Millisecond)
		sumRect, ok := tt.Find("Build failed · exit 1")
		if !ok {
			t.Fatal("missing failure summary during delayed receipt roll")
		}
		mid := regionPixels(tt, int(sumRect.X)-2, int(sumRect.Y)-4, int(sumRect.X+sumRect.W)+2, int(sumRect.Y+sumRect.H)+4)

		tt.Advance(300 * time.Millisecond)
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatal("delayed failure receipt did not settle")
		}
		settled := regionPixels(tt, int(sumRect.X)-2, int(sumRect.Y)-4, int(sumRect.X+sumRect.W)+2, int(sumRect.Y+sumRect.H)+4)
		if bytes.Equal(mid, settled) {
			t.Fatal("delayed failure receipt summary did not animate on receipt arrival")
		}
	})

	t.Run("entering Attention does not trigger completion handoff", func(t *testing.T) {
		busy := ui.NewSignal(true)
		attention := ui.NewSignal(false)
		status := ui.NewSignal("Running")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(8)).Children(func() {
				card.ToolCall(nil, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Command",
					Icon:               staticIcon,
					Summary:            "rm -rf dist",
					StatusFunc:         status.Get,
					BusyFunc:           busy.Get,
					AttentionFunc:      attention.Get,
					ActivityMarkerOnly: true,
				})
			})
		}, testkit.WithSize(420, 72), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester

		busy.Set(false)
		attention.Set(true)
		status.Set("Approval needed")
		tt.Frame()
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("entering Attention prematurely scheduled completion handoff: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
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
				busy := ui.NewSignal(true)
				succeeded := ui.NewSignal(false)
				useDecor := ui.NewSignal(false)
				summary := ui.NewSignal("Running build...")
				h := testkit.New(t, func() {
					tok := theme.TokensOf()
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(8)).Children(func() {
						card.ToolCall(nil, card.ToolCallOptions{
							Style:              card.ToolCallOutlined,
							Name:               "Command",
							NameWidth:          76,
							Icon:               staticIcon,
							SummaryFunc:        summary.Get,
							HideStatusText:     true,
							BusyFunc:           busy.Get,
							SucceededFunc:      succeeded.Get,
							ActivityMarkerOnly: true,
							StatusIconFunc: func() *ui.SVG {
								if useDecor.Get() {
									return tc.icon
								}
								return nil
							},
							StatusColorFunc: func() s.Color {
								if useDecor.Get() && tc.color {
									return tok.Get().Text.Secondary
								}
								return s.Color{}
							},
						})
					})
				}, testkit.WithSize(420, 72), testkit.WithMode(theme.AppearanceDark))
				tt := h.Tester

				busy.Set(false)
				useDecor.Set(true)
				tt.Frame()
				if tt.FrameRequested() || tt.Timers() != 0 {
					t.Fatalf("%s: clearing Busy with non-terminal decoration prematurely scheduled handoff: req=%v timers=%d", tc.name, tt.FrameRequested(), tt.Timers())
				}

				tt.Advance(350 * time.Millisecond)
				useDecor.Set(false)
				succeeded.Set(true)
				summary.Set("Build succeeded")
				tt.Frame()
				if !tt.FrameRequested() && tt.Timers() == 0 && !tt.Animating() {
					t.Fatalf("%s: real Succeeded receipt did not trigger status transition after decorative clear", tc.name)
				}
				tt.Advance(90 * time.Millisecond)
				sumRect, ok := tt.Find("Build succeeded")
				if !ok {
					t.Fatalf("%s: missing settled summary during delayed roll", tc.name)
				}
				mid := regionPixels(tt, int(sumRect.X)-2, int(sumRect.Y)-4, int(sumRect.X+sumRect.W)+2, int(sumRect.Y+sumRect.H)+4)
				tt.Advance(700 * time.Millisecond)
				if tt.FrameRequested() || tt.Timers() != 0 {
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
		gs := card.NewToolGroupState()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(8)).Children(func() {
				card.ToolGroup(gs, card.ToolGroupOptions{
					FollowingText: true,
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
						ui.Text("Child task")
					},
				})
			})
		}, testkit.WithSize(420, 120), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester

		if err := tt.Click("Process 1 running Working"); err != nil {
			t.Fatal(err)
		}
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
		busy := ui.NewSignal(true)
		succeeded := ui.NewSignal(false)
		failed := ui.NewSignal(false)
		summary := ui.NewSignal("Running checks...")
		status := ui.NewSignal("Running")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(8)).Children(func() {
				card.ToolCall(nil, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Command",
					NameWidth:          76,
					Icon:               icons.Terminal(),
					SummaryFunc:        summary.Get,
					StatusFunc:         status.Get,
					HideStatusTextFunc: succeeded.Get,
					BusyFunc:           busy.Get,
					SucceededFunc:      succeeded.Get,
					FailedFunc:         failed.Get,
					ActivityMarkerOnly: true,
				})
			})
		}, testkit.WithSize(420, 72), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester

		busy.Set(false)
		succeeded.Set(true)
		summary.Set("Checks passed")
		status.Set("Done")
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

		succeeded.Set(false)
		failed.Set(true)
		summary.Set("Post-check failed")
		status.Set("Failed")
		tt.Frame()
		if greens := countDominantGreenPixels(tt.Image(), slotL, slotT, slotR, slotB); greens != 0 {
			t.Fatalf("stale green check persisted (%d green pixels) on same frame after reclassification to Failed", greens)
		}
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("reclassification to Failed kept stale check animation running: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
		}
	})

	t.Run("queued question card spins with visible status pill and settles cleanly on delivery", func(t *testing.T) {
		busy := ui.NewSignal(true)
		succeeded := ui.NewSignal(false)
		status := ui.NewSignal("Next turn")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(8)).Children(func() {
				card.ToolCall(nil, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Question",
					NameWidth:          76,
					Icon:               icons.MessageCircle(),
					Summary:            "Send the report after review",
					StatusFunc:         status.Get,
					BusyFunc:           busy.Get,
					SucceededFunc:      succeeded.Get,
					ActivityMarkerOnly: true,
					StatusColorFunc: func() s.Color {
						if busy.Get() {
							return s.Palette.Focus
						}
						return s.Color{}
					},
				})
			})
		}, testkit.WithSize(460, 72), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester

		if (!tt.FrameRequested() && tt.Timers() == 0) || !tt.HasText("Next turn") {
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

		busy.Set(false)
		succeeded.Set(true)
		status.Set("Replied later")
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
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatal("delivered question did not settle to zero pending frames")
		}
	})
}

func TestToolCallStabilityIdentityAccessibilityAndArcContinuity(t *testing.T) {
	t.Run("adding TrailingAction on completion preserves handoff and ResultMark never remounts", func(t *testing.T) {
		busy := ui.NewSignal(true)
		succeeded := ui.NewSignal(false)
		withTrailing := ui.NewSignal(false)
		summary := ui.NewSignal("Editing file...")
		resultMarkMounts := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(8)).Children(func() {
				card.ToolCall(nil, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Edit",
					NameWidth:          72,
					Icon:               icons.FilePenLine(),
					SummaryFunc:        summary.Get,
					HideStatusText:     true,
					BusyFunc:           busy.Get,
					SucceededFunc:      succeeded.Get,
					ActivityMarkerOnly: true,
					ResultMark: func() {
						resultMarkMounts++
						ui.Box().Style(s.Width(10), s.Height(10), s.Radius(5), s.Background(s.Palette.Accent))
					},
					TrailingActionFunc: func() *card.ToolCallAction {
						if !withTrailing.Get() {
							return nil
						}
						return &card.ToolCallAction{
							Icon:    icons.FileDiff(),
							Label:   "Open diff",
							OnClick: func() {},
						}
					},
				})
			})
		}, testkit.WithSize(420, 72), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester

		busy.Set(false)
		succeeded.Set(true)
		withTrailing.Set(true)
		summary.Set("ui/card/tool_call.go")
		tt.Frame()
		if !tt.FrameRequested() && tt.Timers() == 0 && !tt.Animating() {
			t.Fatal("adding TrailingAction on completion frame dropped status handoff/roll")
		}
		tt.Advance(90 * time.Millisecond)
		if resultMarkMounts != 1 {
			t.Fatalf("ResultMark mounted %d times during handoff, want 1", resultMarkMounts)
		}
		tt.Advance(300 * time.Millisecond)
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatal("completion with TrailingAction and ResultMark did not settle")
		}
		if resultMarkMounts != 1 {
			t.Fatalf("ResultMark remounted on settle (%d instances, want 1)", resultMarkMounts)
		}
	})

	t.Run("narrow 390 DIP summary link keeps width and DiffStats anchored during roll and cancels on ExpandedSummary", func(t *testing.T) {
		open := ui.NewSignal(false)
		busy := ui.NewSignal(true)
		succeeded := ui.NewSignal(false)
		opened := 0
		summary := ui.NewSignal("internal/gallery/very_long_component_filename.go")
		expandedSummary := "Expanded summary view"
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(8)).Children(func() {
				card.ToolCall(open, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Edit",
					NameWidth:          64,
					Icon:               icons.FilePenLine(),
					SummaryFunc:        summary.Get,
					ExpandedSummary:    expandedSummary,
					OnOpenSummary:      func() { opened++ },
					OpenSummaryLabel:   "Open file",
					DiffStats:          &card.ToolCallDiffStats{Added: 12},
					TrailingAction:     &card.ToolCallAction{Icon: icons.FileDiff(), Label: "Open diff", OnClick: func() {}},
					Elapsed:            "0.4 s",
					HideStatusText:     true,
					BusyFunc:           busy.Get,
					SucceededFunc:      succeeded.Get,
					ActivityMarkerOnly: true,
					Detail:             func() { ui.Text("diff body") },
				})
			})
		}, testkit.WithSize(390, 120), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester
		tt.Frame()

		btnBefore, ok1 := tt.AccessByRole(ui.RoleButton, "Open file")
		statBefore, ok2 := tt.Find("+12")
		if !ok1 || !ok2 {
			t.Fatalf("missing narrow link elements: btn=%v stat=%v", ok1, ok2)
		}
		pt := ui.Point{X: btnBefore.Bounds.X + btnBefore.Bounds.W - 4, Y: btnBefore.Bounds.Y + btnBefore.Bounds.H/2}
		tt.ClickAt(pt)
		if opened != 1 {
			t.Fatalf("click before handoff did not hit summary button: opened=%d", opened)
		}

		busy.Set(false)
		succeeded.Set(true)
		summary.Set("a.go")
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
		tt.ClickAt(pt)
		if opened != 2 || open.Peek() {
			t.Fatalf("original click coordinate at 80ms missed summary button or toggled card: opened=%d open=%v", opened, open.Peek())
		}

		tt.Advance(70 * time.Millisecond)
		btnLate, _ := tt.AccessByRole(ui.RoleButton, "Open file")
		statLate, _ := tt.Find("+12")
		if btnLate.Bounds.W < btnBefore.Bounds.W {
			t.Fatalf("summary button shrunk at 150ms: before=%.1f late=%.1f", btnBefore.Bounds.W, btnLate.Bounds.W)
		}
		if statLate.X != statBefore.X {
			t.Fatalf("+12 shifted at 150ms: before=%.1f late=%.1f", statBefore.X, statLate.X)
		}
		tt.ClickAt(pt)
		if opened != 3 || open.Peek() {
			t.Fatalf("original click coordinate at 150ms missed summary button or expanded card: opened=%d open=%v", opened, open.Peek())
		}

		open.Set(true)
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
				open := ui.NewSignal(false)
				busy := ui.NewSignal(true)
				failed := ui.NewSignal(false)
				summary := ui.NewSignal("Running step")
				status := ui.NewSignal("Running")
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(8)).Children(func() {
						o := card.ToolCallOptions{
							Style:              card.ToolCallOutlined,
							Name:               "Command",
							Icon:               icons.Terminal(),
							SummaryFunc:        summary.Get,
							StatusFunc:         status.Get,
							BusyFunc:           busy.Get,
							FailedFunc:         failed.Get,
							ActivityMarkerOnly: true,
						}
						var exp *ui.Signal[bool]
						if mode == "disclosure" || mode == "link" {
							exp = open
							o.Detail = func() { ui.Text("body") }
						}
						if mode == "link" {
							o.OnOpenSummary = func() {}
							o.OpenSummaryLabel = "Open result"
						}
						card.ToolCall(exp, o)
					})
				}, testkit.WithSize(420, 96), testkit.WithMode(theme.AppearanceDark))
				tt := h.Tester

				busy.Set(false)
				failed.Set(true)
				summary.Set("A result")
				status.Set("Fail")
				tt.Frame()
				tt.Advance(90 * time.Millisecond)

				checkNoDuplicatePassiveText := func(stage string) {
					if _, dup := tt.AccessByRole(ui.RoleText, "A result"); dup {
						t.Fatalf("%s (%s): passive summary duplicated as RoleText in accessibility tree", mode, stage)
					}
					if _, dup := tt.AccessByRole(ui.RoleText, "Fail"); dup {
						t.Fatalf("%s (%s): passive status duplicated as RoleText in accessibility tree", mode, stage)
					}
					if _, ghost := tt.AccessNamed("Running step"); ghost {
						t.Fatalf("%s (%s): ghost summary leaked into accessibility tree", mode, stage)
					}
					if mode == "plain" {
						if _, ok := tt.AccessNamed("Command A result Fail"); !ok {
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
				if tt.FrameRequested() || tt.Timers() != 0 {
					t.Fatalf("%s did not settle", mode)
				}
				checkNoDuplicatePassiveText("settled")
			})
		}
	})

	t.Run("frame-0 frozen Arc matches public Spinner Arc at identical phase", func(t *testing.T) {
		busy := ui.NewSignal(true)
		statusIcon := ui.NewSignal[*ui.SVG](nil)
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Column().Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
				s.Padding(8),
				s.Gap(12),
			).Children(func() {
				card.ToolCall(nil, card.ToolCallOptions{
					Style:              card.ToolCallQuiet,
					Name:               "Command",
					Icon:               icons.Terminal(),
					Summary:            "Check arc",
					Status:             "Running",
					HideStatusText:     true,
					BusyFunc:           busy.Get,
					StatusIconFunc:     statusIcon.Get,
					ActivityMarkerOnly: true,
				})
				spinner.Spinner(spinner.Options{
					Size:  spinner.Small,
					Color: func() s.Color { return tok.Get().Status.Info.Mark },
					Label: prop.Str("ArcRef"),
				})
			})
		}, testkit.WithSize(420, 120), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester

		tt.Advance(240 * time.Millisecond)

		headRect, ok1 := tt.Find("Command Check arc Running")
		refNode, ok2 := tt.AccessByRole(ui.RoleProgress, "ArcRef")
		if !ok1 || !ok2 {
			t.Fatalf("missing elements for Arc parity check: head=%v ref=%v", ok1, ok2)
		}
		refRect := refNode.Bounds
		slotX := int(headRect.X+headRect.W) - 8 - 13 - 6 - 16
		slotY := int(headRect.Y + (headRect.H-16)/2)
		slotRect := ui.Rect{X: float32(slotX), Y: float32(slotY), W: 16, H: 16}

		// Compare running Arc against public Spinner Arc at identical timestamp T.
		gotBusy := regionPixels(tt, int(slotRect.X), int(slotRect.Y), int(slotRect.X+16), int(slotRect.Y+16))
		want := regionPixels(tt, int(refRect.X), int(refRect.Y), int(refRect.X+16), int(refRect.Y+16))
		if ok, diffPx, maxDiff := arcRegionsMatch(gotBusy, want, 8, 16); !ok {
			t.Fatalf("running Arc pixels differed from public Spinner Arc at identical phase (slot=%v ref=%v diffPx=%d maxDiff=%d)", slotRect, refRect, diffPx, maxDiff)
		}

		// Freeze into handoff and verify smooth transition to CircleSlash without jumping.
		busy.Set(false)
		statusIcon.Set(icons.CircleSlash())
		tt.Frame()
		mid := regionPixels(tt, int(slotRect.X), int(slotRect.Y), int(slotRect.X+16), int(slotRect.Y+16))
		tt.Advance(260 * time.Millisecond)
		settled := regionPixels(tt, int(slotRect.X), int(slotRect.Y), int(slotRect.X+16), int(slotRect.Y+16))
		if bytes.Equal(mid, settled) {
			t.Fatal("frozen Arc handoff did not animate between initial handoff frame and settled CircleSlash")
		}
		tt.Frame()
		afterSettle := regionPixels(tt, int(slotRect.X), int(slotRect.Y), int(slotRect.X+16), int(slotRect.Y+16))
		if !bytes.Equal(settled, afterSettle) {
			t.Fatal("frozen Arc handoff slot kept changing after settling")
		}
	})

	t.Run("late TrailingAction 80ms mid-handoff keeps ResultMark mounted once and standalone ToolCallHeader preserves handoff", func(t *testing.T) {
		busy := ui.NewSignal(true)
		succeeded := ui.NewSignal(false)
		withTrailing := ui.NewSignal(false)
		summary := ui.NewSignal("Editing file...")
		resultMarkMounts := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(8)).Children(func() {
				card.ToolCall(nil, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Edit",
					NameWidth:          72,
					Icon:               icons.FilePenLine(),
					SummaryFunc:        summary.Get,
					HideStatusText:     true,
					BusyFunc:           busy.Get,
					SucceededFunc:      succeeded.Get,
					ActivityMarkerOnly: true,
					ResultMark: func() {
						resultMarkMounts++
						ui.Box().Style(s.Width(10), s.Height(10), s.Radius(5), s.Background(s.Palette.Accent))
					},
					TrailingActionFunc: func() *card.ToolCallAction {
						if !withTrailing.Get() {
							return nil
						}
						return &card.ToolCallAction{
							Icon:    icons.FileDiff(),
							Label:   "Open diff",
							OnClick: func() {},
						}
					},
				})
			})
		}, testkit.WithSize(420, 72), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester

		busy.Set(false)
		succeeded.Set(true)
		summary.Set("ui/card/tool_call.go")
		tt.Frame()
		tt.Advance(80 * time.Millisecond)
		if resultMarkMounts != 1 {
			t.Fatalf("ResultMark mounted %d times before late TrailingAction, want 1", resultMarkMounts)
		}
		withTrailing.Set(true)
		tt.Frame()
		if resultMarkMounts != 1 {
			t.Fatalf("adding TrailingAction 80ms mid-handoff remounted ResultMark (%d mounts, want 1)", resultMarkMounts)
		}
		tt.Advance(300 * time.Millisecond)
		if tt.FrameRequested() || tt.Timers() != 0 || resultMarkMounts != 1 {
			t.Fatalf("late TrailingAction did not settle cleanly (req=%v timers=%d mounts=%d)", tt.FrameRequested(), tt.Timers(), resultMarkMounts)
		}

		hdrBusy := ui.NewSignal(true)
		hdrSucceeded := ui.NewSignal(false)
		hdrTrailing := ui.NewSignal(false)
		hdrSummary := ui.NewSignal("Running standalone...")
		hdrOpen := ui.NewSignal(false)
		hdrResultMarkMounts := 0
		hdrH := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(8)).Children(func() {
				card.ToolCallHeader(hdrOpen, card.ToolCallOptions{
					Name:               "Command",
					NameWidth:          72,
					Icon:               icons.Terminal(),
					SummaryFunc:        hdrSummary.Get,
					HideStatusText:     true,
					BusyFunc:           hdrBusy.Get,
					SucceededFunc:      hdrSucceeded.Get,
					ActivityMarkerOnly: true,
					ResultMark: func() {
						hdrResultMarkMounts++
						ui.Box().Style(s.Width(10), s.Height(10), s.Radius(5), s.Background(s.Palette.Accent))
					},
					TrailingActionFunc: func() *card.ToolCallAction {
						if !hdrTrailing.Get() {
							return nil
						}
						return &card.ToolCallAction{
							Icon:    icons.FileDiff(),
							Label:   "Open diff",
							OnClick: func() {},
						}
					},
				})
			})
		}, testkit.WithSize(420, 72), testkit.WithMode(theme.AppearanceDark))
		hdrTT := hdrH.Tester
		hdrBusy.Set(false)
		hdrSucceeded.Set(true)
		hdrSummary.Set("Standalone done")
		hdrTT.Frame()
		if !hdrTT.FrameRequested() && hdrTT.Timers() == 0 && !hdrTT.Animating() {
			t.Fatal("standalone ToolCallHeader dropped status handoff on completion")
		}
		hdrTT.Advance(80 * time.Millisecond)
		if hdrResultMarkMounts != 1 {
			t.Fatalf("standalone ResultMark mounted %d times before late TrailingAction, want 1", hdrResultMarkMounts)
		}
		hdrTrailing.Set(true)
		hdrTT.Frame()
		if hdrResultMarkMounts != 1 {
			t.Fatalf("standalone ToolCallHeader remounted ResultMark when TrailingAction was added 80ms mid-handoff (%d mounts, want 1)", hdrResultMarkMounts)
		}
		hdrTT.Advance(700 * time.Millisecond)
		if hdrTT.FrameRequested() || hdrTT.Timers() != 0 || hdrResultMarkMounts != 1 {
			t.Fatalf("standalone ToolCallHeader did not settle cleanly (req=%v timers=%d mounts=%d)", hdrTT.FrameRequested(), hdrTT.Timers(), hdrResultMarkMounts)
		}
	})

	t.Run("late ExpandedSummary on an already-open card cancels an in-flight summary roll", func(t *testing.T) {
		open := ui.NewSignal(true)
		busy := ui.NewSignal(true)
		succeeded := ui.NewSignal(false)
		summary := ui.NewSignal("Running long summary...")
		expandedSummary := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(8)).Children(func() {
				card.ToolCall(open, card.ToolCallOptions{
					Style:               card.ToolCallOutlined,
					Name:                "Command",
					Icon:                icons.Terminal(),
					SummaryFunc:         summary.Get,
					ExpandedSummaryFunc: expandedSummary.Get,
					HideStatusText:      true,
					BusyFunc:            busy.Get,
					SucceededFunc:       succeeded.Get,
					ActivityMarkerOnly:  true,
					Detail:              func() { ui.Text("detail") },
				})
			})
		}, testkit.WithSize(420, 100), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester

		busy.Set(false)
		succeeded.Set(true)
		summary.Set("Short done")
		tt.Frame()
		tt.Advance(80 * time.Millisecond)
		expandedSummary.Set("Expanded detail summary")
		tt.Frame()
		if !tt.HasText("Expanded detail summary") {
			t.Fatal("missing late ExpandedSummary on already-open card")
		}
		if tt.HasText("Running long summary...") {
			t.Fatal("old summary kept rolling after late ExpandedSummary arrived on already-open card")
		}
	})

	t.Run("always-open card with Detail and ExpandedSummary exposes visible ExpandedSummary in accessibility tree", func(t *testing.T) {
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(8)).Children(func() {
				card.ToolCall(nil, card.ToolCallOptions{
					Style:              card.ToolCallOutlined,
					Name:               "Command",
					Icon:               icons.Terminal(),
					Summary:            "Short summary",
					ExpandedSummary:    "Visible expanded summary",
					Status:             "Done",
					Succeeded:          true,
					ActivityMarkerOnly: true,
					Detail:             func() { ui.Text("body") },
				})
			})
		}, testkit.WithSize(420, 100), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester

		if _, ok := tt.AccessNamed("Command Visible expanded summary Done"); !ok {
			t.Fatalf("always-open card accessibility label did not include visible ExpandedSummary")
		}
	})

	checkOffscreenCompletion := func(t *testing.T, screenReader bool) {
		open := ui.NewSignal(true)
		busy := ui.NewSignal(true)
		succeeded := ui.NewSignal(false)
		summary := ui.NewSignal("Running...")
		sv := ui.NewScrollState()
		sv.ScrollTo(0, 180)
		h := testkit.New(t, func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(sv).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Children(func() {
					card.ToolCall(open, card.ToolCallOptions{
						Style:              card.ToolCallOutlined,
						Name:               "Command",
						Icon:               icons.Terminal(),
						SummaryFunc:        summary.Get,
						HideStatusText:     true,
						BusyFunc:           busy.Get,
						SucceededFunc:      succeeded.Get,
						ActivityMarkerOnly: true,
						Detail: func() {
							ui.Box().Style(s.Width(s.Fill), s.Height(480))
						},
					})
				})
			})
		}, testkit.WithSize(420, 160), testkit.WithMode(theme.AppearanceDark))
		tt := h.Tester
		if screenReader {
			tt.UseScreenReader()
		}

		tt.Frame()
		busy.Set(false)
		succeeded.Set(true)
		summary.Set("Completed offscreen")
		tt.Frame()
		if screenReader {
			header, ok := tt.AccessByRole(ui.RoleDisclosure, "Command Completed offscreen")
			if !ok || !header.Offscreen {
				t.Fatalf("missing updated offscreen disclosure: %v", tt.AccessAll())
			}
		}
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("completion with offscreen header (body still in view) scheduled work: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
		}
		before := tt.Stats()
		tt.Advance(250 * time.Millisecond)
		after := tt.Stats()
		if after.Made != before.Made || after.Measured != before.Measured || tt.Timers() != 0 {
			t.Fatalf("completion with offscreen header did work over 250ms: Made=%d Measured=%d timers=%d", after.Made-before.Made, after.Measured-before.Measured, tt.Timers())
		}
	}
	t.Run("offscreen header of scrolled open ToolCall schedules zero rebuilds on completion", func(t *testing.T) {
		checkOffscreenCompletion(t, false)
	})
	t.Run("offscreen header stays idle when a screen reader reads the completed call", func(t *testing.T) {
		checkOffscreenCompletion(t, true)
	})
}
