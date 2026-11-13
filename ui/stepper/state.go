package stepper

import (
	"fmt"
	"github.com/mira-lake/mila-ui/ui/status"
	"slices"
)

// StepperState is optional caller-owned presentation data for a finite plan.
// Update it on the original UI thread (Window.Update for background results).
// It contains no executor, timers, transport, persistence or completion policy.
// Items can also be passed directly to Stepper without adopting this helper.
type StepperState struct {
	Items     []StepItem
	CurrentID string
}

// Replace adopts a complete snapshot after validating unique, nonempty IDs and
// the optional current ID. Validation failure changes nothing. The slice is
// copied once on adoption; editing the source later does not change this plan.
// Host labels and item order are preserved. Reordering keeps original IDs.
func (s *StepperState) Replace(items []StepItem, currentID string) error {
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
	return nil
}

// Update replaces one original step's supplied state and detail. An empty detail
// explicitly clears it. Missing IDs return false without changing another step.
// This does not move CurrentID or infer other steps' completion; unknown states
// retain the StatusIndicator unknown presentation. It executes no task.
func (s *StepperState) Update(id string, state status.StatusState, detail string) bool {
	for i := range s.Items {
		if s.Items[i].ID == id {
			s.Items[i].State = state
			s.Items[i].Detail = detail
			return true
		}
	}
	return false
}

// SetCurrent highlights an existing step, or clears the highlight for an empty
// ID. It never changes any status. Disabled only blocks user selection; a host
// can still report that original step as current. Unknown IDs change nothing.
func (s *StepperState) SetCurrent(id string) bool {
	if id == "" {
		s.CurrentID = ""
		return true
	}
	for _, item := range s.Items {
		if item.ID == id {
			s.CurrentID = id
			return true
		}
	}
	return false
}
