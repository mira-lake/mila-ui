package actioncluster

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/clustercore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

type clusterState struct {
	layoutSpec      clustercore.LayoutSpec
	layout          clustercore.ResolvedLayout
	motion          clustercore.ClusterMotion
	lastTick        time.Time
	lastAnchor      ui.Rect
	openGen         uint64
	focusFirst      bool
	keepFocus       bool
	focusedItemBlur bool
	triggerPressed  bool
	hoverDwell      overlay.HoverDwell
	leaveGrace      overlay.LeaveGrace
	hoverSuppress   bool

	hostHovered     bool
	closeBtnHovered bool
	corridorHovered bool
	itemHovered     map[string]bool

	// Reusable per-frame paint buffers to avoid heap allocations in Draw.
	paintGen, paintRev uint64
	paintCircles       []clustercore.Circle
	paintProgress      []float64
	paintBridges       []clustercore.Bridge

	// Live geometry snapshot for HitTest corridor queries.
	corridorAnchor clustercore.Circle
	corridorItems  []clustercore.Circle
	corridorIsLine bool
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

func (s *clusterState) syncMotion(open bool, ids []string, instant bool, now time.Time) bool {
	prevOpen := s.motion.Open
	prevInit := s.motion.Initialized
	s.motion.SyncIDs(open, ids, instant)
	opened := false
	if !prevInit || open != prevOpen || instant {
		s.lastTick = now
		if open && !prevOpen {
			s.openGen++
			opened = true
		}
	}
	return opened
}

func (s *clusterState) resetHover() {
	s.hoverDwell.Reset()
	s.leaveGrace.Reset()
	s.closeBtnHovered = false
	s.corridorHovered = false
	clear(s.itemHovered)
}

func (s *clusterState) pointerInsideCluster() bool {
	if s.hostHovered || s.closeBtnHovered || s.corridorHovered {
		return true
	}
	for _, on := range s.itemHovered {
		if on {
			return true
		}
	}
	return false
}

func (s *clusterState) setItemHovered(key string, on bool) {
	if on {
		if s.itemHovered == nil {
			s.itemHovered = make(map[string]bool)
		}
		s.itemHovered[key] = true
		return
	}
	delete(s.itemHovered, key)
}

func (s *clusterState) updateCorridor(anchorCenter clustercore.Point, trigR, itemR float64, centers []clustercore.Point, isLine bool) {
	s.corridorAnchor = clustercore.Circle{CX: anchorCenter.X, CY: anchorCenter.Y, R: trigR}
	s.corridorItems = ensureCircles(s.corridorItems, len(centers))
	for i, ctr := range centers {
		s.corridorItems[i] = clustercore.Circle{CX: ctr.X, CY: ctr.Y, R: itemR}
	}
	s.corridorIsLine = isLine
}

func (s *clusterState) pointNearCorridor(x, y float32) bool {
	if s.corridorAnchor.R <= 0 {
		return false
	}
	return clustercore.PointNearCluster(float64(x), float64(y), s.corridorAnchor, s.corridorItems, s.corridorIsLine, clusterHoverPad)
}
