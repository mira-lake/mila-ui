package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type preparationDemo struct {
	Query                                      [5]string
	Current                                    [5]mila.SearchOption
	Catalog                                    [5][]mila.SearchOption
	Favorites                                  map[string]bool
	Default                                    string
	Loading, Failed, Removed, Single           bool
	Target, RequestTarget, Epoch, RequestEpoch int
	Pending                                    bool
	Intent                                     string
	Confirmations                              int
}

func newPreparation() preparationDemo {
	catalogs := [5][]mila.SearchOption{
		{{ID: "orbit", Label: "Orbit CLI", Group: "常用"}, {ID: "prism", Label: "Prism CLI", Group: "其它程序"}, {ID: "shell", Label: "Shell CLI", Group: "其它程序"}},
		{{ID: "guide-a", Label: "Guide", Group: "Studio 家族"}, {ID: "guide-b", Label: "Guide", Group: "Research 家族"}, {ID: "native-cli", Label: "原生 CLI（不加载受管 Agent）", Group: "显式模式"}},
		{{ID: "account-a", Label: "合成个人身份", Group: "当前环境"}, {ID: "account-b", Label: "Synthetic team identity", Group: "当前环境"}},
		{{ID: "unassigned", Label: "未关联项目"}, {ID: "project-a", Label: "合成项目 · 一个需要完整阅读的长中文项目名称"}},
		{{ID: "directory", Label: "使用所选目录"}, {ID: "worktree", Label: "新工作树（仅选择方式）"}},
	}
	n := preparationDemo{Catalog: catalogs, Favorites: map[string]bool{"guide-b": true}, Default: "orbit", Intent: "尚无意图"}
	for i := range n.Current {
		n.Current[i] = catalogs[i][0]
	}
	return n
}
func (n *preparationDemo) choose(i int, id string) {
	for _, x := range n.Catalog[i] {
		if x.ID == id {
			n.Current[i] = x
			n.Confirmations++
			n.Intent = "select:" + id
			return
		}
	}
}
func (n *preparationDemo) reply() {
	if n.Pending && n.RequestTarget == n.Target && n.RequestEpoch == n.Epoch {
		n.Catalog[0] = append(n.Catalog[0], mila.SearchOption{ID: fmt.Sprintf("remote-%d", n.Target), Label: "手动回包程序", Group: "其它程序"})
		n.Loading = false
		n.Failed = false
		n.Intent = "接受当前目标目录回包"
	} else {
		n.Intent = "忽略旧目标回包"
	}
	n.Pending = false
}
func (s *State) preparation(c *ui.Context, narrow bool) {
	n := &s.Preparation
	ui.Text(c, "程序与准备选择").FontSize(mila.FontTitle).FontWeight(600)
	text(c, "局部选择配件 · 仅合成数据与手动回包", 14, c.Theme().TextMuted)
	section(c, "本次选择", "默认、常用、收藏和显式选择分别提供；选择只记录意图。", func() {
		// Each target keeps its own native input identity. No remote access occurs.
		c.Key(fmt.Sprintf("preparation:%d:%d", n.Target, n.Epoch))
		ui.Column(c).Gap(24).Children(func() {
			for i, label := range []string{"程序", "Agent", "账号", "项目", "本次工作区"} {
				opts := mila.PreparationChoiceOptions{Field: mila.FieldOptions{Label: label, Stacked: narrow}, Current: n.Current[i], Candidates: n.Catalog[i], Select: func(id string) { n.choose(i, id) }, ManageLabel: "管理" + label, Manage: func() { n.Intent = "manage:" + label }, Search: mila.SearchOptions{Detail: map[string]string{}, BlockedReason: map[string]string{}}}
				if i == 0 {
					defaultName := n.Default
					for _, x := range n.Catalog[0] {
						if x.ID == n.Default {
							defaultName = x.Label
						}
					}
					opts.Field.Help = "未来默认：" + defaultName + " · 常用只提供直达"
					opts.Direct = n.Catalog[0][:1]
					opts.Program = &mila.ProgramIdentity{Name: n.Current[0].Label}
					opts.Search.BlockedReason["shell"] = "缺少配置／密钥（合成原因）"
					opts.Search.Loading = n.Loading
					opts.Search.Error = ""
					opts.Search.RetainOptions = true
					if n.Failed {
						opts.Search.Error = "合成读取失败；保留已知目录"
					}
					opts.RefreshLabel = "刷新程序"
					opts.Refresh = func() {
						n.Loading = true
						n.Failed = false
						n.Pending = true
						n.RequestTarget = n.Target
						n.RequestEpoch = n.Epoch
						n.Intent = "refresh:program"
					}
					if n.Removed {
						opts.Candidates = n.Catalog[0][:1]
						opts.Status = "当前值可能已不在目录；仍保留本次选择"
					}
				}
				if i == 1 {
					opts.Field.Help = "未来默认：Guide · Studio 家族；收藏与默认独立"
					for _, x := range n.Catalog[1] {
						opts.Search.Detail[x.ID] = x.Group
						if n.Favorites[x.ID] {
							shortcut := x
							shortcut.Label = x.Label + " · " + x.Group
							opts.Direct = append(opts.Direct, shortcut)
						}
					}
					opts.FavoriteLabel = "收藏当前 Agent"
					if n.Favorites[n.Current[1].ID] {
						opts.FavoriteLabel = "取消收藏当前 Agent"
					}
					opts.Favorite = func(id string) { n.Favorites[id] = !n.Favorites[id]; n.Intent = "favorite:" + id }
				}
				if i == 2 {
					opts.Single = n.Single
					opts.Field.Help = "选择身份不登录、不切换实际激活账号"
				}
				if i == 3 {
					opts.Field.Help = "项目未来默认目录：/synthetic/project-default"
				}
				if i == 4 {
					opts.Field.Help = "实际 cwd：/synthetic/current · 本次目录候选：/synthetic/chosen"
				}
				c.Key(fmt.Sprintf("choice-%d", i))
				mila.PreparationChoice(c, &n.Query[i], opts)
			}
		})
	})
	section(c, "手动数据变化", "回包只针对发起目标；更改未来默认不改本次选择。", func() {
		mila.ActionGroup(c).Children(func() {
			action(c, "future-default", "未来默认改为 prism", mila.ButtonStyle{}, func() { n.Default = "prism" })
			action(c, "outside-current", "显选非常用程序", mila.ButtonStyle{}, func() { n.choose(0, "prism") })
			action(c, "manual-failure", "模拟读取失败", mila.ButtonStyle{}, func() { n.Loading = false; n.Failed = true })
			action(c, "manual-reply", "送达手动回包", mila.ButtonStyle{}, n.reply)
			action(c, "switch-target", "切换合成目标", mila.ButtonStyle{}, func() { n.Target++; n.Epoch++; n.Loading = false; n.Failed = false })
		})
		ui.Checkbox(c, &n.Removed, "移除非常用候选，保留当前值")
		ui.Checkbox(c, &n.Single, "单账号环境仅显示当前身份")
		text(c, fmt.Sprintf("意图：%s · 显选 %d 次 · 目标 %d", n.Intent, n.Confirmations, n.Target), 14, c.Theme().Text)
	})
	code(c, "mila.PreparationChoice(c, &query, opts)\n// opts.Current 与 Candidates 分开；Select 仅接收原始 ID\n// DirectoryPicker 消费 recipe：docs/preparation.md")
}
