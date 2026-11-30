package sidebar

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// WorktreeHoverCardOptions configures a slow, read-only worktree intelligence
// hover card presenting four plain-language facts: branch sync against main,
// working tree cleanliness or uncommitted changes, attached sessions and
// active shells, and host node with physical path.
type WorktreeHoverCardOptions struct {
	ID            string
	Scope         *hovercard.Scope
	Placement     HoverPlacement
	Width         float32
	OpenDelay     time.Duration
	WarmDelay     time.Duration
	Disabled      bool
	ReduceMotion  bool
	Appearance    *theme.Appearance
	Branch        string
	SyncSummary   string
	ChangeSummary string
	Clean         bool
	SessionCount  int
	RunningCount  int
	ActiveShells  []string
	Node          string
	Path          string
}

const worktreeHoverDefaultWidth float32 = 352

// WorktreeHoverCard attaches a slow, read-only worktree intelligence card to
// anchor using the shared slow hover timing defaults.
// Key sibling overlays by row ID before building each card. A nil Scope keeps
// the card independent of sibling handoff and shared dismissal.
func WorktreeHoverCard(c *ui.Context, anchor ui.Element, o WorktreeHoverCardOptions) ui.Element {
	width := o.Width
	if width <= 0 {
		width = worktreeHoverDefaultWidth
	}
	return hovercard.HoverCard(c, anchor, hovercard.Options{
		ID:           o.ID,
		Scope:        o.Scope,
		Placement:    o.Placement.toHoverCard(),
		Width:        width,
		OpenDelay:    resolveSlowOpenDelay(o.OpenDelay),
		WarmDelay:    resolveSlowWarmDelay(o.WarmDelay),
		Disabled:     o.Disabled,
		ReduceMotion: o.ReduceMotion,
		Appearance:   o.Appearance,
	}, func() {
		WorktreeHoverCardContent(c, o)
	})
}

// WorktreeHoverCardContent renders the four-line worktree intelligence card
// body (branch sync, working tree changes, attached sessions and active shells,
// and host node path). It can be embedded in settings previews or custom overlays.
func WorktreeHoverCardContent(c *ui.Context, o WorktreeHoverCardOptions) ui.Element {
	tok := theme.TokensOf(c)
	stateTone := tok.Status.Warning
	stateText := i18n.Text(c, "worktreeHoverDirty", nil)
	if o.Clean {
		stateTone = tok.Status.Success
		stateText = i18n.Text(c, "worktreeHoverClean", nil)
	}

	return ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Children(func() {
		// Header: branch identity and clean/modified pill.
		ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, icons.GitBranch()).Size(theme.IconDefault, theme.IconDefault).Shrink(0).TextColor(tok.Text.Secondary).AccessHidden(true)
			ui.Text(c, o.Branch).Grow(1).MinWidth(0).
				Font(tok.Typography.MonoFont).FontSize(tok.Typography.Label).FontWeight(600).
				TextColor(tok.Text.Primary).SingleLine().Ellipsis("…").Selectable()
			ui.Row(c).Height(18).Shrink(0).Padding(0, theme.SpaceInline).
				Radius(tok.Radius.Control).Background(stateTone.Surface).
				Border(theme.BorderWidthBase, stateTone.Border).
				AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Text(c, stateText).FontSize(tok.Typography.Micro).FontWeight(500).TextColor(stateTone.Text).SingleLine()
			})
		})

		ui.Box(c).FillWidth().Height(theme.BorderWidthBase).Background(tok.Border.Subtle)

		// Four plain-language worktree intelligence lines.
		ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
			// 1. Branch sync status.
			if o.SyncSummary != "" {
				worktreeHoverRow(c, tok, icons.GitCommitHorizontal(), i18n.Text(c, "worktreeHoverSyncLabel", nil), func() {
					ui.Text(c, o.SyncSummary).Grow(1).MinWidth(0).
						FontSize(tok.Typography.Caption).FontFeatures("tnum").
						TextColor(tok.Text.Primary).TextAlign(ui.End).SingleLine().Ellipsis("…").Selectable()
				})
			}

			// 2. Working tree cleanliness or uncommitted change summary.
			changeText := o.ChangeSummary
			if changeText == "" && o.Clean {
				changeText = i18n.Text(c, "worktreeHoverCleanText", nil)
			}
			if changeText != "" {
				changeIcon := icons.FileDiff()
				if o.Clean {
					changeIcon = icons.Check()
				}
				worktreeHoverRow(c, tok, changeIcon, i18n.Text(c, "worktreeHoverChangesLabel", nil), func() {
					ui.Text(c, changeText).Grow(1).MinWidth(0).
						FontSize(tok.Typography.Caption).FontFeatures("tnum").
						TextColor(tok.Text.Primary).TextAlign(ui.End).SingleLine().Ellipsis("…").Selectable()
				})
			}

			// 3. Attached sessions and any active short-lived shells.
			var sessionText string
			switch {
			case o.SessionCount <= 0:
				sessionText = i18n.Text(c, "worktreeHoverSessionsEmpty", nil)
			case o.RunningCount > 0:
				sessionText = i18n.Text(c, "worktreeHoverSessionsRunning", map[string]any{
					"total":   o.SessionCount,
					"running": o.RunningCount,
				})
			default:
				sessionText = i18n.Text(c, "worktreeHoverSessionsIdle", map[string]any{
					"total": o.SessionCount,
				})
			}
			worktreeHoverRow(c, tok, icons.Layers(), i18n.Text(c, "worktreeHoverSessionsLabel", nil), func() {
				ui.Row(c).Grow(1).MinWidth(0).Wrap().Justify(ui.End).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
					ui.Text(c, sessionText).FontSize(tok.Typography.Caption).FontFeatures("tnum").
						TextColor(tok.Text.Primary).SingleLine().Selectable()
					for i, shell := range o.ActiveShells {
						profile := strings.TrimSpace(shell)
						if profile == "" {
							continue
						}
						c.Key(hoverIndexedKey{"shell", profile, i})
						status.SessionRuntimeTag(c, status.SessionRuntimeOptions{
							Kind:    status.RuntimeShell,
							Profile: profile,
						})
					}
				})
			})

			// 4. Node identity and physical filesystem path.
			if o.Node != "" || o.Path != "" {
				worktreeHoverRow(c, tok, icons.Server(), i18n.Text(c, "worktreeHoverPathLabel", nil), func() {
					ui.Column(c).Grow(1).MinWidth(0).AlignItems(ui.End).Gap(theme.SpaceHairline).Children(func() {
						if o.Node != "" {
							ui.Text(c, o.Node).FontSize(tok.Typography.Caption).FontWeight(500).
								TextColor(tok.Text.Primary).SingleLine().Ellipsis("…").Selectable()
						}
						if o.Path != "" {
							ui.Text(c, o.Path).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).
								TextColor(tok.Text.Secondary).TextAlign(ui.End).SingleLine().Ellipsis("…").Selectable()
						}
					})
				})
			}
		})
	})
}

func worktreeHoverRow(c *ui.Context, tok theme.Tokens, icon *ui.SVG, label string, value func()) {
	ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).AlignItems(ui.Start).Children(func() {
		ui.Row(c).Shrink(0).Gap(theme.SpaceMicro).AlignItems(ui.Center).Padding(1, 0, 0, 0).Children(func() {
			if icon != nil {
				ui.Icon(c, icon).Size(13, 13).Shrink(0).TextColor(tok.Text.Muted).AccessHidden(true)
			}
			ui.Text(c, label).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine()
		})
		value()
	})
}
