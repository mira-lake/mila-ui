package actioncluster

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/clustercore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

type clusterStateKey struct{}

type clusterState struct {
	layoutSpec       clustercore.LayoutSpec
	layout           clustercore.ResolvedLayout
	motion           clustercore.ClusterMotion
	lastTick         time.Time
	lastAnchor       ui.Rect
	wasVisible       bool
	openGen          uint64
	openedByHover    bool
	focusFirst       bool
	returnFocus      bool
	hoverDwell       overlay.HoverDwell
	leaveSince       time.Time
	hoverSuppress    bool
	suppressCloseTip bool
	pendingGen       uint64
	pendingID        string

	// Reusable per-frame paint buffers to avoid heap allocations in Draw.
	paintCircles  []clustercore.Circle
	paintProgress []float64
	paintBridges  []clustercore.Bridge
}

func (s *clusterState) stepTo(now time.Time) bool {
	if !s.motion.Animating() {
		s.lastTick = now
		return false
	}
	if s.lastTick.IsZero() {
		s.lastTick = now
		return true
	}
	dt := now.Sub(s.lastTick).Seconds()
	if dt < 0 {
		s.lastTick = now
		return true
	}
	s.lastTick = now
	return s.motion.Step(dt)
}

func (s *clusterState) syncMotion(open bool, ids []string, instant bool, now time.Time) {
	prevOpen := s.motion.Open
	prevInit := s.motion.Initialized
	s.motion.SyncIDs(open, ids, instant)
	if !prevInit || open != prevOpen || instant {
		s.lastTick = now
		if open && !prevOpen {
			s.openGen++
			s.pendingID = ""
			s.suppressCloseTip = true
		}
	}
}

func (s *clusterState) clearPending() {
	s.pendingID = ""
	s.pendingGen = 0
}

func (s *clusterState) resetHover() {
	s.hoverDwell.Reset()
	s.leaveSince = time.Time{}
	s.openedByHover = false
}

func (s *clusterState) updateHoverBefore(c *ui.Context, anchor ui.Element, open *bool, enabled, overTrigger bool) {
	if !enabled {
		s.resetHover()
		s.hoverSuppress = false
		return
	}
	if s.hoverSuppress {
		// Check real pointer coordinates against the anchor box so a one-frame
		// Hovered() drop right as the overlay unmounts never clears suppression
		// while the pointer is still resting on the trigger.
		stillOver := overTrigger
		if !stillOver {
			if px, py, over := c.Root().PointerPosition(); over {
				b := anchor.Bounds()
				if b.W <= 0 || b.H <= 0 {
					b = s.lastAnchor
				}
				stillOver = b.W > 0 && b.H > 0 && px >= b.X && px <= b.X+b.W && py >= b.Y && py <= b.Y+b.H
			}
		}
		if !stillOver {
			s.hoverSuppress = false
		}
		return
	}
	if *open {
		s.hoverDwell.Reset()
		return
	}
	if !overTrigger {
		s.hoverDwell.Reset()
		return
	}
	if s.hoverDwell.ReadyOn(c, anchor, overlay.HoverDelay(c, overlay.HoverOpenDelay, overlay.HoverOpenFloor)) {
		*open = true
		s.openedByHover = true
		s.leaveSince = time.Time{}
	}
}

func (s *clusterState) updateHoverAfter(c *ui.Context, open *bool, enabled, insideCluster bool) {
	if !enabled || !*open || !s.openedByHover {
		s.leaveSince = time.Time{}
		return
	}
	if insideCluster {
		s.leaveSince = time.Time{}
		return
	}
	now := c.Now()
	if s.leaveSince.IsZero() {
		s.leaveSince = now
		c.After(overlay.HoverPanelCloseDelay)
		return
	}
	elapsed := now.Sub(s.leaveSince)
	if elapsed >= overlay.HoverPanelCloseDelay {
		*open = false
		s.openedByHover = false
		s.leaveSince = time.Time{}
		s.clearPending()
		// Request an immediate rebuild so ReduceMotion/non-pulsing views drop
		// the overlay on the frame the grace period expires.
		c.Services().Invalidate()
		return
	}
	c.After(overlay.HoverPanelCloseDelay - elapsed)
}
