package stepper

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
)

// State is optional caller-owned presentation data for a finite plan.
// Update it on the original UI thread (Window.Update for background results).
// It contains no executor, timers, transport, persistence or completion policy.
// Items can also be passed directly to Stepper without adopting this helper.
//
// A zero-value State is ready to use and safe outside an active window;
// StepItems, Current, and Version initialize their reactive version signal on
// first read so reactive bindings created before the first mutation observe
// subsequent Replace, Update, SetCurrent, and Notify calls.
type State struct {
	Items     []StepItem
	CurrentID string

	ver *ui.Signal[uint64]
}

// NewState constructs a zero-step State with an initialized reactive version
// signal. Safe to call outside an active window.
func NewState() *State {
	return &State{ver: ui.NewSignal(uint64(0))}
}

func (s *State) ensureVer() *ui.Signal[uint64] {
	if s.ver == nil {
		s.ver = ui.NewSignal(uint64(0))
	}
	return s.ver
}

func (s *State) bump() {
	sig := s.ensureVer()
	sig.Set(sig.Peek() + 1)
}

// Version returns the monotonic mutation revision of s and registers a reactive
// dependency when read inside a tracked scope. Safe to call on nil or outside
// an active window.
func (s *State) Version() uint64 {
	if s == nil {
		return 0
	}
	return s.ensureVer().Get()
}

// StepItems returns a cloned snapshot of s.Items and registers a reactive
// dependency on first tracked read. Pass model.StepItems directly to Stepper
// to drive reactive updates. Safe to call on nil or outside an active window.
func (s *State) StepItems() []StepItem {
	if s == nil {
		return nil
	}
	_ = s.ensureVer().Get()
	return slices.Clone(s.Items)
}

// Current returns s.CurrentID and registers a reactive dependency on first
// tracked read. Pass model.Current to Options.CurrentIDFunc to drive reactive
// highlight updates. Safe to call on nil or outside an active window.
func (s *State) Current() string {
	if s == nil {
		return ""
	}
	_ = s.ensureVer().Get()
	return s.CurrentID
}

// Notify publishes direct edits to Items or CurrentID to reactive subscribers.
// Safe to call on nil or outside an active window.
func (s *State) Notify() {
	if s == nil {
		return
	}
	s.bump()
}

// Replace adopts a complete snapshot after validating unique, nonempty IDs and
// the optional current ID. Validation failure changes nothing. The slice is
// copied once on adoption; editing the source later does not change this plan.
// Host labels and item order are preserved. Reordering keeps original IDs.
func (s *State) Replace(items []StepItem, currentID string) error {
	if s == nil {
		return fmt.Errorf("stepper state is nil")
	}
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		if item.ID == "" || seen[item.ID] {
			return fmt.Errorf("step IDs must be nonempty and unique: %q", item.ID)
		}
		seen[item.ID] = true
	}
	if currentID != "" && !seen[currentID] {
		return fmt.Errorf("current step %q is not in the supplied plan", currentID)
	}
	s.Items = slices.Clone(items)
	s.CurrentID = currentID
	s.bump()
	return nil
}

// Update replaces one original step's supplied state and detail. An empty detail
// explicitly clears it. Missing IDs return false without changing another step.
// This does not move CurrentID or infer other steps' completion; unknown states
// retain the StatusIndicator unknown presentation. It executes no task.
func (s *State) Update(id string, state status.State, detail string) bool {
	if s == nil {
		return false
	}
	for i := range s.Items {
		if s.Items[i].ID == id {
			s.Items[i].State = state
			s.Items[i].Detail = detail
			s.bump()
			return true
		}
	}
	return false
}

// SetCurrent highlights an existing step, or clears the highlight for an empty
// ID. It never changes any status. Disabled only blocks user selection; a host
// can still report that original step as current. Unknown IDs change nothing.
func (s *State) SetCurrent(id string) bool {
	if s == nil {
		return false
	}
	if id == "" {
		s.CurrentID = ""
		s.bump()
		return true
	}
	for _, item := range s.Items {
		if item.ID == id {
			s.CurrentID = id
			s.bump()
			return true
		}
	}
	return false
}
