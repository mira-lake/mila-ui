package status

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/statuscore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
// Reactive *Func overrides take precedence over their static counterparts.
type SessionRuntimeOptions struct {
	Kind        SessionRuntimeKind
	KindFunc    func() SessionRuntimeKind
	Profile     string
	ProfileFunc func() string
	Label       string
	LabelFunc   func() string
	Tint        theme.Tint
	TintFunc    func() theme.Tint
}

// SessionRuntimeText returns the universal English short label for kind and
// optional shell profile. Empty or unrecognized kinds return an empty string.
func SessionRuntimeText(kind SessionRuntimeKind, profile string) string {
	return statuscore.RuntimeText(string(kind), profile)
}

func optRuntimeKind(static SessionRuntimeKind, fn func() SessionRuntimeKind) (read func() SessionRuntimeKind, dynamic bool, initial SessionRuntimeKind) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() SessionRuntimeKind { return static }, false, static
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

func microBadgeAttr(tok theme.Tokens, tone theme.Tone) s.Attr {
	return s.Of(
		s.Radius(tok.Radius.Control),
		s.Background(tone.Surface),
		s.BorderWidth(theme.BorderWidthBase),
		s.BorderColor(tone.Border),
	)
}

// SessionRuntimeTag renders a uniform 18-DIP compact badge identifying the
// host-supplied session runtime kind. Empty or unrecognized static kinds return
// a zero ui.Element with no layout footprint.
func SessionRuntimeTag(o SessionRuntimeOptions) ui.Element {
	c := ui.Current()
	readKind, kindDyn, initKind := optRuntimeKind(o.Kind, o.KindFunc)
	readProfile, profileDyn, initProfile := optString(o.Profile, o.ProfileFunc)
	readLabel, labelDyn, initLabel := optString(o.Label, o.LabelFunc)
	readTint, tintDyn, initTint := optTint(o.Tint, o.TintFunc)

	if !kindDyn && SessionRuntimeText(initKind, initProfile) == "" {
		return ui.Element{}
	}

	curKind := func() SessionRuntimeKind {
		if kindDyn {
			return readKind()
		}
		return initKind
	}
	curProfile := func() string {
		if profileDyn {
			return readProfile()
		}
		return initProfile
	}
	curLabel := func() string {
		if labelDyn {
			return readLabel()
		}
		return initLabel
	}
	curTint := func() theme.Tint {
		if tintDyn {
			return readTint()
		}
		return initTint
	}

	textMemo := ui.NewMemo(func() string {
		return SessionRuntimeText(curKind(), curProfile())
	})
	labelMemo := ui.NewMemo(func() string {
		if lbl := curLabel(); lbl != "" {
			return lbl
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "sessionRuntimeAccessible", map[string]any{"kind": textMemo.Get()})
	})

	baseTokens := theme.TokensOf()
	overrideTheme := ui.NewSignal[*ui.Theme](nil).OwnedWrite()
	tokens := paintutil.ScopedTokens{Base: baseTokens, Override: overrideTheme}
	tagOpts := tag.Options{
		Size: tag.TagMicro,
		ColorFunc: func() s.Color {
			tok := *tokens.Get()
			tone := tok.TintTone(sessionRuntimeTone(tok, curKind()), curTint())
			return tone.Mark
		},
	}

	var el ui.Element
	if kindDyn || profileDyn {
		el = tag.Tag(textMemo, tagOpts)
	} else {
		el = tag.Tag(SessionRuntimeText(initKind, initProfile), tagOpts)
	}
	attachHostProbeWith(el, overrideTheme)

	el.Style(
		s.Height(18),
		s.MaxWidth(72),
		s.Padding(0, theme.SpaceInline),
		s.Justify(s.Center),
		s.Dynamic(func() s.Attr {
			tok := *tokens.Get()
			tone := tok.TintTone(sessionRuntimeTone(tok, curKind()), curTint())
			return microBadgeAttr(tok, tone)
		}),
	).Role(ui.RoleGroup).Label(labelMemo).Tooltip(labelMemo)

	if kindDyn {
		el.Hidden(func() bool { return textMemo.Get() == "" })
	}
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
// Non-positive static counts render a zero ui.Element with no layout footprint.
// Max caps displayed counts above the threshold (default 99, shown as "99+");
// accessible labels always report the exact Count. Label optionally replaces
// the localized accessible name and tooltip. Tint follows the scoped appearance by default.
// Reactive *Func overrides take precedence over their static counterparts.
type SessionWorkerBadgeOptions struct {
	Count     int
	CountFunc func() int
	Tone      SessionWorkerBadgeTone
	ToneFunc  func() SessionWorkerBadgeTone
	Max       int
	MaxFunc   func() int
	Label     string
	LabelFunc func() string
	Tint      theme.Tint
	TintFunc  func() theme.Tint
}

func optWorkerTone(static SessionWorkerBadgeTone, fn func() SessionWorkerBadgeTone) (read func() SessionWorkerBadgeTone, dynamic bool, initial SessionWorkerBadgeTone) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() SessionWorkerBadgeTone { return static }, false, static
}

func renderSessionCountDot(tokens ui.Reader[*theme.Tokens], readColor func() s.Color) {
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
		col := resolveColor(p.Theme(), ui.Untrack(readColor))
		box := ui.Rect{X: r.X + (r.W-5)/2, Y: r.Y + (r.H-5)/2, W: 5, H: 5}
		p.Fill(box, col, 2.5)
	})
}

// SessionWorkerBadge renders a dual-tone compact worker count badge.
// SessionWorkerActive (the default) uses a purple mark and active count;
// SessionWorkerFamily uses a neutral network glyph and cumulative family total.
// Static counts less than or equal to zero return a zero ui.Element.
func SessionWorkerBadge(o SessionWorkerBadgeOptions) ui.Element {
	c := ui.Current()
	readCount, countDyn, initCount := optInt(o.Count, o.CountFunc)
	readTone, toneDyn, initTone := optWorkerTone(o.Tone, o.ToneFunc)
	readMax, maxDyn, initMax := optInt(o.Max, o.MaxFunc)
	readLabel, labelDyn, initLabel := optString(o.Label, o.LabelFunc)
	readTint, tintDyn, initTint := optTint(o.Tint, o.TintFunc)

	if !countDyn && initCount <= 0 {
		return ui.Element{}
	}

	curCount := func() int {
		if countDyn {
			return readCount()
		}
		return initCount
	}
	curTone := func() SessionWorkerBadgeTone {
		if toneDyn {
			return readTone()
		}
		return initTone
	}
	curMax := func() int {
		if maxDyn {
			return readMax()
		}
		return initMax
	}
	curLabel := func() string {
		if labelDyn {
			return readLabel()
		}
		return initLabel
	}
	curTint := func() theme.Tint {
		if tintDyn {
			return readTint()
		}
		return initTint
	}

	if !toneDyn {
		var glyph *ui.SVG
		labelKey := "sessionWorkersActive"
		if initTone == SessionWorkerFamily {
			labelKey = "sessionWorkersFamily"
			glyph = icons.Network()
		}
		toneFn := func(tok theme.Tokens) theme.Tone {
			if initTone == SessionWorkerFamily {
				return tok.Status.Neutral
			}
			return tok.TintTone(tok.Accent.Purple, curTint())
		}
		return renderSessionCountBadge(c, curCount, countDyn, curMax, curLabel, labelKey, toneFn, glyph)
	}

	// Dynamic tone switches between dot-based Active and icon-based Family badges.
	host := ui.Row().Style(s.NoShrink(true))
	if countDyn {
		host.Hidden(func() bool { return curCount() <= 0 })
	}
	host.Children(func() {
		ui.DynamicOn(curTone, func(wt SessionWorkerBadgeTone) {
			var glyph *ui.SVG
			labelKey := "sessionWorkersActive"
			if wt == SessionWorkerFamily {
				labelKey = "sessionWorkersFamily"
				glyph = icons.Network()
			}
			toneFn := func(tok theme.Tokens) theme.Tone {
				if wt == SessionWorkerFamily {
					return tok.Status.Neutral
				}
				return tok.TintTone(tok.Accent.Purple, curTint())
			}
			renderSessionCountBadge(c, curCount, false, curMax, curLabel, labelKey, toneFn, glyph)
		})
	})
	return host
}

func renderSessionCountBadge(
	c *ui.Context,
	curCount func() int,
	hideOnNonPositive bool,
	curMax func() int,
	curLabel func() string,
	labelKey string,
	toneFn func(theme.Tokens) theme.Tone,
	glyph *ui.SVG,
) ui.Element {
	labelMemo := ui.NewMemo(func() string {
		if lbl := curLabel(); lbl != "" {
			return lbl
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), labelKey, map[string]any{"count": curCount()})
	})

	if glyph != nil {
		badgeMemo := ui.NewMemoFunc(func() badge.Options {
			limit := curMax()
			if limit <= 0 {
				limit = badge.BadgeDefaultMax
			}
			return badge.Options{
				Count:  curCount(),
				Max:    limit,
				Icon:   glyph,
				Subtle: true,
				Tone:   badge.BadgeNeutral,
				Label:  labelMemo.Get(),
			}
		}, nil)
		el := badge.Badge(badgeMemo).Role(ui.RoleGroup).Tooltip(labelMemo)

		probe := attachHostProbe(el, false, nil, nil)
		tokens := probe.Tokens()
		el.Style(s.Dynamic(func() s.Attr {
			tok := *tokens.Get()
			return microBadgeAttr(tok, toneFn(tok))
		}))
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

	probe := attachHostProbe(el, false, nil, nil)
	tokens := probe.Tokens()

	el.Style(s.Dynamic(func() s.Attr {
		tok := *tokens.Get()
		return microBadgeAttr(tok, toneFn(tok))
	}))

	displayMemo := ui.NewMemo(func() string {
		return statuscore.BadgeCount(curCount(), curMax())
	})
	el.Children(func() {
		renderSessionCountDot(tokens, func() s.Color {
			tok := *tokens.Get()
			return toneFn(tok).Mark
		})
		ui.Text(displayMemo).Style(
			s.FontWeight(s.Semibold),
			s.SingleLine(true),
			s.Dynamic(func() s.Attr {
				tok := *tokens.Get()
				tone := toneFn(tok)
				return s.Of(s.FontSize(tok.Typography.Micro), s.TextColor(tone.Text))
			}),
		).AccessHidden(true)
	})
	if hideOnNonPositive {
		el.Hidden(func() bool { return curCount() <= 0 })
	}
	return el
}

// SessionRunningBadgeOptions configures a compact blue running-session count
// badge used on collapsed worktree or group rows. Non-positive static counts
// return a zero ui.Element with no layout footprint. Tint follows the scoped
// appearance by default.
// Reactive *Func overrides take precedence over their static counterparts.
type SessionRunningBadgeOptions struct {
	Count     int
	CountFunc func() int
	Max       int
	MaxFunc   func() int
	Label     string
	LabelFunc func() string
	Tint      theme.Tint
	TintFunc  func() theme.Tint
}

// SessionRunningBadge renders an 18-DIP blue running-session count badge.
// Static counts less than or equal to zero return a zero ui.Element.
func SessionRunningBadge(o SessionRunningBadgeOptions) ui.Element {
	c := ui.Current()
	readCount, countDyn, initCount := optInt(o.Count, o.CountFunc)
	readMax, maxDyn, initMax := optInt(o.Max, o.MaxFunc)
	readLabel, labelDyn, initLabel := optString(o.Label, o.LabelFunc)
	readTint, tintDyn, initTint := optTint(o.Tint, o.TintFunc)

	if !countDyn && initCount <= 0 {
		return ui.Element{}
	}

	curCount := func() int {
		if countDyn {
			return readCount()
		}
		return initCount
	}
	curMax := func() int {
		if maxDyn {
			return readMax()
		}
		return initMax
	}
	curLabel := func() string {
		if labelDyn {
			return readLabel()
		}
		return initLabel
	}
	curTint := func() theme.Tint {
		if tintDyn {
			return readTint()
		}
		return initTint
	}

	return renderSessionCountBadge(c, curCount, countDyn, curMax, curLabel, "sessionRunningCount", func(tok theme.Tokens) theme.Tone {
		return tok.TintTone(tok.Status.Info, curTint())
	}, nil)
}

// SessionShellBadgeOptions configures a compact neutral active-shell count
// badge used on worktree rows when short-lived system shells are running.
// Non-positive static counts return a zero ui.Element with no layout footprint.
// Reactive *Func overrides take precedence over their static counterparts.
type SessionShellBadgeOptions struct {
	Count     int
	CountFunc func() int
	Max       int
	MaxFunc   func() int
	Label     string
	LabelFunc func() string
}

// SessionShellBadge renders an 18-DIP neutral terminal-icon count badge for
// active short-lived shells. Static counts less than or equal to zero return
// a zero ui.Element.
func SessionShellBadge(o SessionShellBadgeOptions) ui.Element {
	c := ui.Current()
	readCount, countDyn, initCount := optInt(o.Count, o.CountFunc)
	readMax, maxDyn, initMax := optInt(o.Max, o.MaxFunc)
	readLabel, labelDyn, initLabel := optString(o.Label, o.LabelFunc)

	if !countDyn && initCount <= 0 {
		return ui.Element{}
	}

	curCount := func() int {
		if countDyn {
			return readCount()
		}
		return initCount
	}
	curMax := func() int {
		if maxDyn {
			return readMax()
		}
		return initMax
	}
	curLabel := func() string {
		if labelDyn {
			return readLabel()
		}
		return initLabel
	}

	return renderSessionCountBadge(c, curCount, countDyn, curMax, curLabel, "sessionShellCount", func(tok theme.Tokens) theme.Tone {
		return tok.Status.Neutral
	}, icons.Terminal())
}

// SessionWorktreeOptions configures the compact icon-only worktree membership
// badge shown on sessions attached to a standalone Git worktree.
// Branch optionally appears in the localized accessible name and tooltip
// without adding visible text. Label optionally replaces the full accessible
// name and tooltip.
// Reactive *Func overrides take precedence over their static counterparts.
type SessionWorktreeOptions struct {
	Branch     string
	BranchFunc func() string
	Label      string
	LabelFunc  func() string
}

// SessionWorktreeBadge renders an 18-by-18 DIP icon-only micro-badge indicating
// that a session belongs to a standalone worktree.
func SessionWorktreeBadge(o SessionWorktreeOptions) ui.Element {
	c := ui.Current()
	readBranch, branchDyn, initBranch := optString(o.Branch, o.BranchFunc)
	readLabel, labelDyn, initLabel := optString(o.Label, o.LabelFunc)

	curBranch := func() string {
		if branchDyn {
			return readBranch()
		}
		return initBranch
	}
	curLabel := func() string {
		if labelDyn {
			return readLabel()
		}
		return initLabel
	}

	labelMemo := ui.NewMemo(func() string {
		if lbl := curLabel(); lbl != "" {
			return lbl
		}
		if branch := strings.TrimSpace(curBranch()); branch != "" {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "sessionWorktreeBranch", map[string]any{"branch": branch})
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "sessionWorktree", nil)
	})

	badgeMemo := ui.NewMemoFunc(func() badge.Options {
		return badge.Options{
			Icon:   icons.GitBranch(),
			Subtle: true,
			Tone:   badge.BadgeNeutral,
			Label:  labelMemo.Get(),
		}
	}, nil)
	el := badge.Badge(badgeMemo).Role(ui.RoleGroup)

	probe := attachHostProbe(el, false, nil, nil)
	tokens := probe.Tokens()

	el.Style(s.Dynamic(func() s.Attr {
		tok := *tokens.Get()
		return microBadgeAttr(tok, tok.Status.Neutral)
	}))
	return el
}
