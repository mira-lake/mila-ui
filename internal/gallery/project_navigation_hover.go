package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

const (
	projectNavigationHoverID = "project-navigation-hover-cards"
	sessionHoverFieldCount   = 8
)

type sessionHoverFieldSetting struct {
	id      string
	visible bool
}

type navFieldSet [sessionHoverFieldCount]sessionHoverFieldSetting

type sessionHoverCardsDemo struct {
	Scope             hovercard.Scope
	Enabled           *ui.Signal[bool]
	WarmMode          *ui.Signal[string]
	Reduced           *ui.Signal[bool]
	OpenCount         *ui.Signal[int]
	Fields            *ui.Signal[*navFieldSet]
	FieldOrder        reorderlist.State
	initialized       bool
	cachedLocale      string
	cachedSession     sessionHoverSample
	cachedWorktree    sidebar.WorktreeHoverCardOptions
	cachedFieldLocale string
	cachedFieldKey    navFieldSet
	cachedFields      []sidebar.SessionHoverField
}

type sessionHoverCardsFamily struct{ Form, Module, Preview sessionHoverCardsDemo }

func navHoverCopy(locale, key string) string { return galleryText(locale, "projectNavHover"+key) }

func defaultSessionHoverFields() navFieldSet {
	return navFieldSet{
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
		d.Enabled = ui.NewSignal(true)
		d.WarmMode = ui.NewSignal("calm")
		d.Reduced = ui.NewSignal(false)
		d.OpenCount = ui.NewSignal(0)
		d.Fields = ui.NewSignalFunc(new(defaultSessionHoverFields()), func(a, b *navFieldSet) bool { return *a == *b })
		d.initialized = true
	}
}

func (d *sessionHoverCardsDemo) reset() {
	d.Scope.Dismiss()
	d.FieldOrder.Cancel()
	d.Enabled.Set(true)
	d.WarmMode.Set("calm")
	d.Reduced.Set(false)
	d.OpenCount.Set(0)
	d.Fields.Set(new(defaultSessionHoverFields()))
}

func (d *sessionHoverCardsDemo) warmDelay() time.Duration {
	if d.WarmMode.Get() == "instant" {
		return -1
	}
	return hovercard.SlowWarmDelay
}

type sessionHoverSample struct {
	id             string
	titleKey       string
	program        string
	icon           *ui.SVG
	runtime        session.RuntimeKind
	statusOpts     sidebar.SessionStatus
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
			runtime:        session.RuntimeAgent,
			statusOpts:     sidebar.SessionStatus{Tone: session.Running, Unread: true, QueuePaused: true, ReservePauseSlot: true},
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
				{ID: "w1", Title: navHoverCopy(locale, "WorkerReview"), Runtime: session.RuntimeExec, Tone: session.Running, Detail: "2m 14s"},
				{ID: "w2", Title: navHoverCopy(locale, "WorkerTests"), Runtime: session.RuntimeExec, Tone: session.Running, Detail: "48s"},
				{ID: "w3", Title: navHoverCopy(locale, "WorkerDiff"), Runtime: session.RuntimeAgent, Tone: session.Waiting, Detail: "5m 02s"},
			},
		}
		d.cachedWorktree = sidebar.WorktreeHoverCardOptions{
			ID:            "wt-session-nav",
			Branch:        prop.Str("feat/session-nav"),
			SyncSummary:   prop.Str(navHoverCopy(locale, "FeatSync")),
			ChangeSummary: prop.Str(navHoverCopy(locale, "FeatChanges")),
			SessionCount:  func() int { return 2 },
			RunningCount:  func() int { return 1 },
			ActiveShells:  func() []string { return []string{"zsh"} },
			Node:          prop.Str("node-west-01"),
			Path:          prop.Str("/srv/worktrees/mila-ui/session-nav"),
		}
		d.cachedFieldLocale = ""
	}
	return d.cachedSession, d.cachedWorktree
}

func buildSessionHoverFields(locale string, settings navFieldSet, values map[string]string) []sidebar.SessionHoverField {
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

func (d *sessionHoverCardsDemo) sessionCardOptions(locale string) sidebar.SessionHoverCardOptions {
	sample, _ := d.ensureSample(locale)
	fields := *d.Fields.Get()
	if d.cachedFieldLocale != locale || d.cachedFieldKey != fields {
		d.cachedFieldLocale, d.cachedFieldKey = locale, fields
		d.cachedFields = buildSessionHoverFields(locale, fields, sample.values)
	}
	title := navHoverCopy(locale, sample.titleKey)
	return sidebar.SessionHoverCardOptions{
		ID:             sample.id,
		Scope:          &d.Scope,
		Program:        prop.Str(sample.program),
		ProgramIcon:    func() *ui.SVG { return sample.icon },
		Title:          prop.Str(title),
		Runtime:        func() session.RuntimeKind { return sample.runtime },
		Status:         func() sidebar.SessionStatus { return sample.statusOpts },
		WorktreeBranch: prop.Str(sample.worktreeBranch),
		Fields:         func() []sidebar.SessionHoverField { return d.cachedFields },
		Workers:        func() []sidebar.SessionHoverWorker { return sample.workers },
		ActiveWorkers:  func() int { return sample.activeWorkers },
		FamilyWorkers:  func() int { return sample.familyWorkers },
		OnOpenFamily: func() {
			d.OpenCount.Set(d.OpenCount.Peek() + 1)
		},
	}
}

func (d *sessionHoverCardsDemo) worktreeCardOptions(locale string) sidebar.WorktreeHoverCardOptions {
	_, wt := d.ensureSample(locale)
	return wt
}

func renderSessionHoverTriggers(d *sessionHoverCardsDemo, compact bool) {
	c := ui.Current()
	d.init()
	size := button.Medium
	if compact {
		size = button.Small
	}
	galleryWithReduced(d.Reduced, func() {
		ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl), style.Align(style.Center)).Children(func() {

			sessBtn := button.Button(liveText(navHoverCopy, "TriggerSession"), button.Options{
				Style: button.Style{Variant: button.Neutral, Size: size},
				Icon:  icons.Sparkles,
			})
			if !compact {
				ui.OnCleanup(d.Scope.Dismiss)
				ui.DynamicOn(d.warmDelay, func(warm time.Duration) {
					hovercard.HoverCard(sessBtn, hovercard.Options{
						ID: "session-routing", Scope: &d.Scope, Placement: hovercard.BottomStart, Width: 352, MaxHeight: 576,
						Interactive: true, Label: liveText(navHoverCopy, "SessionRoutingTitle"),
						OpenDelay: hovercard.SlowOpenDelay, WarmDelay: warm, Disabled: inverted(d.Enabled),
					}, func() { ui.Dynamic(func() { sidebar.SessionHoverCardContent(d.sessionCardOptions(c.Locale())) }) })
				})
			}

			wtBtn := button.Button(liveText(navHoverCopy, "TriggerWorktree"), button.Options{
				Style: button.Style{Variant: button.Neutral, Size: size},
				Icon:  icons.GitBranch,
			})
			if !compact {
				ui.DynamicOn(d.warmDelay, func(warm time.Duration) {
					hovercard.HoverCard(wtBtn, hovercard.Options{
						ID: "wt-session-nav", Scope: &d.Scope, Placement: hovercard.BottomStart, Width: 352,
						OpenDelay: hovercard.SlowOpenDelay, WarmDelay: warm, Disabled: inverted(d.Enabled),
					}, func() { ui.Dynamic(func() { sidebar.WorktreeHoverCardContent(d.worktreeCardOptions(c.Locale())) }) })
				})
			}
		})
	})
}

func (s *State) projectNavigationHoverDetail() documentDetail {
	d := &s.SessionHoverCards.Form
	if s.Browser.ModuleStageOnly {
		d = &s.SessionHoverCards.Module
	}
	d.init()
	var code string
	if !s.Browser.ModuleStageOnly {
		code = compiledExample("ProjectNavigation-03")
	}
	return documentDetail{
		Stages: []documentStage{
			{
				ID:    "usage",
				Title: navHoverCopy(s.locale, "Example"),
				Preview: func(_ float32) {
					c := ui.Current()
					ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceTight)).Children(func() {
						renderSessionHoverTriggers(d, false)
						ui.Text(func() string {
							locale := c.Locale()
							if n := d.OpenCount.Get(); n > 0 {
								return fmt.Sprintf("%s · %s (#%d)", navHoverCopy(locale, "FamilyOpenedPrefix"), navHoverCopy(locale, "SessionRoutingTitle"), n)
							}
							return navHoverCopy(locale, "HoverHint")
						}).Style(navCaption(), paintutil.SecondaryText(theme.TokensOf()), style.TextAlign(style.Center)).Role(ui.RoleStatus)
					})
				},
				Settings: func() {
					c := ui.Current()
					ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl)).Children(func() {
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
							label := liveText(navHoverCopy, "EnableSlowHover")
							ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(style.Palette.Text), style.SingleLine(true)).AccessHidden(true)
							galleryWithReduced(d.Reduced, func() {
								toggle.Switch(d.Enabled, toggle.SwitchOptions{Label: label})
							})
						})
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
							label := liveText(navHoverCopy, "WarmLabel")
							ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(style.Palette.Text), style.SingleLine(true)).AccessHidden(true)
							ui.Box().Style(style.Width(220), style.MaxWidth(style.Percent(100)), style.NoShrink(true)).Children(func() {
								segmented.Segmented(d.WarmMode, func() []segmented.SegmentOption {
									locale := c.Locale()
									return []segmented.SegmentOption{
										{ID: "calm", Label: navHoverCopy(locale, "WarmCalm")},
										{ID: "instant", Label: navHoverCopy(locale, "WarmInstant")},
									}
								}, segmented.Options{Label: label, Size: button.Small, Block: true})
							})
						})

						checkbox.Checkbox(d.Reduced, checkbox.Options{Label: liveText(navHoverCopy, "Reduced")})

						ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline)).Children(func() {
							ui.Text(liveText(navHoverCopy, "FieldOrderTitle")).Style(navCaption(), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
							renderNavFieldOrder(&d.FieldOrder, d.Fields, d.Reduced, nil)
						})
						ui.Row().Style(style.Width(style.Fill), style.Justify(style.Start)).Children(func() {
							button.Button(liveText(navSettingsCopy, "Reset"), button.Options{
								Style: button.Style{Variant: button.Quiet, Size: button.Small},
								Icon:  icons.RotateCcw,
							}).OnClick(func() { d.reset() })
						})
					})
				},
			},
			{
				ID:    "anatomy",
				Title: navHoverCopy(s.locale, "AnatomyTitle"),
				Preview: func(_ float32) {
					c := ui.Current()
					ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(theme.SpaceGroup), style.Align(style.Start)).Children(func() {
						frame := func(build func()) {
							tok := theme.TokensOf()
							ui.Box().Style(style.Width(352), style.MaxWidth(style.Percent(100)), style.Padding(16), theme.Style(func(t *theme.Tokens) style.Attr {
								border := t.Border.Floating
								if t.HighContrast {
									border = t.Border.Base
								}
								return style.Of(style.BorderWidth(theme.BorderWidthBase), style.BorderColor(border), style.Radius(t.Radius.Panel))
							})).MaterialFunc(func() ui.Material { return tok.Get().FloatingMaterial() }).Children(build)
						}
						frame(func() { ui.Dynamic(func() { sidebar.SessionHoverCardContent(d.sessionCardOptions(c.Locale())) }) })
						frame(func() {
							ui.Dynamic(func() { sidebar.WorktreeHoverCardContent(d.worktreeCardOptions(c.Locale())) })
						})
					})
				},
			},
		},
		Code: code,
	}
}

func navEventFeedback(event *ui.Signal[string]) {
	ui.Show(textDiffers(event, ""), func() {
		ui.Text(event).Style(navCaption(), paintutil.SecondaryText(theme.TokensOf())).Role(ui.RoleStatus)
	})
}

// Actions follow the field ID through moves and resets, never a slice index.
func renderNavFieldOrder(order *reorderlist.State, fields *ui.Signal[*navFieldSet], reduced *ui.Signal[bool], disabled func() bool) {
	renderNavFieldOrderWith(order, fields, reduced, disabled, nil)
}

func renderNavFieldOrderWith(order *reorderlist.State, fields *ui.Signal[*navFieldSet], reduced *ui.Signal[bool], disabled func() bool, onEdit func(string)) {
	c := ui.Current()
	label := liveText(navHoverCopy, "FieldOrderTitle")
	ui.OnCleanup(order.Cancel)
	items := func() []reorderlist.Item {
		locale := c.Locale()
		list := make([]reorderlist.Item, sessionHoverFieldCount)
		for i, f := range *fields.Get() {
			fieldID := f.id
			title := navHoverCopy(locale, "Field_"+fieldID)
			list[i] = reorderlist.Item{ID: fieldID, Title: title, Actions: func() {
				visible := ui.NewSignal(f.visible)
				ui.Watch(func() bool {
					for _, entry := range *fields.Get() {
						if entry.id == fieldID {
							return entry.visible
						}
					}
					return false
				}, func(on, _ bool) { visible.Set(on) })
				sw := toggle.Switch(visible, toggle.SwitchOptions{Label: func() string {
					loc := c.Locale()
					return navHoverCopy(loc, "FieldOrderTitle") + " · " + navHoverCopy(loc, "Field_"+fieldID)
				}}).OnChange(func() {
					next := *fields.Peek()
					for j, entry := range next {
						if entry.id == fieldID {
							next[j].visible = visible.Peek()
							fields.Set(new(next))
							if onEdit != nil {
								onEdit(fieldID)
							}
							return
						}
					}
				})
				if disabled != nil {
					sw.Disabled(disabled)
				}
			}}
		}
		return list
	}
	galleryWithReduced(reduced, func() {
		el := reorderlist.List(order, items, reorderlist.Options{
			Surface: reorderlist.SurfaceInset, DragHandle: reorderlist.HandleRow, Label: label, HideNumbers: true, Compact: true,
			OnReorder: func(m reorderlist.Move) {
				rows := *fields.Peek()
				if m.From < 0 || m.From >= len(rows) || rows[m.From].id != m.ID {
					return
				}
				fields.Set(new(navFieldSet(reorderlist.MoveSlice(rows[:], m.From, m.To))))
				if onEdit != nil {
					onEdit(m.ID)
				}
			},
		})
		if disabled != nil {
			el.Disabled(disabled)
		}
	}, style.Width(style.Fill), style.MinWidth(0))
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
		Guide:            "project-navigation",
		sourceFile:       "project_navigation_hover.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.projectNavigationHoverDetail() },
	}
}
