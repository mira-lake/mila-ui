package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	floatInputID   = "input-float"
	floatInputPage = 804
)

type floatInputCodeKey struct {
	locale                           string
	appearance                       input.InputAppearance
	style                            input.FloatStyle
	disabled, readOnly, invalid, red bool
}

type floatInputDemo struct {
	Basic          string
	Style          string
	Appearance     string
	Disabled       bool
	ReadOnly       bool
	Invalid        bool
	ReduceMotion   bool
	RowAlias       string
	RowHost        string
	InsideNote     string
	Search         string
	Recipient      string
	Password       string
	PasswordReveal bool
	PasswordDis    bool
	PasswordRO     bool
	PasswordInv    bool
	Webhook        string
	Region         string
	Archive        string
	LongValue      string

	code exampleCodeCache[floatInputCodeKey]
}

type floatInputFamily struct {
	Form, Module, Preview floatInputDemo
}

func newFloatInputDemo() floatInputDemo {
	return floatInputDemo{
		Style:      "notch",
		Appearance: "outlined",
		RowAlias:   "api-gateway",
		InsideNote: "mobile-checkout",
		Recipient:  "team@example.com",
		Webhook:    "http://local",
		Region:     "us-west-1",
		Archive:    "ARC-2048",
	}
}

func newFloatInputFamily() floatInputFamily {
	return floatInputFamily{
		Form:    newFloatInputDemo(),
		Module:  newFloatInputDemo(),
		Preview: floatInputDemo{},
	}
}

func floatInputCopy(locale, key string, args ...map[string]any) string {
	return galleryText(locale, "floatInput"+key, args...)
}

func (d *floatInputDemo) resolvedAppearance() input.InputAppearance {
	switch d.Appearance {
	case "filled":
		return input.InputFilled
	case "underlined":
		return input.InputUnderlined
	default:
		return input.InputOutlined
	}
}

func (d *floatInputDemo) resolvedStyle() input.FloatStyle {
	if d.Style == "inside" {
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
		disabled:   d.Disabled,
		readOnly:   d.ReadOnly,
		invalid:    d.Invalid,
		red:        d.ReduceMotion,
	}
	return d.code.get(key, func() string {
		var b strings.Builder
		b.WriteString("// Retain email in the host model; key before calling.\n")
		b.WriteString("c.Key(\"work-email\")\n")
		b.WriteString("input.FloatInput(c, &email, input.FloatOptions{\n")
		fmt.Fprintf(&b, "    Label:       %q,\n", floatInputCopy(locale, "BasicLabel"))
		fmt.Fprintf(&b, "    Placeholder: %q,\n", floatInputCopy(locale, "BasicPlaceholder"))
		fmt.Fprintf(&b, "    Help:        %q,\n", floatInputCopy(locale, "BasicHelp"))
		if d.Invalid {
			fmt.Fprintf(&b, "    Error:       %q,\n", floatInputCopy(locale, "BasicError"))
		}
		if style == input.FloatInside {
			b.WriteString("    Style:       input.FloatInside,\n")
		}
		switch app {
		case input.InputFilled:
			b.WriteString("    Appearance:  input.InputFilled,\n")
		case input.InputUnderlined:
			b.WriteString("    Appearance:  input.InputUnderlined,\n")
		}
		if d.Disabled {
			b.WriteString("    Disabled:     true,\n")
		}
		if d.ReadOnly {
			b.WriteString("    ReadOnly:     true,\n")
		}
		if d.Invalid {
			b.WriteString("    Invalid:      true,\n")
		}
		if d.ReduceMotion {
			b.WriteString("    ReduceMotion: true,\n")
		}
		b.WriteString("})")
		return b.String()
	})
}

func floatInputStylesSource(locale string) string {
	return fmt.Sprintf(`// Default FloatNotch keeps the 36 DIP height of Input and Button with zero sibling shift.
ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
    c.Key("service-alias")
    ui.Box(c).Grow(1).MinWidth(0).Children(func() {
        input.FloatInput(c, &alias, input.FloatOptions{
            Label:       %q,
            Placeholder: "api-gateway",
        })
    })
    c.Key("peer-host")
    ui.Box(c).Width(132).Children(func() {
        input.Input(c, &host, input.Options{Label: %q, Placeholder: "127.0.0.1"})
    })
    button.Button(c, %q, button.Options{}).OnClick(func() {
        if alias == "" {
            alias = "api-gateway"
        } else {
            alias = ""
        }
    })
})

// FloatInside keeps the raised label inside a 52 DIP frame with zero vertical overhang.
c.Key("contained-note")
input.FloatInput(c, &note, input.FloatOptions{
    Label:       %q,
    Placeholder: "mobile-checkout",
    Help:        %q,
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
	return fmt.Sprintf(`c.Key("workspace-filter")
input.FloatInput(c, &query, input.FloatOptions{
    Label:       %q,
    Placeholder: %q,
    Icon:        icons.Search(),
})

// Mounted with an existing value: label starts elevated immediately.
c.Key("recipient")
input.FloatInput(c, &recipient, input.FloatOptions{
    Label:       %q,
    Placeholder: %q,
    Icon:        icons.Mail(),
})`,
		floatInputCopy(locale, "SearchLabel"),
		floatInputCopy(locale, "SearchPlaceholder"),
		floatInputCopy(locale, "RecipientLabel"),
		floatInputCopy(locale, "RecipientPlaceholder"),
	)
}

func (d *floatInputDemo) passwordSource(locale string) string {
	return fmt.Sprintf(`// passphrase and reveal belong to the retained host model.
c.Key("passphrase")
input.FloatInput(c, &passphrase, input.FloatOptions{
    Label:       %q,
    Placeholder: %q,
    Help:        %q,
    Icon:        icons.Lock(),
    Password:    true,
    Reveal:      &reveal,
    Disabled:    %t,
    ReadOnly:    %t,
    Invalid:     %t,
})`,
		floatInputCopy(locale, "PasswordLabel"),
		floatInputCopy(locale, "PasswordPlaceholder"),
		floatInputCopy(locale, "PasswordHelp"),
		d.PasswordDis, d.PasswordRO, d.PasswordInv,
	)
}

func floatInputStatesSource(locale string) string {
	return fmt.Sprintf(`c.Key("webhook")
input.FloatInput(c, &webhook, input.FloatOptions{
    Label: %q,
    Error: %q,
})

c.Key("region")
input.FloatInput(c, &region, input.FloatOptions{
    Label:    %q,
    Help:     %q,
    ReadOnly: true,
})

c.Key("archive")
input.FloatInput(c, &archive, input.FloatOptions{
    Label:    %q,
    Disabled: true,
})

c.Key("long-label")
input.FloatInput(c, &identifier, input.FloatOptions{
    Label:       %q,
    Placeholder: %q,
    Icon:        icons.Globe(),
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

func renderFloatInputPreview(c *ui.Context, d *floatInputDemo) {
	ui.Column(c).Width(260).MaxWidthPercent(100).MinWidth(0).Padding(theme.SpaceTight, 0, 0, 0).Children(func() {
		c.Key("float-preview")
		input.FloatInput(c, &d.Basic, input.FloatOptions{
			Label:       floatInputCopy(c.Locale(), "PreviewLabel"),
			Placeholder: "mila-ui",
			Icon:        icons.Search(),
		})
	})
}

func (s *State) floatInputSections() []documentSection {
	d := &s.FloatInputs.Form
	if s.Browser.ModuleStageOnly {
		d = &s.FloatInputs.Module
	}
	return []documentSection{
		{
			ID:    "float-input-basic",
			Title: floatInputCopy(s.locale, "BasicTitle"),
			Body: func(c *ui.Context, width float32) {
				locale := c.Locale()
				if !s.Browser.ModuleStageOnly {
					ui.Text(c, floatInputCopy(locale, "BasicDescription")).
						FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
				}
				previewWidth := min(float32(420), max(float32(0), width-48))
				s.documentExample(c, documentExampleOptions{
					ID:    floatInputID,
					Label: floatInputCopy(locale, "BasicTitle"),
					Code:  d.basicSource(locale),
					Preview: func() {
						ui.Column(c).Width(previewWidth).MinWidth(0).Padding(theme.SpaceTight, 0, 0, 0).Children(func() {
							errText := ""
							if d.Invalid {
								errText = floatInputCopy(locale, "BasicError")
							}
							c.Key("basic")
							input.FloatInput(c, &d.Basic, input.FloatOptions{
								Label:        floatInputCopy(locale, "BasicLabel"),
								Placeholder:  floatInputCopy(locale, "BasicPlaceholder"),
								Help:         floatInputCopy(locale, "BasicHelp"),
								Error:        errText,
								Style:        d.resolvedStyle(),
								Appearance:   d.resolvedAppearance(),
								Disabled:     d.Disabled,
								ReadOnly:     d.ReadOnly,
								Invalid:      d.Invalid,
								ReduceMotion: d.ReduceMotion,
							})
						})
					},
					Settings: func() {
						ui.Column(c).FillWidth().MinWidth(0).Gap(12).Children(func() {
							ui.Row(c).Wrap().AlignItems(ui.Center).Gap(12).Children(func() {
								c.Key("style")
								segmented.Segmented(c, &d.Style, []segmented.SegmentOption{
									{ID: "notch", Label: floatInputCopy(locale, "StyleNotch")},
									{ID: "inside", Label: floatInputCopy(locale, "StyleInside")},
								}, segmented.Options{
									Label:        floatInputCopy(locale, "StyleLabel"),
									Size:         button.Small,
									ReduceMotion: d.ReduceMotion,
								})
								c.Key("appearance")
								segmented.Segmented(c, &d.Appearance, []segmented.SegmentOption{
									{ID: "outlined", Label: floatInputCopy(locale, "AppearanceOutlined")},
									{ID: "filled", Label: floatInputCopy(locale, "AppearanceFilled")},
									{ID: "underlined", Label: floatInputCopy(locale, "AppearanceUnderlined")},
								}, segmented.Options{
									Label:        floatInputCopy(locale, "AppearanceLabel"),
									Size:         button.Small,
									ReduceMotion: d.ReduceMotion,
								})
							})
							ui.Row(c).Wrap().AlignItems(ui.Center).Gap(16).Children(func() {
								checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: floatInputCopy(locale, "OptDisabled")})
								checkbox.Checkbox(c, &d.ReadOnly, checkbox.Options{Label: floatInputCopy(locale, "OptReadOnly")})
								checkbox.Checkbox(c, &d.Invalid, checkbox.Options{Label: floatInputCopy(locale, "OptInvalid")})
								checkbox.Checkbox(c, &d.ReduceMotion, checkbox.Options{Label: floatInputCopy(locale, "OptReduced")})
								button.Button(c, floatInputCopy(locale, "Prefill"), button.Options{
									Style: button.Style{Size: button.Small, Disabled: d.Disabled},
								}).OnClick(func() { d.Basic = "team@example.com" })
								button.Button(c, floatInputCopy(locale, "Clear"), button.Options{
									Style: button.Style{Variant: button.Quiet, Size: button.Small, Disabled: d.Disabled || d.Basic == ""},
								}).OnClick(func() { d.Basic = "" })
							})
						})
					},
					Feedback: func() {
						msg := floatInputCopy(locale, "FeedbackEmpty")
						if d.Basic != "" {
							msg = floatInputCopy(locale, "FeedbackPopulated", map[string]any{"value": d.Basic})
						}
						ui.Text(c, msg).FontSize(theme.TokensOf(c).Typography.Body).TextColor(theme.TokensFor(c.Theme()).Text.Secondary).
							LineHeight(1.6).Role(ui.RoleStatus)
					},
				})
			},
		},
		{
			ID:    "float-input-styles",
			Title: floatInputCopy(s.locale, "StylesTitle"),
			Body: func(c *ui.Context, width float32) {
				locale := c.Locale()
				if !s.Browser.ModuleStageOnly {
					ui.Text(c, floatInputCopy(locale, "StylesDescription")).
						FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
				}
				previewWidth := min(float32(520), max(float32(0), width-48))
				s.documentExample(c, documentExampleOptions{
					ID:    "float-input-styles",
					Label: floatInputCopy(locale, "StylesTitle"),
					Code:  floatInputStylesSource(locale),
					Preview: func() {
						ui.Column(c).Width(previewWidth).MinWidth(0).Padding(theme.SpaceTight, 0, 0, 0).Gap(16).Children(func() {
							ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
								c.Key("row-alias")
								ui.Box(c).Grow(1).MinWidth(0).Children(func() {
									input.FloatInput(c, &d.RowAlias, input.FloatOptions{
										Label:       floatInputCopy(locale, "RowAliasLabel"),
										Placeholder: "api-gateway",
									})
								})
								if previewWidth >= 360 {
									c.Key("row-host")
									ui.Box(c).Width(132).Children(func() {
										input.Input(c, &d.RowHost, input.Options{
											Label:       floatInputCopy(locale, "RowPeerLabel"),
											Placeholder: "127.0.0.1",
										})
									})
								}
								c.Key("row-action")
								button.Button(c, floatInputCopy(locale, "RowAction"), button.Options{}).
									OnClick(func() {
										if d.RowAlias == "" {
											d.RowAlias = "api-gateway"
										} else {
											d.RowAlias = ""
										}
									})
							})
							c.Key("style-inside")
							input.FloatInput(c, &d.InsideNote, input.FloatOptions{
								Label:       floatInputCopy(locale, "InsideNoteLabel"),
								Placeholder: "mobile-checkout",
								Help:        floatInputCopy(locale, "InsideNoteHelp"),
								Style:       input.FloatInside,
							})
						})
					},
				})
			},
		},
		{
			ID:    "float-input-icon-preset",
			Title: floatInputCopy(s.locale, "IconPresetTitle"),
			Body: func(c *ui.Context, width float32) {
				locale := c.Locale()
				if !s.Browser.ModuleStageOnly {
					ui.Text(c, floatInputCopy(locale, "IconPresetDescription")).
						FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
				}
				previewWidth := min(float32(420), max(float32(0), width-48))
				s.documentExample(c, documentExampleOptions{
					ID:    "float-input-icon-preset",
					Label: floatInputCopy(locale, "IconPresetTitle"),
					Code:  floatInputIconPresetSource(locale),
					Preview: func() {
						ui.Column(c).Width(previewWidth).MinWidth(0).Padding(theme.SpaceTight, 0, 0, 0).Gap(16).Children(func() {
							c.Key("icon-search")
							input.FloatInput(c, &d.Search, input.FloatOptions{
								Label:       floatInputCopy(locale, "SearchLabel"),
								Placeholder: floatInputCopy(locale, "SearchPlaceholder"),
								Icon:        icons.Search(),
							})
							c.Key("icon-recipient")
							input.FloatInput(c, &d.Recipient, input.FloatOptions{
								Label:       floatInputCopy(locale, "RecipientLabel"),
								Placeholder: floatInputCopy(locale, "RecipientPlaceholder"),
								Icon:        icons.Mail(),
							})
						})
					},
				})
			},
		},
		{
			ID:    "float-input-password",
			Title: floatInputCopy(s.locale, "PasswordTitle"),
			Body: func(c *ui.Context, width float32) {
				locale := c.Locale()
				if !s.Browser.ModuleStageOnly {
					ui.Text(c, floatInputCopy(locale, "PasswordDescription")).
						FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
				}
				previewWidth := min(float32(420), max(float32(0), width-48))
				s.documentExample(c, documentExampleOptions{
					ID:    "float-input-password",
					Label: floatInputCopy(locale, "PasswordTitle"),
					Code:  d.passwordSource(locale),
					Preview: func() {
						ui.Column(c).Width(previewWidth).MinWidth(0).Padding(theme.SpaceTight, 0, 0, 0).Children(func() {
							c.Key("password")
							input.FloatInput(c, &d.Password, input.FloatOptions{
								Label:       floatInputCopy(locale, "PasswordLabel"),
								Placeholder: floatInputCopy(locale, "PasswordPlaceholder"),
								Help:        floatInputCopy(locale, "PasswordHelp"),
								Icon:        icons.Lock(),
								Password:    true,
								Reveal:      &d.PasswordReveal,
								Disabled:    d.PasswordDis,
								ReadOnly:    d.PasswordRO,
								Invalid:     d.PasswordInv,
							})
						})
					},
					Settings: func() {
						ui.Row(c).Wrap().AlignItems(ui.Center).Gap(16).Children(func() {
							checkbox.Checkbox(c, &d.PasswordDis, checkbox.Options{Label: floatInputCopy(locale, "OptDisabled")})
							checkbox.Checkbox(c, &d.PasswordRO, checkbox.Options{Label: floatInputCopy(locale, "OptReadOnly")})
							checkbox.Checkbox(c, &d.PasswordInv, checkbox.Options{Label: floatInputCopy(locale, "OptInvalid")})
						})
					},
				})
			},
		},
		{
			ID:    "float-input-states",
			Title: floatInputCopy(s.locale, "StatesTitle"),
			Body: func(c *ui.Context, width float32) {
				locale := c.Locale()
				if !s.Browser.ModuleStageOnly {
					ui.Text(c, floatInputCopy(locale, "StatesDescription")).
						FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
				}
				previewWidth := min(float32(420), max(float32(0), width-48))
				s.documentExample(c, documentExampleOptions{
					ID:    "float-input-states",
					Label: floatInputCopy(locale, "StatesTitle"),
					Code:  floatInputStatesSource(locale),
					Preview: func() {
						ui.Column(c).Width(previewWidth).MinWidth(0).Padding(theme.SpaceTight, 0, 0, 0).Gap(16).Children(func() {
							c.Key("state-error")
							input.FloatInput(c, &d.Webhook, input.FloatOptions{
								Label: floatInputCopy(locale, "WebhookLabel"),
								Error: floatInputCopy(locale, "WebhookError"),
							})
							c.Key("state-readonly")
							input.FloatInput(c, &d.Region, input.FloatOptions{
								Label:    floatInputCopy(locale, "RegionLabel"),
								Help:     floatInputCopy(locale, "RegionHelp"),
								ReadOnly: true,
							})
							c.Key("state-disabled")
							input.FloatInput(c, &d.Archive, input.FloatOptions{
								Label:    floatInputCopy(locale, "ArchiveLabel"),
								Disabled: true,
							})
							c.Key("state-long")
							input.FloatInput(c, &d.LongValue, input.FloatOptions{
								Label:       floatInputCopy(locale, "LongLabel"),
								Placeholder: floatInputCopy(locale, "LongPlaceholder"),
								Icon:        icons.Globe(),
							})
						})
					},
				})
			},
		},
		{
			ID:    "float-input-contract",
			Title: floatInputCopy(s.locale, "ContractTitle"),
			Body: func(c *ui.Context, width float32) {
				ui.Text(c, floatInputCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
			},
		},
		{
			ID:    "float-input-api",
			Title: "API",
			Body: func(c *ui.Context, width float32) {
				ui.Text(c, "FloatInput(c, value *string, FloatOptions) → ui.Element").
					Font(theme.TokensOf(c).Typography.MonoFont).FontSize(theme.TokensOf(c).Typography.Label).Selectable()
				ui.Text(c, floatInputCopy(c.Locale(), "API")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
			},
		},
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
		sourceFile:       "input_float.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.floatInputSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.floatInputSections() },
	}
}
