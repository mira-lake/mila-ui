package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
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
	Preset                                       *ui.Signal[worktreeMenuPreset]
	HasRemote, HasUpstream, Locked, ExternalApps *ui.Signal[bool]
	DirtyFiles, Unmerged                         *ui.Signal[int]
	Menu                                         menu.ActionMenuState
	Last, Outcome                                *ui.Signal[string]
	code                                         exampleCodeCache[worktreeMenuCodeKey]
}

type worktreeMenuFamily struct{ Form, Module, Preview worktreeMenuDemo }

func newWorktreeMenuDemo() worktreeMenuDemo {
	return worktreeMenuDemo{
		Preset: ui.NewSignal(wtPresetClean), HasRemote: ui.NewSignal(true), HasUpstream: ui.NewSignal(true),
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
	d.Preset.Set(p)
	d.HasUpstream.Set(p != wtPresetNoUpstream)
	d.DirtyFiles.Set(dirty)
	d.Unmerged.Set(unmerged)
}

func (d *worktreeMenuDemo) menuOptions(locale string) sidebar.WorktreeMenuOptions {
	opts := sidebar.WorktreeMenuOptions{
		ObjectID:        "wt-" + string(d.Preset.Get()),
		Branch:          "feat/session-nav",
		BaseBranch:      "main",
		Primary:         d.Preset.Get() == wtPresetPrimary,
		Ahead:           d.Unmerged.Get(),
		Behind:          1,
		DirtyFiles:      d.DirtyFiles.Get(),
		UnmergedCommits: d.Unmerged.Get(),

		Locked:      d.Locked.Get(),
		HasRemote:   d.HasRemote.Get(),
		HasUpstream: d.HasUpstream.Get(),
		Outcome:     d.Outcome.Get(),
	}
	switch d.Preset.Get() {
	case wtPresetNoUpstream:
		opts.Branch = "feat/git-menu"
		opts.Behind = 0
	case wtPresetDirty:
		opts.Branch = "feat/routing-pass"
		opts.Behind = 2
	case wtPresetRunning:
		opts.RunningSessions = 2
		opts.Branch = "feat/batch-01"
		opts.Behind = 0
	case wtPresetPrimary:
		opts.Branch = "main"
		opts.BaseBranch = "origin/main"
		opts.Ahead = 1
		opts.Behind = 0
		opts.SyncCommand = "git pull"
	}
	if d.ExternalApps.Get() {
		opts.ExternalApps = []sidebar.WorktreeExternalApp{
			{ID: "files", Label: worktreeMenuCopy(locale, "ExtFiles"), Icon: icons.FolderOpen()},
			{ID: "editor", Label: worktreeMenuCopy(locale, "ExtEditor"), Icon: icons.AppWindow()},
		}
	}
	opts.OnAction = func(original string, action sidebar.WorktreeMenuActionID) {
		if original != "wt-"+string(d.Preset.Peek()) {
			return
		}
		d.Last.Set(worktreeMenuActionFeedback(locale, opts.Branch, action))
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
		if original != "wt-"+string(d.Preset.Peek()) || !d.ExternalApps.Peek() {
			return
		}
		label := worktreeMenuCopy(locale, "ExtFiles")
		if appID == "editor" {
			label = worktreeMenuCopy(locale, "ExtEditor")
		}
		d.Last.Set(fmt.Sprintf("%s · %s (%s)", worktreeMenuCopy(locale, "ActionOpenExternal"), label, opts.Branch))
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
	opts := ui.NewMemoFunc(func() sidebar.WorktreeMenuOptions { return d.menuOptions(locale) }, nil)
	tok := theme.TokensOf()
	detail := func() string { return sidebar.WorktreeMenuHeaderDetail(opts.Get()) }
	row := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(480), style.MinHeight(52), style.Padding(8, 12), style.Align(style.Center), style.Gap(12), theme.Style(func(tok *theme.Tokens) style.Attr { return style.Radius(tok.Radius.Panel) }), style.Background(func() style.Color { return tok.Get().Surface.Base }), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(func() style.Color { return tok.Get().Border.Subtle }))
	if compact {
		row.Style(style.MaxWidth(280), style.MinHeight(46), style.Padding(6, 10))
	}
	row.Children(func() {
		ui.Box().Style(style.Width(34), style.Height(34), style.NoShrink(true), theme.Style(func(tok *theme.Tokens) style.Attr { return style.Radius(tok.Radius.Card) }), style.Background(func() style.Color { return tok.Get().Surface.Subtle }), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(func() style.Color { return tok.Get().Border.Subtle }), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			ui.Icon(icons.GitBranch()).Style(style.Width(17), style.Height(17), style.TextColor(func() style.Color { return tok.Get().Text.Secondary })).AccessHidden(true)
		})
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
			ui.Text(func() string { return opts.Get().Branch }).Style(theme.Style(func(tok *theme.Tokens) style.Attr { return style.Font(tok.Typography.MonoFont) }), theme.Style(func(tok *theme.Tokens) style.Attr { return style.FontSize(tok.Typography.Body) }), style.FontWeight(600), style.TextColor(func() style.Color { return tok.Get().Text.Primary }), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0))
			ui.Text(detail).Style(theme.Style(func(tok *theme.Tokens) style.Attr { return style.FontSize(tok.Typography.Caption) }), style.TextColor(func() style.Color { return tok.Get().Text.Secondary }), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0))
		})
		if compact {
			ui.Icon(icons.Ellipsis()).Style(style.Width(16), style.Height(16), style.TextColor(func() style.Color { return tok.Get().Text.Muted })).AccessHidden(true)
			return
		}
		sidebar.WorktreeActionMenuFunc(&d.Menu, opts.Get, row)
	})
}

func (d *worktreeMenuDemo) source() string {
	key := worktreeMenuCodeKey{
		preset:      d.Preset.Get(),
		hasRemote:   d.HasRemote.Get(),
		hasUpstream: d.HasUpstream.Get(),
		dirtyFiles:  d.DirtyFiles.Get(), unmerged: d.Unmerged.Get(),
		locked:   d.Locked.Get(),
		external: d.ExternalApps.Get(),
	}
	return d.code.get(key, func() string {
		opts := d.menuOptions("en")
		var b strings.Builder
		b.WriteString("// Retain one *menu.ActionMenuState per worktree ID and window.\n")

		b.WriteString("sidebar.WorktreeActionMenu(model.worktreeMenuState(wt.ID), sidebar.WorktreeMenuOptions{\n")
		b.WriteString("    ObjectID:        wt.ID,\n")
		fmt.Fprintf(&b, "    Branch:          %q,\n", opts.Branch)
		fmt.Fprintf(&b, "    BaseBranch:      %q,\n", opts.BaseBranch)
		if opts.Primary {
			b.WriteString("    Primary:         true,\n")
		}
		if opts.Ahead > 0 || opts.Behind > 0 {
			fmt.Fprintf(&b, "    Ahead: %d, Behind: %d,\n", opts.Ahead, opts.Behind)
		}
		if opts.DirtyFiles > 0 {
			fmt.Fprintf(&b, "    DirtyFiles:      %d,\n", opts.DirtyFiles)
		}
		if opts.UnmergedCommits > 0 {
			fmt.Fprintf(&b, "    UnmergedCommits: %d,\n", opts.UnmergedCommits)
		}
		if opts.RunningSessions > 0 {
			fmt.Fprintf(&b, "    RunningSessions: %d,\n", opts.RunningSessions)
		}
		if opts.Locked {
			b.WriteString("    Locked:          true,\n")
		}
		if opts.SyncCommand != "" {
			fmt.Fprintf(&b, "    SyncCommand:     %q,\n", opts.SyncCommand)
		}
		fmt.Fprintf(&b, "    HasRemote:       %t,\n", opts.HasRemote)
		fmt.Fprintf(&b, "    HasUpstream:     %t,\n", opts.HasUpstream)
		if d.ExternalApps.Get() {
			b.WriteString("    ExternalApps:    externalTargets,\n")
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
					ui.Text(worktreeMenuCopy(locale, "Hint")).Style(theme.Style(func(tok *theme.Tokens) style.Attr { return style.FontSize(tok.Typography.Caption) }), style.TextColor(style.Palette.TextMuted), style.TextAlign(style.Center))
				})
			},
			Settings: func() {
				c := ui.Current()
				locale := c.Locale()
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl)).Children(func() {
					ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).Children(func() {
						ui.Text(worktreeMenuCopy(locale, "ScenarioHeading")).Style(theme.Style(func(tok *theme.Tokens) style.Attr { return style.FontSize(tok.Typography.Caption) }), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(theme.SpaceTight)).Children(func() {
							for _, p := range presets {
								selected := func() bool { return d.Preset.Get() == p.id }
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
					checkbox.Checkbox(d.HasRemote, checkbox.Options{Label: worktreeMenuCopy(locale, "OptHasRemote")})
					checkbox.Checkbox(d.Locked, checkbox.Options{
						Label:        worktreeMenuCopy(locale, "OptLocked"),
						DisabledFunc: func() bool { return d.Preset.Get() == wtPresetPrimary },
					})
					checkbox.Checkbox(d.ExternalApps, checkbox.Options{Label: worktreeMenuCopy(locale, "OptExternalApps")})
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
