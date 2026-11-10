package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"strings"
)

// ManagedAgentDemo is a self-contained synthetic consumer for gallery registration.
type ManagedAgentDemo struct {
	Composed, Active, TestOpen bool
	Update                     func(func())
	Appearance                 *mila.Appearance
	Model                      mila.ManagedAgentState
	Models                     []*mila.ManagedAgentState
	Selected                   string
	List                       mila.ManagedAgentListState
	Scroll                     ui.ScrollState
	Pending                    []mila.ManagedAgentChange
	Rows                       []mila.ManagedAgentRow
	Open                       bool
	Intent                     string
}

func NewManagedAgentDemo() *ManagedAgentDemo {
	d := &ManagedAgentDemo{Open: true}
	d.Model = mila.ManagedAgentState{Operation: mila.ManagedOperation{Ref: mila.ManagedRef{ID: "agent-a", Source: "synthetic-managed", Window: "managed-demo"}, Version: 3}, Writable: true, Stored: "版本 3", Synced: "未同步", Loaded: "未知", Draft: mila.ManagedAgentDraft{Name: "合成主控", Role: "role-a", Skills: []string{"skill-a"}, Targets: []string{"codex-local"}}}
	for _, id := range []string{"agent-a", "agent-b"} {
		ref := mila.ManagedRef{ID: id, Source: "synthetic-managed", Window: "managed-demo"}
		d.Rows = append(d.Rows, mila.ManagedAgentRow{Ref: ref, Version: 3, Name: "合成主控", Summary: "同名、不同原对象", Availability: "可编辑", Default: id == "agent-a", Favorite: id == "agent-b", Running: id == "agent-b", Operation: &mila.ManagedOperation{Ref: ref, Version: 3}})
	}
	d.Models = append(d.Models, &d.Model)
	other := d.Model
	other.Operation = mila.ManagedOperation{Ref: d.Rows[1].Ref, Version: 3}
	other.Draft = d.Model.Draft.Clone()
	d.Models = append(d.Models, &other)
	for i := range d.Rows {
		d.Rows[i].Operation = &d.Models[i].Operation
	}
	d.Selected = "agent-a"
	return d
}
func (d *ManagedAgentDemo) View(c *ui.Context) {
	mila.SettingsPage(c, true, &d.Scroll, func() { d.content(c) })
}

func (d *ManagedAgentDemo) content(c *ui.Context) {
	if !d.Composed {
		ui.Text(c, "Agent 与共享资源").FontSize(mila.FontTitle).FontWeight(600)
		ui.Text(c, "合成示例 · 保存、同步与实际加载分开")
	}
	rows := []mila.ManagedAgentRow{}
	for _, r := range d.Rows {
		if strings.Contains(r.Name+r.Ref.ID, d.List.Query) {
			rows = append(rows, r)
		}
	}
	mila.ManagedAgentList(c, &d.List, mila.ManagedAgentListOptions{Rows: rows, New: func() { d.Intent = "新建意图" }, Reload: func() { d.Intent = "重读目录意图" }, Open: func(r mila.ManagedAgentRow) { d.Intent = "编辑 " + r.Ref.ID; d.Selected = r.Ref.ID; d.Open = true }, Change: func(r mila.ManagedRequest) {
		if d.Composed && !d.Active {
			return
		}
		d.Intent = r.Operation + " " + r.Ref.ID
		for _, s := range d.Models {
			if s.Operation.Ref == r.Ref {
				d.Pending = append(d.Pending, mila.ManagedAgentChange{Request: r, Draft: s.Draft.Clone()})
			}
		}
	}, Check: func(r mila.ManagedRequest) { d.Intent = "核对 " + r.Ref.ID }})
	for _, model := range d.Models {
		c.Key(model.Operation.Ref)
		ui.Column(c).Hidden(!d.Open || model.Operation.Ref.ID != d.Selected).Gap(mila.SpaceSection).Children(func() {
			mila.ManagedAgentEditor(c, model, mila.ManagedAgentOptions{Appearance: d.Appearance, Roles: []mila.ManagedChoice{{ID: "role-a", Label: "公共角色", Detail: "受管 Role"}, {ID: "role-b", Label: "公共角色", Detail: "另一来源"}}, Skills: []mila.ManagedChoice{{ID: "skill-a", Label: "文档技能"}, {ID: "skill-missing", Label: "不可用技能", Unavailable: "当前目标不支持"}}, MCP: []mila.ManagedChoice{{ID: "mcp-a", Label: "合成只读工具"}}, Targets: []mila.ManagedChoice{{ID: "codex-local", Label: "Codex · 合成本机", Detail: "官方能力目录 · 合成机器"}, {ID: "other-machine", Label: "另一家族 · 合成远端", Unavailable: "多机后置"}}, CatalogFact: "合成家族 / 机器目录；不启动程序", Change: func(x mila.ManagedAgentChange) {
				if d.Composed && !d.Active {
					return
				}
				d.Pending = append(d.Pending, x)
				d.Intent = x.Request.Operation
			}, Check: func(r mila.ManagedRequest) { d.Intent = "核对原请求" }, Cancel: func() { d.Open = false }})
		})
	}
	tools := func() {
		mila.ActionGroup(c).Children(func() {
			for _, item := range []struct {
				label string
				state mila.SaveState
			}{{"合成确认", mila.Confirmed}, {"合成失败", mila.SaveFailed}, {"合成未知", mila.SaveUnknown}} {
				v := item
				action(c, v.label, v.label, mila.ButtonStyle{Size: mila.Small}, func() {
					pending := append([]mila.ManagedAgentChange(nil), d.Pending...)
					apply := func() {
						if len(pending) > 0 {
							x := pending[len(pending)-1]
							for _, s := range d.Models {
								if s.Operation.Ref == x.Request.Ref {
									if s.Operation.Receive(x.Request, v.state, x.Request.Version+1, "合成回包") && v.state == mila.Confirmed {
										s.Stored = fmt.Sprintf("合成版本 %d", s.Operation.Version)
										for i := range d.Rows {
											if d.Rows[i].Ref == x.Request.Ref {
												d.Rows[i].Version = s.Operation.Version
											}

											if x.Request.Operation == "default" {
												d.Rows[i].Default = d.Rows[i].Ref == x.Request.Ref
											}
											if x.Request.Operation == "favorite" && d.Rows[i].Ref == x.Request.Ref {
												d.Rows[i].Favorite = !d.Rows[i].Favorite
											}
										}
									}
								}
							}
						}

					}
					if d.Update != nil {
						d.Update(apply)
					} else {
						apply()
					}
				})
			}
			action(c, "show-agent", "显示 / 隐藏编辑器", mila.ButtonStyle{Size: mila.Small}, func() { d.Open = !d.Open })
		})
		ui.Text(c, d.Intent).Selectable()
	}
	if d.Composed {
		mila.AdvancedSettings(c, "演示与回执测试", &d.TestOpen, tools)
	} else {
		tools()
	}
}
