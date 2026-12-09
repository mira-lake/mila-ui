package status

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SessionRuntimeKind identifies the host-supplied execution environment of a
// session or terminal tab. Display text uses universal English terminology
// across all locales.
type SessionRuntimeKind string

const (
	// RuntimeAgent identifies an interactive rich-interface agent session.
	RuntimeAgent SessionRuntimeKind = "agent"
	// RuntimeCLI identifies an interactive terminal CLI session.
	RuntimeCLI SessionRuntimeKind = "cli"
	// RuntimeExec identifies a non-interactive headless or background execution run.
	RuntimeExec SessionRuntimeKind = "exec"
	// RuntimeShell identifies an interactive system shell tab whose visible
	// label comes from the host-supplied shell profile (for example "zsh" or "pwsh").
	RuntimeShell SessionRuntimeKind = "shell"
)

// SessionRuntimeOptions configures a compact runtime-kind badge.
// Profile supplies the shell short name when Kind is RuntimeShell and falls
// back to "Shell" when empty. Label optionally replaces the accessible name
// and tooltip. Tint follows the scoped appearance by default.
type SessionRuntimeOptions struct {
	Kind    SessionRuntimeKind
	Profile string
	Label   string
	Tint    theme.Tint
}

// SessionRuntimeText returns the universal English short label for kind and
// optional shell profile. Empty or unrecognized kinds return an empty string.
func SessionRuntimeText(kind SessionRuntimeKind, profile string) string {
	switch kind {
	case RuntimeAgent:
		return "Agent"
	case RuntimeCLI:
		return "CLI"
	case RuntimeExec:
		return "Exec"
	case RuntimeShell:
		if p := strings.TrimSpace(profile); p != "" {
			return p
		}
		return "Shell"
	default:
		return ""
	}
}

func sessionRuntimeTone(tok theme.Tokens, kind SessionRuntimeKind) theme.Tone {
	switch kind {
	case RuntimeAgent:
		return tok.Accent.Blue
	case RuntimeCLI:
		return tok.Accent.Teal
	case RuntimeExec:
		return tok.Accent.Amber
	default:
		return tok.Status.Neutral
	}
}

func styleSessionMicroBadge(box ui.Element, tok theme.Tokens, tone theme.Tone) {
	box.Radius(tok.Radius.Control).Background(tone.Surface).Border(theme.BorderWidthBase, tone.Border)
}

// SessionRuntimeTag renders a uniform 18-DIP compact badge identifying the
// host-supplied session runtime kind. Empty or unrecognized kinds return a zero
// ui.Element with no layout footprint.
func SessionRuntimeTag(c *ui.Context, o SessionRuntimeOptions) ui.Element {
	text := SessionRuntimeText(o.Kind, o.Profile)
	if text == "" {
		return ui.Element{}
	}
	tok := theme.TokensOf(c)
	tone := tok.TintTone(sessionRuntimeTone(tok, o.Kind), o.Tint)
	label := o.Label
	if label == "" {
		label = i18n.Text(c, "sessionRuntimeAccessible", map[string]any{"kind": text})
	}
	el := tag.Tag(c, text, tag.Options{
		Size:  tag.TagMicro,
		Color: tone.Mark,
	}).Height(18).MaxWidth(72).
		Padding(0, theme.SpaceInline).Justify(ui.Center).
		Role(ui.RoleGroup).Label(label).Tooltip(label)
	styleSessionMicroBadge(el, tok, tone)
	return el
}

// SessionWorkerBadgeTone distinguishes active unsettled worker counts from
// cumulative session family totals.
type SessionWorkerBadgeTone string

const (
	// SessionWorkerActive displays the purple active/unsettled worker count.
	SessionWorkerActive SessionWorkerBadgeTone = "active"
	// SessionWorkerFamily displays the neutral cumulative family total.
	SessionWorkerFamily SessionWorkerBadgeTone = "family"
)

// SessionWorkerBadgeOptions configures a compact worker count badge.
// Non-positive counts render a zero ui.Element with no layout footprint.
// Max caps displayed counts above the threshold (default 99, shown as "99+");
// accessible labels always report the exact Count. Label optionally replaces
// the localized accessible name and tooltip. Tint follows the scoped appearance by default.
type SessionWorkerBadgeOptions struct {
	Count int
	Tone  SessionWorkerBadgeTone
	Max   int
	Label string
	Tint  theme.Tint
}

func formatSessionBadgeCount(count, maxVal int) string {
	limit := maxVal
	if limit <= 0 {
		limit = 99
	}
	if count > limit {
		return strconv.Itoa(limit) + "+"
	}
	return strconv.Itoa(count)
}

func renderSessionCountDot(c *ui.Context, dotColor ui.Color) {
	ui.Box(c).Size(6, 6).Shrink(0).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
		box := ui.Rect{X: r.X + (r.W-5)/2, Y: r.Y + (r.H-5)/2, W: 5, H: 5}
		p.Fill(box, dotColor, 2.5)
	})
}

// SessionWorkerBadge renders a dual-tone compact worker count badge.
// SessionWorkerActive (the default) uses a purple mark and active count;
// SessionWorkerFamily uses a neutral network glyph and cumulative family total.
// Counts less than or equal to zero return a zero ui.Element.
func SessionWorkerBadge(c *ui.Context, o SessionWorkerBadgeOptions) ui.Element {
	if o.Count <= 0 {
		return ui.Element{}
	}
	tok := theme.TokensOf(c)
	var glyph *ui.SVG
	tone := tok.Status.Neutral
	labelKey := "sessionWorkersActive"
	if o.Tone == SessionWorkerFamily {
		labelKey = "sessionWorkersFamily"
		glyph = icons.Network()
	} else {
		tone = tok.TintTone(tok.Accent.Purple, o.Tint)
	}
	return renderSessionCountBadge(c, tok, o.Count, o.Max, o.Label, labelKey, tone, glyph)
}

func renderSessionCountBadge(c *ui.Context, tok theme.Tokens, count, maxCount int, label, labelKey string, tone theme.Tone, glyph *ui.SVG) ui.Element {
	if label == "" {
		label = i18n.Text(c, labelKey, map[string]any{"count": count})
	}
	if glyph != nil {
		limit := maxCount
		if limit <= 0 {
			limit = badge.BadgeDefaultMax
		}
		el := badge.Badge(c, badge.Options{
			Count:  count,
			Max:    limit,
			Icon:   glyph,
			Subtle: true,
			Tone:   badge.BadgeNeutral,
			Label:  label,
		}).Role(ui.RoleGroup).Tooltip(label)
		styleSessionMicroBadge(el, tok, tone)
		return el
	}
	display := formatSessionBadgeCount(count, maxCount)
	el := ui.Row(c).MinHeight(18).Shrink(0).Padding(0, theme.SpaceMicro).Gap(theme.SpaceMicro).
		AlignItems(ui.Center).Justify(ui.Center).Role(ui.RoleGroup).Label(label).Tooltip(label)
	styleSessionMicroBadge(el, tok, tone)
	el.Children(func() {
		renderSessionCountDot(c, tone.Mark)
		ui.Text(c, display).FontSize(tok.Typography.Micro).FontWeight(600).TextColor(tone.Text).
			SingleLine().AccessHidden(true)
	})
	return el
}

// SessionRunningBadgeOptions configures a compact blue running-session count
// badge used on collapsed worktree or group rows. Non-positive counts return a
// zero ui.Element with no layout footprint. Tint follows the scoped appearance by default.
type SessionRunningBadgeOptions struct {
	Count int
	Max   int
	Label string
	Tint  theme.Tint
}

// SessionRunningBadge renders an 18-DIP blue running-session count badge.
// Counts less than or equal to zero return a zero ui.Element.
func SessionRunningBadge(c *ui.Context, o SessionRunningBadgeOptions) ui.Element {
	if o.Count <= 0 {
		return ui.Element{}
	}
	tok := theme.TokensOf(c)
	tone := tok.TintTone(tok.Status.Info, o.Tint)
	return renderSessionCountBadge(c, tok, o.Count, o.Max, o.Label, "sessionRunningCount", tone, nil)
}

// SessionShellBadgeOptions configures a compact neutral active-shell count
// badge used on worktree rows when short-lived system shells are running.
// Non-positive counts return a zero ui.Element with no layout footprint.
type SessionShellBadgeOptions struct {
	Count int
	Max   int
	Label string
}

// SessionShellBadge renders an 18-DIP neutral terminal-icon count badge for
// active short-lived shells. Counts less than or equal to zero return a zero
// ui.Element.
func SessionShellBadge(c *ui.Context, o SessionShellBadgeOptions) ui.Element {
	if o.Count <= 0 {
		return ui.Element{}
	}
	tok := theme.TokensOf(c)
	tone := tok.Status.Neutral
	return renderSessionCountBadge(c, tok, o.Count, o.Max, o.Label, "sessionShellCount", tone, icons.Terminal())
}

// SessionWorktreeOptions configures the compact icon-only worktree membership
// badge shown on sessions attached to a standalone Git worktree.
// Branch optionally appears in the localized accessible name and tooltip
// without adding visible text. Label optionally replaces the full accessible
// name and tooltip.
type SessionWorktreeOptions struct {
	Branch string
	Label  string
}

// SessionWorktreeBadge renders an 18-by-18 DIP icon-only micro-badge indicating
// that a session belongs to a standalone worktree.
func SessionWorktreeBadge(c *ui.Context, o SessionWorktreeOptions) ui.Element {
	tok := theme.TokensOf(c)
	tone := tok.Status.Neutral
	label := o.Label
	if label == "" {
		if branch := strings.TrimSpace(o.Branch); branch != "" {
			label = i18n.Text(c, "sessionWorktreeBranch", map[string]any{"branch": branch})
		} else {
			label = i18n.Text(c, "sessionWorktree", nil)
		}
	}
	el := badge.Badge(c, badge.Options{
		Icon:   icons.GitBranch(),
		Subtle: true,
		Tone:   badge.BadgeNeutral,
		Label:  label,
	}).Role(ui.RoleGroup)
	styleSessionMicroBadge(el, tok, tone)
	return el
}
