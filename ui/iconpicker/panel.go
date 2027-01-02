package iconpicker

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	list     *ui.ListElement[string, string]
	cursor   *ui.Signal[int]
	revision uint64
	rtl      ui.Reader[bool]

	pendingHighlight string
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
		if o.Catalog != nil {
			if cat := o.Catalog(); cat != nil {
				return cat
			}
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
	query := readers.MemoFunc(func() searchmatch.Query {
		return searchmatch.Compile(st.Query.Get(), searchmatch.ModeTokens)
	}, nil)
	filtered := readers.Memo(func() *candidates {
		return filterIcons(catalog.Get(), query.Get(), st.Category.Get())
	})
	p.data = ui.NewMemo(func() *gridData {
		return filtered.Get().layout(cols.Get())
	})
	empty := ui.NewMemo(func() bool { return len(p.data.Get().names) == 0 })
	missing := ui.NewMemo(func() bool {
		v := f.value.Get()
		_, ok := catalog.Get().index[v]
		return v != "" && !ok
	})
	notice := labelProp(o.UnavailableText, "iconPickerUnavailable")
	noticeHeight := ui.NewMemo(func() float32 {
		if !missing.Get() {
			return 0
		}
		return c.ShapeText(notice(), s.FontSize(f.tokens.Get().Typography.Micro), max(1, innerWidth())).Height
	})
	metrics := ui.NewMemoFunc(func() *panelMetrics {
		tok := f.tokens.Get()
		h := noticeHeight.Get()
		_ = bounds.Get()
		m := measurePanel(win.Get().Height, f.trigger.Bounds(), gridRowHeightFor(tok), h, empty.Get())
		return &m
	}, func(a, b *panelMetrics) bool { return *a == *b })

	dir := mount.WatchDirection(c, f.trigger)
	mount.MirrorDirection(panel, dir)
	p.rtl = mount.WatchRTL(c, f.trigger)

	panel.Label(f.title).Style(
		s.Overflow(s.Visible),
		s.Width(width.Get),
		s.Height(func() float32 { return metrics.Get().height }),
	)
	// A native anchored layer is capped at the room on its side. When
	// neither side fits, let the panel extend back over the trigger.
	body := paintutil.FloatingSurface(ui.Column(), f.tokens).Style(
		s.Position(s.Absolute),
		s.InsetStart(0),
		s.Top(func() float32 { return metrics.Get().top }),
		s.Direction(s.Vertical),
		s.Padding(panelPadding),
		s.Gap(panelGap),
		s.Width(width.Get),
		s.Height(func() float32 { return metrics.Get().height }),
	)
	mount.ObserveInput(panel, func(_ ui.InputEvent) {
		// The popup is a separate tree. Retire before its editor or buttons
		// see an event dispatched after the anchor became unavailable.
		p.act()
	})
	panel.OnFocusLeave(func() {
		if panel.Valid() && f.panel == panel && !f.pressing && f.gate.Peek().CanAct() {
			st.dismiss()
		}
	})
	panel.OnShortcut(0, ui.KeyEscape, func() { p.cancel() })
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
				ui.Text(labelProp(o.EmptyText, "iconPickerEmpty")).Role(ui.RoleStatus).
					Style(paintutil.Caption(f.tokens))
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
	// Keep one line readable even if the grid has to show a partial row.
	available := max(0, height-chrome)
	notice = min(notice, available, max(theme.ControlHeightSmall/2, available-body))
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
	return paintutil.MicroCaption(p.tokens)
}

func (p *popup) mountSearch() {
	o, query := p.opts, p.state.Query
	title := labelProp(o.SearchLabel, "iconPickerSearch")
	ui.Row().Style(s.Width(s.Fill), s.Height(theme.ControlHeightSmall), s.NoShrink(true),
		s.Gap(theme.SpaceMicro), s.Align(s.Center)).FocusGroup(ui.Horizontal).Children(func() {
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			p.search = input.Input(query, input.Options{Label: title, Placeholder: title, Size: button.Small})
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
			clear := labelProp(o.ClearSearchLabel, "iconPickerClearSearch")
			b := button.IconButton(clear, icons.X(), button.Style{Size: button.Small, Variant: button.Quiet}).KeepFocus()
			p.bindButton(b, &p.revision, func() {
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
			if unit := prop.ReadText(o.CountText); unit != "" {
				return fmt.Sprintf("%d %s", len(g.names), unit)
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "iconPickerCount", map[string]any{"count": len(g.names)})
		})
		ui.Text(reading).Role(ui.RoleStatus).Tooltip(reading).Style(p.captionStyle(), s.SingleLine(true), s.MinWidth(0), s.Grow(1))
		if o.Clearable {
			ui.Show(func() bool { return p.value.Get() != "" }, func() {
				clear := labelProp(o.ClearLabel, "iconPickerClear")
				b := button.Button(clear, button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}})
				handoff := mount.HandoffOnRemoval{Candidates: func() []ui.Element {
					if !p.act() {
						return nil
					}
					return []ui.Element{p.search.Element}
				}}
				handoff.Watch(b)
				p.bindButton(b, &p.revision, func() { p.confirm("") })
			})
		}
	})
}

func (p *popup) act() bool {
	enabled := p.enabled()
	if !p.root.Valid() || p.panel != p.root || !p.state.Open.Peek() {
		return false
	}
	if !enabled {
		p.releaseFocus()
		p.state.dismiss()
		return false
	}
	return true
}

func (f *field) windowHasFocus() bool {
	if f.c == nil {
		return false
	}
	root := f.c.Root()
	return (root.Valid() && ui.Untrack(root.FocusWithin)) || f.c.FocusInOverlay() || f.c.FocusTakesText()
}

func (f *field) restoreTriggerFocus() {
	if !f.alive || f.state.Open.Peek() || !f.trigger.Valid() || !f.enabled() {
		return
	}
	if !f.windowHasFocus() {
		f.trigger.Focus(ui.FocusOptions{PreventScroll: true})
	}
}

func (p *popup) cancel() {
	if p.act() {
		p.escape.Take()
		p.state.dismiss()
		p.restoreTriggerFocus()
	}
}

func (p *popup) confirm(name string) {
	if !p.act() {
		return
	}
	prevVal := p.value.Peek()
	if name == "" {
		if prevVal == "" || !p.opts.Clearable {
			return
		}
	} else if p.data.Peek().index(name) < 0 {
		return
	}
	p.state.dismiss()
	if !p.enabled() || !p.alive || !p.trigger.Valid() {
		return
	}
	if !p.windowHasFocus() {
		p.trigger.Focus(ui.FocusOptions{PreventScroll: true})
		if !p.enabled() || !p.alive || !p.trigger.Valid() {
			return
		}
	}
	if !p.windowHasFocus() || p.state.Open.Peek() || p.value.Peek() != prevVal {
		return
	}
	if name != "" && !p.catalogContains(name) {
		return
	}
	p.state.active = name
	if prevVal != name {
		if name != "" && p.trigger.Valid() {
			p.confirmPulse()
		}
		p.value.Set(name)
		if p.opts.OnChange != nil {
			ui.Flush()
			p.opts.OnChange(name)
		}
	}
}
