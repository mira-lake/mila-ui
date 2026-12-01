package gallery

import (
	"fmt"
	"strings"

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
	preset      worktreeMenuPreset
	hasRemote   bool
	hasUpstream bool
	dirtyFiles  int
	locked      bool
	external    bool
}

type worktreeMenuDemo struct {
	Preset       worktreeMenuPreset
	HasRemote    bool
	HasUpstream  bool
	DirtyFiles   int
	Unmerged     int
	Running      int
	Locked       bool
	ExternalApps bool
	Menu         menu.ActionMenuState
	Last         string
	Outcome      string
	code         exampleCodeCache[worktreeMenuCodeKey]
}

type worktreeMenuFamily struct{ Form, Module, Preview worktreeMenuDemo }

func newWorktreeMenuDemo() worktreeMenuDemo {
	d := worktreeMenuDemo{ExternalApps: true}
	d.applyPreset(wtPresetClean)
	return d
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
	d.Preset = p
	d.Menu = menu.ActionMenuState{}
	d.Outcome = ""
	d.Locked = false
	d.HasRemote = true
	switch p {
	case wtPresetNoUpstream:
		d.HasUpstream = false
		d.DirtyFiles = 0
		d.Unmerged = 2
		d.Running = 0
	case wtPresetDirty:
		d.HasUpstream = true
		d.DirtyFiles = 3
		d.Unmerged = 1
		d.Running = 0
	case wtPresetRunning:
		d.HasUpstream = true
		d.DirtyFiles = 0
		d.Unmerged = 1
		d.Running = 2
	case wtPresetPrimary:
		d.HasUpstream = true
		d.DirtyFiles = 0
		d.Unmerged = 0
		d.Running = 0
	default:
		d.Preset = wtPresetClean
		d.HasUpstream = true
		d.DirtyFiles = 0
		d.Unmerged = 0
		d.Running = 0
	}
}

func (d *worktreeMenuDemo) menuOptions(locale string) sidebar.WorktreeMenuOptions {
	opts := sidebar.WorktreeMenuOptions{

		ObjectID:        "wt-" + string(d.Preset),
		Branch:          "feat/session-nav",
		BaseBranch:      "main",
		Primary:         d.Preset == wtPresetPrimary,
		Ahead:           d.Unmerged,
		Behind:          1,
		DirtyFiles:      d.DirtyFiles,
		UnmergedCommits: d.Unmerged,
		RunningSessions: d.Running,
		Locked:          d.Locked,
		HasRemote:       d.HasRemote,
		HasUpstream:     d.HasUpstream,
		Outcome:         d.Outcome,
	}
	switch d.Preset {
	case wtPresetNoUpstream:
		opts.Branch = "feat/git-menu"
		opts.Behind = 0
	case wtPresetDirty:
		opts.Branch = "feat/routing-pass"
		opts.Behind = 2
	case wtPresetRunning:
		opts.Branch = "feat/batch-01"
		opts.Behind = 0
	case wtPresetPrimary:
		opts.Branch = "main"
		opts.BaseBranch = "origin/main"
		opts.Ahead = 1
		opts.Behind = 0
		opts.SyncCommand = "git pull"
	}
	if d.ExternalApps {
		opts.ExternalApps = []sidebar.WorktreeExternalApp{
			{ID: "files", Label: worktreeMenuCopy(locale, "ExtFiles"), Icon: icons.FolderOpen()},
			{ID: "editor", Label: worktreeMenuCopy(locale, "ExtEditor"), Icon: icons.AppWindow()},
		}
	}
	opts.OnAction = func(_ string, action sidebar.WorktreeMenuActionID) {
		d.Last = worktreeMenuActionFeedback(locale, opts.Branch, action)
		switch action {
		case sidebar.WorktreeActionPublishBranch:
			d.HasUpstream = true
			d.Outcome = worktreeMenuCopy(locale, "OutcomePublished")
		case sidebar.WorktreeActionCommit:
			d.DirtyFiles = 0
			d.Outcome = worktreeMenuCopy(locale, "OutcomeCommitted")
		case sidebar.WorktreeActionMergeToBase:
			d.Unmerged = 0
			d.Outcome = worktreeMenuCopy(locale, "OutcomeMerged")
		case sidebar.WorktreeActionRemove:
			d.Outcome = worktreeMenuCopy(locale, "OutcomeRemoved")
		default:
			d.Outcome = ""
		}
	}
	opts.OnOpenExternal = func(_ string, appID string) {
		label := worktreeMenuCopy(locale, "ExtFiles")
		if appID == "editor" {
			label = worktreeMenuCopy(locale, "ExtEditor")
		}
		d.Last = fmt.Sprintf("%s · %s (%s)", worktreeMenuCopy(locale, "ActionOpenExternal"), label, opts.Branch)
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

func renderWorktreeMenu(c *ui.Context, d *worktreeMenuDemo, compact bool) {
	locale := c.Locale()
	opts := d.menuOptions(locale)
	tok := theme.TokensFor(c.Theme())
	detail := sidebar.WorktreeMenuHeaderDetail(c, opts)

	row := ui.Row(c).FillWidth().MinWidth(0).MaxWidth(480).MinHeight(52).
		Padding(8, 12).AlignItems(ui.Center).Gap(12).
		Radius(theme.TokensOf(c).Radius.Panel).Background(tok.Surface.Base).
		Border(theme.BorderWidthBase, tok.Border.Subtle)
	if compact {
		row.MaxWidth(280).MinHeight(46).Padding(6, 10)
	}
	row.Children(func() {
		ui.Box(c).Size(34, 34).Shrink(0).Radius(theme.TokensOf(c).Radius.Card).Background(tok.Surface.Subtle).
			Border(theme.BorderWidthBase, tok.Border.Subtle).Center().Children(func() {
			ui.Icon(c, icons.GitBranch()).Size(17, 17).TextColor(tok.Text.Secondary).AccessHidden(true)
		})
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, opts.Branch).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(600).
				TextColor(tok.Text.Primary).SingleLine().Ellipsis("…").MinWidth(0)
			ui.Text(c, detail).FontSize(theme.TokensOf(c).Typography.Caption).
				TextColor(tok.Text.Secondary).SingleLine().Ellipsis("…").MinWidth(0)
		})
		if compact {
			ui.Icon(c, icons.Ellipsis()).Size(16, 16).TextColor(tok.Text.Muted).AccessHidden(true)
			return
		}
		sidebar.WorktreeActionMenu(c, &d.Menu, opts, row)
	})
}

func (d *worktreeMenuDemo) source() string {
	key := worktreeMenuCodeKey{
		preset:      d.Preset,
		hasRemote:   d.HasRemote,
		hasUpstream: d.HasUpstream,
		dirtyFiles:  d.DirtyFiles,
		locked:      d.Locked,
		external:    d.ExternalApps,
	}
	return d.code.get(key, func() string {
		opts := d.menuOptions("en")
		var b strings.Builder
		b.WriteString("// Retain one *menu.ActionMenuState per worktree ID and window.\n")
		b.WriteString("c.Key(wt.ID)\n")
		fmt.Fprintf(&b, "sidebar.WorktreeActionMenu(c, model.worktreeMenuState(wt.ID), sidebar.WorktreeMenuOptions{\n")
		fmt.Fprintf(&b, "    ObjectID:        %q,\n", opts.ObjectID)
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
		if d.ExternalApps {
			b.WriteString("    ExternalApps:    externalTargets,\n")
			b.WriteString("    OnOpenExternal:  openExternalTarget,\n")
		}
		b.WriteString("    OnAction:        dispatchWorktreeAction,\n")
		b.WriteString("}, worktreeRow)")
		return b.String()
	})
}

func (s *State) worktreeMenuSections() []documentSection {
	d := &s.WorktreeMenus.Form
	if s.Browser.ModuleStageOnly {
		d = &s.WorktreeMenus.Module
	}
	return []documentSection{
		{ID: "usage", Title: worktreeMenuCopy(s.locale, "UsageTitle"), Body: func(c *ui.Context, width float32) {
			locale := c.Locale()
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, worktreeMenuCopy(locale, "Description")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6).
					TextColor(theme.TokensFor(c.Theme()).Text.Secondary)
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
			s.documentExample(c, documentExampleOptions{
				ID:    worktreeMenuID,
				Label: worktreeMenuCopy(locale, "UsageTitle"),
				Code:  d.source(),
				Preview: func() {
					ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
						renderWorktreeMenu(c, d, false)
						ui.Text(c, worktreeMenuCopy(locale, "Hint")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).TextAlign(ui.Center)
					})
				},
				Settings: func() {
					ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Children(func() {
						ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
							ui.Text(c, worktreeMenuCopy(locale, "ScenarioHeading")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(c.Theme().TextMuted)
							ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceTight).Children(func() {
								for _, p := range presets {
									presetID := p.id
									c.Key("wt-preset-" + string(presetID))
									variant := button.Neutral
									if d.Preset == presetID {
										variant = button.Primary
									}
									button.Button(c, worktreeMenuCopy(locale, p.key), button.Options{
										Style: button.Style{Variant: variant, Size: button.Small},
									}).OnClick(func() { d.applyPreset(presetID) })
								}
							})
						})
						c.Key("wt-opt-remote")
						checkbox.Checkbox(c, &d.HasRemote, checkbox.Options{Label: worktreeMenuCopy(locale, "OptHasRemote")})
						c.Key("wt-opt-locked")
						checkbox.Checkbox(c, &d.Locked, checkbox.Options{
							Label:    worktreeMenuCopy(locale, "OptLocked"),
							Disabled: d.Preset == wtPresetPrimary,
						})
						c.Key("wt-opt-ext")
						checkbox.Checkbox(c, &d.ExternalApps, checkbox.Options{Label: worktreeMenuCopy(locale, "OptExternalApps")})
					})
				},
				Feedback: func() {
					text := worktreeMenuCopy(locale, "IdleFeedback")
					if d.Last != "" {
						text = galleryText(locale, "menuIntent", map[string]any{"action": d.Last})
					}
					ui.Text(c, text).FontSize(theme.TokensOf(c).Typography.Caption).LineHeight(1.6).
						TextColor(theme.TokensFor(c.Theme()).Text.Secondary).Role(ui.RoleStatus)
				},
			})
		}},
		{ID: "contract", Title: menuCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, worktreeMenuCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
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
		Topic:            "menu",
		sourceFile:       "menu_worktree.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.worktreeMenuSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.worktreeMenuSections() },
	}
}
