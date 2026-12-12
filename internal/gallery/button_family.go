package gallery

import (
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	uibutton "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	uimenu "github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type buttonExample struct {
	On, Build, Open, Disabled, Reduced *ui.Signal[bool]
	Loading                            loadingButtonDemo
	Confirmed, HoldLong                *ui.Signal[bool]
	actionSource                       exampleCodeCache[actionCodeKey]
	holdSource                         exampleCodeCache[holdCodeKey]
	loadingSource                      exampleCodeCache[loadingCodeKey]
	undoSource                         exampleCodeCache[undoCodeKey]
	Undo                               uibutton.UndoButtonState
	UndoTicket                         uint64
	UndoAt                             *ui.Signal[time.Time]
	UndoFast, UndoFail                 *ui.Signal[bool]
	Angle                              *ui.Signal[float32]
	Last                               *ui.Signal[string]
	LastActionKey                      *ui.Signal[string]
}

func newButtonExample() *buttonExample {
	return &buttonExample{
		On: ui.NewSignal(false), Build: ui.NewSignal(false), Open: ui.NewSignal(false),
		Disabled: ui.NewSignal(false), Reduced: ui.NewSignal(false),
		Confirmed: ui.NewSignal(false), HoldLong: ui.NewSignal(false),
		Loading: loadingButtonDemo{Due: ui.NewSignal(time.Time{}), Done: ui.NewSignal(false)},
		UndoAt:  ui.NewSignal(time.Time{}), UndoFast: ui.NewSignal(false), UndoFail: ui.NewSignal(false),
		Angle: ui.NewSignal(float32(0)), Last: ui.NewSignal(""), LastActionKey: ui.NewSignal(""),
	}
}

func (d *buttonExample) report(message, action string) {
	d.LastActionKey.Set(action)
	d.Last.Set(message)
}

type buttonFamilyDemo struct {
	Examples, Modules, Previews map[string]*buttonExample
	loadingCode                 exampleCodeCache[loadingButtonDocumentCode]
}

func (s *State) buttonExample(id string) *buttonExample {
	if s.Browser.ModuleStageOnly {
		return buttonExampleState(&s.ButtonFamily.Modules, id)
	}
	return buttonExampleState(&s.ButtonFamily.Examples, id)
}

func buttonExampleState(states *map[string]*buttonExample, id string) *buttonExample {
	if *states == nil {
		*states = make(map[string]*buttonExample)
	}
	if (*states)[id] == nil {
		(*states)[id] = newButtonExample()
	}
	return (*states)[id]
}

func buttonCatalogEntry(index int, id, name, purpose string) CatalogEntry {
	return CatalogEntry{Index: index, ID: id, Name: name, ShortName: name, Purpose: purpose,
		NavigationGroup: "基础控件", NavigationModule: "按钮", Category: "基础与动作",
		Topic:      "button",
		Guide:      "button",
		sourceFile: "button_family.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.buttonDetail(id), d.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.buttonDetail(id) },
	}
}

func (s *State) buttonSpecimenStage(id, title string, preview func(*buttonExample), settings bool) documentStage {
	d := s.buttonExample(id)
	stage := documentStage{
		ID:    id,
		Title: title,
		Preview: func(_ float32) {
			uibutton.ActionGroup().Style(style.Gap(12)).Children(func() { preview(d) })
		},
	}
	if settings {
		stage.Settings = func() {
			c := ui.Current()
			ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
				checkbox.Checkbox(d.Disabled, checkbox.Options{Label: galleryText(c.Locale(), "buttonSpecimen01")})
				checkbox.Checkbox(d.Reduced, checkbox.Options{Label: galleryText(c.Locale(), "buttonSpecimen02")})
			})
		}
	}
	stage.Feedback = d.feedback
	return stage
}

func (d *buttonExample) feedback() {
	c := ui.Current()
	ui.Show(func() bool { return d.Last.Get() != "" }, func() {
		ui.Text(func() string {
			var args map[string]any
			if key := d.LastActionKey.Get(); key != "" {
				args = map[string]any{"action": galleryText(c.Locale(), key)}
			}
			return galleryText(c.Locale(), d.Last.Get(), args)
		}).Role(ui.RoleStatus).Style(buttonBodySize(), style.LineHeight(1.5))
	})
}

func buttonBodySize() style.Attr {
	tok := theme.TokensOf()
	return style.FontSize(func() float32 { return tok.Get().Typography.Body })
}

func buttonCaptionSize() style.Attr {
	tok := theme.TokensOf()
	return style.FontSize(func() float32 { return tok.Get().Typography.Caption })
}

func buttonSecondaryInk() style.Attr {
	tok := theme.TokensOf()
	return style.TextColor(func() style.Color { return tok.Get().Text.Secondary })
}

func buttonStyle(d *buttonExample) uibutton.Style {
	return uibutton.Style{DisabledFunc: d.Disabled.Get, ReduceMotionFunc: d.Reduced.Get}
}

func (s *State) buttonDetail(kind string) documentDetail {
	if isUndoButton(kind) {
		return s.undoButtonDetail(kind)
	}
	if isActionButton(kind) {
		return s.actionButtonDetail(kind)
	}
	if slices.Contains(holdButtonIDs, kind) {
		return s.holdButtonDetail(kind)
	}
	spec := s.buttonSpecimenStage
	locale := s.locale
	switch kind {
	case "button":
		faces := s.buttonExample("button-faces")
		return documentDetail{
			Stages: []documentStage{
				spec("button-faces", galleryText(s.locale, "buttonSections01"), renderButtonFaces, true),
				spec("button-sizes", galleryText(s.locale, "buttonSections03"), renderButtonSizes, false),
				spec("button-disabled", galleryText(s.locale, "buttonSections05"), func(d *buttonExample) {
					c := ui.Current()
					uibutton.Button(galleryText(c.Locale(), "buttonSections07"), uibutton.Options{Style: uibutton.Style{Disabled: true}})
				}, false),
			},
			BuildCode: func() string {
				return strings.Join([]string{
					"// Variants\n" + faces.configuredButtonCode("faces", locale),
					"// Sizes\n" + buttonCode("sizes", locale),
					"// Disabled\n" + buttonCode("disabled", locale),
				}, "\n\n")
			},
		}
	case "button-icon-text":
		leading := s.buttonExample("button-leading")
		trailing := s.buttonExample("button-trailing")
		return documentDetail{
			Stages: []documentStage{
				spec("button-leading", galleryText(s.locale, "buttonSections08"), func(d *buttonExample) {
					c := ui.Current()
					uibutton.Button(galleryText(c.Locale(), "buttonSections10"), uibutton.Options{Style: buttonStyle(d), Icon: icons.Plus()}).OnClick(func() { d.Last.Set("buttonSections11") })
				}, true),
				spec("button-trailing", galleryText(s.locale, "buttonSections12"), func(d *buttonExample) {
					c := ui.Current()
					uibutton.Button(galleryText(c.Locale(), "buttonSections14"), uibutton.Options{Style: buttonStyle(d), EndIcon: icons.ArrowRight()}).OnClick(func() { d.Last.Set("buttonSections15") })
				}, true),
			},
			BuildCode: func() string {
				return "// Leading icon\n" + leading.configuredButtonCode("leading", locale) + "\n\n// Trailing icon\n" + trailing.configuredButtonCode("trailing", locale)
			},
		}
	case "button-icon":
		return s.iconButtonDetail()
	case "button-toggle":
		fast := s.buttonExample("button-fast")
		star := s.buttonExample("button-star")
		return documentDetail{
			Stages: []documentStage{
				spec("button-fast", galleryText(s.locale, "buttonSections26"), func(d *buttonExample) {
					uibutton.ToggleButton(d.On, "Fast", uibutton.Options{Style: buttonStyle(d), Icon: icons.Zap()})
				}, true),
				spec("button-star", galleryText(s.locale, "buttonSections28"), func(d *buttonExample) {
					c := ui.Current()
					style := buttonStyle(d)
					style.IconOnly = true
					uibutton.ToggleButton(d.On, galleryText(c.Locale(), "buttonSections30"), uibutton.Options{Style: style, Icon: icons.Star()})
				}, true),
			},
			BuildCode: func() string {
				return "// Text and icon toggle\n" + fast.configuredButtonCode("toggle", locale) + "\n\n// Icon-only toggle\n" + star.configuredButtonCode("star", locale)
			},
		}
	case "button-mode":
		mode := s.buttonExample("button-plan-build")
		return documentDetail{
			Stages: []documentStage{
				spec("button-plan-build", galleryText(s.locale, "buttonSections31"), func(d *buttonExample) {
					uibutton.ModeButton(d.Build, uibutton.ButtonMode{Label: "Plan", Icon: icons.Lightbulb(), Variant: uibutton.Neutral}, uibutton.ButtonMode{Label: "Build", Icon: icons.Wrench(), Variant: uibutton.Primary}, buttonStyle(d))
				}, true),
			},
			BuildCode: func() string { return mode.configuredButtonCode("mode", locale) },
		}
	case "button-menu":
		text := s.buttonExample("button-menu-text")
		icon := s.buttonExample("button-menu-icon")

		return documentDetail{
			Stages: []documentStage{
				spec("button-menu-text", galleryText(s.locale, "buttonSections33"), func(d *buttonExample) {
					c := ui.Current()
					menu := uibutton.MenuButton(d.Open, galleryText(c.Locale(), "buttonSections35"), uibutton.Options{Style: buttonStyle(d)})
					s.buttonMenu(menu, d)
				}, true),
				spec("button-menu-icon", galleryText(s.locale, "buttonSections36"), func(d *buttonExample) {
					c := ui.Current()
					style := buttonStyle(d)
					style.IconOnly = true
					menu := uibutton.MenuButton(d.Open, galleryText(c.Locale(), "buttonSections38"), uibutton.Options{Style: style, Icon: icons.Ellipsis()})
					s.buttonMenu(menu, d)
				}, true),
			},
			BuildCode: func() string {
				return "// Text menu button\n{\n" + text.configuredButtonCode("menu", locale) + "\n}\n\n// Icon-only menu button\n{\n" + icon.configuredButtonCode("icon-menu", locale) + "\n}"
			},
		}
	case "button-split":
		split := s.buttonExample("button-split-actions")
		return documentDetail{
			Stages: []documentStage{
				spec("button-split-actions", galleryText(s.locale, "buttonSections39"), func(d *buttonExample) {
					c := ui.Current()
					action, menu := uibutton.SplitButton(d.Open, galleryText(c.Locale(), "buttonSections41"), galleryText(c.Locale(), "buttonSections42"), uibutton.Options{Style: buttonStyle(d), Icon: icons.Download()})
					action.OnClick(func() { d.report("buttonSections43", "") })
					menu.Popup(func(panel ui.Element) {
						uimenu.StyleMenuPanel(panel)
						for _, key := range []string{"buttonSections44", "buttonSections45"} {
							label := galleryText(c.Locale(), key)
							uimenu.StyleMenuItem(menu.Item()).Label(label).Children(func() { ui.Text(label) }).OnClick(func() {
								d.report("buttonSections46", key)
							})
						}
					}, ui.Placement{Side: ui.SideBottom, Align: style.End})
				}, true),
			},
			BuildCode: func() string { return split.configuredButtonCode("split", locale) },
		}
	case "button-loading":
		dText := s.buttonExample("button-loading-text")
		dReplace := s.buttonExample("button-loading-replace")
		dIcon := s.buttonExample("button-loading-icon")
		return documentDetail{
			Stages: []documentStage{
				s.loadingStage("button-loading-text", galleryText(locale, "buttonSections48"), nil, false),
				s.loadingStage("button-loading-replace", galleryText(locale, "buttonSections50"), icons.Download(), false),
				s.loadingStage("button-loading-icon", galleryText(locale, "buttonSections52"), icons.RefreshCw(), true),
			},
			BuildCode: func() string {
				code := loadingButtonDocumentCode{language: locale,
					text: dText.loadingSettings(), replace: dReplace.loadingSettings(), icon: dIcon.loadingSettings()}
				return s.ButtonFamily.loadingCode.get(code, code.build)
			},
		}
	case "button-motion":
		spin := s.buttonExample("button-motion-icon")
		toggle := s.buttonExample("button-motion-toggle")

		return documentDetail{
			Stages: []documentStage{
				spec("button-motion-icon", galleryText(s.locale, "buttonSections54"), func(d *buttonExample) {
					c := ui.Current()
					uibutton.Button(galleryText(c.Locale(), "buttonSections56"), uibutton.Options{Style: buttonStyle(d), Icon: icons.RefreshCw(), IconAngleFunc: d.Angle.Get}).OnClick(func() { d.Angle.Set(d.Angle.Peek() + 360) })
				}, true),
				spec("button-motion-toggle", galleryText(s.locale, "buttonSections57"), func(d *buttonExample) {
					c := ui.Current()
					angle := func() float32 {
						if d.On.Get() {
							return 180
						}
						return 0
					}
					uibutton.ToggleButton(d.On, galleryText(c.Locale(), "buttonSections59"), uibutton.Options{Style: buttonStyle(d), Icon: icons.ChevronDown(), IconAngleFunc: angle})
				}, true),
			},
			BuildCode: func() string {
				return "// Spin on click\n" + spin.configuredButtonCode("motion", locale) + "\n\n// Rotate on toggle\n" + toggle.configuredButtonCode("motion-toggle", locale)
			},
		}
	}
	return documentDetail{}
}

func renderButtonFaces(d *buttonExample) {
	c := ui.Current()
	for _, item := range []struct {
		labelKey string
		variant  uibutton.Variant
	}{
		{"renderButtonFaces01", uibutton.Primary},
		{"renderButtonFaces02", uibutton.Neutral},
		{"renderButtonFaces03", uibutton.Quiet},
		{"renderButtonFaces04", uibutton.Danger},
	} {
		style := buttonStyle(d)
		style.Variant = item.variant
		uibutton.Button(galleryText(c.Locale(), item.labelKey), uibutton.Options{Style: style}).OnClick(func() {
			d.report("renderButtonFaces05", item.labelKey)
		})
	}
}

func renderButtonSizes(d *buttonExample) {
	c := ui.Current()
	for _, item := range []struct {
		labelKey string
		size     uibutton.Size
	}{
		{"renderButtonSizes01", uibutton.Small},
		{"renderButtonSizes02", uibutton.Medium},
		{"renderButtonSizes03", uibutton.Large},
	} {
		uibutton.Button(galleryText(c.Locale(), item.labelKey), uibutton.Options{Style: uibutton.Style{Size: item.size}}).OnClick(func() {
			d.report("renderButtonSizes04", item.labelKey)
		})
	}
}

func (s *State) buttonMenu(menu *ui.MenuParts, d *buttonExample) {
	c := ui.Current()
	menu.Popup(func(panel ui.Element) {
		uimenu.StyleMenuPanel(panel)
		for _, key := range []string{"buttonMenu01", "buttonMenu02", "buttonMenu03"} {
			label := galleryText(c.Locale(), key)
			uimenu.StyleMenuItem(menu.Item()).Label(label).Children(func() { ui.Text(label) }).OnClick(func() {
				d.report("buttonMenu04", key)
			})
		}
	})
}

func (s *State) loadingStage(id, title string, icon *ui.SVG, iconOnly bool) documentStage {
	d := s.buttonExample(id)
	return documentStage{
		ID:    id,
		Title: title,
		Preview: func(_ float32) {
			renderLoadingButton(d, icon, iconOnly)
		},
		Settings: func() {
			c := ui.Current()
			ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
				checkbox.Checkbox(d.Disabled, checkbox.Options{Label: galleryText(c.Locale(), "buttonSpecimen01")})
				checkbox.Checkbox(d.Reduced, checkbox.Options{Label: galleryText(c.Locale(), "loadingSpec04")})
			})
		},
	}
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
