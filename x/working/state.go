package working

import (
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

// ExecutionState is an observed task state, independent of connection and data
// ownership. Unspecified preserves caller-owned status and activity behavior.
type ExecutionState uint8

const (
	// ExecutionUnspecified preserves caller-supplied status text and activity flags.
	ExecutionUnspecified ExecutionState = iota
	// ExecutionWorking indicates active task execution.
	ExecutionWorking
	// ExecutionThinking indicates active reasoning or planning.
	ExecutionThinking
	// ExecutionWaiting indicates waiting for an external response. Activity
	// marks render a static resting frame while the adjacent status copy
	// distinguishes waiting from active loading.
	ExecutionWaiting
	// ExecutionPaused indicates a real resumable suspension.
	ExecutionPaused
	// ExecutionReady indicates an idle ready state.
	ExecutionReady
	// ExecutionCompleted indicates a completed round.
	ExecutionCompleted
	// ExecutionStopped indicates an interrupted or stopped round.
	ExecutionStopped
	// ExecutionFailed indicates a failed round.
	ExecutionFailed
)

func executionLabel(locale string, state ExecutionState) string {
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
	return i18n.TextFor(locale, key, nil)
}

func (d BarData) presentation(activity ActivityVariant) (WorkingOrbPhase, bool) {
	phase := d.OrbPhase
	phased := activity == ActivityOrb || activity == ActivityParticles || activity == ActivityParticleRing
	active := d.AnimateActivity && (!phased || phase < OrbResting)
	if d.Execution != ExecutionUnspecified {
		active = d.Execution == ExecutionWorking || d.Execution == ExecutionThinking
		phase = OrbResting
		switch d.Execution {
		case ExecutionWorking:
			phase = OrbWorking
		case ExecutionThinking:
			phase = OrbThinking
		case ExecutionPaused:
			phase = OrbPaused
		}
	}
	active = active && !d.Disconnected && !d.Snapshot.Terminal
	if !active && phase < OrbResting {
		phase = OrbResting
	}
	return phase, active
}
