package diffviewer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (v *viewer) separator(sep ui.Element, ds *editor.DiffSeparator) {
	sep.DrawOver(func(p *ui.Painter, r ui.Rect) {
		tok := theme.TokensPtrFor(p.Theme())
		if !tok.Traits.StrokeElevation || r.W <= 8 || r.H <= 8 {
			return
		}
		p.Border(ui.Rect{X: r.X + 4, Y: r.Y + 4, W: r.W - 8, H: r.H - 8}, tok.Border.Hairline, theme.BorderWidthBase, tok.Radius.Control)
	})
	if ds.Lines == 0 {
		editor.DefaultSeparator(sep, ds)
		return
	}
	sep.Style(s.Padding(4))
	ct := ds.Theme()
	buildRow := func() {
		ui.Row().Style(s.Grow(1), s.Height(s.Fill), s.Align(s.Center), s.Gap(4), s.Padding(0, 12), s.Background(ct.Background.Mix(ct.Text, .06)),
			theme.Style(func(tok *theme.Tokens) s.Attr { return s.Radius(tok.Radius.Control) })).Children(func() {
			// Native separators handle pointer capture inside the editor, so bind
			// actions to its configuration without depending on input observers.
			owner := mount.TrackOwner(func() uint64 { return v.config.Get().revision })
			alive := true
			ui.OnCleanup(func() { alive = false })
			bind := func(b ui.Element, run func()) {
				mount.BindOwnerClick(b, &alive, owner, func(uint64) bool { return v.live() }, func(uint64) { run() }, mount.ClickOptions{Unavailable: v.host.IsDisabledSync})
				b.OnShortcut(0, ui.KeyEnter, run)
			}
			expand := func(action diffviewercore.SeparatorActionKind) func() {
				return func() {
					if !v.live() {
						return
					}
					if !ds.First && !ds.Last {
						v.scope.MarkAnyGapExpanded()
					}
					v.expansion.Set(v.expansion.Peek() + 1)
					switch diffviewercore.ResolveSeparatorAction(action, v.c.Modifiers()&ui.Shift != 0) {
					case diffviewercore.SeparatorExpandUp:
						ds.ExpandUp()
					case diffviewercore.SeparatorExpandDown:
						ds.ExpandDown()
					default:
						ds.ExpandAll()
					}
				}
			}
			style := button.Style{Variant: button.Quiet, Size: button.Compact}
			ink := theme.Style(func(tok *theme.Tokens) s.Attr { return s.Of(s.TextColor(tok.Text.Muted), s.Radius(tok.Radius.Small)) })
			chevron := func(icon *ui.SVG, key string, action diffviewercore.SeparatorActionKind) {
				b := button.IconButton(label(key), icon, style).Style(s.Size(20), ink)
				bind(b, expand(action))
			}
			mount.Keyed(func() diffviewercore.SeparatorChevronKind {
				v.config.Get()
				step := v.d.ExpansionLines
				if step <= 0 {
					step = ds.Step
				}
				return diffviewercore.ClassifySeparatorChevrons(ds.First, ds.Last, ds.Lines, step)
			}, func(kind diffviewercore.SeparatorChevronKind) {
				switch kind {
				case diffviewercore.SeparatorChevronUp:
					chevron(icons.ChevronUp(), "diffExpandUp", diffviewercore.SeparatorExpandUp)
				case diffviewercore.SeparatorChevronDown:
					chevron(icons.ChevronDown(), "diffExpandDown", diffviewercore.SeparatorExpandDown)
				case diffviewercore.SeparatorChevronAll:
					chevron(icons.UnfoldVertical(), "diffExpandAll", diffviewercore.SeparatorExpandAll)
				default:
					chevron(icons.ChevronDown(), "diffExpandDown", diffviewercore.SeparatorExpandDown)
					chevron(icons.ChevronUp(), "diffExpandUp", diffviewercore.SeparatorExpandUp)
				}
			})
			text := func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "diffUnmodifiedLines", map[string]any{"count": ds.Lines})
			}
			all := button.Button(text, button.Options{Style: style}).Style(s.Padding(2, 4), ink, v.caption()).Label(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "diffExpandLines", map[string]any{"lines": text()})
			})
			bind(all, expand(diffviewercore.SeparatorExpandAll))
			if ds.First || ds.Last {
				return
			}
			ui.Text(func() string { return v.scopeHint(ds) }).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.TextAlign(s.End),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Tertiary))
				})).PassThrough(true)
		})
	}
	if v.o.ReduceMotion || v.o.ReduceMotionFunc != nil {
		theme.WithReducedMotion(ui.NewMemo(v.reduced), buildRow).Style(s.Grow(1), s.Height(s.Fill))
	} else {
		buildRow()
	}
}

func (v *viewer) scopeHint(ds *editor.DiffSeparator) string {
	if !readers.Resolve(v.o.ShowScopeContext, v.o.ShowScopeContextFunc) {
		return ""
	}
	v.expansion.Get()
	v.config.Get()
	d := v.d
	ob := v.observed.Get()
	if ob.comparing {
		return ""
	}
	ctx := diffviewercore.ContextLines(d.ContextLines)
	if v.scope.NeedsRebuild(ob.oldVersion, ob.newVersion, ctx) {
		v.scopeHunks = copyHunks(v.scopeHunks, d.Hunks())
		v.scope.Rebuild(ob.oldVersion, ob.newVersion, ctx, v.scopeHunks, d.New.LineCount(), d.New.Line)
		v.scope.BeginFrame()
	}
	return v.scope.HintForGap(ds.Lines, d.New.LineCount(), func(line int) float64 { return d.LineTop(editor.DiffNew, line) })
}
