package gallery

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const paginationBasePage = 630

var paginationIDs = [2]string{
	"pagination-pages",
	"pagination-load-more",
}

var paginationKeys = [2]string{
	"catalog_pagination_pages",
	"catalog_pagination_load_more",
}

type paginationFamily struct {
	Forms, Modules, Previews [2]paginationDemo
}

type paginationDemo struct {
	Page, PageCount         *ui.Signal[int]
	Disabled, Reduced, Busy *ui.Signal[bool]
	StatusPage, Loaded      *ui.Signal[int]
	KnownTotal, More        *ui.Signal[bool]

	code exampleCodeCache
}

type paginationCodeKey struct {
	Index      int
	Language   string
	Page       int
	PageCount  int
	Disabled   bool
	Reduced    bool
	StatusPage int
	Loaded     int
	KnownTotal bool
	More       bool
	Busy       bool
	HasMore    bool
}

func (d *paginationDemo) ensureInit(index int) {
	if d.Page != nil {
		return
	}
	d.Page, d.PageCount = ui.NewSignal(2), ui.NewSignal(6)
	d.Disabled, d.Reduced, d.Busy = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	d.StatusPage, d.Loaded = ui.NewSignal(1), ui.NewSignal(10)
	d.KnownTotal, d.More = ui.NewSignal(false), ui.NewSignal(true)
}

func (d *paginationDemo) hasMore() bool {
	if d.More.Get() {
		return d.Loaded.Get() < 30
	}
	return d.StatusPage.Get() < 3
}

func (d *paginationDemo) resetLoadMore() {
	d.StatusPage.Set(1)
	d.Loaded.Set(10)
	d.More.Set(true)
	d.KnownTotal.Set(false)
	d.Busy.Set(false)
}

func (d *paginationDemo) next() {
	if !d.hasMore() || d.Busy.Peek() {
		return
	}
	if d.More.Peek() {
		d.Loaded.Set(min(d.Loaded.Peek()+10, 30))
		d.StatusPage.Set((d.Loaded.Peek() + 9) / 10)
	} else {
		d.StatusPage.Set(d.StatusPage.Peek() + 1)
		d.Loaded.Set(max(d.Loaded.Peek(), d.StatusPage.Peek()*10))
	}
}

func paginationFormState(s *State, index int) *paginationDemo {
	if s.Browser.ModuleStageOnly {
		return &s.Paginations.Modules[index]
	}
	return &s.Paginations.Forms[index]
}

func renderPaginationStage(d *paginationDemo, index int) {
	c := ui.Current()
	d.ensureInit(index)
	if index == 0 {
		tok := theme.TokensOf()
		ui.Column().Style(style.Width(style.Fill), style.MinHeight(124), style.Align(style.Center), style.Justify(style.Center), style.Gap(20)).Children(func() {
			ui.Text(func() string {
				count := d.PageCount.Get()
				page := min(max(d.Page.Get(), 1), max(count, 1))
				return galleryText(c.Locale(), "paginationDemoShowing", map[string]any{
					"start": (page-1)*10 + 1, "end": page * 10, "total": count * 10,
				})
			}).Style(paintutil.CaptionSize(tok), style.FontFeatures("tnum"), style.TextColor(style.Palette.TextMuted))
			galleryWithReduced(d.Reduced.Get, func() {
				table.PageNav(d.Page.Get, d.PageCount.Get, table.PageNavOptions{
					Busy:         d.Busy.Get,
					OnPageChange: func(next int) { d.Page.Set(next) },
				}).Disabled(d.Disabled.Get)
			})
		})
		return
	}
	ui.Column().Style(style.Width(style.Fill), style.MinHeight(92), style.Justify(style.Center)).Children(func() {
		ui.DynamicOn(d.More.Get, func(more bool) {
			table.Pagination(table.PageOptions{
				Page:     d.StatusPage.Get,
				PageSize: func() int { return 10 },
				Loaded:   d.Loaded.Get,
				Total: func() int {
					if d.KnownTotal.Get() {
						return 30
					}
					return -1
				},
				HasMore:    d.hasMore,
				More:       more,
				Busy:       d.Busy.Get,
				OnPrevious: func() { d.StatusPage.Set(max(1, d.StatusPage.Peek()-1)) },
				OnNext:     d.next,
			})
		})
	})
}

func renderPaginationSettings(d *paginationDemo, index int) {
	c := ui.Current()
	d.ensureInit(index)
	lang := c.Locale()
	if index == 0 {
		pageCountID := ui.NewSignal(strconv.Itoa(d.PageCount.Peek()))
		ui.Watch(d.PageCount.Get, func(n, _ int) { pageCountID.Set(strconv.Itoa(n)) })
		ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(16)).Children(func() {
			galleryWithReduced(d.Reduced.Get, func() {
				segmented.Segmented(pageCountID, []segmented.SegmentOption{
					{ID: "3", Label: galleryText(lang, "paginationDemoPresetPages", map[string]any{"count": 3})},
					{ID: "6", Label: galleryText(lang, "paginationDemoPresetPages", map[string]any{"count": 6})},
					{ID: "12", Label: galleryText(lang, "paginationDemoPresetPages", map[string]any{"count": 12})},
					{ID: "50", Label: galleryText(lang, "paginationDemoPresetPages", map[string]any{"count": 50})},
				}, segmented.Options{
					Label: prop.Str(galleryText(lang, "catalog_pagination_pages_name")),
					Size:  button.Small,
					OnChange: func(id string) {
						if preset, err := strconv.Atoi(id); err == nil && preset > 0 {
							d.PageCount.Set(preset)
							d.Page.Set(min(max(d.Page.Peek(), 1), preset))
						}
					},
				})
			})

			ui.Row().Key("jump-actions").Style(style.Align(style.Center), style.Gap(6)).Children(func() {
				button.StyleButton(ui.Button(galleryText(lang, "paginationDemoJumpFirst")), button.Style{
					Size:    button.Small,
					Variant: button.Neutral,
				}).Disabled(func() bool { return d.Page.Get() <= 1 }).OnClick(func() { d.Page.Set(1) })

				button.StyleButton(ui.Button(galleryText(lang, "paginationDemoJumpLast")), button.Style{
					Size:    button.Small,
					Variant: button.Neutral,
				}).Disabled(func() bool { return d.Page.Get() >= d.PageCount.Get() }).OnClick(func() { d.Page.Set(d.PageCount.Peek()) })
			})

			ui.Row().Key("page-flags").Style(style.Wrap(true), style.Align(style.Center), style.Gap(12)).Children(func() {
				checkbox.Checkbox(d.Disabled, checkbox.Options{
					Label: prop.Str(galleryText(lang, "paginationDemoDisabled")),
				})

				checkbox.Checkbox(d.Busy, checkbox.Options{
					Label: prop.Str(galleryText(lang, "paginationDemoBusy")),
				})

				checkbox.Checkbox(d.Reduced, checkbox.Options{
					Label: prop.Str(galleryText(lang, "paginationDemoReduceMotion")),
				})
			})
		})
		return
	}

	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(16)).Children(func() {
		ui.Row().Key("load-mode-actions").Style(style.Wrap(true), style.Align(style.Center), style.Gap(6)).Children(func() {
			modeLabel := func() string {
				if d.More.Get() {
					return galleryText(lang, "paginationDemoModeCursor")
				}
				return galleryText(lang, "paginationDemoModeAppend")
			}
			totalLabel := func() string {
				if d.KnownTotal.Get() {
					return galleryText(lang, "paginationDemoTotalUnknown")
				}
				return galleryText(lang, "paginationDemoTotalKnown")
			}
			action := button.Style{Size: button.Small, Variant: button.Neutral}
			button.StyleButton(ui.Button(modeLabel), action).OnClick(toggleFlag(d.More))
			button.StyleButton(ui.Button(totalLabel), action).OnClick(toggleFlag(d.KnownTotal))
		})

		ui.Row().Key("load-mode-flags").Style(style.Wrap(true), style.Align(style.Center), style.Gap(12)).Children(func() {
			checkbox.Checkbox(d.Busy, checkbox.Options{
				Label: prop.Str(galleryText(lang, "paginationDemoBusy")),
			})

			button.StyleButton(ui.Button(galleryText(lang, "paginationDemoReset")), button.Style{
				Size:    button.Small,
				Variant: button.Quiet,
			}).OnClick(func() {
				d.resetLoadMore()
			})
		})
	})
}

func (d *paginationDemo) source(index int, language string) string {
	d.ensureInit(index)
	key := paginationCodeKey{
		Index:      index,
		Language:   language,
		Page:       d.Page.Get(),
		PageCount:  d.PageCount.Get(),
		Disabled:   d.Disabled.Get(),
		Reduced:    d.Reduced.Get(),
		StatusPage: d.StatusPage.Get(),
		Loaded:     d.Loaded.Get(),
		KnownTotal: d.KnownTotal.Get(),
		More:       d.More.Get(),
		Busy:       d.Busy.Get(),
		HasMore:    d.hasMore(),
	}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.store(key, buildPaginationCode(d, index))
}

func buildPaginationCode(d *paginationDemo, index int) string {
	if index == 0 {
		busyExpr := "prop.False"
		if d.Busy.Get() {
			busyExpr = "prop.True"
		}
		call := fmt.Sprintf(`table.PageNav(page, %d, table.PageNavOptions{
	Busy:         %s,
	OnPageChange: func(next int) {
		page.Set(next)
	},
}).Disabled(%t)`, d.PageCount.Get(), busyExpr, d.Disabled.Get())
		if d.Reduced.Get() {
			call = fmt.Sprintf("theme.WithReducedMotion(ui.NewSignal(true), func() {\n\t%s\n})", call)
		}
		return fmt.Sprintf("page := ui.NewSignal(%d)\n%s", d.Page.Get(), call)
	}
	total := -1
	if d.KnownTotal.Get() {
		total = 30
	}
	return fmt.Sprintf(`page := ui.NewSignal(%d)
loaded := ui.NewSignal(%d)
busy := ui.NewSignal(%t)
const pageSize, available = 10, 30
const appendMode = %t

table.Pagination(table.PageOptions{
    Page:     page.Get,
    PageSize: func() int { return pageSize },
    Loaded:   loaded.Get,
    Total:    func() int { return %d },
    HasMore: func() bool {
        if appendMode {
            return loaded.Get() < available
        }
        return page.Get()*pageSize < available
    },
    More: appendMode,
    Busy: busy.Get,
    OnPrevious: func() {
        page.Set(max(1, page.Peek()-1))
    },
    OnNext: func() {
        if appendMode {
            count := min(available, loaded.Peek()+pageSize)
            loaded.Set(count)
            page.Set((count+pageSize-1)/pageSize)
        } else {
            next := page.Peek() + 1
            page.Set(next)
            loaded.Set(max(loaded.Peek(), next*pageSize))
        }
    },
})`, d.StatusPage.Get(), d.Loaded.Get(), d.Busy.Get(), d.More.Get(), total)
}

func paginationCatalogEntry(index int) CatalogEntry {
	id := paginationIDs[index]
	key := paginationKeys[index]
	return CatalogEntry{
		Index:            paginationBasePage + index,
		ID:               id,
		Name:             galleryText("zh-Hans", key+"_name"),
		ShortName:        galleryText("zh-Hans", key+"_short"),
		Purpose:          galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup:  "基础控件",
		NavigationModule: "分页",
		Category:         "导航",
		Topic:            "pagination",
		Guide:            "table",
		sourceFile:       "pagination.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		customRender: func(s *State, _ demoSize) {
			renderPaginationStage(&s.Paginations.Previews[index], index)
		},
		sections: func(s *State) documentDetail {
			d := paginationFormState(s, index)
			return documentDetail{
				Stages: []documentStage{{
					ID:       "usage",
					Title:    galleryText(s.locale, key+"_name"),
					Preview:  func(_ float32) { renderPaginationStage(d, index) },
					Settings: func() { renderPaginationSettings(d, index) },
				}},
				BuildCode: func() string { return d.source(index, s.locale) },
			}
		},
	}
}
