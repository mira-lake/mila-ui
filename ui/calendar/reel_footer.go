package calendar

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (v *reelCard) footer(c *ui.Context, contentW float32, compact bool, tone theme.Tone, tok *theme.Tokens) {
	o := v.options
	inPopover := v.popupAction != nil
	hasPresets := len(o.Presets) > 0
	dirty := v.binding != nil && !v.binding.IsZero() && !sameWallMoment(v.state.draft, snapMomentToStep(*v.binding, v.minuteStep))
	showReset := o.ShowCancel || !inPopover && (o.OnCancel != nil || dirty && !o.ReadOnly)
	stretch := compact && o.Layout != DateReelTime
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
	actionsSingleW := max(88, measureBtnText(v.confirmText, tok.Typography.Body)+28)
	if showReset {
		actionsSingleW += 8 + measureBtnText(v.cancelText, tok.Typography.Body) + 24
	}
	presets := v.options.Presets
	remaining := width - actionsSingleW - 16 - 26*float32(len(presets)) - 6*float32(max(0, len(presets)-1))
	for _, preset := range presets {
		if remaining < 0 {
			return false
		}
		remaining -= measureBtnText(preset.Label, tok.Typography.Caption)
	}
	return remaining >= 0
}

func (v *reelCard) presetTarget(preset DateReelPreset) time.Time {
	target := preset.Time.In(v.now.Location())
	if v.layout == DateReelTime {
		// Time-only presets supply wall-clock components in the draft's location.
		draft := v.state.draft
		target = time.Date(draft.Year(), draft.Month(), draft.Day(), preset.Time.Hour(), preset.Time.Minute(), 0, 0, draft.Location())
	}
	return snapMomentToStep(target, v.minuteStep)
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
			allowed := v.allowed(target)

			active := sameWallMoment(s.draft, target)
			chip := button.StyleButton(c, ui.ButtonBase(c), button.Style{
				Variant:  button.Neutral,
				Size:     button.Small,
				Disabled: o.Disabled || o.ReadOnly || !allowed,
			}).AccessSelected(active)
			fg := tok.Text.Primary
			if chip.IsDisabled() {
				fg = tok.Disabled.Text
			} else if active {
				bg := tone.Surface
				switch {
				case chip.Pressed():
					bg = tone.SurfacePressed
				case chip.Hovered():
					bg = tone.SurfaceHover
				}
				chip.Background(bg).Border(1, tone.Border)
				fg = tone.Text
			}
			chip.Children(func() {
				ui.Text(c, p.Label).FontSize(styleTokens.Typography.Caption).FontWeight(500).TextColor(fg).SingleLine()
			})

			chip.OnClick(func() {
				if o.Disabled || o.ReadOnly || !allowed {
					return
				}
				s.retireInput()
				s.draft = target
				s.pendingSpeak = true
				s.syncColumns(v.reelDomain, v.reduced)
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
		confirmBtn.OnClick(func() { v.commit(c, v.state.draft) })
		// HandleInput receives keys between builds. Apply each captured draft
		// once the button and the popup anchor can check the completed tree.
		if keys := v.state.keyCommits; len(keys) != 0 {
			v.state.keyCommits = nil
			confirmBtn.SetChanged().OnChange(func() {
				for _, key := range keys {
					if key.binding == v.binding && v.allowed(key.draft) {
						v.commit(c, key.draft)
					}
				}
			})
		}
	})
}
