package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

var toolbarIDs = []string{
	"toolbar-basic",
	"toolbar-session-strip",
	"toolbar-badges",
	"toolbar-pinned",
}

const toolbarBasePage = 700

func toolbarIndex(id string) int { return stringIndex(toolbarIDs, id) }

func toolbarCopy(language, key string, args ...map[string]any) string {
	return galleryText(language, "toolbar"+key, args...)
}

type toolbarDemo struct {
	Bar                                           *toolbar.State
	StageWidth                                    *ui.Signal[float32]
	Small, Chrome, Disabled, Reduced, HideSummary *ui.Signal[bool]
	OverviewOpen, TerminalOpen, KeepAwake         *ui.Signal[bool]
	ReviewCount                                   *ui.Signal[int]
	RunnerState                                   *ui.Signal[uint8]
	AlertUnread                                   *ui.Signal[bool]
	TargetEnv, LastAction                         *ui.Signal[string]
	ActionCount                                   *ui.Signal[int]
}

type toolbarFamily struct {
	Forms    [4]toolbarDemo
	Modules  [4]toolbarDemo
	Previews [4]toolbarDemo
}

func (d *toolbarDemo) ensureSeeded(index int) {
	if d.Bar != nil {
		return
	}
	d.Bar = toolbar.NewState()
	d.StageWidth = ui.NewSignal([...]float32{380, 252, 260, 300}[index])
	d.Small, d.Chrome = ui.NewSignal(index == 1), ui.NewSignal(index != 1)
	d.Disabled, d.Reduced, d.HideSummary = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	d.OverviewOpen, d.TerminalOpen, d.KeepAwake = ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(false)
	d.ReviewCount = ui.NewSignal(3)
	d.RunnerState = ui.NewSignal(uint8(badge.PresenceDegraded))
	d.AlertUnread = ui.NewSignal(true)
	d.TargetEnv, d.LastAction = ui.NewSignal("staging"), ui.NewSignal("")
	d.ActionCount = ui.NewSignal(0)
}

func toolbarFormState(s *State, index int) *toolbarDemo {
	if s.Browser.ModuleStageOnly {
		return &s.Toolbars.Modules[index]
	}
	return &s.Toolbars.Forms[index]
}

func (d *toolbarDemo) recordAction(id string) {
	if env, ok := strings.CutPrefix(id, "env:"); ok {
		d.TargetEnv.Set(env)
	}
	d.LastAction.Set(id)
	d.ActionCount.Set(d.ActionCount.Peek() + 1)
}

func (d *toolbarDemo) sizeOpt() button.Size {
	if d.Small.Get() {
		return button.Small
	}
	return button.Medium
}

func toolbarEnvLabel(locale, env string) string {
	switch env {
	case "prod":
		return toolbarCopy(locale, "EnvProd")
	case "sandbox":
		return toolbarCopy(locale, "EnvSandbox")
	default:
		return toolbarCopy(locale, "EnvStaging")
	}
}

func toolbarBuildGroups(locale string, index int, d *toolbarDemo) []toolbar.Group {
	switch index {
	case 0:
		return []toolbar.Group{
			{
				ID:    "session",
				Label: toolbarCopy(locale, "GroupSession"),
				Items: []toolbar.Item{
					{
						ID:    "overview",
						Label: toolbarCopy(locale, "ActOverview"),
						Icon:  icons.TableProperties(),
					},
					{
						ID:        "run-checks",
						Label:     toolbarCopy(locale, "ActRunChecks"),
						Icon:      icons.Play(),
						ShowLabel: true,
					},
				},
			},
			{
				ID:    "workspace",
				Label: toolbarCopy(locale, "GroupWorkspace"),
				Items: []toolbar.Item{
					{
						ID:        "switch-branch",
						Label:     toolbarCopy(locale, "ActSwitchBranch"),
						Icon:      icons.GitBranch(),
						ShowLabel: true,
					},
					{
						ID:       "audit-policy",
						Label:    toolbarCopy(locale, "ActAuditPolicy"),
						Icon:     icons.Lock(),
						Disabled: true,
					},
				},
			},
			{
				ID: "danger",
				Items: []toolbar.Item{
					{
						ID:        "clear-cache",
						Label:     toolbarCopy(locale, "ActClearCache"),
						Icon:      icons.Trash2(),
						ShowLabel: true,
						Danger:    true,
					},
				},
			},
		}
	case 1:
		return []toolbar.Group{
			{
				ID: "view",
				Items: []toolbar.Item{
					{
						ID:      "overview",
						Label:   toolbarCopy(locale, "ActOverview"),
						Icon:    icons.TableProperties(),
						Variant: toolbar.VariantSubtle,
						Checked: d.OverviewOpen,
					},
				},
			},
			{
				ID: "tools",
				Items: []toolbar.Item{
					{
						ID:      "terminal",
						Label:   toolbarCopy(locale, "ActTerminal"),
						Icon:    icons.Terminal(),
						Checked: d.TerminalOpen,
					},
					{
						ID:    "new-terminal",
						Label: toolbarCopy(locale, "ActNewTerminal"),
						Icon:  icons.SquarePlus(),
					},
					{
						ID:    "run-task",
						Label: toolbarCopy(locale, "ActRunTask"),
						Icon:  icons.Play(),
					},
					{
						ID:    "open-folder",
						Label: toolbarCopy(locale, "ActOpenFolder"),
						Icon:  icons.Folder(),
					},
				},
			},
			{
				ID: "chat",
				Items: []toolbar.Item{
					{
						ID:       "side-chat",
						Label:    toolbarCopy(locale, "ActSideChat"),
						Icon:     icons.MessageSquare(),
						Shortcut: &menu.MenuShortcut{Hint: "Ctrl+;", Modifiers: ui.Ctrl, Key: ui.KeySemicolon},
					},
				},
			},
			{
				ID: "power",
				Items: []toolbar.Item{
					{
						ID:          "keep-awake",
						Label:       toolbarCopy(locale, "ActKeepAwake"),
						Description: toolbarCopy(locale, "ActKeepAwakeDesc"),
						Checked:     d.KeepAwake,
						Switch:      true,
					},
				},
			},
		}
	case 2:
		reviewBadge := badge.Item{
			Count: d.ReviewCount.Get(),
			Tone:  badge.Brand,
			Label: toolbarCopy(locale, "BadgeReviewsLabel"),
		}
		runnerPresence := badge.BadgePresence(d.RunnerState.Get())
		runnerBadge := badge.Item{
			Presence: runnerPresence,
			Dot:      runnerPresence != badge.PresenceNone,
			Anchor:   badge.BottomEnd,
			Overlap:  badge.Circular,
		}
		alertBadge := badge.Item{
			Dot:       true,
			Invisible: !d.AlertUnread.Get(),
			Tone:      badge.Danger,
			Label:     toolbarCopy(locale, "BadgeAlertsLabel"),
		}
		releaseBadge := badge.Item{
			Text:  "NEW",
			Tone:  badge.Accent,
			Label: toolbarCopy(locale, "BadgeReleaseLabel"),
		}
		return []toolbar.Group{
			{
				ID:    "triage",
				Label: toolbarCopy(locale, "GroupTriage"),
				Items: []toolbar.Item{
					{
						ID:        "reviews",
						Label:     toolbarCopy(locale, "ActReviews"),
						Icon:      icons.MessageSquare(),
						ShowLabel: true,
						Badge:     &reviewBadge,
					},
					{
						ID:        "runner",
						Label:     toolbarCopy(locale, "ActRunnerHealth"),
						Icon:      icons.Server(),
						ShowLabel: true,
						IconBadge: &runnerBadge,
					},
				},
			},
			{
				ID:    "signals",
				Label: toolbarCopy(locale, "GroupSignals"),
				Items: []toolbar.Item{
					{
						ID:        "alerts",
						Label:     toolbarCopy(locale, "ActAlerts"),
						Icon:      icons.Bell(),
						IconBadge: &alertBadge,
					},
					{
						ID:        "release-notes",
						Label:     toolbarCopy(locale, "ActReleaseNotes"),
						Icon:      icons.Sparkles(),
						ShowLabel: true,
						Badge:     &releaseBadge,
					},
				},
			},
		}
	default:
		isStaging := d.TargetEnv.Get() == "staging"
		isProd := d.TargetEnv.Get() == "prod"
		isSandbox := d.TargetEnv.Get() == "sandbox"
		return []toolbar.Group{
			{
				ID:    "prepare",
				Label: toolbarCopy(locale, "GroupPrepare"),
				Items: []toolbar.Item{
					{
						ID:        "format",
						Label:     toolbarCopy(locale, "ActFormat"),
						Icon:      icons.SlidersHorizontal(),
						ShowLabel: true,
					},
					{
						ID:        "sync-index",
						Label:     toolbarCopy(locale, "ActSyncIndex"),
						Icon:      icons.RefreshCw(),
						ShowLabel: true,
					},
					{
						ID:        "target",
						Label:     toolbarCopy(locale, "ActTarget", map[string]any{"env": toolbarEnvLabel(locale, d.TargetEnv.Get())}),
						Icon:      icons.Folder(),
						ShowLabel: true,
						Children: []menu.MenuGroup{
							{
								ID:    "envs",
								Label: toolbarCopy(locale, "GroupTargetEnv"),
								Items: []menu.Entry{
									{ID: "env:staging", Label: toolbarCopy(locale, "EnvStaging"), Selected: ui.NewSignal(isStaging)},
									{ID: "env:prod", Label: toolbarCopy(locale, "EnvProd"), Selected: ui.NewSignal(isProd)},
									{ID: "env:sandbox", Label: toolbarCopy(locale, "EnvSandbox"), Selected: ui.NewSignal(isSandbox)},
								},
							},
						},
					},
				},
			},
			{
				ID: "execute",
				Items: []toolbar.Item{
					{
						ID:        "run-pipeline",
						Label:     toolbarCopy(locale, "ActRunPipeline"),
						Icon:      icons.Play(),
						ShowLabel: true,
						Pinned:    true,
						Variant:   toolbar.VariantPrimary,
					},
				},
			},
		}
	}
}

func mountToolbar(index int, d *toolbarDemo, locale string, width func() float32, preview bool) {
	align := toolbar.AlignStart
	if index == 1 {
		align = toolbar.AlignEnd
	}
	type barCfg struct {
		width   float32
		summary toolbar.OverflowSummary
		size    theme.ControlSize
		chrome  bool
	}
	readCfg := func() barCfg {
		var w float32
		if preview {
			if index == 1 {
				w = 224
			}
		} else if width != nil {
			w = width()
		}
		sum := toolbar.OverflowSummaryDot
		if d.HideSummary.Get() {
			sum = toolbar.OverflowSummaryNone
		}
		return barCfg{
			width:   w,
			summary: sum,
			size:    d.sizeOpt(),
			chrome:  d.Chrome.Get(),
		}
	}
	groups := func() []toolbar.Group { return toolbarBuildGroups(locale, index, d) }
	mount := func() {
		ui.DynamicOn(readCfg, func(cfg barCfg) {
			o := toolbar.Options{
				Label:           prop.Str(toolbarCopy(locale, fmt.Sprintf("BarLabel%02d", index+1))),
				Align:           align,
				Width:           cfg.width,
				OverflowSummary: cfg.summary,
				Size:            cfg.size,
				Chrome:          cfg.chrome,
				OnAction:        d.recordAction,
			}
			bar := toolbar.Toolbar(d.Bar, groups, o).Disabled(d.Disabled.Get)
			if index == 1 {
				bar.OnShortcut(ui.Ctrl, ui.KeySemicolon, func() {
					if !d.Disabled.Peek() {
						d.recordAction("side-chat")
					}
				})
			}
		})
	}
	if preview {
		galleryReduced(true, mount)
	} else {
		galleryWithReduced(d.Reduced, mount)
	}
}

func renderToolbarPreview(index int, d *toolbarDemo) {
	d.ensureSeeded(index)
	locale := ui.Current().Locale()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center)).Children(func() {
		mountToolbar(index, d, locale, nil, true)
	})
}

func renderToolbarStage(index int, d *toolbarDemo, maxAvail float32) {
	d.ensureSeeded(index)
	pal := theme.TokensOf()
	locale := ui.Current().Locale()
	effectiveW := func() float32 {
		width := d.StageWidth.Get()
		if maxAvail > 120 {
			return min(width, maxAvail)
		}
		return width
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(14)).Children(func() {
		stage := ui.Column().Style(style.Width(effectiveW), style.MaxWidth(maxAvail), style.MinWidth(0), style.Padding(12, 14), style.Gap(10), theme.Style(func(t *theme.Tokens) style.Attr {
			return style.Of(style.Radius(t.Radius.Panel), style.Background(t.Surface.Inset))
		}), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.65)))
		if index == 1 {
			stage.Style(style.Align(style.End))
		}
		stage.Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
				ui.Text(func() string { return toolbarCopy(locale, "StageCaption", map[string]any{"width": int(effectiveW())}) }).Style(style.SingleLine(true), style.Font(func() string { return pal.Get().Typography.MonoFont }), style.FontSize(11), style.TextColor(style.Palette.TextMuted))
			})
			mountToolbar(index, d, locale, func() float32 { return max(108, effectiveW()-28) }, false)
		})
		// Width preset & step controls
		presets := toolbarWidthPresets(locale, index)
		ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
			ui.Text(toolbarCopy(locale, "WidthPresets")).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
			for _, p := range presets {
				p := p
				variant := func() button.Variant {
					if d.StageWidth.Get() == p.width {
						return button.Neutral
					}
					return button.Quiet
				}
				ui.DynamicOn(variant, func(v button.Variant) {
					button.Button(p.label, button.Options{Style: button.Style{Variant: v, Size: button.Small}}).OnClick(func() { d.StageWidth.Set(p.width) })
				})
			}
			button.Button("-36", button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).Disabled(func() bool { return d.StageWidth.Get() <= 140 }).Label(toolbarCopy(locale, "StepNarrower")).OnClick(func() {
				d.StageWidth.Set(max(136, d.StageWidth.Peek()-36))
			})
			button.Button("+36", button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).Disabled(func() bool { return d.StageWidth.Get() >= 620 }).Label(toolbarCopy(locale, "StepWider")).OnClick(func() {
				d.StageWidth.Set(min(620, d.StageWidth.Peek()+36))
			})
		})

		// Form-specific live state controls for Badged Overflow Toolbar (Toolbar-03)
		if index == 2 {
			ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Text(toolbarCopy(locale, "BadgeControls")).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
				button.Button("-", button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
				}).Disabled(func() bool { return d.Disabled.Get() || d.ReviewCount.Get() <= 0 }).Label(toolbarCopy(locale, "ReviewsDec")).OnClick(func() {
					if d.ReviewCount.Peek() > 0 {
						d.ReviewCount.Set(d.ReviewCount.Peek() - 1)
					}
				})
				button.Button("+", button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
				}).Disabled(d.Disabled.Get).Label(toolbarCopy(locale, "ReviewsInc")).OnClick(func() {
					d.ReviewCount.Set(d.ReviewCount.Peek() + 1)
				})
				button.Button("99+ (128)", button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Small},
				}).Disabled(d.Disabled.Get).OnClick(func() { d.ReviewCount.Set(128) })
				button.Button(toolbarCopy(locale, "ReviewsClear"), button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Small},
				}).Disabled(func() bool { return d.Disabled.Get() || d.ReviewCount.Get() == 0 }).OnClick(func() { d.ReviewCount.Set(0) })
				button.Button(toolbarCopy(locale, "CycleRunner"), button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Small},
				}).Disabled(d.Disabled.Get).OnClick(func() {
					switch badge.BadgePresence(d.RunnerState.Peek()) {
					case badge.PresenceOnline:
						d.RunnerState.Set(uint8(badge.PresenceDegraded))
					case badge.PresenceDegraded:
						d.RunnerState.Set(uint8(badge.PresenceError))
					default:
						d.RunnerState.Set(uint8(badge.PresenceOnline))
					}
				})
				checkbox.Checkbox(d.AlertUnread, checkbox.Options{
					Label: prop.Str(toolbarCopy(locale, "ToggleAlertDot")),
				}).Disabled(d.Disabled.Get)
			})
		}

		// Honest state receipt
		receipt := func() string { return toolbarReceiptText(locale, index, d) }
		ui.Text(receipt).Role(ui.RoleStatus).Style(paintutil.CaptionSize(theme.TokensOf()), style.FontFeatures("tnum"), paintutil.SecondaryText(pal))
	})
}

type widthPreset struct {
	label string
	width float32
}

func toolbarWidthPresets(locale string, index int) []widthPreset {
	switch index {
	case 1:
		return []widthPreset{
			{toolbarCopy(locale, "PresetReference"), 252},
			{toolbarCopy(locale, "PresetWide"), 560},
			{toolbarCopy(locale, "PresetTight"), 136},
		}
	case 2:
		return []widthPreset{
			{toolbarCopy(locale, "PresetWide"), 580},
			{toolbarCopy(locale, "PresetOverflow"), 260},
			{toolbarCopy(locale, "PresetTight"), 160},
		}
	case 3:
		return []widthPreset{
			{toolbarCopy(locale, "PresetWide"), 580},
			{toolbarCopy(locale, "PresetPinned"), 300},
			{toolbarCopy(locale, "PresetTight"), 168},
		}
	default:
		return []widthPreset{
			{toolbarCopy(locale, "PresetWide"), 600},
			{toolbarCopy(locale, "PresetMedium"), 380},
			{toolbarCopy(locale, "PresetTight"), 220},
		}
	}
}

func toolbarBoolLabel(locale string, on bool) string {
	if on {
		return toolbarCopy(locale, "StateOn")
	}
	return toolbarCopy(locale, "StateOff")
}

func toolbarActionLabel(locale string, index int, d *toolbarDemo, id string) string {
	if id == "" {
		return toolbarCopy(locale, "ReceiptNone")
	}
	groups := readers.UntrackValue(func() []toolbar.Group {
		return toolbarBuildGroups(locale, index, d)
	})
	for _, g := range groups {
		for _, it := range g.Items {
			if it.ID == id {
				return it.Label
			}
			if label := menuIntentLabel(it.Children, id); label != "" {
				return label
			}
		}
	}
	return id
}

func toolbarReceiptText(locale string, index int, d *toolbarDemo) string {
	last := toolbarActionLabel(locale, index, d, d.LastAction.Get())
	switch index {
	case 1:
		return toolbarCopy(locale, "ReceiptSession", map[string]any{
			"terminal": toolbarBoolLabel(locale, d.TerminalOpen.Get()),
			"awake":    toolbarBoolLabel(locale, d.KeepAwake.Get()),
			"last":     last,
		})
	case 2:
		return toolbarCopy(locale, "ReceiptBadges", map[string]any{
			"reviews": d.ReviewCount.Get(),
			"last":    last,
		})
	case 3:
		return toolbarCopy(locale, "ReceiptPinned", map[string]any{
			"env":  toolbarEnvLabel(locale, d.TargetEnv.Get()),
			"last": last,
		})
	default:
		count := d.ActionCount.Get()
		key := "ReceiptBasic"
		if count == 1 {
			key = "ReceiptBasicOne"
		}
		return toolbarCopy(locale, key, map[string]any{
			"count": count,
			"last":  last,
		})
	}
}

func (s *State) toolbarSections(index int) documentDetail {
	d := toolbarFormState(s, index)
	d.ensureSeeded(index)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: toolbarCopy(s.locale, "Usage"),
			Preview: func(width float32) {
				maxStage := min(float32(660), max(float32(180), width-16))
				renderToolbarStage(index, d, maxStage)
			},
			Settings: func() {
				c := ui.Current()
				locale := c.Locale()
				ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
					checkbox.Checkbox(d.Small, checkbox.Options{Label: prop.Str(toolbarCopy(locale, "OptSmall"))})
					checkbox.Checkbox(d.Chrome, checkbox.Options{Label: prop.Str(toolbarCopy(locale, "OptChrome"))})
					checkbox.Checkbox(d.Disabled, checkbox.Options{Label: prop.Str(toolbarCopy(locale, "OptDisabled"))})
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: prop.Str(toolbarCopy(locale, "OptReduceMotion"))})
					if index == 2 {
						checkbox.Checkbox(d.HideSummary, checkbox.Options{Label: prop.Str(toolbarCopy(locale, "OptHideSummary"))})
					}
				})
			},
		}},
		Code: compiledExample(fmt.Sprintf("Toolbar-%02d", index+1)),
	}
}

func toolbarCatalogEntry(index int) CatalogEntry {
	id := toolbarIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{
		Index:            toolbarBasePage + index,
		ID:               id,
		Name:             galleryText("zh-Hans", key+"_name"),
		ShortName:        galleryText("zh-Hans", key+"_short"),
		Purpose:          galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup:  "基础控件",
		NavigationModule: "工具栏",
		Category:         "导航",
		Topic:            "toolbar", Guide: "toolbar",
		sourceFile:  "toolbar.go",
		Measure:     MeasureReading,
		LivePreview: true,
		frame:       scrollFrame,
		sections:    func(s *State) documentDetail { return s.toolbarSections(index) },
	}
}
