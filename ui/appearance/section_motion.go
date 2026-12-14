package appearance

import (
	"fmt"

	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (p *panel) updateMotion(change func(*motion.Policy)) {
	if p.opts.OnMotionChange == nil || !p.enabled() {
		return
	}
	next := p.value.Peek().Motion
	change(&next)
	p.opts.OnMotionChange(next)
}

func (p *panel) motionSection() {
	resetDelay := func() {
		if p.opts.OnTooltipDelayChange != nil && p.enabled() {
			p.opts.OnTooltipDelayChange(0)
		}
	}
	p.section("appearanceSecMotion", MotionModifiedCount, func() {
		if p.opts.OnMotionChange != nil {
			p.opts.OnMotionChange(motion.Policy{})
		}
		resetDelay()
	}, func(sc *settings.Scope) {
		fps := p.row("appearanceFPS", func(v SettingsValue) bool { return v.Motion.MaxFPS != motion.FPSAuto }, func() {
			p.updateMotion(func(m *motion.Policy) { m.MaxFPS = motion.FPSAuto })
		})
		sc.Row(fps, func() {
			p.segments(fps, nil, func() string { return motionFPSID(p.value.Get().Motion.MaxFPS) }, func() []segmented.SegmentOption {
				return []segmented.SegmentOption{
					{ID: "auto", Label: p.locale().text("appearanceFPSAuto")},
					{ID: "120", Label: "120 FPS"}, {ID: "60", Label: "60 FPS"}, {ID: "30", Label: "30 FPS"},
				}
			}, func(id string) {
				p.updateMotion(func(m *motion.Policy) { m.MaxFPS = motionFPSFromID(id) })
			})
		})
		policy, reduced, tokens := motion.PolicyOf(), motion.Reduced(false), theme.TokensOf()
		setReduced := func(on bool) { p.updateMotion(func(m *motion.Policy) { m.ReduceMotion = on }) }
		isReduced := func(v SettingsValue) bool { return v.Motion.ReduceMotion }
		reduce := p.row("appearanceReduceMotion", isReduced, func() { setReduced(false) })
		reduce.Notice = func() string {
			if !policy.Get().ReduceMotion && !p.value.Get().Motion.ReduceMotion && !tokens.Get().ReduceMotion && reduced.Get() {
				return p.locale().text("appearanceReduceMotionOSActive")
			}
			return ""
		}
		p.switchRow(sc, reduce, isReduced, setReduced)

		setThrottle := func(on bool) { p.updateMotion(func(m *motion.Policy) { m.NoBackgroundThrottle = !on }) }
		delayModified := func(v SettingsValue) bool { return !isStandardTooltipDelay(v.TooltipDelay) }
		throttleOff := func(v SettingsValue) bool { return v.Motion.NoBackgroundThrottle }
		p.disclosure(sc, p.state.MotionAdvancedOpen, "appearanceBgHover", func() string { return p.motionSummary() }, func(v SettingsValue) bool {
			return throttleOff(v) || delayModified(v)
		}, func() {
			setThrottle(true)
			resetDelay()
		}, func(sub *settings.Scope) {
			throttle := p.row("appearanceBgThrottle", throttleOff, func() { setThrottle(true) })
			p.switchRow(sub, throttle, func(v SettingsValue) bool { return !throttleOff(v) }, setThrottle)
			delay := p.row("appearanceTooltipDelay", delayModified, resetDelay)
			sub.Row(delay, func() {
				p.segments(delay, nil, func() string { return tooltipDelayID(p.value.Get().TooltipDelay) }, func() []segmented.SegmentOption {
					m := p.locale()
					return []segmented.SegmentOption{
						{ID: "brisk", Label: m.text("appearanceTooltipBrisk")},
						{ID: "standard", Label: m.text("appearanceTooltipStandard")},
						{ID: "calm", Label: m.text("appearanceTooltipCalm")},
					}
				}, func(id string) {
					if p.opts.OnTooltipDelayChange != nil {
						p.opts.OnTooltipDelayChange(tooltipDelayFromID(id))
					}
				})
			})
		})
	})
}

func (p *panel) motionSummary() string {
	v := p.value.Get()
	key := "appearanceBgThrottleOnShort"
	if v.Motion.NoBackgroundThrottle {
		key = "appearanceBgThrottleOffShort"
	}
	ms := tooltipDelayFromID(tooltipDelayID(v.TooltipDelay)).Milliseconds()
	return fmt.Sprintf("%s · %d ms", p.locale().text(key), ms)
}
