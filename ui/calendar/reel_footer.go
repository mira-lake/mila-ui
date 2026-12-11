package calendar

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (v *reelCard) footer(c *ui.Context, contentW float32, compact bool, tone theme.Tone, tok *theme.Tokens) {
	o := v.options
	inPopover := v.popupAction != nil
	hasPresets := len(o.Presets) > 0
	var bindingVal time.Time
	if v.binding != nil {
		bindingVal = *v.binding
	}
	_, showReset, stretch := calendarcore.ReelFooterFlags(
		v.state.core.Draft,
		bindingVal,
		v.binding != nil,
		inPopover,
		o.ShowCancel,
		o.OnCancel != nil,
		o.ReadOnly,
		compact,
		v.domain.Layout,
		v.domain.MinuteStep,
	)
	switch {
	case hasPresets && (compact || !v.footerFits(c, contentW, showReset)):
		ui.Column(c).FillWidth().Gap(10).Children(func() {
			v.presets(c.Key("presets"), false, tone, tok)
			v.actions(c.Key("actions"), showReset, true, stretch)
		})
	case compact:
		v.actions(c.Key("actions"), showReset, true, stretch)
	default:
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
			if hasPresets {
				v.presets(c.Key("presets"), true, tone, tok)
			} else {
				ui.Box(c).Grow(1)
			}
			v.actions(c.Key("actions"), showReset, false, false)
		})
	}
}

func (v *reelCard) footerFits(c *ui.Context, width float32, showReset bool) bool {
	tok := theme.TokensOf(c)
	measureBtnText := func(txt string, size float32) float32 {
		w, _ := c.MeasureText(0, ui.Span{Text: txt, Size: size, Weight: 500})
		return float32(math.Ceil(float64(w)))
	}
	confirmW := measureBtnText(v.confirmText, tok.Typography.Body)
	var cancelW float32
	if showReset {
		cancelW = measureBtnText(v.cancelText, tok.Typography.Body)
	}
	presets := v.options.Presets
	remaining := calendarcore.ReelFooterRemainingWidth(width, confirmW, cancelW, showReset, len(presets))
	for _, preset := range presets {
		if remaining < 0 {
			return false
		}
		remaining -= measureBtnText(preset.Label, tok.Typography.Caption)
	}
	return remaining >= 0
}

func (v *reelCard) presetTarget(preset DateReelPreset) time.Time {
	return calendarcore.ReelPresetTarget(preset.Time, v.now, v.state.core.Draft, v.domain.Layout, v.domain.MinuteStep)
}

func (v *reelCard) presets(c *ui.Context, singleLine bool, tone theme.Tone, tok *theme.Tokens) {
	styleTokens := theme.TokensOf(c)
	o, s := v.options, v.state

	presetsGroup := ui.Row(c).
		Role(ui.RoleGroup).
		Label(reelText(c, "Presets", nil)).
		MinWidth(0).
		Gap(6).
		AlignItems(ui.Center)
	if singleLine {
		presetsGroup.Grow(1)
	} else {
		presetsGroup.Wrap().FillWidth()
	}
	presetsGroup.Children(func() {
		seen := make(presetOccurrences, len(o.Presets))
		for idx, p := range o.Presets {
			c.Key(seen.key(p.ID, idx))

			target := v.presetTarget(p)
			allowed := v.domain.Allowed(target)

			active := calendarcore.SameWallMoment(s.core.Draft, target)
			chip := button.Button(c, p.Label, button.Options{
				Style: button.Style{
					Variant:  button.Neutral,
					Size:     button.Small,
					Disabled: o.Disabled || o.ReadOnly || !allowed,
				},
				Content: func() {
					ui.Text(c, p.Label).FontSize(styleTokens.Typography.Caption).FontWeight(500).SingleLine()
				},
			}).AccessSelected(active)
			if !chip.IsDisabled() && active {
				bg := tone.Surface
				switch {
				case chip.Pressed():
					bg = tone.SurfacePressed
				case chip.Hovered():
					bg = tone.SurfaceHover
				}
				chip.Background(bg).TextColor(tone.Text).Border(1, tone.Border)
			}

			chip.OnClick(func() {
				if o.Disabled || o.ReadOnly || !allowed {
					return
				}
				s.keyCommits = nil
				s.core.ApplyPreset(target, v.domain, v.reduced)
			})
		}
	})
}

func (v *reelCard) actions(c *ui.Context, showReset, fillRow, stretchConfirm bool) {
	o := v.options
	inPopover := v.popupAction != nil

	row := ui.Row(c).Shrink(0).Gap(8).AlignItems(ui.Center)
	if fillRow {
		row.FillWidth().Justify(ui.End)
	}
	row.Children(func() {
		if showReset {
			c.Key("cancel")
			cancelBtn := button.Button(c, v.cancelText, button.Options{
				Style: button.Style{
					Variant:  button.Quiet,
					Size:     button.Small,
					Disabled: o.Disabled || (!inPopover && o.ReadOnly && o.OnCancel == nil),
				},
			})
			if stretchConfirm && !inPopover {
				cancelBtn.Height(36)
			}
			cancelBtn.OnClick(v.reset)
		}
		c.Key("confirm")
		confirmBtn := button.Button(c, v.confirmText, button.Options{
			Style: button.Style{
				Variant:  button.Primary,
				Size:     button.Small,
				Disabled: !v.canConfirm,
			},
		})
		if stretchConfirm {
			confirmBtn.Grow(1).Height(38)
		} else {
			confirmBtn.MinWidth(88)
		}
		confirmBtn.OnClick(func() { v.commit(c, v.state.core.Draft) })
		// HandleInput receives keys between builds. Apply each captured draft
		// once the button and the popup anchor can check the completed tree.
		if keys := v.state.keyCommits; len(keys) != 0 {
			v.state.keyCommits = nil
			confirmBtn.SetChanged().OnChange(func() {
				for _, key := range keys {
					if key.binding == v.binding && v.domain.Allowed(key.draft) {
						v.commit(c, key.draft)
					}
				}
			})
		}
	})
}
