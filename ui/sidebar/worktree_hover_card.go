package sidebar

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	ID            string
	Scope         *hovercard.Scope
	Placement     hovercard.Placement
	Width         float32
	OpenDelay     time.Duration
	WarmDelay     time.Duration
	Disabled      bool
	DisabledFunc  func() bool
	ReduceMotion  bool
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
func WorktreeHoverCard(anchor ui.Element, o WorktreeHoverCardOptions) ui.Reader[ui.Element] {
	width := o.Width
	if width <= 0 {
		width = worktreeHoverDefaultWidth
	}
	c := ui.Current()
	mountCard := func(nativeDelay time.Duration) ui.Reader[ui.Element] {
		return hovercard.HoverCard(anchor, hovercard.Options{
			ID:        o.ID,
			Scope:     o.Scope,
			Placement: resolveSidebarHoverPlacement(o.Placement),
			Width:     width,
			OpenDelay: resolveSlowOpenDelayFor(nativeDelay, o.OpenDelay),
			WarmDelay: resolveSlowWarmDelayFor(nativeDelay, o.WarmDelay),
			Disabled:  func() bool { return readers.Resolve(o.Disabled, o.DisabledFunc) },
		}, func() {
			WorktreeHoverCardContent(o)
		})
	}
	mountResolved := func() ui.Reader[ui.Element] {
		if o.OpenDelay != 0 && o.WarmDelay != 0 {
			return mountCard(0)
		}
		panelSig := ui.NewSignal(ui.Element{}).OwnedWrite()
		ui.DynamicOn(func() time.Duration {
			return c.Theme().TooltipDelay
		}, func(nativeDelay time.Duration) {
			r := mountCard(nativeDelay)
			panelSig.Set(r.Peek())
			ui.Watch(func() ui.Element { return r.Get() }, func(el, _ ui.Element) {
				panelSig.Set(el)
			})
		})
		return panelSig
	}
	if o.ReduceMotion {
		var out ui.Reader[ui.Element]
		theme.WithReducedMotion(readers.FlagOf(prop.True), func() {
			out = mountResolved()
		}).Style(paintutil.AnchorStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true)
		return out
	}
	return mountResolved()
}

// WorktreeHoverCardContent renders the four-line worktree intelligence card
// body (branch sync, working tree changes, attached sessions and active shells,
// and host node path). It can be embedded in settings previews or custom overlays.
func WorktreeHoverCardContent(o WorktreeHoverCardOptions) ui.Element {
	tokens := theme.TokensOf()
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl)).Children(func() {
		ui.Dynamic(func() {

			tok := *tokens.Get()
			stateTagTone := tag.TagWarning
			stateText := i18n.Text("worktreeHoverDirty", nil)
			if o.Clean {
				stateTagTone = tag.TagSuccess
				stateText = i18n.Text("worktreeHoverClean", nil)
			}

			// Header: branch identity and clean/modified pill.
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight), s.Align(s.Center)).Children(func() {
				ui.Icon(icons.GitBranch()).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.NoShrink(true), s.TextColor(tok.Text.Secondary)).AccessHidden(true)
				ui.Text(o.Branch).Style(s.Grow(1), s.MinWidth(0), s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Label), s.FontWeight(600), s.TextColor(tok.Text.Primary), s.SingleLine(true), s.Ellipsis("…")).Selectable()
				tag.Tag(stateText, tag.Options{
					Tone: func() tag.Tone { return stateTagTone },
					Size: tag.TagMicro,
				}).Style(s.Height(18), s.Padding(0, theme.SpaceInline), s.Radius(tok.Radius.Control), s.Justify(s.Center))
			})

			divider.Divider(divider.Options{Decorative: true})

			// Four plain-language worktree intelligence lines.
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
				// 1. Branch sync status.
				if o.SyncSummary != "" {
					worktreeHoverRow(tok, icons.GitCommitHorizontal(), i18n.Text("worktreeHoverSyncLabel", nil), func() {
						ui.Text(o.SyncSummary).Style(s.Grow(1), s.MinWidth(0), s.FontSize(tok.Typography.Caption), s.FontFeatures("tnum"), s.TextColor(tok.Text.Primary), s.TextAlign(s.End), s.SingleLine(true), s.Ellipsis("…")).Selectable()
					})
				}

				// 2. Working tree cleanliness or uncommitted change summary.
				changeText := o.ChangeSummary
				if changeText == "" && o.Clean {
					changeText = i18n.Text("worktreeHoverCleanText", nil)
				}
				if changeText != "" {
					changeIcon := icons.FileDiff()
					if o.Clean {
						changeIcon = icons.Check()
					}
					worktreeHoverRow(tok, changeIcon, i18n.Text("worktreeHoverChangesLabel", nil), func() {
						ui.Text(changeText).Style(s.Grow(1), s.MinWidth(0), s.FontSize(tok.Typography.Caption), s.FontFeatures("tnum"), s.TextColor(tok.Text.Primary), s.TextAlign(s.End), s.SingleLine(true), s.Ellipsis("…")).Selectable()
					})
				}

				// 3. Attached sessions and any active short-lived shells.
				var sessionText string
				switch {
				case o.SessionCount <= 0:
					sessionText = i18n.Text("worktreeHoverSessionsEmpty", nil)
				case o.RunningCount > 0:
					sessionText = i18n.Text("worktreeHoverSessionsRunning", map[string]any{
						"total":   o.SessionCount,
						"running": o.RunningCount,
					})
				default:
					sessionText = i18n.Text("worktreeHoverSessionsIdle", map[string]any{
						"total": o.SessionCount,
					})
				}
				worktreeHoverRow(tok, icons.Layers(), i18n.Text("worktreeHoverSessionsLabel", nil), func() {
					ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Wrap(true), s.Justify(s.End), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
						ui.Text(sessionText).Style(s.FontSize(tok.Typography.Caption), s.FontFeatures("tnum"), s.TextColor(tok.Text.Primary), s.SingleLine(true)).Selectable()
						for _, shell := range o.ActiveShells {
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

				// 4. Node identity and physical filesystem path.
				if o.Node != "" || o.Path != "" {
					worktreeHoverRow(tok, icons.Server(), i18n.Text("worktreeHoverPathLabel", nil), func() {
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Align(s.End), s.Gap(theme.SpaceHairline)).Children(func() {
							if o.Node != "" {
								ui.Text(o.Node).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(tok.Text.Primary), s.SingleLine(true), s.Ellipsis("…")).Selectable()
							}
							if o.Path != "" {
								ui.Text(o.Path).Style(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Secondary), s.TextAlign(s.End), s.SingleLine(true), s.Ellipsis("…")).Selectable()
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
