package workbench

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	b1NewTabMaxWidth      float32 = 480
	b1NewTabCardMinWidth  float32 = 196
	b1NewTabCardHeight    float32 = 112
	b1NewTabIconWellSize  float32 = 32
	b1NewTabTopOpticalPad float32 = 56
)

// b1NewTabAction describes one extensible tab-creation entry rendered on a
// workspace New Tab page. Future tab kinds (such as embedded web pages or
// scratchpads) append entries here without branching in the tab strip.
type b1NewTabAction struct {
	ID          string
	Title       string
	Description string
	Icon        *ui.SVG
	OnLaunch    func()
}

func (s *State) resolveB1TabWorkspaceContext(ctx b1ViewContext) (node, dir, branch string) {
	branch = ctx.branch
	node = ctx.node
	if ctx.worktreeID != "" {
		if m := s.nav.worktreeMeta[ctx.worktreeID]; m != nil && m.path != "" {
			dir = m.path
		}
	}
	if node == "" && ctx.projectID != "" {
		if proj, ok := findProjectRecord(s.projectRecords, ctx.projectID); ok {
			if primary, ok := proj.primaryBinding(); ok && primary.NodeID != "" {
				node = primary.NodeID
				if dir == "" {
					dir = primary.Path
				}
			} else if proj.PinnedNodeID != "" {
				node = proj.PinnedNodeID
			}
		}
	}
	if dir == "" && ctx.projectLabel != "" {
		dir = "~/workspaces/" + ctx.projectLabel
	}
	return node, dir, branch
}

func formatB1ShellTabLabel(branch string, seq int) string {
	base := "Shell"
	if branch != "" {
		base = "Shell · " + branch
	}
	if seq > 1 {
		return fmt.Sprintf("%s #%d", base, seq)
	}
	return base
}

func (s *State) adjustWorktreeActiveShells(wtID string, delta int) {
	if s == nil || wtID == "" || delta == 0 {
		return
	}
	if wt := s.nav.findWorktreeByID(wtID); wt != nil {
		wt.ActiveShells = max(0, wt.ActiveShells+delta)
	}
	if s.nav.worktreeMeta == nil {
		return
	}
	meta := s.nav.worktreeMeta[wtID]
	if meta == nil {
		return
	}
	if delta > 0 {
		for range delta {
			meta.activeShells = append(meta.activeShells, "zsh")
		}
		return
	}
	remove := -delta
	if remove >= len(meta.activeShells) {
		meta.activeShells = nil
		return
	}
	meta.activeShells = meta.activeShells[:len(meta.activeShells)-remove]
}

func (s *State) launchB1ShellTab(locale string, ctx b1ViewContext, tab *b1Tab) {
	if tab == nil {
		return
	}
	node, dir, branch := s.resolveB1TabWorkspaceContext(ctx)
	tab.kind = b1TabShell
	tab.cliViewport = false
	tab.shellWorktreeID = ctx.worktreeID
	tab.shellNode = node
	tab.shellDir = dir
	tab.shellBranch = branch
	tab.label = formatB1ShellTabLabel(branch, tab.localSeq)
	tab.cli = newCLISessionState(locale, "shell", "Shell", "zsh", icons.Terminal(), "", node, dir, branch, "")
	s.adjustWorktreeActiveShells(ctx.worktreeID, +1)
}

func (s *State) discardB1NewTab(ctx b1ViewContext, tab *b1Tab) {
	if tab == nil || tab.kind != b1TabNew {
		return
	}
	bk := s.b1.sessions[tab.ownerSessionID]
	if bk == nil {
		return
	}
	idx := slices.IndexFunc(bk.children, func(t *b1Tab) bool { return t.id == tab.id })
	if idx < 0 {
		return
	}
	tab.close()
	bk.children = slices.Delete(bk.children, idx, idx+1)
	if s.b1.viewActiveTab[ctx.key] == tab.id {
		if bk.anchor != nil {
			s.b1.viewActiveTab[ctx.key] = bk.anchor.id
		} else {
			s.b1.viewActiveTab[ctx.key] = ""
		}
	}
	ownerViewKey := "session:" + bk.sessionID
	if ownerViewKey != ctx.key && s.b1.viewActiveTab[ownerViewKey] == tab.id && bk.anchor != nil {
		s.b1.viewActiveTab[ownerViewKey] = bk.anchor.id
	}
}

func (s *State) launchNewSessionFromB1Tab(locale string, ctx b1ViewContext, tab *b1Tab) {
	s.discardB1NewTab(ctx, tab)
	s.openNewSession(locale, ctx.projectID, ctx.worktreeID)
}

func (s *State) b1NewTabActions(locale string, ctx b1ViewContext, tab *b1Tab) []b1NewTabAction {
	return []b1NewTabAction{
		{
			ID:          "shell",
			Title:       wbText(locale, "Shell 终端", "Shell terminal"),
			Description: wbText(locale, "在当前工作区目录直接运行命令", "Run commands in the current workspace directory"),
			Icon:        icons.Terminal(),
			OnLaunch: func() {
				s.launchB1ShellTab(locale, ctx, tab)
			},
		},
		{
			ID:          "session",
			Title:       wbText(locale, "新建会话", "New session"),
			Description: wbText(locale, "在当前工作区发起新的独立会话", "Start a new session in the current workspace"),
			Icon:        icons.MessageSquarePlus(),
			OnLaunch: func() {
				s.launchNewSessionFromB1Tab(locale, ctx, tab)
			},
		},
	}
}

func (s *State) renderB1NewTabPage(c *ui.Context, locale string, ctx b1ViewContext, tab *b1Tab, reduced bool) {
	tok := theme.TokensOf(c)
	node, _, branch := s.resolveB1TabWorkspaceContext(ctx)
	var contextParts []string
	if node != "" {
		contextParts = append(contextParts, node)
	}
	if ctx.projectLabel != "" {
		contextParts = append(contextParts, ctx.projectLabel)
	}
	if branch != "" {
		contextParts = append(contextParts, branch)
	}
	contextLine := strings.Join(contextParts, " · ")
	actions := s.b1NewTabActions(locale, ctx, tab)

	ui.Column(c.Key("wb-new-tab-page")).Fill().MinWidth(0).MinHeight(0).
		Background(tok.Surface.Canvas).
		AlignItems(ui.Center).Justify(ui.Center).
		Padding(theme.SpacePanel, theme.SpacePanel, b1NewTabTopOpticalPad, theme.SpacePanel).
		Children(func() {
			ui.Column(c.Key("wb-new-tab-inner")).FillWidth().MaxWidth(b1NewTabMaxWidth).MinWidth(0).
				Gap(theme.SpaceSection).Children(func() {
				ui.Column(c.Key("wb-new-tab-heading")).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
					ui.Text(c, wbText(locale, "新标签页", "New tab")).
						FontSize(tok.Typography.Section).FontWeight(600).
						TextColor(tok.Text.Primary).SingleLine()
					if contextLine != "" {
						ui.Text(c, contextLine).
							Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).
							TextColor(tok.Text.Muted).SingleLine().Ellipsis("…").MinWidth(0)
					}
				})

				ui.Row(c.Key("wb-new-tab-actions")).FillWidth().MinWidth(0).
					Wrap().Gap(theme.SpaceControl).AlignItems(ui.Stretch).Children(func() {
					for _, act := range actions {
						captured := act
						cardBtn := button.Button(c.Key("new-tab-act-"+captured.ID), captured.Title, button.Options{
							Style: button.Style{
								Variant:      button.Neutral,
								ReduceMotion: reduced,
							},
							Content: func() {
								ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).AlignItems(ui.Start).Children(func() {
									ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
										well := ui.Box(c).Size(b1NewTabIconWellSize, b1NewTabIconWellSize).
											Radius(tok.Radius.Control).Center().Shrink(0).AccessHidden(true)
										if tok.Mode == theme.AppearanceBlack {
											well.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, tok.Border.Base)
										} else {
											well.Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Hairline)
										}
										well.Children(func() {
											ui.Icon(c, captured.Icon).Size(theme.IconDefault, theme.IconDefault).
												TextColor(tok.Text.Primary).AccessHidden(true)
										})
										ui.Icon(c, icons.ArrowRight()).Size(theme.IconSmall, theme.IconSmall).
											TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
									})
									ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceHairline).Children(func() {
										ui.Text(c, captured.Title).FontSize(tok.Typography.Label).FontWeight(600).
											TextColor(tok.Text.Primary).SingleLine().Ellipsis("…").MinWidth(0)
										ui.Text(c, captured.Description).FontSize(tok.Typography.Caption).
											LineHeight(theme.LineHeightCaption).TextColor(tok.Text.Muted).MinWidth(0)
									})
								})
							},
						}).Grow(1).Basis(b1NewTabCardMinWidth).MinWidth(b1NewTabCardMinWidth).
							Height(b1NewTabCardHeight).AlignItems(ui.Start).Justify(ui.Start).
							Padding(theme.SpaceControl).Radius(tok.Radius.Card).
							Description(captured.Description)
						if captured.OnLaunch != nil {
							cardBtn.OnClick(captured.OnLaunch)
						}
					}
				})
			})
		})
}

func (s *State) renderB1ShellTab(c *ui.Context, locale string, tab *b1Tab, reduced bool) {
	if tab == nil {
		return
	}
	renderCLISessionViewport(c, &tab.cli, locale, reduced)
}
