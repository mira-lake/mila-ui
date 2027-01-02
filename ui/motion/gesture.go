package motion

import (
	"time"

	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

// DragVelocityWindow is the trailing sample span for a drag and the maximum
// age of a retained velocity when carrying momentum into a release.
const DragVelocityWindow = 100 * time.Millisecond

type dragSample struct {
	at       time.Time
	position float32
}

// DragSamples keeps the last eight positions along one axis. Use the zero
// value for each new drag. Supply timestamps from the same window clock.
type DragSamples struct {
	samples [8]dragSample
	n       int
	head    int
}

// Push records every finite sample, including stationary updates, and returns
// the displacement since the previous sample (zero for the first or when the
// float32 difference overflows, while still storing the finite position).
// Non-finite positions are ignored without altering stored samples.
func (d *DragSamples) Push(at time.Time, position float32) float32 {
	if !uimath.IsFinite(position) {
		return 0
	}
	var delta float32
	if d.n != 0 {
		delta = position - d.latest().position
		if !uimath.IsFinite(delta) {
			delta = 0
		}
	}
	d.samples[d.head] = dragSample{at, position}
	d.head = (d.head + 1) % len(d.samples)
	d.n = min(d.n+1, len(d.samples))
	return delta
}

// Move records only changes in finite position. Use it with FlingVelocity
// when a stationary release event should preserve the last movement time.
func (d *DragSamples) Move(at time.Time, position float32) {
	if !uimath.IsFinite(position) || d.n != 0 && position == d.latest().position {
		return
	}
	d.Push(at, position)
}

func (d *DragSamples) latest() dragSample {
	return d.samples[(d.head+len(d.samples)-1)%len(d.samples)]
}

// Travel returns the displacement and elapsed seconds across the trailing
// sample window. Both are zero if no fresh interval is available.
func (d *DragSamples) Travel(now time.Time) (float32, float64) {
	return d.travel(now, DragVelocityWindow)
}

// FlingVelocity follows pointer fling timing in units per second. Resting
// for more than 50ms cancels a fling even with moves in the sample window.
func (d *DragSamples) FlingVelocity(now time.Time) float32 {
	delta, dt := d.travel(now, 50*time.Millisecond)
	if dt <= 0 {
		return 0
	}
	v := float32(float64(delta) / dt)
	if !uimath.IsFinite(v) {
		return 0
	}
	return v
}

func (d *DragSamples) travel(now time.Time, maxRest time.Duration) (float32, float64) {
	if d.n < 2 {
		return 0, 0
	}
	last := d.latest()
	if now.Sub(last.at) > maxRest {
		return 0, 0
	}
	first := last
	for i := 2; i <= d.n; i++ {
		s := d.samples[(d.head+len(d.samples)-i)%len(d.samples)]
		if last.at.Sub(s.at) > DragVelocityWindow {
			break
		}
		first = s
	}
	dt := last.at.Sub(first.at).Seconds()
	if dt <= 0 {
		return 0, 0
	}
	delta := last.position - first.position
	if !uimath.IsFinite(delta) {
		return 0, 0
	}
	return delta, dt
}

// Typeahead accumulates a keyboard prefix while successive keys arrive
// within 700ms. Start each input session with the zero value.
type Typeahead struct {
	last   time.Time
	prefix string
}

// Append adds a search rune at window time now and returns the active prefix.
// Expiration is checked on input and never schedules a timer.
func (t *Typeahead) Append(now time.Time, r rune) string {
	if now.Sub(t.last) > 700*time.Millisecond {
		t.prefix = ""
	}
	t.last = now
	t.prefix += string(r)
	return t.prefix
}
