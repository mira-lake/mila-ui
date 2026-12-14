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
		fallback := state
		if state == nil || o.StateFunc != nil {
			fallback = new(ThemePickerState)
		}
		readState := func() any {
			if o.StateFunc != nil {
				if st := o.StateFunc(); st != nil {
					return st
				}
			}
			return fallback
		}
		readValue := func() any { return readers.Resolve(value, o.ValueFunc) }
		mountControls(readState, readValue, o.StateFunc != nil || o.ValueFunc != nil, disabled, reduced, s.Gap(theme.SpaceControl), func(u controls, state, live any) {
			st := state.(*ThemePickerState)
			v, _ := live.(ui.Reader[theme.AppearanceOptions])
			if v == nil {
				v = ui.NewSignal(theme.AppearanceOptions{})
			}
			st.init()
			u.themeCards(v, o)
			hide := readers.Live(o.HidePreview, o.HidePreviewFunc)
			ui.Show(func() bool { return !hide() }, func() {
				theme.WithReducedMotion(readers.Func[bool](u.reduced), func() {
					card.ExpandableCard(st.PreviewExpanded, card.ExpandableCardOptions{
						Title: u.label("appearanceStageTitle"), Icon: icons.Eye(),
						Summary: func() {
							tag.Tag(func() string { return u.locale().modeAndPresetSummary(v.Get()) }, tag.Options{Size: tag.TagMicro, Pill: true})
						},
					}, func() {
						style := readers.Live(o.CodeStyle, o.CodeStyleFunc)
						width := readers.Live(o.ReadingWidth, o.ReadingWidthFunc)
						motion := readers.Live(o.Motion, o.MotionFunc)
						values := ui.NewMemoFunc(func() *SettingsValue {
							return &SettingsValue{
								Theme: v.Get(), CodeStyle: style(),
								ReadingWidth: width(), Motion: motion(),
							}
						}, func(a, b *SettingsValue) bool { return *a == *b })
						u.workbench(st, values, readers.Live(o.AvailableWidth, o.AvailableWidthFunc))
					}).Disabled(u.disabled)
				}).Style(s.Width(s.Fill), s.MinWidth(0))
			})
		})
	})
}

func (u controls) themeCards(value ui.Reader[theme.AppearanceOptions], o ThemePickerOptions) {
	mode := ui.NewMemo(func() string { return string(normalizeMode(value.Get().Mode)) })
	modeVal, changeMode := field(mode.Get, func(id string) {
		next := theme.AppearanceMode(id)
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
	selected := ui.NewMemoFunc(func() *presets {
		v := value.Get()
		return &presets{v.LightPreset, v.DarkPreset}
	}, func(a, b *presets) bool { return *a == *b })
	modeOptions := func() []radiocard.Option {
		m := u.locale()
		v := selected.Get()
		black := theme.AppearanceBlack
		return []radiocard.Option{
			{ID: string(theme.AppearanceLight), Label: m.modeLabel(theme.AppearanceLight), Description: m.presetLabel(resolvePresetInfo(theme.AppearanceLight, v.light))},
			{ID: string(theme.AppearanceDark), Label: m.modeLabel(theme.AppearanceDark), Description: m.presetLabel(resolvePresetInfo(theme.AppearanceDark, v.dark))},
			{ID: string(black), Label: m.modeLabel(black), Description: m.text("appearanceModeBlackSubtitle")},
		}
	}
	theme.WithReducedMotion(readers.Func[bool](u.reduced), func() {
		radiocard.RadioCards(modeVal, modeOptions, radiocard.Options{
			Label: u.title("appearanceModeTitle", o.Label, o.LabelFunc), MinCardWidth: 168,
			Preview: func(id string) {
				renderModeMiniature(candidateTokens(value, theme.AppearanceMode(id), ""))
			},
			OnChange: func(string) { changeMode() },
		}).Disabled(u.disabled)
	}).Style(s.Width(s.Fill), s.MinWidth(0))
	presetLabel := u.title("appearancePresetTitle", o.PresetLabel, o.PresetLabelFunc)
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
		ui.DynamicOn(mode.Get, func(id string) {
			polarity := theme.AppearanceMode(id)
			if polarity == theme.AppearanceBlack {
				u.oledNotice()
				return
			}
			ui.Text(presetLabel).Style(s.FontWeight(600), theme.Style(func(t *theme.Tokens) s.Attr {
				return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Secondary))
			}))
			presets := theme.PresetsFor(polarity)
			choices := func() []radiocard.Option {
				m := u.locale()
				opts := make([]radiocard.Option, 0, len(presets))
				for _, info := range presets {
					opts = append(opts, radiocard.Option{ID: presetOptionID(info.ID), Label: m.presetLabel(info)})
				}
				return opts
			}
			preset, changePreset := field(func() string { return presetOptionID(activePresetID(value.Get(), polarity)) }, func(id string) {
				if !u.enabled() || o.OnChange == nil || mode.Peek() != string(polarity) {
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
			theme.WithReducedMotion(readers.Func[bool](u.reduced), func() {
				radiocard.RadioCards(preset, choices, radiocard.Options{
					Label: presetLabel, Compact: true, MinCardWidth: 140,
					Preview:  func(id string) { renderPresetSwatchTile(candidateTokens(value, polarity, id)) },
					OnChange: func(string) { changePreset() },
				}).Disabled(u.disabled)
			}).Style(s.Width(s.Fill), s.MinWidth(0))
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
