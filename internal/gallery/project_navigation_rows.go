package gallery

import (
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
	"github.com/mira-lake/mila-ui/x/session"
)

const (
	projectNavigationRowsID         = "project-navigation-row-elements"
	navRowsTailSlotWidth    float32 = 28
	navRowsShellSlotWidth   float32 = 35
	navRowsWorkerSlotWidth  float32 = 28
	navRowsBadgeCountMax    int     = 9
)

type navRowsDemo struct {
	Expanded    *ui.Signal[bool]
	Running     *ui.Signal[string]
	Workers     *ui.Signal[string]
	Shells      *ui.Signal[string]
	QueuePaused *ui.Signal[bool]
	Reduced     *ui.Signal[bool]

	initialized bool
}

type navRowsFamily struct{ Form, Module, Preview navRowsDemo }

func navRowsCopy(locale, key string) string { return galleryText(locale, "projectNavRows"+key) }

func (d *navRowsDemo) init() {
	if !d.initialized {
		d.Expanded = ui.NewSignal(false)
		d.Running = ui.NewSignal("1")
		d.Workers = ui.NewSignal("3")
		d.Shells = ui.NewSignal("1")
		d.QueuePaused = ui.NewSignal(true)
		d.Reduced = ui.NewSignal(false)
		d.initialized = true
	}
}

func (d *navRowsDemo) reset() {
	d.Expanded.Set(false)
	d.Running.Set("1")
	d.Workers.Set("3")
	d.Shells.Set("1")
	d.QueuePaused.Set(true)
	d.Reduced.Set(false)
}

func parseDemoCount(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func navRowsPanel(width float32) ui.Element {
	return ui.Column().Style(style.Width(width), style.MaxWidth(style.Percent(100)), style.Padding(12), style.Gap(theme.SpaceMicro), theme.Style(func(t *theme.Tokens) style.Attr {
		bg := t.Surface.Subtle
		if t.Mode == theme.AppearanceBlack {
			bg = t.Surface.Canvas
		}
		return style.Of(style.Background(bg), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(t.Border.Subtle), style.Radius(t.Radius.Panel))
	}))
}

type navRowCounts struct{ running, workers, shells int }

func renderWorktreeElementRow(branch string, expanded *ui.Signal[bool], hasUnread bool, counts func() navRowCounts) {
	c := ui.Current()
	open := func() bool { return expanded != nil && expanded.Get() }
	ui.Row().Style(style.Width(style.Fill), style.Height(30), style.Padding(0, theme.SpaceTight), paintutil.ControlRadius(theme.TokensOf()), style.Align(style.Center), style.Gap(theme.SpaceMicro)).Children(func() {
		disclosure := func() {
			ui.DynamicOn(func() *ui.SVG {
				if open() {
					return icons.ChevronDown()
				}
				if c.Direction() == ui.RightToLeft {
					return icons.ChevronLeft()
				}
				return icons.ChevronRight()
			}, func(icon *ui.SVG) {
				ui.Icon(icon).Style(style.Width(12), style.Height(12), paintutil.MutedText(theme.TokensOf())).AccessHidden(true)
			})
		}
		size := style.Of(style.Width(16), style.Height(16), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center))
		if expanded != nil {
			button.Button(branch, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Mini, IconOnly: true}, Content: disclosure}).
				Style(size, style.MinWidth(0), style.MinHeight(0), style.Padding(0)).
				Expanded(open).
				Description(func() string {
					if hasUnread && !open() {
						return projectNavigationText(c.Locale(), "unread")
					}
					return ""
				}).
				OnClick(toggleFlag(expanded))
		} else {
			ui.Box().Style(size).AccessHidden(true).Children(disclosure)
		}
		ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceInline)).Children(func() {
			ui.Icon(icons.GitBranch()).Style(style.Width(13), style.Height(13), style.NoShrink(true), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color {
				if hasUnread && !open() {
					return session.UnreadInk(t, session.DotStandard)
				}
				return t.Text.Faint
			}))).AccessHidden(true)
			ui.Text(branch).Style(style.Grow(1), style.MinWidth(0), theme.Style(func(t *theme.Tokens) style.Attr {
				return style.Of(style.Font(t.Typography.MonoFont), style.FontSize(t.Typography.Caption), style.TextColor(t.Text.Muted))
			}), style.SingleLine(true), style.Ellipsis("…"))
		})
		// Reserve both trailing slots while a shell remains visible.
		shells := func() int { return counts().shells }
		workers := func() int {
			if open() {
				return 0
			}
			return counts().workers
		}
		running := func() int {
			if open() {
				return 0
			}
			return counts().running
		}
		reserve := func() bool { return shells() > 0 || workers() > 0 }
		ui.Show(func() bool { return reserve() || running() > 0 }, func() {
			ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(theme.SpaceInline)).Children(func() {
				ui.Show(func() bool { return shells() > 0 }, func() {
					session.ShellBadge(shells, session.ShellBadgeOptions{Max: navRowsBadgeCountMax}).Style(style.Width(navRowsShellSlotWidth))
				})
				ui.Show(reserve, func() { navWorkerSlot(workers) })
				ui.Row().Style(style.Width(navRowsTailSlotWidth), style.NoShrink(true), style.Justify(style.End), style.Align(style.Center)).Children(func() {
					ui.Show(func() bool { return running() > 0 }, func() {
						session.RunningBadge(running, session.RunningBadgeOptions{Max: navRowsBadgeCountMax}).Style(style.Width(navRowsTailSlotWidth))
					})
				})
			})
		})
	})
}

func navWorkerSlot(workers func() int) {
	ui.Row().Style(style.Width(navRowsWorkerSlotWidth), style.NoShrink(true), style.Justify(style.End), style.Align(style.Center)).Children(func() {
		ui.Show(func() bool { return workers() > 0 }, func() {
			session.WorkerBadge(workers, session.WorkerBadgeOptions{Tone: func() session.WorkerBadgeTone { return session.WorkerActive }, Max: navRowsBadgeCountMax}).Style(style.Width(navRowsWorkerSlotWidth))
		})
	})
}

func renderSessionElementRow(icon *ui.SVG, worktreeBranch, title string, runtime session.RuntimeKind, workers func() int, readTone func() session.Tone, dot session.StatusOptions, indented bool) {
	ink := theme.Color(func(t *theme.Tokens) style.Color {
		var tone session.Tone
		if readTone != nil {
			tone = readTone()
		}
		unread := dot.Unread != nil && dot.Unread()
		if session.HasUnread(tone, unread) {
			return session.UnreadColor(t)
		}
		return t.Text.Secondary
	})
	leftPad := theme.SpaceTight
	if indented {
		leftPad = 24
	}
	ui.Row().Style(style.Width(style.Fill), style.Height(34), style.Padding(0, theme.SpaceTight), style.PaddingStart(leftPad), paintutil.ControlRadius(theme.TokensOf()), style.Align(style.Center), style.Gap(theme.SpaceInline)).Children(func() {
		ui.Icon(icon).Style(style.Width(theme.IconSmall), style.Height(theme.IconSmall), style.NoShrink(true), style.TextColor(ink)).AccessHidden(true)
		if worktreeBranch != "" {
			session.WorktreeBadge(worktreeBranch, session.WorktreeOptions{})
		}
		ui.Text(title).Style(style.Grow(1), style.MinWidth(0), theme.Style(func(t *theme.Tokens) style.Attr {
			return style.Of(style.FontSize(t.Typography.Label), style.TextColor(t.Text.Primary))
		}), style.SingleLine(true), style.Ellipsis("…"))
		session.RuntimeTag(func() session.RuntimeKind { return runtime }, session.RuntimeOptions{})
		navWorkerSlot(workers)
		ui.Box().Style(style.Width(navRowsTailSlotWidth), style.Height(navRowsTailSlotWidth), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			session.StatusDot(readTone, dot)
		})
	})
}

func renderNavRowsPreview(d *navRowsDemo, compact bool) {
	d.init()
	locale := ui.Current().Locale()
	width := float32(340)
	if compact {
		width = 290
	}
	var curCounts navRowCounts
	var hasCounts bool
	countsVer := memoVersion(func() bool {
		next := navRowCounts{parseDemoCount(d.Running.Get()), parseDemoCount(d.Workers.Get()), parseDemoCount(d.Shells.Get())}
		if !hasCounts || next != curCounts {
			curCounts, hasCounts = next, true
			return true
		}
		return false
	})
	counts := func() navRowCounts { countsVer.Get(); return curCounts }
	navRowsPanel(width).Children(func() {
		renderWorktreeElementRow("main", nil, false, func() navRowCounts { return navRowCounts{} })
		renderWorktreeElementRow("feat/session-nav", d.Expanded, true, counts)
		ui.Show(d.Expanded, func() {
			galleryWithReduced(func() bool { return compact || d.Reduced.Get() }, func() {
				renderSessionElementRow(brands.OpenAI(), "", navRowsCopy(locale, "SampleAgentTitle"), session.RuntimeAgent, func() int { return counts().workers }, func() session.Tone {
					if counts().running > 0 {
						return session.Running
					}
					return session.Idle
				}, session.StatusOptions{
					Unread: prop.True, QueuePaused: d.QueuePaused.Get, ReservePauseSlot: true,
				}, true)
				renderSessionElementRow(brands.Claude(), "", navRowsCopy(locale, "SampleCLITitle"), session.RuntimeCLI, func() int { return 0 }, func() session.Tone {
					if counts().running >= 2 {
						return session.Running
					}
					return session.Hibernated
				}, session.StatusOptions{
					ReservePauseSlot: true,
				}, true)
			}, style.Width(style.Fill), style.MinWidth(0))
		})
	})
}

func (s *State) projectNavigationRowsDetail() documentDetail {
	d := &s.NavRows.Form
	if s.Browser.ModuleStageOnly {
		d = &s.NavRows.Module
	}
	d.init()
	var code string
	if !s.Browser.ModuleStageOnly {
		code = compiledExample("ProjectNavigation-02")
	}
	return documentDetail{
		Stages: []documentStage{
			{
				ID:    "worktree-conservation",
				Title: navRowsCopy(s.locale, "WorktreeTitle"),
				Preview: func(_ float32) {
					c := ui.Current()
					locale := c.Locale()
					ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceTight)).Children(func() {
						renderNavRowsPreview(d, false)
						ui.Text(navRowsCopy(locale, "WorktreeHint")).Style(navCaption(), style.TextColor(style.Palette.TextMuted), style.TextAlign(style.Center))
					})
				},
				Settings: func() {
					c := ui.Current()
					locale := c.Locale()
					ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl)).Children(func() {
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
							label := navRowsCopy(locale, "ExpandedToggle")
							ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(style.Palette.Text), style.SingleLine(true)).AccessHidden(true)
							galleryWithReduced(d.Reduced, func() {
								toggle.Switch(d.Expanded, toggle.SwitchOptions{Label: prop.Str(label)})
							})
						})
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(theme.SpaceTight)).Children(func() {
							ui.Column().Style(style.Grow(1), style.MinWidth(140), style.Gap(theme.SpaceMicro)).Children(func() {
								label := navRowsCopy(locale, "ShellsLabel")
								ui.Text(label).Style(navCaption(), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).AccessHidden(true)

								picker.Select(d.Shells, []picker.SelectOption{
									{ID: "0", Label: "0"},
									{ID: "1", Label: "1"},
									{ID: "2", Label: "2"},
								}, picker.SelectOptions{Label: prop.Str(label)})
							})
							ui.Column().Style(style.Grow(1), style.MinWidth(140), style.Gap(theme.SpaceMicro)).Children(func() {
								label := navRowsCopy(locale, "WorkersLabel")
								ui.Text(label).Style(navCaption(), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).AccessHidden(true)

								picker.Select(d.Workers, []picker.SelectOption{
									{ID: "0", Label: "0"},
									{ID: "3", Label: "3"},
									{ID: "8", Label: "8"},
								}, picker.SelectOptions{Label: prop.Str(label)})
							})
							ui.Column().Style(style.Grow(1), style.MinWidth(140), style.Gap(theme.SpaceMicro)).Children(func() {
								label := navRowsCopy(locale, "RunningLabel")
								ui.Text(label).Style(navCaption(), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).AccessHidden(true)

								picker.Select(d.Running, []picker.SelectOption{
									{ID: "0", Label: "0"},
									{ID: "1", Label: "1"},
									{ID: "2", Label: "2"},
								}, picker.SelectOptions{Label: prop.Str(label)})
							})
						})

						checkbox.Checkbox(d.QueuePaused, checkbox.Options{Label: prop.Str(navRowsCopy(locale, "QueuePausedToggle"))})
						ui.Row().Style(style.Width(style.Fill), style.Justify(style.Start)).Children(func() {
							button.Button(navSettingsCopy(locale, "Reset"), button.Options{
								Style: button.Style{Variant: button.Quiet, Size: button.Small},
								Icon:  icons.RotateCcw,
							}).OnClick(func() { d.reset() })
						})
					})
				},
			},
			{
				ID:    "alignment",
				Title: navRowsCopy(s.locale, "AlignmentTitle"),
				Preview: func(_ float32) {
					c := ui.Current()
					locale := c.Locale()
					ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceTight)).Children(func() {
						navRowsPanel(340).Children(func() {
							renderWorktreeElementRow("feat/session-nav", nil, true, func() navRowCounts { return navRowCounts{1, 3, 1} })

							galleryReduced(true, func() {
								renderSessionElementRow(brands.OpenAI(), "feat/session-nav", navRowsCopy(locale, "SampleAgentTitle"), session.RuntimeAgent, func() int { return 3 }, func() session.Tone { return session.Running }, session.StatusOptions{
									Unread:           prop.True,
									QueuePaused:      prop.True,
									ReservePauseSlot: true,
								}, false)

								renderSessionElementRow(brands.Claude(), "", navRowsCopy(locale, "SampleCLITitle"), session.RuntimeCLI, func() int { return 0 }, func() session.Tone { return session.Hibernated }, session.StatusOptions{
									ReservePauseSlot: true,
								}, false)
							}, style.Width(style.Fill), style.MinWidth(0))
						})
						ui.Text(navRowsCopy(locale, "AlignmentDesc")).Style(navCaption(), style.TextColor(style.Palette.TextMuted), style.TextAlign(style.Center))
					})
				},
			},
		},
		Code: code,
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
		Guide:            "project-navigation",
		sourceFile:       "project_navigation_rows.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.projectNavigationRowsDetail() },
	}
}
