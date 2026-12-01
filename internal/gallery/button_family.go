package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	uibutton "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	uimenu "github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type buttonExample struct {
	On, Build, Open, Disabled, Reduced bool
	Loading                            loadingButtonDemo
	Confirmed, HoldLong                bool
	actionSource                       exampleCodeCache[actionCodeKey]
	holdSource                         exampleCodeCache[holdCodeKey]
	loadingSource                      exampleCodeCache[loadingCodeKey]
	undoSource                         exampleCodeCache[undoCodeKey]
	Undo                               uibutton.UndoButtonState
	UndoTicket                         uint64
	UndoAt                             time.Time
	UndoFast, UndoFail                 bool
	Angle                              float32
	Last                               string
	LastActionKey                      string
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
		Topic:      "button",
		Guide:      "button",
		sourceFile: "button_family.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.buttonDetail(id), d.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.buttonDetail(id) },
	}
}

func (s *State) buttonSpecimenStage(id, title string, preview func(*ui.Context, *buttonExample), settings bool) documentStage {
	d := buttonExampleState(&s.ButtonFamily.Examples, id)
	stage := documentStage{
		ID:    id,
		Title: title,
		Preview: func(c *ui.Context, _ float32) {
			uibutton.ActionGroup(c).Gap(12).Children(func() { preview(c, d) })
		},
	}
	if settings {
		stage.Settings = func(c *ui.Context) {
			ui.Row(c).Wrap().Gap(16).Children(func() {
				checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: galleryText(c.Locale(), "buttonSpecimen01")})
				checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: galleryText(c.Locale(), "buttonSpecimen02")})
			})
		}
	}
	if d.Last != "" {
		stage.Feedback = func(c *ui.Context) {
			var args map[string]any
			if d.LastActionKey != "" {
				args = map[string]any{"action": galleryText(c.Locale(), d.LastActionKey)}
			}
			ui.Text(c, galleryText(c.Locale(), d.Last, args)).Role(ui.RoleStatus).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.5)
		}
	}
	return stage
}

func buttonStyle(d *buttonExample) uibutton.Style {
	return uibutton.Style{Disabled: d.Disabled, ReduceMotion: d.Reduced}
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
	switch kind {
	case "button":
		return documentDetail{
			Stages: []documentStage{
				spec("button-faces", galleryText(s.locale, "buttonSections01"), renderButtonFaces, true),
				spec("button-sizes", galleryText(s.locale, "buttonSections03"), renderButtonSizes, false),
				spec("button-disabled", galleryText(s.locale, "buttonSections05"), func(c *ui.Context, d *buttonExample) {
					uibutton.Button(c, galleryText(c.Locale(), "buttonSections07"), uibutton.Options{Style: uibutton.Style{Disabled: true}})
				}, false),
			},
			Code: strings.Join([]string{
				"// Variants\n" + buttonCode("faces", s.locale),
				"// Sizes\n" + buttonCode("sizes", s.locale),
				"// Disabled\n" + buttonCode("disabled", s.locale),
			}, "\n\n"),
		}
	case "button-icon-text":
		return documentDetail{
			Stages: []documentStage{
				spec("button-leading", galleryText(s.locale, "buttonSections08"), func(c *ui.Context, d *buttonExample) {
					uibutton.Button(c, galleryText(c.Locale(), "buttonSections10"), uibutton.Options{Style: buttonStyle(d), Icon: icons.Plus()}).OnClick(func() { d.Last = "buttonSections11" })
				}, true),
				spec("button-trailing", galleryText(s.locale, "buttonSections12"), func(c *ui.Context, d *buttonExample) {
					uibutton.Button(c, galleryText(c.Locale(), "buttonSections14"), uibutton.Options{Style: buttonStyle(d), EndIcon: icons.ArrowRight()}).OnClick(func() { d.Last = "buttonSections15" })
				}, true),
			},
			Code: "// Leading icon\n" + buttonCode("leading", s.locale) + "\n\n// Trailing icon\n" + buttonCode("trailing", s.locale),
		}
	case "button-icon":
		return s.iconButtonDetail()
	case "button-toggle":
		return documentDetail{
			Stages: []documentStage{
				spec("button-fast", galleryText(s.locale, "buttonSections26"), func(c *ui.Context, d *buttonExample) {
					uibutton.ToggleButton(c, &d.On, "Fast", uibutton.Options{Style: buttonStyle(d), Icon: icons.Zap()})
				}, true),
				spec("button-star", galleryText(s.locale, "buttonSections28"), func(c *ui.Context, d *buttonExample) {
					style := buttonStyle(d)
					style.IconOnly = true
					uibutton.ToggleButton(c, &d.On, galleryText(c.Locale(), "buttonSections30"), uibutton.Options{Style: style, Icon: icons.Star()})
				}, true),
			},
			Code: "// Text and icon toggle\n" + buttonCode("toggle", s.locale) + "\n\n// Icon-only toggle\n" + buttonCode("star", s.locale),
		}
	case "button-mode":
		return documentDetail{
			Stages: []documentStage{
				spec("button-plan-build", galleryText(s.locale, "buttonSections31"), func(c *ui.Context, d *buttonExample) {
					uibutton.ModeButton(c, &d.Build, uibutton.ButtonMode{Label: "Plan", Icon: icons.Lightbulb(), Variant: uibutton.Neutral}, uibutton.ButtonMode{Label: "Build", Icon: icons.Wrench(), Variant: uibutton.Primary}, buttonStyle(d))
				}, true),
			},
			Code: buttonCode("mode", s.locale),
		}
	case "button-menu":
		iconMenuCode := strings.ReplaceAll(buttonCode("icon-menu", s.locale), "parts", "iconParts")
		iconMenuCode = strings.ReplaceAll(iconMenuCode, "menuOpen", "iconMenuOpen")
		iconMenuCode = strings.ReplaceAll(iconMenuCode, `"object-actions"`, `"more-actions"`)
		return documentDetail{
			Stages: []documentStage{
				spec("button-menu-text", galleryText(s.locale, "buttonSections33"), func(c *ui.Context, d *buttonExample) {
					menu := uibutton.MenuButton(c, &d.Open, galleryText(c.Locale(), "buttonSections35"), uibutton.Options{Style: buttonStyle(d)})
					s.buttonMenu(c, menu, d)
				}, true),
				spec("button-menu-icon", galleryText(s.locale, "buttonSections36"), func(c *ui.Context, d *buttonExample) {
					style := buttonStyle(d)
					style.IconOnly = true
					menu := uibutton.MenuButton(c, &d.Open, galleryText(c.Locale(), "buttonSections38"), uibutton.Options{Style: style, Icon: icons.Ellipsis()})
					s.buttonMenu(c, menu, d)
				}, true),
			},
			Code: "// Text menu button\n" + buttonCode("menu", s.locale) + "\n\n// Icon-only menu button\n" + iconMenuCode,
		}
	case "button-split":
		return documentDetail{
			Stages: []documentStage{
				spec("button-split-actions", galleryText(s.locale, "buttonSections39"), func(c *ui.Context, d *buttonExample) {
					action, menu := uibutton.SplitButton(c, &d.Open, galleryText(c.Locale(), "buttonSections41"), galleryText(c.Locale(), "buttonSections42"), uibutton.Options{Style: buttonStyle(d), Icon: icons.Download()})
					action.OnClick(func() { d.Last, d.LastActionKey = "buttonSections43", "" })
					menu.Popup(func(panel ui.Element) {
						uimenu.StyleMenuPanel(c, panel).AttachTo(menu.Trigger, ui.AnchorBottomEnd, ui.AnchorTopEnd)
						for i, key := range []string{"buttonSections44", "buttonSections45"} {
							label := galleryText(c.Locale(), key)
							c.Key(i)
							uimenu.StyleMenuItem(c, menu.Item()).Label(label).Children(func() { ui.Text(c, label) }).OnClick(func() {
								d.Last, d.LastActionKey = "buttonSections46", key
							})
						}
					})
				}, true),
			},
			Code: buttonCode("split", s.locale),
		}
	case "button-loading":
		dText := buttonExampleState(&s.ButtonFamily.Examples, "button-loading-text")
		dReplace := buttonExampleState(&s.ButtonFamily.Examples, "button-loading-replace")
		dIcon := buttonExampleState(&s.ButtonFamily.Examples, "button-loading-icon")
		var code string
		if !s.Browser.ModuleStageOnly {
			code = s.mergedLoadingButtonCode(dText, dReplace, dIcon, s.locale)
		}
		return documentDetail{
			Stages: []documentStage{
				s.loadingStage("button-loading-text", galleryText(s.locale, "buttonSections48"), nil, false),
				s.loadingStage("button-loading-replace", galleryText(s.locale, "buttonSections50"), icons.Download(), false),
				s.loadingStage("button-loading-icon", galleryText(s.locale, "buttonSections52"), icons.RefreshCw(), true),
			},
			Code: code,
		}
	case "button-motion":
		motionToggleCode := strings.ReplaceAll(buttonCode("motion-toggle", s.locale), "angle", "chevronAngle")
		return documentDetail{
			Stages: []documentStage{
				spec("button-motion-icon", galleryText(s.locale, "buttonSections54"), func(c *ui.Context, d *buttonExample) {
					uibutton.Button(c, galleryText(c.Locale(), "buttonSections56"), uibutton.Options{Style: buttonStyle(d), Icon: icons.RefreshCw(), IconAngle: d.Angle}).OnClick(func() { d.Angle += 360 })
				}, true),
				spec("button-motion-toggle", galleryText(s.locale, "buttonSections57"), func(c *ui.Context, d *buttonExample) {
					angle := float32(0)
					if d.On {
						angle = 180
					}
					uibutton.ToggleButton(c, &d.On, galleryText(c.Locale(), "buttonSections59"), uibutton.Options{Style: buttonStyle(d), Icon: icons.ChevronDown(), IconAngle: angle})
				}, true),
			},
			Code: "// Spin on click\n" + buttonCode("motion", s.locale) + "\n\n// Rotate on toggle\n" + motionToggleCode,
		}
	}
	return documentDetail{}
}

func (s *State) mergedLoadingButtonCode(dText, dReplace, dIcon *buttonExample, language string) string {
	submitLabel := galleryText(language, "loadingSpec01")
	doneLabel := galleryText(language, "loadingSpecDone")
	return fmt.Sprintf(`// Retain model.Due (time.Time) outside the view; zero means idle.
// This gallery simulates 1.2 s of work; real hosts use their job's result.
now := c.Now()
busy := !model.Due.IsZero() && now.Before(model.Due)
done := !model.Due.IsZero() && !busy
if busy {
    c.After(model.Due.Sub(now))
}
w, _ := c.MeasureText(0, ui.Span{Text: %q,
    Font: c.Theme().Font, Size: c.Theme().FontSize, Weight: 500})

// Text loading button
textLabel := %q
textOpts := button.Options{
    Style: button.Style{Variant: button.Primary, Busy: busy,
        Disabled: %t, ReduceMotion: %t},
}
if done {
    textLabel, textOpts.EndIcon = %q, icons.Check()
}
c.Key("submit-text")
button.LoadingButton(c, textLabel, textOpts).AlignSelf(ui.Start).
    MinWidth(w + textOpts.Style.Size.IconSize() + theme.SpaceInline + 2*c.Theme().Space(3) + 2).
    OnClick(func() { model.Due = now.Add(1200 * time.Millisecond) })

// Leading-icon loading button
replaceLabel := %q
replaceOpts := button.Options{
    Icon: icons.Download(),
    Style: button.Style{Variant: button.Primary, Busy: busy,
        Disabled: %t, ReduceMotion: %t},
}
if done {
    replaceLabel, replaceOpts.Icon = %q, icons.Check()
}
c.Key("submit-replace")
button.LoadingButton(c, replaceLabel, replaceOpts).AlignSelf(ui.Start).
    MinWidth(w + replaceOpts.Style.Size.IconSize() + theme.SpaceInline + 2*c.Theme().Space(3) + 2).
    OnClick(func() { model.Due = now.Add(1200 * time.Millisecond) })

// Icon-only loading button
iconLabel := %q
iconOpts := button.Options{
    Icon: icons.RefreshCw(),
    Style: button.Style{Variant: button.Primary, IconOnly: true, Busy: busy,
        Disabled: %t, ReduceMotion: %t},
}
if done {
    iconLabel, iconOpts.Icon = %q, icons.Check()
}
c.Key("submit-icon")
button.LoadingButton(c, iconLabel, iconOpts).AlignSelf(ui.Start).
    OnClick(func() { model.Due = now.Add(1200 * time.Millisecond) })`,
		doneLabel,
		submitLabel, dText.Disabled, dText.Reduced, doneLabel,
		submitLabel, dReplace.Disabled, dReplace.Reduced, doneLabel,
		submitLabel, dIcon.Disabled, dIcon.Reduced, doneLabel,
	)
}

func buttonAPI(kind string, lang ...string) [][2]string {
	language := exampleLocale(lang)
	common := [][2]string{{"button.Style", galleryText(language, "buttonAPI01")}, {"button.Options", galleryText(language, "buttonAPI02")}}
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
		labelKey string
		variant  uibutton.Variant
	}{
		{"renderButtonFaces01", uibutton.Primary},
		{"renderButtonFaces02", uibutton.Neutral},
		{"renderButtonFaces03", uibutton.Quiet},
		{"renderButtonFaces04", uibutton.Danger},
	} {
		c.Key(i)
		style := buttonStyle(d)
		style.Variant = item.variant
		uibutton.Button(c, galleryText(c.Locale(), item.labelKey), uibutton.Options{Style: style}).OnClick(func() {
			d.Last, d.LastActionKey = "renderButtonFaces05", item.labelKey
		})
	}
}

func renderButtonSizes(c *ui.Context, d *buttonExample) {
	for i, item := range []struct {
		labelKey string
		size     uibutton.Size
	}{
		{"renderButtonSizes01", uibutton.Small},
		{"renderButtonSizes02", uibutton.Medium},
		{"renderButtonSizes03", uibutton.Large},
	} {
		c.Key(i)
		uibutton.Button(c, galleryText(c.Locale(), item.labelKey), uibutton.Options{Style: uibutton.Style{Size: item.size}}).OnClick(func() {
			d.Last, d.LastActionKey = "renderButtonSizes04", item.labelKey
		})
	}
}

func (s *State) buttonMenu(c *ui.Context, menu ui.MenuParts, d *buttonExample) {
	menu.Popup(func(panel ui.Element) {
		uimenu.StyleMenuPanel(c, panel)
		for i, key := range []string{"buttonMenu01", "buttonMenu02", "buttonMenu03"} {
			label := galleryText(c.Locale(), key)
			c.Key(i)
			uimenu.StyleMenuItem(c, menu.Item()).Label(label).Children(func() { ui.Text(c, label) }).OnClick(func() {
				d.Last, d.LastActionKey = "buttonMenu04", key
			})
		}
	})
}

func (s *State) loadingStage(id, title string, icon *ui.SVG, iconOnly bool) documentStage {
	d := buttonExampleState(&s.ButtonFamily.Examples, id)
	return documentStage{
		ID:    id,
		Title: title,
		Preview: func(c *ui.Context, _ float32) {
			renderLoadingButton(c, d, icon, iconOnly, s.stageActive(c))
		},
		Settings: func(c *ui.Context) {
			ui.Row(c).Wrap().Gap(16).Children(func() {
				checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: galleryText(c.Locale(), "buttonSpecimen01")})
				checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: galleryText(c.Locale(), "loadingSpec04")})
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
