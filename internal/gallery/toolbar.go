package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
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

func toolbarIndex(id string) int { return slices.Index(toolbarIDs, id) }

func toolbarCopy(language, key string, args ...map[string]any) string {
	return galleryText(language, "toolbar"+key, args...)
}

type toolbarCodeKey struct {
	index                                      int
	language                                   string
	width                                      int
	small, chrome, disabled, reduced, noDotSum bool
	reviewCount                                int
}

type toolbarDemo struct {
	Seeded      bool
	Bar         toolbar.State
	StageWidth  float32
	Small       bool
	Chrome      bool
	Disabled    bool
	Reduced     bool
	HideSummary bool

	// Toolbar-02: compact session & switch strip
	OverviewOpen bool
	TerminalOpen bool
	KeepAwake    bool

	// Toolbar-03: caller-supplied badge facts
	ReviewCount int
	RunnerState badge.BadgePresence
	AlertUnread bool

	// Toolbar-04: pinned primary & cascading submenu
	TargetEnv string

	LastAction  string
	ActionCount int

	code exampleCodeCache[toolbarCodeKey]
}

type toolbarFamily struct {
	Forms    [4]toolbarDemo
	Modules  [4]toolbarDemo
	Previews [4]toolbarDemo
}

func (d *toolbarDemo) ensureSeeded(index int) {
	if d.Seeded {
		return
	}
	d.Seeded = true
	d.TerminalOpen = true
	d.ReviewCount = 3
	d.RunnerState = badge.PresenceDegraded
	d.AlertUnread = true
	d.TargetEnv = "staging"
	switch index {
	case 0:
		d.StageWidth = 380
		d.Chrome = true
	case 1:
		d.StageWidth = 252
		d.Small = true
	case 2:
		d.StageWidth = 260
		d.Chrome = true
	case 3:
		d.StageWidth = 300
		d.Chrome = true
	}
}

func toolbarFormState(s *State, index int) *toolbarDemo {
	if s.Browser.ModuleStageOnly {
		return &s.Toolbars.Modules[index]
	}
	return &s.Toolbars.Forms[index]
}

func (d *toolbarDemo) recordAction(id string) {
	d.LastAction = id
	d.ActionCount++
}

func (d *toolbarDemo) sizeOpt() button.Size {
	if d.Small {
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
						ID:      "overview",
						Label:   toolbarCopy(locale, "ActOverview"),
						Icon:    icons.TableProperties(),
						Variant: toolbar.VariantSubtle,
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
						Checked: &d.OverviewOpen,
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
						Checked: &d.TerminalOpen,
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
						Checked:     &d.KeepAwake,
						Switch:      true,
					},
				},
			},
		}

	case 2:
		reviewBadge := badge.BadgeOptions{
			Count: d.ReviewCount,
			Tone:  badge.BadgeBrand,
			Label: toolbarCopy(locale, "BadgeReviewsLabel"),
		}
		runnerBadge := badge.PresenceBadge(d.RunnerState)
		alertBadge := badge.BadgeOptions{
			Dot:       true,
			Invisible: !d.AlertUnread,
			Tone:      badge.BadgeDanger,
			Label:     toolbarCopy(locale, "BadgeAlertsLabel"),
		}
		releaseBadge := badge.BadgeOptions{
			Text:  "NEW",
			Tone:  badge.BadgeAccent,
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
		isStaging := d.TargetEnv == "staging"
		isProd := d.TargetEnv == "prod"
		isSandbox := d.TargetEnv == "sandbox"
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
						Label:     toolbarCopy(locale, "ActTarget", map[string]any{"env": toolbarEnvLabel(locale, d.TargetEnv)}),
						Icon:      icons.Folder(),
						ShowLabel: true,
						Children: []menu.MenuGroup{
							{
								ID:    "envs",
								Label: toolbarCopy(locale, "GroupTargetEnv"),
								Items: []menu.MenuEntry{
									{ID: "env:staging", Label: toolbarCopy(locale, "EnvStaging"), Checked: &isStaging},
									{ID: "env:prod", Label: toolbarCopy(locale, "EnvProd"), Checked: &isProd},
									{ID: "env:sandbox", Label: toolbarCopy(locale, "EnvSandbox"), Checked: &isSandbox},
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

func renderToolbarPreview(c *ui.Context, index int, d *toolbarDemo, appearance *theme.Appearance) {
	d.ensureSeeded(index)
	locale := c.Locale()
	summaryMode := toolbar.OverflowSummaryDot
	if d.HideSummary {
		summaryMode = toolbar.OverflowSummaryNone
	}
	align := toolbar.AlignStart
	previewW := float32(0)
	if index == 1 {
		align = toolbar.AlignEnd
		previewW = 224
	}
	ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Children(func() {
		toolbar.Toolbar(c, &d.Bar, toolbarBuildGroups(locale, index, d), toolbar.Options{
			Label:           toolbarCopy(locale, fmt.Sprintf("BarLabel%02d", index+1)),
			OverflowSummary: summaryMode,
			Size:            d.sizeOpt(),
			Align:           align,
			Chrome:          d.Chrome,
			Disabled:        d.Disabled,
			ReduceMotion:    true,
			Width:           previewW,
			Appearance:      appearance,
			OnAction: func(id string) {
				if env, ok := strings.CutPrefix(id, "env:"); ok {
					d.TargetEnv = env
				}
				d.recordAction(id)
			},
		})
	})
}

func renderToolbarStage(c *ui.Context, index int, d *toolbarDemo, appearance *theme.Appearance, maxAvail float32) {
	d.ensureSeeded(index)
	t := c.Theme()
	pal := theme.Colors(t.Dark)
	locale := c.Locale()

	effectiveW := d.StageWidth
	if maxAvail > 120 && effectiveW > maxAvail {
		effectiveW = maxAvail
	}

	summaryMode := toolbar.OverflowSummaryDot
	if d.HideSummary {
		summaryMode = toolbar.OverflowSummaryNone
	}
	align := toolbar.AlignStart
	if index == 1 {
		align = toolbar.AlignEnd
	}

	ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(14).Children(func() {
		// Bounded resizable toolbar frame so responsive overflow is directly testable.
		stage := ui.Column(c).Width(effectiveW).MaxWidth(maxAvail).MinWidth(0).Padding(12, 14).Gap(10).
			Radius(theme.RadiusPanel).Background(pal.Inset).Border(1, t.Border.Alpha(.65))
		if index == 1 {
			stage.AlignItems(ui.End)
		}
		stage.Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				ui.Text(c, toolbarCopy(locale, "StageCaption", map[string]any{"width": int(effectiveW)})).
					SingleLine().Font("monospace").FontSize(11).TextColor(t.TextMuted)
			})
			toolbar.Toolbar(c, &d.Bar, toolbarBuildGroups(locale, index, d), toolbar.Options{
				Label:           toolbarCopy(locale, fmt.Sprintf("BarLabel%02d", index+1)),
				OverflowSummary: summaryMode,
				Size:            d.sizeOpt(),
				Align:           align,
				Chrome:          d.Chrome,
				Disabled:        d.Disabled,
				ReduceMotion:    d.Reduced,
				Width:           max(108, effectiveW-28),
				Appearance:      appearance,
				OnAction: func(id string) {
					if env, ok := strings.CutPrefix(id, "env:"); ok {
						d.TargetEnv = env
					}
					d.recordAction(id)
				},
			})
		})

		// Width preset & step controls
		presets := toolbarWidthPresets(locale, index)
		ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, toolbarCopy(locale, "WidthPresets")).FontSize(theme.FontCaption).TextColor(t.TextMuted)
			for _, p := range presets {
				v := button.Quiet
				if int(d.StageWidth) == int(p.width) {
					v = button.Neutral
				}
				wVal := p.width
				c.Key(fmt.Sprintf("preset-%d", int(wVal)))
				button.Button(c, p.label, button.ButtonOptions{
					Style: button.ButtonStyle{Variant: v, Size: button.Small},
				}).OnClick(func() { d.StageWidth = wVal })
			}
			c.Key("step-narrower")
			button.Button(c, "-36", button.ButtonOptions{
				Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: d.StageWidth <= 140},
			}).Label(toolbarCopy(locale, "StepNarrower")).OnClick(func() {
				d.StageWidth = max(136, d.StageWidth-36)
			})
			c.Key("step-wider")
			button.Button(c, "+36", button.ButtonOptions{
				Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: d.StageWidth >= 620},
			}).Label(toolbarCopy(locale, "StepWider")).OnClick(func() {
				d.StageWidth = min(620, d.StageWidth+36)
			})
		})

		// Form-specific live state controls for Badged Overflow Toolbar (Toolbar-03)
		if index == 2 {
			ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, toolbarCopy(locale, "BadgeControls")).FontSize(theme.FontCaption).TextColor(t.TextMuted)
				c.Key("rev-dec")
				button.Button(c, "-", button.ButtonOptions{
					Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small, Disabled: d.Disabled || d.ReviewCount <= 0},
				}).Label(toolbarCopy(locale, "ReviewsDec")).OnClick(func() {
					if d.ReviewCount > 0 {
						d.ReviewCount--
					}
				})
				c.Key("rev-inc")
				button.Button(c, "+", button.ButtonOptions{
					Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small, Disabled: d.Disabled},
				}).Label(toolbarCopy(locale, "ReviewsInc")).OnClick(func() {
					d.ReviewCount++
				})
				c.Key("rev-cap")
				button.Button(c, "99+ (128)", button.ButtonOptions{
					Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: d.Disabled},
				}).OnClick(func() { d.ReviewCount = 128 })
				c.Key("rev-clear")
				button.Button(c, toolbarCopy(locale, "ReviewsClear"), button.ButtonOptions{
					Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: d.Disabled || d.ReviewCount == 0},
				}).OnClick(func() { d.ReviewCount = 0 })
				c.Key("runner-cycle")
				button.Button(c, toolbarCopy(locale, "CycleRunner"), button.ButtonOptions{
					Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: d.Disabled},
				}).OnClick(func() {
					switch d.RunnerState {
					case badge.PresenceOnline:
						d.RunnerState = badge.PresenceDegraded
					case badge.PresenceDegraded:
						d.RunnerState = badge.PresenceError
					default:
						d.RunnerState = badge.PresenceOnline
					}
				})
				c.Key("alert-dot")
				checkbox.Checkbox(c, &d.AlertUnread, checkbox.CheckboxOptions{
					Label:    toolbarCopy(locale, "ToggleAlertDot"),
					Disabled: d.Disabled,
				})
			})
		}

		// Honest state receipt
		receipt := toolbarReceiptText(locale, index, d)
		ui.Text(c, receipt).Role(ui.RoleStatus).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(pal.Secondary)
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

func toolbarReceiptText(locale string, index int, d *toolbarDemo) string {
	last := d.LastAction
	if last == "" {
		last = toolbarCopy(locale, "ReceiptNone")
	}
	switch index {
	case 1:
		return toolbarCopy(locale, "ReceiptSession", map[string]any{
			"terminal": d.TerminalOpen,
			"awake":    d.KeepAwake,
			"last":     last,
		})
	case 2:
		return toolbarCopy(locale, "ReceiptBadges", map[string]any{
			"reviews": d.ReviewCount,
			"last":    last,
		})
	case 3:
		return toolbarCopy(locale, "ReceiptPinned", map[string]any{
			"env":  toolbarEnvLabel(locale, d.TargetEnv),
			"last": last,
		})
	default:
		return toolbarCopy(locale, "ReceiptBasic", map[string]any{
			"count": d.ActionCount,
			"last":  last,
		})
	}
}

func toolbarCode(index int, d *toolbarDemo, language string) string {
	d.ensureSeeded(index)
	key := toolbarCodeKey{
		index:       index,
		language:    language,
		width:       int(d.StageWidth),
		small:       d.Small,
		chrome:      d.Chrome,
		disabled:    d.Disabled,
		reduced:     d.Reduced,
		noDotSum:    d.HideSummary,
		reviewCount: d.ReviewCount,
	}
	return d.code.get(key, func() string {
		sz := "button.Medium"
		if d.Small {
			sz = "button.Small"
		}
		switch index {
		case 1:
			return fmt.Sprintf(
				"var state toolbar.State\ngroups := []toolbar.Group{\n    {ID: \"view\", Items: []toolbar.Item{\n        {ID: \"overview\", Label: %q, Icon: icons.TableProperties(), Variant: toolbar.VariantSubtle, Checked: &host.Overview},\n    }},\n    {ID: \"tools\", Items: []toolbar.Item{\n        {ID: \"terminal\", Label: %q, Icon: icons.Terminal(), Checked: &host.TerminalOpen},\n        {ID: \"new-terminal\", Label: %q, Icon: icons.SquarePlus()},\n        {ID: \"run-task\", Label: %q, Icon: icons.Play()},\n        {ID: \"open-folder\", Label: %q, Icon: icons.Folder()},\n    }},\n    {ID: \"chat\", Items: []toolbar.Item{\n        {ID: \"side-chat\", Label: %q, Icon: icons.MessageSquare(), Shortcut: &menu.MenuShortcut{Hint: \"Ctrl+;\", Modifiers: ui.Ctrl, Key: ui.KeySemicolon}},\n    }},\n    {ID: \"power\", Items: []toolbar.Item{\n        {ID: \"keep-awake\", Label: %q, Description: %q, Checked: &host.KeepAwake, Switch: true},\n    }},\n}\ntoolbar.Toolbar(c, &state, groups, toolbar.Options{\n    Label: %q, Size: %s, Align: toolbar.AlignEnd, Disabled: %t,\n    OnAction: host.Dispatch,\n})",
				toolbarCopy(language, "ActOverview"),
				toolbarCopy(language, "ActTerminal"),
				toolbarCopy(language, "ActNewTerminal"),
				toolbarCopy(language, "ActRunTask"),
				toolbarCopy(language, "ActOpenFolder"),
				toolbarCopy(language, "ActSideChat"),
				toolbarCopy(language, "ActKeepAwake"),
				toolbarCopy(language, "ActKeepAwakeDesc"),
				toolbarCopy(language, "BarLabel02"),
				sz, d.Disabled,
			)
		case 2:
			sum := "toolbar.OverflowSummaryDot"
			if d.HideSummary {
				sum = "toolbar.OverflowSummaryNone"
			}
			return fmt.Sprintf(
				"reviewBadge := badge.BadgeOptions{Count: %d, Tone: badge.BadgeBrand, Label: %q}\nrunnerBadge := badge.PresenceBadge(host.RunnerPresence)\nalertBadge := badge.BadgeOptions{Dot: true, Invisible: !host.AlertUnread, Tone: badge.BadgeDanger}\ngroups := []toolbar.Group{\n    {ID: \"triage\", Items: []toolbar.Item{\n        {ID: \"reviews\", Label: %q, Icon: icons.MessageSquare(), ShowLabel: true, Badge: &reviewBadge},\n        {ID: \"runner\", Label: %q, Icon: icons.Server(), ShowLabel: true, IconBadge: &runnerBadge},\n    }},\n    {ID: \"signals\", Items: []toolbar.Item{\n        {ID: \"alerts\", Label: %q, Icon: icons.Bell(), IconBadge: &alertBadge},\n    }},\n}\ntoolbar.Toolbar(c, &state, groups, toolbar.Options{\n    Label: %q, OverflowSummary: %s, Size: %s, Chrome: %t, Disabled: %t,\n})",
				d.ReviewCount,
				toolbarCopy(language, "BadgeReviewsLabel"),
				toolbarCopy(language, "ActReviews"),
				toolbarCopy(language, "ActRunnerHealth"),
				toolbarCopy(language, "ActAlerts"),
				toolbarCopy(language, "BarLabel03"),
				sum, sz, d.Chrome, d.Disabled,
			)
		case 3:
			return fmt.Sprintf(
				"groups := []toolbar.Group{\n    {ID: \"prepare\", Items: []toolbar.Item{\n        {ID: \"format\", Label: %q, Icon: icons.SlidersHorizontal(), ShowLabel: true},\n        {ID: \"target\", Label: %q, Icon: icons.Folder(), ShowLabel: true, Children: targetMenuGroups},\n    }},\n    {ID: \"execute\", Items: []toolbar.Item{\n        {ID: \"run-pipeline\", Label: %q, Icon: icons.Play(), ShowLabel: true, Pinned: true, Variant: toolbar.VariantPrimary},\n    }},\n}\ntoolbar.Toolbar(c, &state, groups, toolbar.Options{\n    Label: %q, Size: %s, Chrome: %t, Disabled: %t, OnAction: host.Dispatch,\n})",
				toolbarCopy(language, "ActFormat"),
				toolbarCopy(language, "ActTarget", map[string]any{"env": toolbarEnvLabel(language, d.TargetEnv)}),
				toolbarCopy(language, "ActRunPipeline"),
				toolbarCopy(language, "BarLabel04"),
				sz, d.Chrome, d.Disabled,
			)
		default:
			return fmt.Sprintf(
				"var state toolbar.State\ngroups := []toolbar.Group{\n    {ID: \"session\", Items: []toolbar.Item{\n        {ID: \"overview\", Label: %q, Icon: icons.TableProperties(), Variant: toolbar.VariantSubtle},\n        {ID: \"run-checks\", Label: %q, Icon: icons.Play(), ShowLabel: true},\n    }},\n    {ID: \"workspace\", Items: []toolbar.Item{\n        {ID: \"switch-branch\", Label: %q, Icon: icons.GitBranch(), ShowLabel: true},\n        {ID: \"audit-policy\", Label: %q, Icon: icons.Lock(), Disabled: true},\n    }},\n    {ID: \"danger\", Items: []toolbar.Item{\n        {ID: \"clear-cache\", Label: %q, Icon: icons.Trash2(), ShowLabel: true, Danger: true},\n    }},\n}\ntoolbar.Toolbar(c, &state, groups, toolbar.Options{\n    Label: %q, Size: %s, Chrome: %t, Disabled: %t, ReduceMotion: %t,\n    OnAction: host.Dispatch,\n})",
				toolbarCopy(language, "ActOverview"),
				toolbarCopy(language, "ActRunChecks"),
				toolbarCopy(language, "ActSwitchBranch"),
				toolbarCopy(language, "ActAuditPolicy"),
				toolbarCopy(language, "ActClearCache"),
				toolbarCopy(language, "BarLabel01"),
				sz, d.Chrome, d.Disabled, d.Reduced,
			)
		}
	})
}

func (s *State) toolbarSections(index int) []documentSection {
	d := toolbarFormState(s, index)
	return []documentSection{
		{
			ID:    "usage",
			Title: toolbarCopy(s.locale, "Usage"),
			Body: func(c *ui.Context, width float32) {
				s.documentExample(c, documentExampleOptions{
					ID:    "usage",
					Label: toolbarCopy(c.Locale(), "Usage"),
					Code:  toolbarCode(index, d, c.Locale()),
					Preview: func() {
						maxStage := min(float32(660), max(float32(180), width-16))
						renderToolbarStage(c, index, d, s.Appearance, maxStage)
					},
					Settings: func() {
						locale := c.Locale()
						ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
							checkbox.Checkbox(c, &d.Small, checkbox.CheckboxOptions{Label: toolbarCopy(locale, "OptSmall")})
							checkbox.Checkbox(c, &d.Chrome, checkbox.CheckboxOptions{Label: toolbarCopy(locale, "OptChrome")})
							checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: toolbarCopy(locale, "OptDisabled")})
							checkbox.Checkbox(c, &d.Reduced, checkbox.CheckboxOptions{Label: toolbarCopy(locale, "OptReduceMotion")})
							if index == 2 {
								checkbox.Checkbox(c, &d.HideSummary, checkbox.CheckboxOptions{Label: toolbarCopy(locale, "OptHideSummary")})
							}
						})
					},
				})
			},
		},
		{
			ID:    "contract",
			Title: toolbarCopy(s.locale, "ContractTitle"),
			Body: func(c *ui.Context, _ float32) {
				ui.Text(c, toolbarCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
			},
		},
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
		Doc:              "docs/components/toolbar.md",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.toolbarSections(index) },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.toolbarSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
