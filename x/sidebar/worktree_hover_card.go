package sidebar

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
)

// WorktreeHoverCardOptions configures a slow, read-only worktree intelligence
// hover card presenting four plain-language facts: branch sync against main,
// working tree cleanliness or uncommitted changes, attached sessions and
// active shells, and host node with physical path.
type WorktreeHoverCardOptions struct {
	// ID uniquely identifies the hover card within Scope.
	ID string
	// Scope coordinates handoff and single-open exclusion across sibling hover cards; nil keeps this card independent.
	Scope *hovercard.Scope
	// Placement sets the preferred popup placement; zero defaults to hovercard.EndStart.
	Placement hovercard.Placement
	// Width sets the card width in DIP; non-positive values default to 352 DIP.
	Width float32
	// OpenDelay overrides the slow initial hover delay before opening; zero uses the slow default floor.
	OpenDelay time.Duration
	// WarmDelay overrides the handoff delay when another card in Scope is already open; zero uses the warm default.
	WarmDelay time.Duration
	// SuppressPreview suppresses hover-card opening and dismisses an open card.
	// It combines with the anchor's effective disabled state and is ignored by
	// [WorktreeHoverCardContent].
	SuppressPreview prop.Bool
	// Branch is the checked-out Git branch name shown in the card header.
	Branch prop.Text
	// SyncSummary describes branch synchronization relative to the base branch (for example ahead/behind counts).
	SyncSummary prop.Text
	// ChangeSummary overrides the default summary for either value of Clean.
	// Update both together or leave this empty for the localized default.
	ChangeSummary prop.Text
	// Clean reports whether the working tree has no uncommitted modifications.
	Clean prop.Bool
	// SessionCount reports the total number of sessions attached to this worktree.
	SessionCount prop.Int
	// RunningCount reports the number of currently running sessions in this worktree.
	RunningCount prop.Int
	// ActiveShells supplies labels for active interactive shells attached to this worktree.
	ActiveShells func() []string
	// Node is the optional host or server identifier where the worktree lives.
	Node prop.Text
	// Path is the physical filesystem path of the worktree checkout.
	Path prop.Text
}

const worktreeHoverDefaultWidth float32 = 352

// WorktreeHoverCard attaches a slow, read-only worktree intelligence card to
// anchor using the shared slow hover timing defaults.
// Key sibling overlays by row ID before building each card. A nil Scope keeps
// the card independent of sibling handoff and shared dismissal.
func WorktreeHoverCard(anchor ui.Element, o WorktreeHoverCardOptions) ui.Reader[ui.Element] {
	width := uimath.FinitePositiveOr(o.Width, worktreeHoverDefaultWidth)
	var tokens ui.Reader[*theme.Tokens]
	if anchor.Valid() {
		tokens = paintutil.ObserveTheme(anchor)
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
		func() { worktreeHoverCardContent(o, tokens) },
	)
}

// WorktreeHoverCardContent renders the four-line worktree intelligence card
// body (branch sync, working tree changes, attached sessions and active shells,
// and host node path). It can be embedded in settings previews or custom overlays.
func WorktreeHoverCardContent(o WorktreeHoverCardOptions) ui.Element {
	return worktreeHoverCardContent(o, nil)
}

func worktreeHoverCardContent(o WorktreeHoverCardOptions, tokens ui.Reader[*theme.Tokens]) ui.Element {
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl))
	if tokens == nil {
		tokens = paintutil.ObserveTheme(root)
	}
	root.Children(func() {
		ui.Dynamic(func() {
			tok := *tokens.Get()
			clean := prop.ReadBool(o.Clean)
			branch := prop.ReadText(o.Branch)
			syncSummary := prop.ReadText(o.SyncSummary)
			changeSummary := prop.ReadText(o.ChangeSummary)
			sessionCount := prop.ReadInt(o.SessionCount)
			runningCount := prop.ReadInt(o.RunningCount)
			var activeShells []string
			if o.ActiveShells != nil {
				activeShells = o.ActiveShells()
			}
			node := prop.ReadText(o.Node)
			path := prop.ReadText(o.Path)

			stateTagTone := tag.Warning
			stateText := i18n.Text("worktreeHoverDirty", nil)
			if clean {
				stateTagTone = tag.Success
				stateText = i18n.Text("worktreeHoverClean", nil)
			}

			// Header: branch identity and clean/modified pill.
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight), s.Align(s.Center)).Children(func() {
				ui.Icon(icons.GitBranch()).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.NoShrink(true), s.TextColor(tok.Text.Secondary)).AccessHidden(true)
				ui.Text(branch).Style(s.Grow(1), s.MinWidth(0), s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Label), s.FontWeight(600), s.TextColor(tok.Text.Primary), s.SingleLine(true), s.Ellipsis("…")).Selectable()
				tag.Tag(stateText, tag.Options{
					Tone: func() tag.Tone { return stateTagTone },
					Size: tag.Micro,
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
				if changeText == "" {
					if clean {
						changeText = i18n.Text("worktreeHoverCleanText", nil)
					} else {
						changeText = i18n.Text("worktreeHoverDirty", nil)
					}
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
							session.RuntimeTag(func() session.RuntimeKind { return session.RuntimeShell }, session.RuntimeOptions{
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
