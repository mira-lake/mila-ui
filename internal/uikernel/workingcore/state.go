package workingcore

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

// ExecutionState is an observed task state, independent of connection and data
// ownership. Unspecified preserves caller-owned status and activity behavior.
type ExecutionState uint8

const (
	ExecutionUnspecified ExecutionState = iota
	ExecutionWorking
	ExecutionThinking
	ExecutionWaiting
	// ExecutionPaused requires a real resumable suspension.
	ExecutionPaused
	ExecutionReady
	ExecutionCompleted
	ExecutionStopped
	ExecutionFailed
)

func executionLabel(c *ui.Context, state ExecutionState) string {
	key := ""
	switch state {
	case ExecutionWorking:
		key = "executionWorking"
	case ExecutionThinking:
		key = "executionThinking"
	case ExecutionWaiting:
		key = "executionWaiting"
	case ExecutionPaused:
		key = "executionPaused"
	case ExecutionReady:
		key = "executionReady"
	case ExecutionCompleted:
		key = "executionCompleted"
	case ExecutionStopped:
		key = "executionStopped"
	case ExecutionFailed:
		key = "executionFailed"
	}
	if key == "" {
		return ""
	}
	return i18n.Text(c, key, nil)
}

func (o WorkingBarOptions) presentation() (WorkingOrbPhase, bool) {
	phase := o.OrbPhase
	phased := o.Activity == WorkingOrb || o.Activity == WorkingParticles || o.Activity == WorkingParticleRing
	active := o.AnimateActivity && (!phased || phase < OrbResting)
	if o.Execution != ExecutionUnspecified {
		active = o.Execution == ExecutionWorking || o.Execution == ExecutionThinking
		phase = OrbResting
		switch o.Execution {
		case ExecutionWorking:
			phase = OrbWorking
		case ExecutionThinking:
			phase = OrbThinking
		case ExecutionPaused:
			phase = OrbPaused
		}
	}
	active = active && !o.Disconnected && !o.Snapshot.Terminal
	if !active && phase < OrbResting {
		phase = OrbResting
	}
	return phase, active
}
