package diffviewer

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (v *viewer) caption() s.Attr {
	return theme.Style(func(tok *theme.Tokens) s.Attr {
		return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(v.app.Get().muted))
	})
}

func (v *viewer) header() {
	o := v.o
	fallback := label("diffTitle")
	title := func() string {
		return prop.TextOr(o.Title, fallback())
	}
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(36), s.Padding(4, 8), s.Gap(6), s.Align(s.Center)).Children(func() {
		ui.Icon(icons.FileDiff()).Style(s.Size(14), s.Shrink(0), v.caption()).AccessHidden(true)
		codechrome.TruncatedText(title, s.Grow(1), s.Of(theme.Style(func(tok *theme.Tokens) s.Attr { return s.FontSize(tok.Typography.Body) }), s.FontWeight(500)))
		if o.Actions != nil {
			ui.Row().Style(s.Gap(2)).Children(o.Actions)
		}
	})
	caption := ui.NewMemo(func() string {
		text, _ := diffviewercore.FormatVersionCaption(prop.ReadText(o.OldTitle), prop.ReadText(o.NewTitle))
		return text
	})
	ui.Show(func() bool { return caption.Get() != "" }, func() {
		codechrome.TruncatedText(caption.Get, s.Of(s.Width(s.Fill), s.Padding(2, 8)), v.caption())
	})
}

func (v *viewer) status() {
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(26), s.Padding(3, 8), s.Gap(8), s.Align(s.Center)).Children(func() {
		ro, rw := label("diffReadOnly"), label("diffEditable")
		ui.Text(func() string {
			if v.config.Get().editable {
				return rw()
			}
			return ro()
		}).Style(v.caption(), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
		ui.Show(func() bool { stats := v.statsNow(); return !stats.Comparing && stats.Count == 0 }, func() {
			ui.Text(label("diffEqual")).Style(v.caption()).Role(ui.RoleStatus)
		}, func() {
			r := statsMemo(func() *statsReading {
				stats := v.statsNow()
				status := StatsComplete
				if stats.Comparing {
					status = StatsPending
				}
				return reading(DiffCounts{Added: uint64(stats.Added), Deleted: uint64(stats.Deleted), Status: status}, DiffStatsOptions{}, "", i18n.ResolveLocaleIn(v.c))
			})
			statsView(r, nil, func() theme.DiffTokens { return v.app.Get().diff })
		})
	})
}

func (v *viewer) empty() {
	bg := s.Dynamic(func() s.Attr {
		if v.config.Get().noBackground {
			return s.Attr{}
		}
		return s.Background(s.Palette.Background)
	})
	top := s.Dynamic(func() s.Attr { return s.Top(v.panels.findInset.Get()) })
	ui.Column().Style(s.Position(s.Absolute), s.Insets(0), top, s.Align(s.Center), s.Justify(s.Center), s.Padding(12), bg).PassThrough(true).Children(func() {
		ui.Column().Style(s.Align(s.Center), s.Gap(4), s.Padding(10, 16), bg, theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.Radius(tok.Radius.Panel), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Hairline))
		})).PassThrough(true).Children(func() {
			ui.Icon(icons.FileText()).Style(s.Size(16), v.caption()).AccessHidden(true)
			ui.Text(label("diffEmptyTitle")).Style(s.FontWeight(500), s.SingleLine(true), theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(s.FontSize(tok.Typography.Label), s.TextColor(tok.Text.Secondary))
			})).Role(ui.RoleStatus)
			ui.Text(label("diffEmptyDetail")).Style(v.caption(), s.TextAlign(s.Center))
		})
	})
}

func (v *viewer) navigation() diffviewercore.HunkNav {
	stats := v.statsNow()
	current, inside := -1, false
	if stats.Count > 0 {
		current, inside = v.d.CurrentHunk()
	}
	return diffviewercore.ComputeHunkNav(true, stats.Comparing, stats.Count, current, inside)
}

func (v *viewer) revisionPeek() uint64 {
	if v.o.Revision != nil {
		return ui.Untrack(v.o.Revision)
	}
	return 0
}

func (v *viewer) live() bool {
	cfg := v.config.Peek()
	layout := v.d.Layout
	if v.o.Layout != nil {
		layout = ui.Untrack(v.o.Layout)
	}
	editable := v.d.Editable
	if v.o.Editable != nil {
		editable = ui.Untrack(v.o.Editable)
	}
	return v.installed && !v.dis.now() && !v.avail.Peek().Hidden &&
		cfg.revision == v.revisionPeek() &&
		cfg.old == v.d.Old && cfg.new == v.d.New &&
		cfg.layout == layout && cfg.editable == editable
}

func (v *viewer) toggleExpansion() {
	d := v.d
	if d.ExpandUnchanged {
		d.CollapseAll()
	} else {
		d.ExpandAll()
	}
	v.scope.Reset()
	v.expansion.Set(v.expansion.Peek() + 1)
	v.publish()
}

func (v *viewer) toolbar() {
	d, o := v.d, v.o
	tool := func(key string, icon *ui.SVG, on func() bool, run func()) ui.Element {
		b := codechrome.QuietTool(label(key), icon)
		if on != nil {
			b.Checked(on)
			codechrome.StyleActiveToolWhen(b, on, .1)
		}
		bindAction(b, v.dis, func() any { return v.config.Peek() }, func() {
			if v.live() {
				run()
			}
		})
		return b
	}
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(32), s.Padding(3, 8), s.Gap(4), s.Wrap(true), s.Align(s.Center)).Children(func() {
		ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
			readers.WatchAny(func() any {
				return v.navigation()
			}, func(nextRaw, _ any) {
				nav := nextRaw.(diffviewercore.HunkNav)
				v.nav.Set(&nav)
			})
			move := func(next bool) {
				nav := v.navigation()
				if next && !nav.DisableNext {
					d.GoToHunk(nav.Next)
				} else if !next && !nav.DisablePrevious {
					d.GoToHunk(nav.Previous)
				}
				v.hunk.pointerCursor = -1
				v.syncBar()
				updated := v.navigation()
				v.nav.Set(&updated)
			}
			tool("diffPrevious", icons.ArrowUp(), nil, func() { move(false) }).Disabled(func() bool { return v.nav.Get().DisablePrevious })
			tool("diffNext", icons.ArrowDown(), nil, func() { move(true) }).Disabled(func() bool { return v.nav.Get().DisableNext })
			noChanges := label("diffNoChanges")
			ui.Text(func() string {
				nav := v.nav.Get()
				if nav.Count == 0 {
					if ob := v.observed.Get(); !ob.empty && !ob.comparing {
						return noChanges()
					}
				}
				return diffviewercore.FormatHunkCounter(nav.DisplayCurrent, nav.Count)
			}).Style(v.caption(), s.MinWidth(42), s.SingleLine(true))
		})
		ui.Row().Style(s.Gap(2), s.Wrap(true), s.MinWidth(0)).Children(func() {
			tool("diffUnified", icons.Rows2(), func() bool { return v.config.Get().layout == editor.DiffUnified }, func() {
				next := editor.DiffUnified
				if d.Layout == next {
					next = editor.DiffSplit
				}
				if o.Layout == nil {
					d.Layout = next
				}
				if o.OnLayoutChange != nil {
					o.OnLayoutChange(next)
				}
				v.publish()
			}).Disabled(o.Layout != nil && o.OnLayoutChange == nil)
			tool("codeBlockWrap", icons.WrapText(), func() bool { return v.config.Get().wrap }, func() { d.Wrap = !d.Wrap; v.publish() })
			tool("codeBlockNumbers", icons.ListOrdered(), func() bool { return !v.config.Get().noNumbers }, func() { d.NoLineNumbers = !d.NoLineNumbers; v.publish() })
			tool("diffExpand", icons.UnfoldVertical(), func() bool { return v.config.Get().expanded }, func() {
				if !d.ExpandUnchanged {
					v.keepContext(nil)
				}
				v.toggleExpansion()
			})
			find := func() bool { return len(v.panels.find.Get()) > 0 }
			line := func() bool { return len(v.panels.line.Get()) > 0 }
			tool("codeBlockFind", icons.Search(), find, func() { v.togglePanel(editor.Find) }).Expanded(find)
			tool("codeEditorGoToLine", icons.ListStart(), line, func() { v.togglePanel(editor.GoToLine) }).Expanded(line)
			if o.CopyNew {
				v.copyNew()
			}
		})
	})
}

func (v *viewer) copyNew() {
	type source struct {
		buf               *editor.Buffer
		version, revision uint64
	}
	src := ui.NewMemoFunc(func() *source {
		ob := v.observed.Get()
		return &source{ob.new, ob.newVersion, v.config.Get().revision}
	}, func(a, b *source) bool { return *a == *b })
	status := ui.NewSignal(clipboard.Idle).OwnedWrite()
	idle, success, failed := label("diffCopyNew"), label("diffCopied"), label("copyFailed")
	feedback := func() string {
		switch status.Get() {
		case clipboard.Succeeded:
			return success()
		case clipboard.Failed:
			return failed()
		}
		return idle()
	}
	glyph := func() *ui.SVG {
		switch status.Get() {
		case clipboard.Succeeded:
			return icons.Check()
		case clipboard.Failed:
			return icons.TriangleAlert()
		}
		return icons.Copy()
	}
	style := button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true}
	b := button.Button(feedback, button.Options{Style: style, Icon: glyph}).KeepFocus()
	allow := allowAction(b, v.dis, func() any { return src.Peek() })
	receipt := clipboard.Bind(b, func() string { return v.d.New.String() }, clipboard.Options[*source]{
		Source:   src,
		Duration: 2 * time.Second,
		Allow:    func() bool { return allow() && v.live() && src.Peek().version == v.d.New.Version() },
	})
	ui.Watch(receipt.Get, func(next, _ clipboard.Status) { status.Set(next) })
	copied := func() bool { return status.Get() == clipboard.Succeeded }
	codechrome.StyleActiveToolWhen(b.Checked(copied), copied, .1)
}
