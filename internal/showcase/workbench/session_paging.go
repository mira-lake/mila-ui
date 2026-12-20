package workbench

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func pagingSessionTitle(locale string) string {
	return wbText(locale, "按需加载 · 10,000 轮", "Lazy loading · 10,000 turns")
}

// The two interactive examples precede the paged messages. Show the same
// one-based positions as the prompt numbers, including the short tail.
type pageSpan struct{ first, last int }

func spanOf(p sessionPage) pageSpan {
	return pageSpan{p.start + 3, p.start + 2 + len(p.rows)}
}

func (p pageSpan) text() string {
	if p.first == 0 {
		return ""
	}
	if p.first == p.last {
		return fmt.Sprintf("%d", p.first)
	}
	return fmt.Sprintf("%d–%d", p.first, p.last)
}

// Only the paging example observes the cache. Keep positions and counters,
// never references to rows or replies that could prevent eviction.
type pagingSnapshot struct {
	spans                                   [sessionPageLimit]pageSpan
	evicted                                 pageSpan
	cached, pages, loaded, reads, evictions int
}

type pagingDemo struct {
	current pagingSnapshot
	visible *ui.Signal[pagingSnapshot]
	scroll  *ui.ScrollState
	pending bool
}

func newPagingDemo() *pagingDemo {
	return &pagingDemo{visible: ui.NewSignal(pagingSnapshot{})}
}

func (d *pagingDemo) evicted(p sessionPage) {
	d.current.evicted = spanOf(p)
	d.current.evictions++
}

// A direct jump can reuse an already mounted row without a layout pass.
func (d *pagingDemo) reuse() {
	if !d.pending && d.current.loaded != 0 {
		d.current.loaded = 0
		d.visible.Set(d.current)
	}
}

func (d *pagingDemo) observe(pages []sessionPage, loaded int) {
	if loaded == 0 && (d.pending || d.current.loaded == 0) && d.current.spans[0] == spanOf(pages[0]) {
		return
	}
	// One placement can read two pages and then reuse an earlier row.
	// Count all new rows until publication, including on boundary jumps.
	if !d.pending {
		d.current.loaded = 0
		d.pending = true
		ui.Current().Post(d.publish)
	}
	if loaded != 0 {
		d.current.loaded += loaded
		d.current.reads++
	}
	d.current.cached, d.current.pages = 0, len(pages)
	for i, p := range pages {
		d.current.spans[i] = spanOf(p)
		d.current.cached += len(p.rows)
	}
}

func (d *pagingDemo) publish() {
	d.pending = false
	// While following the tail, layout can mount more rows as the window
	// settles. Keep the read result until the reader moves or a page changes.
	last := d.visible.Peek()
	unchanged := d.current.reads == last.reads && d.current.spans == last.spans
	if unchanged && d.scroll != nil && d.scroll.Y() >= d.scroll.MaxY()-0.5 {
		d.current.loaded = last.loaded
		return
	}
	d.visible.Set(d.current)
}

func (v pagingSnapshot) result(locale string) string {
	if v.pages == 0 {
		return wbText(locale, "按需加载", "Lazy loading")
	}
	if v.loaded == 0 {
		return wbText(locale, "复用缓存", "Cache hit")
	}
	return fmt.Sprintf(wbText(locale, "读入 %d 条", "Loaded %d"), v.loaded)
}

func (d *pagingDemo) render(state *sessionViewState, locale string, owner *sessionMount) {
	stats := d.visible.Get
	d.scroll = state.canvas.Scroll
	header := ui.Column().Key("session-paging").Style(s.Width(s.Fill), s.NoShrink(true), s.MinWidth(0),
		s.Gap(theme.SpaceTight), s.Padding(theme.SpaceControl, theme.SpaceGroup))
	size := header.Size()
	narrow := ui.NewMemo(func() bool {
		w := size.Get().Width
		return w > 0 && w < 2*shellConversationMin
	})
	// Change arrangement only on resize. Larger numbers must never bump
	// controls to another line and move the transcript during a jump.
	line := func(content func()) {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.SpaceTight), s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.When(narrow, s.Direction(s.Vertical), s.Align(s.Start), s.Justify(s.Start))).Children(content)
	}
	header.Children(func() {
		line(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(theme.SpaceControl)).Children(func() {
				badge.Badge(badge.Options{
					Subtle: true,
					Text:   func() string { return stats().result(locale) },
					Tone: func() badge.Tone {
						if stats().loaded == 0 {
							return badge.Success
						}
						return badge.Accent
					},
				}).Key("paging-result")
				ui.Text(func() string {
					v := stats()
					return fmt.Sprintf(wbText(locale, "缓存 %d 条 · %d/%d 页", "%d cached · %d/%d pages"), v.cached, v.pages, sessionPageLimit)
				}).Key("paging-size").Style(wbStyle(wbRecipeSecondaryCaption))
			})
			renderPagingShortcuts(state, locale, owner)
		})
		line(func() {
			ui.Row().Key("paging-spans").Style(s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
				for i := range sessionPageLimit {
					badge.Badge(badge.Options{
						Text:   func() string { return stats().spans[i].text() },
						Subtle: true,
						Tone: func() badge.Tone {
							if i == 0 {
								return badge.Accent
							}
							return badge.Neutral
						},
					}).Key(fmt.Sprintf("paging-slot-%d", i))
				}
			})
			ui.Text(func() string {
				v := stats()
				return fmt.Sprintf(wbText(locale, "每页 %d 条 · 读取 %d 次 · 移出 %d 页", "%d per page · Reads %d · Evicted %d"), sessionPageSize, v.reads, v.evictions)
			}).Key("paging-activity").Style(wbStyle(wbRecipeSecondaryCaption)).Tooltip(func() string {
				if last := stats().evicted; last.first != 0 {
					return wbText(locale, "上次移出 ", "Last evicted ") + last.text()
				}
				return ""
			})
		})
	})
	divider.Divider(divider.Options{Decorative: true})
}

func renderPagingShortcuts(state *sessionViewState, locale string, owner *sessionMount) {
	ui.Row().Style(s.Align(s.Center), s.Gap(theme.SpaceTight), s.Wrap(true), s.MinWidth(0), s.MaxWidth(s.Percent(100))).Children(func() {
		ui.Text(wbText(locale, "跳到", "Jump to")).Style(wbStyle(wbRecipeMutedCaption))
		for _, round := range []int{42, 1024, 8888} {
			jump := button.Button(fmt.Sprintf("#%d", round), button.Options{Style: button.Style{Size: button.Compact}})
			jump.Key(fmt.Sprintf("paging-jump-%d", round)).OnClick(func() {
				if state.mounted == owner {
					state.navigate(messageAnchor(round - 2))
				}
			})
		}
		button.Button(wbText(locale, "最新", "Latest"), button.Options{
			Style: button.Style{Size: button.Compact}, Icon: icons.ArrowDownToLine,
		}).Key("paging-latest").OnClick(func() {
			if state.mounted == owner {
				state.showLatest(messageAnchor(state.transcript.count()))
			}
		})
	})
}
