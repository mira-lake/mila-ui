package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

const (
	projectNavigationHoverID = "project-navigation-hover-cards"
	sessionHoverFieldCount   = 8
)

type sessionHoverFieldSetting struct {
	id      string
	visible bool
}

type sessionHoverCodeKey struct {
	enabled  bool
	warmMode string
	reduced  bool
	fields   [sessionHoverFieldCount]sessionHoverFieldSetting
}

type sessionHoverCardsDemo struct {
	Scope             hovercard.Scope
	Enabled           bool
	WarmMode          string
	Reduced           bool
	LastEvent         string
	OpenCount         int
	Fields            []sessionHoverFieldSetting
	FieldOrder        reorderlist.State
	initialized       bool
	code              exampleCodeCache[sessionHoverCodeKey]
	cachedLocale      string
	cachedSession     sessionHoverSample
	cachedWorktree    sidebar.WorktreeHoverCardOptions
	cachedFieldLocale string
	cachedFieldKey    [sessionHoverFieldCount]sessionHoverFieldSetting
	cachedFields      []sidebar.SessionHoverField
}

type sessionHoverCardsFamily struct{ Form, Module, Preview sessionHoverCardsDemo }

func navHoverCopy(locale, key string) string { return galleryText(locale, "projectNavHover"+key) }

func defaultSessionHoverFields() []sessionHoverFieldSetting {
	return []sessionHoverFieldSetting{
		{id: "node", visible: true},
		{id: "worktree", visible: true},
		{id: "git", visible: true},
		{id: "queue", visible: true},
		{id: "model", visible: false},
		{id: "activity", visible: false},
		{id: "context", visible: false},
		{id: "plan", visible: false},
	}
}

func (d *sessionHoverCardsDemo) init() {
	if !d.initialized {
		d.Enabled = true
		d.WarmMode = "calm"
		d.Fields = defaultSessionHoverFields()
		d.initialized = true
	}
}

func (d *sessionHoverCardsDemo) reset() {
	d.Scope.Close()
	d.Enabled = true
	d.WarmMode = "calm"
	d.Reduced = false
	d.LastEvent = ""
	d.OpenCount = 0
	d.Fields = defaultSessionHoverFields()
}

func (d *sessionHoverCardsDemo) warmDelay() time.Duration {
	if d.WarmMode == "instant" {
		return -1
	}
	return hovercard.SlowWarmDelay
}

func (d *sessionHoverCardsDemo) fieldKey() [sessionHoverFieldCount]sessionHoverFieldSetting {
	var key [sessionHoverFieldCount]sessionHoverFieldSetting
	copy(key[:], d.Fields)
	return key
}

type sessionHoverSample struct {
	id             string
	titleKey       string
	program        string
	icon           *ui.SVG
	runtime        status.SessionRuntimeKind
	statusOpts     status.SessionStatusOptions
	worktreeBranch string
	activeWorkers  int
	familyWorkers  int
	values         map[string]string
	workers        []sidebar.SessionHoverWorker
}

func (d *sessionHoverCardsDemo) ensureSample(locale string) (sessionHoverSample, sidebar.WorktreeHoverCardOptions) {
	if d.cachedLocale != locale || d.cachedSession.id == "" {
		d.cachedLocale = locale
		d.cachedSession = sessionHoverSample{
			id:             "session-routing",
			titleKey:       "SessionRoutingTitle",
			program:        "Codex",
			icon:           brands.OpenAI(),
			runtime:        status.RuntimeAgent,
			statusOpts:     status.SessionStatusOptions{Tone: status.SessionRunning, Unread: true, QueuePaused: true, ReservePauseSlot: true},
			worktreeBranch: "feat/session-nav",
			activeWorkers:  3,
			familyWorkers:  12,
			values: map[string]string{
				"node":     "node-west-01",
				"worktree": "feat/session-nav",
				"git":      "+184 / -42 · 4 files",
				"queue":    navHoverCopy(locale, "QueuePausedDetail"),
				"model":    "Sol · medium",
				"activity": navHoverCopy(locale, "ActivityActive"),
				"context":  "68% · 136k / 200k",
				"plan":     navHoverCopy(locale, "PlanProgress"),
			},
			workers: []sidebar.SessionHoverWorker{
				{ID: "w1", Title: navHoverCopy(locale, "WorkerReview"), Runtime: status.RuntimeExec, Tone: status.SessionRunning, Detail: "2m 14s"},
				{ID: "w2", Title: navHoverCopy(locale, "WorkerTests"), Runtime: status.RuntimeExec, Tone: status.SessionRunning, Detail: "48s"},
				{ID: "w3", Title: navHoverCopy(locale, "WorkerDiff"), Runtime: status.RuntimeAgent, Tone: status.SessionWaiting, Detail: "5m 02s"},
			},
		}
		d.cachedWorktree = sidebar.WorktreeHoverCardOptions{
			ID:            "wt-session-nav",
			Branch:        "feat/session-nav",
			SyncSummary:   navHoverCopy(locale, "FeatSync"),
			ChangeSummary: navHoverCopy(locale, "FeatChanges"),
			Clean:         false,
			SessionCount:  2,
			RunningCount:  1,
			ActiveShells:  []string{"zsh"},
			Node:          "node-west-01",
			Path:          "/srv/worktrees/mila-ui/session-nav",
		}
		d.cachedFieldLocale = ""
	}
	fieldKey := d.fieldKey()
	if d.cachedFieldLocale != locale || d.cachedFieldKey != fieldKey {
		d.cachedFieldLocale = locale
		d.cachedFieldKey = fieldKey
		d.cachedFields = d.buildFields(locale, d.cachedSession.values)
	}
	return d.cachedSession, d.cachedWorktree
}

func buildSessionHoverFields(locale string, settings []sessionHoverFieldSetting, values map[string]string) []sidebar.SessionHoverField {
	if len(values) == 0 {
		return nil
	}
	fields := make([]sidebar.SessionHoverField, 0, len(settings))
	for _, setting := range settings {
		if !setting.visible {
			continue
		}
		val := values[setting.id]
		if val == "" {
			continue
		}
		var icon *ui.SVG
		mono := false
		switch setting.id {
		case "worktree":
			icon, mono = icons.GitBranch(), true
		case "node":
			icon, mono = icons.Server(), true
		case "model":
			icon = icons.Cpu()
		case "activity":
			icon = icons.Clock()
		case "git":
			icon, mono = icons.FileDiff(), true
		case "queue":
			icon = icons.ListOrdered()
		case "context":
			icon, mono = icons.Gauge(), true
		case "plan":
			icon = icons.ListChecks()
		}
		fields = append(fields, sidebar.SessionHoverField{
			ID:        setting.id,
			Label:     navHoverCopy(locale, "Field_"+setting.id),
			Value:     val,
			Icon:      icon,
			Monospace: mono,
		})
	}
	return fields
}

func (d *sessionHoverCardsDemo) buildFields(locale string, values map[string]string) []sidebar.SessionHoverField {
	return buildSessionHoverFields(locale, d.Fields, values)
}

func (d *sessionHoverCardsDemo) sessionCardOptions(locale string, appearance *theme.Appearance) sidebar.SessionHoverCardOptions {
	sample, _ := d.ensureSample(locale)
	title := navHoverCopy(locale, sample.titleKey)
	return sidebar.SessionHoverCardOptions{
		ID:             sample.id,
		Scope:          &d.Scope,
		Placement:      sidebar.HoverPlacementBottomStart,
		OpenDelay:      hovercard.SlowOpenDelay,
		WarmDelay:      d.warmDelay(),
		Disabled:       !d.Enabled,
		ReduceMotion:   d.Reduced,
		Appearance:     appearance,
		Program:        sample.program,
		ProgramIcon:    sample.icon,
		Title:          title,
		Runtime:        sample.runtime,
		Status:         sample.statusOpts,
		WorktreeBranch: sample.worktreeBranch,
		Fields:         d.cachedFields,
		Workers:        sample.workers,
		ActiveWorkers:  sample.activeWorkers,
		FamilyWorkers:  sample.familyWorkers,
		OnOpenFamily: func() {
			d.OpenCount++
			d.LastEvent = fmt.Sprintf("%s · %s (#%d)", navHoverCopy(locale, "FamilyOpenedPrefix"), title, d.OpenCount)
		},
	}
}

func (d *sessionHoverCardsDemo) worktreeCardOptions(locale string, appearance *theme.Appearance) sidebar.WorktreeHoverCardOptions {
	_, wt := d.ensureSample(locale)
	wt.Scope = &d.Scope
	wt.Placement = sidebar.HoverPlacementBottomStart
	wt.OpenDelay = hovercard.SlowOpenDelay
	wt.WarmDelay = d.warmDelay()
	wt.Disabled = !d.Enabled
	wt.ReduceMotion = d.Reduced
	wt.Appearance = appearance
	return wt
}

func renderSessionHoverTriggers(c *ui.Context, d *sessionHoverCardsDemo, appearance *theme.Appearance, compact bool) {
	d.init()
	locale := c.Locale()
	size := button.Medium
	if compact {
		size = button.Small
	}
	ui.Row(c).Wrap().Gap(theme.SpaceControl).AlignItems(ui.Center).Children(func() {
		c.Key("trigger-session")
		sessBtn := button.Button(c, navHoverCopy(locale, "TriggerSession"), button.Options{
			Style: button.Style{Variant: button.Neutral, Size: size, ReduceMotion: d.Reduced || compact},
			Icon:  icons.Sparkles(),
		})
		if !compact {
			sidebar.SessionHoverCard(c, sessBtn, d.sessionCardOptions(locale, appearance))
		}

		c.Key("trigger-worktree")
		wtBtn := button.Button(c, navHoverCopy(locale, "TriggerWorktree"), button.Options{
			Style: button.Style{Variant: button.Neutral, Size: size, ReduceMotion: d.Reduced || compact},
			Icon:  icons.GitBranch(),
		})
		if !compact {
			sidebar.WorktreeHoverCard(c, wtBtn, d.worktreeCardOptions(locale, appearance))
		}
	})
}

func sessionHoverSource(d *sessionHoverCardsDemo) string {
	d.init()
	key := sessionHoverCodeKey{d.Enabled, d.WarmMode, d.Reduced, d.fieldKey()}
	return d.code.get(key, func() string {
		warmExpr := "hovercard.SlowWarmDelay"
		if d.WarmMode == "instant" {
			warmExpr = "-1"
		}
		var visibleIDs []string
		for _, f := range d.Fields {
			if f.visible {
				visibleIDs = append(visibleIDs, fmt.Sprintf("%q", f.id))
			}
		}
		return fmt.Sprintf(`// Shared scope coordinates 380ms slow dwell and warm handoff across triggers.
sidebar.SessionHoverCard(c, sessionTrigger, sidebar.SessionHoverCardOptions{
    ID: "session-routing", Scope: &navScope,
    OpenDelay: hovercard.SlowOpenDelay, WarmDelay: %s,
    Disabled: %t, ReduceMotion: %t,
    Title: title, Runtime: status.RuntimeAgent,
    Status: status.SessionStatusOptions{Tone: status.SessionRunning, QueuePaused: true},
    Fields: orderedFields([]string{%s}),
    ActiveWorkers: 3, FamilyWorkers: 12,
    OnOpenFamily: openFamilyPanel,
})
sidebar.WorktreeHoverCard(c, worktreeTrigger, sidebar.WorktreeHoverCardOptions{
    ID: "wt-session-nav", Scope: &navScope,
    Branch: "feat/session-nav", ActiveShells: []string{"zsh"},
})`, warmExpr, !d.Enabled, d.Reduced, strings.Join(visibleIDs, ", "))
	})
}

func (s *State) projectNavigationHoverSections() []documentSection {
	d := &s.SessionHoverCards.Form
	if s.Browser.ModuleStageOnly {
		d = &s.SessionHoverCards.Module
	}
	d.init()
	return []documentSection{
		{ID: "usage", Title: navHoverCopy(s.locale, "Example"), Body: func(c *ui.Context, width float32) {
			locale := c.Locale()
			var feedback func()
			if d.LastEvent != "" {
				feedback = func() {
					ui.Text(c, d.LastEvent).FontSize(theme.FontCaption).TextColor(theme.TokensFor(c.Theme()).Text.Secondary).Role(ui.RoleStatus)
				}
			}
			s.documentExample(c, documentExampleOptions{
				ID:    projectNavigationHoverID,
				Label: navHoverCopy(locale, "Example"),
				Code:  sessionHoverSource(d),
				Preview: func() {
					ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
						renderSessionHoverTriggers(c, d, s.Appearance, false)
						ui.Text(c, navHoverCopy(locale, "HoverHint")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).TextAlign(ui.Center)
					})
				},
				Settings: func() {
					ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Children(func() {
						ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
							label := navHoverCopy(locale, "EnableSlowHover")
							ui.Text(c, label).FontSize(theme.FontLabel).TextColor(c.Theme().Text).SingleLine().AccessHidden(true)
							c.Key("enable-slow-hover")
							toggle.Switch(c, &d.Enabled, toggle.SwitchOptions{Label: label, ReduceMotion: d.Reduced})
						})
						ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
							label := navHoverCopy(locale, "WarmLabel")
							ui.Text(c, label).FontSize(theme.FontLabel).TextColor(c.Theme().Text).SingleLine().AccessHidden(true)
							ui.Box(c).Width(220).MaxWidthPercent(100).Shrink(0).Children(func() {
								c.Key("warm-mode")
								segmented.Segmented(c, &d.WarmMode, []segmented.SegmentOption{
									{ID: "calm", Label: navHoverCopy(locale, "WarmCalm")},
									{ID: "instant", Label: navHoverCopy(locale, "WarmInstant")},
								}, segmented.Options{Label: label, Size: button.Small, Block: true})
							})
						})
						c.Key("reduced")
						checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: navHoverCopy(locale, "Reduced")})

						ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Children(func() {
							fieldLabel := navHoverCopy(locale, "FieldOrderTitle")
							ui.Text(c, fieldLabel).FontSize(theme.FontCaption).FontWeight(600).TextColor(c.Theme().TextMuted)
							items := make([]reorderlist.Item, len(d.Fields))
							for i := range d.Fields {
								row := &d.Fields[i]
								title := navHoverCopy(locale, "Field_"+row.id)
								items[i] = reorderlist.Item{
									ID: row.id, Title: title,
									Actions: func(c *ui.Context) {
										c.Key("visible")
										toggle.Switch(c, &row.visible, toggle.SwitchOptions{
											Label:        fieldLabel + " · " + title,
											ReduceMotion: d.Reduced,
										})
									},
								}
							}
							reorderlist.List(c, &d.FieldOrder, items, reorderlist.Options{
								Surface: reorderlist.SurfaceInset, DragHandle: reorderlist.HandleRow,
								Label: fieldLabel, HideNumbers: true, Compact: true, ReduceMotion: d.Reduced,
								OnReorder: func(m reorderlist.Move) {
									d.Fields = reorderlist.MoveSlice(d.Fields, m.From, m.To)
								},
							})
						})
						ui.Row(c).FillWidth().Justify(ui.Start).Children(func() {
							c.Key("reset-hover-cards")
							button.Button(c, holdCopy(locale, "Reset"), button.Options{
								Style: button.Style{Variant: button.Quiet, Size: button.Small},
								Icon:  icons.RotateCcw(),
							}).OnClick(func() { d.reset() })
						})
					})
				},
				Feedback: feedback,
			})
		}},
		{ID: "anatomy", Title: navHoverCopy(s.locale, "AnatomyTitle"), Body: func(c *ui.Context, width float32) {
			locale := c.Locale()
			tok := theme.TokensFor(c.Theme())
			border := tok.Border.Floating
			if tok.HighContrast {
				border = tok.Border.Base
			}
			d.ensureSample(locale)
			s.documentExample(c, documentExampleOptions{
				ID:    "session-hover-anatomy",
				Label: navHoverCopy(locale, "AnatomyTitle"),
				Code:  "sidebar.SessionHoverCardContent(c, sessionCardOpts)\nsidebar.WorktreeHoverCardContent(c, worktreeCardOpts)",
				Preview: func() {
					ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceGroup).AlignItems(ui.Start).Children(func() {
						c.Key("session-card-frame")
						sFrame := ui.Box(c).Width(352).MaxWidthPercent(100).Padding(16).
							Border(theme.BorderWidthBase, border).Radius(theme.RadiusPanel)
						tok.ApplyFloatingMaterial(sFrame).Children(func() {
							sidebar.SessionHoverCardContent(c, d.sessionCardOptions(locale, s.Appearance))
						})

						c.Key("worktree-card-frame")
						wFrame := ui.Box(c).Width(352).MaxWidthPercent(100).Padding(16).
							Border(theme.BorderWidthBase, border).Radius(theme.RadiusPanel)
						tok.ApplyFloatingMaterial(wFrame).Children(func() {
							sidebar.WorktreeHoverCardContent(c, d.worktreeCardOptions(locale, s.Appearance))
						})
					})
				},
			})
		}},
		{ID: "contract", Title: navHoverCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, navHoverCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}

func projectNavigationHoverCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            795,
		ID:               projectNavigationHoverID,
		Name:             navHoverCopy("zh-Hans", "Name"),
		ShortName:        navHoverCopy("zh-Hans", "Name"),
		Purpose:          navHoverCopy("zh-Hans", "Description"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "项目与会话导航",
		Category:         "导航与菜单",
		Topic:            "project-navigation-hover-cards",
		sourceFile:       "project_navigation_hover.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.projectNavigationHoverSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.projectNavigationHoverSections() },
	}
}
