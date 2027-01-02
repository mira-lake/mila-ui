package turnchanges

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (t *turnCard) fontKey(size float32) diffviewercore.FontKey {
	return diffviewercore.FontKey{Font: t.tokens.Get().Typography.UIFont, FontSize: size, Zoom: t.c.Zoom()}
}

func (t *turnCard) measure(text string, size float32, weight s.Weight, features string) float32 {
	if text == "" {
		return 0
	}
	l := t.c.ShapeText(text, s.Of(s.Font(t.tokens.Get().Typography.UIFont), s.FontSize(size), s.FontWeight(weight), s.FontFeatures(features)), 0)
	return l.Width
}

func changeKindBadgeInfo(c *ui.Context, f *FileChange, tok *theme.Tokens, tint theme.Tint) (glyph, tip string, ink s.Color) {
	spec := diffviewercore.ClassifyChangeKind(diffviewercore.FileChangeKind(f.Kind), f.PreviousPath)
	if !spec.Show {
		return "", "", s.Color{}
	}
	var base theme.Tone
	switch spec.Tone {
	case diffviewercore.KindToneSuccess:
		base = tok.Status.Success
	case diffviewercore.KindToneDanger:
		base = tok.Status.Danger
	case diffviewercore.KindToneInfo:
		base = tok.Status.Info
	}
	tip = i18n.TextFor(i18n.ResolveLocaleIn(c), spec.TipKey, nil)
	if spec.HasPreviousPath {
		tip += " · " + i18n.TextFor(i18n.ResolveLocaleIn(c), "turnChangesRenamedFrom", map[string]any{"path": f.PreviousPath})
	}
	return spec.Glyph, tip, tok.TintTone(base, tint).Text
}

func fileChangeTooltip(c *ui.Context, f *FileChange) string {
	lit, needsRenamedFrom := diffviewercore.ResolveFileTooltip(diffviewercore.FileChangeKind(f.Kind), f.Path, f.PreviousPath)
	if needsRenamedFrom {
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "turnChangesRenamedFrom", map[string]any{"path": f.PreviousPath})
	}
	return lit
}

type turnRow struct {
	*turnCard
	key             string
	file            *ui.Memo[*FileChange]
	name, detail    *ui.Memo[string]
	prefixed        *ui.Memo[string]
	canExpand, open *ui.Memo[bool]
	trigger         ui.Element
}

func (t *turnCard) row(key string, previewEscape *mount.EscapePress) {
	r := &turnRow{turnCard: t, key: key}
	rows := t.rows
	ui.OnCleanup(func() { delete(rows, key) })
	index := func() int {
		if i, ok := t.snapshot.Get().index[key]; ok {
			return i
		}
		return -1
	}
	r.file = ui.NewMemoFunc(func() *FileChange {
		files, i := t.snapshot.Get().files, index()
		if i < 0 || i >= len(files) {
			return &FileChange{}
		}
		return new(files[i])
	}, func(a, b *FileChange) bool { return *a == *b })
	r.name = ui.NewMemo(func() string {
		f := r.file.Get()
		name, _ := diffviewercore.SplitChangePath(f.Path)
		return diffviewercore.ResolveRowDisplayName(name, f.ID, index())
	})
	r.detail = ui.NewMemo(func() string { return fileChangeTooltip(t.c, r.file.Get()) })
	r.prefixed = ui.NewMemo(func() string { return formatStatsPrefixed(t.c, r.file.Get().Stats) })
	r.canExpand = ui.NewMemo(func() bool { return t.state != nil && (t.o.RenderPreview != nil || r.file.Get().Diff != nil) })
	r.open = ui.NewMemo(func() bool {
		if !r.canExpand.Get() {
			return false
		}
		t.state.revision.Get()
		t.snapshot.Get()
		return t.disclosures()[key]
	})
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), theme.Style(func(tok *theme.Tokens) s.Attr {
		if index() <= 0 {
			return s.Attr{}
		}
		return s.Of(s.BorderWidth(theme.BorderWidthBase, 0, 0, 0), s.BorderColor(tok.Border.Hairline))
	}))
	ui.Watch(root.FocusWithin, func(has, _ bool) {
		if has {
			t.focused = key
		} else if t.focused == key {
			t.focused = ""
		}
	})
	root.Children(func() {
		mount.KeyedBool(r.canExpand.Get, func(canExpand bool) { r.bar(canExpand) })
		var preview ui.Element
		ui.Watch(r.open.Get, func(open, prev bool) {
			if prev && !open && preview.Valid() && preview.FocusWithin() && !t.dis.isDisabled() && r.trigger.Valid() {
				r.trigger.Focus(ui.FocusOptions{PreventScroll: true})
			}
		})
		ui.Show(r.open, func() {
			preview = t.disclosure(true).Style(s.Padding(theme.SpaceInline, theme.SpaceControl, theme.SpaceControl), s.Gap(theme.SpaceInline))
			preview.OnKey(func(k ui.KeyEvent) bool {
				if k.Mods != 0 || k.Key != ui.KeyEscape {
					return false
				}
				previewEscape.Take()
				t.change(func(st *State) { diffviewercore.SetFileExpanded(&st.ExpandedFile, key, false) })
				return true
			})
			preview.Children(func() { r.preview() })
		})
	})
}

type rowOwner struct {
	file     FileChange
	revision uint64
	index    int
}

func (r *turnRow) bind(b ui.Element, fn func(FileChange)) {
	owner := func() rowOwner { return rowOwner{*r.file.Peek(), r.revision(), r.snapshot.Peek().index[r.key]} }
	bindAction(b, r.dis, owner, func() {
		i, ok := r.snapshot.Peek().index[r.key]
		if !ok || !r.vis.Peek().Expanded || i >= r.vis.Peek().VisibleCount || r.dis.isDisabled() || r.dis.avail.Peek().Hidden {
			return
		}
		fn(*r.file.Peek())
	})
}

func (r *turnRow) description() string {
	f := r.file.Get()
	spec := diffviewercore.ClassifyChangeKind(diffviewercore.FileChangeKind(f.Kind), f.PreviousPath)
	path := r.detail.Get()
	if !spec.Show {
		return path
	}
	kind := i18n.TextFor(i18n.ResolveLocaleIn(r.c), spec.TipKey, nil)
	if path == "" {
		return kind
	}
	return kind + " · " + path
}

func (r *turnRow) bar(canExpand bool) {
	interactive := canExpand || r.fallback != nil
	hot := ui.NewSignal(false).OwnedWrite()
	bar := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(diffviewercore.RowMinHeight), s.Align(s.Center), s.Padding(0, theme.SpaceControl), s.Gap(theme.SpaceInline),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			fill := tok.Surface.Subtle
			if r.open.Get() {
				fill = tok.Surface.Base
			}
			rest := s.Background(tok.RestingSurface(fill))
			if !interactive {
				return rest
			}
			return s.Of(rest, s.Hover(s.Background(tok.Surface.Hover)), s.Pressed(s.Background(tok.Surface.Pressed)), s.Disabled(rest))
		}), motion.Animate(motion.ColorTransition(theme.DurationFast), false))
	if interactive {
		bar.OnHover(hot.Set)
	}
	bar.Children(func() {
		if interactive {
			r.trigger = r.turnCard.trigger(r.name.Get).Style(s.Background(s.Color{}), s.Hover(s.Background(s.Color{})), s.Pressed(s.Background(s.Color{})))
			if canExpand {
				r.trigger.Expanded(r.open)
				r.bind(r.trigger, func(FileChange) {
					r.change(func(st *State) { diffviewercore.ToggleFile(&st.ExpandedFile, r.key) })
				})
			} else {
				r.bind(r.trigger, r.fallback)
			}
		} else {
			r.trigger = ui.Row().Role(ui.RoleGroup).Label(r.name)
		}
		if interactive {
			r.rows[r.key] = r.trigger
			if r.pending == r.key {
				r.pending = ""
				if !r.dis.isDisabled() && (r.body.FocusWithin() || (!r.c.FocusInOverlay() && !ui.Untrack(r.c.Root().FocusWithin))) {
					r.trigger.Focus(ui.FocusOptions{PreventScroll: true})
				}
			}
		} else {
			delete(r.rows, r.key)
		}
		r.trigger.Style(s.Grow(1), s.MinWidth(0), s.MinHeight(diffviewercore.RowMinHeight), s.Padding(theme.SpaceMicro, 0), s.Gap(theme.SpaceInline), s.Align(s.Center)).
			Value(r.prefixed.Get).Description(func() string { return r.description() }).Children(func() {
			if canExpand {
				r.chevron(r.open.Get)
			} else {
				ui.Box().Style(s.Size(14), s.Shrink(0), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true).Children(func() {
					ui.Box().Style(s.Size(4), s.Radius(theme.RadiusPill), theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Border.Strong) }))
				})
			}
			if !r.o.HideFileIcons {
				ui.Box().Style(s.Size(16), s.Shrink(0), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true).Children(func() {
					icons.DrawFileType(func() string { return r.file.Get().Path }, 14, r.o.IconTint)
				})
			}
			r.identity(hot)
			mount.KeyedUint64(func() uint64 { return uint64(math.Float32bits(r.countWidth.Get())) }, func(bits uint64) {
				diffviewer.DiffStats(func() diffviewer.DiffCounts { return r.file.Get().Stats }, diffviewer.DiffStatsOptions{
					Variant:    diffviewer.StatsNumbers,
					CountWidth: math.Float32frombits(uint32(bits)),
					Label:      r.name.Get,
				}).AccessHidden(true).Style(s.Shrink(0))
			})
			ui.Show(r.kindColumn, func() { r.badge() })
		})
		if r.trailing > 0 {
			divider.Divider(divider.Options{Orientation: ui.Vertical, Hairline: true, Length: 12, Decorative: true})
			ui.Row().Style(s.Shrink(0), s.Gap(2)).Children(func() {
				r.icon("turnChangesOpenDiff", icons.FileDiff(), hot, r.o.OnOpenDiff)
				r.icon("turnChangesOpenFile", icons.ArrowUpRight(), hot, r.o.OnOpenFile)
			})
		}
	})
}

func (r *turnRow) identity(hot ui.Reader[bool]) {
	var cache diffviewercore.RowMeasureCache
	type dimensions struct {
		nameW, dirW  float32
		dir, display string
		cut          bool
	}
	size := r.body.Size()
	dim := ui.NewMemoFunc(func() *dimensions {
		_, dir := diffviewercore.SplitChangePath(r.file.Get().Path)
		ty := r.tokens.Get().Typography
		nameW, dirW, display, cut := cache.Resolve(r.fontKey(ty.Body), r.name.Get(), dir, size.Get().Width, r.countWidth.Get(), theme.SpaceInline, r.trailing, r.o.HideFileIcons, r.kindColumn.Get(),
			func(text string) float32 { return r.measure(text, ty.Label, 600, "") }, func(text string) float32 { return r.measure(text, ty.Caption, 400, "") })
		return &dimensions{nameW, dirW, dir, display, cut}
	}, func(a, b *dimensions) bool { return *a == *b })
	ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceInline), s.Align(s.Center)).Children(func() {
		name := ui.Text(r.name).Style(s.FontWeight(600), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), theme.Style(func(tok *theme.Tokens) s.Attr {
			layout := s.Of(s.Grow(1), s.Shrink(1))
			if dim.Get().display != "" {
				layout = s.Of(s.Shrink(0), s.MaxWidth(s.Percent(70)))
			}
			return s.Of(layout, s.FontSize(tok.Typography.Label), s.TextColor(tok.Text.Primary))
		})).AccessHidden(true)
		dir := ui.Text(func() string { return dim.Get().display }).Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), theme.Style(func(tok *theme.Tokens) s.Attr {
			ink := tok.Text.Muted
			if hot.Get() || r.open.Get() {
				ink = tok.Text.Secondary
			}
			return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(ink))
		})).AccessHidden(true).Hidden(func() bool { return dim.Get().display == "" })
		nw, dw := name.Size(), dir.Size()
		pathTip := func() string {
			f, m, tip := r.file.Get(), dim.Get(), r.detail.Get()
			if diffviewercore.ShouldShowRowTooltip(tip, m.dir, m.cut, m.nameW, nw.Get().Width, m.dirW, dw.Get().Width, diffviewercore.FileChangeKind(f.Kind), f.PreviousPath) {
				return tip
			}
			return ""
		}
		// A visible native tip can lose its text while the pointer stays still.
		ui.TooltipBase(r.trigger, pathTip, func(tip ui.Element) {
			empty := func() bool { return pathTip() == "" }
			tip.Hidden(empty).IgnoreInput(empty).AccessHidden(empty)
		})
	})
}

func (r *turnRow) badge() {
	type info struct {
		glyph, tip string
		ink        s.Color
	}
	data := ui.NewMemoFunc(func() *info {
		f := r.file.Get()
		glyph, tip, ink := changeKindBadgeInfo(r.c, f, r.tokens.Get(), r.o.BadgeTint)
		return &info{glyph, tip, ink}
	}, func(a, b *info) bool { return *a == *b })
	ui.Box().Style(s.Width(diffviewercore.KindSlotWidth), s.Height(18), s.Shrink(0), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true).
		Tooltip(func() string { return data.Get().tip }).Children(func() {
		ui.Text(func() string { return data.Get().glyph }).Style(s.SingleLine(true), s.FontWeight(600), s.FontFeatures("tnum"), theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.FontSize(tok.Typography.Micro), s.TextColor(data.Get().ink))
		})).AccessHidden(true)
	})
}

func (r *turnRow) icon(key string, icon *ui.SVG, hot ui.Reader[bool], fn func(FileChange)) {
	if fn == nil {
		return
	}
	text := label(key)
	b := button.IconButton(text, icon, button.Style{Variant: button.Quiet, Size: button.Compact}).
		Label(func() string { return text() + " · " + r.name.Get() }).Description(r.detail).FocusRingOffset(-1).
		Style(theme.Style(func(tok *theme.Tokens) s.Attr {
			ink := tok.Text.Muted
			if hot.Get() {
				ink = tok.Text.Secondary
			}
			return s.Of(s.TextColor(ink), s.Hover(s.Background(tok.Surface.Pressed), s.TextColor(tok.Text.Primary), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.InsetBorder())),
				s.Pressed(s.Background(tok.Selection.Surface), s.TextColor(tok.Text.Primary), s.BorderColor(tok.Border.Control)), s.FocusVisible(s.TextColor(tok.Text.Primary)))
		}))
	r.bind(b, fn)
}

func (r *turnRow) preview() {
	o := r.o
	if o.RenderPreview != nil {
		type previewKey struct {
			file     *FileChange
			revision uint64
		}
		mount.KeyedAny(func() any {
			key := previewKey{file: r.file.Get()}
			if o.Revision != nil {
				key.revision = o.Revision()
			}
			return key
		}, func(key any) { o.RenderPreview(*key.(previewKey).file) })
	} else {
		ui.DynamicOn(func() *editor.DiffState { return r.file.Get().Diff }, func(src *editor.DiffState) {
			if src == nil {
				return
			}
			diffviewer.ReadOnlyPreview(src, diffviewer.PreviewOptions{
				Height:    diffviewercore.ResolvePreviewHeight(o.PreviewHeight),
				Style:     o.Style,
				ColorMode: o.ColorMode,
				Theme:     o.Theme,
				Revision:  o.Revision,
			})
		})
	}
	ui.Show(func() bool { return r.detail.Get() != "" || r.trailing > 0 }, func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline), s.Padding(theme.SpaceMicro, 0, 0), s.Align(s.Center), s.BorderWidth(theme.BorderWidthBase, 0, 0, 0),
			theme.Style(func(tok *theme.Tokens) s.Attr { return s.BorderColor(tok.Border.Hairline) })).Children(func() {
			ui.Text(r.detail).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Muted))
			})).Tooltip(r.detail)
			if r.trailing > 0 {
				ui.Row().Style(s.Shrink(0), s.Gap(theme.SpaceMicro)).Children(func() {
					if o.OnOpenDiff != nil {
						r.bind(r.action(label("turnChangesOpenDiff"), icons.FileDiff), o.OnOpenDiff)
					}
					if o.OnOpenFile != nil {
						r.bind(r.action(label("turnChangesOpenFile"), icons.ArrowUpRight), o.OnOpenFile)
					}
				})
			}
		})
	})
}
