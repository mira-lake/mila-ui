package gallery

import (
	"fmt"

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
var radioCardCodes = []string{"RadioCards-01", "RadioCards-02", "RadioCards-03", "RadioCards-04", "RadioCards-05", "RadioCards-06", "AppearanceCards-01"}

func radioCardIndex(id string) int { return stringIndex(radioCardIDs, id) }

type radioCardDemo struct {
	Selected                    *ui.Signal[string]
	Mode                        theme.AppearanceMode
	ThemeOpts                   *ui.Signal[*theme.AppearanceOptions]
	ThemePicker                 appearance.ThemePickerState
	Disabled, Reversed, Reduced *ui.Signal[bool]
}

type radioCardFamily struct {
	initialized              bool
	Forms, Modules, Previews [7]radioCardDemo
}

func (f *radioCardFamily) ensure(mode theme.AppearanceMode) *radioCardFamily {
	if f.initialized {
		return f
	}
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
	for i := range f.Forms {
		f.Forms[i] = makeDemo()
		f.Modules[i] = makeDemo()
		f.Previews[i] = makeDemo()
	}
	f.Forms[6].Mode, f.Modules[6].Mode = mode, mode
	f.initialized = true
	return f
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
			{ID: "compact", Label: radioCopy(locale, "Local"), Description: radioCopy(locale, "LocalDescription"), Meta: radioCopy(locale, "DeviceResources")},
			{ID: "balanced", Label: radioCopy(locale, "Shared"), Description: radioCopy(locale, "SharedDescription"), Meta: radioCopy(locale, "SharedResources")},
			{ID: "focus", Label: radioCopy(locale, "Dedicated"), Description: radioCopy(locale, "DedicatedDescription"), Meta: radioCopy(locale, "DedicatedResources")},
		}
		if index == 5 {
			options[2].DisabledReason = radioCopy(locale, "Unavailable")
		}
	}
	if d.Reversed.Get() {
		for i, j := 0, len(options)-1; i < j; i, j = i+1, j-1 {
			options[i], options[j] = options[j], options[i]
		}
	}
	return options
}

func radioLayoutPreview(id string) {
	// Host-owned noninteractive layout samples, composed from native boxes.
	tokens := theme.TokensOf()
	count := 3
	if id == "compact" {
		count = 5
	} else if id == "focus" {
		count = 2
	}
	ui.Row().Style(
		style.Width(style.Fill),
		style.Height(88),
		style.Radius(func() float32 { return tokens.Get().Radius.Small }),
		style.Overflow(style.Clip),
		style.BorderWidth(1),
		style.BorderColor(func() style.Color { return tokens.Get().Border.Subtle }),
		style.Background(func() style.Color { return tokens.Get().Surface.Canvas }),
	).Children(func() {
		if id != "focus" {
			ui.Box().Style(
				style.Width(style.Percent(24)),
				style.Height(style.Percent(100)),
				style.Dynamic(func() style.Attr {
					tok := tokens.Get()
					divider := tok.Border.Hairline
					if tok.Surface.Base == tok.Surface.Canvas {
						divider = tok.Border.Subtle
					}
					return style.Of(
						style.Background(tok.Surface.Base),
						style.BorderWidth(0, 1, 0, 0),
						style.BorderColor(divider),
					)
				}),
			)
		}
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Padding(10), style.Gap(6)).Children(func() {
			for i := range count {
				header := i == 0
				ui.Box().Style(
					style.Width(style.Fill),
					style.Height(8),
					style.Radius(func() float32 { return min(tokens.Get().Radius.Small, float32(2)) }),
					style.Background(func() style.Color {
						tok := tokens.Get()
						if header {
							return tok.Action.Primary
						}
						return tok.Border.Base
					}),
				)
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
			value = memoAppearanceOptions(func() theme.AppearanceOptions {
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

func (s *State) radioCardSections(index int) documentDetail {
	s.RadioCards.ensure(s.appearanceSelection)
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
		Code: compiledExample(radioCardCodes[index]),
	}
}

func radioCardCatalogEntry(index int) CatalogEntry {
	id := radioCardIDs[index]
	group, module, topic, guide := "基础控件", "单选卡片", "radio-cards", "radio-cards"
	if index == 6 {
		group, module, topic, guide = "布局、浮层与设置", "外观设置", "appearance", "appearance"
	}
	return CatalogEntry{Index: 231 + index, ID: id, Name: radioCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: radioCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: radioCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: group, NavigationModule: module, Category: "输入与选择", Topic: topic, Guide: guide, sourceFile: "radio_cards.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.radioCardSections(index) }}
}
