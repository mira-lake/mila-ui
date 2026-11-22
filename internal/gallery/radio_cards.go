package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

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
	Disabled, Reversed, Reduced bool
	code                        exampleCodeCache[radioCardCodeKey]
}
type radioCardFamily struct{ Forms, Previews [7]radioCardDemo }

func newRadioCardFamily() radioCardFamily {
	var family radioCardFamily
	for i := range family.Forms {
		family.Forms[i] = radioCardDemo{Selected: "balanced", Mode: theme.AppearanceDark}
		family.Previews[i] = family.Forms[i]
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
		radiocard.AppearanceCards(c, &d.Mode, radiocard.AppearanceCardsOptions{
			Label: galleryText(c.Locale(), "shellAppearance"), LightLabel: galleryText(c.Locale(), "shellLight"), DarkLabel: galleryText(c.Locale(), "shellDark"), BlackLabel: galleryText(c.Locale(), "shellBlack"), Disabled: d.Disabled, ReduceMotion: d.Reduced,
			OnChange: func(mode theme.AppearanceMode) {
				if adopt {
					s.selectAppearance(mode)
				}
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
			return fmt.Sprintf(`// Keep model.Mode (theme.AppearanceMode) on the window model.
// Initialize it from the actual adopted window appearance, outside View.
c.Key("appearance")
radiocard.AppearanceCards(c, &model.Mode, radiocard.AppearanceCardsOptions{
    Label: %q, LightLabel: %q, DarkLabel: %q, BlackLabel: %q,
    Disabled: %t, ReduceMotion: %t,
    OnChange: func(mode theme.AppearanceMode) {
        host.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
        // Dispatch persistence separately if required by the host.
    },
})`, galleryText(locale, "shellAppearance"), galleryText(locale, "shellLight"), galleryText(locale, "shellDark"), galleryText(locale, "shellBlack"), d.Disabled, d.Reduced)
		}
		var b strings.Builder
		b.WriteString("// Keep model.Selected on the original window model; IDs survive reordering.\noptions := []radiocard.RadioCardOption{\n")
		for _, option := range radioOptions(index, d, locale) {
			fmt.Fprintf(&b, "    {ID: %q, Label: %q, Description: %q, Meta: %q, DisabledReason: %q", option.ID, option.Label, option.Description, option.Meta, option.DisabledReason)
			if index == 1 {
				fmt.Fprintf(&b, ", Icon: icons.%s()", map[string]string{"compact": "List", "balanced": "PanelsTopLeft", "focus": "PanelTop"}[option.ID])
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

func (s *State) radioCardSections(index int) []documentSection {
	d := &s.RadioCards.Forms[index]
	return []documentSection{
		{ID: "usage", Title: radioCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
			s.documentExample(c, documentExampleOptions{ID: "usage", Label: radioCopy(c.Locale(), "Usage"), Code: radioCardCode(index, d, c.Locale()), Preview: func() {
				ui.Column(c).FillWidth().MaxWidth(720).MinWidth(0).Children(func() { s.renderRadioCards(c, index, d, true) })
			}, Settings: func() {
				ui.Row(c).Wrap().Gap(16).Children(func() {
					checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: radioCopy(c.Locale(), "Disable")})
					checkbox.Checkbox(c, &d.Reduced, checkbox.CheckboxOptions{Label: radioCopy(c.Locale(), "Reduced")})
					if index != 6 {
						checkbox.Checkbox(c, &d.Reversed, checkbox.CheckboxOptions{Label: radioCopy(c.Locale(), "Reverse")})
					}
				})
			}})
		}},
		{ID: "contract", Title: radioCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			key := "Contract"
			if index == 6 {
				key = "ThemeContract"
			}
			ui.Text(c, radioCopy(c.Locale(), key)).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}
func radioCardCatalogEntry(index int) CatalogEntry {
	id := radioCardIDs[index]
	group, module := "基础控件", "单选卡片"
	if index == 6 {
		group, module = "工作台与场景", "外观设置"
	}
	return CatalogEntry{Index: 231 + index, ID: id, Name: radioCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: radioCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: radioCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: group, NavigationModule: module, Category: "输入与选择", Doc: "docs/components/radio-cards.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.radioCardSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		}, sections: func(s *State) []documentSection { return s.radioCardSections(index) }}
}
