package status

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
	readKind, kindDyn, initKind := readers.Initial(o.Kind, o.KindFunc)
	readProfile, profileDyn, initProfile := readers.InitialString(o.Profile, o.ProfileFunc)
	readLabel, _, _ := readers.InitialString(o.Label, o.LabelFunc)
	readTint, _, _ := readers.Initial(o.Tint, o.TintFunc)

	if !kindDyn && SessionRuntimeText(initKind, initProfile) == "" {
		return ui.Element{}
	}

	textMemo := ui.NewMemo(func() string {
		return SessionRuntimeText(readKind(), readProfile())
	})
	labelMemo := ui.NewMemo(func() string {
		if lbl := readLabel(); lbl != "" {
			return lbl
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "sessionRuntimeAccessible", map[string]any{"kind": textMemo.Get()})
	})

	probe := paintutil.NewHostProbe(false, nil, nil)
	tokens := probe.Tokens()
	tagOpts := tag.Options{
		Size: tag.TagMicro,
		Color: func() s.Color {
			tok := *tokens.Get()
			tone := tok.TintTone(sessionRuntimeTone(tok, readKind()), readTint())
			return tone.Mark
		},
	}

	var el ui.Element
	if kindDyn || profileDyn {
		el = tag.Tag(textMemo, tagOpts)
	} else {
		el = tag.Tag(SessionRuntimeText(initKind, initProfile), tagOpts)
	}
	probe.Attach(el)

	el.Style(
		s.Height(18),
		s.MaxWidth(72),
		s.Padding(0, theme.SpaceInline),
		s.Justify(s.Center),
		s.Dynamic(func() s.Attr {
			tok := *tokens.Get()
			tone := tok.TintTone(sessionRuntimeTone(tok, readKind()), readTint())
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
		col := paintutil.Color(p.Theme(), readers.UntrackValue(readColor))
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
	readCount, countDyn, initCount := readers.Initial(o.Count, o.CountFunc)
	readTone, toneDyn, initTone := readers.Initial(o.Tone, o.ToneFunc)
	readMax, maxDyn, _ := readers.Initial(o.Max, o.MaxFunc)
	readLabel, _, _ := readers.InitialString(o.Label, o.LabelFunc)
	readTint, _, _ := readers.Initial(o.Tint, o.TintFunc)

	if !countDyn && initCount <= 0 {
		return ui.Element{}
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
			return tok.TintTone(tok.Accent.Purple, readTint())
		}
		return renderSessionCountBadge(c, readCount, countDyn, readMax, maxDyn, readLabel, labelKey, toneFn, glyph)
	}

	// Dynamic tone switches between dot-based Active and icon-based Family badges.
	host := ui.Row().Style(s.NoShrink(true))
	if countDyn {
		host.Hidden(func() bool { return readCount() <= 0 })
	}
	host.Children(func() {
		mount.Keyed(readTone, func(wt SessionWorkerBadgeTone) {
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
				return tok.TintTone(tok.Accent.Purple, readTint())
			}
			renderSessionCountBadge(c, readCount, false, readMax, maxDyn, readLabel, labelKey, toneFn, glyph)
		})
	})
	return host
}

func renderSessionCountBadge(
	c *ui.Context,
	curCount func() int,
	hideOnNonPositive bool,
	curMax func() int,
	maxDyn bool,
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
		resolveLimit := func(v int) int {
			if v <= 0 {
				return badge.BadgeDefaultMax
			}
			return v
		}
		mountBadge := func(limit int) ui.Element {
			el := badge.Count(curCount, badge.Options{
				Max:    limit,
				Icon:   func() *ui.SVG { return glyph },
				Subtle: true,
				Tone:   func() badge.Tone { return badge.BadgeNeutral },
				Label:  labelMemo.Get,
			}).Role(ui.RoleGroup).Tooltip(labelMemo)

			tokens := paintutil.ObserveTheme(el)
			el.Style(s.Dynamic(func() s.Attr {
				tok := *tokens.Get()
				return microBadgeAttr(tok, toneFn(tok))
			}))
			return el
		}
		if !maxDyn {
			el := mountBadge(resolveLimit(readers.UntrackValue(curMax)))
			if hideOnNonPositive {
				el.Hidden(func() bool { return curCount() <= 0 })
			}
			return el
		}
		host := ui.Row().Style(s.NoShrink(true))
		if hideOnNonPositive {
			host.Hidden(func() bool { return curCount() <= 0 })
		}
		host.Children(func() {
			ui.DynamicOn(func() int {
				return resolveLimit(curMax())
			}, func(limit int) {
				mountBadge(limit)
			})
		})
		return host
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
	readCount, countDyn, initCount := readers.Initial(o.Count, o.CountFunc)
	readMax, maxDyn, _ := readers.Initial(o.Max, o.MaxFunc)
	readLabel, _, _ := readers.InitialString(o.Label, o.LabelFunc)
	readTint, _, _ := readers.Initial(o.Tint, o.TintFunc)

	if !countDyn && initCount <= 0 {
		return ui.Element{}
	}

	return renderSessionCountBadge(c, readCount, countDyn, readMax, maxDyn, readLabel, "sessionRunningCount", func(tok theme.Tokens) theme.Tone {
		return tok.TintTone(tok.Status.Info, readTint())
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
	readCount, countDyn, initCount := readers.Initial(o.Count, o.CountFunc)
	readMax, maxDyn, _ := readers.Initial(o.Max, o.MaxFunc)
	readLabel, _, _ := readers.InitialString(o.Label, o.LabelFunc)

	if !countDyn && initCount <= 0 {
		return ui.Element{}
	}

	return renderSessionCountBadge(c, readCount, countDyn, readMax, maxDyn, readLabel, "sessionShellCount", func(tok theme.Tokens) theme.Tone {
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
	readBranch, _, _ := readers.InitialString(o.Branch, o.BranchFunc)
	readLabel, _, _ := readers.InitialString(o.Label, o.LabelFunc)

	labelMemo := ui.NewMemo(func() string {
		if lbl := readLabel(); lbl != "" {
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
		Tone:   func() badge.Tone { return badge.BadgeNeutral },
		Label:  labelMemo.Get,
	}).Role(ui.RoleGroup)

	tokens := paintutil.ObserveTheme(el)

	el.Style(s.Dynamic(func() s.Attr {
		tok := *tokens.Get()
		return microBadgeAttr(tok, tok.Status.Neutral)
	}))
	return el
}
