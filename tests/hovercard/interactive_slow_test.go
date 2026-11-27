package hovercard_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
)

func TestSlowInteractiveHoverCardDwellClickWarmHandoffAndEscape(t *testing.T) {
	if hovercard.SlowOpenDelay != 380*time.Millisecond || hovercard.SlowWarmDelay != 80*time.Millisecond {
		t.Fatalf("unexpected slow hover timing constants: open=%v warm=%v", hovercard.SlowOpenDelay, hovercard.SlowWarmDelay)
	}

	var scope hovercard.Scope
	clicks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Gap(10).Children(func() {
			for _, id := range []string{"row-1", "row-2"} {
				c.Key(id)
				row := button.Button(c, id, button.Options{})
				hovercard.HoverCard(c, row, hovercard.Options{
					ID:           id,
					Scope:        &scope,
					Placement:    hovercard.EndStart,
					OpenDelay:    hovercard.SlowOpenDelay,
					WarmDelay:    hovercard.SlowWarmDelay,
					Interactive:  true,
					Label:        "Card " + id,
					ReduceMotion: true,
				}, func() {
					ui.Column(c).Gap(8).Children(func() {
						ui.Text(c, "Details for "+id)
						c.Key("action")
						button.Button(c, "Open family "+id, button.Options{
							Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: true},
						}).OnClick(func() {
							clicks++
							scope.Close()
						})
					})
				})
			}
		})
	}, 720, 320)

	// 1. Slow cold dwell (380ms): rapid sweep at 300ms must not open.
	moveToHoverTrigger(t, tt, "row-1")
	tt.Advance(300 * time.Millisecond)
	if scope.IsOpen() {
		t.Fatal("slow hover card opened before SlowOpenDelay elapsed")
	}
	tt.Advance(90 * time.Millisecond)
	if !scope.IsOpen() || scope.ActiveID() != "row-1" {
		t.Fatalf("slow hover card did not open after SlowOpenDelay: open=%v active=%q", scope.IsOpen(), scope.ActiveID())
	}

	// Interactive card exposes RoleDialog (not RoleTooltip).
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Card row-1"); !ok {
		t.Fatal("interactive hover card did not expose RoleDialog")
	}

	// 2. Calm warm handoff (80ms): moving to sibling waits SlowWarmDelay before swapping.
	moveToHoverTrigger(t, tt, "row-2")
	tt.Advance(45 * time.Millisecond)
	if scope.ActiveID() != "row-1" {
		t.Fatalf("warm handoff swapped early at 45ms: active=%q", scope.ActiveID())
	}
	tt.Advance(50 * time.Millisecond)
	if scope.ActiveID() != "row-2" {
		t.Fatalf("warm handoff did not switch to row-2 after SlowWarmDelay: active=%q", scope.ActiveID())
	}

	// 3. Pointer enters interactive card and clicks its action button; Scope.Close inside OnClick settles cleanly.
	actBounds, ok := tt.Find("Open family row-2")
	if !ok {
		t.Fatal("missing interactive action button inside open card")
	}
	tt.Move(actBounds.X+actBounds.W/2, actBounds.Y+actBounds.H/2)
	tt.Frame()
	if !scope.IsOpen() {
		t.Fatal("interactive card closed while pointer moved onto its button")
	}
	tt.ClickAt(actBounds.X+actBounds.W/2, actBounds.Y+actBounds.H/2)
	tt.Frame()
	if clicks != 1 || scope.IsOpen() {
		t.Fatalf("in-card button click failed or failed to close scope: clicks=%d open=%v", clicks, scope.IsOpen())
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("closed interactive hover card kept requesting frames")
	}
}

func TestInteractiveHoverCardKeepsFocusAndRestoresOnEscape(t *testing.T) {
	var scope hovercard.Scope
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Padding(24).Children(func() {
			c.Key("anchor")
			anchor := button.Button(c, "Session row", button.Options{})
			hovercard.HoverCard(c, anchor, hovercard.Options{
				ID:           "session-row",
				Scope:        &scope,
				Placement:    hovercard.EndStart,
				OpenDelay:    hovercard.SlowOpenDelay,
				Interactive:  true,
				Label:        "Session details",
				ReduceMotion: true,
			}, func() {
				c.Key("panel-btn")
				button.Button(c, "Inspect family", button.Options{})
			})
		})
	}, 720, 260)

	moveToHoverTrigger(t, tt, "Session row")
	tt.Advance(hovercard.SlowOpenDelay + 20*time.Millisecond)
	if !scope.IsOpen() {
		t.Fatal("interactive hover card failed to open")
	}
	// Click inside card button without closing Scope, focusing it, then move pointer away.
	btn, ok := tt.Find("Inspect family")
	if !ok {
		t.Fatal("missing Inspect family button")
	}
	tt.ClickAt(btn.X+btn.W/2, btn.Y+btn.H/2)
	tt.Move(680, 220)
	tt.Advance(hovercard.DefaultCloseDelay + 100*time.Millisecond)
	if !scope.IsOpen() {
		t.Fatal("interactive hover card dismissed while keyboard focus remained inside panel")
	}

	// Pressing Escape dismisses, settles with zero pending frames, and returns focus to anchor.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Advance(time.Second)
	if scope.IsOpen() || tt.FramePending() {
		t.Fatalf("Escape did not settle interactive hover card: open=%v pending=%v", scope.IsOpen(), tt.FramePending())
	}
	anchorInfo, ok := tt.AccessByRole(ui.RoleButton, "Session row")
	if !ok || !anchorInfo.Focused {
		t.Fatalf("Escape did not restore focus to anchor trigger: found=%v focused=%v", ok, anchorInfo.Focused)
	}

	// Re-open via hover and verify clicking outside dismisses cleanly.
	tt.Move(680, 220)
	tt.Frame()
	moveToHoverTrigger(t, tt, "Session row")
	tt.Advance(hovercard.SlowOpenDelay + 20*time.Millisecond)
	if !scope.IsOpen() {
		t.Fatal("interactive hover card failed to re-open after Escape")
	}
	tt.ClickAt(680, 220)
	tt.Frame()
	tt.Advance(time.Second)
	if scope.IsOpen() || tt.FramePending() {
		t.Fatalf("clicking outside did not dismiss and settle interactive card: open=%v pending=%v", scope.IsOpen(), tt.FramePending())
	}
}
