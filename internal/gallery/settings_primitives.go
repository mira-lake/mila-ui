package gallery

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

var settingsPrimitiveIDs = []string{
	"settings-sections",
	"settings-subnav",
}

type settingsPrimitivesDemo struct {
	initialized bool

	// Settings-01: grouped/flat sections, 4 row types, surface comparison, quiet inline reset, nested rows, danger zone.
	surfaceMode       *ui.Signal[string] // "grouped" | "flat"
	autoSave          *ui.Signal[bool]
	notifyMode        *ui.Signal[string] // "balanced" | "quiet" | "all"
	contextBudget     *ui.Signal[float64]
	contextBudgetEdit settings.SliderEdit
	disclosureOpen    *ui.Signal[bool]
	overrideTelemetry *ui.Signal[bool]
	overrideFormat    *ui.Signal[bool]
	cacheCleared      *ui.Signal[bool]

	// Settings-02: SubNavLayout (sticky/bounded + flow), ContextSlot, PinnedStage.
	subNavMode      *ui.Signal[string] // "auto" | "vertical" | "horizontal"
	pinSubNav       *ui.Signal[bool]
	altProfile      *ui.Signal[bool]
	activeTab       *ui.Signal[string]
	reasoningEffort *ui.Signal[string] // "standard" | "high" | "max"
	temperature     *ui.Signal[float64]
	temperatureEdit settings.SliderEdit
	endpointOpen    *ui.Signal[bool]
	customEndpoint  *ui.Signal[bool]
	retryLimit      *ui.Signal[float64]
	streamKeepalive *ui.Signal[bool]
	pinnedPreview   *ui.Signal[bool]
	densityMode     *ui.Signal[string] // "comfortable" | "compact"
	fontScale       *ui.Signal[float64]
	fontScaleEdit   settings.SliderEdit
	highContrast    *ui.Signal[bool]
	showLineNumbers *ui.Signal[bool]
	cliAutoApprove  *ui.Signal[bool]
	cliShellHook    *ui.Signal[bool]

	previewKey theme.AppearanceOptions
	previewApp *theme.Appearance
}

func (d *settingsPrimitivesDemo) appearancePreview(opts theme.AppearanceOptions) *theme.Appearance {
	if d.previewApp != nil && d.previewKey == opts {
		return d.previewApp
	}
	d.previewKey = opts
	d.previewApp = theme.NewAppearance(opts)
	return d.previewApp
}

func (d *settingsPrimitivesDemo) ensureInit() {
	if d.initialized {
		return
	}
	d.initialized = true
	d.surfaceMode = ui.NewSignal("grouped")
	d.autoSave = ui.NewSignal(true)
	d.notifyMode = ui.NewSignal("balanced")
	d.contextBudget = ui.NewSignal(60.0)
	d.disclosureOpen = ui.NewSignal(false)
	d.overrideTelemetry = ui.NewSignal(false)
	d.overrideFormat = ui.NewSignal(true)
	d.cacheCleared = ui.NewSignal(false)
	d.subNavMode = ui.NewSignal("auto")
	d.pinSubNav = ui.NewSignal(false)
	d.altProfile = ui.NewSignal(false)
	d.activeTab = ui.NewSignal("models")
	d.reasoningEffort = ui.NewSignal("standard")
	d.temperature = ui.NewSignal(30.0)
	d.endpointOpen = ui.NewSignal(false)
	d.customEndpoint = ui.NewSignal(false)
	d.retryLimit = ui.NewSignal(2.0)
	d.streamKeepalive = ui.NewSignal(true)
	d.pinnedPreview = ui.NewSignal(true)
	d.densityMode = ui.NewSignal("comfortable")
	d.fontScale = ui.NewSignal(100.0)
	d.highContrast = ui.NewSignal(false)
	d.showLineNumbers = ui.NewSignal(true)
	d.cliAutoApprove = ui.NewSignal(false)
	d.cliShellHook = ui.NewSignal(true)
}

func (d *settingsPrimitivesDemo) generalModifiedCount() int {
	n := 0
	if !d.autoSave.Get() {
		n++
	}
	if d.notifyMode.Get() != "balanced" {
		n++
	}
	if math.Round(d.contextBudget.Get()) != 60 {
		n++
	}
	return n
}

func (d *settingsPrimitivesDemo) resetGeneral() {
	d.autoSave.Set(true)
	d.notifyMode.Set("balanced")
	d.contextBudget.Set(60)
}

func (d *settingsPrimitivesDemo) advancedModifiedCount() int {
	n := 0
	if d.overrideTelemetry.Get() {
		n++
	}
	if !d.overrideFormat.Get() {
		n++
	}
	return n
}

func (d *settingsPrimitivesDemo) resetAdvanced() {
	d.overrideTelemetry.Set(false)
	d.overrideFormat.Set(true)
}

func (d *settingsPrimitivesDemo) connModifiedCount() int {
	n := 0
	if math.Round(d.retryLimit.Get()) != 2 {
		n++
	}
	if !d.streamKeepalive.Get() {
		n++
	}
	return n
}

func (d *settingsPrimitivesDemo) resetConn() {
	d.retryLimit.Set(2)
	d.streamKeepalive.Set(true)
}

func (d *settingsPrimitivesDemo) modelsModifiedCount() int {
	n := 0
	if d.reasoningEffort.Get() != "standard" {
		n++
	}
	if math.Round(d.temperature.Get()) != 30 {
		n++
	}
	if d.customEndpoint.Get() {
		n++
	}
	return n
}

func (d *settingsPrimitivesDemo) resetModels() {
	d.reasoningEffort.Set("standard")
	d.temperature.Set(30)
	d.customEndpoint.Set(false)
}

func (d *settingsPrimitivesDemo) appearanceModifiedCount() int {
	n := 0
	if d.densityMode.Get() != "comfortable" {
		n++
	}
	if math.Round(d.fontScale.Get()) != 100 {
		n++
	}
	if d.highContrast.Get() {
		n++
	}
	if !d.showLineNumbers.Get() {
		n++
	}
	return n
}

func (d *settingsPrimitivesDemo) resetAppearance() {
	d.densityMode.Set("comfortable")
	d.fontScale.Set(100)
	d.highContrast.Set(false)
	d.showLineNumbers.Set(true)
}

func (d *settingsPrimitivesDemo) cliModifiedCount() int {
	n := 0
	if d.cliAutoApprove.Get() {
		n++
	}
	if !d.cliShellHook.Get() {
		n++
	}
	return n
}

func (d *settingsPrimitivesDemo) resetCLI() {
	d.cliAutoApprove.Set(false)
	d.cliShellHook.Set(true)
}

// Bind the catalog key in the window that owns the control.
func settingsLabel(key string) func() string {
	c := ui.Current()
	return func() string { return galleryText(c.Locale(), key) }
}

// A non-primary press can transfer capture to another button. Only accept a
// pointer release from a primary press here, with the button still enabled.
func settingsAction(btn ui.Element, action func()) {
	var probe ui.Element
	btn.Children(func() {
		probe = ui.Box().Style(s.Position(s.Absolute), s.Width(1), s.Height(1),
			s.Disabled(s.Skew(45, 45))).IgnoreInput(true).PassThrough(true).AccessHidden(true)
	})
	enabled := func() bool {
		_, _, ok := probe.WindowToLocal(0, 0)
		return ok
	}
	var held, focused, blocked bool
	btn.OnPointer(func(e ui.PointerEvent) {
		switch e.Kind {
		case ui.PointerPress:
			held = e.Button == 0 && enabled()
			focused, blocked = ui.Untrack(btn.Focused), false
		case ui.PointerRelease:
			blocked = e.Button == 0 && (!held || focused && !ui.Untrack(btn.Focused))
			held = false
		case ui.PointerCancel:
			held, blocked = false, false
		}
	})
	btn.ObserveInput(func(e ui.InputEvent) {
		if e.Kind == ui.InputKeyDown {
			blocked = false
		}
	})
	btn.OnClick(func() {
		if blocked {
			blocked = false
			return
		}
		if enabled() {
			action()
		}
	})
}

func settingsBar(key string, body func()) {
	ui.Row().Key(key).Style(
		s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(10), s.Padding(0, 0, 14),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Border.Hairline })),
		s.Align(s.Center), s.Justify(s.SpaceBetween),
	).Children(body)
}

func (d *settingsPrimitivesDemo) renderSectionsShowcase() {
	d.ensureInit()
	c := ui.Current()
	text := func(key string) string { return galleryText(c.Locale(), key) }
	surface := func() settings.SectionSurface {
		if d.surfaceMode.Get() == "flat" {
			return settings.SurfaceFlat
		}
		return settings.SurfaceGrouped
	}
	settings.Page(settings.PageOptions{MaxWidth: 780, Gap: 24}, func() {
		settingsBar("surface-bar", func() {
			segmented.Segmented(d.surfaceMode, func() []segmented.SegmentOption {
				return []segmented.SegmentOption{
					{ID: "grouped", Label: text("settingsDemoSurfaceGrouped")},
					{ID: "flat", Label: text("settingsDemoSurfaceFlat")},
				}
			}, segmented.Options{
				LabelFunc: settingsLabel("settingsDemoSurfaceLabel"),
				Size:      button.Small,
			}).Key("surface-seg")
			btn := button.Button(settingsLabel("settingsDemoSimulateEdits"), button.Options{
				Icon:  icons.SlidersHorizontal(),
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).Key("sample-modify")
			settingsAction(btn, func() {
				d.autoSave.Set(false)
				d.contextBudget.Set(85)
				d.overrideTelemetry.Set(true)
			})
		})

		settings.PageHeader(settings.PageHeaderOptions{
			TitleFunc:       settingsLabel("settingsDemoPageTitle"),
			ContextFunc:     settingsLabel("settingsDemoPageContext"),
			DescriptionFunc: settingsLabel("settingsDemoPageDesc"),
			DividerFunc:     func() bool { return surface() == settings.SurfaceFlat },
			Actions: func() {
				btn := button.Button(settingsLabel("settingsDemoResetAll"), button.Options{
					Icon: icons.RotateCcw(),
					Style: button.Style{
						Variant:      button.Quiet,
						Size:         button.Small,
						DisabledFunc: func() bool { return d.generalModifiedCount()+d.advancedModifiedCount() == 0 },
					},
				}).Key("reset-all")
				settingsAction(btn, func() {
					d.resetGeneral()
					d.resetAdvanced()
				})
			},
		}).Key("page-head")

		// Section 1: Standard Row + Segmented Row + StackedRow slider.
		settings.Section(settings.SectionOptions{
			TitleFunc:         settingsLabel("settingsDemoSecGeneral"),
			DescriptionFunc:   settingsLabel("settingsDemoSecGeneralDesc"),
			SurfaceFunc:       surface,
			ModifiedCountFunc: d.generalModifiedCount,
			OnReset:           d.resetGeneral,
		}, func(sc *settings.Scope) {
			sc.Row(settings.RowOptions{
				TitleFunc:       settingsLabel("settingsDemoAutoSave"),
				DescriptionFunc: settingsLabel("settingsDemoAutoSaveDesc"),
				BadgeFunc: func() string {
					if !d.autoSave.Get() {
						return text("settingsDemoBadgeWorkspace")
					}
					return ""
				},
				BadgeTone:    settings.ToneAccent,
				ModifiedFunc: func() bool { return !d.autoSave.Get() },
				OnReset:      func() { d.autoSave.Set(true) },
			}, func() {
				toggle.Switch(d.autoSave, toggle.SwitchOptions{
					LabelFunc: settingsLabel("settingsDemoAutoSave"),
				}).Key("sw")
			}).Key("auto-save")

			sc.Row(settings.RowOptions{
				TitleFunc:       settingsLabel("settingsDemoNotify"),
				DescriptionFunc: settingsLabel("settingsDemoNotifyDesc"),
				ModifiedFunc:    func() bool { return d.notifyMode.Get() != "balanced" },
				OnReset:         func() { d.notifyMode.Set("balanced") },
			}, func() {
				segmented.Segmented(d.notifyMode, func() []segmented.SegmentOption {
					return []segmented.SegmentOption{
						{ID: "quiet", Label: text("settingsDemoNotifyQuiet")},
						{ID: "balanced", Label: text("settingsDemoNotifyBalanced")},
						{ID: "all", Label: text("settingsDemoNotifyAll")},
					}
				}, segmented.Options{
					LabelFunc: settingsLabel("settingsDemoNotify"),
					Size:      button.Small,
				}).Key("seg")
			}).Key("notify")

			sc.StackedRow(settings.StackedRowOptions{
				TitleFunc:       settingsLabel("settingsDemoBudget"),
				DescriptionFunc: settingsLabel("settingsDemoBudgetDesc"),
				ValueFunc: func() string {
					return fmt.Sprintf("%d%%", int(math.Round(d.contextBudgetEdit.Preview(d.contextBudget.Get()))))
				},
				ModifiedFunc: func() bool { return math.Round(d.contextBudget.Get()) != 60 },
				OnReset:      func() { d.contextBudget.Set(60) },
			}, func() {
				d.contextBudgetEdit.ElasticSlider(d.contextBudget, 20, 100, slider.ElasticSliderOptions{
					LabelFunc: settingsLabel("settingsDemoBudget"),
					Step:      5,
					Slim:      true,
				}).Key("sl")
			}).Key("budget")
		}).Key("general")

		// Section 2: Progressive DisclosureRow + custom Block slot.
		settings.Section(settings.SectionOptions{
			TitleFunc:         settingsLabel("settingsDemoSecAdvanced"),
			SurfaceFunc:       surface,
			ModifiedCountFunc: d.advancedModifiedCount,
			OnReset:           d.resetAdvanced,
		}, func(sc *settings.Scope) {
			sc.DisclosureRow(d.disclosureOpen, settings.DisclosureRowOptions{
				TitleFunc:       settingsLabel("settingsDemoOverrides"),
				DescriptionFunc: settingsLabel("settingsDemoOverridesDesc"),
				SummaryFunc: func() string {
					if d.advancedModifiedCount() > 0 {
						return text("settingsDemoOverrideCustom")
					}
					return text("settingsDemoOverrideDefault")
				},
				ModifiedFunc: func() bool { return d.advancedModifiedCount() > 0 },
				OnReset:      d.resetAdvanced,
			}, func() {
				settings.Nested(func(sub *settings.Scope) {
					sub.Row(settings.RowOptions{
						TitleFunc:    settingsLabel("settingsDemoOverrideTelemetry"),
						ModifiedFunc: d.overrideTelemetry.Get,
						OnReset:      func() { d.overrideTelemetry.Set(false) },
					}, func() {
						toggle.Switch(d.overrideTelemetry, toggle.SwitchOptions{
							LabelFunc: settingsLabel("settingsDemoOverrideTelemetry"),
						}).Key("sw-tele")
					}).Key("ov-tele")
					sub.Row(settings.RowOptions{
						TitleFunc:    settingsLabel("settingsDemoOverrideFormat"),
						ModifiedFunc: func() bool { return !d.overrideFormat.Get() },
						OnReset:      func() { d.overrideFormat.Set(true) },
					}, func() {
						toggle.Switch(d.overrideFormat, toggle.SwitchOptions{
							LabelFunc: settingsLabel("settingsDemoOverrideFormat"),
						}).Key("sw-fmt")
					}).Key("ov-fmt")
				}).Key("override-items")
			}).Key("overrides")

			sc.Block(settings.BlockOptions{}, func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8), s.Align(s.Center),
					s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Text.Tertiary }))).Children(func() {
					ui.Icon(icons.Info()).Style(s.Width(14), s.Height(14), s.NoShrink(true)).AccessHidden(true)
					ui.Text(settingsLabel("settingsDemoBlockNote")).Style(s.LineHeight(1.45),
						theme.Style(func(t *theme.Tokens) s.Attr { return s.FontSize(t.Typography.Caption) }))
				})
			}).Key("note")
		}).Key("advanced")

		settings.Section(settings.SectionOptions{
			TitleFunc:       settingsLabel("settingsDemoSecDanger"),
			DescriptionFunc: settingsLabel("settingsDemoSecDangerDesc"),
			SurfaceFunc:     surface,
			Tone:            settings.ToneDanger,
		}, func(sc *settings.Scope) {
			sc.Row(settings.RowOptions{
				TitleFunc:       settingsLabel("settingsDemoClearCache"),
				DescriptionFunc: settingsLabel("settingsDemoClearCacheDesc"),
				BadgeFunc:       settingsLabel("settingsDemoBadgeDanger"),
				BadgeTone:       settings.ToneDanger,
				NoticeFunc: func() string {
					if d.cacheCleared.Get() {
						return text("settingsDemoClearCacheDone")
					}
					return text("settingsDemoClearCacheNotice")
				},
				NoticeToneFunc: func() settings.Tone {
					if d.cacheCleared.Get() {
						return settings.ToneAccent
					}
					return settings.ToneWarning
				},
			}, func() {
				btn := button.Button(settingsLabel("settingsDemoClearCacheAction"), button.Options{
					Icon: icons.Trash2(),
					Style: button.Style{
						Variant: button.Danger,
						Size:    button.Small,
					},
				}).Key("btn-clear-cache")
				settingsAction(btn, func() {
					d.cacheCleared.Set(true)
				})
			}).Key("clear-cache")
		}).Key("danger")
	})
}

func (d *settingsPrimitivesDemo) renderSubNavShowcase() {
	d.ensureInit()
	c := ui.Current()
	text := func(key string) string { return galleryText(c.Locale(), key) }
	orient := func() settings.SubNavOrientation {
		switch d.subNavMode.Get() {
		case "vertical":
			return settings.SubNavVertical
		case "horizontal":
			return settings.SubNavHorizontal
		default:
			return settings.SubNavAuto
		}
	}
	items := func() []settings.SubNavItem {
		return []settings.SubNavItem{
			{ID: "models", Label: text("settingsDemoTabModels"), Icon: icons.Sparkles(), Badge: "3", Modified: d.modelsModifiedCount()+d.connModifiedCount() > 0},
			{ID: "appearance", Label: text("settingsDemoTabAppearance"), Icon: icons.Palette(), Modified: d.appearanceModifiedCount() > 0},
			{ID: "account", Label: text("settingsDemoTabAccount"), Icon: icons.User()},
			{ID: "cli", Label: text("settingsDemoTabCLI"), Icon: icons.Terminal(), Modified: d.cliModifiedCount() > 0},
		}
	}
	pinLabel := func() string {
		if d.pinSubNav.Get() {
			return text("settingsDemoPinSubNavActive")
		}
		return text("settingsDemoPinSubNav")
	}
	profileLabel := func() string {
		if d.altProfile.Get() {
			return text("settingsDemoProfileAlt")
		}
		return text("settingsDemoProviderContext")
	}
	settings.Page(settings.PageOptions{MaxWidth: 920, Gap: 20}, func() {
		settingsBar("nav-mode-bar", func() {
			segmented.Segmented(d.subNavMode, func() []segmented.SegmentOption {
				return []segmented.SegmentOption{
					{ID: "auto", Label: text("settingsDemoOrientAuto")},
					{ID: "vertical", Label: text("settingsDemoOrientVertical")},
					{ID: "horizontal", Label: text("settingsDemoOrientHorizontal")},
				}
			}, segmented.Options{
				LabelFunc: settingsLabel("settingsDemoOrientLabel"),
				Size:      button.Small,
			}).Key("nav-orient")
			btn := button.Button(pinLabel, button.Options{
				IconFunc: func() *ui.SVG {
					if d.pinSubNav.Get() {
						return icons.Pin()
					}
					return icons.PinOff()
				},
				Style: button.Style{
					Variant: button.Neutral,
					Size:    button.Small,
				},
			}).Key("pin-subnav")
			settingsAction(btn, func() {
				d.pinSubNav.Set(!d.pinSubNav.Peek())
			})
		})

		settings.PageHeader(settings.PageHeaderOptions{
			TitleFunc:       settingsLabel("settingsDemoProviderTitle"),
			DescriptionFunc: settingsLabel("settingsDemoProviderDesc"),
			ContextSlot: func() {
				btn := button.Button(profileLabel, button.Options{
					Icon:    icons.CircleDot(),
					EndIcon: icons.ChevronDown(),
					Style: button.Style{
						Variant: button.Neutral,
						Size:    button.Compact,
						Pill:    true,
					},
				}).Key("profile-switch").Tooltip(settingsLabel("settingsDemoProfileSwitchTip"))
				settingsAction(btn, func() {
					d.altProfile.Set(!d.altProfile.Peek())
				})
			},
		}).Key("subnav-head")

		settings.SubNavLayout(d.activeTab, items, settings.SubNavOptions{
			LabelFunc:       settingsLabel("settingsDemoSubNavLabel"),
			OrientationFunc: orient,
			ViewportHeightFunc: func() float32 {
				if d.pinSubNav.Get() {
					return 440
				}
				return 0
			},
			PanelOwnsScrollFunc: func() bool { return d.pinSubNav.Get() && d.activeTab.Get() == "appearance" },
		}, func(activeID string) {
			switch activeID {
			case "appearance":
				d.renderAppearancePinnedPanel()
			case "account":
				d.renderAccountPanel()
			case "cli":
				d.renderCLIPanel()
			default:
				d.renderModelsPanel()
			}
		}).Key("subnav")
	})
}

func (d *settingsPrimitivesDemo) renderModelsPanel() {
	c := ui.Current()
	text := func(key string) string { return galleryText(c.Locale(), key) }
	settings.Section(settings.SectionOptions{
		TitleFunc:         settingsLabel("settingsDemoModelsSec"),
		DescriptionFunc:   settingsLabel("settingsDemoModelsSecDesc"),
		ModifiedCountFunc: d.modelsModifiedCount,
		OnReset:           d.resetModels,
	}, func(sc *settings.Scope) {
		sc.Row(settings.RowOptions{
			TitleFunc:       settingsLabel("settingsDemoEffort"),
			DescriptionFunc: settingsLabel("settingsDemoEffortDesc"),
			ModifiedFunc:    func() bool { return d.reasoningEffort.Get() != "standard" },
			OnReset:         func() { d.reasoningEffort.Set("standard") },
		}, func() {
			segmented.Segmented(d.reasoningEffort, func() []segmented.SegmentOption {
				return []segmented.SegmentOption{
					{ID: "standard", Label: text("settingsDemoEffortStandard")},
					{ID: "high", Label: text("settingsDemoEffortHigh")},
					{ID: "max", Label: text("settingsDemoEffortMax")},
				}
			}, segmented.Options{
				LabelFunc: settingsLabel("settingsDemoEffort"),
				Size:      button.Small,
			}).Key("seg")
		}).Key("effort")

		sc.StackedRow(settings.StackedRowOptions{
			TitleFunc:    settingsLabel("settingsDemoTemp"),
			ValueFunc:    func() string { return fmt.Sprintf("%.2f", d.temperatureEdit.Preview(d.temperature.Get())/100.0) },
			ModifiedFunc: func() bool { return math.Round(d.temperature.Get()) != 30 },
			OnReset:      func() { d.temperature.Set(30) },
		}, func() {
			d.temperatureEdit.ElasticSlider(d.temperature, 0, 100, slider.ElasticSliderOptions{
				LabelFunc: settingsLabel("settingsDemoTemp"),
				Step:      5,
				Slim:      true,
			}).Key("sl")
		}).Key("temp")

		sc.DisclosureRow(d.endpointOpen, settings.DisclosureRowOptions{
			TitleFunc:       settingsLabel("settingsDemoEndpoint"),
			DescriptionFunc: settingsLabel("settingsDemoEndpointDesc"),
			SummaryFunc: func() string {
				if d.customEndpoint.Get() {
					return text("settingsDemoEndpointCustom")
				}
				return text("settingsDemoEndpointDefault")
			},
			ModifiedFunc: d.customEndpoint.Get,
			OnReset:      func() { d.customEndpoint.Set(false) },
		}, func() {
			settings.Nested(func(sub *settings.Scope) {
				sub.Row(settings.RowOptions{
					TitleFunc: settingsLabel("settingsDemoEndpointToggle"),
					NoticeFunc: func() string {
						if d.customEndpoint.Get() {
							return text("settingsDemoRetryNotice")
						}
						return ""
					},
					NoticeTone:   settings.ToneDanger,
					ModifiedFunc: d.customEndpoint.Get,
					OnReset:      func() { d.customEndpoint.Set(false) },
				}, func() {
					toggle.Switch(d.customEndpoint, toggle.SwitchOptions{
						LabelFunc: settingsLabel("settingsDemoEndpointToggle"),
					}).Key("ep-sw")
				}).Key("ep-row")
			}).Key("ep-items")
		}).Key("endpoint")
	}).Key("models-sec")

	settings.Section(settings.SectionOptions{
		TitleFunc:         settingsLabel("settingsDemoSecConn"),
		DescriptionFunc:   settingsLabel("settingsDemoSecConnDesc"),
		ModifiedCountFunc: d.connModifiedCount,
		OnReset:           d.resetConn,
	}, func(sc *settings.Scope) {
		sc.StackedRow(settings.StackedRowOptions{
			TitleFunc:       settingsLabel("settingsDemoRetryLimit"),
			DescriptionFunc: settingsLabel("settingsDemoRetryLimitDesc"),
			ValueFunc:       func() string { return fmt.Sprintf("%d", int(math.Round(d.retryLimit.Get()))) },
			ModifiedFunc:    func() bool { return math.Round(d.retryLimit.Get()) != 2 },
			OnReset:         func() { d.retryLimit.Set(2) },
		}, func() {
			slider.Slider(d.retryLimit, 0, 5, slider.Options{
				LabelFunc: settingsLabel("settingsDemoRetryLimit"),
				Step:      1,
				Marks: []slider.SliderMark{
					{Value: 0, Label: "0"},
					{Value: 1, Label: "1"},
					{Value: 2, Label: "2"},
					{Value: 3, Label: "3"},
					{Value: 4, Label: "4"},
					{Value: 5, Label: "5"},
				},
			}).Key("sl")
		}).Key("retry")
		sc.Row(settings.RowOptions{
			TitleFunc:       settingsLabel("settingsDemoStreamKeepalive"),
			DescriptionFunc: settingsLabel("settingsDemoStreamKeepaliveDesc"),
			ModifiedFunc:    func() bool { return !d.streamKeepalive.Get() },
			OnReset:         func() { d.streamKeepalive.Set(true) },
		}, func() {
			toggle.Switch(d.streamKeepalive, toggle.SwitchOptions{
				LabelFunc: settingsLabel("settingsDemoStreamKeepalive"),
			}).Key("sw")
		}).Key("keepalive")
	}).Key("conn-sec")
}

func (d *settingsPrimitivesDemo) renderAppearancePinnedPanel() {
	c := ui.Current()
	text := func(key string) string { return galleryText(c.Locale(), key) }
	scale := ui.NewMemo(func() float64 { return d.fontScaleEdit.Preview(d.fontScale.Get()) })
	scaleLabel := func() string { return fmt.Sprintf("%d%%", int(math.Round(scale.Get()))) }
	settings.PinnedStage(d.pinnedPreview, settings.PinnedStageOptions{
		TitleFunc: settingsLabel("settingsDemoLivePreview"),
		StatusFunc: func() string {
			label := "settingsDemoDensityComfortable"
			if d.densityMode.Get() == "compact" {
				label = "settingsDemoDensityCompact"
			}
			return text(label) + " · " + scaleLabel()
		},
		Gap: 18, FillHeightFunc: d.pinSubNav.Get,
	}, func() {
		d.renderSettingsPreview(scale, scaleLabel)
	}, func() {
		settings.Section(settings.SectionOptions{
			TitleFunc:         settingsLabel("settingsDemoTabAppearance"),
			ModifiedCountFunc: d.appearanceModifiedCount,
			OnReset:           d.resetAppearance,
		}, func(sc *settings.Scope) {
			sc.Row(settings.RowOptions{
				TitleFunc:       settingsLabel("settingsDemoDensity"),
				DescriptionFunc: settingsLabel("settingsDemoDensityDesc"),
				ModifiedFunc:    func() bool { return d.densityMode.Get() != "comfortable" },
				OnReset:         func() { d.densityMode.Set("comfortable") },
			}, func() {
				segmented.Segmented(d.densityMode, func() []segmented.SegmentOption {
					return []segmented.SegmentOption{
						{ID: "comfortable", Label: text("settingsDemoDensityComfortable")},
						{ID: "compact", Label: text("settingsDemoDensityCompact")},
					}
				}, segmented.Options{
					LabelFunc: settingsLabel("settingsDemoDensity"),
					Size:      button.Small,
				}).Key("seg")
			}).Key("density")

			sc.StackedRow(settings.StackedRowOptions{
				TitleFunc:    settingsLabel("settingsDemoFontScale"),
				ValueFunc:    scaleLabel,
				ModifiedFunc: func() bool { return math.Round(d.fontScale.Get()) != 100 },
				OnReset:      func() { d.fontScale.Set(100) },
			}, func() {
				d.fontScaleEdit.ElasticSlider(d.fontScale, 85, 125, slider.ElasticSliderOptions{
					LabelFunc: settingsLabel("settingsDemoFontScale"),
					Step:      5,
					Slim:      true,
				}).Key("sl")
			}).Key("scale")

			sc.Row(settings.RowOptions{
				TitleFunc:       settingsLabel("settingsDemoHighContrast"),
				DescriptionFunc: settingsLabel("settingsDemoHighContrastDesc"),
				ModifiedFunc:    d.highContrast.Get,
				OnReset:         func() { d.highContrast.Set(false) },
			}, func() {
				toggle.Switch(d.highContrast, toggle.SwitchOptions{
					LabelFunc: settingsLabel("settingsDemoHighContrast"),
				}).Key("sw")
			}).Key("contrast")

			sc.Row(settings.RowOptions{
				TitleFunc:       settingsLabel("settingsDemoLineNumbers"),
				DescriptionFunc: settingsLabel("settingsDemoLineNumbersDesc"),
				ModifiedFunc:    func() bool { return !d.showLineNumbers.Get() },
				OnReset:         func() { d.showLineNumbers.Set(true) },
			}, func() {
				toggle.Switch(d.showLineNumbers, toggle.SwitchOptions{
					LabelFunc: settingsLabel("settingsDemoLineNumbers"),
				}).Key("sw")
			}).Key("linenum")
		}).Key("app-sec")
	}).Key("appearance-stage")
}

func (d *settingsPrimitivesDemo) renderCLIPanel() {
	settings.Section(settings.SectionOptions{
		TitleFunc:         settingsLabel("settingsDemoCLISec"),
		DescriptionFunc:   settingsLabel("settingsDemoCLISecDesc"),
		ModifiedCountFunc: d.cliModifiedCount,
		OnReset:           d.resetCLI,
	}, func(sc *settings.Scope) {
		sc.Row(settings.RowOptions{
			TitleFunc:       settingsLabel("settingsDemoCLIAutoApprove"),
			DescriptionFunc: settingsLabel("settingsDemoCLIAutoApproveDesc"),
			ModifiedFunc:    d.cliAutoApprove.Get,
			OnReset:         func() { d.cliAutoApprove.Set(false) },
		}, func() {
			toggle.Switch(d.cliAutoApprove, toggle.SwitchOptions{
				LabelFunc: settingsLabel("settingsDemoCLIAutoApprove"),
			}).Key("sw")
		}).Key("auto-approve")
		sc.Row(settings.RowOptions{
			TitleFunc:       settingsLabel("settingsDemoCLIShellHook"),
			DescriptionFunc: settingsLabel("settingsDemoCLIShellHookDesc"),
			ModifiedFunc:    func() bool { return !d.cliShellHook.Get() },
			OnReset:         func() { d.cliShellHook.Set(true) },
		}, func() {
			toggle.Switch(d.cliShellHook, toggle.SwitchOptions{
				LabelFunc: settingsLabel("settingsDemoCLIShellHook"),
			}).Key("sw")
		}).Key("shell-hook")
	}).Key("cli-sec")
}

func settingsPrimitivesCatalogEntry(index int) CatalogEntry {
	id := settingsPrimitiveIDs[index]
	nameKey := "settingsDemoTitle0"
	purposeKey := "settingsDemoPurpose0"
	measure := MeasureReading
	if index == 1 {
		nameKey = "settingsDemoTitle1"
		purposeKey = "settingsDemoPurpose1"
		measure = MeasureWide
	}
	name := galleryText("zh-Hans", nameKey)
	purpose := galleryText("zh-Hans", purposeKey)
	renderBody := func(s *State) {
		d := &s.settingsPrimitives
		if s.Browser.ModuleStageOnly {
			d = &s.moduleSettingsPrimitives
		}
		if index == 0 {
			d.renderSectionsShowcase()
			return
		}
		d.renderSubNavShowcase()
	}
	return CatalogEntry{
		Index:            761 + index,
		ID:               id,
		Name:             name,
		ShortName:        name,
		Purpose:          purpose,
		NavigationGroup:  "基础控件",
		NavigationModule: "基础设置项",
		Category:         "容器与布局",
		Topic:            "settings",
		Guide:            "settings",
		sourceFile:       "settings_primitives.go",
		Measure:          measure,
		LivePreview:      true,
		frame:            scrollFrame,
		sections: func(s *State) documentDetail {
			return documentDetail{
				Stages: []documentStage{{
					ID:          "usage",
					Title:       galleryText(s.locale, nameKey),
					DirectStage: true,
					Preview:     func(_ float32) { renderBody(s) },
				}},
			}
		},
		render: func(s *State, _ demoSize) { renderBody(s) },
	}
}
