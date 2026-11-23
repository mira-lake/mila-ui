package overlay

import (
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	// HoverOpenDelay is the cold-hover dwell before opening a pointer-enterable
	// hover overlay (HoverCard, QuotaPool rail popover, hover-triggered Menu).
	HoverOpenDelay = 160 * time.Millisecond

	// HoverWarmWindow is how long sibling triggers stay warm after a hover
	// overlay closes so subsequent hovers switch without repeating cold dwell.
	HoverWarmWindow = 320 * time.Millisecond

	// HoverPanelCloseDelay is the pointer-leave grace for hover overlays whose
	// floating panel can receive the pointer across a trigger-to-panel gap
	// (HoverCard, QuotaPool DetailCard, hover-triggered Menu).
	HoverPanelCloseDelay = 150 * time.Millisecond

	// HoverPreviewCloseDelay is the pointer-leave grace for read-only,
	// pass-through hover previews (MessageNavigation rail preview, Composer
	// orchestration preview lens, ActivityHeatmap cell readout). It bridges
	// narrow gaps between adjacent triggers and brief edge jitter while
	// dismissing crisply once the pointer leaves.
	HoverPreviewCloseDelay = 80 * time.Millisecond

	// ExitDuration is the shared dismissal transition duration for floating
	// overlays (HoverCard, QuotaPool, MessageNavigation, Composer preview,
	// FloatingPanel, Filter, ColorPicker, ActivityHeatmap readout).
	ExitDuration = 110 * time.Millisecond
)

// LeaveGrace tracks a bounded pointer-leave grace period so floating hover
// overlays share one deadline scheduling and expiration rule. The zero value
// is inactive and ready to use.
type LeaveGrace struct {
	since time.Time
}

// Active reports whether a leave-grace countdown is currently running.
func (g *LeaveGrace) Active() bool {
	return g != nil && !g.since.IsZero()
}

// Reset cancels any pending leave-grace countdown.
func (g *LeaveGrace) Reset() {
	if g != nil {
		g.since = time.Time{}
	}
}

// Hold starts or advances a leave-grace countdown of duration delay at now.
// It returns true while the overlay should remain open and schedules a wakeup
// via c.After for the remaining time. Once delay has elapsed (or delay <= 0),
// it resets the timer and returns false so the caller can dismiss cleanly.
func (g *LeaveGrace) Hold(c *ui.Context, now time.Time, delay time.Duration) bool {
	if g == nil || delay <= 0 {
		g.Reset()
		return false
	}
	if g.since.IsZero() {
		g.since = now
	}
	if wait := delay - now.Sub(g.since); wait > 0 {
		if c != nil {
			c.After(wait)
		}
		return true
	}
	g.since = time.Time{}
	return false
}

// Expired reports whether an already-started grace countdown has reached or
// passed delay at now, without starting a new countdown or scheduling a frame.
func (g *LeaveGrace) Expired(now time.Time, delay time.Duration) bool {
	if g == nil || g.since.IsZero() {
		return false
	}
	if delay <= 0 {
		return true
	}
	return now.Sub(g.since) >= delay
}
