package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
	appearance                       input.Appearance
	monospace                        bool
	disabled, readOnly, invalid, red bool
}

type autoValueInputDemo struct {
	Value        *ui.Signal[string]
	AutoIndex    *ui.Signal[int]
	Appearance   *ui.Signal[string]
	Monospace    *ui.Signal[bool]
	Disabled     *ui.Signal[bool]
	ReadOnly     *ui.Signal[bool]
	Invalid      *ui.Signal[bool]
	ReduceMotion *ui.Signal[bool]

	code exampleCodeCache
}

type autoValueInputFamily struct {
	Form, Module, Preview autoValueInputDemo
}

func newAutoValueInputDemo() autoValueInputDemo {
	return autoValueInputDemo{
		Value:        ui.NewSignal(""),
		AutoIndex:    ui.NewSignal(0),
		Appearance:   ui.NewSignal("outlined"),
		Monospace:    ui.NewSignal(true),
		Disabled:     ui.NewSignal(false),
		ReadOnly:     ui.NewSignal(false),
		Invalid:      ui.NewSignal(false),
		ReduceMotion: ui.NewSignal(false),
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
	idx := d.AutoIndex.Get() % len(autoValueDemoSuffixes)
	if idx < 0 {
		idx += len(autoValueDemoSuffixes)
	}
	return "sa-" + autoValueDemoSuffixes[idx]
}

func (d *autoValueInputDemo) resolvedAppearance() input.Appearance {
	switch d.Appearance.Get() {
	case "filled":
		return input.Filled
	case "underlined":
		return input.Underlined
	default:
		return input.Outlined
	}
}

func (d *autoValueInputDemo) source(locale string) string {
	app := d.resolvedAppearance()
	autoVal := d.autoValue()
	key := autoValueInputCodeKey{
		locale:     locale,
		autoVal:    autoVal,
		appearance: app,
		monospace:  d.Monospace.Get(),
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
		b.WriteString("branch := ui.NewSignal(\"\") // Empty selects automatic mode.\n")

		b.WriteString("input.AutoValue(branch, input.AutoValueOptions{\n")
		fmt.Fprintf(&b, "    Label:        %q,\n", autoValueInputCopy(locale, "FieldLabel"))
		fmt.Fprintf(&b, "    AutoValue:    %q,\n", autoVal)
		fmt.Fprintf(&b, "    BadgeLabel:   %q,\n", autoValueInputCopy(locale, "Badge"))
		b.WriteString("    SeedText:     \"sa-\",\n")
		fmt.Fprintf(&b, "    ResetLabel:   %q,\n", autoValueInputCopy(locale, "ResetLabel"))
		b.WriteString("    Icon:         icons.GitBranchPlus(),\n")
		switch app {
		case input.Filled:
			b.WriteString("    Appearance:   input.Filled,\n")
		case input.Underlined:
			b.WriteString("    Appearance:   input.Underlined,\n")
		}
		if d.Monospace.Get() {
			b.WriteString("    Monospace:    true,\n")
		}
		if d.Disabled.Get() {
			b.WriteString("    Disabled:     true,\n")
		}
		if d.ReadOnly.Get() {
			b.WriteString("    ReadOnly:     true,\n")
		}
		if d.Invalid.Get() {
			b.WriteString("    Invalid:      true,\n")
		}
		if d.ReduceMotion.Get() {
			b.WriteString("    ReduceMotion: true,\n")
		}
		b.WriteString("})")
		return b.String()
	})
}

func renderAutoValueInputPreview(d *autoValueInputDemo) {
	c := ui.Current()

	ui.Column().Style(style.Width(220), style.MinWidth(0), style.Align(style.Center)).Children(func() {
		input.AutoValue(d.Value, input.AutoValueOptions{
			LabelFunc:      func() string { return autoValueInputCopy(c.Locale(), "FieldLabel") },
			AutoValueFunc:  d.autoValue,
			BadgeLabelFunc: func() string { return autoValueInputCopy(c.Locale(), "Badge") },
			SeedText:       "sa-",
			Icon:           icons.GitBranchPlus(),
			Monospace:      true,
		})
	})
}

func (s *State) autoValueInputDetail() documentDetail {
	d := &s.AutoValueInputs.Form
	module := s.Browser.ModuleStageOnly
	if module {
		d = &s.AutoValueInputs.Module
	}
	return documentDetail{
		Stages: []documentStage{
			{
				ID:    "usage",
				Title: autoValueInputCopy(s.locale, "UsageTitle"),
				Preview: func(float32) {
					c := ui.Current()

					tok := theme.TokensOf()
					inputPreviewColumn(420, module).Style(style.Gap(theme.SpaceControl)).Children(func() {
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceTight)).Children(func() {
							ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
								input.AutoValue(d.Value, input.AutoValueOptions{
									LabelFunc:        func() string { return autoValueInputCopy(c.Locale(), "FieldLabel") },
									AutoValueFunc:    d.autoValue,
									BadgeLabelFunc:   func() string { return autoValueInputCopy(c.Locale(), "Badge") },
									SeedText:         "sa-",
									ResetLabelFunc:   func() string { return autoValueInputCopy(c.Locale(), "ResetLabel") },
									Icon:             icons.GitBranchPlus(),
									AppearanceFunc:   d.resolvedAppearance,
									MonospaceFunc:    d.Monospace.Get,
									DisabledFunc:     d.Disabled.Get,
									ReadOnlyFunc:     d.ReadOnly.Get,
									InvalidFunc:      d.Invalid.Get,
									ReduceMotionFunc: d.ReduceMotion.Get,
								})
							})
							button.Button(func() string { return autoValueInputCopy(c.Locale(), "Reroll") }, button.Options{
								Icon: icons.RefreshCw(),
								Style: button.Style{
									Variant:          button.Neutral,
									ReduceMotionFunc: d.ReduceMotion.Get,
								},
							}).OnClick(func() {
								d.AutoIndex.Set(d.AutoIndex.Peek() + 1)
							})
						})

						ui.Text(func() string {
							if value := d.Value.Get(); value != "" {
								return autoValueInputCopy(c.Locale(), "FeedbackCustom", map[string]any{"value": value})
							}
							return autoValueInputCopy(c.Locale(), "FeedbackAuto", map[string]any{"value": d.autoValue()})
						}).Style(theme.TextRoleStyle(theme.TextCaption), paintutil.MutedText(tok))
					})
				},
				Settings: func() {
					c := ui.Current()

					ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).Children(func() {
						ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.SpaceControl)).Children(func() {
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
							checkbox.Checkbox(d.Monospace, checkbox.Options{LabelFunc: func() string { return autoValueInputCopy(c.Locale(), "OptMonospace") }})
							checkbox.Checkbox(d.Disabled, checkbox.Options{LabelFunc: func() string { return floatInputCopy(c.Locale(), "OptDisabled") }})
							checkbox.Checkbox(d.ReadOnly, checkbox.Options{LabelFunc: func() string { return floatInputCopy(c.Locale(), "OptReadOnly") }})
							checkbox.Checkbox(d.Invalid, checkbox.Options{LabelFunc: func() string { return floatInputCopy(c.Locale(), "OptInvalid") }})
							checkbox.Checkbox(d.ReduceMotion, checkbox.Options{LabelFunc: func() string { return floatInputCopy(c.Locale(), "OptReduced") }})
						})
					})
				},
			},
		},
		BuildCode: func() string { return d.source(s.locale) },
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
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.autoValueInputDetail(), size.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.autoValueInputDetail() },
	}
}
