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
// StepItems and Current initialize their reactive version signal on first read
// so reactive bindings created before the first mutation observe subsequent
// Replace, Update, and SetCurrent calls.
type State struct {
	items     []StepItem
	currentID string

	ver        *ui.Signal[uint64]
	bothVer    *ui.Signal[uint64]
	currentVer *ui.Signal[uint64]
}

// NewState constructs a zero-step State with an initialized reactive version
// signal. Safe to call outside an active window.
func NewState() *State {
	return &State{
		ver:        ui.NewSignal(uint64(0)),
		currentVer: ui.NewSignal(uint64(0)),
	}
}

// Both projections subscribe to this signal so a combined replacement
// invalidates their cached values in the same reactive flush.
func (s *State) combined() *ui.Signal[uint64] {
	if s.bothVer == nil {
		s.bothVer = ui.NewSignal(uint64(0))
	}
	return s.bothVer
}

func (s *State) ensureVer() *ui.Signal[uint64] {
	if s.ver == nil {
		s.ver = ui.NewSignal(uint64(0))
	}
	return s.ver
}

func (s *State) ensureCurrentVer() *ui.Signal[uint64] {
	if s.currentVer == nil {
		s.currentVer = ui.NewSignal(uint64(0))
	}
	return s.currentVer
}

func (s *State) bump() {
	sig := s.ensureVer()
	sig.Set(sig.Peek() + 1)
}

func (s *State) bumpCurrent() {
	sig := s.ensureCurrentVer()
	sig.Set(sig.Peek() + 1)
}

// StepItems returns a cloned snapshot of the steps and registers a reactive
// dependency on first tracked read. Pass model.StepItems directly to Stepper
// to drive reactive updates. Safe to call on nil or outside an active window.
func (s *State) StepItems() []StepItem {
	if s == nil {
		return nil
	}
	_ = s.combined().Get()
	_ = s.ensureVer().Get()
	return slices.Clone(s.items)
}

// Current returns the current step ID and registers a reactive dependency on
// first tracked read. Pass model.Current to Options.Current to drive reactive
// highlight updates. Safe to call on nil or outside an active window.
func (s *State) Current() string {
	if s == nil {
		return ""
	}
	_ = s.combined().Get()
	_ = s.ensureCurrentVer().Get()
	return s.currentID
}

// Replace adopts a complete snapshot after validating unique, nonempty IDs and
// the optional current ID. Validation failure changes nothing. The slice is
// copied once on adoption; editing the source later does not change this plan.
// Host labels and item order are preserved. Reordering keeps original IDs.
func (s *State) Replace(items []StepItem, currentID string) error {
	if s == nil {
		return fmt.Errorf("stepper state is nil")
	}
	itemsChanged := !slices.Equal(s.items, items)
	currentChanged := s.currentID != currentID
	if !itemsChanged && !currentChanged {
		return nil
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
	if itemsChanged {
		s.items = slices.Clone(items)
	}
	if currentChanged {
		s.currentID = currentID
	}
	switch {
	case itemsChanged && currentChanged:
		sig := s.combined()
		sig.Set(sig.Peek() + 1)
	case itemsChanged:
		s.bump()
	default:
		s.bumpCurrent()
	}
	return nil
}

// Update replaces one original step's supplied state and detail. An empty detail
// explicitly clears it. Missing IDs return false without changing another step.
// This does not move the current step or infer other steps' completion; unknown
// states retain the StatusIndicator unknown presentation. It executes no task.
func (s *State) Update(id string, state status.State, detail string) bool {
	if s == nil {
		return false
	}
	for i := range s.items {
		if s.items[i].ID == id {
			if s.items[i].State == state && s.items[i].Detail == detail {
				return true
			}
			s.items[i].State = state
			s.items[i].Detail = detail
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
		if s.currentID != "" {
			s.currentID = ""
			s.bumpCurrent()
		}
		return true
	}
	for _, item := range s.items {
		if item.ID == id {
			if s.currentID != id {
				s.currentID = id
				s.bumpCurrent()
			}
			return true
		}
	}
	return false
}
