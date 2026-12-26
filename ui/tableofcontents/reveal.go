package tableofcontents

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	revealInset       = float32(6)
	scrollSpringOmega = 2 * math.Pi / 0.5
)

type activeRow struct {
	key         string
	top, height float32
}

func (r activeRow) moved(previous activeRow) bool {
	// Subtracting scrolled window coordinates may introduce subpixel drift.
	return r.key != previous.key || math.Abs(float64(r.top-previous.top)) > .25 || math.Abs(float64(r.height-previous.height)) > .25
}

type scrollGlide struct {
	active       bool
	keyboard     bool
	targetKey    string
	currentY     float64
	targetY      float64
	velocity     float64
	lastAppliedY float32
	hasApplied   bool
	stamp        time.Time
}

func (s *State) stopGlide() {
	s.glide = scrollGlide{}
}

func (s *State) cancelForManualScroll(now time.Time) {
	s.stopGlide()
	s.manualUntil = now.Add(2 * time.Second)
}

func (s *State) scrollViewport(viewport ui.Element, y, maxY, vpH float32) {
	viewport.ScrollTo(0, y)
	if s.onScroll != nil {
		s.onScroll(y, maxY, vpH)
	}
}

func (s *State) rowScrollRange(viewport, column ui.Element, key string) (curY, targetY, minVis, maxVis, maxY, vpH float32, inView, ok bool) {
	if key == "" {
		return 0, 0, 0, 0, 0, 0, false, false
	}
	rowEl, exists := s.rowSlots.Get(key)
	if !exists {
		return 0, 0, 0, 0, 0, 0, false, false
	}
	row := rowEl.LayoutBounds()
	origin := column.LayoutBounds()
	vp := viewport.LayoutBounds()
	if row.H <= 0 || origin.H <= 0 || vp.H <= 0 {
		return 0, 0, 0, 0, 0, 0, false, false
	}
	vpH = vp.H
	maxY = max(float32(0), origin.H-vp.H)
	curY = max(float32(0), min(vp.Y-origin.Y, maxY))
	localTop := row.Y - origin.Y
	if row.H > vp.H-2*revealInset {
		topTarget := max(float32(0), min(localTop-revealInset, maxY))
		minVis, maxVis = topTarget, topTarget
		targetY = topTarget
	} else {
		minVis = max(float32(0), min(localTop+row.H-vp.H+revealInset, maxY))
		maxVis = max(float32(0), min(localTop-revealInset, maxY))
		if minVis > maxVis {
			minVis = maxVis
		}
		switch {
		case row.Y < vp.Y+revealInset:
			targetY = maxVis
		case row.Y+row.H > vp.Y+vp.H-revealInset:
			targetY = minVis
		default:
			inView = true
			targetY = curY
		}
	}
	return curY, targetY, minVis, maxVis, maxY, vpH, inView, true
}

func (s *State) rowTargetY(viewport, column ui.Element, key string) (curY, targetY, maxY, vpH float32, inView, ok bool) {
	curY, targetY, _, _, maxY, vpH, inView, ok = s.rowScrollRange(viewport, column, key)
	return curY, targetY, maxY, vpH, inView, ok
}

func (s *State) refreshGlide(now time.Time, viewport, column ui.Element, reduced bool) bool {
	if !s.glide.active {
		return false
	}
	_, gliding := s.revealRow(now, viewport, column, s.glide.targetKey, reduced, s.glide.keyboard)
	return gliding
}

func (s *State) revealActive(now time.Time, viewport, column ui.Element, key string, reduced bool) (activeRow, bool) {
	if key == "" {
		if s.glide.active && !s.glide.keyboard && s.glide.targetKey == s.lastActive.key {
			s.stopGlide()
		}
		s.lastActive = activeRow{}
		s.revealPending = false
		return activeRow{}, s.glide.active
	}
	origin := column.LayoutBounds()
	if origin.H <= 0 {
		s.revealPending = true
		return activeRow{}, s.glide.active
	}
	rowEl, ok := s.rowSlots.Get(key)
	if !ok {
		s.revealPending = true
		return activeRow{}, s.glide.active
	}
	row := rowEl.LayoutBounds()
	if row.H <= 0 {
		s.revealPending = true
		return activeRow{}, s.glide.active
	}
	current := activeRow{key: key, top: row.Y - origin.Y, height: row.H}
	if current.moved(s.lastActive) || s.revealPending {
		// Preserve an in-flight keyboard reveal across reading updates,
		// viewport resize, or row reflow until the keyboard glide finishes,
		// its target disappears, or the user manually scrolls.
		if s.glide.active && s.glide.keyboard {
			if _, ok := s.rowSlots.Get(s.glide.targetKey); ok {
				s.lastActive = current
				s.revealPending = false
				s.refreshGlide(now, viewport, column, reduced)
				return current, s.glide.active
			}
			s.stopGlide()
		}
		if now.Before(s.manualUntil) {
			s.lastActive = current
			s.revealPending = false
		} else if ready, _ := s.revealRow(now, viewport, column, key, reduced, false); ready {
			s.lastActive = current
			s.revealPending = false
		} else {
			s.revealPending = true
		}
	}
	return current, s.glide.active
}

// revealRow reports whether committed directory geometry was available and
// whether a smooth directory glide is now active.
func (s *State) revealRow(now time.Time, viewport, column ui.Element, key string, reduced, keyboard bool) (ready, gliding bool) {
	curY, targetY, _, _, maxY, vpH, inView, ok := s.rowScrollRange(viewport, column, key)
	if !ok {
		return false, s.glide.active
	}
	if inView && !s.glide.active {
		return true, false
	}
	if inView && s.glide.active {
		// If the row is visible during an older glide, keep it visible as that glide ends.
		if reduced || (math.Abs(float64(curY)-s.glide.currentY) < 0.25 && math.Abs(s.glide.velocity) < 1) {
			s.stopGlide()
			s.scrollViewport(viewport, curY, maxY, vpH)
			return true, false
		}
		s.glide.keyboard = keyboard
		s.glide.targetKey = key
		s.glide.currentY = float64(curY)
		s.glide.targetY = float64(curY)
		s.glide.lastAppliedY = curY
		s.glide.hasApplied = true
		s.glide.stamp = now
		return true, true
	}
	if math.Abs(float64(targetY-curY)) < 0.25 {
		s.stopGlide()
		return true, false
	}
	if reduced {
		s.stopGlide()
		s.scrollViewport(viewport, targetY, maxY, vpH)
		return true, false
	}
	if !s.glide.active {
		s.glide = scrollGlide{
			active:       true,
			keyboard:     keyboard,
			targetKey:    key,
			currentY:     float64(curY),
			targetY:      float64(targetY),
			velocity:     0,
			lastAppliedY: curY,
			hasApplied:   true,
			stamp:        now,
		}
	} else {
		s.glide.keyboard = keyboard
		s.glide.targetKey = key
		s.glide.currentY = float64(curY)
		s.glide.targetY = float64(targetY)
		s.glide.lastAppliedY = curY
		s.glide.hasApplied = true
		s.glide.stamp = now
	}
	return true, true
}

// settleReveal finishes or discards an active directory glide when motion is
// suppressed or its target row disappears. A keyboard reveal may target a
// different row than the reading marker, so its own targetKey is preserved.
func (s *State) settleReveal(viewport, column ui.Element, reduced bool) {
	if !s.glide.active {
		return
	}
	targetKey := s.glide.targetKey
	if targetKey == "" {
		s.stopGlide()
		return
	}
	if _, ok := s.rowSlots.Get(targetKey); !ok {
		s.stopGlide()
		return
	}
	if reduced {
		if _, targetY, maxY, vpH, _, ok := s.rowTargetY(viewport, column, targetKey); ok {
			s.scrollViewport(viewport, targetY, maxY, vpH)
		}
		s.stopGlide()
	}
}

func (s *State) stepGlide(now time.Time, viewport, column ui.Element, reduced bool) bool {
	if !s.glide.active {
		return false
	}
	curY, targetY, minVis, maxVis, maxY, vpH, inView, ok := s.rowScrollRange(viewport, column, s.glide.targetKey)
	if !ok {
		s.stopGlide()
		return false
	}
	if s.glide.hasApplied && math.Abs(float64(curY-s.glide.lastAppliedY)) > 1.0 {
		// External scroll (such as a scrollbar drag) took over.
		s.cancelForManualScroll(now)
		return false
	}
	if reduced {
		s.stopGlide()
		if !inView {
			s.scrollViewport(viewport, targetY, maxY, vpH)
		}
		return false
	}
	// Refresh targetY against live row/viewport geometry so resize or reflow
	// during a glide settles at the current visible interval without drift.
	if inView {
		if s.glide.targetY < float64(minVis) {
			s.glide.targetY = float64(minVis)
		} else if s.glide.targetY > float64(maxVis) {
			s.glide.targetY = float64(maxVis)
		}
		if math.Abs(s.glide.currentY-s.glide.targetY) < 0.25 && math.Abs(s.glide.velocity) < 1 {
			finalY := max(float32(0), min(float32(s.glide.targetY), maxY))
			s.stopGlide()
			s.scrollViewport(viewport, finalY, maxY, vpH)
			return false
		}
	} else {
		s.glide.targetY = float64(targetY)
	}
	elapsed := now.Sub(s.glide.stamp)
	s.glide.stamp = now
	if elapsed < 0 || elapsed >= time.Second {
		finalY := max(float32(0), min(float32(s.glide.targetY), maxY))
		s.stopGlide()
		s.scrollViewport(viewport, finalY, maxY, vpH)
		return false
	}
	if elapsed == 0 {
		return true
	}
	dt := elapsed.Seconds()
	d := s.glide.currentY - s.glide.targetY
	exp := math.Exp(-scrollSpringOmega * dt)
	c2 := s.glide.velocity + scrollSpringOmega*d
	nextD := (d + c2*dt) * exp
	nextV := (c2 - scrollSpringOmega*(d+c2*dt)) * exp
	if math.Abs(nextD) < 0.25 && math.Abs(nextV) < 1 {
		finalY := max(float32(0), min(float32(s.glide.targetY), maxY))
		s.stopGlide()
		s.scrollViewport(viewport, finalY, maxY, vpH)
		return false
	}
	s.glide.currentY = s.glide.targetY + nextD
	s.glide.velocity = nextV
	clampedY := max(float32(0), min(float32(s.glide.currentY), maxY))
	s.glide.lastAppliedY = clampedY
	s.glide.hasApplied = true
	s.scrollViewport(viewport, clampedY, maxY, vpH)
	return true
}
