package gallery

import (
	"slices"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
)

type buttonExample struct {
	On, Build, Open, Busy, Disabled, Reduced bool
	Confirmed, HoldLong                      bool
	actionSource                             exampleCodeCache[actionCodeKey]
	holdSource                               exampleCodeCache[holdCodeKey]
	Angle                                    float32
	Last                                     string
	LastArgs                                 map[string]any
}

type buttonFamilyDemo struct {
	Examples map[string]*buttonExample
	Previews map[string]*buttonExample
}

func buttonExampleState(states *map[string]*buttonExample, id string) *buttonExample {
	if *states == nil {
		*states = make(map[string]*buttonExample)
	}
	if (*states)[id] == nil {
		(*states)[id] = &buttonExample{}
	}
	return (*states)[id]
}

func buttonCatalogEntry(index int, id, name, purpose string) CatalogEntry {
	return CatalogEntry{Index: index, ID: id, Name: name, ShortName: name, Purpose: purpose,
		NavigationGroup: "基础控件", NavigationModule: "按钮", Category: "基础与动作",
		Doc: "docs/buttons.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.buttonSections(id) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.buttonSections(id) },
	}
}

func (s *State) buttonSpecimen(id, title, description, snippet string, preview func(*ui.Context, *buttonExample), settings bool) documentSection {
	return documentSection{ID: id, Title: title, Body: func(c *ui.Context, width float32) {
		d := buttonExampleState(&s.ButtonFamily.Examples, id)
		if !s.Browser.ModuleStageOnly {
			ui.Text(c, description).FontSize(mila.FontBody).TextColor(mila.Colors(s.Dark).Secondary).LineHeight(1.6)
		}
		o := documentExampleOptions{ID: id, Label: title, Code: snippet, Preview: func() {
			mila.ActionGroup(c).Gap(12).Children(func() { preview(c, d) })
		}}
		if settings {
			o.Settings = func() {
				ui.Row(c).Wrap().Gap(16).Children(func() {
					mila.Checkbox(c, &d.Disabled, mila.CheckboxOptions{Label: galleryText(c.Locale(), "buttonSpecimen01")})
					mila.Checkbox(c, &d.Reduced, mila.CheckboxOptions{Label: galleryText(c.Locale(), "buttonSpecimen02")})
				})
			}
		}
		if d.Last != "" {
			o.Feedback = func() {
				ui.Text(c, galleryText(c.Locale(), d.Last, d.LastArgs)).FontSize(mila.FontBody).LineHeight(1.5)
			}
		}
		s.documentExample(c, o)
	}}
}

func buttonStyle(d *buttonExample) mila.ButtonStyle {
	return mila.ButtonStyle{Disabled: d.Disabled, ReduceMotion: d.Reduced}
}

func (s *State) buttonSections(kind string) []documentSection {
	if isActionButton(kind) {
		return s.actionButtonSections(kind)
	}
	if slices.Contains(holdButtonIDs, kind) {
		return s.holdButtonSections(kind)
	}
	spec := s.buttonSpecimen
	var sections []documentSection
	switch kind {
	case "button":
		sections = []documentSection{
			spec("button-faces", galleryText(s.locale, "buttonSections01"), galleryText(s.locale, "buttonSections02"), buttonCode("faces"), renderButtonFaces, true),
			spec("button-sizes", galleryText(s.locale, "buttonSections03"), galleryText(s.locale, "buttonSections04"), buttonCode("sizes"), renderButtonSizes, false),
			spec("button-disabled", galleryText(s.locale, "buttonSections05"), galleryText(s.locale, "buttonSections06"), buttonCode("disabled"), func(c *ui.Context, d *buttonExample) {
				mila.Button(c, galleryText(c.Locale(), "buttonSections07"), mila.ButtonOptions{Style: mila.ButtonStyle{Disabled: true}})
			}, false),
		}
	case "button-icon-text":
		sections = []documentSection{
			spec("button-leading", galleryText(s.locale, "buttonSections08"), galleryText(s.locale, "buttonSections09"), buttonCode("leading"), func(c *ui.Context, d *buttonExample) {
				mila.Button(c, galleryText(c.Locale(), "buttonSections10"), mila.ButtonOptions{Style: buttonStyle(d), Icon: icons.Plus()}).OnClick(func() { d.Last, d.LastArgs = "buttonSections11", nil })
			}, true),
			spec("button-trailing", galleryText(s.locale, "buttonSections12"), galleryText(s.locale, "buttonSections13"), buttonCode("trailing"), func(c *ui.Context, d *buttonExample) {
				mila.Button(c, galleryText(c.Locale(), "buttonSections14"), mila.ButtonOptions{Style: buttonStyle(d), EndIcon: icons.ArrowRight()}).OnClick(func() { d.Last, d.LastArgs = "buttonSections15", nil })
			}, true),
		}
	case "button-icon":
		sections = []documentSection{
			spec("button-icon-actions", galleryText(s.locale, "buttonSections16"), galleryText(s.locale, "buttonSections17"), buttonCode("icon"), func(c *ui.Context, d *buttonExample) {
				for i, item := range []struct {
					label string
					icon  *ui.SVG
				}{{galleryText(c.Locale(), "buttonSections18"), icons.Copy()}, {galleryText(c.Locale(), "buttonSections19"), icons.RefreshCw()}, {galleryText(c.Locale(), "buttonSections20"), icons.Undo2()}, {galleryText(c.Locale(), "buttonSections21"), icons.Redo2()}, {galleryText(c.Locale(), "buttonSections22"), icons.Trash()}} {
					c.Key(i)
					style := buttonStyle(d)
					style.Variant = mila.Quiet
					if i == 4 {
						style.Variant = mila.Danger
					}
					mila.IconButton(c, item.label, item.icon, style).OnClick(func() {
						d.Last, d.LastArgs = "buttonSections24", map[string]any{"action": item.label}
					})
				}
			}, true),
		}
	case "button-toggle":
		sections = []documentSection{
			spec("button-fast", galleryText(s.locale, "buttonSections26"), galleryText(s.locale, "buttonSections27"), buttonCode("toggle"), func(c *ui.Context, d *buttonExample) {
				mila.ToggleButton(c, &d.On, "Fast", mila.ButtonOptions{Style: buttonStyle(d), Icon: icons.Zap()})
			}, true),
			spec("button-star", galleryText(s.locale, "buttonSections28"), galleryText(s.locale, "buttonSections29"), buttonCode("star"), func(c *ui.Context, d *buttonExample) {
				style := buttonStyle(d)
				style.IconOnly = true
				mila.ToggleButton(c, &d.On, galleryText(c.Locale(), "buttonSections30"), mila.ButtonOptions{Style: style, Icon: icons.Star()})
			}, true),
		}
	case "button-mode":
		sections = []documentSection{
			spec("button-plan-build", galleryText(s.locale, "buttonSections31"), galleryText(s.locale, "buttonSections32"), buttonCode("mode"), func(c *ui.Context, d *buttonExample) {
				mila.ModeButton(c, &d.Build, mila.ButtonMode{Label: "Plan", Icon: icons.Lightbulb(), Variant: mila.Neutral}, mila.ButtonMode{Label: "Build", Icon: icons.Wrench(), Variant: mila.Primary}, buttonStyle(d))
			}, true),
		}
	case "button-menu":
		sections = []documentSection{
			spec("button-menu-text", galleryText(s.locale, "buttonSections33"), galleryText(s.locale, "buttonSections34"), buttonCode("menu"), func(c *ui.Context, d *buttonExample) {
				menu := mila.MenuButton(c, &d.Open, galleryText(c.Locale(), "buttonSections35"), mila.ButtonOptions{Style: buttonStyle(d)})
				s.buttonMenu(c, menu, d)
			}, true),
			spec("button-menu-icon", galleryText(s.locale, "buttonSections36"), galleryText(s.locale, "buttonSections37"), buttonCode("icon-menu"), func(c *ui.Context, d *buttonExample) {
				style := buttonStyle(d)
				style.IconOnly = true
				menu := mila.MenuButton(c, &d.Open, galleryText(c.Locale(), "buttonSections38"), mila.ButtonOptions{Style: style, Icon: icons.Ellipsis()})
				s.buttonMenu(c, menu, d)
			}, true),
		}
	case "button-split":
		sections = []documentSection{
			spec("button-split-actions", galleryText(s.locale, "buttonSections39"), galleryText(s.locale, "buttonSections40"), buttonCode("split"), func(c *ui.Context, d *buttonExample) {
				action, menu := mila.SplitButton(c, &d.Open, galleryText(c.Locale(), "buttonSections41"), galleryText(c.Locale(), "buttonSections42"), mila.ButtonOptions{Style: buttonStyle(d), Icon: icons.Download()})
				action.OnClick(func() { d.Last, d.LastArgs = "buttonSections43", nil })
				menu.Popup(func(panel ui.Element) {
					mila.StyleMenuPanel(c, panel, s.Appearance)
					for i, label := range []string{galleryText(c.Locale(), "buttonSections44"), galleryText(c.Locale(), "buttonSections45")} {
						c.Key(i)
						mila.StyleMenuItem(c, menu.Item()).Label(label).Children(func() { ui.Text(c, label) }).OnClick(func() {
							d.Last, d.LastArgs = "buttonSections46", map[string]any{"action": label}
						})
					}
				})
			}, true),
		}
	case "button-loading":
		sections = []documentSection{
			s.loadingSpec("button-loading-text", galleryText(s.locale, "buttonSections48"), galleryText(s.locale, "buttonSections49"), "loading-text", nil, false),
			s.loadingSpec("button-loading-replace", galleryText(s.locale, "buttonSections50"), galleryText(s.locale, "buttonSections51"), "loading-replace", icons.Download(), false),
			s.loadingSpec("button-loading-icon", galleryText(s.locale, "buttonSections52"), galleryText(s.locale, "buttonSections53"), "loading-icon", icons.RefreshCw(), true),
		}
	case "button-motion":
		sections = []documentSection{
			spec("button-motion-icon", galleryText(s.locale, "buttonSections54"), galleryText(s.locale, "buttonSections55"), buttonCode("motion"), func(c *ui.Context, d *buttonExample) {
				mila.Button(c, galleryText(c.Locale(), "buttonSections56"), mila.ButtonOptions{Style: buttonStyle(d), Icon: icons.RefreshCw(), IconAngle: d.Angle}).OnClick(func() { d.Angle += 360 })
			}, true),
			spec("button-motion-toggle", galleryText(s.locale, "buttonSections57"), galleryText(s.locale, "buttonSections58"), buttonCode("motion-toggle"), func(c *ui.Context, d *buttonExample) {
				angle := float32(0)
				if d.On {
					angle = 180
				}
				mila.ToggleButton(c, &d.On, galleryText(c.Locale(), "buttonSections59"), mila.ButtonOptions{Style: buttonStyle(d), Icon: icons.ChevronDown(), IconAngle: angle})
			}, true),
		}
	}
	sections = append(sections, documentSection{ID: "contract", Title: galleryText(s.locale, "buttonSections60"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, buttonContract(kind, c.Locale())).FontSize(mila.FontBody).LineHeight(1.7)
	}})
	sections = append(sections, documentSection{ID: "api", Title: "API", Body: func(c *ui.Context, width float32) {
		for _, row := range buttonAPI(kind, c.Locale()) {
			ui.Column(c).FillWidth().Gap(6).Padding(12, 0).BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border.Alpha(.4)).Children(func() {
				ui.Text(c, row[0]).Font("monospace").FontSize(13).Selectable()
				ui.Text(c, row[1]).FontSize(mila.FontBody).LineHeight(1.6).TextColor(mila.Colors(s.Dark).Secondary)
			})
		}
	}})
	return sections
}

func buttonAPI(kind string, lang ...string) [][2]string {
	language := exampleLocale(lang)
	common := [][2]string{{"ButtonStyle", galleryText(language, "buttonAPI01")}, {"ButtonOptions", galleryText(language, "buttonAPI02")}}
	var specific [][2]string
	switch kind {
	case "button-toggle":
		specific = [][2]string{{"ToggleButton(c, on, label, options) → ui.Element", galleryText(language, "buttonAPI03")}}
	case "button-mode":
		specific = [][2]string{{"ModeButton(c, second, first, alternate, style) → ui.Element", galleryText(language, "buttonAPI04")}}
	case "button-menu":
		specific = [][2]string{{"MenuButton(c, open, label, options) → ui.MenuParts", galleryText(language, "buttonAPI05")}}
	case "button-split":
		specific = [][2]string{{"SplitButton(c, open, label, menuLabel, options) → (ui.Element, ui.MenuParts)", galleryText(language, "buttonAPI06")}}
	case "button-loading":
		specific = [][2]string{{"LoadingButton(c, label, options) → ui.Element", galleryText(language, "buttonAPI07")}}
	case "button-icon":
		specific = [][2]string{{"IconButton(c, label, icon, style) → ui.Element", galleryText(language, "buttonAPI08")}}
	default:
		specific = [][2]string{{"Button(c, label, options) → ui.Element", galleryText(language, "buttonAPI09")}}
	}
	return append(specific, common...)
}

func renderButtonFaces(c *ui.Context, d *buttonExample) {
	for i, item := range []struct {
		label   string
		variant mila.Variant
	}{{galleryText(c.Locale(), "renderButtonFaces01"), mila.Primary}, {galleryText(c.Locale(), "renderButtonFaces02"), mila.Neutral}, {galleryText(c.Locale(), "renderButtonFaces03"), mila.Quiet}, {galleryText(c.Locale(), "renderButtonFaces04"), mila.Danger}} {
		c.Key(i)
		style := buttonStyle(d)
		style.Variant = item.variant
		mila.Button(c, item.label, mila.ButtonOptions{Style: style}).OnClick(func() {
			d.Last, d.LastArgs = "renderButtonFaces05", map[string]any{"action": item.label}
		})
	}
}

func renderButtonSizes(c *ui.Context, d *buttonExample) {
	for i, item := range []struct {
		label string
		size  mila.Size
	}{{galleryText(c.Locale(), "renderButtonSizes01"), mila.Small}, {galleryText(c.Locale(), "renderButtonSizes02"), mila.Medium}, {galleryText(c.Locale(), "renderButtonSizes03"), mila.Large}} {
		c.Key(i)
		mila.Button(c, item.label, mila.ButtonOptions{Style: mila.ButtonStyle{Size: item.size}}).OnClick(func() {
			d.Last, d.LastArgs = "renderButtonSizes04", map[string]any{"action": item.label}
		})
	}
}

func (s *State) buttonMenu(c *ui.Context, menu ui.MenuParts, d *buttonExample) {
	menu.Popup(func(panel ui.Element) {
		mila.StyleMenuPanel(c, panel, s.Appearance)
		for i, label := range []string{galleryText(c.Locale(), "buttonMenu01"), galleryText(c.Locale(), "buttonMenu02"), galleryText(c.Locale(), "buttonMenu03")} {
			c.Key(i)
			mila.StyleMenuItem(c, menu.Item()).Label(label).Children(func() { ui.Text(c, label) }).OnClick(func() {
				d.Last, d.LastArgs = "buttonMenu04", map[string]any{"action": label}
			})
		}
	})
}

func (s *State) loadingSpec(id, title, description, codeID string, icon *ui.SVG, iconOnly bool) documentSection {
	return documentSection{ID: id, Title: title, Body: func(c *ui.Context, width float32) {
		d := buttonExampleState(&s.ButtonFamily.Examples, id)
		if !s.Browser.ModuleStageOnly {
			ui.Text(c, description).FontSize(mila.FontBody).TextColor(mila.Colors(s.Dark).Secondary).LineHeight(1.6)
		}
		s.documentExample(c, documentExampleOptions{ID: id, Label: title, Code: buttonCode(codeID), Preview: func() {
			style := buttonStyle(d)
			style.Busy = d.Busy
			style.Variant = mila.Primary
			style.IconOnly = iconOnly
			button := mila.LoadingButton(c, galleryText(c.Locale(), "loadingSpec01"), mila.ButtonOptions{Style: style, Icon: icon}).AlignSelf(ui.Start)
			if iconOnly {
				button.Tooltip(galleryText(c.Locale(), "loadingSpec02"))
			}
			button.OnClick(func() { d.Busy = true })
		}, Settings: func() {
			ui.Row(c).Wrap().Gap(16).Children(func() {
				mila.Checkbox(c, &d.Busy, mila.CheckboxOptions{Label: galleryText(c.Locale(), "loadingSpec03")})
				mila.Checkbox(c, &d.Reduced, mila.CheckboxOptions{Label: galleryText(c.Locale(), "loadingSpec04")})
			})
		}})
	}}
}

func buttonContract(kind string, lang ...string) string {
	language := exampleLocale(lang)
	switch kind {
	case "button-toggle":
		return galleryText(language, "buttonContract01")
	case "button-mode":
		return galleryText(language, "buttonContract02")
	case "button-menu", "button-split":
		return galleryText(language, "buttonContract03")
	case "button-loading":
		return galleryText(language, "buttonContract04")
	case "button-motion":
		return galleryText(language, "buttonContract05")
	default:
		return galleryText(language, "buttonContract06")
	}
}
