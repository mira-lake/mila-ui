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

type frozenSettingsReader struct {
	expanded *ui.Signal[bool]
	readLive func() SettingsValue
	last     SettingsValue
	hasLast  bool
}

// Get returns the live settings snapshot while expanded, or the last frozen
// snapshot without subscribing to value sources while collapsed.
func (r *frozenSettingsReader) Get() SettingsValue {
	if !r.expanded.Get() && r.hasLast {
		return r.last
	}
	r.last = r.readLive()
	r.hasLast = true
	return r.last
}

// Peek returns the live settings snapshot while expanded, or the last frozen
// snapshot while collapsed, without tracking dependencies.
func (r *frozenSettingsReader) Peek() SettingsValue {
	if !r.expanded.Peek() && r.hasLast {
		return r.last
	}
	var v SettingsValue
	readers.Untrack(func() { v = r.readLive() })
	r.last = v
	r.hasLast = true
	return v
}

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
		mode := u.themeCards(value, o)
		if !o.HidePreview {
			summaryPreset := ui.NewMemo(func() string {
				v := value.Get()
				m := normalizeMode(v.Mode)
				return string(effectivePresetID(m, activePresetID(v, m)))
			})
			everExpanded := ui.NewSignal(state.PreviewExpanded.Peek()).OwnedWrite()
			readers.WatchBool(state.PreviewExpanded.Get, func(open, _ bool) {
				if open && !everExpanded.Peek() {
					everExpanded.Set(true)
				}
			})
			card.ExpandableCard(state.PreviewExpanded, card.ExpandableCardOptions{
				Title: u.label("appearanceStageTitle"),
				Icon:  icons.Eye(),
				Summary: func() {
					tag.Tag(func() string {
						return u.locale().modeAndPresetSummary(theme.AppearanceMode(mode.Get()), theme.PresetID(summaryPreset.Get()))
					}, tag.Options{Size: tag.Micro, Pill: true})
				},
			}, func() {
				ui.Show(everExpanded, func() {
					values := &frozenSettingsReader{
						expanded: state.PreviewExpanded,
						readLive: func() SettingsValue {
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
						},
					}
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

func (u *controls) themeCards(value ui.Reader[theme.AppearanceOptions], o ThemePickerOptions) *ui.Memo[string] {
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
	lightPreset := ui.NewMemo(func() string { return string(effectivePresetID(theme.AppearanceLight, value.Get().LightPreset)) })
	darkPreset := ui.NewMemo(func() string { return string(effectivePresetID(theme.AppearanceDark, value.Get().DarkPreset)) })
	presetsByPolarity := map[theme.AppearanceMode]*ui.Memo[string]{
		theme.AppearanceLight: lightPreset,
		theme.AppearanceDark:  darkPreset,
	}
	modeOptions := func() []radiocard.Option {
		m := u.locale()
		black := theme.AppearanceBlack
		return []radiocard.Option{
			{ID: string(theme.AppearanceLight), Label: m.modeLabel(theme.AppearanceLight), Description: m.presetLabel(resolvePresetInfo(theme.AppearanceLight, theme.PresetID(lightPreset.Get())))},
			{ID: string(theme.AppearanceDark), Label: m.modeLabel(theme.AppearanceDark), Description: m.presetLabel(resolvePresetInfo(theme.AppearanceDark, theme.PresetID(darkPreset.Get())))},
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
			activePreset := presetsByPolarity[polarity]
			preset, changePreset := uimount.MirrorString(func() string {
				return presetOptionID(theme.PresetID(activePreset.Get()))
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
	return mode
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
