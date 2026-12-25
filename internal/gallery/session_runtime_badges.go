package gallery

import (
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
)

const sessionRuntimeBadgesID = "session-runtime-badges"

var sessionRuntimeKinds = []session.RuntimeKind{
	session.RuntimeAgent,
	session.RuntimeCLI,
	session.RuntimeExec,
	session.RuntimeShell,
}

var sessionShellProfiles = []string{"zsh", "pwsh", "cmd", "bash"}

type sessionRuntimeBadgesDemo struct {
	Kind, Profile, WorkerTone, WorkerCount *ui.Signal[string]
	Worktree                               *ui.Signal[bool]
	initialized                            bool
}

type sessionRuntimeBadgesFamily struct{ Form, Module, Preview sessionRuntimeBadgesDemo }

func sessionRuntimeCopy(locale, key string) string {
	return galleryText(locale, "sessionRuntime"+key)
}

func (d *sessionRuntimeBadgesDemo) init() {
	if !d.initialized {
		d.Kind = ui.NewSignal(string(session.RuntimeAgent))
		d.Profile = ui.NewSignal("zsh")
		d.WorkerTone = ui.NewSignal(string(session.WorkerActive))
		d.WorkerCount = ui.NewSignal("3")
		d.Worktree = ui.NewSignal(true)
		d.initialized = true
	}
}

func (d *sessionRuntimeBadgesDemo) workerCountInt() int {
	n, err := strconv.Atoi(d.WorkerCount.Get())
	if err != nil {
		return 0
	}
	return n
}

func renderSessionRuntimeBadges(d *sessionRuntimeBadgesDemo) {
	d.init()
	kind := func() session.RuntimeKind { return session.RuntimeKind(d.Kind.Get()) }
	workerTone := func() session.WorkerBadgeTone { return session.WorkerBadgeTone(d.WorkerTone.Get()) }
	ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceInline)).Children(func() {
		session.ProgramTag("Codex", false).Style(style.Width(54), style.NoShrink(true))
		ui.Show(d.Worktree, func() {
			session.WorktreeBadge("feat/session-nav", session.WorktreeOptions{})
		})
		ui.Text(liveText(sessionRuntimeCopy, "Sample")).Style(sessionBodySize(), style.FontWeight(500), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.Grow(1))
		session.RuntimeTag(kind, session.RuntimeOptions{Profile: d.Profile.Get})
		session.WorkerBadge(d.workerCountInt, session.WorkerBadgeOptions{Tone: workerTone})
		galleryReduced(true, func() {
			session.StatusDot(func() session.Tone {
				if kind() == session.RuntimeShell {
					return session.Idle
				}
				if d.workerCountInt() > 0 && workerTone() == session.WorkerActive {
					return session.Agents
				}
				return session.Running
			}, session.StatusOptions{
				ReservePauseSlot: true,
			})
		})
	})
}

func (s *State) sessionRuntimeBadgesDetail() documentDetail {
	d := &s.SessionRuntimeBadges.Form
	if s.Browser.ModuleStageOnly {
		d = &s.SessionRuntimeBadges.Module
	}
	d.init()
	var code string
	if !s.Browser.ModuleStageOnly {
		code = compiledExample("SessionStatus-02")
	}
	return documentDetail{
		Stages: []documentStage{
			{
				ID:      "usage",
				Title:   sessionRuntimeCopy(s.locale, "Example"),
				Preview: func(_ float32) { renderSessionRuntimeBadges(d) },
				Settings: func() {
					c := ui.Current()
					ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl)).Children(func() {
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(theme.SpaceTight)).Children(func() {
							ui.Column().Style(style.Grow(1), style.MinWidth(140), style.Gap(theme.SpaceMicro)).Children(func() {
								label := liveText(sessionRuntimeCopy, "KindLabel")
								ui.Text(label).Style(sessionCaptionSize(), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).AccessHidden(true)
								picker.Select(d.Kind, func() []picker.SelectOption {
									kindOptions := make([]picker.SelectOption, 0, len(sessionRuntimeKinds))
									for _, kind := range sessionRuntimeKinds {
										kindOptions = append(kindOptions, picker.SelectOption{ID: string(kind), Label: session.RuntimeText(kind, "")})
									}
									return kindOptions
								}, picker.SelectOptions{Label: label})
							})

							ui.Show(func() bool { return session.RuntimeKind(d.Kind.Get()) == session.RuntimeShell }, func() {
								ui.Column().Style(style.Grow(1), style.MinWidth(140), style.Gap(theme.SpaceMicro)).Children(func() {
									label := liveText(sessionRuntimeCopy, "ProfileLabel")
									ui.Text(label).Style(sessionCaptionSize(), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).AccessHidden(true)
									profileOptions := make([]picker.SelectOption, 0, len(sessionShellProfiles))
									for _, profile := range sessionShellProfiles {
										profileOptions = append(profileOptions, picker.SelectOption{ID: profile, Label: profile})
									}
									picker.Select(d.Profile, profileOptions, picker.SelectOptions{Label: label})
								})
							})
							ui.Column().Style(style.Grow(1), style.MinWidth(140), style.Gap(theme.SpaceMicro)).Children(func() {
								label := liveText(sessionRuntimeCopy, "WorkerToneLabel")
								ui.Text(label).Style(sessionCaptionSize(), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).AccessHidden(true)
								picker.Select(d.WorkerTone, func() []picker.SelectOption {
									locale := c.Locale()
									return []picker.SelectOption{
										{ID: string(session.WorkerActive), Label: sessionRuntimeCopy(locale, "WorkerActiveOption")},
										{ID: string(session.WorkerFamily), Label: sessionRuntimeCopy(locale, "WorkerFamilyOption")},
									}
								}, picker.SelectOptions{Label: label})
							})
							ui.Column().Style(style.Grow(1), style.MinWidth(140), style.Gap(theme.SpaceMicro)).Children(func() {
								label := liveText(sessionRuntimeCopy, "WorkerCountLabel")
								ui.Text(label).Style(sessionCaptionSize(), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).AccessHidden(true)
								picker.Select(d.WorkerCount, func() []picker.SelectOption {
									return []picker.SelectOption{
										{ID: "0", Label: sessionRuntimeCopy(c.Locale(), "WorkerCountZero")},
										{ID: "3", Label: "3"},
										{ID: "12", Label: "12"},
										{ID: "120", Label: "120 (99+)"},
									}
								}, picker.SelectOptions{Label: label})
							})
						})
						checkbox.Checkbox(d.Worktree, checkbox.Options{Label: liveText(sessionRuntimeCopy, "WorktreeToggle")})
						ui.Text(liveText(sessionRuntimeCopy, "TermRule")).Style(sessionCaptionSize(), style.TextColor(style.Palette.TextMuted))
					})
				},
			},
			{
				ID:    "kinds",
				Title: sessionRuntimeCopy(s.locale, "KindsTitle"),
				Preview: func(_ float32) {
					ui.Column().Style(style.Gap(theme.SpaceControl)).Children(func() {
						for _, item := range []struct {
							kind session.RuntimeKind
							key  string
						}{
							{session.RuntimeAgent, "KindAgent"},
							{session.RuntimeCLI, "KindCLI"},
							{session.RuntimeExec, "KindExec"},
						} {
							item := item
							ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Start), style.Gap(theme.SpaceControl)).Children(func() {
								ui.Row().Style(style.Width(64), style.NoShrink(true), style.Padding(2, 0, 0, 0), style.Align(style.Center)).Children(func() {
									session.RuntimeTag(func() session.RuntimeKind { return item.kind }, session.RuntimeOptions{})
								})
								ui.Text(liveText(sessionRuntimeCopy, item.key)).Style(sessionBodySize(), style.LineHeight(1.5), style.MinWidth(0), style.Grow(1))
							})
						}
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Start), style.Gap(theme.SpaceControl)).Children(func() {
							ui.Row().Style(style.Width(64), style.NoShrink(true), style.Padding(2, 0, 0, 0), style.Align(style.Center)).Children(func() {
								session.RuntimeTag(func() session.RuntimeKind { return session.RuntimeShell }, session.RuntimeOptions{Profile: prop.Str("zsh")})
							})
							ui.Column().Style(style.MinWidth(0), style.Grow(1), style.Gap(theme.SpaceInline)).Children(func() {
								ui.Text(liveText(sessionRuntimeCopy, "KindShell")).Style(sessionBodySize(), style.LineHeight(1.5), style.MinWidth(0))
								ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceMicro), style.Align(style.Center)).Children(func() {
									for _, profile := range sessionShellProfiles {
										profile := profile
										session.RuntimeTag(func() session.RuntimeKind { return session.RuntimeShell }, session.RuntimeOptions{Profile: prop.Str(profile)})
									}
								})
							})
						})
					})
				},
			},
			{
				ID:    "badges",
				Title: sessionRuntimeCopy(s.locale, "BadgesTitle"),
				Preview: func(_ float32) {
					ui.Column().Style(style.Gap(theme.SpaceControl)).Children(func() {
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Start), style.Gap(theme.SpaceControl)).Children(func() {
							ui.Row().Style(style.Width(64), style.NoShrink(true), style.Padding(2, 0, 0, 0), style.Align(style.Center)).Children(func() {
								session.WorkerBadge(3, session.WorkerBadgeOptions{Tone: func() session.WorkerBadgeTone { return session.WorkerActive }})
							})
							ui.Text(liveText(sessionRuntimeCopy, "BadgeActiveDesc")).Style(sessionBodySize(), style.LineHeight(1.5), style.MinWidth(0), style.Grow(1))
						})
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Start), style.Gap(theme.SpaceControl)).Children(func() {
							ui.Row().Style(style.Width(64), style.NoShrink(true), style.Padding(2, 0, 0, 0), style.Align(style.Center)).Children(func() {
								session.WorkerBadge(12, session.WorkerBadgeOptions{Tone: func() session.WorkerBadgeTone { return session.WorkerFamily }})
							})
							ui.Text(liveText(sessionRuntimeCopy, "BadgeFamilyDesc")).Style(sessionBodySize(), style.LineHeight(1.5), style.MinWidth(0), style.Grow(1))
						})
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Start), style.Gap(theme.SpaceControl)).Children(func() {
							ui.Row().Style(style.Width(64), style.NoShrink(true), style.Padding(2, 0, 0, 0), style.Align(style.Center)).Children(func() {
								session.WorktreeBadge("feat/session-nav", session.WorktreeOptions{})
							})
							ui.Text(liveText(sessionRuntimeCopy, "BadgeWorktreeDesc")).Style(sessionBodySize(), style.LineHeight(1.5), style.MinWidth(0), style.Grow(1))
						})
					})
				},
			},
		},
		Code: code,
	}
}

func sessionRuntimeBadgesCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            793,
		ID:               sessionRuntimeBadgesID,
		Name:             sessionRuntimeCopy("zh-Hans", "Name"),
		ShortName:        sessionRuntimeCopy("zh-Hans", "Name"),
		Purpose:          sessionRuntimeCopy("zh-Hans", "Description"),
		NavigationGroup:  "视觉标准",
		NavigationModule: "会话状态",
		Category:         "反馈与状态",
		Topic:            "session-runtime-badges",
		Guide:            "session-status",
		sourceFile:       "session_runtime_badges.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.sessionRuntimeBadgesDetail() },
	}
}
