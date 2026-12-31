package notificationcenter

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func itemTone(status *theme.StatusTokens, tone Tone) theme.Tone {
	switch tone {
	case Success:
		return status.Success
	case Warning:
		return status.Warning
	case Danger:
		return status.Danger
	default:
		return status.Neutral
	}
}

func readIcon(read bool) *ui.SVG {
	if read {
		return icons.Mail()
	}
	return icons.Check()
}

func rowDescription(unread string, it *Item) string {
	var parts [3]string
	n := 0
	if !it.Read && unread != "" {
		parts[n] = unread
		n++
	}
	if it.Preview != "" {
		parts[n] = it.Preview
		n++
	}
	if it.Time != "" {
		parts[n] = it.Time
		n++
	}
	return strings.Join(parts[:n], " · ")
}

type rowView struct {
	root, disclosure, view ui.Element
	item                   *ui.Memo[*Item]
}

var rowTransition = &ui.Transition{Position: true, Animation: ui.Animation{Duration: theme.DurationNormal}, ExitDuration: 100 * time.Millisecond}

func (v *inbox) rowMotion(presence s.Attr) s.Attr {
	return s.Dynamic(func() s.Attr {
		if v.reduced.Get() || v.moving.Get() > 0 {
			return ui.Animate(nil)
		}
		return s.Of(ui.Animate(rowTransition), presence)
	})
}

func (v *inbox) renderRow(r *rowState, enter bool) {
	var last *Item
	row := &rowView{item: ui.NewMemo(func() *Item {
		if e := v.state.snapshot.Get().rows[r.id]; e.row == r && e.item != nil {
			last = e.item
			return e.item
		}
		if last != nil {
			return last
		}
		return &Item{}
	})}
	v.rows[r] = row
	ui.OnCleanup(func() {
		delete(v.rows, r)
		last = nil
		row.root = ui.Element{}
		row.disclosure = ui.Element{}
		row.view = ui.Element{}
	})
	item := row.item.Get
	title := func() string { return item().Title }
	hover := ui.NewSignal(false)
	root := ui.Column().Role(ui.RoleGroup).Label(title).OnHover(hover.Set)
	row.root = root
	var entry s.Attr
	if enter {
		entry = s.Enter(s.Y(4), s.Opacity(0))
	}
	root.Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(10, 12), s.Gap(0), s.BorderWidth(1), s.BorderColor(s.Transparent),
		theme.Style(func(t *theme.Tokens) s.Attr {
			if r.expanded.Get() {
				return t.PanelStyle()
			}
			a := s.Radius(t.Radius.Card)
			if hover.Get() || root.FocusWithin() {
				return s.Of(a, s.Background(t.Surface.Hover), s.BorderColor(t.Border.Hairline))
			}
			return a
		}), v.rowMotion(s.Of(s.Exit(s.Opacity(0)), entry)))
	available := func() bool {
		_, ok := v.state.visible(r)
		return ok && root.Valid() && v.live()
	}
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
			b := button.StyleFace(ui.ButtonBase(), button.Style{Variant: button.Quiet}).
				Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(38), s.Padding(0), s.Gap(12), s.Align(s.Center), s.Background(s.Transparent), s.BorderWidth(0), s.Pressed(s.Scale(1))).
				Label(title).Description(func() string {
				it := item()
				unread := ""
				if !it.Read {
					unread = v.labels.Get().unread
				}
				return rowDescription(unread, it)
			}).Expanded(r.expanded)
			row.disclosure = b
			bindActivate(b, true, nil, available, func() {
				expand := !r.expanded.Peek()
				v.reveal = nil
				r.expanded.Set(expand)
				if expand {
					v.reveal = r
					v.final = false
					v.follow.Start()
				}
			})
			b.Children(func() { v.renderHeader(item, r.expanded) })
			toolbar := ui.Row().Style(s.Position(s.Absolute), s.InsetEnd(func() float32 {
				if item().Time != "" {
					return 56
				}
				return 4
			}), s.Dynamic(func() s.Attr {
				if r.expanded.Get() {
					return s.Top(4)
				}
				return s.Of(s.Top(s.Percent(50)), s.TranslatePercent(0, -50))
			}),
				s.Gap(2), s.Padding(2), s.Align(s.Center), theme.Style(func(t *theme.Tokens) s.Attr {
					return s.Of(s.Radius(t.Radius.Control), s.Background(t.Surface.Raised), s.BorderWidth(1), s.BorderColor(t.Border.Subtle), t.Shadow.Card.Attr())
				})).DimDisabled(false)
			visible := overlay.ApplyActionReveal(root, toolbar, overlay.ActionRevealOptions{HoveredReader: hover, ReduceMotion: true})
			toolbar.AccessHidden(func() bool { return !visible.Get() })
			toolbar.Children(func() {
				v.renderActions(r, row, func() bool { return visible.Peek() && available() })
			})
		})
		ui.Show(func() bool { return item().Detail != "" }, func() { v.renderDetail(r, item) })
	})
}

func (v *inbox) renderHeader(item func() *Item, expanded ui.Reader[bool]) {
	tone := func(t *theme.Tokens) theme.Tone { return itemTone(&t.Status, item().Tone) }
	ui.Box().Style(s.Size(32), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), theme.Style(func(t *theme.Tokens) s.Attr {
		if item().Read {
			return s.Of(s.Background(t.Surface.Inset), s.BorderWidth(1), s.BorderColor(t.Border.Hairline), s.Radius(t.Radius.Control))
		}
		return s.Of(t.ToneSurfaceStyle(tone(t), false), s.Radius(t.Radius.Control))
	})).AccessHidden(true).Children(func() {
		ui.Icon(func() *ui.SVG {
			if glyph := item().Icon; glyph != nil {
				return glyph
			}
			return icons.Bell()
		}).Style(s.Size(16), s.TextColor(func() s.Color { return tone(v.tokens.Get()).Mark }))
	})
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(func() string { return item().Title }).Style(s.MinWidth(0), s.Shrink(1), s.SingleLine(func() bool { return !expanded.Get() }), theme.Style(func(t *theme.Tokens) s.Attr {
				if item().Read {
					return s.Of(s.FontSize(t.Typography.Label), s.FontWeight(400), s.TextColor(t.Text.Secondary))
				}
				return s.Of(s.FontSize(t.Typography.Label), s.FontWeight(600), s.TextColor(t.Text.Primary))
			}))
			ui.Box().Style(s.Size(6), s.Radius(theme.RadiusPill), s.NoShrink(true),
				s.Background(func() s.Color { return v.tokens.Get().Selection.Mark })).Hidden(func() bool { return item().Read }).AccessHidden(true)
		})
		ui.Text(func() string { return item().Preview }).Hidden(func() bool { return item().Preview == "" }).
			Style(s.SingleLine(true), s.MinWidth(0), theme.Style(func(t *theme.Tokens) s.Attr {
				ink := t.Text.Secondary
				if item().Read {
					ink = t.Text.Muted
				}
				return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(ink))
			}))
	})
	ui.Box().Style(s.Size(84, 24), s.NoShrink(true)).Hidden(func() bool { return !expanded.Get() }).AccessHidden(true)
	ui.Text(func() string { return item().Time }).Hidden(func() bool { return item().Time == "" }).
		Style(s.Width(48), s.NoShrink(true), s.SingleLine(true), s.TextAlign(s.End), s.Dynamic(func() s.Attr {
			if expanded.Get() {
				return s.Of(s.AlignSelf(s.Start), s.MarginTop(10))
			}
			return s.Attr{}
		}), paintutil.MicroSize(v.tokens), paintutil.MutedText(v.tokens))
}

func (v *inbox) renderActions(r *rowState, row *rowView, available func() bool) {
	item := row.item.Get
	// A retained row can keep focus after its actions scroll out of view.
	canAct := func(b ui.Element) func() bool { return func() bool { return !b.Shown().Empty() && available() } }
	icon := func(label func() string, glyph func() *ui.SVG, disabled func() bool) ui.Element {
		face := v.quiet()
		face.IconOnly = true
		return button.Button(label, button.Options{Style: face, Icon: glyph}).Disabled(disabled).Style(s.Size(24), s.Padding(0), theme.Style(func(t *theme.Tokens) s.Attr {
			return s.Of(s.Radius(t.Radius.Control), s.TextColor(t.Text.Muted),
				s.Hover(s.TextColor(t.Text.Primary)), s.Focused(s.TextColor(t.Text.Primary)), s.Disabled(s.TextColor(t.Disabled.Icon)))
		}))
	}
	noIntent := func() bool { return v.opts.OnIntent == nil }
	mark := icon(func() string {
		if item().Read {
			return v.labels.Get().markUnread
		}
		return v.labels.Get().markRead
	}, func() *ui.SVG { return readIcon(item().Read) }, noIntent)
	bindActivate(mark, true, func() uint64 {
		return v.state.snapshot.Peek().rows[r.id].readRevision
	}, canAct(mark), v.clicks.Guard(mark, rowActionKey{rowKey: r.key}, func() bool {
		if current, ok := v.state.visible(r); ok && !noIntent() {
			v.opts.OnIntent(Intent{IDs: []string{r.id}, Read: !current.Read})
			return true
		}
		return false
	}))
	dismiss := icon(func() string { return v.labels.Get().dismiss }, icons.X, noIntent)
	bindActivate(dismiss, true, nil, canAct(dismiss), v.clicks.Guard(dismiss, rowActionKey{rowKey: r.key, remove: true}, func() bool {
		if !noIntent() {
			v.opts.OnIntent(Intent{IDs: []string{r.id}, Remove: true})
			return true
		}
		return false
	}))
	row.view = icon(func() string {
		if action := item().Action; action != "" {
			return action
		}
		return v.labels.Get().view
	}, icons.ArrowUpRight, func() bool { return v.opts.OnAction == nil || item().Action == "" })
	bindActivate(row.view, true, nil, canAct(row.view), func() {
		if it, ok := v.state.visible(r); ok && it.Action != "" && v.opts.OnAction != nil {
			v.opts.OnAction(r.id)
		}
	})
}

func (v *inbox) renderDetail(r *rowState, item func() *Item) {
	initial := float32(0)
	if r.expanded.Peek() {
		initial = 1
	}
	progress := ui.NewAnimated(initial, ui.Animation{Duration: theme.DurationNormal})
	moving := false
	setMoving := func(on bool) {
		if moving == on {
			return
		}
		moving = on
		delta := -1
		if on {
			delta = 1
		}
		v.moving.Set(v.moving.Peek() + delta)
	}
	ui.OnCleanup(func() { setMoving(false); progress.Stop() })
	readers.WatchInt(func() int {
		bits := 0
		if r.expanded.Get() {
			bits |= 1
		}
		if v.reduced.Get() {
			bits |= 2
		}
		return bits
	}, func(next, _ int) {
		target := float32(0)
		if next&1 != 0 {
			target = 1
		}
		if next&2 != 0 {
			progress.Jump(target)
		} else {
			progress.Set(target)
		}
		setMoving(!progress.Settled())
	})
	readers.WatchBool(progress.Settled, func(done, _ bool) { setMoving(!done) })
	hidden := func() bool { return !r.expanded.Get() }
	ui.Show(func() bool { return r.expanded.Get() || progress.Get() > 0 }, func() {
		clip := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.Clip), s.NoShrink(true)).Disabled(hidden).DimDisabled(false).AccessHidden(hidden)
		clip.Children(func() {
			inner := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Padding(8, 0, 2, 0), s.PaddingStart(44), s.PaddingEnd(4),
				ui.LiveOpacity(func() float32 { return min(1, progress.Get()*1.5) }))
			inner.Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(1, 0), s.PaddingStart(10),
					s.BorderWidth(s.Pad(0, 0, 0, 2).Logical()), s.BorderColor(func() s.Color { return itemTone(&v.tokens.Get().Status, item().Tone).Border })).Children(func() {
					ui.Text(func() string { return item().Detail }).Style(s.LineHeight(1.6), paintutil.SecondaryCaption(v.tokens)).Selectable()
				})
			})
			clip.Style(s.Dynamic(func() s.Attr {
				if progress.Get() >= 1 {
					return s.Attr{}
				}
				return s.Height(progress.Get() * inner.Size().Get().Height)
			}))
		})
	})
}
