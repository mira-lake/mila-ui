package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"slices"
	"strings"
)

type collectionItem struct {
	ID, Name, Path, Kind string
	Size                 int
}
type collectionDemo struct {
	Menus                                          map[string]*bool
	Items                                          []collectionItem
	Query                                          string
	OnlyFiles, Failed, Loading, UnknownTotal, More bool
	Page, PageSize, Limit                          int
	Selected                                       ui.Selection[string]
	List                                           ui.ListState
	Sort                                           ui.SortOrder
	Intent                                         string
}

func newCollection() collectionDemo {
	d := collectionDemo{Page: 1, PageSize: 3, Limit: 3}
	for i := 0; i < 12; i++ {
		d.Items = append(d.Items, collectionItem{fmt.Sprintf("item-%02d", i), "说明文档", fmt.Sprintf("/合成资料/团队-%02d/用于验证全文可读与重复名称独立身份的长中文目录/说明文档.md", i), []string{"文件", "目录"}[i%2], (i + 1) * 128})
	}
	return d
}
func (d *collectionDemo) filtered() []collectionItem {
	rows := []collectionItem{}
	for _, r := range d.Items {
		if (!d.OnlyFiles || r.Kind == "文件") && strings.Contains(strings.ToLower(r.Name+r.Path+r.ID), strings.ToLower(d.Query)) {
			rows = append(rows, r)
		}
	}
	if d.Sort.Column != "" {
		slices.SortStableFunc(rows, func(a, b collectionItem) int {
			n := strings.Compare(a.ID, b.ID)
			if d.Sort.Column == "size" {
				n = a.Size - b.Size
			}
			if d.Sort.Descending {
				n = -n
			}
			return n
		})
	}
	return rows
}
func (s *State) collections(c *ui.Context) {
	d := &s.Collections[s.Page-13]
	table := s.Page == 14
	title := "列表与查询分页"
	if table {
		title = "数据表与完整字段"
	}
	ui.Text(c, title).FontSize(mila.FontTitle).FontWeight(600)
	text(c, "本地合成数据 · 重复名称各有独立 ID；选择与操作意图分开。", 14, c.Theme().TextMuted)
	mila.QueryBar(c, func() {
		c.Key("collection-query")
		mila.StyleInput(c, ui.TextInput(c, &d.Query)).Width(230).MaxWidthPercent(100).Label("搜索集合").Placeholder("搜索 ID 或路径").OnChange(func() { d.Page = 1; d.Limit = d.PageSize })
		ui.Checkbox(c, &d.OnlyFiles, "仅文件").OnChange(func() { d.Page = 1; d.Limit = d.PageSize })
		action(c, "refresh-fail", "模拟刷新失败", mila.ButtonStyle{}, func() { d.Failed = true; d.Loading = false })
		action(c, "refresh-local", "重读本地样本", mila.ButtonStyle{}, func() { d.Failed = false; d.Loading = false })
		action(c, "batch-intent", "记录批量意图", mila.ButtonStyle{}, func() {
			ids := slices.Collect(d.Selected.All())
			slices.Sort(ids)
			d.Intent = "批量意图：" + strings.Join(ids, ", ")
		})
	})
	rows := d.filtered()
	total := len(rows)
	start := min((d.Page-1)*d.PageSize, total)
	end := min(start+d.PageSize, total)
	if d.More {
		start = 0
		end = min(d.Limit, total)
	}
	rows = rows[start:end]
	d.List.Key = func(i int) any { return rows[i].ID }
	d.List.Label = func(i int) string { return rows[i].Name + " · " + rows[i].ID }
	d.List.Selection = &d.Selected
	d.List.Sort = &d.Sort
	mila.CollectionNotice(c, mila.CollectionStatus{Count: len(rows), Loading: d.Loading, Error: func() string {
		if d.Failed {
			return "本地模拟失败"
		}
		return ""
	}()})
	if table {
		text(c, "横向滚动查看路径和最右侧操作列；表头与字段一起滚动。", 12, c.Theme().TextMuted)
		c.Key("collection-table")
		ui.Table(c, &d.List, []ui.TableColumn{{ID: "id", Title: "对象 ID", Width: 130, Sortable: true}, {ID: "name", Title: "名称", Width: 150}, {ID: "size", Title: "字节数", Width: 110, Align: ui.End, Sortable: true}, {ID: "kind", Title: "类型", Width: 90}, {ID: "path", Title: "完整路径", Width: 300}, {ID: "action", Title: "行操作", Width: 140}}, len(rows), func(i, col int) {
			r := rows[i]
			switch col {
			case 0:
				ui.Text(c, r.ID)
			case 1:
				ui.Text(c, r.Name)
			case 2:
				ui.Text(c, fmt.Sprint(r.Size))
			case 3:
				ui.Text(c, r.Kind)
			case 4:
				ui.Text(c, r.Path).Selectable()
			case 5:
				rowAction(c, d, r)
			}
		}).Height(280).Label("合成数据表")
	} else {
		c.Key("collection-list")
		ui.List(c, &d.List, len(rows)).Height(280).ItemKey(func(i int) any { return rows[i].ID }).Label("合成普通列表").Rows(func(row ui.ListRow) {
			r := rows[row.Index]
			ui.Column(c).Padding(12).Gap(6).FillWidth().Children(func() {
				ui.Text(c, r.Name+" · "+r.ID).FontWeight(600)
				ui.Text(c, r.Path).Selectable()
				mila.ActionGroup(c).Children(func() {
					color := c.Theme().TextMuted
					if row.Selected() {
						color = c.Theme().AccentText
					}
					ui.Text(c, r.Kind).TextColor(color)
					rowAction(c, d, r)
				})
			})
		})
	}
	totalLabel := total
	if d.UnknownTotal {
		totalLabel = -1
	}
	mila.Pagination(c, mila.PageOptions{Page: d.Page, PageSize: d.PageSize, Loaded: end - start, Total: totalLabel, HasMore: end < total, More: d.More, Previous: func() { d.Page-- }, Next: func() {
		if d.More {
			d.Limit += d.PageSize
		} else {
			d.Page++
		}
	}})
	mila.ActionGroup(c).Children(func() {
		ui.Checkbox(c, &d.UnknownTotal, "总量未知")
		ui.Checkbox(c, &d.More, "更多模式").OnChange(func() { d.Page = 1; d.Limit = d.PageSize })
		ui.Checkbox(c, &d.Loading, "模拟读取中")
		action(c, "page-size", "切换每页 3 / 5", mila.ButtonStyle{}, func() {
			if d.PageSize == 3 {
				d.PageSize = 5
			} else {
				d.PageSize = 3
			}
			d.Page = 1
			d.Limit = d.PageSize
		})
	})
	ui.Text(c, fmt.Sprintf("已选 %d 项 · %s", d.Selected.Len(), d.Intent)).Selectable()
	code(c, "直接使用 ui.List / ui.Table + ui.ListState.Key / Selection / Sort\n共享组合：mila.QueryBar / CollectionNotice / Pagination\n调用方保有数据、选择、查询、排序、页量与回执。")
}
func rowAction(c *ui.Context, d *collectionDemo, r collectionItem) {
	if d.Menus == nil {
		d.Menus = map[string]*bool{}
	}
	if d.Menus[r.ID] == nil {
		d.Menus[r.ID] = new(bool)
	}
	c.Key("action-" + r.ID)
	m := ui.MenuBase(c, d.Menus[r.ID])
	mila.StyleButton(c, m.Trigger, mila.ButtonStyle{Size: mila.Small}).Label("操作 " + r.ID).Children(func() { ui.Text(c, "操作 "+r.ID) })
	m.Popup(func(panel ui.Element) {
		mila.StyleMenuPanel(c, panel)
		c.Key("inspect-" + r.ID)
		mila.StyleMenuItem(c, m.Item()).Label("查看全文 " + r.ID).Children(func() {
			ui.Text(c, "查看全文 "+r.ID).MinWidth(0).SingleLine()
		}).OnClick(func() { d.Intent = r.ID + " · " + r.Path })
	})
}

type fileNode struct {
	ID, Name, Kind, Status string
	Open                   bool
	Children               []*fileNode
}
type treeDemo struct {
	Roots                    []*fileNode
	Selected, Intent         string
	Failed, Loading, Unknown bool
}

func newTree() treeDemo {
	return treeDemo{Roots: []*fileNode{
		{ID: "docs", Name: "资料", Kind: "目录", Children: []*fileNode{{ID: "docs/readme", Name: "说明.md", Kind: "Markdown", Status: "已读取"}}},
		{ID: "src", Name: "源码", Kind: "目录", Children: []*fileNode{{ID: "src/readme", Name: "说明.md", Kind: "Markdown", Status: "未知"}, {ID: "src/long", Name: "用于验证窄宽长中文文件行的独立说明文档.md", Kind: "Markdown", Status: "未读"}}},
	}}
}
func (s *State) fileTree(c *ui.Context) {
	d := &s.Tree
	ui.Text(c, "层级树与文件行").FontSize(mila.FontTitle).FontWeight(600)
	text(c, "本地合成节点；方向键展开／收起与移动，Enter选择。类型和状态由数据显式提供。", 14, c.Theme().TextMuted)
	mila.QueryBar(c, func() {
		action(c, "tree-update", "局部更新资料", mila.ButtonStyle{}, func() { d.Roots[0].Children[0].Status = "已更新" })
		ui.Checkbox(c, &d.Failed, "模拟子树失败")
		ui.Checkbox(c, &d.Loading, "模拟子树读取中")
		ui.Checkbox(c, &d.Unknown, "模拟子树未知")
	})
	c.Key("files-tree")
	tree := ui.TreeBase(c)
	tree.Root.FillWidth().Children(func() {
		var node func(*fileNode)
		node = func(n *fileNode) {
			var open *bool
			if n.Kind == "目录" {
				open = &n.Open
			}
			c.Key(n.ID)
			item := tree.Item(open)
			label := n.Name + " · " + n.Kind
			if n.Status != "" {
				label += " · " + n.Status
			}
			row := mila.StyleTreeRow(c, item.Row, item.Depth(), d.Selected == n.ID).Label(label)
			row.OnClick(func() { d.Selected = n.ID; d.Intent = n.ID + " · " + label })
			row.Children(func() {
				arrow := ui.Box(c).Size(16, 20).Shrink(0).Center()
				if open != nil {
					arrow.OnClick(func() { n.Open = !n.Open }).Children(func() {
						glyph := "›"
						if n.Open {
							glyph = "⌄"
						}
						ui.Text(c, glyph)
					})
				}
				ui.Text(c, label).MinWidth(0).Grow(1)
			})
			item.Group(func() {
				if n.ID == "src" {
					ui.Column(c).Padding(6, 0).Children(func() {
						mila.CollectionNotice(c, mila.CollectionStatus{Count: len(n.Children), Error: func() string {
							if d.Failed {
								return "子树本地模拟失败"
							}
							return ""
						}(), Loading: d.Loading, Unknown: d.Unknown})
					})
				}
				for _, child := range n.Children {
					node(child)
				}
			})
		}
		for _, n := range d.Roots {
			node(n)
		}
	})

	ui.Text(c, "当前对象："+d.Selected).Selectable()
	ui.Text(c, d.Intent).Selectable()
	code(c, "ui.TreeBase / Item · 构造前 c.Key(node.ID)\n调用方持有展开 bool、选中 ID、节点类型及未知/读取/失败状态。\n局部更新不替换其它节点。")
}
