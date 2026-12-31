package diffviewer

import (
	"sort"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Keep the first row below an upward expansion, or the visible caret
// when expanding the entire comparison. LineTop changes on the next layout.
func (v *viewer) keepContext(gap *editor.DiffSeparator) {
	d := v.d
	if d.FitContent || d.Comparing() {
		return
	}
	scroll := d.ScrollY()
	side, line := d.ActiveSide(), d.CursorPos().Line
	y := d.LineTop(side, line)
	if gap != nil || y < scroll || y >= scroll+d.ViewportHeight() || v.foldedLine(side, line, y) {
		top := scroll
		if gap != nil {
			sep := v.panels.separators[gap].LayoutBounds()
			top = float64(sep.Y+sep.H) - v.panels.placedOrigin - 1
		}
		side = editor.DiffNew
		n := d.New.LineCount()
		if gap != nil && d.Connectors && d.Layout == editor.DiffSplit && !gap.Blank {
			side, n = editor.DiffOld, d.Old.LineCount()
		}
		line = sort.Search(n, func(i int) bool { return d.LineTop(side, i) >= top })
		// A separator is the shared top of all its hidden lines.
		if line < n {
			y = d.LineTop(side, line)
			if v.foldedLine(side, line, y) {
				line += sort.Search(n-line, func(i int) bool { return d.LineTop(side, line+i) > y })
			}
		}
		if line == n {
			return
		}
		y = d.LineTop(side, line)
	}
	if y >= scroll+d.ViewportHeight() {
		return
	}
	gen, oldVer, newVer := v.config.Peek().paneGen, d.Old.Version(), d.New.Version()
	v.panels.afterExpansion = func() {
		if v.live() && !d.FitContent && gen == v.config.Peek().paneGen && d.Old.Version() == oldVer && d.New.Version() == newVer && d.ScrollY() == scroll {
			if delta := d.LineTop(side, line) - y; delta > 0 {
				d.SetScrollY(scroll + delta)
			}
		}
	}
}

func (v *viewer) noteExpansion(ds *editor.DiffSeparator) {
	if !ds.First && !ds.Last {
		v.scope.MarkAnyGapExpanded()
	}
	v.expansion.Set(v.expansion.Peek() + 1)
}

func renderSeparator(v *viewer, sep ui.Element, ds *editor.DiffSeparator) {
	if ds.Lines == 0 {
		editor.DefaultSeparator(sep, ds)
		return
	}
	sep.Style(s.Padding(4))
	ui.Row().Style(s.Grow(1), s.Height(s.Fill), s.Align(s.Center), s.Gap(4), s.Padding(0, 12),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(
				s.Background(tok.Surface.Subtle),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(tok.Border.Hairline),
				s.Radius(tok.Radius.Control),
			)
		})).Children(func() {
		if ds.Blank {
			return
		}
		alive := mount.Alive()
		rev := func() uint64 { return v.config.Peek().revision }
		valid := func() bool { return v.live() }
		bind := func(b ui.Element, run func()) {
			bindSeparatorAction(b, alive, v.dis, rev, valid, run)
		}
		expand := func(action diffviewercore.SeparatorActionKind) func() {
			return func() {
				if !v.live() {
					return
				}
				v.noteExpansion(ds)
				switch diffviewercore.ResolveSeparatorAction(action, v.c.Modifiers()&ui.Shift != 0) {
				case diffviewercore.SeparatorExpandUp:
					v.keepContext(ds)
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
		mount.KeyedInt(func() int {
			v.config.Get()
			step := v.d.ExpansionLines
			if step <= 0 {
				step = ds.Step
			}
			return int(diffviewercore.ClassifySeparatorChevrons(ds.First, ds.Last, ds.Lines, step))
		}, func(kind int) {
			switch diffviewercore.SeparatorChevronKind(kind) {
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

func (v *viewer) scopeHint(ds *editor.DiffSeparator) string {
	if !v.o.ShowScopeContext {
		return ""
	}
	v.expansion.Get()
	v.config.Get()
	d := v.d
	if !d.Expanded() {
		v.scope.ClearExpanded()
	}
	ob := v.observed.Get()
	if ob.comparing {
		return ""
	}
	if v.scopeIgnoreWS != ob.ignoreWhitespace {
		v.scope.Reset()
		v.scopeIgnoreWS = ob.ignoreWhitespace
	}
	ctx := diffviewercore.ContextLines(d.ContextLines)
	if v.scope.NeedsRebuild(ob.oldVersion, ob.newVersion, ctx) {
		stats := v.statsNow()
		snapshot := d.New.Snapshot()
		v.scope.RebuildPrefix(ob.oldVersion, ob.newVersion, ctx, stats.Hunks, snapshot.LineCount(), func(maxLine int) string {
			return snapshot.Slice(0, snapshot.LineStart(maxLine))
		})
		v.scope.BeginFrame()
	}
	return v.scope.HintForGap(ds.Lines, d.New.LineCount(), func(line int) float64 { return d.LineTop(editor.DiffNew, line) })
}
