package motion

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

const (
	// FPSAuto follows the native display refresh rate on accelerated surfaces.
	FPSAuto float32 = 0
	// FPS30 requests up to thirty paint frames per second.
	FPS30 float32 = 30
	// FPS60 requests up to sixty paint frames per second.
	FPS60 float32 = 60
	// FPS120 requests up to one hundred twenty paint frames per second.
	FPS120 float32 = 120
)

// Cadence selects the automatic software-rendering budget.
type Cadence uint8

const (
	// CadenceInteractive allows sixty software frames per second for responsive motion.
	CadenceInteractive Cadence = iota
	// CadenceAmbient allows thirty software frames per second for continuous effects.
	CadenceAmbient
)

// Policy configures paint pacing and reduced motion for a window.
type Policy struct {
	// MaxFPS selects a foreground rate. Nonpositive and nonfinite values select FPSAuto.
	MaxFPS float32
	// NoBackgroundThrottle disables the additional thirty FPS cap for inactive windows.
	NoBackgroundThrottle bool
	// ReduceMotion requests reduced motion throughout the window.
	ReduceMotion bool
}

// FramePace contains build-time paint rates for capture by a Draw callback.
type FramePace struct {
	// FPS is the accelerated rate. Nonpositive or nonfinite values follow the display.
	FPS float32
	// SoftwareFPS further limits the software rate. Nonpositive or nonfinite values use FPS.
	SoftwareFPS float32
}

func (p FramePace) normalized() FramePace {
	if !uimath.FinitePositive(p.FPS) {
		p.FPS = FPSAuto
	}
	if !uimath.FinitePositive(p.SoftwareFPS) {
		p.SoftwareFPS = 0
	}
	return p
}

// Cap limits both rates to a finite positive content frame rate.
func (p FramePace) Cap(fps float32) FramePace {
	p = p.normalized()
	if uimath.FinitePositive(fps) {
		if p.FPS == 0 || p.FPS > fps {
			p.FPS = fps
		}
		if p.SoftwareFPS > fps {
			p.SoftwareFPS = fps
		}
	}
	return p
}

// EffectiveFPS returns the paint rate for the current renderer.
func (p FramePace) EffectiveFPS(accelerated bool) float32 {
	p = p.normalized()
	if accelerated || p.SoftwareFPS <= 0 {
		return p.FPS
	}
	if p.FPS > 0 && p.FPS < p.SoftwareFPS {
		return p.FPS
	}
	return p.SoftwareFPS
}

type policyKey struct{}
type policyScope struct {
	adopted ui.Handle
	policy  Policy
}

func scopeOf(c *ui.Context) *policyScope {
	if c == nil {
		return nil
	}
	return ui.Local(c.Root(), policyKey{}, func() policyScope { return policyScope{} })
}

// Adopt installs the window policy for the current build pass.
func Adopt(c *ui.Context, policy Policy) {
	if s := scopeOf(c); s != nil {
		if !uimath.FinitePositive(policy.MaxFPS) {
			policy.MaxFPS = FPSAuto
		}
		c.Root().Bind(&s.adopted)
		s.policy = policy
	}
}

// PolicyOf returns the window policy, or the zero policy when unset.
func PolicyOf(c *ui.Context) Policy {
	if s := scopeOf(c); s != nil && c.Resolve(s.adopted).Valid() {
		return s.policy
	}
	return Policy{}
}

// Reduced combines component, window and system reduced-motion preferences.
func Reduced(c *ui.Context, local bool) bool {
	return local || PolicyOf(c).ReduceMotion || c != nil && c.Preferences().ReduceMotion
}

// PaceOf resolves the window's paint rates during build.
func PaceOf(c *ui.Context, cadence Cadence) FramePace {
	policy := PolicyOf(c)
	pace := FramePace{FPS: policy.MaxFPS, SoftwareFPS: policy.MaxFPS}
	if policy.MaxFPS == FPSAuto {
		pace.SoftwareFPS = FPS60
		if cadence == CadenceAmbient {
			pace.SoftwareFPS = FPS30
		}
	}
	if !policy.NoBackgroundThrottle && c != nil && !c.WindowActive() {
		return pace.Cap(FPS30)
	}
	return pace
}

// RequestContextFrame requests a frame for continuous component animation
// sampling. It does not resolve or alter the window's frame pacing policy.
func RequestContextFrame(c *ui.Context) {
	if c != nil {
		c.AnimationFrame()
	}
}

// RequestLayoutFrame requests one frame so layout and geometry can converge.
// Use RequestContextFrame instead for continuous animation sampling.
func RequestLayoutFrame(c *ui.Context) {
	if c != nil {
		c.AnimationFrame()
	}
}

// RequestFrame requests another paint at the resolved rate.
func RequestFrame(p *ui.Painter, pace FramePace) {
	if p == nil {
		return
	}
	if fps := pace.EffectiveFPS(p.Accelerated()); fps > 0 {
		p.AnimationFrameRate(fps)
	} else {
		p.AnimationFrame()
	}
}
