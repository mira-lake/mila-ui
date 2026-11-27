package status

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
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
// and tooltip. TintIntensity scales semantic color saturation from neutral
// monochrome toward full accent color in (0, 1] (zero keeps full saturation);
// Monochrome forces 0% neutral monochrome styling.
type SessionRuntimeOptions struct {
	Kind          SessionRuntimeKind
	Profile       string
	Label         string
	TintIntensity float32
	Monochrome    bool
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

func sessionBadgeTone(tok theme.Tokens, base theme.Tone, intensity float32, monochrome bool) theme.Tone {
	neutral := tok.Status.Neutral
	if monochrome {
		return neutral
	}
	if intensity <= 0 || intensity >= 1 {
		return base
	}
	return theme.Tone{
		Surface: neutral.Surface.Mix(base.Surface, intensity),
		Border:  neutral.Border.Mix(base.Border, intensity),
		Text:    neutral.Text.Mix(base.Text, intensity),
		Mark:    neutral.Mark.Mix(base.Mark, intensity),
	}
}

func styleSessionMicroBadge(box ui.Element, tone theme.Tone) {
	box.Radius(theme.RadiusControl).Background(tone.Surface).Border(theme.BorderWidthBase, tone.Border)
}

// SessionRuntimeTag renders a uniform 18-DIP compact badge identifying the
// host-supplied session runtime kind. Empty or unrecognized kinds return a zero
// ui.Element with no layout footprint.
func SessionRuntimeTag(c *ui.Context, o SessionRuntimeOptions) ui.Element {
	text := SessionRuntimeText(o.Kind, o.Profile)
	if text == "" {
		return ui.Element{}
	}
	tok := theme.TokensFor(c.Theme())
	tone := sessionBadgeTone(tok, sessionRuntimeTone(tok, o.Kind), o.TintIntensity, o.Monochrome)
	label := o.Label
	if label == "" {
		label = i18n.Text(c, "sessionRuntimeAccessible", map[string]any{"kind": text})
	}
	tag := ui.Row(c).Height(18).Shrink(0).MinWidth(0).MaxWidth(72).
		Padding(0, theme.SpaceInline).AlignItems(ui.Center).Justify(ui.Center).
		Role(ui.RoleGroup).Label(label).Tooltip(label)
	styleSessionMicroBadge(tag, tone)
	tag.Children(func() {
		ui.Text(c, text).FontSize(theme.FontMicro).FontWeight(500).TextColor(tone.Text).
			SingleLine().Ellipsis("…").AccessHidden(true)
	})
	return tag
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
// the localized accessible name and tooltip. TintIntensity scales active purple
// saturation from neutral monochrome toward full accent in (0, 1] (zero keeps
// full saturation); Monochrome forces 0% neutral monochrome styling.
type SessionWorkerBadgeOptions struct {
	Count         int
	Tone          SessionWorkerBadgeTone
	Max           int
	Label         string
	TintIntensity float32
	Monochrome    bool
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
	tok := theme.TokensFor(c.Theme())
	family := o.Tone == SessionWorkerFamily
	tone := sessionBadgeTone(tok, tok.Accent.Purple, o.TintIntensity, o.Monochrome)
	labelKey := "sessionWorkersActive"
	if family {
		tone = tok.Status.Neutral
		labelKey = "sessionWorkersFamily"
	}
	display := formatSessionBadgeCount(o.Count, o.Max)
	label := o.Label
	if label == "" {
		label = i18n.Text(c, labelKey, map[string]any{"count": o.Count})
	}
	badge := ui.Row(c).Height(18).Shrink(0).Padding(0, theme.SpaceMicro).Gap(theme.SpaceMicro).
		AlignItems(ui.Center).Justify(ui.Center).Role(ui.RoleGroup).Label(label).Tooltip(label)
	styleSessionMicroBadge(badge, tone)
	badge.Children(func() {
		if family {
			ui.Icon(c, icons.Network()).Size(11, 11).TextColor(tone.Mark).AccessHidden(true)
		} else {
			renderSessionCountDot(c, tone.Mark)
		}
		ui.Text(c, display).FontSize(theme.FontMicro).FontWeight(600).TextColor(tone.Text).
			SingleLine().AccessHidden(true)
	})
	return badge
}

// SessionRunningBadgeOptions configures a compact blue running-session count
// badge used on collapsed worktree or group rows. Non-positive counts return a
// zero ui.Element with no layout footprint. TintIntensity scales blue saturation
// from neutral monochrome toward full accent in (0, 1] (zero keeps full
// saturation); Monochrome forces 0% neutral monochrome styling.
type SessionRunningBadgeOptions struct {
	Count         int
	Max           int
	Label         string
	TintIntensity float32
	Monochrome    bool
}

// SessionRunningBadge renders an 18-DIP blue running-session count badge.
// Counts less than or equal to zero return a zero ui.Element.
func SessionRunningBadge(c *ui.Context, o SessionRunningBadgeOptions) ui.Element {
	if o.Count <= 0 {
		return ui.Element{}
	}
	tok := theme.TokensFor(c.Theme())
	tone := sessionBadgeTone(tok, tok.Status.Info, o.TintIntensity, o.Monochrome)
	display := formatSessionBadgeCount(o.Count, o.Max)
	label := o.Label
	if label == "" {
		label = i18n.Text(c, "sessionRunningCount", map[string]any{"count": o.Count})
	}
	badge := ui.Row(c).Height(18).Shrink(0).Padding(0, theme.SpaceMicro).Gap(theme.SpaceMicro).
		AlignItems(ui.Center).Justify(ui.Center).Role(ui.RoleGroup).Label(label).Tooltip(label)
	styleSessionMicroBadge(badge, tone)
	badge.Children(func() {
		renderSessionCountDot(c, tone.Mark)
		ui.Text(c, display).FontSize(theme.FontMicro).FontWeight(600).TextColor(tone.Text).
			SingleLine().AccessHidden(true)
	})
	return badge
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
	tok := theme.TokensFor(c.Theme())
	tone := tok.Status.Neutral
	display := formatSessionBadgeCount(o.Count, o.Max)
	label := o.Label
	if label == "" {
		label = i18n.Text(c, "sessionShellCount", map[string]any{"count": o.Count})
	}
	badge := ui.Row(c).Height(18).Shrink(0).Padding(0, theme.SpaceMicro).Gap(theme.SpaceMicro).
		AlignItems(ui.Center).Justify(ui.Center).Role(ui.RoleGroup).Label(label).Tooltip(label)
	styleSessionMicroBadge(badge, tone)
	badge.Children(func() {
		ui.Icon(c, icons.Terminal()).Size(11, 11).TextColor(tone.Mark).AccessHidden(true)
		ui.Text(c, display).FontSize(theme.FontMicro).FontWeight(600).TextColor(tone.Text).
			SingleLine().AccessHidden(true)
	})
	return badge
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
	tok := theme.TokensFor(c.Theme())
	tone := tok.Status.Neutral
	label := o.Label
	if label == "" {
		if branch := strings.TrimSpace(o.Branch); branch != "" {
			label = i18n.Text(c, "sessionWorktreeBranch", map[string]any{"branch": branch})
		} else {
			label = i18n.Text(c, "sessionWorktree", nil)
		}
	}
	badge := ui.Box(c).Size(18, 18).Shrink(0).Center().Role(ui.RoleGroup).Label(label).Tooltip(label)
	styleSessionMicroBadge(badge, tone)
	badge.Children(func() {
		ui.Icon(c, icons.GitBranch()).Size(11, 11).TextColor(tone.Text).AccessHidden(true)
	})
	return badge
}
