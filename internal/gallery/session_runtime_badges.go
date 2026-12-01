package gallery

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/picker"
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
	Kind        string
	Profile     string
	WorkerTone  string
	WorkerCount string
	Worktree    bool
	initialized bool
	code        exampleCodeCache[sessionRuntimeCodeKey]
}

type sessionRuntimeBadgesFamily struct{ Form, Module, Preview sessionRuntimeBadgesDemo }

func sessionRuntimeCopy(locale, key string) string {
	return galleryText(locale, "sessionRuntime"+key)
}

func (d *sessionRuntimeBadgesDemo) init() {
	if !d.initialized {
		d.Kind = string(status.RuntimeAgent)
		d.Profile = "zsh"
		d.WorkerTone = string(status.SessionWorkerActive)
		d.WorkerCount = "3"
		d.Worktree = true
		d.initialized = true
	}
}

func (d *sessionRuntimeBadgesDemo) workerCountInt() int {
	n, err := strconv.Atoi(d.WorkerCount)
	if err != nil {
		return 0
	}
	return n
}

func renderSessionRuntimeBadges(c *ui.Context, d *sessionRuntimeBadgesDemo) {
	d.init()
	kind := status.SessionRuntimeKind(d.Kind)
	workerTone := status.SessionWorkerBadgeTone(d.WorkerTone)
	workerCount := d.workerCountInt()
	dotTone := status.SessionRunning
	if kind == status.RuntimeShell {
		dotTone = status.SessionIdle
	} else if workerCount > 0 && workerTone == status.SessionWorkerActive {
		dotTone = status.SessionAgents
	}
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
		status.SessionProgramTag(c, "Codex", false).Width(54).Shrink(0)
		if d.Worktree {
			status.SessionWorktreeBadge(c, status.SessionWorktreeOptions{Branch: "feat/session-nav"})
		}
		ui.Text(c, sessionRuntimeCopy(c.Locale(), "Sample")).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(500).
			SingleLine().Ellipsis("…").MinWidth(0).Grow(1)
		status.SessionRuntimeTag(c, status.SessionRuntimeOptions{Kind: kind, Profile: d.Profile})
		status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{Count: workerCount, Tone: workerTone})
		status.SessionStatusDot(c, status.SessionStatusOptions{
			Tone:             dotTone,
			ReservePauseSlot: true,
			ReduceMotion:     true,
		})
	})
}

func sessionRuntimeSource(d *sessionRuntimeBadgesDemo) string {
	d.init()
	key := sessionRuntimeCodeKey{d.Kind, d.Profile, d.WorkerTone, d.WorkerCount, d.Worktree}
	return d.code.get(key, func() string {
		var lines []string
		if d.Worktree {
			lines = append(lines, `status.SessionWorktreeBadge(c, status.SessionWorktreeOptions{Branch: "feat/session-nav"})`)
		}
		kindConst := "status.RuntimeAgent"
		switch status.SessionRuntimeKind(d.Kind) {
		case status.RuntimeCLI:
			kindConst = "status.RuntimeCLI"
		case status.RuntimeExec:
			kindConst = "status.RuntimeExec"
		case status.RuntimeShell:
			kindConst = "status.RuntimeShell"
		}
		if status.SessionRuntimeKind(d.Kind) == status.RuntimeShell {
			lines = append(lines, fmt.Sprintf("status.SessionRuntimeTag(c, status.SessionRuntimeOptions{Kind: %s, Profile: %q})", kindConst, d.Profile))
		} else {
			lines = append(lines, fmt.Sprintf("status.SessionRuntimeTag(c, status.SessionRuntimeOptions{Kind: %s})", kindConst))
		}
		toneConst := "status.SessionWorkerActive"
		if status.SessionWorkerBadgeTone(d.WorkerTone) == status.SessionWorkerFamily {
			toneConst = "status.SessionWorkerFamily"
		}
		lines = append(lines, fmt.Sprintf("status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{Count: %d, Tone: %s})", d.workerCountInt(), toneConst))
		return strings.Join(lines, "\n")
	})
}

func (s *State) sessionRuntimeBadgesSections() []documentSection {
	d := &s.SessionRuntimeBadges.Form
	if s.Browser.ModuleStageOnly {
		d = &s.SessionRuntimeBadges.Module
	}
	return []documentSection{
		{ID: "usage", Title: sessionRuntimeCopy(s.locale, "Example"), Body: func(c *ui.Context, width float32) {
			s.documentExample(c, documentExampleOptions{
				ID:      sessionRuntimeBadgesID,
				Label:   sessionRuntimeCopy(c.Locale(), "Example"),
				Code:    sessionRuntimeSource(d),
				Preview: func() { renderSessionRuntimeBadges(c, d) },
				Settings: func() {
					locale := c.Locale()
					ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Children(func() {
						ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceTight).Children(func() {
							ui.Column(c).Grow(1).MinWidth(140).Gap(theme.SpaceMicro).Children(func() {
								label := sessionRuntimeCopy(locale, "KindLabel")
								ui.Text(c, label).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).SingleLine().AccessHidden(true)
								kindOptions := make([]picker.SelectOption, 0, len(sessionRuntimeKinds))
								for _, kind := range sessionRuntimeKinds {
									kindOptions = append(kindOptions, picker.SelectOption{ID: string(kind), Label: status.SessionRuntimeText(kind, "")})
								}
								c.Key("runtime-kind")
								picker.Select(c, &d.Kind, kindOptions, picker.SelectOptions{Label: label})
							})
							if status.SessionRuntimeKind(d.Kind) == status.RuntimeShell {
								ui.Column(c).Grow(1).MinWidth(140).Gap(theme.SpaceMicro).Children(func() {
									label := sessionRuntimeCopy(locale, "ProfileLabel")
									ui.Text(c, label).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).SingleLine().AccessHidden(true)
									profileOptions := make([]picker.SelectOption, 0, len(sessionShellProfiles))
									for _, profile := range sessionShellProfiles {
										profileOptions = append(profileOptions, picker.SelectOption{ID: profile, Label: profile})
									}
									c.Key("runtime-profile")
									picker.Select(c, &d.Profile, profileOptions, picker.SelectOptions{Label: label})
								})
							}
							ui.Column(c).Grow(1).MinWidth(140).Gap(theme.SpaceMicro).Children(func() {
								label := sessionRuntimeCopy(locale, "WorkerToneLabel")
								ui.Text(c, label).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).SingleLine().AccessHidden(true)
								c.Key("runtime-worker-tone")
								picker.Select(c, &d.WorkerTone, []picker.SelectOption{
									{ID: string(status.SessionWorkerActive), Label: sessionRuntimeCopy(locale, "WorkerActiveOption")},
									{ID: string(status.SessionWorkerFamily), Label: sessionRuntimeCopy(locale, "WorkerFamilyOption")},
								}, picker.SelectOptions{Label: label})
							})
							ui.Column(c).Grow(1).MinWidth(140).Gap(theme.SpaceMicro).Children(func() {
								label := sessionRuntimeCopy(locale, "WorkerCountLabel")
								ui.Text(c, label).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).SingleLine().AccessHidden(true)
								c.Key("runtime-worker-count")
								picker.Select(c, &d.WorkerCount, []picker.SelectOption{
									{ID: "0", Label: sessionRuntimeCopy(locale, "WorkerCountZero")},
									{ID: "3", Label: "3"},
									{ID: "12", Label: "12"},
									{ID: "120", Label: "120 (99+)"},
								}, picker.SelectOptions{Label: label})
							})
						})
						c.Key("runtime-worktree")
						checkbox.Checkbox(c, &d.Worktree, checkbox.Options{Label: sessionRuntimeCopy(locale, "WorktreeToggle")})
						ui.Text(c, sessionRuntimeCopy(locale, "TermRule")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
					})
				},
			})
		}},
		{ID: "kinds", Title: sessionRuntimeCopy(s.locale, "KindsTitle"), Body: func(c *ui.Context, width float32) {
			s.documentExample(c, documentExampleOptions{
				ID:    "session-runtime-kinds",
				Label: sessionRuntimeCopy(c.Locale(), "KindsTitle"),
				Code:  "status.SessionRuntimeTag(c, status.SessionRuntimeOptions{Kind: status.RuntimeAgent})\nstatus.SessionRuntimeTag(c, status.SessionRuntimeOptions{Kind: status.RuntimeCLI})\nstatus.SessionRuntimeTag(c, status.SessionRuntimeOptions{Kind: status.RuntimeExec})\nstatus.SessionRuntimeTag(c, status.SessionRuntimeOptions{Kind: status.RuntimeShell, Profile: \"zsh\"})",
				Preview: func() {
					ui.Column(c).Gap(theme.SpaceControl).Children(func() {
						for _, item := range []struct {
							kind status.SessionRuntimeKind
							key  string
						}{
							{status.RuntimeAgent, "KindAgent"},
							{status.RuntimeCLI, "KindCLI"},
							{status.RuntimeExec, "KindExec"},
						} {
							c.Key(item.kind)
							ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(theme.SpaceControl).Children(func() {
								ui.Row(c).Width(64).Shrink(0).Padding(2, 0, 0, 0).AlignItems(ui.Center).Children(func() {
									status.SessionRuntimeTag(c, status.SessionRuntimeOptions{Kind: item.kind})
								})
								ui.Text(c, sessionRuntimeCopy(c.Locale(), item.key)).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.5).MinWidth(0).Grow(1)
							})
						}
						c.Key("shell-profiles")
						ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(theme.SpaceControl).Children(func() {
							ui.Row(c).Width(64).Shrink(0).Padding(2, 0, 0, 0).AlignItems(ui.Center).Children(func() {
								status.SessionRuntimeTag(c, status.SessionRuntimeOptions{Kind: status.RuntimeShell, Profile: "zsh"})
							})
							ui.Column(c).MinWidth(0).Grow(1).Gap(theme.SpaceInline).Children(func() {
								ui.Text(c, sessionRuntimeCopy(c.Locale(), "KindShell")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.5).MinWidth(0)
								ui.Row(c).Wrap().Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
									for _, profile := range sessionShellProfiles {
										c.Key(profile)
										status.SessionRuntimeTag(c, status.SessionRuntimeOptions{Kind: status.RuntimeShell, Profile: profile})
									}
								})
							})
						})
					})
				},
			})
		}},
		{ID: "badges", Title: sessionRuntimeCopy(s.locale, "BadgesTitle"), Body: func(c *ui.Context, width float32) {
			s.documentExample(c, documentExampleOptions{
				ID:    "session-navigation-badges",
				Label: sessionRuntimeCopy(c.Locale(), "BadgesTitle"),
				Code:  "status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{Count: activeWorkers, Tone: status.SessionWorkerActive})\nstatus.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{Count: familyTotal, Tone: status.SessionWorkerFamily})\nstatus.SessionWorktreeBadge(c, status.SessionWorktreeOptions{Branch: \"feat/session-nav\"})",
				Preview: func() {
					ui.Column(c).Gap(theme.SpaceControl).Children(func() {
						c.Key("worker-active")
						ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(theme.SpaceControl).Children(func() {
							ui.Row(c).Width(64).Shrink(0).Padding(2, 0, 0, 0).AlignItems(ui.Center).Children(func() {
								status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{Count: 3, Tone: status.SessionWorkerActive})
							})
							ui.Text(c, sessionRuntimeCopy(c.Locale(), "BadgeActiveDesc")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.5).MinWidth(0).Grow(1)
						})
						c.Key("worker-family")
						ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(theme.SpaceControl).Children(func() {
							ui.Row(c).Width(64).Shrink(0).Padding(2, 0, 0, 0).AlignItems(ui.Center).Children(func() {
								status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{Count: 12, Tone: status.SessionWorkerFamily})
							})
							ui.Text(c, sessionRuntimeCopy(c.Locale(), "BadgeFamilyDesc")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.5).MinWidth(0).Grow(1)
						})
						c.Key("worktree")
						ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(theme.SpaceControl).Children(func() {
							ui.Row(c).Width(64).Shrink(0).Padding(2, 0, 0, 0).AlignItems(ui.Center).Children(func() {
								status.SessionWorktreeBadge(c, status.SessionWorktreeOptions{Branch: "feat/session-nav"})
							})
							ui.Text(c, sessionRuntimeCopy(c.Locale(), "BadgeWorktreeDesc")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.5).MinWidth(0).Grow(1)
						})
					})
				},
			})
		}},
		{ID: "contract", Title: sessionRuntimeCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, sessionRuntimeCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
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
		sourceFile:       "session_runtime_badges.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.sessionRuntimeBadgesSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.sessionRuntimeBadgesSections() },
	}
}
