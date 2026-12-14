package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var radioCardIDs = []string{"radio-cards-basic", "radio-cards-icons", "radio-cards-meta", "radio-cards-list", "radio-cards-preview", "radio-cards-disabled", "appearance-cards"}

func radioCardIndex(id string) int { return slices.Index(radioCardIDs, id) }

type radioCardCodeKey struct {
	Index                       int
	Locale                      string
	Disabled, Reversed, Reduced bool
}

type radioCardDemo struct {
	Selected                    *ui.Signal[string]
	Mode                        theme.AppearanceMode
	ThemeOpts                   *ui.Signal[*theme.AppearanceOptions]
	ThemePicker                 appearance.ThemePickerState
	Disabled, Reversed, Reduced *ui.Signal[bool]
	code                        exampleCodeCache
}

type radioCardFamily struct{ Forms, Modules, Previews [7]radioCardDemo }

func newRadioCardFamily() radioCardFamily {
	var family radioCardFamily
	makeDemo := func() radioCardDemo {
		return radioCardDemo{
			Selected:  ui.NewSignal("balanced"),
			Disabled:  ui.NewSignal(false),
			Reversed:  ui.NewSignal(false),
			Reduced:   ui.NewSignal(false),
			Mode:      theme.AppearanceDark,
			ThemeOpts: ui.NewSignalFunc(&theme.AppearanceOptions{Mode: theme.AppearanceDark}, func(a, b *theme.AppearanceOptions) bool { return *a == *b }),
		}
	}
	for i := range family.Forms {
		family.Forms[i] = makeDemo()
		family.Modules[i] = makeDemo()
		family.Previews[i] = makeDemo()
	}
	return family
}

func radioCopy(locale, key string) string { return galleryText(locale, "radioCard"+key) }

func radioOptions(index int, d *radioCardDemo, locale string) []radiocard.Option {
	options := []radiocard.Option{
		{ID: "compact", Label: radioCopy(locale, "Compact"), Description: radioCopy(locale, "CompactDescription")},
		{ID: "balanced", Label: radioCopy(locale, "Balanced"), Description: radioCopy(locale, "BalancedDescription")},
		{ID: "focus", Label: radioCopy(locale, "Focus"), Description: radioCopy(locale, "FocusDescription")},
	}
	switch index {
	case 0:
		for i := range options {
			options[i].Description = ""
		}
	case 1:
		options[0].Icon, options[1].Icon, options[2].Icon = icons.List(), icons.PanelsTopLeft(), icons.PanelTop()
	case 2, 3, 5:
		options = []radiocard.Option{
			{ID: "compact", Label: radioCopy(locale, "Local"), Description: radioCopy(locale, "LocalDescription"), Meta: radioCopy(locale, "Free")},
			{ID: "balanced", Label: radioCopy(locale, "Shared"), Description: radioCopy(locale, "SharedDescription"), Meta: radioCopy(locale, "Recommended")},
			{ID: "focus", Label: radioCopy(locale, "Dedicated"), Description: radioCopy(locale, "DedicatedDescription"), Meta: radioCopy(locale, "Exclusive")},
		}
		if index == 5 {
			options[2].DisabledReason = radioCopy(locale, "Unavailable")
		}
	}
	if d.Reversed.Get() {
		slices.Reverse(options)
	}
	return options
}

func radioLayoutPreview(id string) {
	// Host-owned noninteractive layout samples, composed from native boxes.

	count := 3
	if id == "compact" {
		count = 5
	} else if id == "focus" {
		count = 2
	}
	ui.Row().Style(style.Width(style.Fill), style.Height(88), style.Radius(6), style.Overflow(style.Clip), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.Surface)).Children(func() {
		if id != "focus" {
			ui.Box().Style(style.Width(style.Percent(24)), style.Height(style.Percent(100)), style.Background(style.Palette.TextMuted.Alpha(.1)))
		}
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Padding(10), style.Gap(6)).Children(func() {
			for i := range count {
				color := style.Palette.TextMuted.Alpha(.2)
				if i == 0 {
					color = style.Palette.Accent.Alpha(.5)
				}

				ui.Box().Style(style.Width(style.Fill), style.Height(8), style.Radius(2), style.Background(color))
			}
		})
	})
}

func (s *State) renderRadioCards(index int, d *radioCardDemo, adopt bool) {
	if index == 6 {
		o := appearance.ThemePickerOptions{}
		var value ui.Reader[theme.AppearanceOptions]
		if adopt {
			o.CodeStyle = func() codeblock.CodeStyle { return s.liveSettings().CodeStyle }
			o.ReadingWidth = func() appearance.ReadingWidth { return s.liveSettings().ReadingWidth }
			o.Motion = motion.PolicyOf().Get
			o.OnChange = func(next theme.AppearanceOptions) { s.AdoptAppearance(theme.NewAppearance(next)) }
			// Window adoption also changes the cards when initiated outside the picker.
			tokens := theme.TokensOf()
			value = readers.Memo(func() theme.AppearanceOptions {
				_ = tokens.Get()
				return s.currentAppearanceOptions()
			})
		} else {
			o.HidePreview = true
			o.OnChange = func(next theme.AppearanceOptions) {
				d.ThemeOpts.Set(new(next))
				d.Mode = next.Mode
			}
			value = readers.Func[theme.AppearanceOptions](func() theme.AppearanceOptions { return *d.ThemeOpts.Get() })
		}
		galleryWithReduced(d.Reduced, func() {
			appearance.ThemePicker(&d.ThemePicker, value, o).Disabled(d.Disabled)
		}, style.Width(style.Fill))
		return
	}
	renderRadioChoices(index, d)
}

func renderRadioChoices(index int, d *radioCardDemo) {
	c := ui.Current()
	o := radiocard.Options{Label: browserLabel("radioCardGroupLabel")}
	if index == 3 {
		o.Layout = radiocard.List
	}
	if index == 4 {
		o.Preview = radioLayoutPreview
	}
	galleryWithReduced(d.Reduced, func() {
		radiocard.RadioCards(d.Selected, func() []radiocard.Option { return radioOptions(index, d, c.Locale()) }, o).Disabled(d.Disabled)
	}, style.Width(style.Fill))
}

func radioCardCode(index int, d *radioCardDemo, locale string) string {
	cacheKey := radioCardCodeKey{index, locale, d.Disabled.Get(), d.Reversed.Get(), d.Reduced.Get()}
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	return d.code.build(cacheKey, func() string {
		if index == 6 {
			var b strings.Builder
			b.WriteString("// Keep model.Picker (appearance.ThemePickerState) on the window model.\n")
			b.WriteString("// host.Options is a *ui.Signal[theme.AppearanceOptions] updated on adoption.\n")
			indent := ""
			if d.Reduced.Get() {
				b.WriteString("theme.WithReducedMotion(ui.NewSignal(true), func() {\n")
				indent = "    "
			}
			fmt.Fprintf(&b, "%sappearance.ThemePicker(&model.Picker, host.Options, appearance.ThemePickerOptions{\n", indent)
			fmt.Fprintf(&b, "%s    OnChange: func(next theme.AppearanceOptions) {\n", indent)
			fmt.Fprintf(&b, "%s        host.AdoptAppearance(theme.NewAppearance(next))\n", indent)
			fmt.Fprintf(&b, "%s        // Dispatch persistence separately if required by the host.\n", indent)
			fmt.Fprintf(&b, "%s    },\n", indent)
			fmt.Fprintf(&b, "%s})", indent)
			if d.Disabled.Get() {
				b.WriteString(".Disabled(true)")
			}
			if d.Reduced.Get() {
				b.WriteString("\n})")
			}
			return b.String()
		}
		var b strings.Builder
		b.WriteString("// Initialize model.Selected with ui.NewSignal(\"balanced\") to keep the ID across reordering.\noptions := []radiocard.Option{\n")
		for _, option := range radioOptions(index, d, locale) {
			fmt.Fprintf(&b, "    {ID: %q, Label: %q, Description: %q, Meta: %q, DisabledReason: %q", option.ID, option.Label, option.Description, option.Meta, option.DisabledReason)
			if option.Icon != nil {
				fmt.Fprintf(&b, ", Icon: %s", iconSource(option.Icon))
			}
			b.WriteString("},\n")
		}
		b.WriteString("}\n")
		indent := ""
		if d.Reduced.Get() {
			b.WriteString("theme.WithReducedMotion(ui.NewSignal(true), func() {\n")
			indent = "    "
		}
		fmt.Fprintf(&b, "%sradiocard.RadioCards(model.Selected, options, radiocard.Options{\n", indent)
		fmt.Fprintf(&b, "%s    Label: prop.Str(%q),\n", indent, radioCopy(locale, "GroupLabel"))
		if index == 3 {
			fmt.Fprintf(&b, "%s    Layout: radiocard.List,\n", indent)
		}
		if index == 4 {
			b.WriteString(`    Preview: func(id string) {
        // Noninteractive host content; keep actions outside each radio card.
        rows := 3
        if id == "compact" { rows = 5 } else if id == "focus" { rows = 2 }
        ui.Row().Style(style.Width(style.Fill), style.Height(88), style.Radius(6), style.Overflow(style.Clip),
            style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.Surface)).Children(func() {
            if id != "focus" {
                ui.Box().Style(style.Width(style.Percent(24)), style.Height(style.Percent(100)), style.Background(style.Palette.TextMuted.Alpha(.1)))
            }
            ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Padding(10), style.Gap(6)).Children(func() {
                for i := range rows {
                    color := style.Palette.TextMuted.Alpha(.2)
                    if i == 0 { color = style.Palette.Accent.Alpha(.5) }
                    ui.Box().Style(style.Width(style.Fill), style.Height(8), style.Radius(2), style.Background(color))
                }
            })
        })
    },
`)
		}
		fmt.Fprintf(&b, "%s})", indent)
		if d.Disabled.Get() {
			b.WriteString(".Disabled(true)")
		}
		if d.Reduced.Get() {
			b.WriteString("\n})")
		}
		return b.String()
	})
}

func (s *State) radioCardSections(index int) documentDetail {
	d := &s.RadioCards.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.RadioCards.Modules[index]
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: radioCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				maxW := float32(720)
				if index == 6 {
					maxW = 780
				}
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(maxW), style.MinWidth(0)).Children(func() { s.renderRadioCards(index, d, true) })
			},
			Settings: func() {
				ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
					checkbox.Checkbox(d.Disabled, checkbox.Options{Label: browserLabel("radioCardDisable")})
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: browserLabel("radioCardReduced")})
					if index != 6 {
						checkbox.Checkbox(d.Reversed, checkbox.Options{Label: browserLabel("radioCardReverse")})
					}
				})
			},
		}},
		BuildCode: func() string { return radioCardCode(index, d, s.locale) },
	}
}

func radioCardCatalogEntry(index int) CatalogEntry {
	id := radioCardIDs[index]
	group, module, topic, guide := "基础控件", "单选卡片", "radio-cards", "radio-cards"
	if index == 6 {
		group, module, topic, guide = "布局、浮层与设置", "外观设置", "appearance", "appearance"
	}
	return CatalogEntry{Index: 231 + index, ID: id, Name: radioCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: radioCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: radioCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: group, NavigationModule: module, Category: "输入与选择", Topic: topic, Guide: guide, sourceFile: "radio_cards.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.radioCardSections(index), d.ContentWidth)
		}, sections: func(s *State) documentDetail { return s.radioCardSections(index) }}
}
