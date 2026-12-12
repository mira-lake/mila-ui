package appearance

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ThemePicker displays three mode miniatures, the active mode's presets
// (or an OLED notice), and an optional collapsible workbench. OnChange
// proposes a complete snapshot. The host decides whether to accept it.
// A nil state is local to this mount. A nil value disables editing.
func ThemePicker(state *ThemePickerState, value ui.Reader[theme.AppearanceOptions], o ThemePickerOptions) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
		disabled := readers.Live(o.Disabled, o.DisabledFunc)
		reduced := readers.Live(o.ReduceMotion, o.ReduceMotionFunc)
		mount(state, o.StateFunc, value, o.ValueFunc, disabled, reduced, s.Gap(theme.SpaceControl), func(u controls, st *ThemePickerState, v ui.Reader[theme.AppearanceOptions]) {
			st.init()
			u.themeCards(v, o)
			hide := readers.Live(o.HidePreview, o.HidePreviewFunc)
			ui.Show(func() bool { return !hide() }, func() {
				card.ExpandableCard(st.PreviewExpanded, card.ExpandableCardOptions{
					TitleFunc: u.label("appearanceStageTitle"), Icon: icons.Eye(),
					DisabledFunc: u.disabled, ReduceMotionFunc: u.reduced,
					Summary: func() {
						tag.Tag(func() string { return u.locale.Get().modeAndPresetSummary(v.Get()) }, tag.Options{Size: tag.TagMicro, Pill: true})
					},
				}, func() {
					style := readers.Live(o.CodeStyle, o.CodeStyleFunc)
					width := readers.Live(o.ReadingWidth, o.ReadingWidthFunc)
					motion := readers.Live(o.Motion, o.MotionFunc)
					values := ui.NewMemo(func() SettingsValue {
						return SettingsValue{
							Theme: v.Get(), CodeStyle: style(),
							ReadingWidth: width(), Motion: motion(),
						}
					})
					u.workbench(st, values, readers.Live(o.AvailableWidth, o.AvailableWidthFunc))
				})
			})
		})
	})
}

func (u controls) themeCards(value ui.Reader[theme.AppearanceOptions], o ThemePickerOptions) {
	mode := ui.NewMemo(func() theme.AppearanceMode { return normalizeMode(value.Get().Mode) })
	modeVal, changeMode := field(mode.Get, func(next theme.AppearanceMode) {
		if !u.enabled() || o.OnChange == nil {
			return
		}
		opts := value.Peek()
		if next != opts.Mode {
			opts.Mode = next
			o.OnChange(opts)
		}
	})
	type presets struct{ light, dark theme.PresetID }
	selected := ui.NewMemo(func() presets { v := value.Get(); return presets{v.LightPreset, v.DarkPreset} })
	modeOptions := func() []radiocard.Option {
		m := u.locale.Get()
		v := selected.Get()
		black := theme.AppearanceBlack
		return []radiocard.Option{
			{ID: string(theme.AppearanceLight), Label: m.modeLabel(theme.AppearanceLight), Description: m.presetLabel(resolvePresetInfo(theme.AppearanceLight, v.light))},
			{ID: string(theme.AppearanceDark), Label: m.modeLabel(theme.AppearanceDark), Description: m.presetLabel(resolvePresetInfo(theme.AppearanceDark, v.dark))},
			{ID: string(black), Label: m.modeLabel(black), Description: m.text("appearanceModeBlackSubtitle")},
		}
	}
	radiocard.RadioCards(modeVal, modeOptions, radiocard.Options{
		LabelFunc: u.title("appearanceModeTitle", o.Label, o.LabelFunc), MinCardWidth: 168,
		DisabledFunc: u.disabled, ReduceMotionFunc: u.reduced,
		Preview: func(id string) {
			renderModeMiniature(candidateTokens(value, theme.AppearanceMode(id), ""))
		},
		OnChange: func(string) { changeMode() },
	})
	presetLabel := u.title("appearancePresetTitle", o.PresetLabel, o.PresetLabelFunc)
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
		ui.DynamicOn(mode.Get, func(polarity theme.AppearanceMode) {
			if polarity == theme.AppearanceBlack {
				u.oledNotice()
				return
			}
			ui.Text(presetLabel).Style(s.FontWeight(600), theme.Style(func(t *theme.Tokens) s.Attr {
				return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Secondary))
			}))
			presets := theme.PresetsFor(polarity)
			choices := func() []radiocard.Option {
				m := u.locale.Get()
				opts := make([]radiocard.Option, 0, len(presets))
				for _, info := range presets {
					opts = append(opts, radiocard.Option{ID: presetOptionID(info.ID), Label: m.presetLabel(info)})
				}
				return opts
			}
			preset, changePreset := field(func() string { return presetOptionID(activePresetID(value.Get(), polarity)) }, func(id string) {
				if !u.enabled() || o.OnChange == nil || mode.Peek() != polarity {
					return
				}
				next := value.Peek()
				chosen := presetFromOptionID(id)
				if activePresetID(next, polarity) == chosen {
					return
				}
				next.Mode = polarity
				if polarity == theme.AppearanceDark {
					next.DarkPreset = chosen
				} else {
					next.LightPreset = chosen
				}
				o.OnChange(next)
			})
			radiocard.RadioCards(preset, choices, radiocard.Options{
				LabelFunc: presetLabel, Compact: true, MinCardWidth: 140, DisabledFunc: u.disabled, ReduceMotionFunc: u.reduced,
				Preview:  func(id string) { renderPresetSwatchTile(candidateTokens(value, polarity, id)) },
				OnChange: func(string) { changePreset() },
			})
		})
	})
}

func (u controls) oledNotice() {
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceTight, theme.SpaceControl), s.Gap(theme.SpaceTight), s.Align(s.Center),
		theme.Style(func(t *theme.Tokens) s.Attr {
			return s.Of(s.Radius(t.Radius.Control), s.Background(t.Surface.Inset), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(t.Border.Hairline))
		}),
	).Children(func() {
		ui.Icon(icons.Eclipse()).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.NoShrink(true), s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Text.Secondary }))).AccessHidden(true)
		ui.Text(u.label("appearancePresetOLEDNote")).Style(s.LineHeight(theme.LineHeightCompact), s.Grow(1), s.MinWidth(0),
			theme.Style(func(t *theme.Tokens) s.Attr {
				return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Secondary))
			}))
	})
}
