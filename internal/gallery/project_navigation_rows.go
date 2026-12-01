package gallery

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

const (
	projectNavigationRowsID         = "project-navigation-row-elements"
	navRowsTailSlotWidth    float32 = 28
	navRowsWorkerSlotWidth  float32 = 28
	navRowsBadgeCountMax    int     = 9
)

type navRowsCodeKey struct {
	expanded   bool
	running    string
	workers    string
	shells     string
	queuePause bool
}

type navRowsDemo struct {
	Expanded    bool
	Running     string
	Workers     string
	Shells      string
	QueuePaused bool
	Reduced     bool
	initialized bool
	code        exampleCodeCache[navRowsCodeKey]
}

type navRowsFamily struct{ Form, Module, Preview navRowsDemo }

func navRowsCopy(locale, key string) string { return galleryText(locale, "projectNavRows"+key) }

func (d *navRowsDemo) init() {
	if !d.initialized {
		d.Expanded = false
		d.Running = "1"
		d.Workers = "3"
		d.Shells = "1"
		d.QueuePaused = true
		d.initialized = true
	}
}

func (d *navRowsDemo) reset() {
	d.Expanded = false
	d.Running = "1"
	d.Workers = "3"
	d.Shells = "1"
	d.QueuePaused = true
	d.Reduced = false
}

func parseDemoCount(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func renderWorktreeElementRow(c *ui.Context, branch string, expanded bool, running, workers, shells int, onToggle func()) {
	tok := theme.TokensFor(c.Theme())
	chevron := icons.ChevronRight()
	if c.Direction() == ui.RightToLeft {
		chevron = icons.ChevronLeft()
	}
	if expanded {
		chevron = icons.ChevronDown()
	}
	row := ui.Row(c).FillWidth().Height(30).Padding(0, theme.SpaceTight).
		Radius(theme.TokensOf(c).Radius.Control).AlignItems(ui.Center).Gap(theme.SpaceMicro)
	row.Children(func() {
		if onToggle != nil {
			c.Key("toggle")
			btn := ui.ButtonBase(c).Size(16, 16).Shrink(0).Center().Radius(theme.TokensOf(c).Radius.Small).
				Label(branch).OnClick(onToggle)
			btn.Children(func() {
				ui.Icon(c, chevron).Size(12, 12).TextColor(tok.Text.Muted).AccessHidden(true)
			})
		} else {
			ui.Box(c).Size(16, 16).Shrink(0).Center().AccessHidden(true).Children(func() {
				ui.Icon(c, chevron).Size(12, 12).TextColor(tok.Text.Muted).AccessHidden(true)
			})
		}
		ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
			ui.Icon(c, icons.GitBranch()).Size(13, 13).Shrink(0).TextColor(tok.Text.Muted).AccessHidden(true)
			ui.Text(c, branch).Grow(1).MinWidth(0).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(theme.TokensOf(c).Typography.Caption).
				TextColor(tok.Text.Secondary).SingleLine().Ellipsis("…")
		})
		// Information-conservation summary ordered left-to-right across three
		// aligned slots: Slot 3 rare active shells -> Slot 2 purple workers
		// (28 DIP) -> Slot 1 right-anchored running sessions (28 DIP). Counts
		// above 9 cap at "9+" so single-digit pills keep equal inter-pill gaps.
		showWorkers := !expanded && workers > 0
		showRunning := !expanded && running > 0
		if shells > 0 || showWorkers || showRunning {
			reserveWorkerSlot := showWorkers || shells > 0
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
				if shells > 0 {
					if sb := status.SessionShellBadge(c, status.SessionShellBadgeOptions{
						Count: shells,
						Max:   navRowsBadgeCountMax,
					}); sb.Valid() {
						sb.MinWidth(navRowsTailSlotWidth)
					}
				}
				if reserveWorkerSlot {
					ui.Row(c).MinWidth(navRowsWorkerSlotWidth).Shrink(0).Justify(ui.End).AlignItems(ui.Center).Children(func() {
						if showWorkers {
							if wb := status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{
								Count: workers,
								Tone:  status.SessionWorkerActive,
								Max:   navRowsBadgeCountMax,
							}); wb.Valid() {
								wb.MinWidth(navRowsWorkerSlotWidth)
							}
						}
					})
				}
				ui.Row(c).MinWidth(navRowsTailSlotWidth).Shrink(0).Justify(ui.End).AlignItems(ui.Center).Children(func() {
					if showRunning {
						if rb := status.SessionRunningBadge(c, status.SessionRunningBadgeOptions{
							Count: running,
							Max:   navRowsBadgeCountMax,
						}); rb.Valid() {
							rb.MinWidth(navRowsTailSlotWidth)
						}
					}
				})
			})
		}
	})
}

func renderSessionElementRow(c *ui.Context, icon *ui.SVG, worktreeBranch, title string, runtime status.SessionRuntimeKind, workers int, dot status.SessionStatusOptions, indented bool) {
	tok := theme.TokensFor(c.Theme())
	unread := status.SessionHasUnread(dot.Tone, dot.Unread)
	iconColor := tok.Text.Secondary
	if unread {
		iconColor = status.SessionUnreadColor(c.Theme())
	}
	leftPad := theme.SpaceTight
	if indented {
		leftPad = 24
	}
	ui.Row(c).FillWidth().Height(34).Padding(0, theme.SpaceTight).PaddingStart(leftPad).
		Radius(theme.TokensOf(c).Radius.Control).AlignItems(ui.Center).Gap(theme.SpaceInline).
		Children(func() {
			ui.Icon(c, icon).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(iconColor).AccessHidden(true)
			if worktreeBranch != "" {
				status.SessionWorktreeBadge(c, status.SessionWorktreeOptions{Branch: worktreeBranch})
			}
			ui.Text(c, title).Grow(1).MinWidth(0).FontSize(theme.TokensOf(c).Typography.Label).
				TextColor(tok.Text.Primary).SingleLine().Ellipsis("…")
			status.SessionRuntimeTag(c, status.SessionRuntimeOptions{Kind: runtime})
			ui.Row(c).MinWidth(navRowsWorkerSlotWidth).Shrink(0).Justify(ui.End).AlignItems(ui.Center).Children(func() {
				if workers > 0 {
					if wb := status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{
						Count: workers,
						Tone:  status.SessionWorkerActive,
						Max:   navRowsBadgeCountMax,
					}); wb.Valid() {
						wb.MinWidth(navRowsWorkerSlotWidth)
					}
				}
			})
			ui.Box(c).Size(navRowsTailSlotWidth, navRowsTailSlotWidth).Shrink(0).Center().Children(func() {
				status.SessionStatusDot(c, dot)
			})
		})
}

func renderNavRowsPreview(c *ui.Context, d *navRowsDemo, compact bool) {
	d.init()
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())
	running := parseDemoCount(d.Running)
	workers := parseDemoCount(d.Workers)
	shells := parseDemoCount(d.Shells)

	paneBG := tok.Surface.Subtle
	if tok.Mode == theme.AppearanceBlack {
		paneBG = tok.Surface.Canvas
	}
	paneW := float32(340)
	if compact {
		paneW = 290
	}
	ui.Column(c).Width(paneW).MaxWidthPercent(100).Padding(12).Gap(theme.SpaceMicro).
		Background(paneBG).Border(theme.BorderWidthBase, tok.Border.Subtle).Radius(theme.TokensOf(c).Radius.Panel).
		Children(func() {
			// Quiet idle main worktree: always clean on trailing edge.
			c.Key("wt-main-clean")
			renderWorktreeElementRow(c, "main", false, 0, 0, 0, nil)

			// Active feature worktree demonstrating collapsed <-> expanded conservation.
			c.Key("wt-feat-active")
			renderWorktreeElementRow(c, "feat/session-nav", d.Expanded, running, workers, shells, func() {
				d.Expanded = !d.Expanded
			})

			if d.Expanded {
				dotTone := status.SessionIdle
				if running > 0 {
					dotTone = status.SessionRunning
				}
				c.Key("child-agent")
				renderSessionElementRow(c, brands.OpenAI(), "", navRowsCopy(locale, "SampleAgentTitle"), status.RuntimeAgent, workers, status.SessionStatusOptions{
					Tone:             dotTone,
					Unread:           true,
					QueuePaused:      d.QueuePaused,
					ReservePauseSlot: true,
					ReduceMotion:     d.Reduced || compact,
				}, true)
				c.Key("child-cli")
				cliTone := status.SessionHibernated
				if running >= 2 {
					cliTone = status.SessionRunning
				}
				renderSessionElementRow(c, brands.Claude(), "", navRowsCopy(locale, "SampleCLITitle"), status.RuntimeCLI, 0, status.SessionStatusOptions{
					Tone:             cliTone,
					ReservePauseSlot: true,
					ReduceMotion:     d.Reduced || compact,
				}, true)
			}
		})
}

func navRowsSource(d *navRowsDemo) string {
	d.init()
	key := navRowsCodeKey{d.Expanded, d.Running, d.Workers, d.Shells, d.QueuePaused}
	return d.code.get(key, func() string {
		running := parseDemoCount(d.Running)
		workers := parseDemoCount(d.Workers)
		shells := parseDemoCount(d.Shells)
		return fmt.Sprintf(`// Worktree row trailing badges (left-to-right: rare shells -> purple workers -> right-anchored running).
status.SessionShellBadge(c, status.SessionShellBadgeOptions{Count: %d})
if !expanded {
    status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{Count: %d, Tone: status.SessionWorkerActive})
    status.SessionRunningBadge(c, status.SessionRunningBadgeOptions{Count: %d})
}
// Session row trailing badges align column-for-column (runtime -> purple workers -> 28 DIP status slot).
status.SessionRuntimeTag(c, status.SessionRuntimeOptions{Kind: status.RuntimeAgent})
status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{Count: %d, Tone: status.SessionWorkerActive})
status.SessionStatusDot(c, status.SessionStatusOptions{Tone: status.SessionRunning, QueuePaused: %t, ReservePauseSlot: true})`,
			shells, workers, running, workers, d.QueuePaused)
	})
}

func (s *State) projectNavigationRowsSections() []documentSection {
	d := &s.NavRows.Form
	if s.Browser.ModuleStageOnly {
		d = &s.NavRows.Module
	}
	d.init()
	return []documentSection{
		{ID: "worktree-conservation", Title: navRowsCopy(s.locale, "WorktreeTitle"), Body: func(c *ui.Context, width float32) {
			locale := c.Locale()
			s.documentExample(c, documentExampleOptions{
				ID:    projectNavigationRowsID,
				Label: navRowsCopy(locale, "WorktreeTitle"),
				Code:  navRowsSource(d),
				Preview: func() {
					ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
						renderNavRowsPreview(c, d, false)
						ui.Text(c, navRowsCopy(locale, "WorktreeHint")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).TextAlign(ui.Center)
					})
				},
				Settings: func() {
					ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Children(func() {
						ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
							label := navRowsCopy(locale, "ExpandedToggle")
							ui.Text(c, label).FontSize(theme.TokensOf(c).Typography.Label).TextColor(c.Theme().Text).SingleLine().AccessHidden(true)
							c.Key("rows-expanded")
							toggle.Switch(c, &d.Expanded, toggle.SwitchOptions{Label: label, ReduceMotion: d.Reduced})
						})
						ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceTight).Children(func() {
							ui.Column(c).Grow(1).MinWidth(140).Gap(theme.SpaceMicro).Children(func() {
								label := navRowsCopy(locale, "RunningLabel")
								ui.Text(c, label).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).SingleLine().AccessHidden(true)
								c.Key("rows-running")
								picker.Select(c, &d.Running, []picker.SelectOption{
									{ID: "0", Label: "0"},
									{ID: "1", Label: "1"},
									{ID: "2", Label: "2"},
								}, picker.SelectOptions{Label: label})
							})
							ui.Column(c).Grow(1).MinWidth(140).Gap(theme.SpaceMicro).Children(func() {
								label := navRowsCopy(locale, "WorkersLabel")
								ui.Text(c, label).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).SingleLine().AccessHidden(true)
								c.Key("rows-workers")
								picker.Select(c, &d.Workers, []picker.SelectOption{
									{ID: "0", Label: "0"},
									{ID: "3", Label: "3"},
									{ID: "8", Label: "8"},
								}, picker.SelectOptions{Label: label})
							})
							ui.Column(c).Grow(1).MinWidth(140).Gap(theme.SpaceMicro).Children(func() {
								label := navRowsCopy(locale, "ShellsLabel")
								ui.Text(c, label).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).SingleLine().AccessHidden(true)
								c.Key("rows-shells")
								picker.Select(c, &d.Shells, []picker.SelectOption{
									{ID: "0", Label: "0"},
									{ID: "1", Label: "1"},
									{ID: "2", Label: "2"},
								}, picker.SelectOptions{Label: label})
							})
						})
						c.Key("rows-queue-paused")
						checkbox.Checkbox(c, &d.QueuePaused, checkbox.Options{Label: navRowsCopy(locale, "QueuePausedToggle")})
						ui.Row(c).FillWidth().Justify(ui.Start).Children(func() {
							c.Key("rows-reset")
							button.Button(c, holdCopy(locale, "Reset"), button.Options{
								Style: button.Style{Variant: button.Quiet, Size: button.Small},
								Icon:  icons.RotateCcw(),
							}).OnClick(func() { d.reset() })
						})
					})
				},
			})
		}},
		{ID: "alignment", Title: navRowsCopy(s.locale, "AlignmentTitle"), Body: func(c *ui.Context, width float32) {
			locale := c.Locale()
			tok := theme.TokensFor(c.Theme())
			paneBG := tok.Surface.Subtle
			if tok.Mode == theme.AppearanceBlack {
				paneBG = tok.Surface.Canvas
			}
			s.documentExample(c, documentExampleOptions{
				ID:    "project-nav-row-alignment",
				Label: navRowsCopy(locale, "AlignmentTitle"),
				Code:  "// Collapsed worktree: [>_ 1] [• 3] [● 1]\n// Session row:        [Agent] [• 3] || ●",
				Preview: func() {
					ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
						ui.Column(c).Width(340).MaxWidthPercent(100).Padding(12).Gap(theme.SpaceMicro).
							Background(paneBG).Border(theme.BorderWidthBase, tok.Border.Subtle).Radius(theme.TokensOf(c).Radius.Panel).
							Children(func() {
								c.Key("align-wt")
								renderWorktreeElementRow(c, "feat/session-nav", false, 1, 3, 1, nil)
								c.Key("align-agent")
								renderSessionElementRow(c, brands.OpenAI(), "feat/session-nav", navRowsCopy(locale, "SampleAgentTitle"), status.RuntimeAgent, 3, status.SessionStatusOptions{
									Tone:             status.SessionRunning,
									Unread:           true,
									QueuePaused:      true,
									ReservePauseSlot: true,
									ReduceMotion:     true,
								}, false)
								c.Key("align-cli")
								renderSessionElementRow(c, brands.Claude(), "", navRowsCopy(locale, "SampleCLITitle"), status.RuntimeCLI, 0, status.SessionStatusOptions{
									Tone:             status.SessionHibernated,
									ReservePauseSlot: true,
									ReduceMotion:     true,
								}, false)
							})
						ui.Text(c, navRowsCopy(locale, "AlignmentDesc")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).TextAlign(ui.Center)
					})
				},
			})
		}},
		{ID: "contract", Title: navRowsCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, navRowsCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func projectNavigationRowsCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            794,
		ID:               projectNavigationRowsID,
		Name:             navRowsCopy("zh-Hans", "Name"),
		ShortName:        navRowsCopy("zh-Hans", "Name"),
		Purpose:          navRowsCopy("zh-Hans", "Description"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "项目与会话导航",
		Category:         "导航与菜单",
		Topic:            "project-navigation-row-elements",
		sourceFile:       "project_navigation_rows.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.projectNavigationRowsSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.projectNavigationRowsSections() },
	}
}
