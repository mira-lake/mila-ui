package slider

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
)

type reasoningStreamState struct {
	core     slidercore.ReasoningStream
	ticks    []slidercore.ReasoningTick
	disabled bool // Sampled from the completed track.
}

func paintReasoningGradient(p *ui.Painter, r ui.Rect, angle, middle, alpha float32, start, mid, end ui.Color) {
	stops := [...]ui.GradientStop{
		{At: 0, Color: start.Alpha(alpha)},
		{At: middle, Color: mid.Alpha(alpha)},
		{At: 1, Color: end.Alpha(alpha)},
	}
	p.FillGradient(r, ui.LinearGradient{Angle: angle, Stops: stops[:]}, ReasoningBarTrackHeight/2)
}

func paintReasoningGlow(p *ui.Painter, sample slidercore.ReasoningGlowSample, color ui.Color) {
	stops := [...]ui.GradientStop{{At: 0, Color: color.Alpha(sample.AlphaScale)}, {At: 1, Color: ui.Transparent}}
	p.FillRadialGradient(fromCoreRect(sample.Rect), ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0.5}, Radius: sample.Radius, Stops: stops[:]}, 0)
}

// paintParticles streams toward the start of the fill in a speed tier and
// otherwise drifts around fixed points on the Ultra track.
func (s *reasoningStreamState) paintParticles(p *ui.Painter, trackRect, fillRect ui.Rect, streamSpeed, rtl bool, particleAlpha, ultrafastBlend float32, ink ui.Color) {
	var sampleBuf [slidercore.ReasoningParticleCount]slidercore.ReasoningParticleSample
	samples := s.core.SampleParticles(toCoreRect(trackRect), toCoreRect(fillRect), streamSpeed, rtl, particleAlpha, ultrafastBlend, sampleBuf[:0])
	for _, pt := range samples {
		if pt.HasTail {
			p.FillGradient(fromCoreRect(pt.TailRect), ui.LinearGradient{
				Angle: pt.TailAngle,
				From:  ink.Alpha(pt.TailAlpha),
				To:    ui.Transparent,
			}, pt.TailR)
		}
		p.Fill(fromCoreRect(pt.HaloRect), ink.Alpha(pt.HaloAlpha), pt.HaloR)
		p.Fill(fromCoreRect(pt.DotRect), ink.Alpha(pt.DotAlpha), pt.DotR)
	}
}
