package iconpicker

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	edgeMargin     = 12
	panelPadding   = 8
	panelBorder    = 1
	panelGap       = 8
	panelMaxHeight = 380
	panelMaxWidth  = 344
	footerHeight   = 28
	emptyHeight    = 112
)

type popup struct {
	*field
	root     ui.Element
	search   *ui.TextInputElement
	data     *ui.Memo[*gridData]
	list     *ui.ListElement[iconRow, rowKey]
	cursor   *ui.Signal[int]
	revision uint64
	rtl      *ui.Memo[bool]
}

func (f *field) mountPanel(panel ui.Element, bounds ui.Reader[ui.Rect]) {
	o, st := f.opts, f.state
	c := ui.Current()
	win := c.Size()
	p := &popup{field: f, root: panel, cursor: ui.NewSignal(-1)}
	ui.Watch(f.value.Get, func(_, _ string) { p.revision++ })
	if st.active == "" {
		st.active = canonicalName(f.value.Peek())
	}
	catalog := ui.NewMemo(func() *Catalog {
		if cat := readers.Resolve(o.Catalog, o.CatalogFunc); cat != nil {
			return cat
		}
		return DefaultCatalog()
	})
	width := ui.NewMemo(func() float32 {
		return max(0, min(panelMaxWidth, win.Get().Width-2*edgeMargin))
	})
	innerWidth := func() float32 { return max(0, width.Get()-2*(panelPadding+panelBorder)) }
	cols := ui.NewMemo(func() int {
		usable := innerWidth() - 2*gridRingExtent(f.tokens.Get())
		return max(1, int((usable+gridCellGap)/(gridCellSize+gridCellGap)))
	})
	p.data = ui.NewMemo(func() *gridData {
		return project(catalog.Get(), st.Query.Get(), st.Category.Get(), cols.Get())
	})
	empty := ui.NewMemo(func() bool { return len(p.data.Get().names) == 0 })
	missing := ui.NewMemo(func() bool {
		v := f.value.Get()
		_, ok := catalog.Get().index[v]
		return v != "" && !ok
	})
	notice := label(o.UnavailableText, o.UnavailableTextFunc, "iconPickerUnavailable")
	metrics := ui.NewMemo(func() panelMetrics {
		tok := f.tokens.Get()
		var h float32
		if missing.Get() {
			h = c.ShapeText(notice(), s.FontSize(tok.Typography.Micro), max(1, innerWidth())).Height
		}
		_ = bounds.Get()
		return measurePanel(win.Get().Height, f.trigger.Bounds(), gridRowHeightFor(tok), h, empty.Get())
	})
	p.rtl = ui.NewMemo(func() bool {
		dir := c.Direction()
		f.trigger.Children(func() { dir = ui.Untrack(c.Direction) })
		return dir == ui.RightToLeft
	})
	ui.Watch(p.rtl.Get, func(right, _ bool) {
		if right {
			panel.Direction(ui.RightToLeft)
		} else {
			panel.Direction(ui.LeftToRight)
		}
	})
	panel.Label(f.title).Style(s.Overflow(s.Visible), s.Dynamic(func() s.Attr {
		return s.Of(s.Width(width.Get()), s.Height(metrics.Get().height))
	}))
	// A native anchored layer is capped at the room on its side. When
	// neither side fits, let the panel extend back over the trigger.
	body := ui.Column().Style(s.Position(s.Absolute), s.InsetStart(0), s.Dynamic(func() s.Attr { return s.Top(metrics.Get().top) }))
	body.MaterialFunc(func() ui.Material { return f.tokens.Get().FloatingMaterial() }).
		Style(s.Dynamic(func() s.Attr {
			return s.Of(f.tokens.Get().FloatingStyle(), s.Direction(s.Vertical), s.Padding(panelPadding),
				s.Gap(panelGap), s.Width(width.Get()), s.Height(metrics.Get().height))
		}))
	panel.ObserveInput(func(ev ui.InputEvent) {
		// The popup is a separate tree. Retire before its editor or buttons
		// see an event dispatched after the anchor became unavailable.
		if !p.act() {
			ui.Flush()
		}
	})
	panel.OnFocusLeave(func() {
		if panel.Valid() && f.panel == panel && !f.pressing && f.visible.Peek() {
			st.dismiss()
		}
	})
	panel.OnShortcut(0, ui.KeyEscape, p.cancel)
	body.Children(func() {
		p.mountSearch()
		ui.Show(missing, func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.MinHeight(0), s.NoShrink(true),
				s.Height(func() s.Length { return s.Px(metrics.Get().notice) })).Children(func() {
				ui.Text(notice).Style(s.Width(s.Fill), s.NoShrink(true), p.captionStyle())
			})
		})
		p.groupedGrid(empty)
		ui.Show(empty, func() {
			ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Overflow(s.Clip), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(label(o.EmptyText, o.EmptyTextFunc, "iconPickerEmpty")).Role(ui.RoleStatus).
					Style(s.Dynamic(func() s.Attr {
						tok := f.tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
					}))
			})
		})
		p.mountFooter()
	})
}

type panelMetrics struct{ height, notice, top float32 }

func measurePanel(window float32, bounds ui.Rect, rowHeight, notice float32, empty bool) panelMetrics {
	chrome := float32(2*(panelPadding+panelBorder) + 2*panelGap + theme.ControlHeightSmall + footerHeight)
	if notice > 0 {
		chrome += panelGap
	}
	body := gridHeaderHeight + rowHeight
	if empty {
		body = 42
	}
	below, above := window-bounds.Y-bounds.H-edgeMargin, bounds.Y-edgeMargin
	room := max(below, above)
	if room < min(panelMaxHeight, max(160, chrome+notice+body)) {
		room = window - 2*edgeMargin
	}
	height := max(0, min(panelMaxHeight, room))
	notice = min(notice, max(0, height-chrome-body))
	if empty {
		height = min(height, chrome+notice+emptyHeight)
	} else if avail := height - chrome - notice; avail >= body {
		// Reserve a sticky header and a whole number of rows at rest.
		rows := int((avail - gridHeaderHeight) / rowHeight)
		height = chrome + notice + gridHeaderHeight + float32(rows)*rowHeight
	}
	var top float32
	if below >= above {
		top = min(0, below-height)
	}
	return panelMetrics{height, notice, top}
}

func (p *popup) captionStyle() s.Attr {
	return s.Dynamic(func() s.Attr {
		t := p.tokens.Get()
		return s.Of(s.FontSize(t.Typography.Micro), s.TextColor(t.Text.Muted))
	})
}

func (p *popup) mountSearch() {
	o, query := p.opts, p.state.Query
	title := label(o.SearchLabel, o.SearchLabelFunc, "iconPickerSearch")
	ui.Row().Style(s.Width(s.Fill), s.Height(theme.ControlHeightSmall), s.NoShrink(true),
		s.Gap(theme.SpaceMicro), s.Align(s.Center)).FocusGroup(ui.Horizontal).Children(func() {
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			p.search = input.Input(query, input.Options{LabelFunc: title, PlaceholderFunc: title, Size: button.Small})
			p.search.AutoFocus()
			// A blurred editor normally keeps its last blink scheduled.
			// Release it immediately when focus moves or the panel retires.
			ui.Watch(p.search.Focused, func(on, was bool) {
				if was && !on && p.search.Valid() {
					p.search.ReadOnly(true).ReadOnly(false)
				}
			})
			ui.OnCleanup(func() {
				if p.search.Valid() {
					p.search.ReadOnly(true)
				}
			})
			p.search.OnKey(func(k ui.KeyEvent) bool {
				switch k.Key {
				case ui.KeyEnter:
					return true
				case ui.KeyEscape, ui.KeyDown:
					if ui.Untrack(p.search.Composing) {
						return true
					}
					if k.Mods != 0 {
						return false
					}
					if k.Key == ui.KeyEscape {
						p.cancel()
					} else if p.act() {
						p.highlight(max(0, p.cursor.Peek()))
					}
					return true
				}
				return false
			})
		})
		ui.Show(func() bool { return query.Get() != "" }, func() {
			clear := label(o.ClearSearchLabel, o.ClearSearchLabelFunc, "iconPickerClearSearch")
			b := button.IconButton(clear, icons.X(), button.Style{Size: button.Small, Variant: button.Quiet}).KeepFocus()
			bindClick(b, &p.revision, func() {
				if p.act() {
					query.Set("")
					p.search.Focus()
				}
			})
		})
	})
}

func (p *popup) mountFooter() {
	c := ui.Current()
	o := p.opts
	ui.Row().Style(s.Width(s.Fill), s.Height(footerHeight), s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(func() {
		reading := ui.NewMemo(func() string {
			g := p.data.Get()
			if i := p.cursor.Get(); p.list.Focused() && i >= 0 && i < len(g.names) {
				return g.names[i]
			}
			if unit := readers.Resolve(o.CountText, o.CountTextFunc); unit != "" {
				return fmt.Sprintf("%d %s", len(g.names), unit)
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "iconPickerCount", map[string]any{"count": len(g.names)})
		})
		ui.Text(reading).Role(ui.RoleStatus).Tooltip(reading).Style(p.captionStyle(), s.SingleLine(true), s.MinWidth(0), s.Grow(1))
		ui.Show(func() bool { return readers.Resolve(o.Clearable, o.ClearableFunc) && p.value.Get() != "" }, func() {
			clear := label(o.ClearLabel, o.ClearLabelFunc, "iconPickerClear")
			b := button.Button(clear, button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}})
			bindClick(b, &p.revision, func() { p.confirm("") })
		})
	})
}

func (p *popup) act() bool {
	enabled := p.enabled()
	if !p.root.Valid() || p.panel != p.root || !p.state.Open.Peek() {
		return false
	}
	if !enabled || !p.visible.Peek() {
		p.releaseFocus()
		p.state.dismiss()
		return false
	}
	return true
}

func (p *popup) cancel() {
	if p.act() {
		p.state.dismiss()
		p.trigger.Focus()
	}
}

func (p *popup) confirm(name string) {
	if !p.act() {
		return
	}
	if name == "" {
		if p.value.Peek() == "" || !ui.Untrack(func() bool { return readers.Resolve(p.opts.Clearable, p.opts.ClearableFunc) }) {
			return
		}
	} else if p.data.Peek().index(name) < 0 {
		return
	}
	p.state.active = name
	p.state.dismiss()
	p.trigger.Focus()
	if p.value.Peek() != name {
		p.value.Set(name)
		if p.opts.OnChange != nil {
			ui.Flush()
			p.opts.OnChange(name)
		}
	}
}
