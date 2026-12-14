package gallery

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const sessionRuntimeBadgesID = "session-runtime-badges"

var sessionRuntimeKinds = []status.SessionRuntimeKind{
	status.RuntimeAgent,
	status.RuntimeCLI,
	status.RuntimeExec,
	status.RuntimeShell,
}

var sessionShellProfiles = []string{"zsh", "pwsh", "cmd", "bash"}

type sessionRuntimeCodeKey struct {
	Kind, Profile, WorkerTone, WorkerCount string
	Worktree                               bool
}

type sessionRuntimeBadgesDemo struct {
	Kind, Profile, WorkerTone, WorkerCount *ui.Signal[string]
	Worktree                               *ui.Signal[bool]
	initialized                            bool
	code                                   exampleCodeCache
}

type sessionRuntimeBadgesFamily struct{ Form, Module, Preview sessionRuntimeBadgesDemo }

func sessionRuntimeCopy(locale, key string) string {
	return galleryText(locale, "sessionRuntime"+key)
}

func (d *sessionRuntimeBadgesDemo) init() {
	if !d.initialized {
		d.Kind = ui.NewSignal(string(status.RuntimeAgent))
		d.Profile = ui.NewSignal("zsh")
		d.WorkerTone = ui.NewSignal(string(status.SessionWorkerActive))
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
	c := ui.Current()
	d.init()
	kind := func() status.SessionRuntimeKind { return status.SessionRuntimeKind(d.Kind.Get()) }
	workerTone := func() status.SessionWorkerBadgeTone { return status.SessionWorkerBadgeTone(d.WorkerTone.Get()) }
	ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceInline)).Children(func() {
		status.SessionProgramTag("Codex", false).Style(style.Width(54), style.NoShrink(true))
		ui.Show(d.Worktree, func() {
			status.SessionWorktreeBadge("feat/session-nav", status.SessionWorktreeOptions{})
		})
		ui.Text(sessionRuntimeCopy(c.Locale(), "Sample")).Style(sessionBodySize(), style.FontWeight(500), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.Grow(1))
		status.SessionRuntimeTag(kind, status.SessionRuntimeOptions{Profile: d.Profile.Get})
		status.SessionWorkerBadge(d.workerCountInt, status.SessionWorkerBadgeOptions{Tone: workerTone})
		galleryReduced(true, func() {
			status.SessionStatusDot(func() status.SessionTone {
				if kind() == status.RuntimeShell {
					return status.SessionIdle
				}
				if d.workerCountInt() > 0 && workerTone() == status.SessionWorkerActive {
					return status.SessionAgents
				}
				return status.SessionRunning
			}, status.SessionStatusOptions{
				ReservePauseSlot: true,
			})
		})
	})
}

func sessionRuntimeSource(d *sessionRuntimeBadgesDemo) string {
	d.init()
	key := sessionRuntimeCodeKey{d.Kind.Get(), d.Profile.Get(), d.WorkerTone.Get(), d.WorkerCount.Get(), d.Worktree.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		var lines []string
		if key.Worktree {
			lines = append(lines, `status.SessionWorktreeBadge("feat/session-nav", status.SessionWorktreeOptions{})`)
		}
		kindConst := "status.RuntimeAgent"
		switch status.SessionRuntimeKind(key.Kind) {
		case status.RuntimeCLI:
			kindConst = "status.RuntimeCLI"
		case status.RuntimeExec:
			kindConst = "status.RuntimeExec"
		case status.RuntimeShell:
			kindConst = "status.RuntimeShell"
		}
		if status.SessionRuntimeKind(key.Kind) == status.RuntimeShell {
			lines = append(lines, fmt.Sprintf("status.SessionRuntimeTag(func() status.SessionRuntimeKind { return %s }, status.SessionRuntimeOptions{Profile: prop.Str(%q)})", kindConst, key.Profile))
		} else {
			lines = append(lines, fmt.Sprintf("status.SessionRuntimeTag(func() status.SessionRuntimeKind { return %s }, status.SessionRuntimeOptions{})", kindConst))
		}
		toneConst := "status.SessionWorkerActive"
		if status.SessionWorkerBadgeTone(key.WorkerTone) == status.SessionWorkerFamily {
			toneConst = "status.SessionWorkerFamily"
		}
		lines = append(lines, fmt.Sprintf("status.SessionWorkerBadge(%d, status.SessionWorkerBadgeOptions{Tone: func() status.SessionWorkerBadgeTone { return %s }})", d.workerCountInt(), toneConst))
		return strings.Join(lines, "\n")
	})
}

func (s *State) sessionRuntimeBadgesDetail() documentDetail {
	d := &s.SessionRuntimeBadges.Form
	if s.Browser.ModuleStageOnly {
		d = &s.SessionRuntimeBadges.Module
	}
	d.init()
	var code func() string
	if !s.Browser.ModuleStageOnly {
		code = func() string {
			return strings.Join([]string{
				"// Combined session row badges\n" + sessionRuntimeSource(d),
				"// Runtime kinds\nstatus.SessionRuntimeTag(func() status.SessionRuntimeKind { return status.RuntimeAgent }, status.SessionRuntimeOptions{})\nstatus.SessionRuntimeTag(func() status.SessionRuntimeKind { return status.RuntimeCLI }, status.SessionRuntimeOptions{})\nstatus.SessionRuntimeTag(func() status.SessionRuntimeKind { return status.RuntimeExec }, status.SessionRuntimeOptions{})\nstatus.SessionRuntimeTag(func() status.SessionRuntimeKind { return status.RuntimeShell }, status.SessionRuntimeOptions{Profile: prop.Str(\"zsh\")})",
				"// Worker and worktree badges\nstatus.SessionWorkerBadge(activeWorkers, status.SessionWorkerBadgeOptions{Tone: func() status.SessionWorkerBadgeTone { return status.SessionWorkerActive }})\nstatus.SessionWorkerBadge(familyTotal, status.SessionWorkerBadgeOptions{Tone: func() status.SessionWorkerBadgeTone { return status.SessionWorkerFamily }})\nstatus.SessionWorktreeBadge(\"feat/session-nav\", status.SessionWorktreeOptions{})",
			}, "\n\n")
		}
	}
	return documentDetail{
		Stages: []documentStage{
			{
				ID:      "usage",
				Title:   sessionRuntimeCopy(s.locale, "Example"),
				Preview: func(_ float32) { renderSessionRuntimeBadges(d) },
				Settings: func() {
					c := ui.Current()
					locale := c.Locale()
					ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl)).Children(func() {
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(theme.SpaceTight)).Children(func() {
							ui.Column().Style(style.Grow(1), style.MinWidth(140), style.Gap(theme.SpaceMicro)).Children(func() {
								label := sessionRuntimeCopy(locale, "KindLabel")
								ui.Text(label).Style(sessionCaptionSize(), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).AccessHidden(true)
								kindOptions := make([]picker.SelectOption, 0, len(sessionRuntimeKinds))
								for _, kind := range sessionRuntimeKinds {
									kindOptions = append(kindOptions, picker.SelectOption{ID: string(kind), Label: status.SessionRuntimeText(kind, "")})
								}
								picker.Select(d.Kind, kindOptions, picker.SelectOptions{Label: prop.Str(label)})
							})

							ui.Show(func() bool { return status.SessionRuntimeKind(d.Kind.Get()) == status.RuntimeShell }, func() {
								ui.Column().Style(style.Grow(1), style.MinWidth(140), style.Gap(theme.SpaceMicro)).Children(func() {
									label := sessionRuntimeCopy(locale, "ProfileLabel")
									ui.Text(label).Style(sessionCaptionSize(), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).AccessHidden(true)
									profileOptions := make([]picker.SelectOption, 0, len(sessionShellProfiles))
									for _, profile := range sessionShellProfiles {
										profileOptions = append(profileOptions, picker.SelectOption{ID: profile, Label: profile})
									}
									picker.Select(d.Profile, profileOptions, picker.SelectOptions{Label: prop.Str(label)})
								})
							})
							ui.Column().Style(style.Grow(1), style.MinWidth(140), style.Gap(theme.SpaceMicro)).Children(func() {
								label := sessionRuntimeCopy(locale, "WorkerToneLabel")
								ui.Text(label).Style(sessionCaptionSize(), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).AccessHidden(true)
								picker.Select(d.WorkerTone, []picker.SelectOption{
									{ID: string(status.SessionWorkerActive), Label: sessionRuntimeCopy(locale, "WorkerActiveOption")},
									{ID: string(status.SessionWorkerFamily), Label: sessionRuntimeCopy(locale, "WorkerFamilyOption")},
								}, picker.SelectOptions{Label: prop.Str(label)})
							})
							ui.Column().Style(style.Grow(1), style.MinWidth(140), style.Gap(theme.SpaceMicro)).Children(func() {
								label := sessionRuntimeCopy(locale, "WorkerCountLabel")
								ui.Text(label).Style(sessionCaptionSize(), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).AccessHidden(true)
								picker.Select(d.WorkerCount, []picker.SelectOption{
									{ID: "0", Label: sessionRuntimeCopy(locale, "WorkerCountZero")},
									{ID: "3", Label: "3"},
									{ID: "12", Label: "12"},
									{ID: "120", Label: "120 (99+)"},
								}, picker.SelectOptions{Label: prop.Str(label)})
							})
						})
						checkbox.Checkbox(d.Worktree, checkbox.Options{Label: prop.Str(sessionRuntimeCopy(locale, "WorktreeToggle"))})
						ui.Text(sessionRuntimeCopy(locale, "TermRule")).Style(sessionCaptionSize(), style.TextColor(style.Palette.TextMuted))
					})
				},
			},
			{
				ID:    "kinds",
				Title: sessionRuntimeCopy(s.locale, "KindsTitle"),
				Preview: func(_ float32) {
					c := ui.Current()
					ui.Column().Style(style.Gap(theme.SpaceControl)).Children(func() {
						for _, item := range []struct {
							kind status.SessionRuntimeKind
							key  string
						}{
							{status.RuntimeAgent, "KindAgent"},
							{status.RuntimeCLI, "KindCLI"},
							{status.RuntimeExec, "KindExec"},
						} {
							item := item
							ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Start), style.Gap(theme.SpaceControl)).Children(func() {
								ui.Row().Style(style.Width(64), style.NoShrink(true), style.Padding(2, 0, 0, 0), style.Align(style.Center)).Children(func() {
									status.SessionRuntimeTag(func() status.SessionRuntimeKind { return item.kind }, status.SessionRuntimeOptions{})
								})
								ui.Text(sessionRuntimeCopy(c.Locale(), item.key)).Style(sessionBodySize(), style.LineHeight(1.5), style.MinWidth(0), style.Grow(1))
							})
						}
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Start), style.Gap(theme.SpaceControl)).Children(func() {
							ui.Row().Style(style.Width(64), style.NoShrink(true), style.Padding(2, 0, 0, 0), style.Align(style.Center)).Children(func() {
								status.SessionRuntimeTag(func() status.SessionRuntimeKind { return status.RuntimeShell }, status.SessionRuntimeOptions{Profile: prop.Str("zsh")})
							})
							ui.Column().Style(style.MinWidth(0), style.Grow(1), style.Gap(theme.SpaceInline)).Children(func() {
								ui.Text(sessionRuntimeCopy(c.Locale(), "KindShell")).Style(sessionBodySize(), style.LineHeight(1.5), style.MinWidth(0))
								ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceMicro), style.Align(style.Center)).Children(func() {
									for _, profile := range sessionShellProfiles {
										profile := profile
										status.SessionRuntimeTag(func() status.SessionRuntimeKind { return status.RuntimeShell }, status.SessionRuntimeOptions{Profile: prop.Str(profile)})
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
					c := ui.Current()
					ui.Column().Style(style.Gap(theme.SpaceControl)).Children(func() {
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Start), style.Gap(theme.SpaceControl)).Children(func() {
							ui.Row().Style(style.Width(64), style.NoShrink(true), style.Padding(2, 0, 0, 0), style.Align(style.Center)).Children(func() {
								status.SessionWorkerBadge(3, status.SessionWorkerBadgeOptions{Tone: func() status.SessionWorkerBadgeTone { return status.SessionWorkerActive }})
							})
							ui.Text(sessionRuntimeCopy(c.Locale(), "BadgeActiveDesc")).Style(sessionBodySize(), style.LineHeight(1.5), style.MinWidth(0), style.Grow(1))
						})
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Start), style.Gap(theme.SpaceControl)).Children(func() {
							ui.Row().Style(style.Width(64), style.NoShrink(true), style.Padding(2, 0, 0, 0), style.Align(style.Center)).Children(func() {
								status.SessionWorkerBadge(12, status.SessionWorkerBadgeOptions{Tone: func() status.SessionWorkerBadgeTone { return status.SessionWorkerFamily }})
							})
							ui.Text(sessionRuntimeCopy(c.Locale(), "BadgeFamilyDesc")).Style(sessionBodySize(), style.LineHeight(1.5), style.MinWidth(0), style.Grow(1))
						})
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Start), style.Gap(theme.SpaceControl)).Children(func() {
							ui.Row().Style(style.Width(64), style.NoShrink(true), style.Padding(2, 0, 0, 0), style.Align(style.Center)).Children(func() {
								status.SessionWorktreeBadge("feat/session-nav", status.SessionWorktreeOptions{})
							})
							ui.Text(sessionRuntimeCopy(c.Locale(), "BadgeWorktreeDesc")).Style(sessionBodySize(), style.LineHeight(1.5), style.MinWidth(0), style.Grow(1))
						})
					})
				},
			},
		},
		BuildCode: code,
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
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.sessionRuntimeBadgesDetail(), size.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.sessionRuntimeBadgesDetail() },
	}
}
