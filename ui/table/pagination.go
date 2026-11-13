package table

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// QueryBar groups caller-built query fields and distinct actions. Children wrap
// at the available width; caller owns query, filters and request lifecycle.
func QueryBar(c *ui.Context, children func()) ui.Element {
	return button.ActionGroup(c).FillWidth().AlignItems(ui.Center).Role(ui.RoleToolbar).Label("查询工具条").Children(children)
}

// CollectionStatus describes data availability separately from retained rows.
// Unknown is not empty; Count is the number of currently available local rows.
type CollectionStatus struct {
	Count            int
	Unknown, Loading bool
	Error            string
}

// CollectionNotice renders availability without hiding or clearing caller rows.
func CollectionNotice(c *ui.Context, s CollectionStatus) {
	switch {
	case s.Error != "":
		suffix := "；尚无可显示内容"
		if s.Count > 0 {
			suffix = "；保留已有内容"
		}
		ui.Text(c, "读取失败："+s.Error+suffix).Role(ui.RoleStatus).TextColor(c.Theme().Danger)
	case s.Loading:
		label := "正在读取；等待内容"
		if s.Count > 0 {
			label = "正在读取；已有内容仍可查看"
		}
		ui.Text(c, label).Role(ui.RoleStatus)
	case s.Unknown:
		ui.Text(c, "内容尚未读取；数量未知").Role(ui.RoleStatus)
	case s.Count == 0:
		ui.Text(c, "没有匹配项").Role(ui.RoleStatus).TextColor(c.Theme().TextMuted)
	}
}

// PageOptions describes a caller-owned page (one based). Total < 0 is unknown,
// including when Loaded is positive. HasMore is authoritative in that case.
// More chooses append presentation rather than numbered page navigation.
// Callbacks are local intents; the consumer adopts actual results separately.
type PageOptions struct {
	Page, PageSize, Loaded, Total int
	HasMore, More, Busy           bool
	Previous, Next                func()
}

// Pagination presents explicit previous/next or load-more intentions. It never
// infers network page size from the viewport or mutates selection/query/scroll.
func Pagination(c *ui.Context, o PageOptions) ui.Element {
	return button.ActionGroup(c).FillWidth().AlignItems(ui.Center).Children(func() {
		label := fmt.Sprintf("第 %d 页 · 每页 %d · 已载入 %d", o.Page, o.PageSize, o.Loaded)
		if o.Total < 0 {
			label += " · 总量未知"
		} else {
			label += fmt.Sprintf(" · 共 %d 项", o.Total)
		}
		ui.Text(c, label).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
		if !o.More {
			c.Key("previous")
			button.StyleButton(c, ui.Button(c, "上一页"), button.ButtonStyle{}).Disabled(o.Busy || o.Page <= 1 || o.Previous == nil).OnClick(o.Previous)
		}
		label = "下一页"
		if o.More {
			label = "加载更多"
		}
		c.Key("next")
		button.StyleButton(c, ui.Button(c, label), button.ButtonStyle{}).Disabled(o.Busy || !o.HasMore || o.Next == nil).OnClick(o.Next)
	})
}

// StyleTreeRow styles a native TreeBase Item.Row without replacing its focus or
// keyboard engine. Call before Children; supply native Depth and selected ID match.
func StyleTreeRow(c *ui.Context, row ui.Element, depth int, selected bool) ui.Element {
	row.FillWidth().MinHeight(32).Gap(theme.SpaceInline).Padding(6, 8).PaddingStart(8+16*float32(depth)).Radius(c.Theme().Radius).Selected(selected).Border(1, ui.Transparent)
	if row.FocusVisible() {
		row.Border(1, c.Theme().Focus)
	}
	if selected {
		row.Background(c.Theme().Accent).TextColor(c.Theme().AccentText)
	} else if row.Hovered() {
		row.Background(c.Theme().SurfaceHover)
	}
	return row
}
