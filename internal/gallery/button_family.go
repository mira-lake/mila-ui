package gallery

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	uibutton "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	uimenu "github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/undobutton"
)

type buttonExample struct {
	On, Build, Open, Disabled, Reduced *ui.Signal[bool]
	Loading                            loadingButtonDemo
	Confirmed, HoldLong                *ui.Signal[bool]
	Undo                               undobutton.State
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
		sections: func(s *State) documentDetail { return s.buttonDetail(id) },
	}
}

func (s *State) buttonSpecimenStage(id, title string, preview func(*buttonExample), settings bool) documentStage {
	d := s.buttonExample(id)
	stage := documentStage{
		ID:    id,
		Title: title,
		Preview: func(_ float32) {
			theme.WithReducedMotion(d.Reduced, func() {
				uibutton.ActionGroup().Style(style.Gap(12)).Children(func() { preview(d) })
			})
		},
	}
	if settings {
		stage.Settings = func() {
			c := ui.Current()
			ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
				checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return galleryText(c.Locale(), "buttonSpecimen01") }})
				checkbox.Checkbox(d.Reduced, checkbox.Options{Label: func() string { return galleryText(c.Locale(), "buttonSpecimen02") }})
			})
		}
	}
	stage.Feedback = d.feedback
	return stage
}

// Leave room for a short receipt without mounting an empty status. Longer
// messages can still wrap and grow with the available width.
func reserveFeedbackLine(feedback func(), lineHeight float32) func() {
	return reserveFeedbackLineFor(feedback, lineHeight, nil)
}

func reserveFeedbackLineFor(feedback func(), lineHeight float32, sample func(locale string) string) func() {
	return func() {
		c := ui.Current()
		tokens := theme.TokensOf()
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(func() float32 {
			tok := tokens.Get()
			h := tok.Typography.Body * lineHeight
			if sample == nil {
				return h
			}
			text := sample(c.Locale())
			if text == "" {
				return h
			}
			attrs := style.Of(style.FontSize(tok.Typography.Body), style.LineHeight(lineHeight))
			if tok.Native != nil && tok.Native.Font != "" {
				attrs = style.Of(style.Font(tok.Native.Font), attrs)
			}
			return max(h, c.ShapeText(text, attrs, 0).Height)
		})).Children(feedback)
	}
}

const buttonFeedbackLineHeight = 1.5

func (d *buttonExample) feedback() {
	c := ui.Current()
	ui.Show(textDiffers(d.Last, ""), func() {
		ui.Text(func() string {
			var args map[string]any
			if key := d.LastActionKey.Get(); key != "" {
				args = map[string]any{"action": galleryText(c.Locale(), key)}
			}
			return galleryText(c.Locale(), d.Last.Get(), args)
		}).Role(ui.RoleStatus).Style(buttonBodySize(), style.LineHeight(buttonFeedbackLineHeight))
	})
}

func buttonBodySize() style.Attr {
	tok := theme.TokensOf()
	return paintutil.BodySize(tok)
}

func buttonCaptionSize() style.Attr {
	tok := theme.TokensOf()
	return paintutil.CaptionSize(tok)
}

func buttonSecondaryInk() style.Attr {
	tok := theme.TokensOf()
	return paintutil.SecondaryText(tok)
}

func buttonStyle(_ *buttonExample) uibutton.Style {
	return uibutton.Style{}
}

// Keep the full hit area when a command changes to its shorter label.
func buttonLabelMinWidth(first, next string, o uibutton.Options) style.Attr {
	c := ui.Current()
	return theme.Style(func(tok *theme.Tokens) style.Attr {
		size := o.Style.Size
		padding, gap := buttonface.SizeSpacing(size, tok)
		fontSize := buttonface.FontSize(tok, buttonface.Style{Size: size})
		width := max(buttonface.MeasureLabelWidth(c, tok, first, fontSize), buttonface.MeasureLabelWidth(c, tok, next, fontSize))
		if o.Icon != nil {
			width += size.IconSize() + gap
		}
		return style.MinWidth(width + 2*(padding+theme.BorderWidthBase))
	})
}

func (s *State) buttonDetail(kind string) documentDetail {
	if isUndoButton(kind) {
		return s.undoButtonDetail(kind)
	}
	if isActionButton(kind) {
		return s.actionButtonDetail(kind)
	}
	if stringContains(holdButtonIDs, kind) {
		return s.holdButtonDetail(kind)
	}
	spec := s.buttonSpecimenStage
	locale := s.locale
	switch kind {
	case "button":
		faces := spec("button-faces", galleryText(s.locale, "buttonSections01"), renderButtonFaces, true)
		sizes := spec("button-sizes", galleryText(s.locale, "buttonSections03"), renderButtonSizes, false)
		faces.Feedback = reserveFeedbackLineFor(faces.Feedback, buttonFeedbackLineHeight, func(loc string) string {
			return galleryText(loc, "renderButtonFaces05", map[string]any{"action": galleryText(loc, "renderButtonFaces01")})
		})
		sizes.Feedback = reserveFeedbackLineFor(sizes.Feedback, buttonFeedbackLineHeight, func(loc string) string {
			return galleryText(loc, "renderButtonSizes04", map[string]any{"action": galleryText(loc, "renderButtonSizes01")})
		})
		return documentDetail{
			Stages: []documentStage{
				faces, sizes,
				spec("button-disabled", galleryText(s.locale, "buttonSections05"), func(d *buttonExample) {
					c := ui.Current()
					uibutton.Button(galleryText(c.Locale(), "buttonSections07"), uibutton.Options{Style: uibutton.Style{}}).Disabled(true)
				}, false),
			},
			Code: compiledExample("Button-01"),
		}
	case "button-icon-text":
		leading := spec("button-leading", galleryText(s.locale, "buttonSections08"), func(d *buttonExample) {
			c := ui.Current()
			uibutton.Button(galleryText(c.Locale(), "buttonSections10"), uibutton.Options{Style: buttonStyle(d), Icon: icons.Plus}).Disabled(d.Disabled.Get).OnClick(setText(d.Last, "buttonSections11"))
		}, true)
		trailing := spec("button-trailing", galleryText(s.locale, "buttonSections12"), func(d *buttonExample) {
			c := ui.Current()
			uibutton.Button(galleryText(c.Locale(), "buttonSections14"), uibutton.Options{Style: buttonStyle(d), EndIcon: icons.ArrowRight}).Disabled(d.Disabled.Get).OnClick(setText(d.Last, "buttonSections15"))
		}, true)
		leading.Feedback = reserveFeedbackLineFor(leading.Feedback, buttonFeedbackLineHeight, func(loc string) string {
			return galleryText(loc, "buttonSections11")
		})
		trailing.Feedback = reserveFeedbackLineFor(trailing.Feedback, buttonFeedbackLineHeight, func(loc string) string {
			return galleryText(loc, "buttonSections15")
		})
		return documentDetail{
			Stages: []documentStage{leading, trailing},
			Code:   compiledExample("Button-02"),
		}
	case "button-icon":
		return s.iconButtonDetail()
	case "button-toggle":
		return documentDetail{
			Stages: []documentStage{
				spec("button-fast", galleryText(s.locale, "buttonSections26"), func(d *buttonExample) {
					uibutton.ToggleButton(d.On, "Fast", uibutton.Options{Style: buttonStyle(d), Icon: icons.Zap}).Disabled(d.Disabled.Get)
				}, true),
				spec("button-star", galleryText(s.locale, "buttonSections28"), func(d *buttonExample) {
					c := ui.Current()
					style := buttonStyle(d)
					style.IconOnly = true
					starIcon := func() *ui.SVG {
						if d.On.Get() {
							return icons.StarFilled()
						}
						return icons.Star()
					}
					uibutton.ToggleButton(d.On, galleryText(c.Locale(), "buttonSections30"), uibutton.Options{Style: style, Icon: starIcon}).Disabled(d.Disabled.Get)
				}, true),
			},
			Code: compiledExample("Button-04"),
		}
	case "button-mode":
		modeStage := spec("button-plan-build", galleryText(s.locale, "buttonSections31"), func(d *buttonExample) {
			uibutton.ModeButton(d.Build, [2]uibutton.ButtonMode{
				{Label: prop.Str("Plan"), Icon: icons.Lightbulb, Variant: uibutton.Neutral},
				{Label: prop.Str("Build"), Icon: icons.Wrench, Variant: uibutton.Primary},
			}, buttonStyle(d)).Disabled(d.Disabled.Get)
		}, true)
		d := s.buttonExample("button-plan-build")
		modeStage.Feedback = func() {
			c := ui.Current()
			ui.Row().Role(ui.RoleStatus).Style(style.Align(style.Center), style.Gap(theme.SpaceInline)).Children(func() {
				ui.Text(func() string { return galleryText(c.Locale(), "descriptionsMode") }).
					Style(buttonBodySize(), buttonSecondaryInk(), style.LineHeight(1.5))
				ui.Text(func() string {
					if d.Build.Get() {
						return "Build"
					}
					return "Plan"
				}).Style(buttonBodySize(), style.FontWeight(style.Semibold), style.LineHeight(1.5))
			})
		}
		return documentDetail{
			Stages: []documentStage{modeStage},
			Code:   compiledExample("Button-05"),
		}
	case "button-menu":
		return documentDetail{
			Stages: []documentStage{
				spec("button-menu-text", galleryText(s.locale, "buttonSections33"), func(d *buttonExample) {
					c := ui.Current()
					menu := uibutton.MenuButton(d.Open, galleryText(c.Locale(), "buttonSections35"), uibutton.Options{Style: buttonStyle(d)})
					menu.Trigger.Disabled(d.Disabled.Get)
					s.buttonMenu(menu, d)
				}, true),
				spec("button-menu-icon", galleryText(s.locale, "buttonSections36"), func(d *buttonExample) {
					c := ui.Current()
					style := buttonStyle(d)
					style.IconOnly = true
					menu := uibutton.MenuButton(d.Open, galleryText(c.Locale(), "buttonSections38"), uibutton.Options{Style: style, Icon: icons.Ellipsis})
					menu.Trigger.Disabled(d.Disabled.Get)
					s.buttonMenu(menu, d)
				}, true),
			},
			Code: compiledExample("Button-06"),
		}
	case "button-split":
		return documentDetail{
			Stages: []documentStage{
				spec("button-split-actions", galleryText(s.locale, "buttonSections39"), func(d *buttonExample) {
					c := ui.Current()
					action, menu := uibutton.SplitButton(d.Open, galleryText(c.Locale(), "buttonSections41"), uibutton.SplitOptions{
						Button:    uibutton.Options{Style: buttonStyle(d), Icon: icons.Download},
						MenuLabel: func() string { return galleryText(c.Locale(), "buttonSections42") },
					})
					action.Disabled(d.Disabled.Get).OnClick(func() { d.report("buttonSections43", "") })
					menu.Trigger.Disabled(d.Disabled.Get)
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
			Code: compiledExample("Button-07"),
		}
	case "button-loading":
		return documentDetail{
			Stages: []documentStage{
				s.loadingStage("button-loading-text", galleryText(locale, "buttonSections48"), nil, false),
				s.loadingStage("button-loading-replace", galleryText(locale, "buttonSections50"), icons.Download(), false),
				s.loadingStage("button-loading-icon", galleryText(locale, "buttonSections52"), icons.RefreshCw(), true),
			},
			Code: compiledExample("Button-08"),
		}
	case "button-motion":
		motionToggle := s.buttonExample("button-motion-toggle")
		return documentDetail{
			Stages: []documentStage{
				spec("button-motion-icon", galleryText(s.locale, "buttonSections54"), func(d *buttonExample) {
					c := ui.Current()
					uibutton.Button(galleryText(c.Locale(), "buttonSections56"), uibutton.Options{Style: buttonStyle(d), Icon: icons.RefreshCw, IconAngle: d.Angle.Get}).Disabled(d.Disabled.Get).OnClick(func() { d.Angle.Set(d.Angle.Peek() + 360) })
				}, true),
				{
					ID:    "button-motion-toggle",
					Title: galleryText(s.locale, "buttonSections57"),
					Preview: func(_ float32) {
						c := ui.Current()
						tokens := theme.TokensOf()
						angle := func() float32 {
							if motionToggle.On.Get() {
								return 180
							}
							return 0
						}
						ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(12)).Children(func() {
							theme.WithReducedMotion(motionToggle.Reduced, func() {
								uibutton.ToggleButton(motionToggle.On, galleryText(c.Locale(), "buttonSections59"), uibutton.Options{Style: buttonStyle(motionToggle), Icon: icons.ChevronDown, IconAngle: angle}).Disabled(motionToggle.Disabled.Get)
							})
							ui.Box().Style(
								style.Width(style.Fill), style.MaxWidth(420), style.MinWidth(0),
								style.Dynamic(func() style.Attr {
									tok := tokens.Get()
									return style.MinHeight(tok.Typography.Body*1.5*2 + 24)
								}),
							).Children(func() {
								ui.Show(motionToggle.On, func() {
									ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(12, 14), paintutil.Inset(tokens)).Children(func() {
										ui.Text(func() string { return galleryText(c.Locale(), "catalog_button_motion_summary") }).
											Style(buttonBodySize(), buttonSecondaryInk(), style.LineHeight(1.5))
									})
								})
							})
						})
					},
					Settings: func() {
						c := ui.Current()
						ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
							checkbox.Checkbox(motionToggle.Disabled, checkbox.Options{Label: func() string { return galleryText(c.Locale(), "buttonSpecimen01") }})
							checkbox.Checkbox(motionToggle.Reduced, checkbox.Options{Label: func() string { return galleryText(c.Locale(), "buttonSpecimen02") }})
						})
					},
				},
			},
			Code: compiledExample("Button-09"),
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
		uibutton.Button(galleryText(c.Locale(), item.labelKey), uibutton.Options{Style: style}).Disabled(d.Disabled.Get).OnClick(func() {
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
				checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return galleryText(c.Locale(), "buttonSpecimen01") }})
				checkbox.Checkbox(d.Reduced, checkbox.Options{Label: func() string { return galleryText(c.Locale(), "loadingSpec04") }})
			})
		},
	}
}
