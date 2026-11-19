package card_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
)

func TestToolCallMotionIsConfinedToTheRunningOutlineAndMark(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		busy := true
		builds := 0
		tt := ui.NewTesterWith(func(c *ui.Context) {
			builds++
			ui.Column(c).Fill().Padding(12).Children(func() {
				card.ToolCall(c, nil, card.ToolCallOptions{Name: "Read", Summary: "report.txt", Busy: busy, Succeeded: !busy})
			})
		}, 420, 100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})
		image := tt.Image()
		before := bytes.Clone(image.Pix)
		beforeBuilds := builds
		tt.Advance(900 * time.Millisecond)
		image = tt.Image()
		edgeChanged := false
		for y := 11; y < 15; y++ {
			i := image.PixOffset(24, y)
			j := image.PixOffset(390, y)
			edgeChanged = edgeChanged || !bytes.Equal(before[i:j], image.Pix[i:j])
		}
		i := image.PixOffset(200, 26)
		if edgeChanged == reduced || !bytes.Equal(before[i:i+4], image.Pix[i:i+4]) || builds != beforeBuilds {
			t.Fatalf("reduced=%v edge changed=%v view builds=%d, expected %d", reduced, edgeChanged, builds, beforeBuilds)
		}
		busy = false
		tt.Frame()
		still := bytes.Clone(tt.Image().Pix)
		tt.Advance(time.Second)
		if !bytes.Equal(still, tt.Image().Pix) || tt.FramePending() {
			t.Fatal("completed card continued animating")
		}
	}
}

func TestToolCallExpandedOutputStaysStillDuringExecution(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12).Children(func() {
			card.ToolCall(c, &open, card.ToolCallOptions{Name: "Run", Summary: "go test", Status: "Running", Busy: true,
				Detail: func() { ui.Text(c, "Output").Height(100) },
			})
		})
	}, 420, 175)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if !open {
		t.Fatal("keyboard did not open the running call")
	}
	before := bytes.Clone(tt.Image().Pix)
	tt.Advance(900 * time.Millisecond)
	after := tt.Image()
	cut := after.PixOffset(0, 48)
	if !bytes.Equal(before[cut:], after.Pix[cut:]) || bytes.Equal(before[:cut], after.Pix[:cut]) {
		t.Fatal("activity should be visible only in the running header")
	}
}

func TestRetrySquaresTravelAlongAllFourHeaderEdges(t *testing.T) {
	for _, open := range []bool{false, true} {
		for _, reduced := range []bool{false, true} {
			busy := false
			tt := ui.NewTesterWith(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(12).Children(func() {
					card.ToolCall(c, &open, card.ToolCallOptions{Name: "Retry", Summary: "Attempt 2", Status: "Retrying", HideStatusText: true, Busy: busy, PixelOutline: true,
						Detail: func() { ui.Text(c, "HTTP 503").Height(60) }})
				})
			}, 320, 130, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})
			header, ok := tt.Find("Retry Attempt 2 Retrying")
			if !ok {
				t.Fatal("missing retry header")
			}
			left, right, top, bottom := int(header.X), int(header.X+header.W), int(header.Y), int(header.Y+header.H)
			rest := bytes.Clone(tt.Image().Pix)
			busy = true
			tt.Frame()
			var seen [4]bool
			maxRuns := 0
			var firstEdge []byte
			moved := false
			for step := range 51 {
				frame := tt.Image()
				edge := make([]byte, 0, 2400)
				for y := top - 1; y <= bottom; y++ {
					runs := 0
					wasLit := false
					for x := left - 1; x <= right; x++ {
						if x > left+2 && x < right-3 && y > top+2 && y < bottom-3 {
							continue
						}
						i := frame.PixOffset(x, y)
						edge = append(edge, frame.Pix[i:i+4]...)
						lit := !bytes.Equal(rest[i:i+4], frame.Pix[i:i+4])
						if lit {
							if y <= top+1 && x > left+6 && x < right-6 {
								seen[0] = true
							}
							if x >= right-2 && y > top+6 && y < bottom-6 {
								seen[1] = true
							}
							if y >= bottom-2 && x > left+6 && x < right-6 {
								seen[2] = true
							}
							if x <= left+1 && y > top+6 && y < bottom-6 {
								seen[3] = true
							}
							if !wasLit {
								runs++
							}
						}
						wasLit = lit
					}
					maxRuns = max(maxRuns, runs)
				}
				if step == 50 && !reduced && bytes.Equal(firstEdge, edge) {
					t.Fatal("middle squares repeated exactly when the head completed its lap")
				}
				if step == 0 {
					firstEdge = edge
				} else if !bytes.Equal(edge, firstEdge) {
					moved = true
				}
				cut := frame.PixOffset(0, bottom+2)
				if !bytes.Equal(frame.Pix[cut:], rest[cut:]) {
					t.Fatal("retry trail moved into the detail body")
				}
				tt.Advance(120 * time.Millisecond)
			}
			if moved == reduced || maxRuns < 6 || (!reduced && (maxRuns < 20 || seen != [4]bool{true, true, true, true})) {
				t.Fatalf("open=%t reduced=%t moved=%t edges=%v separated runs=%d", open, reduced, moved, seen, maxRuns)
			}
			busy = false
			tt.Frame()
			tt.Advance(2 * time.Second)
			if tt.FramePending() || !bytes.Equal(rest, tt.Image().Pix) {
				t.Fatal("retry outline did not settle")
			}
		}
	}
}
