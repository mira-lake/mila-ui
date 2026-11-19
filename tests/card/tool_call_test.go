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

func TestPixelOrbitPaintsOnlyTheStatusSlot(t *testing.T) {
	for _, open := range []bool{false, true} {
		for _, reduced := range []bool{false, true} {
			busy := true
			builds := 0
			tt := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				ui.Column(c).Fill().Padding(12).Children(func() {
					card.ToolCall(c, &open, card.ToolCallOptions{Name: "Retry", Summary: "Attempt 2", Busy: busy, PixelOrbit: true, Succeeded: !busy, Detail: func() { ui.Text(c, "HTTP 503").Height(60) }})
				})
			}, 320, 130, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})
			first := bytes.Clone(tt.Image().Pix)
			before := builds
			tt.Advance(300 * time.Millisecond)
			after := tt.Image()
			changed := 0
			for y := range after.Bounds().Dy() {
				for x := range after.Bounds().Dx() {
					i := after.PixOffset(x, y)
					if bytes.Equal(first[i:i+4], after.Pix[i:i+4]) {
						continue
					}
					changed++
					if x < 260 || x >= 284 || y < 16 || y > 38 {
						t.Fatalf("pixel moved outside retry mark at %d,%d", x, y)
					}
				}
			}
			if (changed > 0) == reduced || builds != before {
				t.Fatalf("reduced=%v changed=%d builds=%d", reduced, changed, builds-before)
			}
			busy = false
			tt.Frame()
			still := bytes.Clone(tt.Image().Pix)
			tt.Advance(2 * time.Second)
			if tt.FramePending() || !bytes.Equal(still, tt.Image().Pix) {
				t.Fatal("settled retry still requested activity")
			}
		}
	}
}
