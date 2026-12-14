package sidebar

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// WorktreeHoverCardOptions configures a slow, read-only worktree intelligence
// hover card presenting four plain-language facts: branch sync against main,
// working tree cleanliness or uncommitted changes, attached sessions and
// active shells, and host node with physical path.
type WorktreeHoverCardOptions struct {
	ID        string
	Scope     *hovercard.Scope
	Placement hovercard.Placement
	Width     float32
	OpenDelay time.Duration
	WarmDelay time.Duration
	// SuppressPreview suppresses hover-card opening and dismisses an open card.
	// It combines with the anchor's effective disabled state and is ignored by
	// [WorktreeHoverCardContent].
	SuppressPreview prop.Bool
	Branch          prop.Text
	SyncSummary     prop.Text
	ChangeSummary   prop.Text
	Clean           prop.Bool
	SessionCount    func() int
	RunningCount    func() int
	ActiveShells    func() []string
	Node            prop.Text
	Path            prop.Text
}

const worktreeHoverDefaultWidth float32 = 352

// WorktreeHoverCard attaches a slow, read-only worktree intelligence card to
// anchor using the shared slow hover timing defaults.
// Key sibling overlays by row ID before building each card. A nil Scope keeps
// the card independent of sibling handoff and shared dismissal.
func WorktreeHoverCard(anchor ui.Element, o WorktreeHoverCardOptions) ui.Reader[ui.Element] {
	width := o.Width
	if width <= 0 {
		width = worktreeHoverDefaultWidth
	}
	return sidebarHoverCard(
		anchor,
		o.ID,
		o.Scope,
		o.Placement,
		width,
		0,
		o.OpenDelay,
		o.WarmDelay,
		nil,
		false,
		o.SuppressPreview,
		func() { WorktreeHoverCardContent(o) },
	)
}

// WorktreeHoverCardContent renders the four-line worktree intelligence card
// body (branch sync, working tree changes, attached sessions and active shells,
// and host node path). It can be embedded in settings previews or custom overlays.
func WorktreeHoverCardContent(o WorktreeHoverCardOptions) ui.Element {
	tokens := theme.TokensOf()
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl)).Children(func() {
		ui.Dynamic(func() {
			tok := *tokens.Get()
			clean := prop.ReadBool(o.Clean)
			branch := prop.ReadText(o.Branch)
			syncSummary := prop.ReadText(o.SyncSummary)
			changeSummary := prop.ReadText(o.ChangeSummary)
			sessionCount := readIntFunc(o.SessionCount)
			runningCount := readIntFunc(o.RunningCount)
			var activeShells []string
			if o.ActiveShells != nil {
				activeShells = o.ActiveShells()
			}
			node := prop.ReadText(o.Node)
			path := prop.ReadText(o.Path)

			stateTagTone := tag.TagWarning
			stateText := i18n.Text("worktreeHoverDirty", nil)
			if clean {
				stateTagTone = tag.TagSuccess
				stateText = i18n.Text("worktreeHoverClean", nil)
			}

			// Header: branch identity and clean/modified pill.
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight), s.Align(s.Center)).Children(func() {
				ui.Icon(icons.GitBranch()).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.NoShrink(true), s.TextColor(tok.Text.Secondary)).AccessHidden(true)
				ui.Text(branch).Style(s.Grow(1), s.MinWidth(0), s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Label), s.FontWeight(600), s.TextColor(tok.Text.Primary), s.SingleLine(true), s.Ellipsis("…")).Selectable()
				tag.Tag(stateText, tag.Options{
					Tone: func() tag.Tone { return stateTagTone },
					Size: tag.TagMicro,
				}).Style(s.Height(18), s.Padding(0, theme.SpaceInline), s.Radius(tok.Radius.Control), s.Justify(s.Center))
			})

			divider.Divider(divider.Options{Decorative: true})

			// Four plain-language worktree intelligence lines.
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
				if syncSummary != "" {
					worktreeHoverRow(tok, icons.GitCommitHorizontal(), i18n.Text("worktreeHoverSyncLabel", nil), func() {
						ui.Text(syncSummary).Style(s.Grow(1), s.MinWidth(0), s.FontSize(tok.Typography.Caption), s.FontFeatures("tnum"), s.TextColor(tok.Text.Primary), s.TextAlign(s.End), s.SingleLine(true), s.Ellipsis("…")).Selectable()
					})
				}

				changeText := changeSummary
				if changeText == "" && clean {
					changeText = i18n.Text("worktreeHoverCleanText", nil)
				}
				if changeText != "" {
					changeIcon := icons.FileDiff()
					if clean {
						changeIcon = icons.Check()
					}
					worktreeHoverRow(tok, changeIcon, i18n.Text("worktreeHoverChangesLabel", nil), func() {
						ui.Text(changeText).Style(s.Grow(1), s.MinWidth(0), s.FontSize(tok.Typography.Caption), s.FontFeatures("tnum"), s.TextColor(tok.Text.Primary), s.TextAlign(s.End), s.SingleLine(true), s.Ellipsis("…")).Selectable()
					})
				}

				var sessionText string
				switch {
				case sessionCount <= 0:
					sessionText = i18n.Text("worktreeHoverSessionsEmpty", nil)
				case runningCount > 0:
					sessionText = i18n.Text("worktreeHoverSessionsRunning", map[string]any{
						"total":   sessionCount,
						"running": runningCount,
					})
				default:
					sessionText = i18n.Text("worktreeHoverSessionsIdle", map[string]any{
						"total": sessionCount,
					})
				}
				worktreeHoverRow(tok, icons.Layers(), i18n.Text("worktreeHoverSessionsLabel", nil), func() {
					ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Wrap(true), s.Justify(s.End), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
						ui.Text(sessionText).Style(s.FontSize(tok.Typography.Caption), s.FontFeatures("tnum"), s.TextColor(tok.Text.Primary), s.SingleLine(true)).Selectable()
						for _, shell := range activeShells {
							profile := strings.TrimSpace(shell)
							if profile == "" {
								continue
							}
							status.SessionRuntimeTag(func() status.SessionRuntimeKind { return status.RuntimeShell }, status.SessionRuntimeOptions{
								Profile: prop.Str(profile),
							})
						}
					})
				})

				if node != "" || path != "" {
					worktreeHoverRow(tok, icons.Server(), i18n.Text("worktreeHoverPathLabel", nil), func() {
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Align(s.End), s.Gap(theme.SpaceHairline)).Children(func() {
							if node != "" {
								ui.Text(node).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(tok.Text.Primary), s.SingleLine(true), s.Ellipsis("…")).Selectable()
							}
							if path != "" {
								ui.Text(path).Style(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Secondary), s.TextAlign(s.End), s.SingleLine(true), s.Ellipsis("…")).Selectable()
							}
						})
					})
				}
			})
		})
	})
	return root
}

func worktreeHoverRow(tok theme.Tokens, icon *ui.SVG, label string, value func()) {
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight), s.Align(s.Start)).Children(func() {
		ui.Row().Style(s.NoShrink(true), s.Gap(theme.SpaceMicro), s.Align(s.Center), s.Padding(1, 0, 0, 0)).Children(func() {
			if icon != nil {
				ui.Icon(icon).Style(s.Width(13), s.Height(13), s.NoShrink(true), s.TextColor(tok.Text.Muted)).AccessHidden(true)
			}
			ui.Text(label).Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted), s.SingleLine(true))
		})
		value()
	})
}
