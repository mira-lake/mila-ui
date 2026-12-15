package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/floatinput"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	floatInputID   = "input-float"
	floatInputPage = 804
)

type floatInputDemo struct {
	Basic          *ui.Signal[string]
	Style          *ui.Signal[string]
	Appearance     *ui.Signal[string]
	Disabled       *ui.Signal[bool]
	ReadOnly       *ui.Signal[bool]
	Invalid        *ui.Signal[bool]
	ReduceMotion   *ui.Signal[bool]
	RowAlias       *ui.Signal[string]
	RowHost        *ui.Signal[string]
	InsideNote     *ui.Signal[string]
	Search         *ui.Signal[string]
	Recipient      *ui.Signal[string]
	Password       *ui.Signal[string]
	PasswordReveal *ui.Signal[bool]
	PasswordDis    *ui.Signal[bool]
	PasswordRO     *ui.Signal[bool]
	PasswordInv    *ui.Signal[bool]
	Webhook        *ui.Signal[string]
	Region         *ui.Signal[string]
	Archive        *ui.Signal[string]
	LongValue      *ui.Signal[string]
}

type floatInputFamily struct {
	Form, Module, Preview floatInputDemo
}

func newFloatInputDemo() floatInputDemo {
	return floatInputDemo{
		Basic:          ui.NewSignal(""),
		Style:          ui.NewSignal("notch"),
		Appearance:     ui.NewSignal("outlined"),
		Disabled:       ui.NewSignal(false),
		ReadOnly:       ui.NewSignal(false),
		Invalid:        ui.NewSignal(false),
		ReduceMotion:   ui.NewSignal(false),
		RowAlias:       ui.NewSignal("api-gateway"),
		RowHost:        ui.NewSignal(""),
		InsideNote:     ui.NewSignal("mobile-checkout"),
		Search:         ui.NewSignal(""),
		Recipient:      ui.NewSignal("team@example.com"),
		Password:       ui.NewSignal(""),
		PasswordReveal: ui.NewSignal(false),
		PasswordDis:    ui.NewSignal(false),
		PasswordRO:     ui.NewSignal(false),
		PasswordInv:    ui.NewSignal(false),
		Webhook:        ui.NewSignal("http://local"),
		Region:         ui.NewSignal("us-west-1"),
		Archive:        ui.NewSignal("ARC-2048"),
		LongValue:      ui.NewSignal(""),
	}
}

func newFloatInputFamily() floatInputFamily {
	return floatInputFamily{
		Form:    newFloatInputDemo(),
		Module:  newFloatInputDemo(),
		Preview: newFloatInputDemo(),
	}
}

func floatInputCopy(locale, key string, args ...map[string]any) string {
	return galleryText(locale, "floatInput"+key, args...)
}

func (d *floatInputDemo) resolvedAppearance() input.Appearance {
	switch d.Appearance.Get() {
	case "filled":
		return input.Filled
	case "underlined":
		return input.Underlined
	default:
		return input.Outlined
	}
}

func (d *floatInputDemo) resolvedStyle() floatinput.Style {
	if d.Style.Get() == "inside" {
		return floatinput.Inside
	}
	return floatinput.Notch
}

func renderFloatInputPreview(d *floatInputDemo) {
	c := ui.Current()
	ui.Column().Style(style.Width(260), style.MaxWidth(style.Percent(100)), style.MinWidth(0), style.Padding(theme.SpaceTight, 0, 0, 0)).Children(func() {
		floatinput.Input(d.Basic, floatinput.Options{
			Label:       func() string { return floatInputCopy(c.Locale(), "PreviewLabel") },
			Placeholder: prop.Str("mila-ui"),
			Icon:        icons.Search,
		})
	})
}

// Detail stages supply the input inset. Module examples share one stage
// and keep the same inset inside their individual columns.
func inputPreviewColumn(limit float32, module bool) ui.Element {
	var inset float32
	if module {
		inset = documentExampleInset
	}
	return ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(limit+2*inset), style.PaddingX(inset))
}

func (s *State) floatInputDetail() documentDetail {
	d := &s.FloatInputs.Form
	module := s.Browser.ModuleStageOnly
	if module {
		d = &s.FloatInputs.Module
	}
	return documentDetail{
		Stages: []documentStage{
			{
				ID:    "float-input-basic",
				Title: floatInputCopy(s.locale, "BasicTitle"),
				Preview: func(float32) {
					c := ui.Current()

					inputPreviewColumn(420, module).Style(style.PaddingTop(theme.SpaceTight)).Children(func() {
						type floatConfig struct {
							style      floatinput.Style
							appearance input.Appearance
						}
						theme.WithReducedMotion(d.ReduceMotion, func() {
							ui.DynamicOn(func() floatConfig {
								return floatConfig{
									style:      d.resolvedStyle(),
									appearance: d.resolvedAppearance(),
								}
							}, func(cfg floatConfig) {
								floatinput.Input(d.Basic, floatinput.Options{
									Label:       func() string { return floatInputCopy(c.Locale(), "BasicLabel") },
									Placeholder: func() string { return floatInputCopy(c.Locale(), "BasicPlaceholder") },
									Help:        func() string { return floatInputCopy(c.Locale(), "BasicHelp") },
									Error: func() string {
										if d.Invalid.Get() {
											return floatInputCopy(c.Locale(), "BasicError")
										}
										return ""
									},
									Style:      cfg.style,
									Appearance: cfg.appearance,
									ReadOnly:   d.ReadOnly.Get,
									Invalid:    d.Invalid.Get,
								}).Disabled(d.Disabled.Get)
							})
						}).Style(style.Width(style.Fill), style.MinWidth(0))
					})
				},
				Settings: func() {
					c := ui.Current()

					ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12)).Children(func() {
						galleryWithReduced(d.ReduceMotion, func() {
							ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(12)).Children(func() {
								segmented.Segmented(d.Style, func() []segmented.SegmentOption {
									return []segmented.SegmentOption{
										{ID: "notch", Label: floatInputCopy(c.Locale(), "StyleNotch")},
										{ID: "inside", Label: floatInputCopy(c.Locale(), "StyleInside")},
									}
								}, segmented.Options{
									Label: func() string { return floatInputCopy(c.Locale(), "StyleLabel") },
									Size:  button.Small,
								})
								segmented.Segmented(d.Appearance, func() []segmented.SegmentOption {
									return []segmented.SegmentOption{
										{ID: "outlined", Label: floatInputCopy(c.Locale(), "AppearanceOutlined")},
										{ID: "filled", Label: floatInputCopy(c.Locale(), "AppearanceFilled")},
										{ID: "underlined", Label: floatInputCopy(c.Locale(), "AppearanceUnderlined")},
									}
								}, segmented.Options{
									Label: func() string { return floatInputCopy(c.Locale(), "AppearanceLabel") },
									Size:  button.Small,
								})
							})
						})
						ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(16)).Children(func() {
							checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return floatInputCopy(c.Locale(), "OptDisabled") }})
							checkbox.Checkbox(d.ReadOnly, checkbox.Options{Label: func() string { return floatInputCopy(c.Locale(), "OptReadOnly") }})
							checkbox.Checkbox(d.Invalid, checkbox.Options{Label: func() string { return floatInputCopy(c.Locale(), "OptInvalid") }})
							checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: func() string { return floatInputCopy(c.Locale(), "OptReduced") }})
							button.Button(func() string { return floatInputCopy(c.Locale(), "Prefill") }, button.Options{
								Style: button.Style{Size: button.Small},
							}).Disabled(d.Disabled.Get).OnClick(setText(d.Basic, "team@example.com"))
							button.Button(func() string { return floatInputCopy(c.Locale(), "Clear") }, button.Options{
								Style: button.Style{Variant: button.Quiet, Size: button.Small},
							}).Disabled(func() bool { return d.Disabled.Get() || d.Basic.Get() == "" }).OnClick(setText(d.Basic, ""))
						})
					})
				},
				Feedback: func() {
					c := ui.Current()

					ui.Text(func() string {
						if value := d.Basic.Get(); value != "" {
							return floatInputCopy(c.Locale(), "FeedbackPopulated", map[string]any{"value": value})
						}
						return floatInputCopy(c.Locale(), "FeedbackEmpty")
					}).Style(theme.Style(func(t *theme.Tokens) style.Attr {
						return style.Of(style.FontSize(t.Typography.Body), style.TextColor(t.Text.Secondary))
					}), style.LineHeight(1.6)).Role(ui.RoleStatus)
				},
			},
			{
				ID:    "float-input-styles",
				Title: floatInputCopy(s.locale, "StylesTitle"),
				Preview: func(float32) {
					c := ui.Current()

					inputPreviewColumn(520, module).Style(style.PaddingTop(theme.SpaceTight), style.Gap(16)).Children(func() {
						row := ui.Row().Style(style.Width(style.Fill), style.Gap(8), style.Align(style.Center))
						size := row.Size()
						row.Children(func() {
							ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
								floatinput.Input(d.RowAlias, floatinput.Options{
									Label:       func() string { return floatInputCopy(c.Locale(), "RowAliasLabel") },
									Placeholder: prop.Str("api-gateway"),
								})
							})
							ui.Box().Hidden(func() bool { return size.Get().Width < 360 }).Style(style.Width(132)).Children(func() {
								input.Input(d.RowHost, input.Options{
									Label:       func() string { return floatInputCopy(c.Locale(), "RowPeerLabel") },
									Placeholder: prop.Str("127.0.0.1"),
								})
							})
							button.Button(func() string { return floatInputCopy(c.Locale(), "RowAction") }, button.Options{}).
								OnClick(func() {
									if d.RowAlias.Peek() == "" {
										d.RowAlias.Set("api-gateway")
									} else {
										d.RowAlias.Set("")
									}
								})
						})
						floatinput.Input(d.InsideNote, floatinput.Options{
							Label:       func() string { return floatInputCopy(c.Locale(), "InsideNoteLabel") },
							Placeholder: prop.Str("mobile-checkout"),
							Help:        func() string { return floatInputCopy(c.Locale(), "InsideNoteHelp") },
							Style:       floatinput.Inside,
						})
					})
				},
			},
			{
				ID:    "float-input-icon-preset",
				Title: floatInputCopy(s.locale, "IconPresetTitle"),
				Preview: func(float32) {
					c := ui.Current()

					inputPreviewColumn(420, module).Style(style.PaddingTop(theme.SpaceTight), style.Gap(16)).Children(func() {
						floatinput.Input(d.Search, floatinput.Options{
							Label:       func() string { return floatInputCopy(c.Locale(), "SearchLabel") },
							Placeholder: func() string { return floatInputCopy(c.Locale(), "SearchPlaceholder") },
							Icon:        icons.Search,
						})
						floatinput.Input(d.Recipient, floatinput.Options{
							Label:       func() string { return floatInputCopy(c.Locale(), "RecipientLabel") },
							Placeholder: func() string { return floatInputCopy(c.Locale(), "RecipientPlaceholder") },
							Icon:        icons.Mail,
						})
					})
				},
			},
			{
				ID:    "float-input-password",
				Title: floatInputCopy(s.locale, "PasswordTitle"),
				Preview: func(float32) {
					c := ui.Current()

					inputPreviewColumn(420, module).Style(style.PaddingTop(theme.SpaceTight)).Children(func() {
						floatinput.Input(d.Password, floatinput.Options{
							Label:       func() string { return floatInputCopy(c.Locale(), "PasswordLabel") },
							Placeholder: func() string { return floatInputCopy(c.Locale(), "PasswordPlaceholder") },
							Help:        func() string { return floatInputCopy(c.Locale(), "PasswordHelp") },
							Icon:        icons.Lock,
							Password:    true,
							Reveal:      d.PasswordReveal,
							ReadOnly:    d.PasswordRO.Get,
							Invalid:     d.PasswordInv.Get,
						}).Disabled(d.PasswordDis.Get)
					})
				},
				Settings: func() {
					c := ui.Current()

					ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(16)).Children(func() {
						checkbox.Checkbox(d.PasswordDis, checkbox.Options{Label: func() string { return floatInputCopy(c.Locale(), "OptDisabled") }})
						checkbox.Checkbox(d.PasswordRO, checkbox.Options{Label: func() string { return floatInputCopy(c.Locale(), "OptReadOnly") }})
						checkbox.Checkbox(d.PasswordInv, checkbox.Options{Label: func() string { return floatInputCopy(c.Locale(), "OptInvalid") }})
					})
				},
			},
			{
				ID:    "float-input-states",
				Title: floatInputCopy(s.locale, "StatesTitle"),
				Preview: func(float32) {
					c := ui.Current()

					inputPreviewColumn(420, module).Style(style.PaddingTop(theme.SpaceTight), style.Gap(16)).Children(func() {
						floatinput.Input(d.Webhook, floatinput.Options{
							Label: func() string { return floatInputCopy(c.Locale(), "WebhookLabel") },
							Error: func() string { return floatInputCopy(c.Locale(), "WebhookError") },
						})
						floatinput.Input(d.Region, floatinput.Options{
							Label:    func() string { return floatInputCopy(c.Locale(), "RegionLabel") },
							Help:     func() string { return floatInputCopy(c.Locale(), "RegionHelp") },
							ReadOnly: prop.True,
						})
						floatinput.Input(d.Archive, floatinput.Options{
							Label: func() string { return floatInputCopy(c.Locale(), "ArchiveLabel") },
						}).Disabled(true)
						floatinput.Input(d.LongValue, floatinput.Options{
							Label:       func() string { return floatInputCopy(c.Locale(), "LongLabel") },
							Placeholder: func() string { return floatInputCopy(c.Locale(), "LongPlaceholder") },
							Icon:        icons.Globe,
						})
					})
				},
			},
		},
		Code: compiledExample("Input-10"),
	}
}

func floatInputCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            floatInputPage,
		ID:               floatInputID,
		Name:             floatInputCopy("zh-Hans", "Name"),
		ShortName:        floatInputCopy("zh-Hans", "Name"),
		Purpose:          floatInputCopy("zh-Hans", "Purpose"),
		PurposeKey:       "floatInputPurpose",
		NavigationGroup:  "基础控件",
		NavigationModule: "输入框",
		Category:         "输入与选择",
		Topic:            "input",
		Guide:            "input",
		sourceFile:       "input_float.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.floatInputDetail() },
	}
}
