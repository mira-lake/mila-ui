package terrain_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/terrain"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestActivityTerrainSummaryStableOnIntraBreakpointResize(t *testing.T) {
	s := terrainFixture(t)
	h := testkit.New(t, func() {
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{
			Unit:        prop.Str("sessions"),
			ShowSummary: true,
		}).Label("Activity")
	}, testkit.WithSize(1000, 600), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	before := h.Stats()
	h.Resize(1001, 600)
	h.Frame()
	if made := h.Stats().Made - before.Made; made != 0 {
		t.Fatalf("1px resize within wide breakpoint rebuilt summary nodes: made=%d", made)
	}
}

func TestActivityTerrainEscapeBubblesWhenAtRest(t *testing.T) {
	s := terrainFixture(t)
	open := ui.NewSignal(true)

	h := testkit.New(t, func() {
		surface.Dialog(open, surface.DialogOptions{Title: prop.Str("Activity Modal")}, func() {
			terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{}).Label("Activity")
		}, nil, nil)
	}, testkit.WithSize(900, 680), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	// Focus the terrain stage inside the dialog while it is completely at rest.
	for range 12 {
		if h.Focused("活动地形舞台") {
			break
		}
		h.Key(0, ui.KeyTab)
	}
	if !h.Focused("活动地形舞台") {
		t.Fatal("could not focus terrain stage inside dialog")
	}

	// Highlight and select a cell via keyboard first: Escape resets terrain before bubbling.
	h.Key(0, ui.KeyRight)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	h.Frame()
	if s.Selected == "" {
		t.Fatal("expected Enter on stage to select an hour")
	}
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if !open.Peek() {
		t.Fatal("Escape closed dialog while terrain still had active zoom/selection to reset")
	}
	// Reset camera/highlight back to full rest (second Escape if zoomed then cleared).
	if s.Selected != "" {
		h.Key(0, ui.KeyEscape)
		h.Frame()
	}

	// Now at rest, Escape must bubble up and dismiss the enclosing dialog.
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if open.Peek() {
		t.Fatal("resting ActivityTerrain swallowed Escape and blocked dialog dismissal")
	}
}

func TestActivityTerrainPointerMoveWithinSameCellSkipsRedraw(t *testing.T) {
	s := terrainFixture(t)
	h := testkit.New(t, func() {
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{}).Label("Activity")
	}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	stage := h.MustAccessByRole(ui.RoleGroup, "活动地形舞台")
	// Move into empty margin of the stage (no face picked: Highlight stays -1).
	p1 := ui.Point{X: stage.Bounds.X + 4, Y: stage.Bounds.Y + 4}
	p2 := ui.Point{X: stage.Bounds.X + 5, Y: stage.Bounds.Y + 4}
	h.MoveTo(p1)
	h.Frame()

	before := h.Stats()
	h.MoveTo(p2)
	h.Frame()
	after := h.Stats()
	if painted := after.Painted - before.Painted; painted != 0 {
		t.Fatalf("1px pointer move with unchanged Highlight triggered repaint: painted=%d bindings=%d",
			painted, after.Bindings-before.Bindings)
	}
}

func TestActivityTerrainNilStateMutatorsAreSafe(t *testing.T) {
	var nilState *terrain.ActivityTerrainState
	nilState.SetSelected("hour-0")
	nilState.SetTopView(true)
}

func TestActivityTerrainReadoutHonorsDynamicReducedMotion(t *testing.T) {
	s := terrainFixture(t)
	reduced := ui.NewSignal(false)

	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{
				Unit: prop.Str("sessions"),
			}).Label("Activity")
		})
	}, testkit.WithSize(800, 600))
	h.SettleMotion(2 * time.Second)

	for range 12 {
		if h.Focused("活动地形舞台") {
			break
		}
		h.Key(0, ui.KeyTab)
	}
	if !h.Focused("活动地形舞台") {
		t.Fatal("could not focus terrain stage")
	}
	// Mount annotation readout while reduced motion is false.
	h.Key(0, ui.KeyRight)
	h.SettleMotion(time.Second)
	beforeReadout, ok := h.AccessByRole(ui.RoleStatus, "")
	if !ok || beforeReadout.Name == "" {
		t.Fatalf("expected non-empty terrain readout after initial KeyRight, got ok=%v name=%q", ok, beforeReadout.Name)
	}

	// Enable reduced motion dynamically via scoped theme, then change readout value.
	reduced.Set(true)
	h.Frame()
	h.Key(0, ui.KeyRight)
	h.Frame()
	afterReadout, ok := h.AccessByRole(ui.RoleStatus, "")
	if !ok || afterReadout.Name == "" || afterReadout.Name == beforeReadout.Name {
		t.Fatalf("expected terrain readout to advance on KeyRight: before=%q after=%q (ok=%v)",
			beforeReadout.Name, afterReadout.Name, ok)
	}
	if h.Animating() || h.FrameRequested() {
		t.Fatalf("readout animated after scoped reduced motion enabled: animating=%v frameReq=%v",
			h.Animating(), h.FrameRequested())
	}
}
