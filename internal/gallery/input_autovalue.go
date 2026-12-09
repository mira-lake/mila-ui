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
	autoValueInputID   = "input-autovalue"
	autoValueInputPage = 831
)

var autoValueDemoSuffixes = []string{"amber-tide", "cobalt-moss", "quiet-ridge", "silver-pine"}

type autoValueInputCodeKey struct {
	locale                           string
	autoVal                          string
	appearance                       input.InputAppearance
	monospace                        bool
	disabled, readOnly, invalid, red bool
}

type autoValueInputDemo struct {
	Value        string
	AutoIndex    int
	Appearance   string
	Monospace    bool
	Disabled     bool
	ReadOnly     bool
	Invalid      bool
	ReduceMotion bool

	code exampleCodeCache[autoValueInputCodeKey]
}

type autoValueInputFamily struct {
	Form, Module, Preview autoValueInputDemo
}

func newAutoValueInputDemo() autoValueInputDemo {
	return autoValueInputDemo{
		Appearance: "outlined",
		Monospace:  true,
	}
}

func newAutoValueInputFamily() autoValueInputFamily {
	return autoValueInputFamily{
		Form:    newAutoValueInputDemo(),
		Module:  newAutoValueInputDemo(),
		Preview: newAutoValueInputDemo(),
	}
}

func autoValueInputCopy(locale, key string, args ...map[string]any) string {
	return galleryText(locale, "autoValueInput"+key, args...)
}

func (d *autoValueInputDemo) autoValue() string {
	idx := d.AutoIndex % len(autoValueDemoSuffixes)
	if idx < 0 {
		idx += len(autoValueDemoSuffixes)
	}
	return "sa-" + autoValueDemoSuffixes[idx]
}

func (d *autoValueInputDemo) resolvedAppearance() input.InputAppearance {
	switch d.Appearance {
	case "filled":
		return input.InputFilled
	case "underlined":
		return input.InputUnderlined
	default:
		return input.InputOutlined
	}
}

func (d *autoValueInputDemo) source(locale string) string {
	app := d.resolvedAppearance()
	autoVal := d.autoValue()
	key := autoValueInputCodeKey{
		locale:     locale,
		autoVal:    autoVal,
		appearance: app,
		monospace:  d.Monospace,
		disabled:   d.Disabled,
		readOnly:   d.ReadOnly,
		invalid:    d.Invalid,
		red:        d.ReduceMotion,
	}
	return d.code.get(key, func() string {
		var b strings.Builder
		b.WriteString("// Retain branch on the host; empty string means automatic mode.\n")
		b.WriteString("c.Key(\"branch-name\")\n")
		b.WriteString("input.AutoValue(c, &branch, input.AutoValueOptions{\n")
		fmt.Fprintf(&b, "    Label:        %q,\n", autoValueInputCopy(locale, "FieldLabel"))
		fmt.Fprintf(&b, "    AutoValue:    %q,\n", autoVal)
		fmt.Fprintf(&b, "    BadgeLabel:   %q,\n", autoValueInputCopy(locale, "Badge"))
		b.WriteString("    SeedText:     \"sa-\",\n")
		fmt.Fprintf(&b, "    ResetLabel:   %q,\n", autoValueInputCopy(locale, "ResetLabel"))
		b.WriteString("    Icon:         icons.GitBranchPlus(),\n")
		switch app {
		case input.InputFilled:
			b.WriteString("    Appearance:   input.InputFilled,\n")
		case input.InputUnderlined:
			b.WriteString("    Appearance:   input.InputUnderlined,\n")
		}
		if d.Monospace {
			b.WriteString("    Monospace:    true,\n")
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

func renderAutoValueInputPreview(c *ui.Context, d *autoValueInputDemo) {
	locale := c.Locale()
	ui.Column(c).Width(220).MinWidth(0).AlignItems(ui.Center).Children(func() {
		c.Key("autovalue-preview")
		input.AutoValue(c, &d.Value, input.AutoValueOptions{
			Label:      autoValueInputCopy(locale, "FieldLabel"),
			AutoValue:  d.autoValue(),
			BadgeLabel: autoValueInputCopy(locale, "Badge"),
			SeedText:   "sa-",
			Icon:       icons.GitBranchPlus(),
			Monospace:  true,
		})
	})
}

func (s *State) autoValueInputDetail() documentDetail {
	d := &s.AutoValueInputs.Form
	if s.Browser.ModuleStageOnly {
		d = &s.AutoValueInputs.Module
	}
	return documentDetail{
		Stages: []documentStage{
			{
				ID:    "usage",
				Title: autoValueInputCopy(s.locale, "UsageTitle"),
				Preview: func(c *ui.Context, width float32) {
					locale := c.Locale()
					tok := theme.TokensOf(c)
					stageW := min(float32(420), max(float32(0), width-48))
					autoVal := d.autoValue()
					ui.Column(c).Width(stageW).MinWidth(0).Gap(theme.SpaceControl).Children(func() {
						ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
							ui.Box(c).Grow(1).MinWidth(0).Children(func() {
								c.Key("autovalue-live")
								input.AutoValue(c, &d.Value, input.AutoValueOptions{
									Label:        autoValueInputCopy(locale, "FieldLabel"),
									AutoValue:    autoVal,
									BadgeLabel:   autoValueInputCopy(locale, "Badge"),
									SeedText:     "sa-",
									ResetLabel:   autoValueInputCopy(locale, "ResetLabel"),
									Icon:         icons.GitBranchPlus(),
									Appearance:   d.resolvedAppearance(),
									Monospace:    d.Monospace,
									Disabled:     d.Disabled,
									ReadOnly:     d.ReadOnly,
									Invalid:      d.Invalid,
									ReduceMotion: d.ReduceMotion,
								})
							})
							c.Key("autovalue-reroll")
							button.Button(c, autoValueInputCopy(locale, "Reroll"), button.Options{
								Icon: icons.RefreshCw(),
								Style: button.Style{
									Variant:      button.Neutral,
									ReduceMotion: d.ReduceMotion,
								},
							}).OnClick(func() {
								d.AutoIndex++
							})
						})

						feedback := autoValueInputCopy(locale, "FeedbackAuto", map[string]any{"value": autoVal})
						if d.Value != "" {
							feedback = autoValueInputCopy(locale, "FeedbackCustom", map[string]any{"value": d.Value})
						}
						tok.Typography.Apply(ui.Text(c, feedback), theme.TextCaption).
							TextColor(tok.Text.Muted)
					})
				},
				Settings: func(c *ui.Context) {
					locale := c.Locale()
					ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
						ui.Row(c).Wrap().AlignItems(ui.Center).Gap(theme.SpaceControl).Children(func() {
							c.Key("autovalue-appearance")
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
							checkbox.Checkbox(c, &d.Monospace, checkbox.Options{Label: autoValueInputCopy(locale, "OptMonospace")})
							checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: floatInputCopy(locale, "OptDisabled")})
							checkbox.Checkbox(c, &d.ReadOnly, checkbox.Options{Label: floatInputCopy(locale, "OptReadOnly")})
							checkbox.Checkbox(c, &d.Invalid, checkbox.Options{Label: floatInputCopy(locale, "OptInvalid")})
							checkbox.Checkbox(c, &d.ReduceMotion, checkbox.Options{Label: floatInputCopy(locale, "OptReduced")})
						})
					})
				},
			},
		},
		Code: d.source(s.locale),
	}
}

func autoValueInputCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            autoValueInputPage,
		ID:               autoValueInputID,
		Name:             autoValueInputCopy("zh-Hans", "Name"),
		ShortName:        autoValueInputCopy("zh-Hans", "Name"),
		Purpose:          autoValueInputCopy("zh-Hans", "Purpose"),
		PurposeKey:       "autoValueInputPurpose",
		NavigationGroup:  "基础控件",
		NavigationModule: "输入框",
		Category:         "输入与选择",
		Topic:            "input",
		Guide:            "input",
		sourceFile:       "input_autovalue.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			s.renderDocumentDetail(c, s.autoValueInputDetail(), size.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.autoValueInputDetail() },
	}
}
