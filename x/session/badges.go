package session

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/statuscore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func intSource(value any) (func() int, bool, int) {
	switch v := value.(type) {
	case int:
		return readers.Fixed(v), false, v
	case func() int:
		if v != nil {
			m := ui.NewMemo(v)
			return m.Get, true, m.Peek()
		}
		return readers.Fixed(0), false, 0
	default:
		return readers.Fixed(0), false, 0
	}
}

// RuntimeKind identifies the host-supplied execution environment of a
// session or terminal tab. Display text uses universal English terminology
// across all locales.
type RuntimeKind string

const (
	// RuntimeAgent identifies an interactive rich-interface agent session.
	RuntimeAgent RuntimeKind = "agent"
	// RuntimeCLI identifies an interactive terminal CLI session.
	RuntimeCLI RuntimeKind = "cli"
	// RuntimeExec identifies a non-interactive headless or background execution run.
	RuntimeExec RuntimeKind = "exec"
	// RuntimeShell identifies an interactive system shell tab whose visible
	// label comes from the host-supplied shell profile (for example "zsh" or "pwsh").
	RuntimeShell RuntimeKind = "shell"
)

// RuntimeOptions configures a compact runtime-kind badge.
// Profile supplies the shell short name when kind is [RuntimeShell] and falls
// back to "Shell" when empty. Label optionally replaces the accessible name
// and tooltip. Tint follows the scoped appearance by default.
type RuntimeOptions struct {
	// Profile supplies the shell short name when kind is [RuntimeShell]; empty falls back to "Shell".
	Profile prop.Text
	// Label optionally replaces the localized accessible name and tooltip.
	Label prop.Text
	// Tint optionally overrides the scoped appearance tint amount for the badge surface.
	Tint func() theme.Tint
}

// RuntimeText returns the universal English short label for kind and
// optional shell profile. Empty or unrecognized kinds return an empty string.
func RuntimeText(kind RuntimeKind, profile string) string {
	return statuscore.RuntimeText(string(kind), profile)
}

func runtimeTone(tok theme.Tokens, kind RuntimeKind) theme.Tone {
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

func readThemeTint(fn func() theme.Tint) theme.Tint {
	if fn == nil {
		return theme.Tint{}
	}
	return fn()
}

func microBadgeAttr(tok theme.Tokens, tone theme.Tone) s.Attr {
	return s.Of(
		s.Radius(tok.Radius.Control),
		s.Background(tone.Surface),
		s.BorderWidth(theme.BorderWidthBase),
		s.BorderColor(tone.Border),
	)
}

// RuntimeTag renders a uniform 18-DIP compact badge identifying the
// host-supplied session runtime kind. A nil kind getter returns a zero
// ui.Element with no layout footprint; empty or unrecognized dynamic kinds hide
// the badge with zero layout footprint.
func RuntimeTag(kind func() RuntimeKind, o RuntimeOptions) ui.Element {
	if kind == nil {
		return ui.Element{}
	}
	c := ui.Current()

	textMemo := ui.NewMemo(func() string {
		return RuntimeText(kind(), prop.ReadText(o.Profile))
	})
	labelMemo := ui.NewMemo(func() string {
		if lbl := prop.ReadText(o.Label); lbl != "" {
			return lbl
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "sessionRuntimeAccessible", map[string]any{"kind": textMemo.Get()})
	})

	tokensSig := ui.NewSignal[ui.Reader[*theme.Tokens]](theme.TokensOf()).OwnedWrite()
	el := tag.Tag(textMemo, tag.Options{
		Size: tag.Micro,
		Color: func() s.Color {
			tok := *tokensSig.Get().Get()
			tone := tok.TintTone(runtimeTone(tok, kind()), readThemeTint(o.Tint))
			return tone.Mark
		},
	})
	tokens := paintutil.ObserveTheme(el)
	tokensSig.Set(tokens)

	el.Style(
		s.Height(18),
		s.MaxWidth(72),
		s.Padding(0, theme.SpaceInline),
		s.Justify(s.Center),
		s.Dynamic(func() s.Attr {
			tok := *tokens.Get()
			tone := tok.TintTone(runtimeTone(tok, kind()), readThemeTint(o.Tint))
			return microBadgeAttr(tok, tone)
		}),
	).Role(ui.RoleGroup).Label(labelMemo).Tooltip(labelMemo).Hidden(func() bool {
		return textMemo.Get() == ""
	})
	return el
}

// WorkerBadgeTone distinguishes active unsettled worker counts from
// cumulative session family totals.
type WorkerBadgeTone string

const (
	// WorkerActive displays the purple active/unsettled worker count.
	WorkerActive WorkerBadgeTone = "active"
	// WorkerFamily displays the neutral cumulative family total.
	WorkerFamily WorkerBadgeTone = "family"
)

// WorkerBadgeOptions configures a compact worker count badge.
// Non-positive static counts render a zero ui.Element with no layout footprint.
// Max caps displayed counts above the threshold (default 99, shown as "99+");
// accessible labels always report the exact count. Label optionally replaces
// the localized accessible name and tooltip. Tint follows the scoped appearance
// by default.
type WorkerBadgeOptions struct {
	// Max caps displayed counts above the threshold (non-positive defaults to [badge.DefaultMax]).
	Max int
	// Label optionally replaces the localized accessible name and tooltip.
	Label prop.Text
	// Tone selects [WorkerActive] (default) or [WorkerFamily].
	Tone func() WorkerBadgeTone
	// Tint optionally overrides the scoped appearance tint amount for the active worker badge.
	Tint func() theme.Tint
}

func renderCountDot(tokens ui.Reader[*theme.Tokens], readColor func() s.Color) {
	dot := ui.Box().Style(s.Size(6, 6), s.NoShrink(true)).AccessHidden(true)
	initEff := false
	ui.Effect(func() {
		_ = tokens.Get()
		_ = readColor()
		if initEff && dot.Valid() {
			dot.Repaint()
		}
		initEff = true
	})
	dot.Draw(func(p *ui.Painter, r ui.Rect) {
		col := paintutil.Color(p.Theme(), readers.UntrackValue(readColor))
		box := ui.Rect{X: r.X + (r.W-5)/2, Y: r.Y + (r.H-5)/2, W: 5, H: 5}
		p.Fill(box, col, 2.5)
	})
}

// WorkerBadge renders a dual-tone compact worker count badge.
// [WorkerActive] (the default) uses a purple mark and active count;
// [WorkerFamily] uses a neutral network glyph and cumulative family total.
// Static counts less than or equal to zero return a zero ui.Element.
func WorkerBadge[N prop.IntValue](count N, o WorkerBadgeOptions) ui.Element {
	readCount, countDyn, initCount := intSource(count)
	return mountWorkerBadge(readCount, countDyn, initCount, o)
}

func mountWorkerBadge(readCount func() int, countDyn bool, initCount int, o WorkerBadgeOptions) ui.Element {
	if !countDyn && initCount <= 0 {
		return ui.Element{}
	}
	c := ui.Current()
	if o.Tone == nil {
		return renderCountBadge(c, readCount, countDyn, o.Max, o.Label, "sessionWorkersActive", func(tok theme.Tokens) theme.Tone {
			return tok.TintTone(tok.Accent.Purple, readThemeTint(o.Tint))
		}, nil)
	}

	// Dynamic tone switches between dot-based Active and icon-based Family badges.
	host := ui.Row().Style(s.NoShrink(true))
	if countDyn {
		host.Hidden(func() bool { return readCount() <= 0 })
	}
	baseTokens := theme.TokensOf()
	host.Children(func() {
		mount.KeyedString(func() string {
			_ = baseTokens.Get()
			return string(o.Tone())
		}, func(raw string) {
			wt := WorkerBadgeTone(raw)
			var glyph *ui.SVG
			labelKey := "sessionWorkersActive"
			if wt == WorkerFamily {
				labelKey = "sessionWorkersFamily"
				glyph = icons.Network()
			}
			toneFn := func(tok theme.Tokens) theme.Tone {
				if wt == WorkerFamily {
					return tok.Status.Neutral
				}
				return tok.TintTone(tok.Accent.Purple, readThemeTint(o.Tint))
			}
			renderCountBadge(c, readCount, false, o.Max, o.Label, labelKey, toneFn, glyph)
		})
	})
	return host
}

func renderCountBadge(
	c *ui.Context,
	curCount func() int,
	hideOnNonPositive bool,
	maxCap int,
	label prop.Text,
	labelKey string,
	toneFn func(theme.Tokens) theme.Tone,
	glyph *ui.SVG,
) ui.Element {
	labelMemo := ui.NewMemo(func() string {
		if lbl := prop.ReadText(label); lbl != "" {
			return lbl
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), labelKey, map[string]any{"count": curCount()})
	})

	limit := maxCap
	if limit <= 0 {
		limit = badge.DefaultMax
	}

	if glyph != nil {
		el := badge.Count(curCount, badge.Options{
			Max:    limit,
			Icon:   func() *ui.SVG { return glyph },
			Subtle: true,
			Tone:   func() badge.Tone { return badge.Neutral },
			Label:  labelMemo.Get,
		}).Role(ui.RoleGroup).Tooltip(labelMemo)

		tokens := paintutil.ObserveTheme(el)
		el.Style(
			paintutil.ControlRadius(tokens),
			s.Background(func() s.Color { return toneFn(*tokens.Get()).Surface }),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(func() s.Color { return toneFn(*tokens.Get()).Border }),
		)
		if hideOnNonPositive {
			el.Hidden(func() bool { return curCount() <= 0 })
		}
		return el
	}

	el := ui.Row().Style(
		s.MinHeight(18),
		s.NoShrink(true),
		s.Padding(0, theme.SpaceMicro),
		s.Gap(theme.SpaceMicro),
		s.Align(s.Center),
		s.Justify(s.Center),
	).Role(ui.RoleGroup).Label(labelMemo).Tooltip(labelMemo)

	tokens := paintutil.ObserveTheme(el)

	el.Style(
		paintutil.ControlRadius(tokens),
		s.Background(func() s.Color { return toneFn(*tokens.Get()).Surface }),
		s.BorderWidth(theme.BorderWidthBase),
		s.BorderColor(func() s.Color { return toneFn(*tokens.Get()).Border }),
	)

	displayMemo := ui.NewMemo(func() string {
		return badge.FormatBadgeCount(curCount(), limit)
	})
	el.Children(func() {
		renderCountDot(tokens, func() s.Color {
			return toneFn(*tokens.Get()).Mark
		})
		ui.Text(displayMemo).Style(
			s.FontWeight(s.Semibold),
			s.SingleLine(true),
			paintutil.MicroSize(tokens),
			s.TextColor(func() s.Color { return toneFn(*tokens.Get()).Text }),
		).AccessHidden(true)
	})
	if hideOnNonPositive {
		el.Hidden(func() bool { return curCount() <= 0 })
	}
	return el
}

// RunningBadgeOptions configures a compact blue running-session count
// badge used on collapsed worktree or group rows. Non-positive static counts
// return a zero ui.Element with no layout footprint. Tint follows the scoped
// appearance by default.
type RunningBadgeOptions struct {
	// Max caps displayed counts above the threshold (non-positive defaults to [badge.DefaultMax]).
	Max int
	// Label optionally replaces the localized accessible name and tooltip.
	Label prop.Text
	// Tint optionally overrides the scoped appearance tint amount for the badge surface.
	Tint func() theme.Tint
}

// RunningBadge renders an 18-DIP blue running-session count badge.
// Static counts less than or equal to zero return a zero ui.Element.
func RunningBadge[N prop.IntValue](count N, o RunningBadgeOptions) ui.Element {
	readCount, countDyn, initCount := intSource(count)
	return mountRunningBadge(readCount, countDyn, initCount, o)
}

func mountRunningBadge(readCount func() int, countDyn bool, initCount int, o RunningBadgeOptions) ui.Element {
	if !countDyn && initCount <= 0 {
		return ui.Element{}
	}
	return renderCountBadge(ui.Current(), readCount, countDyn, o.Max, o.Label, "sessionRunningCount", func(tok theme.Tokens) theme.Tone {
		return tok.TintTone(tok.Status.Info, readThemeTint(o.Tint))
	}, nil)
}

// ShellBadgeOptions configures a compact neutral active-shell count
// badge used on worktree rows when short-lived system shells are running.
// Non-positive static counts return a zero ui.Element with no layout footprint.
type ShellBadgeOptions struct {
	// Max caps displayed counts above the threshold (non-positive defaults to [badge.DefaultMax]).
	Max int
	// Label optionally replaces the localized accessible name and tooltip.
	Label prop.Text
}

// ShellBadge renders an 18-DIP neutral terminal-icon count badge for
// active short-lived shells. Static counts less than or equal to zero return
// a zero ui.Element.
func ShellBadge[N prop.IntValue](count N, o ShellBadgeOptions) ui.Element {
	readCount, countDyn, initCount := intSource(count)
	return mountShellBadge(readCount, countDyn, initCount, o)
}

func mountShellBadge(readCount func() int, countDyn bool, initCount int, o ShellBadgeOptions) ui.Element {
	if !countDyn && initCount <= 0 {
		return ui.Element{}
	}
	return renderCountBadge(ui.Current(), readCount, countDyn, o.Max, o.Label, "sessionShellCount", func(tok theme.Tokens) theme.Tone {
		return tok.Status.Neutral
	}, icons.Terminal())
}

// WorktreeOptions configures the compact icon-only worktree membership
// badge shown on sessions attached to a standalone Git worktree.
// Label optionally replaces the full accessible name and tooltip.
type WorktreeOptions struct {
	// Label optionally replaces the localized accessible name and tooltip.
	Label prop.Text
}

// WorktreeBadge renders an 18-by-18 DIP icon-only micro-badge indicating
// that a session belongs to a standalone worktree. Branch optionally appears in
// the localized accessible name and tooltip without adding visible text.
func WorktreeBadge[S ui.StringValue](branch S, o WorktreeOptions) ui.Element {
	readBranch, _, _ := readers.MemoString(branch)
	return mountWorktreeBadge(readBranch, o)
}

func mountWorktreeBadge(readBranch func() string, o WorktreeOptions) ui.Element {
	c := ui.Current()

	labelMemo := ui.NewMemo(func() string {
		if lbl := prop.ReadText(o.Label); lbl != "" {
			return lbl
		}
		if branch := strings.TrimSpace(readBranch()); branch != "" {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "sessionWorktreeBranch", map[string]any{"branch": branch})
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "sessionWorktree", nil)
	})

	branchIcon := icons.GitBranch()
	el := badge.Badge(badge.Options{
		Icon:   func() *ui.SVG { return branchIcon },
		Subtle: true,
		Tone:   func() badge.Tone { return badge.Neutral },
		Label:  labelMemo.Get,
	}).Role(ui.RoleGroup)

	tokens := paintutil.ObserveTheme(el)
	el.Style(
		paintutil.ControlRadius(tokens),
		s.Background(func() s.Color { return tokens.Get().Status.Neutral.Surface }),
		s.BorderWidth(theme.BorderWidthBase),
		s.BorderColor(func() s.Color { return tokens.Get().Status.Neutral.Border }),
	)
	return el
}
