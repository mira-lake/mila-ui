package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/numberinput"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	autoValueInputID   = "input-autovalue"
	autoValueInputPage = 831
)

var autoValueDemoSuffixes = []string{"amber-tide", "cobalt-moss", "quiet-ridge", "silver-pine"}

type autoValueInputDemo struct {
	Value        *ui.Signal[string]
	AutoIndex    *ui.Signal[int]
	Appearance   *ui.Signal[string]
	Monospace    *ui.Signal[bool]
	Disabled     *ui.Signal[bool]
	ReadOnly     *ui.Signal[bool]
	Invalid      *ui.Signal[bool]
	ReduceMotion *ui.Signal[bool]
}

type autoValueInputFamily struct {
	initialized           bool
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

func (f *autoValueInputFamily) ensure() *autoValueInputFamily {
	if f.initialized {
		return f
	}
	*f = autoValueInputFamily{
		Form:    newAutoValueInputDemo(),
		Module:  newAutoValueInputDemo(),
		Preview: newAutoValueInputDemo(),
	}
	f.initialized = true
	return f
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

func (d *autoValueInputDemo) resetLabel(locale string) string {
	return autoValueInputCopy(locale, "ResetLabel", map[string]any{"value": d.autoValue()})
}

func (d *autoValueInputDemo) feedback(locale string, editing, narrow bool) string {
	// AutoValue binds an empty string for both blank and seed-only drafts.
	// A typed name can match the candidate and still be a custom value.
	auto := d.Value.Get() == ""
	locked := d.ReadOnly.Get() || d.Disabled.Get()
	key := "FeedbackCustom"
	switch {
	case auto && !editing && narrow:
		key = "FeedbackAutoCompact"
	case auto && locked:
		return autoValueInputCopy(locale, "FeedbackAutoLocked")
	case locked:
		key = "FeedbackCustomLocked"
	case editing && auto:
		key = "FeedbackFallback"
	case editing:
		key = "FeedbackEditing"
	case auto:
		return autoValueInputCopy(locale, "FeedbackAuto")
	}
	return autoValueInputCopy(locale, key, map[string]any{"value": d.autoValue()})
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

func renderAutoValueInputPreview(d *autoValueInputDemo) {
	c := ui.Current()

	ui.Column().Style(style.Width(220), style.MinWidth(0), style.Align(style.Center)).Children(func() {
		numberinput.AutoValue(d.Value, numberinput.AutoValueOptions{
			Label:      func() string { return autoValueInputCopy(c.Locale(), "FieldLabel") },
			AutoValue:  d.autoValue,
			BadgeLabel: func() string { return autoValueInputCopy(c.Locale(), "Badge") },
			SeedText:   prop.Str("sa-"),
			ResetLabel: func() string { return d.resetLabel(c.Locale()) },
			Icon:       icons.GitBranchPlus,
			Monospace:  true,
		})
	})
}

func (s *State) autoValueInputDetail() documentDetail {
	s.AutoValueInputs.ensure()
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
						var field ui.Element
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceTight)).Children(func() {
							field = ui.Box().Style(style.Grow(1), style.MinWidth(0))
							field.Children(func() {
								type autoValueConfig struct {
									appearance input.Appearance
									monospace  bool
								}
								theme.WithReducedMotion(d.ReduceMotion, func() {
									ui.DynamicOn(func() autoValueConfig {
										return autoValueConfig{
											appearance: d.resolvedAppearance(),
											monospace:  d.Monospace.Get(),
										}
									}, func(cfg autoValueConfig) {
										numberinput.AutoValue(d.Value, numberinput.AutoValueOptions{
											Label:      func() string { return autoValueInputCopy(c.Locale(), "FieldLabel") },
											AutoValue:  d.autoValue,
											BadgeLabel: func() string { return autoValueInputCopy(c.Locale(), "Badge") },
											SeedText:   prop.Str("sa-"),
											ResetLabel: func() string { return d.resetLabel(c.Locale()) },
											Icon:       icons.GitBranchPlus,
											Appearance: cfg.appearance,
											Monospace:  cfg.monospace,
											ReadOnly:   d.ReadOnly.Get,
											Invalid:    d.Invalid.Get,
										}).Disabled(d.Disabled.Get)
									})
								}).Style(style.Width(style.Fill), style.MinWidth(0))
							})
							button.Button(func() string { return autoValueInputCopy(c.Locale(), "Reroll") }, button.Options{
								Icon: icons.RefreshCw,
								Style: button.Style{
									Variant: button.Neutral,
								},
							}).OnClick(func() {
								d.AutoIndex.Set(d.AutoIndex.Peek() + 1)
							})
						})

						// Tab can retire the editor before its ancestors hear the blur.
						// Recheck once after traversal, including when a shortcut consumes Tab.
						traversal := ui.NewSignal(struct{}{})
						mount.ObserveInput(field, func(ev ui.InputEvent) {
							if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyTab && ev.Mods&^ui.Shift == 0 {
								c.Post(func() {
									if field.Valid() {
										traversal.Notify()
									}
								})
							}
						})
						editing := ui.NewMemo(func() bool {
							traversal.Get()
							return field.FocusWithin() && c.FocusTakesText()
						})
						size := field.Size()
						// Show the full name below the field when the icon and badge
						// crowd it. A zero width means the field has yet to be laid out.
						narrow := ui.NewMemo(func() bool {
							w := size.Get().Width
							return w > 0 && w < 220
						})
						ui.Text(func() string {
							return d.feedback(c.Locale(), editing.Get(), narrow.Get())
						}).Style(theme.TextRoleStyle(theme.TextCaption), paintutil.MutedText(tok))
					})
				},
				Settings: func() {
					c := ui.Current()

					ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).Children(func() {
						ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.SpaceControl)).Children(func() {
							galleryWithReduced(d.ReduceMotion, func() {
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
							checkbox.Checkbox(d.Monospace, checkbox.Options{Label: func() string { return autoValueInputCopy(c.Locale(), "OptMonospace") }})
							checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return floatInputCopy(c.Locale(), "OptDisabled") }})
							checkbox.Checkbox(d.ReadOnly, checkbox.Options{Label: func() string { return floatInputCopy(c.Locale(), "OptReadOnly") }})
							checkbox.Checkbox(d.Invalid, checkbox.Options{Label: func() string { return floatInputCopy(c.Locale(), "OptInvalid") }})
							checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: func() string { return floatInputCopy(c.Locale(), "OptReduced") }})
						})
					})
				},
			},
		},
		Code: compiledExample("NumberInput-02"),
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
		sections:         func(s *State) documentDetail { return s.autoValueInputDetail() },
	}
}
