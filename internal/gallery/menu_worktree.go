package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const worktreeMenuID = "menu-worktree"

type worktreeMenuPreset string

const (
	wtPresetClean      worktreeMenuPreset = "clean"
	wtPresetNoUpstream worktreeMenuPreset = "no-upstream"
	wtPresetDirty      worktreeMenuPreset = "dirty"
	wtPresetRunning    worktreeMenuPreset = "running"
	wtPresetPrimary    worktreeMenuPreset = "primary"
)

type worktreeMenuCodeKey struct {
	preset               worktreeMenuPreset
	hasRemote            bool
	hasUpstream          bool
	dirtyFiles, unmerged int
	locked               bool
	external             bool
}

type worktreeMenuDemo struct {
	Preset                                       *ui.Signal[string]
	HasRemote, HasUpstream, Locked, ExternalApps *ui.Signal[bool]
	DirtyFiles, Unmerged                         *ui.Signal[int]
	Menu                                         menu.ActionMenuState
	Last, Outcome                                *ui.Signal[string]
	code                                         exampleCodeCache
}

type worktreeMenuFamily struct{ Form, Module, Preview worktreeMenuDemo }

func newWorktreeMenuDemo() worktreeMenuDemo {
	return worktreeMenuDemo{
		Preset: ui.NewSignal(string(wtPresetClean)), HasRemote: ui.NewSignal(true), HasUpstream: ui.NewSignal(true),
		Locked: ui.NewSignal(false), ExternalApps: ui.NewSignal(true),
		DirtyFiles: ui.NewSignal(0), Unmerged: ui.NewSignal(0),
		Last: ui.NewSignal(""), Outcome: ui.NewSignal(""),
	}
}

func newWorktreeMenuFamily() worktreeMenuFamily {
	return worktreeMenuFamily{
		Form:    newWorktreeMenuDemo(),
		Module:  newWorktreeMenuDemo(),
		Preview: newWorktreeMenuDemo(),
	}
}

func worktreeMenuCopy(locale, key string) string {
	return galleryText(locale, "menuWorktree"+key)
}

func (d *worktreeMenuDemo) applyPreset(p worktreeMenuPreset) {
	d.Menu.Close()
	d.Outcome.Set("")
	d.Locked.Set(false)
	d.HasRemote.Set(true)
	dirty, unmerged := 0, 0
	switch p {
	case wtPresetNoUpstream:
		unmerged = 2
	case wtPresetDirty:
		dirty, unmerged = 3, 1
	case wtPresetRunning:
		unmerged = 1
	case wtPresetPrimary:
	default:
		p = wtPresetClean
	}
	d.Preset.Set(string(p))
	d.HasUpstream.Set(p != wtPresetNoUpstream)
	d.DirtyFiles.Set(dirty)
	d.Unmerged.Set(unmerged)
}

func (d *worktreeMenuDemo) presetMeta(p worktreeMenuPreset, unmerged int) (branch, baseBranch, syncCmd string, ahead, behind, running int, primary bool) {
	branch = "feat/session-nav"
	baseBranch = "main"
	ahead = unmerged
	behind = 1
	switch p {
	case wtPresetNoUpstream:
		branch = "feat/git-menu"
		behind = 0
	case wtPresetDirty:
		branch = "feat/routing-pass"
		behind = 2
	case wtPresetRunning:
		running = 2
		branch = "feat/batch-01"
		behind = 0
	case wtPresetPrimary:
		branch = "main"
		baseBranch = "origin/main"
		primary = true
		ahead = 1
		behind = 0
		syncCmd = "git pull"
	}
	return
}

func (d *worktreeMenuDemo) menuOptions(locale string, preset worktreeMenuPreset) sidebar.WorktreeMenuOptions {
	branch, baseBranch, syncCmd, _, behind, running, primary := d.presetMeta(preset, 0)
	aheadFn := d.Unmerged.Get
	if primary {
		aheadFn = func() int { return 1 }
	}
	opts := sidebar.WorktreeMenuOptions{
		ObjectID:        "wt-" + string(preset),
		Branch:          prop.Str(branch),
		BaseBranch:      prop.Str(baseBranch),
		Primary:         prop.Flag(primary),
		Ahead:           aheadFn,
		Behind:          func() int { return behind },
		DirtyFiles:      d.DirtyFiles.Get,
		UnmergedCommits: d.Unmerged.Get,
		RunningSessions: func() int { return running },
		Locked:          d.Locked.Get,
		HasRemote:       d.HasRemote.Get,
		HasUpstream:     d.HasUpstream.Get,
		SyncCommand:     prop.Str(syncCmd),
		Outcome:         d.Outcome.Get,
		ExternalApps: func() []sidebar.WorktreeExternalApp {
			if !d.ExternalApps.Get() {
				return nil
			}
			return []sidebar.WorktreeExternalApp{
				{ID: "files", Label: worktreeMenuCopy(locale, "ExtFiles"), Icon: icons.FolderOpen()},
				{ID: "editor", Label: worktreeMenuCopy(locale, "ExtEditor"), Icon: icons.AppWindow()},
			}
		},
	}
	opts.OnAction = func(original string, action sidebar.WorktreeMenuActionID) {
		if original != "wt-"+string(worktreeMenuPreset(d.Preset.Peek())) {
			return
		}
		d.Last.Set(worktreeMenuActionFeedback(locale, branch, action))
		switch action {
		case sidebar.WorktreeActionPublishBranch:
			d.HasUpstream.Set(true)
			d.Outcome.Set(worktreeMenuCopy(locale, "OutcomePublished"))
		case sidebar.WorktreeActionCommit:
			d.DirtyFiles.Set(0)
			d.Outcome.Set(worktreeMenuCopy(locale, "OutcomeCommitted"))
		case sidebar.WorktreeActionMergeToBase:
			d.Unmerged.Set(0)
			d.Outcome.Set(worktreeMenuCopy(locale, "OutcomeMerged"))
		case sidebar.WorktreeActionRemove:
			d.Outcome.Set(worktreeMenuCopy(locale, "OutcomeRemoved"))
		default:
			d.Outcome.Set("")
		}
	}
	opts.OnOpenExternal = func(original string, appID string) {
		if original != "wt-"+string(worktreeMenuPreset(d.Preset.Peek())) || !d.ExternalApps.Peek() {
			return
		}
		label := worktreeMenuCopy(locale, "ExtFiles")
		if appID == "editor" {
			label = worktreeMenuCopy(locale, "ExtEditor")
		}
		d.Last.Set(fmt.Sprintf("%s · %s (%s)", worktreeMenuCopy(locale, "ActionOpenExternal"), label, branch))
	}
	return opts
}

func worktreeMenuActionFeedback(locale, branch string, action sidebar.WorktreeMenuActionID) string {
	var key string
	switch action {
	case sidebar.WorktreeActionOpenWorkspace:
		key = "ActionOpenWorkspace"
	case sidebar.WorktreeActionNewSession:
		key = "ActionNewSession"
	case sidebar.WorktreeActionViewDiff:
		key = "ActionViewDiff"
	case sidebar.WorktreeActionOpenTerminal:
		key = "ActionOpenTerminal"
	case sidebar.WorktreeActionCopyPath:
		key = "ActionCopyPath"
	case sidebar.WorktreeActionCommit:
		key = "ActionCommit"
	case sidebar.WorktreeActionMergeToBase:
		key = "ActionMerge"
	case sidebar.WorktreeActionSyncBase:
		key = "ActionSync"
	case sidebar.WorktreeActionPublishBranch:
		key = "ActionPublish"
	case sidebar.WorktreeActionPush:
		key = "ActionPush"
	case sidebar.WorktreeActionPullRequest:
		key = "ActionPR"
	case sidebar.WorktreeActionAskAI:
		key = "ActionAskAI"
	case sidebar.WorktreeActionRenameBranch:
		key = "ActionRename"
	case sidebar.WorktreeActionRemove:
		key = "ActionRemove"
	default:
		return branch
	}
	return fmt.Sprintf("%s · %s", worktreeMenuCopy(locale, key), branch)
}

func renderWorktreeMenu(d *worktreeMenuDemo, compact bool) {
	c := ui.Current()
	locale := c.Locale()
	tok := theme.TokensOf()
	ui.DynamicOn(d.Preset.Get, func(p string) {
		opts := d.menuOptions(locale, worktreeMenuPreset(p))
		detail := func() string { return sidebar.WorktreeMenuHeaderDetail(opts) }
		row := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(480), style.MinHeight(52), style.Padding(8, 12), style.Align(style.Center), style.Gap(12), theme.Style(func(tok *theme.Tokens) style.Attr { return style.Radius(tok.Radius.Panel) }), style.Background(func() style.Color { return tok.Get().Surface.Base }), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(func() style.Color { return tok.Get().Border.Subtle }))
		if compact {
			row.Style(style.MaxWidth(280), style.MinHeight(46), style.Padding(6, 10))
		}
		row.Children(func() {
			ui.Box().Style(style.Width(34), style.Height(34), style.NoShrink(true), theme.Style(func(tok *theme.Tokens) style.Attr { return style.Radius(tok.Radius.Card) }), style.Background(func() style.Color { return tok.Get().Surface.Subtle }), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(func() style.Color { return tok.Get().Border.Subtle }), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				ui.Icon(icons.GitBranch()).Style(style.Width(17), style.Height(17), paintutil.SecondaryText(tok)).AccessHidden(true)
			})
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
				ui.Text(opts.Branch).Style(theme.Style(func(tok *theme.Tokens) style.Attr { return style.Font(tok.Typography.MonoFont) }), paintutil.BodySize(theme.TokensOf()), style.FontWeight(600), paintutil.PrimaryText(tok), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0))
				ui.Text(detail).Style(paintutil.CaptionSize(theme.TokensOf()), paintutil.SecondaryText(tok), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0))
			})
			if compact {
				ui.Icon(icons.Ellipsis()).Style(style.Width(16), style.Height(16), paintutil.MutedText(tok)).AccessHidden(true)
				return
			}
			sidebar.WorktreeActionMenu(&d.Menu, opts, row)
		})
	})
}

func (d *worktreeMenuDemo) source() string {
	key := worktreeMenuCodeKey{
		preset:      worktreeMenuPreset(d.Preset.Get()),
		hasRemote:   d.HasRemote.Get(),
		hasUpstream: d.HasUpstream.Get(),
		dirtyFiles:  d.DirtyFiles.Get(), unmerged: d.Unmerged.Get(),
		locked:   d.Locked.Get(),
		external: d.ExternalApps.Get(),
	}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		branch, baseBranch, syncCmd, ahead, behind, running, primary := d.presetMeta(key.preset, key.unmerged)
		var b strings.Builder
		b.WriteString("// Retain one *menu.ActionMenuState per worktree ID and window.\n")

		b.WriteString("sidebar.WorktreeActionMenu(model.worktreeMenuState(wt.ID), sidebar.WorktreeMenuOptions{\n")
		b.WriteString("    ObjectID:        wt.ID,\n")
		fmt.Fprintf(&b, "    Branch:          prop.Str(%q),\n", branch)
		fmt.Fprintf(&b, "    BaseBranch:      prop.Str(%q),\n", baseBranch)
		if primary {
			b.WriteString("    Primary:         prop.True,\n")
		}
		if ahead > 0 || behind > 0 {
			fmt.Fprintf(&b, "    Ahead: func() int { return %d }, Behind: func() int { return %d },\n", ahead, behind)
		}
		if key.dirtyFiles > 0 {
			fmt.Fprintf(&b, "    DirtyFiles:      func() int { return %d },\n", key.dirtyFiles)
		}
		if key.unmerged > 0 {
			fmt.Fprintf(&b, "    UnmergedCommits: func() int { return %d },\n", key.unmerged)
		}
		if running > 0 {
			fmt.Fprintf(&b, "    RunningSessions: func() int { return %d },\n", running)
		}
		if key.locked {
			b.WriteString("    Locked:          prop.True,\n")
		}
		if syncCmd != "" {
			fmt.Fprintf(&b, "    SyncCommand:     prop.Str(%q),\n", syncCmd)
		}
		fmt.Fprintf(&b, "    HasRemote:       prop.Flag(%t),\n", key.hasRemote)
		fmt.Fprintf(&b, "    HasUpstream:     prop.Flag(%t),\n", key.hasUpstream)
		if key.external {
			b.WriteString("    ExternalApps:    func() []sidebar.WorktreeExternalApp { return externalTargets },\n")
			b.WriteString("    OnOpenExternal:  openExternalTarget,\n")
		}
		b.WriteString("    OnAction:        dispatchWorktreeAction,\n")
		b.WriteString("}, worktreeRow)")
		return b.String()
	})
}

func (s *State) worktreeMenuSections() documentDetail {
	d := &s.WorktreeMenus.Form
	if s.Browser.ModuleStageOnly {
		d = &s.WorktreeMenus.Module
	}
	presets := []struct {
		id  worktreeMenuPreset
		key string
	}{
		{wtPresetClean, "PresetClean"},
		{wtPresetNoUpstream, "PresetNoUpstream"},
		{wtPresetDirty, "PresetDirty"},
		{wtPresetRunning, "PresetRunning"},
		{wtPresetPrimary, "PresetPrimary"},
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: worktreeMenuCopy(s.locale, "UsageTitle"),
			Preview: func(_ float32) {
				c := ui.Current()
				locale := c.Locale()
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceTight)).Children(func() {
					renderWorktreeMenu(d, false)
					ui.Text(worktreeMenuCopy(locale, "Hint")).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.TextAlign(style.Center))
				})
			},
			Settings: func() {
				c := ui.Current()
				locale := c.Locale()
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl)).Children(func() {
					ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).Children(func() {
						ui.Text(worktreeMenuCopy(locale, "ScenarioHeading")).Style(paintutil.CaptionSize(theme.TokensOf()), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(theme.SpaceTight)).Children(func() {
							for _, p := range presets {
								selected := func() bool { return worktreeMenuPreset(d.Preset.Get()) == p.id }
								button.Button(worktreeMenuCopy(locale, p.key), button.Options{
									Style: button.Style{Variant: button.Quiet, Size: button.Small},
								}).Checked(selected).Style(style.BorderWidth(theme.BorderWidthBase), theme.Style(func(tok *theme.Tokens) style.Attr {
									if selected() {
										return style.Of(style.Background(tok.Selection.Surface), style.BorderColor(tok.Selection.Border), style.TextColor(tok.Selection.Text))
									}
									return style.BorderColor(tok.Border.Subtle)
								})).OnClick(func() { d.applyPreset(p.id) })
							}
						})
					})
					checkbox.Checkbox(d.HasRemote, checkbox.Options{Label: prop.Str(worktreeMenuCopy(locale, "OptHasRemote"))})
					checkbox.Checkbox(d.Locked, checkbox.Options{
						Label: prop.Str(worktreeMenuCopy(locale, "OptLocked")),
					}).Disabled(func() bool { return worktreeMenuPreset(d.Preset.Get()) == wtPresetPrimary })
					checkbox.Checkbox(d.ExternalApps, checkbox.Options{Label: prop.Str(worktreeMenuCopy(locale, "OptExternalApps"))})
				})
			},
			Feedback: func() {
				c := ui.Current()
				locale := c.Locale()
				ui.Text(func() string {
					if last := d.Last.Get(); last != "" {
						return galleryText(locale, "menuIntent", map[string]any{"action": last})
					}
					return worktreeMenuCopy(locale, "IdleFeedback")
				}).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
					return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Secondary))
				}), style.LineHeight(1.6)).Role(ui.RoleStatus)
			},
		}},
		BuildCode: d.source,
	}
}

func worktreeMenuCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            797,
		ID:               worktreeMenuID,
		Name:             worktreeMenuCopy("zh-Hans", "Name"),
		ShortName:        worktreeMenuCopy("zh-Hans", "Name"),
		Purpose:          worktreeMenuCopy("zh-Hans", "Purpose"),
		NavigationGroup:  "工作台与场景",
		NavigationModule: "会话动作菜单",
		Category:         "导航与菜单",
		Topic:            "menu", Guide: "menu",
		sourceFile:  "menu_worktree.go",
		Measure:     MeasureReading,
		LivePreview: true,
		frame:       scrollFrame,
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.worktreeMenuSections(), d.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.worktreeMenuSections() },
	}
}
