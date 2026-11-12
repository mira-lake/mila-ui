package gallery

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
)

// The bounded demo clock is evaluated once by the visible gallery host. It
// schedules no callback or goroutine and never runs inside retained hidden views.
func (s *State) advanceWorkingSimulation(c *ui.Context) {
	visible := !s.closed && c.WindowActive() && !c.WindowHidden()
	index := -1
	if s.Mode == "" {
		index = workingIndex(catalogEntry(s.Page).ID)
	}
	module := s.Mode == "module" && s.Browser.Module == browserModuleKey("场景组合", "工作状态条")
	for _, i := range []int{4, 5, 7, 9, 11} {
		for _, slot := range []struct {
			demo  *workingBarDemo
			shown bool
		}{
			{&s.WorkingBars.Forms[i], s.Mode == "" && index == i},
			{&s.WorkingBars.Modules[i], module},
		} {
			d := slot.demo
			active := visible && slot.shown && !d.Paused && (i != 5 || d.Mode == 0) && (i < 7 || d.orbMode(i) < 2)
			if wait := d.advanceSimulation(c.Now(), active); wait > 0 {
				c.After(wait)
			}
		}
	}
}

func (d *workingBarDemo) advanceSimulation(now time.Time, active bool) time.Duration {
	if !active || !d.Live {
		d.nextTick = time.Time{}
		return 0
	}
	if d.nextTick.IsZero() {
		d.nextTick = now.Add(time.Second)
	}
	if !now.Before(d.nextTick) {
		steps := int(now.Sub(d.nextTick)/time.Second) + 1
		d.Tick += steps
		d.nextTick = d.nextTick.Add(time.Duration(steps) * time.Second)
	}
	return d.nextTick.Sub(now)
}

func workingSimulatedOutput(ticks int) (tokens, speed int) {
	rates := [...]int{38, 46, 41, 53, 44, 39, 49, 42}
	tokens = ticks / len(rates) * 352
	for _, rate := range rates[:ticks%len(rates)] {
		tokens += rate
	}
	if ticks == 0 {
		return tokens, 42
	}
	return tokens, rates[(ticks-1)%len(rates)]
}

func workingInteger(n int) string {
	text := strconv.Itoa(n)
	for i := len(text) - 3; i > 0; i -= 3 {
		text = text[:i] + "," + text[i:]
	}
	return text
}
