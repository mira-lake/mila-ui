package appearance

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const codeStyleAutoOptionID = "auto"

func (m messages) codeStyleLabel(style codeblock.CodeStyle) string {
	switch effectiveCodeStyle(style) {
	case codeblock.CodeStyleMila:
		return "Mila"
	case codeblock.CodeStyleClassic:
		return "Classic"
	case codeblock.CodeStyleCatppuccin:
		return "Catppuccin"
	case codeblock.CodeStyleGitHub:
		return "GitHub"
	case codeblock.CodeStyleTokyoNight:
		return "Tokyo Night"
	case codeblock.CodeStyleDracula:
		return "Dracula"
	default:
		return m.text("appearanceCodeStyleAuto")
	}
}

func codeStyleOptionID(style codeblock.CodeStyle) string {
	eff := effectiveCodeStyle(style)
	if eff == codeblock.CodeStyleAuto {
		return codeStyleAutoOptionID
	}
	return string(eff)
}

func codeStyleFromOptionID(id string) codeblock.CodeStyle {
	if id == "" || id == codeStyleAutoOptionID {
		return codeblock.CodeStyleAuto
	}
	return effectiveCodeStyle(codeblock.CodeStyle(id))
}

func (m messages) codeStyleOptions() []picker.SelectOption {
	out := make([]picker.SelectOption, 0, 7)
	out = append(out, picker.SelectOption{
		ID:    codeStyleAutoOptionID,
		Label: m.text("appearanceCodeStyleAuto"),
	})
	for _, style := range codeblock.CodeStyles() {
		out = append(out, picker.SelectOption{
			ID:    string(style),
			Label: m.codeStyleLabel(style),
		})
	}
	return out
}

func (p *panel) resetThemeSectionFields(t *theme.AppearanceOptions) {
	t.Mode = theme.AppearanceDark
	t.LightPreset = theme.PresetMoon
	t.DarkPreset = theme.PresetMoon
	t.Accent = s.Color{}
	if p.opts.OnTintCommit == nil {
		t.Tint = theme.Tint{}
	}
	t.Radius = theme.RadiusCompact
	t.PanelMaterial = theme.PanelSolid
	t.HighContrast = false
	t.HighContrastDiff = false
}

func (p *panel) themeSection() {
	o := p.opts
	p.section("appearanceSecTheme", ThemeModifiedCount, func() {
		p.resetThemeDrafts()
		if !p.enabled() {
			return
		}
		if o.OnTintCommit != nil {
			o.OnTintCommit(theme.Tint{})
		}
		p.resetCodeStyle()
		p.updateTheme(func(t *theme.AppearanceOptions) { p.resetThemeSectionFields(t) })
	}, func(sc *settings.Scope) {
		sc.Block(settings.BlockOptions{}, func() {
			v := readers.Func[theme.AppearanceOptions](func() theme.AppearanceOptions { return p.value.Get().Theme })
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl)).Children(func() {
				p.themeCards(v, ThemePickerOptions{OnChange: o.OnThemeChange})
			})
		})
		accent := p.row("appearanceAccent", func(v SettingsValue) bool { return normalizeAccentColor(v.Theme.Accent).A != 0 }, func() { p.setAccentChecked(s.Color{}) })
		accent.MinLabelWidth = 168
		sc.Row(accent, func() { p.accentPicker() })
		p.tintRow(sc)
		radius := p.row("appearanceRadius", func(v SettingsValue) bool { return effectiveRadius(v.Theme.Radius) != theme.RadiusCompact }, func() {
			p.applyTheme(func(t *theme.AppearanceOptions) { t.Radius = theme.RadiusCompact })
		})
		sc.Row(radius, func() {
			p.segments(radius, nil, func() string { return radiusID(p.value.Get().Theme.Radius) }, func() []segmented.SegmentOption {
				m := p.locale()
				return []segmented.SegmentOption{
					{ID: "sharp", Label: m.text("appearanceRadiusSharp")},
					{ID: "compact", Label: m.text("appearanceRadiusCompact")},
					{ID: "soft", Label: m.text("appearanceRadiusSoft")},
				}
			}, func(id string) { p.applyTheme(func(t *theme.AppearanceOptions) { t.Radius = radiusFromID(id) }) })
		})
		p.materialRow(sc)
		p.contrastRow(sc)
	})
}

func materialLockReason(t theme.AppearanceOptions) string {
	if theme.TraitsFor(normalizeMode(t.Mode), t.HighContrast).OpaqueFloating {
		return "appearanceMaterialLockedOLED"
	}
	return ""
}

func (p *panel) materialRow(sc *settings.Scope) {
	lock := ui.NewMemo(func() string {
		if key := materialLockReason(p.value.Get().Theme); key != "" {
			return key
		}
		// The settings lock follows the system even under fixed adopted tokens.
		if c := p.context(); c != nil && paintutil.NativeTokens(nil, c.Preferences()).ReduceTransparency {
			return "appearanceMaterialLockedOS"
		}
		return ""
	})
	mat := p.row("appearanceMaterial", func(v SettingsValue) bool { return effectivePanelMaterial(v.Theme.PanelMaterial) != theme.PanelSolid }, func() {
		if lock.Peek() == "" {
			p.applyTheme(func(t *theme.AppearanceOptions) { t.PanelMaterial = theme.PanelSolid })
		}
	})
	matDisabled := func() bool { return lock.Get() != "" }
	mat.Notice = func() string {
		if key := lock.Get(); key != "" {
			return p.locale().text(key)
		}
		return ""
	}
	sc.Row(mat, func() {
		p.segments(mat, func() bool { return lock.Peek() == "" }, func() string {
			if lock.Get() == "" && effectivePanelMaterial(p.value.Get().Theme.PanelMaterial) == theme.PanelTranslucent {
				return "translucent"
			}
			return "solid"
		}, func() []segmented.SegmentOption {
			m := p.locale()
			return []segmented.SegmentOption{
				{ID: "solid", Label: m.text("appearanceMaterialSolid")},
				{ID: "translucent", Label: m.text("appearanceMaterialTranslucent")},
			}
		}, func(id string) {
			p.applyTheme(func(t *theme.AppearanceOptions) {
				t.PanelMaterial = theme.PanelSolid
				if id == "translucent" {
					t.PanelMaterial = theme.PanelTranslucent
				}
			})
		})
	}).Disabled(matDisabled)
}

func (p *panel) resetCodeStyle() {
	if p.opts.OnCodeStyleChange != nil && p.enabled() {
		p.opts.OnCodeStyleChange(codeblock.CodeStyleAuto)
	}
}

func (p *panel) contrastRow(sc *settings.Scope) {
	hc := func(v SettingsValue) bool { return v.Theme.HighContrast }
	diff := func(v SettingsValue) bool { return v.Theme.HighContrastDiff }
	code := func(v SettingsValue) bool { return effectiveCodeStyle(v.CodeStyle) != codeblock.CodeStyleAuto }
	summary := func() string {
		v, m := p.value.Get(), p.locale()
		var parts []string
		if hc(v) {
			parts = append(parts, m.text("appearanceContrastHCShort"))
		}
		if diff(v) {
			parts = append(parts, m.text("appearanceContrastDiffShort"))
		}
		if len(parts) == 0 {
			parts = append(parts, m.text("appearanceContrastStandard"))
		}
		return strings.Join(append(parts, m.codeStyleLabel(v.CodeStyle)), " · ")
	}
	p.disclosure(sc, p.state.ContrastOpen, "appearanceContrastDisclosure", summary, func(v SettingsValue) bool {
		return hc(v) || diff(v) || code(v)
	}, func() {
		p.resetCodeStyle()
		p.updateTheme(func(t *theme.AppearanceOptions) { t.HighContrast = false; t.HighContrastDiff = false })
	}, func(sub *settings.Scope) {
		setHC := func(on bool) { p.applyTheme(func(t *theme.AppearanceOptions) { t.HighContrast = on }) }
		setDiff := func(on bool) { p.applyTheme(func(t *theme.AppearanceOptions) { t.HighContrastDiff = on }) }
		p.switchRow(sub, p.row("appearanceHCUI", hc, func() { setHC(false) }), hc, setHC)
		p.switchRow(sub, p.row("appearanceHCDiff", diff, func() { setDiff(false) }), diff, setDiff)
		row := p.row("appearanceCodeStyle", code, func() { p.resetCodeStyle() })
		sub.Row(row, func() {
			p.selectField(row.Title, func() string { return codeStyleOptionID(p.value.Get().CodeStyle) },
				func() []picker.SelectOption { return p.locale().codeStyleOptions() },
				func(id string) {
					if p.opts.OnCodeStyleChange != nil {
						p.opts.OnCodeStyleChange(codeStyleFromOptionID(id))
					}
				}, nil)
		})
	})
}
