package mila

import (
	"github.com/egoist/mygo/ui"
	"slices"
)

// ManagedChoice points to the same managed definition or native capability
// catalog. Labels never serve as identifiers; missing catalogs add no defaults.
type ManagedChoice struct{ ID, Label, Detail, Unavailable string }
type ManagedAgentDraft struct {
	Name                 string
	Role                 string
	Skills, MCP, Targets []string
}

func (d ManagedAgentDraft) Clone() ManagedAgentDraft {
	d.Skills = slices.Clone(d.Skills)
	d.MCP = slices.Clone(d.MCP)
	d.Targets = slices.Clone(d.Targets)
	return d
}

type ManagedAgentState struct {
	Operation              ManagedOperation
	Draft                  ManagedAgentDraft
	Writable               bool
	Stored, Synced, Loaded string
	TargetQuery            string
}
type ManagedAgentChange struct {
	Request ManagedRequest
	Draft   ManagedAgentDraft
}
type ManagedAgentOptions struct {
	Appearance                  *Appearance
	Roles, Skills, MCP, Targets []ManagedChoice
	CatalogFact                 string
	Change                      func(ManagedAgentChange)
	Check                       func(ManagedRequest)
	Cancel                      func()
}

func managedChoices(c *ui.Context, key, label string, values *[]string, choices []ManagedChoice, readonly bool, edit func()) {
	c.Key(key)
	ui.Column(c).Gap(SpaceInline).Children(func() {
		ui.Text(c, label).FontWeight(500)
		if len(choices) == 0 {
			ui.Text(c, "目录尚无可用项").TextColor(c.Theme().TextMuted)
		}
		for _, choice := range choices {
			r := choice
			selected := slices.Contains(*values, r.ID)
			c.Key(r.ID)
			ui.Checkbox(c, &selected, r.Label).Disabled(readonly || r.Unavailable != "").OnChange(func() {
				if selected {
					if !slices.Contains(*values, r.ID) {
						*values = append(*values, r.ID)
					}
				} else {
					*values = slices.DeleteFunc(*values, func(id string) bool { return id == r.ID })
				}
				edit()
			})
			if r.Detail != "" || r.Unavailable != "" {
				ui.Text(c, r.Detail+" "+r.Unavailable).Selectable().TextColor(c.Theme().TextMuted)
			}
		}
		for _, id := range *values {
			if !slices.ContainsFunc(choices, func(r ManagedChoice) bool { return r.ID == id }) {
				ui.Text(c, "目录外关联："+id).Selectable()
			}
		}
	})
}

// ManagedAgentEditor preserves the accepted three groups, without guessed
// model, thinking or native-details fields. All associations use original IDs.
func ManagedAgentEditor(c *ui.Context, s *ManagedAgentState, o ManagedAgentOptions) {
	c.Key(s.Operation.Ref)
	ui.Column(c).Gap(SpaceSection).Children(func() {
		SettingsGroup(c, "基本信息", "", func() { managedText(c, "name", "名称", &s.Draft.Name, false, !s.Writable, s.Operation.Edited) })
		SettingsGroup(c, "角色与资源", "关联受管定义，持续跟随最新资源。", func() {
			c.Key("role")
			ui.Column(c).Gap(SpaceInline).Children(func() {
				ui.Text(c, "角色").FontWeight(500)
				ui.RadioGroup(c, func() {
					for _, r := range o.Roles {
						c.Key(r.ID)
						label := r.Label
						if r.Detail != "" {
							label += " · " + r.Detail
						}
						if r.Unavailable != "" {
							label += " · " + r.Unavailable
						}
						ui.Radio(c, &s.Draft.Role, r.ID, label).Disabled(!s.Writable || r.Unavailable != "").OnChange(s.Operation.Edited)
					}
				})
				if s.Draft.Role != "" && !slices.ContainsFunc(o.Roles, func(r ManagedChoice) bool { return r.ID == s.Draft.Role }) {
					ui.Text(c, "目录外角色："+s.Draft.Role).Selectable()
				}
			})
			managedChoices(c, "skills", "技能", &s.Draft.Skills, o.Skills, !s.Writable, s.Operation.Edited)
			managedChoices(c, "mcp", "MCP 服务", &s.Draft.MCP, o.MCP, !s.Writable, s.Operation.Edited)
		})
		SettingsGroup(c, "程序与机器目标", o.CatalogFact, func() {
			options := make([]SearchOption, 0, len(o.Targets))
			details := make(map[string]string)
			blocked := make(map[string]string)
			for _, r := range o.Targets {
				options = append(options, SearchOption{ID: r.ID, Label: r.Label})
				details[r.ID] = r.Detail
				blocked[r.ID] = r.Unavailable
			}
			c.Key("target-search")
			_, id, chosen := SearchSelect(c, &s.TargetQuery, "", options, SearchOptions{Appearance: o.Appearance, Label: "搜索程序家族与机器", Disabled: !s.Writable, Detail: details, BlockedReason: blocked})
			if chosen && !slices.Contains(s.Draft.Targets, id) {
				s.Draft.Targets = append(s.Draft.Targets, id)
				s.Operation.Edited()
			}

			managedChoices(c, "targets", "按程序家族与机器选择", &s.Draft.Targets, o.Targets, !s.Writable, s.Operation.Edited)
		})
		ui.Text(c, "已存："+s.Stored+" · 同步："+s.Synced+" · 实际加载："+s.Loaded).Selectable()
		managedEditorActions(c, &s.Operation, s.Writable, o.Change != nil, func(op string) {
			if r, ok := s.Operation.Begin(op); ok {
				o.Change(ManagedAgentChange{r, s.Draft.Clone()})
			}
		}, o.Check, o.Cancel)
	})
}

type ManagedAgentRow struct {
	Ref                         ManagedRef
	Version                     uint64
	Name, Summary, Availability string
	Default, Favorite, Running  bool
	// Share the original object operation with its editor; do not make a second guard.
	Operation *ManagedOperation
}
type ManagedAgentListState struct {
	Query string
	List  ui.ListState
}
type ManagedAgentListOptions struct {
	Rows        []ManagedAgentRow
	Status      CollectionStatus
	New, Reload func()
	Search      func(string)
	Open        func(ManagedAgentRow)
	Change      func(ManagedRequest)
	Check       func(ManagedRequest)
}

func ManagedAgentList(c *ui.Context, s *ManagedAgentListState, o ManagedAgentListOptions) {
	QueryBar(c, func() {
		c.Key("agent-search")
		StyleInput(c, ui.TextInput(c, &s.Query)).Label("搜索 Agent").Placeholder("搜索 Agent…").OnChange(func() {
			if o.Search != nil {
				o.Search(s.Query)
			}
		})
		managedButton(c, "new", "新建 Agent", o.New, false)
		managedButton(c, "reload", "重读目录", o.Reload, false)
	})
	status := o.Status
	status.Count = len(o.Rows)
	CollectionNotice(c, status)
	c.Key("agents")
	ui.List(c, &s.List, len(o.Rows)).Height(300).ItemKey(func(i int) any { return o.Rows[i].Ref }).Label("受管 Agent").Rows(func(row ui.ListRow) {
		r := o.Rows[row.Index]
		ui.Column(c).FillWidth().Padding(SpaceControl).Gap(SpaceInline).Children(func() {
			ui.Text(c, r.Name).FontWeight(600)
			ui.Text(c, r.Summary).Selectable()
			ui.Text(c, r.Availability).TextColor(c.Theme().TextMuted)
			ActionGroup(c).Children(func() {
				if r.Default {
					ui.Text(c, "新建默认")
				}
				if r.Favorite {
					ui.Text(c, "已收藏")
				}
				if r.Running {
					ui.Text(c, "当前运行")
				}
			})
			ActionGroup(c).Children(func() {
				managedButton(c, "edit", "编辑", func() {
					if o.Open != nil {
						o.Open(r)
					}
				}, o.Open == nil)
				for _, a := range []struct{ op, label string }{{"default", "设为新建默认"}, {"favorite", "切换收藏"}, {"remove", "移除"}} {
					a := a
					managedButton(c, a.op, a.label, func() {
						if o.Change == nil || r.Operation == nil || r.Operation.Ref != r.Ref || r.Operation.Version != r.Version {
							return
						}
						if req, ok := r.Operation.Begin(a.op); ok {
							o.Change(req)
						}
					}, o.Change == nil || r.Operation == nil || r.Operation.Ref != r.Ref || r.Operation.Version != r.Version || r.Operation.Busy())
				}
				if r.Operation != nil && r.Operation.State == SaveUnknown {
					managedButton(c, "check", "核对原请求", func() {
						if o.Check != nil {
							o.Check(r.Operation.Pending())
						}
					}, o.Check == nil)
				}
			})
		})
	})
}
