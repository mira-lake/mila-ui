package appearance

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	uimount "github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ThemePicker displays three mode miniatures, the active mode's presets
// (or an OLED notice), and an optional collapsible workbench. OnChange
// proposes a complete snapshot. The host decides whether to accept it.
// A nil state is local to this mount. A nil value disables editing.
// Disable the picker by chaining Element.Disabled on the returned element or
// an ancestor container, and configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
func ThemePicker(state *ThemePickerState, value ui.Reader[theme.AppearanceOptions], o ThemePickerOptions) ui.Element {
	nilValue := readers.IsNil(value)
	if nilValue {
		value = zeroAppearanceReader{}
	}
	if state == nil {
		state = new(ThemePickerState)
		uimount.Bind(state, nil)
	}
	state.init()

	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl)).DimDisabled(false)
	u := newControls(root, nilValue)
	build := func() {
		u.themeCards(value, o)
		if !o.HidePreview {
			type modePresetKey struct {
				mode   theme.AppearanceMode
				preset theme.PresetID
			}
			summaryKey := ui.NewMemo(func() modePresetKey {
				v := value.Get()
				mode := normalizeMode(v.Mode)
				return modePresetKey{mode: mode, preset: effectivePresetID(mode, activePresetID(v, mode))}
			})
			card.ExpandableCard(state.PreviewExpanded, card.ExpandableCardOptions{
				Title: u.label("appearanceStageTitle"),
				Icon:  icons.Eye(),
				Summary: func() {
					tag.Tag(func() string {
						k := summaryKey.Get()
						return u.locale().modeAndPresetSummary(k.mode, k.preset)
					}, tag.Options{Size: tag.Micro, Pill: true})
				},
			}, func() {
				ui.Show(state.PreviewExpanded, func() {
					values := readers.Func[SettingsValue](func() SettingsValue {
						var cs codeblock.CodeStyle
						if o.CodeStyle != nil {
							cs = o.CodeStyle()
						}
						var rw ReadingWidth
						if o.ReadingWidth != nil {
							rw = o.ReadingWidth()
						}
						var mp motion.Policy
						if o.Motion != nil {
							mp = o.Motion()
						}
						return SettingsValue{
							Theme:        value.Get(),
							CodeStyle:    cs,
							ReadingWidth: rw,
							Motion:       mp,
						}
					})
					u.workbench(state, values, o.AvailableWidth)
				})
			}).Style(s.Width(s.Fill), s.MinWidth(0))
		}
	}
	root.Children(func() {
		if nilValue {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl)).Disabled(true).DimDisabled(false).Children(build)
			return
		}
		build()
	})
	return root
}

func (u *controls) themeCards(value ui.Reader[theme.AppearanceOptions], o ThemePickerOptions) {
	mode := ui.NewMemo(func() string { return string(normalizeMode(value.Get().Mode)) })
	modeVal, changeMode := uimount.MirrorString(mode.Get, func(id string) {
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
	type presetPair struct{ light, dark theme.PresetID }
	selected := ui.NewMemo(func() presetPair {
		v := value.Get()
		return presetPair{
			light: effectivePresetID(theme.AppearanceLight, v.LightPreset),
			dark:  effectivePresetID(theme.AppearanceDark, v.DarkPreset),
		}
	})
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
	radiocard.RadioCards(modeVal, modeOptions, radiocard.Options{
		Label:        u.title("appearanceModeTitle", o.Label),
		MinCardWidth: 168,
		Preview: func(id string) {
			renderModeMiniature(candidateTokens(value, theme.AppearanceMode(id), ""))
		},
		OnChange: func(string) { changeMode() },
	}).Style(s.Width(s.Fill), s.MinWidth(0))
	presetLabel := u.title("appearancePresetTitle", o.PresetLabel)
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
			presets := presetsForMode(polarity)
			choices := func() []radiocard.Option {
				m := u.locale()
				opts := make([]radiocard.Option, 0, len(presets))
				for _, info := range presets {
					opts = append(opts, radiocard.Option{ID: presetOptionID(info.ID), Label: m.presetLabel(info)})
				}
				return opts
			}
			preset, changePreset := uimount.MirrorString(func() string {
				return presetOptionID(effectivePresetID(polarity, activePresetID(value.Get(), polarity)))
			}, func(id string) {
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
			radiocard.RadioCards(preset, choices, radiocard.Options{
				Label:        presetLabel,
				Compact:      true,
				MinCardWidth: 140,
				Preview:      func(id string) { renderPresetSwatchTile(candidateTokens(value, polarity, id)) },
				OnChange:     func(string) { changePreset() },
			}).Style(s.Width(s.Fill), s.MinWidth(0))
		})
	})
}

func (u *controls) oledNotice() {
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
