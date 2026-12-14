package gallery

import (
	"fmt"
	"strings"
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

type navFieldSet [sessionHoverFieldCount]sessionHoverFieldSetting

type sessionHoverCodeKey struct {
	enabled  bool
	warmMode string
	reduced  bool
	fields   navFieldSet
}

type sessionHoverCardsDemo struct {
	Scope             hovercard.Scope
	Enabled           *ui.Signal[bool]
	WarmMode          *ui.Signal[string]
	Reduced           *ui.Signal[bool]
	LastEvent         *ui.Signal[string]
	OpenCount         int
	Fields            *ui.Signal[*navFieldSet]
	FieldOrder        reorderlist.State
	initialized       bool
	code              exampleCodeCache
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
		d.LastEvent = ui.NewSignal("")
		d.Fields = ui.NewSignalFunc(new(defaultSessionHoverFields()), func(a, b *navFieldSet) bool { return *a == *b })
		d.initialized = true
	}
}

func (d *sessionHoverCardsDemo) reset() {
	d.Scope.Close()
	d.FieldOrder.Cancel()
	d.Enabled.Set(true)
	d.WarmMode.Set("calm")
	d.Reduced.Set(false)
	d.LastEvent.Set("")
	d.OpenCount = 0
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
	runtime        status.SessionRuntimeKind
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
			runtime:        status.RuntimeAgent,
			statusOpts:     sidebar.SessionStatus{Tone: status.SessionRunning, Unread: true, QueuePaused: true, ReservePauseSlot: true},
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
		Runtime:        func() status.SessionRuntimeKind { return sample.runtime },
		Status:         func() sidebar.SessionStatus { return sample.statusOpts },
		WorktreeBranch: prop.Str(sample.worktreeBranch),
		Fields:         func() []sidebar.SessionHoverField { return d.cachedFields },
		Workers:        func() []sidebar.SessionHoverWorker { return sample.workers },
		ActiveWorkers:  func() int { return sample.activeWorkers },
		FamilyWorkers:  func() int { return sample.familyWorkers },
		OnOpenFamily: func() {
			d.OpenCount++
			d.LastEvent.Set(fmt.Sprintf("%s · %s (#%d)", navHoverCopy(locale, "FamilyOpenedPrefix"), title, d.OpenCount))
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
	locale := c.Locale()
	size := button.Medium
	if compact {
		size = button.Small
	}
	galleryWithReduced(d.Reduced, func() {
		ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl), style.Align(style.Center)).Children(func() {

			sessBtn := button.Button(navHoverCopy(locale, "TriggerSession"), button.Options{
				Style: button.Style{Variant: button.Neutral, Size: size},
				Icon:  icons.Sparkles,
			})
			if !compact {
				ui.OnCleanup(d.Scope.Close)
				ui.DynamicOn(d.warmDelay, func(warm time.Duration) {
					hovercard.HoverCard(sessBtn, hovercard.Options{
						ID: "session-routing", Scope: &d.Scope, Placement: hovercard.BottomStart, Width: 352, MaxHeight: 420,
						Interactive: true, Label: prop.Str(navHoverCopy(locale, "SessionRoutingTitle")),
						OpenDelay: hovercard.SlowOpenDelay, WarmDelay: warm, Disabled: inverted(d.Enabled),
					}, func() { ui.Dynamic(func() { sidebar.SessionHoverCardContent(d.sessionCardOptions(locale)) }) })
				})
			}

			wtBtn := button.Button(navHoverCopy(locale, "TriggerWorktree"), button.Options{
				Style: button.Style{Variant: button.Neutral, Size: size},
				Icon:  icons.GitBranch,
			})
			if !compact {
				ui.DynamicOn(d.warmDelay, func(warm time.Duration) {
					hovercard.HoverCard(wtBtn, hovercard.Options{
						ID: "wt-session-nav", Scope: &d.Scope, Placement: hovercard.BottomStart, Width: 352,
						OpenDelay: hovercard.SlowOpenDelay, WarmDelay: warm, Disabled: inverted(d.Enabled),
					}, func() { ui.Dynamic(func() { sidebar.WorktreeHoverCardContent(d.worktreeCardOptions(locale)) }) })
				})
			}
		})
	})
}

func sessionHoverSource(d *sessionHoverCardsDemo) string {
	d.init()
	key := sessionHoverCodeKey{d.Enabled.Get(), d.WarmMode.Get(), d.Reduced.Get(), *d.Fields.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		warmExpr := "hovercard.SlowWarmDelay"
		if d.WarmMode.Get() == "instant" {
			warmExpr = "-1"
		}
		var visibleIDs []string
		for _, f := range key.fields {
			if f.visible {
				visibleIDs = append(visibleIDs, fmt.Sprintf("%q", f.id))
			}
		}
		body := fmt.Sprintf(`// Shared scope coordinates 380ms slow dwell and warm handoff across triggers.
sidebar.SessionHoverCard(sessionTrigger, sidebar.SessionHoverCardOptions{
    ID: "session-routing", Scope: &navScope,
    OpenDelay: hovercard.SlowOpenDelay, WarmDelay: %s,
    SuppressPreview: prop.Flag(%t),
    Title: prop.Str(title), Runtime: func() status.SessionRuntimeKind { return status.RuntimeAgent },
    Status: func() sidebar.SessionStatus { return sidebar.SessionStatus{Tone: status.SessionRunning, QueuePaused: true} },
    Fields: func() []sidebar.SessionHoverField { return orderedFields([]string{%s}) },
    ActiveWorkers: func() int { return 3 }, FamilyWorkers: func() int { return 12 },
    OnOpenFamily: openFamilyPanel,
})
sidebar.WorktreeHoverCard(worktreeTrigger, sidebar.WorktreeHoverCardOptions{
    ID: "wt-session-nav", Scope: &navScope,
    OpenDelay: hovercard.SlowOpenDelay, WarmDelay: %[1]s,
    SuppressPreview: prop.Flag(%[2]t),
    Branch: prop.Str("feat/session-nav"), ActiveShells: func() []string { return []string{"zsh"} },
})`, warmExpr, !key.enabled, strings.Join(visibleIDs, ", "))
		if key.reduced {
			return "theme.WithReducedMotion(ui.NewSignal(true), func() {\n    " + strings.ReplaceAll(body, "\n", "\n    ") + "\n})"
		}
		return body
	})
}

func (s *State) projectNavigationHoverDetail() documentDetail {
	d := &s.SessionHoverCards.Form
	if s.Browser.ModuleStageOnly {
		d = &s.SessionHoverCards.Module
	}
	d.init()
	var code func() string
	if !s.Browser.ModuleStageOnly {
		code = func() string {
			return sessionHoverSource(d) + "\n\n// Inline card content rendering\nsidebar.SessionHoverCardContent(sessionCardOpts)\nsidebar.WorktreeHoverCardContent(worktreeCardOpts)"
		}
	}
	return documentDetail{
		Stages: []documentStage{
			{
				ID:    "usage",
				Title: navHoverCopy(s.locale, "Example"),
				Preview: func(_ float32) {
					c := ui.Current()
					locale := c.Locale()
					ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceTight)).Children(func() {
						renderSessionHoverTriggers(d, false)
						ui.Text(navHoverCopy(locale, "HoverHint")).Style(navCaption(), style.TextColor(style.Palette.TextMuted), style.TextAlign(style.Center))
					})
				},
				Settings: func() {
					c := ui.Current()
					locale := c.Locale()
					ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl)).Children(func() {
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
							label := navHoverCopy(locale, "EnableSlowHover")
							ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(style.Palette.Text), style.SingleLine(true)).AccessHidden(true)
							galleryWithReduced(d.Reduced, func() {
								toggle.Switch(d.Enabled, toggle.SwitchOptions{Label: prop.Str(label)})
							})
						})
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
							label := navHoverCopy(locale, "WarmLabel")
							ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(style.Palette.Text), style.SingleLine(true)).AccessHidden(true)
							ui.Box().Style(style.Width(220), style.MaxWidth(style.Percent(100)), style.NoShrink(true)).Children(func() {
								segmented.Segmented(d.WarmMode, []segmented.SegmentOption{
									{ID: "calm", Label: navHoverCopy(locale, "WarmCalm")},
									{ID: "instant", Label: navHoverCopy(locale, "WarmInstant")},
								}, segmented.Options{Label: prop.Str(label), Size: button.Small, Block: true})
							})
						})

						checkbox.Checkbox(d.Reduced, checkbox.Options{Label: prop.Str(navHoverCopy(locale, "Reduced"))})

						ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline)).Children(func() {
							fieldLabel := navHoverCopy(locale, "FieldOrderTitle")
							ui.Text(fieldLabel).Style(navCaption(), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
							renderNavFieldOrder(&d.FieldOrder, d.Fields, d.Reduced, nil)
						})
						ui.Row().Style(style.Width(style.Fill), style.Justify(style.Start)).Children(func() {
							button.Button(holdCopy(locale, "Reset"), button.Options{
								Style: button.Style{Variant: button.Quiet, Size: button.Small},
								Icon:  icons.RotateCcw,
							}).OnClick(func() { d.reset() })
						})
					})
				},
				Feedback: func() { navEventFeedback(d.LastEvent) },
			},
			{
				ID:    "anatomy",
				Title: navHoverCopy(s.locale, "AnatomyTitle"),
				Preview: func(_ float32) {
					c := ui.Current()
					locale := c.Locale()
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
						frame(func() { ui.Dynamic(func() { sidebar.SessionHoverCardContent(d.sessionCardOptions(locale)) }) })
						frame(func() {
							ui.Dynamic(func() { sidebar.WorktreeHoverCardContent(d.worktreeCardOptions(locale)) })
						})
					})
				},
			},
		},
		BuildCode: code,
	}
}

func navEventFeedback(event *ui.Signal[string]) {
	ui.Show(textDiffers(event, ""), func() {
		ui.Text(event).Style(navCaption(), paintutil.SecondaryText(theme.TokensOf())).Role(ui.RoleStatus)
	})
}

// Actions follow the field ID through moves and resets, never a slice index.
func renderNavFieldOrder(order *reorderlist.State, fields *ui.Signal[*navFieldSet], reduced *ui.Signal[bool], disabled func() bool) {
	locale := ui.Current().Locale()
	label := navHoverCopy(locale, "FieldOrderTitle")
	ui.OnCleanup(order.Cancel)
	items := func() []reorderlist.Item {
		list := make([]reorderlist.Item, sessionHoverFieldCount)
		for i, f := range *fields.Get() {
			title := navHoverCopy(locale, "Field_"+f.id)
			list[i] = reorderlist.Item{ID: f.id, Title: title, Actions: func() {
				visible := ui.NewSignal(f.visible)
				ui.Watch(func() bool {
					for _, entry := range *fields.Get() {
						if entry.id == f.id {
							return entry.visible
						}
					}
					return false
				}, func(on, _ bool) { visible.Set(on) })
				sw := toggle.Switch(visible, toggle.SwitchOptions{Label: prop.Str(label + " · " + title)}).OnChange(func() {
					next := *fields.Peek()
					for j, entry := range next {
						if entry.id == f.id {
							next[j].visible = visible.Peek()
							fields.Set(new(next))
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
			Surface: reorderlist.SurfaceInset, DragHandle: reorderlist.HandleRow, Label: prop.Str(label), HideNumbers: true, Compact: true,
			OnReorder: func(m reorderlist.Move) {
				rows := *fields.Peek()
				if m.From < 0 || m.From >= len(rows) || rows[m.From].id != m.ID {
					return
				}
				fields.Set(new(navFieldSet(reorderlist.MoveSlice(rows[:], m.From, m.To))))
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
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.projectNavigationHoverDetail(), size.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.projectNavigationHoverDetail() },
	}
}
