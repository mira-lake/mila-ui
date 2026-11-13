package working

import (
	"github.com/egoist/mygo/ui"
	workingcore "github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
)

// ParticleOrbOptions aliases the public working type.
type ParticleOrbOptions = workingcore.ParticleOrbOptions

// ParticleOrb delegates to the working component implementation.
func ParticleOrb(c *ui.Context, o ParticleOrbOptions) ui.Element {
	return workingcore.ParticleOrb(c, o)
}

// ParticleRingOptions aliases the public working type.
type ParticleRingOptions = workingcore.ParticleRingOptions

// ParticleRing delegates to the working component implementation.
func ParticleRing(c *ui.Context, o ParticleRingOptions) ui.Element {
	return workingcore.ParticleRing(c, o)
}

// WorkingActivityVariant aliases the public working type.
type WorkingActivityVariant = workingcore.WorkingActivityVariant

// WorkingCodex is a working constant.
const WorkingCodex = workingcore.WorkingCodex

// WorkingKimi is a working constant.
const WorkingKimi = workingcore.WorkingKimi

// WorkingClaude is a working constant.
const WorkingClaude = workingcore.WorkingClaude

// WorkingGemini is a working constant.
const WorkingGemini = workingcore.WorkingGemini

// WorkingRaster is a working constant.
const WorkingRaster = workingcore.WorkingRaster

// WorkingOrb is a working constant.
const WorkingOrb = workingcore.WorkingOrb

// WorkingParticles is a working constant.
const WorkingParticles = workingcore.WorkingParticles

// WorkingParticleRing is a working constant.
const WorkingParticleRing = workingcore.WorkingParticleRing

// WorkingActivityOptions aliases the public working type.
type WorkingActivityOptions = workingcore.WorkingActivityOptions

// WorkingActivity delegates to the working component implementation.
func WorkingActivity(c *ui.Context, o WorkingActivityOptions) ui.Element {
	return workingcore.WorkingActivity(c, o)
}

// MetricsRef aliases the public working type.
type MetricsRef = workingcore.MetricsRef

// Metric aliases the public working type.
type Metric = workingcore.Metric

// MetricsSnapshot aliases the public working type.
type MetricsSnapshot = workingcore.MetricsSnapshot

// MetricStripOptions aliases the public working type.
type MetricStripOptions = workingcore.MetricStripOptions

// MetricStrip delegates to the working component implementation.
func MetricStrip(c *ui.Context, o MetricStripOptions) ui.Element {
	return workingcore.MetricStrip(c, o)
}

// MetricsOptions aliases the public working type.
type MetricsOptions = workingcore.MetricsOptions

// WorkingBarOptions aliases the public working type.
type WorkingBarOptions = workingcore.WorkingBarOptions

// WorkingBar delegates to the working component implementation.
func WorkingBar(c *ui.Context, o WorkingBarOptions) ui.Element {
	return workingcore.WorkingBar(c, o)
}

// RoundMetrics delegates to the working component implementation.
func RoundMetrics(c *ui.Context, o MetricsOptions) ui.Element {
	return workingcore.RoundMetrics(c, o)
}

// WorkingOrbPhase aliases the public working type.
type WorkingOrbPhase = workingcore.WorkingOrbPhase

// OrbWorking is a working constant.
const OrbWorking = workingcore.OrbWorking

// OrbThinking is a working constant.
const OrbThinking = workingcore.OrbThinking

// OrbResting is a working constant.
const OrbResting = workingcore.OrbResting

// OrbPaused is a working constant.
const OrbPaused = workingcore.OrbPaused

// ExecutionState aliases the public working type.
type ExecutionState = workingcore.ExecutionState

// ExecutionUnspecified is a working constant.
const ExecutionUnspecified = workingcore.ExecutionUnspecified

// ExecutionWorking is a working constant.
const ExecutionWorking = workingcore.ExecutionWorking

// ExecutionThinking is a working constant.
const ExecutionThinking = workingcore.ExecutionThinking

// ExecutionWaiting is a working constant.
const ExecutionWaiting = workingcore.ExecutionWaiting

// ExecutionPaused is a working constant.
const ExecutionPaused = workingcore.ExecutionPaused

// ExecutionReady is a working constant.
const ExecutionReady = workingcore.ExecutionReady

// ExecutionCompleted is a working constant.
const ExecutionCompleted = workingcore.ExecutionCompleted

// ExecutionStopped is a working constant.
const ExecutionStopped = workingcore.ExecutionStopped

// ExecutionFailed is a working constant.
const ExecutionFailed = workingcore.ExecutionFailed
