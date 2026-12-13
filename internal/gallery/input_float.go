package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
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

type floatInputCodeKey struct {
	locale                           string
	appearance                       input.Appearance
	style                            input.FloatStyle
	disabled, readOnly, invalid, red bool
}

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

	code exampleCodeCache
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

func (d *floatInputDemo) resolvedStyle() input.FloatStyle {
	if d.Style.Get() == "inside" {
		return input.FloatInside
	}
	return input.FloatNotch
}

func (d *floatInputDemo) basicSource(locale string) string {
	app := d.resolvedAppearance()
	style := d.resolvedStyle()
	key := floatInputCodeKey{
		locale:     locale,
		appearance: app,
		style:      style,
		disabled:   d.Disabled.Get(),
		readOnly:   d.ReadOnly.Get(),
		invalid:    d.Invalid.Get(),
		red:        d.ReduceMotion.Get(),
	}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		var b strings.Builder
		b.WriteString("email := ui.NewSignal(\"\")\n")
		if d.ReduceMotion.Get() {
			b.WriteString("theme.WithReducedMotion(ui.NewSignal(true), func() {\n")
		}
		b.WriteString("input.FloatInput(email, input.FloatOptions{\n")
		fmt.Fprintf(&b, "    Label:       prop.Str(%q),\n", floatInputCopy(locale, "BasicLabel"))
		fmt.Fprintf(&b, "    Placeholder: prop.Str(%q),\n", floatInputCopy(locale, "BasicPlaceholder"))
		fmt.Fprintf(&b, "    Help:        prop.Str(%q),\n", floatInputCopy(locale, "BasicHelp"))
		if d.Invalid.Get() {
			fmt.Fprintf(&b, "    Error:       prop.Str(%q),\n", floatInputCopy(locale, "BasicError"))
		}
		if style == input.FloatInside {
			b.WriteString("    Style:       input.FloatInside,\n")
		}
		switch app {
		case input.Filled:
			b.WriteString("    Appearance:  input.Filled,\n")
		case input.Underlined:
			b.WriteString("    Appearance:  input.Underlined,\n")
		}
		if d.ReadOnly.Get() {
			b.WriteString("    ReadOnly:    prop.True,\n")
		}
		if d.Invalid.Get() {
			b.WriteString("    Invalid:     prop.True,\n")
		}
		b.WriteString("})")
		if d.Disabled.Get() {
			b.WriteString(".Disabled(true)")
		}
		if d.ReduceMotion.Get() {
			b.WriteString("\n})")
		}
		return b.String()
	})
}

func floatInputStylesSource(locale string) string {
	return fmt.Sprintf(`// Default FloatNotch keeps the 36 DIP height of Input and Button with zero sibling shift.
alias, host, note := ui.NewSignal("api-gateway"), ui.NewSignal(""), ui.NewSignal("mobile-checkout")
ui.Row().Style(style.Width(style.Fill), style.Gap(8), style.Align(style.Center)).Children(func() {
    ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
        input.FloatInput(alias, input.FloatOptions{
            Label:       prop.Str(%q),
            Placeholder: prop.Str("api-gateway"),
        })
    })
    ui.Box().Style(style.Width(132)).Children(func() {
        input.Input(host, input.Options{Label: prop.Str(%q), Placeholder: prop.Str("127.0.0.1")})
    })
    button.Button(%q, button.Options{}).OnClick(func() {
        if alias.Peek() == "" {
            alias.Set("api-gateway")
        } else {
            alias.Set("")
        }
    })
})

// FloatInside keeps the raised label inside a 52 DIP frame with zero vertical overhang.
input.FloatInput(note, input.FloatOptions{
    Label:       prop.Str(%q),
    Placeholder: prop.Str("mobile-checkout"),
    Help:        prop.Str(%q),
    Style:       input.FloatInside,
})`,
		floatInputCopy(locale, "RowAliasLabel"),
		floatInputCopy(locale, "RowPeerLabel"),
		floatInputCopy(locale, "RowAction"),
		floatInputCopy(locale, "InsideNoteLabel"),
		floatInputCopy(locale, "InsideNoteHelp"),
	)
}

func floatInputIconPresetSource(locale string) string {
	return fmt.Sprintf(`query, recipient := ui.NewSignal(""), ui.NewSignal("team@example.com")
input.FloatInput(query, input.FloatOptions{
    Label:       prop.Str(%q),
    Placeholder: prop.Str(%q),
    Icon:        icons.Search,
})

// Mounted with an existing value: label starts elevated immediately.
input.FloatInput(recipient, input.FloatOptions{
    Label:       prop.Str(%q),
    Placeholder: prop.Str(%q),
    Icon:        icons.Mail,
})`,
		floatInputCopy(locale, "SearchLabel"),
		floatInputCopy(locale, "SearchPlaceholder"),
		floatInputCopy(locale, "RecipientLabel"),
		floatInputCopy(locale, "RecipientPlaceholder"),
	)
}

func (d *floatInputDemo) passwordSource(locale string) string {
	return fmt.Sprintf(`passphrase, reveal := ui.NewSignal(""), ui.NewSignal(false)
input.FloatInput(passphrase, input.FloatOptions{
    Label:       prop.Str(%q),
    Placeholder: prop.Str(%q),
    Help:        prop.Str(%q),
    Icon:        icons.Lock,
    Password:    true,
    Reveal:      reveal,
    ReadOnly:    prop.Flag(%t),
    Invalid:     prop.Flag(%t),
}).Disabled(%t)`,
		floatInputCopy(locale, "PasswordLabel"),
		floatInputCopy(locale, "PasswordPlaceholder"),
		floatInputCopy(locale, "PasswordHelp"),
		d.PasswordRO.Get(), d.PasswordInv.Get(), d.PasswordDis.Get(),
	)
}

func floatInputStatesSource(locale string) string {
	return fmt.Sprintf(`webhook, region := ui.NewSignal("http://local"), ui.NewSignal("us-west-1")
archive, identifier := ui.NewSignal("ARC-2048"), ui.NewSignal("")
input.FloatInput(webhook, input.FloatOptions{
    Label: prop.Str(%q),
    Error: prop.Str(%q),
})

input.FloatInput(region, input.FloatOptions{
    Label:    prop.Str(%q),
    Help:     prop.Str(%q),
    ReadOnly: prop.True,
})

input.FloatInput(archive, input.FloatOptions{
    Label: prop.Str(%q),
}).Disabled(true)

input.FloatInput(identifier, input.FloatOptions{
    Label:       prop.Str(%q),
    Placeholder: prop.Str(%q),
    Icon:        icons.Globe,
})`,
		floatInputCopy(locale, "WebhookLabel"),
		floatInputCopy(locale, "WebhookError"),
		floatInputCopy(locale, "RegionLabel"),
		floatInputCopy(locale, "RegionHelp"),
		floatInputCopy(locale, "ArchiveLabel"),
		floatInputCopy(locale, "LongLabel"),
		floatInputCopy(locale, "LongPlaceholder"),
	)
}

func renderFloatInputPreview(d *floatInputDemo) {
	c := ui.Current()
	ui.Column().Style(style.Width(260), style.MaxWidth(style.Percent(100)), style.MinWidth(0), style.Padding(theme.SpaceTight, 0, 0, 0)).Children(func() {
		input.FloatInput(d.Basic, input.FloatOptions{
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
	var code func() string
	if !module {
		code = func() string {
			locale := s.locale
			return strings.Join([]string{
				"// " + floatInputCopy(locale, "BasicTitle") + "\n" + d.basicSource(locale),
				"// " + floatInputCopy(locale, "StylesTitle") + "\n" + floatInputStylesSource(locale),
				"// " + floatInputCopy(locale, "IconPresetTitle") + "\n" + floatInputIconPresetSource(locale),
				"// " + floatInputCopy(locale, "PasswordTitle") + "\n" + d.passwordSource(locale),
				"// " + floatInputCopy(locale, "StatesTitle") + "\n" + floatInputStatesSource(locale),
			}, "\n\n")
		}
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
							style      input.FloatStyle
							appearance input.Appearance
						}
						theme.WithReducedMotion(d.ReduceMotion, func() {
							ui.DynamicOn(func() floatConfig {
								return floatConfig{
									style:      d.resolvedStyle(),
									appearance: d.resolvedAppearance(),
								}
							}, func(cfg floatConfig) {
								input.FloatInput(d.Basic, input.FloatOptions{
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
						ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(12)).Children(func() {
							segmented.Segmented(d.Style, func() []segmented.SegmentOption {
								return []segmented.SegmentOption{
									{ID: "notch", Label: floatInputCopy(c.Locale(), "StyleNotch")},
									{ID: "inside", Label: floatInputCopy(c.Locale(), "StyleInside")},
								}
							}, segmented.Options{
								LabelFunc:        func() string { return floatInputCopy(c.Locale(), "StyleLabel") },
								Size:             button.Small,
								ReduceMotionFunc: d.ReduceMotion.Get,
							})
							segmented.Segmented(d.Appearance, func() []segmented.SegmentOption {
								return []segmented.SegmentOption{
									{ID: "outlined", Label: floatInputCopy(c.Locale(), "AppearanceOutlined")},
									{ID: "filled", Label: floatInputCopy(c.Locale(), "AppearanceFilled")},
									{ID: "underlined", Label: floatInputCopy(c.Locale(), "AppearanceUnderlined")},
								}
							}, segmented.Options{
								LabelFunc:        func() string { return floatInputCopy(c.Locale(), "AppearanceLabel") },
								Size:             button.Small,
								ReduceMotionFunc: d.ReduceMotion.Get,
							})
						})
						ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(16)).Children(func() {
							checkbox.Checkbox(d.Disabled, checkbox.Options{LabelFunc: func() string { return floatInputCopy(c.Locale(), "OptDisabled") }})
							checkbox.Checkbox(d.ReadOnly, checkbox.Options{LabelFunc: func() string { return floatInputCopy(c.Locale(), "OptReadOnly") }})
							checkbox.Checkbox(d.Invalid, checkbox.Options{LabelFunc: func() string { return floatInputCopy(c.Locale(), "OptInvalid") }})
							checkbox.Checkbox(d.ReduceMotion, checkbox.Options{LabelFunc: func() string { return floatInputCopy(c.Locale(), "OptReduced") }})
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
								input.FloatInput(d.RowAlias, input.FloatOptions{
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
						input.FloatInput(d.InsideNote, input.FloatOptions{
							Label:       func() string { return floatInputCopy(c.Locale(), "InsideNoteLabel") },
							Placeholder: prop.Str("mobile-checkout"),
							Help:        func() string { return floatInputCopy(c.Locale(), "InsideNoteHelp") },
							Style:       input.FloatInside,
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
						input.FloatInput(d.Search, input.FloatOptions{
							Label:       func() string { return floatInputCopy(c.Locale(), "SearchLabel") },
							Placeholder: func() string { return floatInputCopy(c.Locale(), "SearchPlaceholder") },
							Icon:        icons.Search,
						})
						input.FloatInput(d.Recipient, input.FloatOptions{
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
						input.FloatInput(d.Password, input.FloatOptions{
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
						checkbox.Checkbox(d.PasswordDis, checkbox.Options{LabelFunc: func() string { return floatInputCopy(c.Locale(), "OptDisabled") }})
						checkbox.Checkbox(d.PasswordRO, checkbox.Options{LabelFunc: func() string { return floatInputCopy(c.Locale(), "OptReadOnly") }})
						checkbox.Checkbox(d.PasswordInv, checkbox.Options{LabelFunc: func() string { return floatInputCopy(c.Locale(), "OptInvalid") }})
					})
				},
			},
			{
				ID:    "float-input-states",
				Title: floatInputCopy(s.locale, "StatesTitle"),
				Preview: func(float32) {
					c := ui.Current()

					inputPreviewColumn(420, module).Style(style.PaddingTop(theme.SpaceTight), style.Gap(16)).Children(func() {
						input.FloatInput(d.Webhook, input.FloatOptions{
							Label: func() string { return floatInputCopy(c.Locale(), "WebhookLabel") },
							Error: func() string { return floatInputCopy(c.Locale(), "WebhookError") },
						})
						input.FloatInput(d.Region, input.FloatOptions{
							Label:    func() string { return floatInputCopy(c.Locale(), "RegionLabel") },
							Help:     func() string { return floatInputCopy(c.Locale(), "RegionHelp") },
							ReadOnly: prop.True,
						})
						input.FloatInput(d.Archive, input.FloatOptions{
							Label: func() string { return floatInputCopy(c.Locale(), "ArchiveLabel") },
						}).Disabled(true)
						input.FloatInput(d.LongValue, input.FloatOptions{
							Label:       func() string { return floatInputCopy(c.Locale(), "LongLabel") },
							Placeholder: func() string { return floatInputCopy(c.Locale(), "LongPlaceholder") },
							Icon:        icons.Globe,
						})
					})
				},
			},
		},
		BuildCode: code,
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
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.floatInputDetail(), size.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.floatInputDetail() },
	}
}
