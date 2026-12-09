package gallery

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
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
	Initialized bool

	// Pagination-01 (bounded 1-based page navigation)
	Page      int
	PageCount int
	Disabled  bool
	Reduced   bool

	// Pagination-02 (unknown/known collection status & load-more)
	StatusPage int
	Loaded     int
	KnownTotal bool
	More       bool
	Busy       bool
	HasMore    bool

	code exampleCodeCache[paginationCodeKey]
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
	if d.Initialized {
		return
	}
	d.Initialized = true
	if index == 0 {
		d.Page = 2
		d.PageCount = 6
		return
	}
	d.resetLoadMore()
}

func (d *paginationDemo) resetLoadMore() {
	d.StatusPage = 1
	d.Loaded = 10
	d.More = true
	d.KnownTotal = false
	d.Busy = false
	d.HasMore = true
}

func paginationFormState(s *State, index int) *paginationDemo {
	if s.Browser.ModuleStageOnly {
		return &s.Paginations.Modules[index]
	}
	return &s.Paginations.Forms[index]
}

func renderPaginationStage(c *ui.Context, d *paginationDemo, index int) {
	d.ensureInit(index)
	if index == 0 {
		pageSize := 10
		clamped := min(max(d.Page, 1), max(d.PageCount, 1))
		start := (clamped-1)*pageSize + 1
		end := clamped * pageSize
		total := d.PageCount * pageSize
		ui.Column(c).FillWidth().MinHeight(124).Center().Gap(20).Children(func() {
			c.Key("readout")
			ui.Text(c, galleryText(c.Locale(), "paginationDemoShowing", map[string]any{
				"start": start,
				"end":   end,
				"total": total,
			})).FontSize(theme.TokensOf(c).Typography.Caption).FontFeatures("tnum").TextColor(c.Theme().TextMuted)

			c.Key("pager")
			table.PageNav(c, table.PageNavOptions{
				Page:         d.Page,
				PageCount:    d.PageCount,
				Disabled:     d.Disabled,
				Busy:         d.Busy,
				ReduceMotion: d.Reduced,
				OnPageChange: func(next int) {
					d.Page = next
				},
			})
		})
		return
	}

	total := -1
	if d.KnownTotal {
		total = 30
	}
	ui.Column(c).FillWidth().MinHeight(92).Justify(ui.Center).Children(func() {
		c.Key("status-pager")
		table.Pagination(c, table.PageOptions{
			Page:     d.StatusPage,
			PageSize: 10,
			Loaded:   d.Loaded,
			Total:    total,
			HasMore:  d.HasMore,
			More:     d.More,
			Busy:     d.Busy,
			OnPrevious: func() {
				if d.StatusPage > 1 {
					d.StatusPage--
					d.HasMore = true
				}
			},
			OnNext: func() {
				if !d.HasMore {
					return
				}
				if d.More {
					d.Loaded = min(d.Loaded+10, 30)
					d.StatusPage = (d.Loaded + 9) / 10
					d.HasMore = d.Loaded < 30
				} else {
					d.StatusPage++
					if d.Loaded < d.StatusPage*10 {
						d.Loaded = min(d.StatusPage*10, 30)
					}
					d.HasMore = d.StatusPage < 3
				}
			},
		})
	})
}

func renderPaginationSettings(c *ui.Context, d *paginationDemo, index int) {
	d.ensureInit(index)
	lang := c.Locale()
	if index == 0 {
		pageCountID := strconv.Itoa(d.PageCount)
		ui.Row(c).Wrap().AlignItems(ui.Center).Gap(16).Children(func() {
			segmented.Segmented(c.Key("page-presets"), &pageCountID, []segmented.SegmentOption{
				{ID: "3", Label: galleryText(lang, "paginationDemoPresetPages", map[string]any{"count": 3})},
				{ID: "6", Label: galleryText(lang, "paginationDemoPresetPages", map[string]any{"count": 6})},
				{ID: "12", Label: galleryText(lang, "paginationDemoPresetPages", map[string]any{"count": 12})},
				{ID: "50", Label: galleryText(lang, "paginationDemoPresetPages", map[string]any{"count": 50})},
			}, segmented.Options{
				Label:        galleryText(lang, "catalog_pagination_pages_name"),
				Size:         button.Small,
				ReduceMotion: d.Reduced,
				OnChange: func(id string) {
					if preset, err := strconv.Atoi(id); err == nil && preset > 0 {
						d.PageCount = preset
						d.Page = min(max(d.Page, 1), preset)
					}
				},
			})

			ui.Row(c.Key("jump-actions")).AlignItems(ui.Center).Gap(6).Children(func() {
				c.Key("jump-first")
				button.StyleButton(c, ui.Button(c, galleryText(lang, "paginationDemoJumpFirst")), button.Style{
					Size:    button.Small,
					Variant: button.Neutral,
				}).Disabled(d.Page <= 1).OnClick(func() { d.Page = 1 })

				c.Key("jump-last")
				button.StyleButton(c, ui.Button(c, galleryText(lang, "paginationDemoJumpLast")), button.Style{
					Size:    button.Small,
					Variant: button.Neutral,
				}).Disabled(d.Page >= d.PageCount).OnClick(func() { d.Page = d.PageCount })
			})

			ui.Row(c.Key("page-flags")).Wrap().AlignItems(ui.Center).Gap(12).Children(func() {
				c.Key("disabled")
				checkbox.Checkbox(c, &d.Disabled, checkbox.Options{
					Label: galleryText(lang, "paginationDemoDisabled"),
				})

				c.Key("busy")
				checkbox.Checkbox(c, &d.Busy, checkbox.Options{
					Label: galleryText(lang, "paginationDemoBusy"),
				})

				c.Key("reduced")
				checkbox.Checkbox(c, &d.Reduced, checkbox.Options{
					Label: galleryText(lang, "paginationDemoReduceMotion"),
				})
			})
		})
		return
	}

	ui.Row(c).Wrap().AlignItems(ui.Center).Gap(16).Children(func() {
		ui.Row(c.Key("load-mode-actions")).Wrap().AlignItems(ui.Center).Gap(6).Children(func() {
			modeLabel := galleryText(lang, "paginationDemoModeCursor")
			if !d.More {
				modeLabel = galleryText(lang, "paginationDemoModeAppend")
			}
			c.Key("toggle-mode")
			button.StyleButton(c, ui.Button(c, modeLabel), button.Style{
				Size:    button.Small,
				Variant: button.Neutral,
			}).OnClick(func() {
				d.More = !d.More
				if d.More {
					d.HasMore = d.Loaded < 30
				} else {
					d.HasMore = d.StatusPage < 3
				}
			})

			totalLabel := galleryText(lang, "paginationDemoTotalKnown")
			if d.KnownTotal {
				totalLabel = galleryText(lang, "paginationDemoTotalUnknown")
			}
			c.Key("toggle-total")
			button.StyleButton(c, ui.Button(c, totalLabel), button.Style{
				Size:    button.Small,
				Variant: button.Neutral,
			}).OnClick(func() {
				d.KnownTotal = !d.KnownTotal
			})
		})

		ui.Row(c.Key("load-mode-flags")).Wrap().AlignItems(ui.Center).Gap(12).Children(func() {
			c.Key("busy")
			checkbox.Checkbox(c, &d.Busy, checkbox.Options{
				Label: galleryText(lang, "paginationDemoBusy"),
			})

			c.Key("reset")
			button.StyleButton(c, ui.Button(c, galleryText(lang, "paginationDemoReset")), button.Style{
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
		Page:       d.Page,
		PageCount:  d.PageCount,
		Disabled:   d.Disabled,
		Reduced:    d.Reduced,
		StatusPage: d.StatusPage,
		Loaded:     d.Loaded,
		KnownTotal: d.KnownTotal,
		More:       d.More,
		Busy:       d.Busy,
		HasMore:    d.HasMore,
	}
	return d.code.get(key, func() string { return buildPaginationCode(d, index) })
}

func buildPaginationCode(d *paginationDemo, index int) string {
	if index == 0 {
		return fmt.Sprintf(`page := %d
table.PageNav(c.Key("pager"), table.PageNavOptions{
	Page:         page,
	PageCount:    %d,
	Disabled:     %t,
	Busy:         %t,
	ReduceMotion: %t,
	OnPageChange: func(next int) {
		page = next
	},
})`, d.Page, d.PageCount, d.Disabled, d.Busy, d.Reduced)
	}
	total := -1
	if d.KnownTotal {
		total = 30
	}
	return fmt.Sprintf(`table.Pagination(c.Key("pager"), table.PageOptions{
	Page:     %d,
	PageSize: 10,
	Loaded:   %d,
	Total:    %d,
	HasMore:  %t,
	More:     %t,
	Busy:     %t,
	OnPrevious: onPreviousPage,
	OnNext:     onNextOrLoadMore,
})`, d.StatusPage, d.Loaded, total, d.HasMore, d.More, d.Busy)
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
		render: func(s *State, c *ui.Context, _ demoSize) {
			renderPaginationStage(c, &s.Paginations.Previews[index], index)
		},
		sections: func(s *State) documentDetail {
			d := paginationFormState(s, index)
			return documentDetail{
				Stages: []documentStage{{
					ID:       "usage",
					Title:    galleryText(s.locale, key+"_name"),
					Preview:  func(c *ui.Context, _ float32) { renderPaginationStage(c, d, index) },
					Settings: func(c *ui.Context) { renderPaginationSettings(c, d, index) },
				}},
				Code: d.source(index, s.locale),
			}
		},
	}
}
