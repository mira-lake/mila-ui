package gallery

import (
	"fmt"
	"math"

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
	surfaceMode       string // "grouped" | "flat"
	autoSave          bool
	notifyMode        string // "balanced" | "quiet" | "all"
	contextBudget     float64
	contextBudgetEdit settings.SliderEdit
	disclosureOpen    bool
	overrideTelemetry bool
	overrideFormat    bool
	cacheCleared      bool

	// Settings-02: B+C SubNavLayout (sticky/bounded + flow), ContextSlot, PinnedStage.
	subNavMode      string // "auto" | "vertical" | "horizontal"
	pinSubNav       bool
	altProfile      bool
	activeTab       string // "models" | "appearance" | "account" | "cli"
	reasoningEffort string // "standard" | "high" | "max"
	temperature     float64
	temperatureEdit settings.SliderEdit
	endpointOpen    bool
	customEndpoint  bool
	retryLimit      float64
	retryLimitEdit  settings.SliderEdit
	streamKeepalive bool
	pinnedPreview   bool
	densityMode     string // "comfortable" | "compact"
	fontScale       float64
	fontScaleEdit   settings.SliderEdit
	highContrast    bool
	showLineNumbers bool
	cliAutoApprove  bool
	cliShellHook    bool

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
	d.surfaceMode = "grouped"
	d.autoSave = true
	d.notifyMode = "balanced"
	d.contextBudget = 60
	d.overrideTelemetry = false
	d.overrideFormat = true

	d.subNavMode = "auto"
	d.activeTab = "models"
	d.reasoningEffort = "standard"
	d.temperature = 30
	d.customEndpoint = false
	d.retryLimit = 2
	d.streamKeepalive = true
	d.pinnedPreview = true
	d.densityMode = "comfortable"
	d.fontScale = 100
	d.highContrast = false
	d.showLineNumbers = true
	d.cliAutoApprove = false
	d.cliShellHook = true
}

func (d *settingsPrimitivesDemo) generalModifiedCount() int {
	n := 0
	if !d.autoSave {
		n++
	}
	if d.notifyMode != "balanced" {
		n++
	}
	if math.Round(d.contextBudget) != 60 {
		n++
	}
	return n
}

func (d *settingsPrimitivesDemo) resetGeneral() {
	d.autoSave = true
	d.notifyMode = "balanced"
	d.contextBudget = 60
}

func (d *settingsPrimitivesDemo) advancedModifiedCount() int {
	n := 0
	if d.overrideTelemetry {
		n++
	}
	if !d.overrideFormat {
		n++
	}
	return n
}

func (d *settingsPrimitivesDemo) resetAdvanced() {
	d.overrideTelemetry = false
	d.overrideFormat = true
}

func (d *settingsPrimitivesDemo) connModifiedCount() int {
	n := 0
	if math.Round(d.retryLimit) != 2 {
		n++
	}
	if !d.streamKeepalive {
		n++
	}
	return n
}

func (d *settingsPrimitivesDemo) resetConn() {
	d.retryLimit = 2
	d.streamKeepalive = true
}

func (d *settingsPrimitivesDemo) modelsModifiedCount() int {
	n := 0
	if d.reasoningEffort != "standard" {
		n++
	}
	if math.Round(d.temperature) != 30 {
		n++
	}
	if d.customEndpoint {
		n++
	}
	return n
}

func (d *settingsPrimitivesDemo) resetModels() {
	d.reasoningEffort = "standard"
	d.temperature = 30
	d.customEndpoint = false
}

func (d *settingsPrimitivesDemo) appearanceModifiedCount() int {
	n := 0
	if d.densityMode != "comfortable" {
		n++
	}
	if math.Round(d.fontScale) != 100 {
		n++
	}
	if d.highContrast {
		n++
	}
	if !d.showLineNumbers {
		n++
	}
	return n
}

func (d *settingsPrimitivesDemo) resetAppearance() {
	d.densityMode = "comfortable"
	d.fontScale = 100
	d.highContrast = false
	d.showLineNumbers = true
}

func (d *settingsPrimitivesDemo) cliModifiedCount() int {
	n := 0
	if d.cliAutoApprove {
		n++
	}
	if !d.cliShellHook {
		n++
	}
	return n
}

func (d *settingsPrimitivesDemo) resetCLI() {
	d.cliAutoApprove = false
	d.cliShellHook = true
}

func (d *settingsPrimitivesDemo) renderSectionsShowcase(c *ui.Context) {
	d.ensureInit()
	tok := theme.TokensOf(c)
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }

	surface := settings.SurfaceGrouped
	if d.surfaceMode == "flat" {
		surface = settings.SurfaceFlat
	}

	totalMod := d.generalModifiedCount() + d.advancedModifiedCount()

	settings.Page(c, settings.PageOptions{MaxWidth: 780, Gap: 24}, func() {
		// Showcase switcher bar: compare SurfaceGrouped vs SurfaceFlat live,
		// visually separated from the Settings PageHeader below.
		ui.Row(c.Key("surface-bar")).FillWidth().MinWidth(0).Wrap().Gap(10).
			Padding(0, 0, 14).BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline).
			AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			segmented.Segmented(c.Key("surface-seg"), &d.surfaceMode, []segmented.SegmentOption{
				{ID: "grouped", Label: text("settingsDemoSurfaceGrouped")},
				{ID: "flat", Label: text("settingsDemoSurfaceFlat")},
			}, segmented.Options{
				Label: text("settingsDemoSurfaceLabel"),
				Size:  button.Small,
			})
			button.Button(c.Key("sample-modify"), text("settingsDemoSimulateEdits"), button.Options{
				Icon:  icons.SlidersHorizontal(),
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).OnClick(func() {
				d.autoSave = false
				d.contextBudget = 85
				d.overrideTelemetry = true
			})
		})

		settings.PageHeader(c.Key("page-head"), settings.PageHeaderOptions{
			Title:       text("settingsDemoPageTitle"),
			Context:     text("settingsDemoPageContext"),
			Description: text("settingsDemoPageDesc"),
			Divider:     surface == settings.SurfaceFlat,
			Actions: func() {
				button.Button(c.Key("reset-all"), text("settingsDemoResetAll"), button.Options{
					Icon: icons.RotateCcw(),
					Style: button.Style{
						Variant:  button.Quiet,
						Size:     button.Small,
						Disabled: totalMod == 0,
					},
				}).OnClick(func() {
					d.resetGeneral()
					d.resetAdvanced()
				})
			},
		})

		// Section 1: Standard Row + Segmented Row + StackedRow slider.
		settings.Section(c.Key("general"), settings.SectionOptions{
			Title:         text("settingsDemoSecGeneral"),
			Description:   text("settingsDemoSecGeneralDesc"),
			Surface:       surface,
			ModifiedCount: d.generalModifiedCount(),
			OnReset:       d.resetGeneral,
		}, func(sc *settings.Scope) {
			autoSaveBadge := ""
			if !d.autoSave {
				autoSaveBadge = text("settingsDemoBadgeWorkspace")
			}
			sc.Row(c.Key("auto-save"), settings.RowOptions{
				Title:       text("settingsDemoAutoSave"),
				Description: text("settingsDemoAutoSaveDesc"),
				Badge:       autoSaveBadge,
				BadgeTone:   settings.ToneAccent,
				Modified:    !d.autoSave,
				OnReset:     func() { d.autoSave = true },
			}, func() {
				toggle.Switch(c.Key("sw"), &d.autoSave, toggle.SwitchOptions{
					Label: text("settingsDemoAutoSave"),
				})
			})

			sc.Row(c.Key("notify"), settings.RowOptions{
				Title:       text("settingsDemoNotify"),
				Description: text("settingsDemoNotifyDesc"),
				Modified:    d.notifyMode != "balanced",
				OnReset:     func() { d.notifyMode = "balanced" },
			}, func() {
				segmented.Segmented(c.Key("seg"), &d.notifyMode, []segmented.SegmentOption{
					{ID: "quiet", Label: text("settingsDemoNotifyQuiet")},
					{ID: "balanced", Label: text("settingsDemoNotifyBalanced")},
					{ID: "all", Label: text("settingsDemoNotifyAll")},
				}, segmented.Options{
					Label: text("settingsDemoNotify"),
					Size:  button.Small,
				})
			})

			sc.StackedRow(c.Key("budget"), settings.StackedRowOptions{
				Title:       text("settingsDemoBudget"),
				Description: text("settingsDemoBudgetDesc"),
				Value:       fmt.Sprintf("%d%%", int(math.Round(d.contextBudgetEdit.Preview(d.contextBudget)))),
				Modified:    math.Round(d.contextBudget) != 60,
				OnReset:     func() { d.contextBudget = 60 },
			}, func() {
				d.contextBudgetEdit.ElasticSlider(c.Key("sl"), &d.contextBudget, 20, 100, slider.ElasticSliderOptions{
					Label: text("settingsDemoBudget"),
					Step:  5,
					Slim:  true,
				})
			})
		})

		// Section 2: Progressive DisclosureRow + custom Block slot.
		overrideSummary := text("settingsDemoOverrideDefault")
		if d.advancedModifiedCount() > 0 {
			overrideSummary = text("settingsDemoOverrideCustom")
		}
		settings.Section(c.Key("advanced"), settings.SectionOptions{
			Title:         text("settingsDemoSecAdvanced"),
			Surface:       surface,
			ModifiedCount: d.advancedModifiedCount(),
			OnReset:       d.resetAdvanced,
		}, func(sc *settings.Scope) {
			sc.DisclosureRow(c.Key("overrides"), &d.disclosureOpen, settings.DisclosureRowOptions{
				Title:       text("settingsDemoOverrides"),
				Description: text("settingsDemoOverridesDesc"),
				Summary:     overrideSummary,
				Modified:    d.advancedModifiedCount() > 0,
				OnReset:     d.resetAdvanced,
			}, func() {
				settings.Nested(c.Key("override-items"), func(sub *settings.Scope) {
					sub.Row(c.Key("ov-tele"), settings.RowOptions{
						Title:    text("settingsDemoOverrideTelemetry"),
						Modified: d.overrideTelemetry,
						OnReset:  func() { d.overrideTelemetry = false },
					}, func() {
						toggle.Switch(c.Key("sw-tele"), &d.overrideTelemetry, toggle.SwitchOptions{
							Label: text("settingsDemoOverrideTelemetry"),
						})
					})
					sub.Row(c.Key("ov-fmt"), settings.RowOptions{
						Title:    text("settingsDemoOverrideFormat"),
						Modified: !d.overrideFormat,
						OnReset:  func() { d.overrideFormat = true },
					}, func() {
						toggle.Switch(c.Key("sw-fmt"), &d.overrideFormat, toggle.SwitchOptions{
							Label: text("settingsDemoOverrideFormat"),
						})
					})
				})
			})

			sc.Block(c.Key("note"), settings.BlockOptions{}, func() {
				ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, icons.Info()).Size(14, 14).Shrink(0).TextColor(tok.Text.Tertiary).AccessHidden(true)
					ui.Text(c, text("settingsDemoBlockNote")).FontSize(theme.TokensOf(c).Typography.Caption).
						TextColor(tok.Text.Tertiary).LineHeight(1.45)
				})
			})
		})

		// Section 3: Semantic ToneDanger section + BadgeTone + inline row Notice.
		cacheNotice := text("settingsDemoClearCacheNotice")
		cacheNoticeTone := settings.ToneWarning
		if d.cacheCleared {
			cacheNotice = text("settingsDemoClearCacheDone")
			cacheNoticeTone = settings.ToneAccent
		}
		settings.Section(c.Key("danger"), settings.SectionOptions{
			Title:       text("settingsDemoSecDanger"),
			Description: text("settingsDemoSecDangerDesc"),
			Surface:     surface,
			Tone:        settings.ToneDanger,
		}, func(sc *settings.Scope) {
			sc.Row(c.Key("clear-cache"), settings.RowOptions{
				Title:       text("settingsDemoClearCache"),
				Description: text("settingsDemoClearCacheDesc"),
				Badge:       text("settingsDemoBadgeDanger"),
				BadgeTone:   settings.ToneDanger,
				Notice:      cacheNotice,
				NoticeTone:  cacheNoticeTone,
			}, func() {
				button.Button(c.Key("btn-clear-cache"), text("settingsDemoClearCacheAction"), button.Options{
					Icon: icons.Trash2(),
					Style: button.Style{
						Variant: button.Danger,
						Size:    button.Small,
					},
				}).OnClick(func() {
					d.cacheCleared = true
				})
			})
		})
	})
}

func (d *settingsPrimitivesDemo) renderSubNavShowcase(c *ui.Context) {
	d.ensureInit()
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }

	orient := settings.SubNavAuto
	switch d.subNavMode {
	case "vertical":
		orient = settings.SubNavVertical
	case "horizontal":
		orient = settings.SubNavHorizontal
	}

	items := []settings.SubNavItem{
		{ID: "models", Label: text("settingsDemoTabModels"), Icon: icons.Sparkles(), Badge: "3", Modified: d.modelsModifiedCount()+d.connModifiedCount() > 0},
		{ID: "appearance", Label: text("settingsDemoTabAppearance"), Icon: icons.Palette(), Modified: d.appearanceModifiedCount() > 0},
		{ID: "account", Label: text("settingsDemoTabAccount"), Icon: icons.User()},
		{ID: "cli", Label: text("settingsDemoTabCLI"), Icon: icons.Terminal(), Modified: d.cliModifiedCount() > 0},
	}

	tok := theme.TokensOf(c)
	black := tok.Mode == theme.AppearanceBlack
	hairline := tok.Border.Hairline
	pinLabel := text("settingsDemoPinSubNav")
	pinIcon := icons.PinOff()
	if d.pinSubNav {
		pinLabel = text("settingsDemoPinSubNavActive")
		pinIcon = icons.Pin()
	}
	profileLabel := text("settingsDemoProviderContext")
	profileDot := tok.Status.Success.Mark
	if d.altProfile {
		profileLabel = text("settingsDemoProfileAlt")
		profileDot = tok.Status.Warning.Mark
	}
	var subNavViewport float32
	if d.pinSubNav {
		subNavViewport = 440
	}

	settings.Page(c, settings.PageOptions{MaxWidth: 920, Gap: 20}, func() {
		ui.Row(c.Key("nav-mode-bar")).FillWidth().MinWidth(0).Wrap().Gap(10).
			Padding(0, 0, 14).BorderWidth(0, 0, 1, 0).BorderColor(hairline).
			AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			segmented.Segmented(c.Key("nav-orient"), &d.subNavMode, []segmented.SegmentOption{
				{ID: "auto", Label: text("settingsDemoOrientAuto")},
				{ID: "vertical", Label: text("settingsDemoOrientVertical")},
				{ID: "horizontal", Label: text("settingsDemoOrientHorizontal")},
			}, segmented.Options{
				Label: text("settingsDemoOrientLabel"),
				Size:  button.Small,
			})
			button.Button(c.Key("pin-subnav"), pinLabel, button.Options{
				Icon: pinIcon,
				Style: button.Style{
					Variant: button.Neutral,
					Size:    button.Small,
				},
			}).OnClick(func() {
				d.pinSubNav = !d.pinSubNav
			})
		})

		settings.PageHeader(c.Key("subnav-head"), settings.PageHeaderOptions{
			Title:       text("settingsDemoProviderTitle"),
			Description: text("settingsDemoProviderDesc"),
			ContextSlot: func() {
				tok := theme.TokensOf(c)
				// Interactive context switcher beside Title (ContextSlot).
				btn := ui.ButtonBase(c.Key("profile-switch")).Height(24).Padding(0, 9).Gap(6).Radius(theme.RadiusPill).
					Shrink(0).AlignItems(ui.Center).Cursor(ui.CursorPointer).
					Label(profileLabel).Tooltip(text("settingsDemoProfileSwitchTip"))
				bg, edge, ink := tok.Surface.Base, tok.Border.Subtle, tok.Text.Secondary
				if black {
					bg = tok.Surface.Canvas
					edge = tok.Border.Subtle
					if btn.Pressed() || btn.Focused() {
						edge = tok.Focus.Ring
						ink = tok.Text.Primary
					} else if btn.Hovered() {
						edge = tok.Border.Base
						ink = tok.Text.Primary
					}
				} else if btn.Pressed() {
					bg = tok.Surface.Pressed
					ink = tok.Text.Primary
				} else if btn.Hovered() || btn.Focused() {
					bg = tok.Surface.Hover
					edge = tok.Border.Base
					ink = tok.Text.Primary
				}
				btn.Background(bg).Border(theme.BorderWidthBase, edge).OnClick(func() {
					d.altProfile = !d.altProfile
				}).Children(func() {
					ui.Box(c).Size(6, 6).Radius(theme.RadiusPill).Shrink(0).Background(profileDot).AccessHidden(true)
					ui.Text(c, profileLabel).FontSize(11.5).FontWeight(500).TextColor(ink).SingleLine().AccessHidden(true)
					ui.Icon(c, icons.ChevronDown()).Size(11, 11).Shrink(0).TextColor(tok.Text.Tertiary).AccessHidden(true)
				})
			},
		})

		panelOwnsScroll := d.pinSubNav && d.activeTab == "appearance"
		settings.SubNavLayout(c.Key("subnav"), &d.activeTab, items, settings.SubNavOptions{
			Label:           text("settingsDemoSubNavLabel"),
			Orientation:     orient,
			ViewportHeight:  subNavViewport,
			PanelOwnsScroll: panelOwnsScroll,
			OnChange: func(next string) {
				if (d.pinSubNav && next == "appearance") != panelOwnsScroll {
					c.Invalidate()
				}
			},
		}, func(activeID string) {
			switch activeID {
			case "appearance":
				d.renderAppearancePinnedPanel(c, panelOwnsScroll)
			case "account":
				d.renderAccountPanel(c)
			case "cli":
				d.renderCLIPanel(c)
			default:
				d.renderModelsPanel(c)
			}
		})
	})
}

func (d *settingsPrimitivesDemo) renderModelsPanel(c *ui.Context) {
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }

	settings.Section(c.Key("models-sec"), settings.SectionOptions{
		Title:         text("settingsDemoModelsSec"),
		Description:   text("settingsDemoModelsSecDesc"),
		ModifiedCount: d.modelsModifiedCount(),
		OnReset:       d.resetModels,
	}, func(sc *settings.Scope) {
		sc.Row(c.Key("effort"), settings.RowOptions{
			Title:       text("settingsDemoEffort"),
			Description: text("settingsDemoEffortDesc"),
			Modified:    d.reasoningEffort != "standard",
			OnReset:     func() { d.reasoningEffort = "standard" },
		}, func() {
			segmented.Segmented(c.Key("seg"), &d.reasoningEffort, []segmented.SegmentOption{
				{ID: "standard", Label: text("settingsDemoEffortStandard")},
				{ID: "high", Label: text("settingsDemoEffortHigh")},
				{ID: "max", Label: text("settingsDemoEffortMax")},
			}, segmented.Options{
				Label: text("settingsDemoEffort"),
				Size:  button.Small,
			})
		})

		sc.StackedRow(c.Key("temp"), settings.StackedRowOptions{
			Title:    text("settingsDemoTemp"),
			Value:    fmt.Sprintf("%.2f", d.temperatureEdit.Preview(d.temperature)/100.0),
			Modified: math.Round(d.temperature) != 30,
			OnReset:  func() { d.temperature = 30 },
		}, func() {
			d.temperatureEdit.ElasticSlider(c.Key("sl"), &d.temperature, 0, 100, slider.ElasticSliderOptions{
				Label: text("settingsDemoTemp"),
				Step:  5,
				Slim:  true,
			})
		})

		epSummary := text("settingsDemoEndpointDefault")
		if d.customEndpoint {
			epSummary = text("settingsDemoEndpointCustom")
		}
		sc.DisclosureRow(c.Key("endpoint"), &d.endpointOpen, settings.DisclosureRowOptions{
			Title:       text("settingsDemoEndpoint"),
			Description: text("settingsDemoEndpointDesc"),
			Summary:     epSummary,
			Modified:    d.customEndpoint,
			OnReset:     func() { d.customEndpoint = false },
		}, func() {
			settings.Nested(c.Key("ep-items"), func(sub *settings.Scope) {
				epNotice := ""
				if d.customEndpoint {
					epNotice = text("settingsDemoRetryNotice")
				}
				sub.Row(c.Key("ep-row"), settings.RowOptions{
					Title:      text("settingsDemoEndpointToggle"),
					Notice:     epNotice,
					NoticeTone: settings.ToneDanger,
					Modified:   d.customEndpoint,
					OnReset:    func() { d.customEndpoint = false },
				}, func() {
					toggle.Switch(c.Key("ep-sw"), &d.customEndpoint, toggle.SwitchOptions{
						Label: text("settingsDemoEndpointToggle"),
					})
				})
			})
		})
	})

	settings.Section(c.Key("conn-sec"), settings.SectionOptions{
		Title:         text("settingsDemoSecConn"),
		Description:   text("settingsDemoSecConnDesc"),
		ModifiedCount: d.connModifiedCount(),
		OnReset:       d.resetConn,
	}, func(sc *settings.Scope) {
		sc.StackedRow(c.Key("retry"), settings.StackedRowOptions{
			Title:       text("settingsDemoRetryLimit"),
			Description: text("settingsDemoRetryLimitDesc"),
			Value:       fmt.Sprintf("%d", int(math.Round(d.retryLimitEdit.Preview(d.retryLimit)))),
			Modified:    math.Round(d.retryLimit) != 2,
			OnReset:     func() { d.retryLimit = 2 },
		}, func() {
			d.retryLimitEdit.ElasticSlider(c.Key("sl"), &d.retryLimit, 0, 5, slider.ElasticSliderOptions{
				Label: text("settingsDemoRetryLimit"),
				Step:  1,
				Slim:  true,
			})
		})
		sc.Row(c.Key("keepalive"), settings.RowOptions{
			Title:       text("settingsDemoStreamKeepalive"),
			Description: text("settingsDemoStreamKeepaliveDesc"),
			Modified:    !d.streamKeepalive,
			OnReset:     func() { d.streamKeepalive = true },
		}, func() {
			toggle.Switch(c.Key("sw"), &d.streamKeepalive, toggle.SwitchOptions{
				Label: text("settingsDemoStreamKeepalive"),
			})
		})
	})
}

func (d *settingsPrimitivesDemo) renderAppearancePinnedPanel(c *ui.Context, fillHeight bool) {
	tok := theme.TokensOf(c)
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }

	fontScale := d.fontScaleEdit.Preview(d.fontScale)
	fontScalePct := int(math.Round(fontScale))
	status := fmt.Sprintf("%s · %d%%", d.densityMode, fontScalePct)
	if d.densityMode == "compact" {
		status = fmt.Sprintf("%s · %d%%", text("settingsDemoDensityCompact"), fontScalePct)
	} else {
		status = fmt.Sprintf("%s · %d%%", text("settingsDemoDensityComfortable"), fontScalePct)
	}

	stageOpts := settings.PinnedStageOptions{
		Title:  text("settingsDemoLivePreview"),
		Status: status,
		Gap:    18,
	}
	if fillHeight {
		stageOpts.FillHeight = true
	} else if !d.pinSubNav {
		stageOpts.ViewportHeight = 456
	}
	settings.PinnedStage(c.Key("appearance-stage"), &d.pinnedPreview, stageOpts, func() {
		padV := float32(11)
		if d.densityMode == "compact" {
			padV = 7
		}
		var previewOpts theme.AppearanceOptions
		if outer := theme.AppearanceOf(c); outer != nil {
			previewOpts = outer.Options
		} else {
			previewOpts = theme.AppearanceOptions{
				Mode:         tok.Mode,
				HighContrast: tok.HighContrast,
				Radius:       tok.Radius.Style,
				Tint:         tok.DefaultTint,
			}
		}
		previewOpts.HighContrast = previewOpts.HighContrast || d.highContrast
		scale := float32(fontScale / 100.0)
		previewOpts.Typography.BaseSize = max(theme.BaseSizeMin, min(theme.BaseSizeMax, tok.Typography.Body*scale))
		previewOpts.Typography.ReadingSize = max(theme.ReadingSizeMin, min(theme.ReadingSizeMax, tok.Typography.ReadingSize*scale))
		previewApp := d.appearancePreview(previewOpts)
		theme.WithAppearance(c.Key("preview-appearance"), previewApp, func() {
			ptok := theme.TokensOf(c)
			black := ptok.Mode == theme.AppearanceBlack
			cardBg := ptok.Surface.Raised
			if ptok.Mode != theme.AppearanceLight {
				cardBg = ptok.Surface.Canvas
			}
			borderColor := ptok.Border.Subtle
			if ptok.HighContrast {
				borderColor = ptok.Border.Base
			}
			card := ui.Column(c.Key("preview-card")).FillWidth().MinWidth(0).Padding(padV, 14).Gap(6).Radius(ptok.Radius.Card).
				Background(cardBg).Border(theme.BorderWidthBase, borderColor)
			if ptok.Mode == theme.AppearanceLight {
				ptok.Shadow.Subtle.Apply(card)
			}
			card.Children(func() {
				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
					ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(6).Children(func() {
						if d.showLineNumbers {
							ui.Text(c, "01").Font(ptok.Typography.MonoFont).FontSize(ptok.Typography.Caption).
								FontFeatures("tnum").TextColor(ptok.Text.Muted).Shrink(0).SingleLine()
						}
						ui.Text(c, text("settingsDemoPreviewSample")).Font(ptok.Typography.ReadingFont).
							FontSize(ptok.Typography.ReadingSize).FontWeight(500).TextColor(ptok.Text.Primary).
							Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
					})
					scaleChipBg := ptok.Surface.Hover
					scaleChipPadH := float32(6)
					if black {
						scaleChipBg = ui.Transparent
						scaleChipPadH = 0
					}
					ui.Row(c).Shrink(0).Padding(1.5, scaleChipPadH).Radius(ptok.Radius.Small).Background(scaleChipBg).AlignItems(ui.Center).Children(func() {
						ui.Text(c, fmt.Sprintf("%d%%", fontScalePct)).
							Font(ptok.Typography.MonoFont).FontSize(ptok.Typography.Micro).FontWeight(600).
							FontFeatures("tnum").TextColor(ptok.Text.Tertiary).SingleLine()
					})
				})
				ui.Box(c).FillWidth().Height(1).Background(ptok.Border.Hairline).AccessHidden(true)
				hintKey := "settingsDemoPreviewHintPinned"
				if !d.pinnedPreview {
					hintKey = "settingsDemoPreviewHintUnpinned"
				}
				ui.Text(c, text(hintKey)).FontSize(ptok.Typography.Caption).TextColor(ptok.Text.Tertiary).LineHeight(theme.LineHeightCaption)
			})
		})
	}, func() {
		settings.Section(c.Key("app-sec"), settings.SectionOptions{
			Title:         text("settingsDemoTabAppearance"),
			ModifiedCount: d.appearanceModifiedCount(),
			OnReset:       d.resetAppearance,
		}, func(sc *settings.Scope) {
			sc.Row(c.Key("density"), settings.RowOptions{
				Title:       text("settingsDemoDensity"),
				Description: text("settingsDemoDensityDesc"),
				Modified:    d.densityMode != "comfortable",
				OnReset:     func() { d.densityMode = "comfortable" },
			}, func() {
				segmented.Segmented(c.Key("seg"), &d.densityMode, []segmented.SegmentOption{
					{ID: "comfortable", Label: text("settingsDemoDensityComfortable")},
					{ID: "compact", Label: text("settingsDemoDensityCompact")},
				}, segmented.Options{
					Label: text("settingsDemoDensity"),
					Size:  button.Small,
				})
			})

			sc.StackedRow(c.Key("scale"), settings.StackedRowOptions{
				Title:    text("settingsDemoFontScale"),
				Value:    fmt.Sprintf("%d%%", fontScalePct),
				Modified: math.Round(d.fontScale) != 100,
				OnReset:  func() { d.fontScale = 100 },
			}, func() {
				d.fontScaleEdit.ElasticSlider(c.Key("sl"), &d.fontScale, 85, 125, slider.ElasticSliderOptions{
					Label: text("settingsDemoFontScale"),
					Step:  5,
					Slim:  true,
				})
			})

			sc.Row(c.Key("contrast"), settings.RowOptions{
				Title:       text("settingsDemoHighContrast"),
				Description: text("settingsDemoHighContrastDesc"),
				Modified:    d.highContrast,
				OnReset:     func() { d.highContrast = false },
			}, func() {
				toggle.Switch(c.Key("sw"), &d.highContrast, toggle.SwitchOptions{
					Label: text("settingsDemoHighContrast"),
				})
			})

			sc.Row(c.Key("linenum"), settings.RowOptions{
				Title:       text("settingsDemoLineNumbers"),
				Description: text("settingsDemoLineNumbersDesc"),
				Modified:    !d.showLineNumbers,
				OnReset:     func() { d.showLineNumbers = true },
			}, func() {
				toggle.Switch(c.Key("sw"), &d.showLineNumbers, toggle.SwitchOptions{
					Label: text("settingsDemoLineNumbers"),
				})
			})
		})
	})
}

func (d *settingsPrimitivesDemo) renderAccountPanel(c *ui.Context) {
	tok := theme.TokensOf(c)
	black := tok.Mode == theme.AppearanceBlack
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }

	// Demonstrates SurfaceFlat inside an existing framed container (no card-in-card).
	shellBg := tok.Surface.Raised
	shellEdge := tok.Border.Subtle
	if black {
		shellBg = tok.Surface.Canvas
	} else if tok.Mode == theme.AppearanceDark {
		shellBg = tok.Surface.Base
	}
	shell := ui.Column(c.Key("acct-shell")).FillWidth().MinWidth(0).Padding(18, 20).Radius(tok.Radius.Panel).
		Background(shellBg).Border(theme.BorderWidthBase, shellEdge)
	if tok.Mode == theme.AppearanceLight {
		tok.Shadow.Subtle.Apply(shell)
	}
	shell.Children(func() {
		settings.Section(c.Key("acct-sec"), settings.SectionOptions{
			Title:       text("settingsDemoAccountSec"),
			Description: text("settingsDemoAccountSecDesc"),
			Surface:     settings.SurfaceFlat,
		}, func(sc *settings.Scope) {
			sc.Row(c.Key("plan"), settings.RowOptions{
				Title:       text("settingsDemoPlan"),
				Description: text("settingsDemoPlanDesc"),
			}, func() {
				pillBg := tok.Surface.Hover
				pillEdge := tok.Border.Subtle
				if black {
					pillBg = tok.Surface.Canvas
				}
				ui.Row(c).Shrink(0).Padding(2, 8).Radius(tok.Radius.Panel).Background(pillBg).Border(theme.BorderWidthBase, pillEdge).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "Pro").FontSize(12).FontWeight(600).TextColor(tok.Text.Primary).SingleLine()
				})
			})
			sc.Row(c.Key("region"), settings.RowOptions{
				Title:       text("settingsDemoRegion"),
				Description: text("settingsDemoRegionDesc"),
			}, func() {
				ui.Text(c, "US-West").FontSize(13).FontFeatures("tnum").TextColor(tok.Text.Tertiary)
			})
		})
	})
}

func (d *settingsPrimitivesDemo) renderCLIPanel(c *ui.Context) {
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }

	settings.Section(c.Key("cli-sec"), settings.SectionOptions{
		Title:         text("settingsDemoCLISec"),
		Description:   text("settingsDemoCLISecDesc"),
		ModifiedCount: d.cliModifiedCount(),
		OnReset:       d.resetCLI,
	}, func(sc *settings.Scope) {
		sc.Row(c.Key("auto-approve"), settings.RowOptions{
			Title:       text("settingsDemoCLIAutoApprove"),
			Description: text("settingsDemoCLIAutoApproveDesc"),
			Modified:    d.cliAutoApprove,
			OnReset:     func() { d.cliAutoApprove = false },
		}, func() {
			toggle.Switch(c.Key("sw"), &d.cliAutoApprove, toggle.SwitchOptions{
				Label: text("settingsDemoCLIAutoApprove"),
			})
		})
		sc.Row(c.Key("shell-hook"), settings.RowOptions{
			Title:       text("settingsDemoCLIShellHook"),
			Description: text("settingsDemoCLIShellHookDesc"),
			Modified:    !d.cliShellHook,
			OnReset:     func() { d.cliShellHook = true },
		}, func() {
			toggle.Switch(c.Key("sw"), &d.cliShellHook, toggle.SwitchOptions{
				Label: text("settingsDemoCLIShellHook"),
			})
		})
	})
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
	renderBody := func(s *State, c *ui.Context) {
		d := &s.settingsPrimitives
		if s.Browser.ModuleStageOnly {
			d = &s.moduleSettingsPrimitives
		}
		if index == 0 {
			d.renderSectionsShowcase(c)
			return
		}
		d.renderSubNavShowcase(c)
	}
	return CatalogEntry{
		Index:            761 + index,
		ID:               id,
		Name:             name,
		ShortName:        name,
		Purpose:          purpose,
		NavigationGroup:  "基础控件",
		NavigationModule: "设置原语",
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
					Preview:     func(c *ui.Context, _ float32) { renderBody(s, c) },
				}},
			}
		},
		render: func(s *State, c *ui.Context, _ demoSize) { renderBody(s, c) },
	}
}
