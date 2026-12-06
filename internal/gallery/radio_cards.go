package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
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
	Selected                    string
	Mode                        theme.AppearanceMode
	ThemeOpts                   theme.AppearanceOptions
	ThemePicker                 appearance.ThemePickerState
	Disabled, Reversed, Reduced bool
	code                        exampleCodeCache[radioCardCodeKey]
}
type radioCardFamily struct{ Forms, Modules, Previews [7]radioCardDemo }

func newRadioCardFamily() radioCardFamily {
	var family radioCardFamily
	makeDemo := func() radioCardDemo {
		return radioCardDemo{
			Selected:  "balanced",
			Mode:      theme.AppearanceDark,
			ThemeOpts: theme.AppearanceOptions{Mode: theme.AppearanceDark},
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

func radioOptions(index int, d *radioCardDemo, locale string) []radiocard.RadioCardOption {
	options := []radiocard.RadioCardOption{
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
		options = []radiocard.RadioCardOption{
			{ID: "compact", Label: radioCopy(locale, "Local"), Description: radioCopy(locale, "LocalDescription"), Meta: radioCopy(locale, "Free")},
			{ID: "balanced", Label: radioCopy(locale, "Shared"), Description: radioCopy(locale, "SharedDescription"), Meta: radioCopy(locale, "Recommended")},
			{ID: "focus", Label: radioCopy(locale, "Dedicated"), Description: radioCopy(locale, "DedicatedDescription"), Meta: radioCopy(locale, "Exclusive")},
		}
		if index == 5 {
			options[2].DisabledReason = radioCopy(locale, "Unavailable")
		}
	}
	if d.Reversed {
		slices.Reverse(options)
	}
	return options
}

func radioLayoutPreview(c *ui.Context, id string) {
	// Host-owned noninteractive layout samples, composed from native boxes.
	t := c.Theme()
	count := 3
	if id == "compact" {
		count = 5
	} else if id == "focus" {
		count = 2
	}
	ui.Row(c).FillWidth().Height(88).Radius(6).Clip().Border(1, t.Border).Background(t.Surface).Children(func() {
		if id != "focus" {
			ui.Box(c).WidthPercent(24).HeightPercent(100).Background(t.TextMuted.Alpha(.1))
		}
		ui.Column(c).Grow(1).MinWidth(0).Padding(10).Gap(6).Children(func() {
			for i := range count {
				color := t.TextMuted.Alpha(.2)
				if i == 0 {
					color = t.Accent.Alpha(.5)
				}
				ui.Box(c).FillWidth().Height(8).Radius(2).Background(color)
			}
		})
	})
}
func (s *State) renderRadioCards(c *ui.Context, index int, d *radioCardDemo, adopt bool) {
	if index == 6 {
		if adopt {
			appearance.ThemePicker(c.Key("theme-picker"), &d.ThemePicker, s.currentAppearanceOptions(), appearance.ThemePickerOptions{
				CodeStyle:    s.effectiveCodeStyle(),
				ReadingWidth: appearance.ReadingWidth(s.effectiveReadingWidth()),
				Motion:       s.motionPolicy,
				Disabled:     d.Disabled,
				ReduceMotion: d.Reduced,
				OnChange: func(next theme.AppearanceOptions) {
					s.AdoptAppearance(theme.NewAppearance(next))
				},
			})
			return
		}
		appearance.ThemePicker(c.Key("theme-picker-preview"), &d.ThemePicker, d.ThemeOpts, appearance.ThemePickerOptions{
			HidePreview:  true,
			Disabled:     d.Disabled,
			ReduceMotion: d.Reduced,
			OnChange: func(next theme.AppearanceOptions) {
				d.ThemeOpts = next
				d.Mode = next.Mode
			},
		})
		return
	}
	o := radiocard.RadioCardsOptions{Label: radioCopy(c.Locale(), "GroupLabel"), Disabled: d.Disabled, ReduceMotion: d.Reduced}
	if index == 3 {
		o.Layout = radiocard.RadioCardsList
	}
	if index == 4 {
		o.Preview = radioLayoutPreview
	}
	radiocard.RadioCards(c, &d.Selected, radioOptions(index, d, c.Locale()), o)
}

func radioCardCode(index int, d *radioCardDemo, locale string) string {
	return d.code.get(radioCardCodeKey{index, locale, d.Disabled, d.Reversed, d.Reduced}, func() string {
		if index == 6 {
			return fmt.Sprintf(`// Keep model.Picker (appearance.ThemePickerState) on the window model.
// Pass the adopted window's theme.AppearanceOptions by value.
appearance.ThemePicker(c.Key("appearance"), &model.Picker, host.Appearance.Options, appearance.ThemePickerOptions{
    Disabled: %t, ReduceMotion: %t,
    OnChange: func(next theme.AppearanceOptions) {
        host.AdoptAppearance(theme.NewAppearance(next))
        // Dispatch persistence separately if required by the host.
    },
})`, d.Disabled, d.Reduced)
		}
		var b strings.Builder
		b.WriteString("// Keep model.Selected on the original window model; IDs survive reordering.\noptions := []radiocard.RadioCardOption{\n")
		for _, option := range radioOptions(index, d, locale) {
			fmt.Fprintf(&b, "    {ID: %q, Label: %q, Description: %q, Meta: %q, DisabledReason: %q", option.ID, option.Label, option.Description, option.Meta, option.DisabledReason)
			if option.Icon != nil {
				fmt.Fprintf(&b, ", Icon: %s", iconSource(option.Icon))
			}
			b.WriteString("},\n")
		}
		b.WriteString("}\nc.Key(\"choice\")\nradiocard.RadioCards(c, &model.Selected, options, radiocard.RadioCardsOptions{\n")
		fmt.Fprintf(&b, "    Label: %q, Disabled: %t, ReduceMotion: %t,\n", radioCopy(locale, "GroupLabel"), d.Disabled, d.Reduced)
		if index == 3 {
			b.WriteString("    Layout: radiocard.RadioCardsList,\n")
		}
		if index == 4 {
			b.WriteString(`    Preview: func(c *ui.Context, id string) {
        // Noninteractive host content; keep actions outside each radio card.
        rows := 3
        if id == "compact" { rows = 5 } else if id == "focus" { rows = 2 }
        t := c.Theme()
        ui.Row(c).FillWidth().Height(88).Radius(6).Clip().Border(1, t.Border).Background(t.Surface).Children(func() {
            if id != "focus" { ui.Box(c).WidthPercent(24).HeightPercent(100).Background(t.TextMuted.Alpha(.1)) }
            ui.Column(c).Grow(1).MinWidth(0).Padding(10).Gap(6).Children(func() {
                for i := range rows {
                    color := t.TextMuted.Alpha(.2)
                    if i == 0 { color = t.Accent.Alpha(.5) }
                    ui.Box(c).FillWidth().Height(8).Radius(2).Background(color)
                }
            })
        })
    },
`)
		}
		b.WriteString("})")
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
			Preview: func(c *ui.Context, _ float32) {
				maxW := float32(720)
				if index == 6 {
					maxW = 780
				}
				ui.Column(c).FillWidth().MaxWidth(maxW).MinWidth(0).Children(func() { s.renderRadioCards(c, index, d, true) })
			},
			Settings: func(c *ui.Context) {
				ui.Row(c).Wrap().Gap(16).Children(func() {
					checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: radioCopy(c.Locale(), "Disable")})
					checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: radioCopy(c.Locale(), "Reduced")})
					if index != 6 {
						checkbox.Checkbox(c, &d.Reversed, checkbox.Options{Label: radioCopy(c.Locale(), "Reverse")})
					}
				})
			},
		}},
		Code: radioCardCode(index, d, s.locale),
	}
}
func radioCardCatalogEntry(index int) CatalogEntry {
	id := radioCardIDs[index]
	group, module, topic, guide := "基础控件", "单选卡片", "radio-cards", "radio-cards"
	if index == 6 {
		group, module, topic, guide = "布局、浮层与设置", "外观设置", "appearance", "appearance"
	}
	return CatalogEntry{Index: 231 + index, ID: id, Name: radioCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: radioCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: radioCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: group, NavigationModule: module, Category: "输入与选择", Topic: topic, Guide: guide, sourceFile: "radio_cards.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.radioCardSections(index), d.ContentWidth)
		}, sections: func(s *State) documentDetail { return s.radioCardSections(index) }}
}
