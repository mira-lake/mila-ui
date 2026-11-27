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

const projectNavigationHoverID = "project-navigation-hover-cards"

const sessionHoverFieldCount = 6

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
	SelectedID        string
	LastEvent         string
	OpenCount         int
	Fields            []sessionHoverFieldSetting
	FieldOrder        reorderlist.State
	initialized       bool
	code              exampleCodeCache[sessionHoverCodeKey]
	cachedLocale      string
	cachedSamples     []sessionHoverSample
	cachedWorktrees   []sidebar.WorktreeHoverCardOptions
	cachedFieldLocale string
	cachedFieldKey    [sessionHoverFieldCount]sessionHoverFieldSetting
	cachedFields      [][]sidebar.SessionHoverField
}

type sessionHoverCardsFamily struct{ Form, Module, Preview sessionHoverCardsDemo }

func navHoverCopy(locale, key string) string { return galleryText(locale, "projectNavHover"+key) }

func defaultSessionHoverFields() []sessionHoverFieldSetting {
	return []sessionHoverFieldSetting{
		{id: "worktree", visible: true},
		{id: "node", visible: true},
		{id: "model", visible: true},
		{id: "activity", visible: true},
		{id: "git", visible: true},
		{id: "queue", visible: true},
	}
}

func (d *sessionHoverCardsDemo) init() {
	if !d.initialized {
		d.Enabled = true
		d.WarmMode = "calm"
		d.SelectedID = "session-routing"
		d.Fields = defaultSessionHoverFields()
		d.initialized = true
	}
}

func (d *sessionHoverCardsDemo) reset() {
	d.Scope.Close()
	d.Enabled = true
	d.WarmMode = "calm"
	d.Reduced = false
	d.SelectedID = "session-routing"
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

func sessionHoverSamples(locale string) []sessionHoverSample {
	return []sessionHoverSample{
		{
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
				"worktree": "feat/session-nav",
				"node":     "node-west-01",
				"model":    "Sol · medium",
				"activity": navHoverCopy(locale, "ActivityActive"),
				"git":      "+184 / -42 · 4 files",
				"queue":    navHoverCopy(locale, "QueuePausedDetail"),
			},
			workers: []sidebar.SessionHoverWorker{
				{ID: "w1", Title: navHoverCopy(locale, "WorkerReview"), Runtime: status.RuntimeExec, Tone: status.SessionRunning, Detail: "2m 14s"},
				{ID: "w2", Title: navHoverCopy(locale, "WorkerTests"), Runtime: status.RuntimeExec, Tone: status.SessionRunning, Detail: "48s"},
				{ID: "w3", Title: navHoverCopy(locale, "WorkerDiff"), Runtime: status.RuntimeAgent, Tone: status.SessionWaiting, Detail: "5m 02s"},
			},
		},
		{
			id:         "session-cli-build",
			titleKey:   "SessionCLITitle",
			program:    "Claude",
			icon:       brands.Claude(),
			runtime:    status.RuntimeCLI,
			statusOpts: status.SessionStatusOptions{Tone: status.SessionHibernated, ReservePauseSlot: true},
			values: map[string]string{
				"worktree": "feat/session-nav",
				"node":     "node-west-01",
				"model":    "Claude · high",
				"activity": navHoverCopy(locale, "ActivityHibernated"),
				"git":      navHoverCopy(locale, "GitClean"),
				"queue":    "",
			},
			familyWorkers: 4,
		},
		{
			id:            "session-main-audit",
			titleKey:      "SessionAuditTitle",
			program:       "Gemini",
			icon:          brands.Gemini(),
			runtime:       status.RuntimeAgent,
			statusOpts:    status.SessionStatusOptions{Tone: status.SessionIdle, Unread: true, ReservePauseSlot: true},
			activeWorkers: 1,
			familyWorkers: 6,
			values: map[string]string{
				"worktree": "main",
				"node":     "node-east-02",
				"model":    "Gemini · medium",
				"activity": navHoverCopy(locale, "ActivityRecent"),
				"git":      navHoverCopy(locale, "GitClean"),
				"queue":    "",
			},
			workers: []sidebar.SessionHoverWorker{
				{ID: "w4", Title: navHoverCopy(locale, "WorkerContrast"), Runtime: status.RuntimeExec, Tone: status.SessionRunning, Detail: "19s"},
			},
		},
	}
}

func (d *sessionHoverCardsDemo) buildFields(locale string, values map[string]string) []sidebar.SessionHoverField {
	fields := make([]sidebar.SessionHoverField, 0, len(d.Fields))
	for _, setting := range d.Fields {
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

func (d *sessionHoverCardsDemo) ensureSamples(locale string) ([]sessionHoverSample, []sidebar.WorktreeHoverCardOptions) {
	if d.cachedLocale != locale || len(d.cachedSamples) == 0 {
		d.cachedLocale = locale
		d.cachedSamples = sessionHoverSamples(locale)
		d.cachedWorktrees = []sidebar.WorktreeHoverCardOptions{
			{
				ID:           "wt-main",
				Branch:       "main",
				SyncSummary:  navHoverCopy(locale, "MainSync"),
				Clean:        true,
				SessionCount: 1,
				RunningCount: 0,
				Node:         "node-east-02",
				Path:         "/srv/workspaces/mila-ui",
			},
			{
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
			},
		}
		d.cachedFieldLocale = ""
	}
	fieldKey := d.fieldKey()
	if d.cachedFieldLocale != locale || d.cachedFieldKey != fieldKey || len(d.cachedFields) != len(d.cachedSamples) {
		d.cachedFieldLocale = locale
		d.cachedFieldKey = fieldKey
		if cap(d.cachedFields) < len(d.cachedSamples) {
			d.cachedFields = make([][]sidebar.SessionHoverField, len(d.cachedSamples))
		} else {
			d.cachedFields = d.cachedFields[:len(d.cachedSamples)]
		}
		for i, sample := range d.cachedSamples {
			d.cachedFields[i] = d.buildFields(locale, sample.values)
		}
	}
	return d.cachedSamples, d.cachedWorktrees
}

func (d *sessionHoverCardsDemo) sessionCardOptions(locale string, index int, appearance *theme.Appearance) sidebar.SessionHoverCardOptions {
	samples, _ := d.ensureSamples(locale)
	sample := samples[index]
	title := navHoverCopy(locale, sample.titleKey)
	return sidebar.SessionHoverCardOptions{
		ID:             sample.id,
		Scope:          &d.Scope,
		Placement:      hovercard.EndStart,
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
		Fields:         d.cachedFields[index],
		Workers:        sample.workers,
		ActiveWorkers:  sample.activeWorkers,
		FamilyWorkers:  sample.familyWorkers,
		OnOpenFamily: func() {
			d.OpenCount++
			d.LastEvent = fmt.Sprintf("%s · %s (#%d)", navHoverCopy(locale, "FamilyOpenedPrefix"), title, d.OpenCount)
		},
	}
}

func (d *sessionHoverCardsDemo) worktreeCardOptions(locale string, index int, appearance *theme.Appearance) sidebar.WorktreeHoverCardOptions {
	_, worktrees := d.ensureSamples(locale)
	wt := worktrees[index]
	wt.Scope = &d.Scope
	wt.Placement = hovercard.EndStart
	wt.OpenDelay = hovercard.SlowOpenDelay
	wt.WarmDelay = d.warmDelay()
	wt.Disabled = !d.Enabled
	wt.ReduceMotion = d.Reduced
	wt.Appearance = appearance
	return wt
}

func renderSessionHoverNavPane(c *ui.Context, d *sessionHoverCardsDemo, appearance *theme.Appearance, compact bool) {
	d.init()
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())
	samples, worktrees := d.ensureSamples(locale)

	paneBG := tok.Surface.Subtle
	if tok.Mode == theme.AppearanceBlack {
		paneBG = tok.Surface.Canvas
	}
	paneW := float32(340)
	if compact {
		paneW = 290
	}
	ui.Column(c).Width(paneW).MaxWidthPercent(100).Padding(14, 12).Gap(theme.SpaceMicro).
		Background(paneBG).Border(theme.BorderWidthBase, tok.Border.Subtle).Radius(theme.RadiusPanel).
		Children(func() {
			// Project group header (0px flush).
			ui.Row(c).FillWidth().Height(26).Padding(0, theme.SpaceTight).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
				ui.Icon(c, icons.Folder()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(tok.Text.Muted).AccessHidden(true)
				ui.Text(c, "mila-ui").FontSize(theme.FontCaption).FontWeight(600).TextColor(tok.Text.Secondary).SingleLine()
			})

			// Worktree rows (hover 380ms for 4-line WorktreeHoverCard).
			for i, wt := range worktrees {
				c.Key(wt.ID)
				selected := d.SelectedID == wt.ID
				rowBG := ui.Transparent
				if selected {
					rowBG = tok.Surface.Hover
				}
				row := ui.ButtonBase(c).FillWidth().Height(30).Padding(0, theme.SpaceTight).
					Radius(theme.RadiusControl).Background(rowBG).
					AlignItems(ui.Center).Gap(theme.SpaceInline).Label(wt.Branch)
				wtID, branch := wt.ID, wt.Branch
				row.OnClick(func() {
					d.SelectedID = wtID
					d.LastEvent = navHoverCopy(locale, "WorktreeSelectedPrefix") + " · " + branch
				})
				row.Children(func() {
					ui.Icon(c, icons.GitBranch()).Size(13, 13).Shrink(0).TextColor(tok.Text.Muted).AccessHidden(true)
					ui.Text(c, wt.Branch).Grow(1).MinWidth(0).Font("monospace").FontSize(theme.FontCaption).
						TextColor(tok.Text.Secondary).SingleLine().Ellipsis("…").AccessHidden(true)
					for j, sh := range wt.ActiveShells {
						c.Key(fmt.Sprintf("wt-sh-%d", j))
						status.SessionRuntimeTag(c, status.SessionRuntimeOptions{Kind: status.RuntimeShell, Profile: sh})
					}
				})
				if !compact {
					sidebar.WorktreeHoverCard(c, row, d.worktreeCardOptions(locale, i, appearance))
				}
			}

			ui.Box(c).FillWidth().Height(theme.BorderWidthBase).Margin(4, 0).Background(tok.Border.Hairline)

			// Interactive Session rows (strictly Agent / CLI; hover 380ms for SessionHoverCard).
			for i, sample := range samples {
				c.Key(sample.id)
				title := navHoverCopy(locale, sample.titleKey)
				selected := d.SelectedID == sample.id
				rowBG := ui.Transparent
				if selected {
					rowBG = tok.Surface.Hover
				}
				unread := status.SessionHasUnread(sample.statusOpts.Tone, sample.statusOpts.Unread)
				row := ui.ButtonBase(c).FillWidth().Height(34).Padding(0, theme.SpaceTight).
					Radius(theme.RadiusControl).Background(rowBG).
					AlignItems(ui.Center).Gap(theme.SpaceInline).Label(title)
				sampleID := sample.id
				row.OnClick(func() {
					d.SelectedID = sampleID
					d.LastEvent = navHoverCopy(locale, "SessionSelectedPrefix") + " · " + title
				})
				row.Children(func() {
					iconColor := tok.Text.Secondary
					if unread {
						iconColor = status.SessionUnreadColor(c.Theme())
					}
					ui.Icon(c, sample.icon).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(iconColor).AccessHidden(true)
					if sample.worktreeBranch != "" {
						status.SessionWorktreeBadge(c, status.SessionWorktreeOptions{Branch: sample.worktreeBranch})
					}
					weight := 400
					if selected {
						weight = 500
					}
					ui.Text(c, title).Grow(1).MinWidth(0).FontSize(theme.FontLabel).FontWeight(weight).
						TextColor(tok.Text.Primary).SingleLine().Ellipsis("…").AccessHidden(true)
					status.SessionRuntimeTag(c, status.SessionRuntimeOptions{Kind: sample.runtime})
					status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{Count: sample.activeWorkers, Tone: status.SessionWorkerActive})
					dotOpts := sample.statusOpts
					dotOpts.ReduceMotion = d.Reduced || compact
					status.SessionStatusDot(c, dotOpts)
				})
				if !compact {
					sidebar.SessionHoverCard(c, row, d.sessionCardOptions(locale, i, appearance))
				}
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
		return fmt.Sprintf(`// Shared scope coordinates single-open exclusivity and warm handoff.
sidebar.SessionHoverCard(c, sessionRow, sidebar.SessionHoverCardOptions{
    ID: "session-routing", Scope: &navScope,
    OpenDelay: hovercard.SlowOpenDelay, WarmDelay: %s,
    Disabled: %t, ReduceMotion: %t,
    Title: title, Runtime: status.RuntimeAgent,
    Status: status.SessionStatusOptions{Tone: status.SessionRunning, QueuePaused: true},
    Fields: orderedFields([]string{%s}),
    ActiveWorkers: 3, FamilyWorkers: 12,
    OnOpenFamily: openFamilyPanel,
})
sidebar.WorktreeHoverCard(c, worktreeRow, sidebar.WorktreeHoverCardOptions{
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
					ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
						renderSessionHoverNavPane(c, d, s.Appearance, false)
						ui.Text(c, navHoverCopy(locale, "HoverHint")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
					})
				},
				Settings: func() {
					ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Children(func() {
						ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
							label := navHoverCopy(locale, "EnableSlowHover")
							ui.Text(c, label).FontSize(theme.FontLabel).TextColor(c.Theme().Text).SingleLine()
							c.Key("enable-slow-hover")
							toggle.Switch(c, &d.Enabled, toggle.SwitchOptions{Label: label, ReduceMotion: d.Reduced})
						})
						c.Key("warm-mode")
						segmented.Segmented(c, &d.WarmMode, []segmented.SegmentOption{
							{ID: "calm", Label: navHoverCopy(locale, "WarmCalm")},
							{ID: "instant", Label: navHoverCopy(locale, "WarmInstant")},
						}, segmented.Options{Label: navHoverCopy(locale, "WarmLabel"), Size: button.Small})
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
			d.ensureSamples(locale)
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
							sidebar.SessionHoverCardContent(c, d.sessionCardOptions(locale, 0, s.Appearance))
						})

						c.Key("worktree-card-frame")
						wFrame := ui.Box(c).Width(352).MaxWidthPercent(100).Padding(16).
							Border(theme.BorderWidthBase, border).Radius(theme.RadiusPanel)
						tok.ApplyFloatingMaterial(wFrame).Children(func() {
							sidebar.WorktreeHoverCardContent(c, d.worktreeCardOptions(locale, 1, s.Appearance))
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
		Index:            794,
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
