package appearance

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func emitMotionUpdate(value SettingsValue, o SettingsOptions, mutate func(*motion.Policy)) {
	if o.OnMotionChange == nil {
		return
	}
	next := value.Motion
	mutate(&next)
	o.OnMotionChange(next)
}

func renderMotionSection(c *ui.Context, st *SettingsState, value SettingsValue, o SettingsOptions) {
	text := func(key string) string { return i18n.Text(c, key, nil) }

	settings.Section(c.Key("sec-motion"), settings.SectionOptions{
		Title:         text("appearanceSecMotionTitle"),
		Description:   text("appearanceSecMotionDesc"),
		ModifiedCount: MotionModifiedCount(value),
		Disabled:      o.Disabled,
		OnReset: func() {
			if o.OnMotionChange != nil {
				o.OnMotionChange(motion.Policy{})
			}
			if o.OnTooltipDelayChange != nil {
				o.OnTooltipDelayChange(0)
			}
		},
	}, func(sc *settings.Scope) {
		// 1. Animation Frame-Rate Cap (Uncapped Auto first).
		fpsID := motionFPSID(value.Motion.MaxFPS)
		sc.Row(c.Key("fps-cap"), settings.RowOptions{
			Title:       text("appearanceFPSTitle"),
			Description: text("appearanceFPSDesc"),
			Modified:    value.Motion.MaxFPS != motion.FPSAuto,
			OnReset: func() {
				emitMotionUpdate(value, o, func(m *motion.Policy) { m.MaxFPS = motion.FPSAuto })
			},
		}, func() {
			segmented.Segmented(c.Key("fps-seg"), &fpsID, []segmented.SegmentOption{
				{ID: "auto", Label: text("appearanceFPSAuto")},
				{ID: "120", Label: "120 FPS"},
				{ID: "60", Label: "60 FPS"},
				{ID: "30", Label: "30 FPS"},
			}, segmented.Options{
				Label:        text("appearanceFPSTitle"),
				Size:         button.Small,
				Disabled:     o.Disabled,
				ReduceMotion: o.ReduceMotion,
				OnChange: func(id string) {
					emitMotionUpdate(value, o, func(m *motion.Policy) { m.MaxFPS = motionFPSFromID(id) })
				},
			})
		})

		// 2. Reduce Motion (combines with OS preference without altering color tint).
		reduceNotice := ""
		if !motion.PolicyOf(c).ReduceMotion && motion.Reduced(c, false) {
			reduceNotice = text("appearanceReduceMotionOSActive")
		}
		reduceVal := value.Motion.ReduceMotion
		sc.Row(c.Key("reduce-motion"), settings.RowOptions{
			Title:       text("appearanceReduceMotionTitle"),
			Description: text("appearanceReduceMotionDesc"),
			Notice:      reduceNotice,
			Modified:    value.Motion.ReduceMotion,
			OnReset: func() {
				emitMotionUpdate(value, o, func(m *motion.Policy) { m.ReduceMotion = false })
			},
		}, func() {
			toggle.Switch(c.Key("reduce-motion-sw"), &reduceVal, toggle.SwitchOptions{
				Label:        text("appearanceReduceMotionTitle"),
				Disabled:     o.Disabled,
				ReduceMotion: o.ReduceMotion,
			}).OnChange(func() {
				emitMotionUpdate(value, o, func(m *motion.Policy) { m.ReduceMotion = reduceVal })
			})
		})

		// 3. DisclosureRow: Background Saving & Hover Rhythm (collapsed by default).
		bgThrottle := !value.Motion.NoBackgroundThrottle
		delayID := tooltipDelayID(value.TooltipDelay)
		delayMS := 600
		switch delayID {
		case "brisk":
			delayMS = 300
		case "calm":
			delayMS = 1000
		}
		throttleSummary := text("appearanceBgThrottleOnShort")
		if !bgThrottle {
			throttleSummary = text("appearanceBgThrottleOffShort")
		}
		motionAdvMod := value.Motion.NoBackgroundThrottle || !isStandardTooltipDelay(value.TooltipDelay)

		sc.DisclosureRow(c.Key("bg-hover"), &st.MotionAdvancedOpen, settings.DisclosureRowOptions{
			Title:       text("appearanceBgHoverTitle"),
			Description: text("appearanceBgHoverDesc"),
			Summary:     fmt.Sprintf("%s · %d ms", throttleSummary, delayMS),
			Modified:    motionAdvMod,
			OnReset: func() {
				emitMotionUpdate(value, o, func(m *motion.Policy) { m.NoBackgroundThrottle = false })
				if o.OnTooltipDelayChange != nil {
					o.OnTooltipDelayChange(0)
				}
			},
		}, func() {
			settings.Nested(c.Key("bg-hover-nested"), func(sub *settings.Scope) {
				sub.Row(c.Key("bg-throttle"), settings.RowOptions{
					Title:       text("appearanceBgThrottleTitle"),
					Description: text("appearanceBgThrottleDesc"),
					Modified:    value.Motion.NoBackgroundThrottle,
					OnReset: func() {
						emitMotionUpdate(value, o, func(m *motion.Policy) { m.NoBackgroundThrottle = false })
					},
				}, func() {
					toggle.Switch(c.Key("bg-throttle-sw"), &bgThrottle, toggle.SwitchOptions{
						Label:        text("appearanceBgThrottleTitle"),
						Disabled:     o.Disabled,
						ReduceMotion: o.ReduceMotion,
					}).OnChange(func() {
						emitMotionUpdate(value, o, func(m *motion.Policy) { m.NoBackgroundThrottle = !bgThrottle })
					})
				})

				sub.Row(c.Key("tooltip-delay"), settings.RowOptions{
					Title:       text("appearanceTooltipDelayTitle"),
					Description: text("appearanceTooltipDelayDesc"),
					Modified:    !isStandardTooltipDelay(value.TooltipDelay),
					OnReset: func() {
						if o.OnTooltipDelayChange != nil {
							o.OnTooltipDelayChange(0)
						}
					},
				}, func() {
					segmented.Segmented(c.Key("tooltip-delay-seg"), &delayID, []segmented.SegmentOption{
						{ID: "brisk", Label: text("appearanceTooltipBrisk")},
						{ID: "standard", Label: text("appearanceTooltipStandard")},
						{ID: "calm", Label: text("appearanceTooltipCalm")},
					}, segmented.Options{
						Label:        text("appearanceTooltipDelayTitle"),
						Size:         button.Small,
						Disabled:     o.Disabled,
						ReduceMotion: o.ReduceMotion,
						OnChange: func(id string) {
							if o.OnTooltipDelayChange != nil {
								o.OnTooltipDelayChange(tooltipDelayFromID(id))
							}
						},
					})
				})
			})
		})
	})
}
