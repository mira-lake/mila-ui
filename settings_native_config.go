package mila

import (
	"github.com/egoist/mygo/ui"
	"math/big"
	"strconv"
	"strings"
)

// NativeConfigField is a fixed field's authoritative value and supported choices.
// Absent entries render unknown, never a guessed default.
type NativeConfigField struct {
	Text      PreferenceField[string]
	Flag      PreferenceField[bool]
	Choices   []string
	Fact      string
	Supported bool
}
type NativeConfigState struct {
	Fields                                      map[string]*NativeConfigField
	Operation                                   ManagedOperation
	MemoryOperation                             ManagedOperation
	Raw, Memory, Source, Capability, ParsedFact string
	FullText, SourcesOpen, CapabilitiesOpen     bool
	Writable                                    bool
	FineApproval                                bool
	MemoryScroll                                ui.ScrollState
}
type NativeConfigChange struct {
	Request    ManagedRequest
	Text       string
	Memory     bool
	Preference *PreferenceChange
}
type NativeConfigOptions struct {
	Preferences PreferencePageOptions
	Change      func(NativeConfigChange)
	Check       func(ManagedRequest)
	Reload      func()
	Parse       func(string)
}

var nativeConfigGroups = []struct {
	ID, Title string
	Fields    []struct{ ID, Label, Kind string }
}{
	{"native/model", "模型与回答", []struct{ ID, Label, Kind string }{{"model", "原生型号", "select"}, {"effort", "思考力度", "select"}, {"plan_effort", "计划力度", "select"}, {"service_tier", "服务档", "select"}, {"verbosity", "回答详略", "select"}, {"summary", "思考摘要", "select"}}},
	{"native/permissions", "权限与命令执行", []struct{ ID, Label, Kind string }{{"profile", "命名权限方案", "select"}, {"approval", "审批策略", "select"}, {"sandbox", "文件访问范围", "select"}, {"search", "网络搜索", "select"}, {"login_shell", "登录式命令行", "bool"}, {"tool_path", "工具路径", "text"}, {"approval_sandbox", "沙箱越界审批", "bool"}, {"approval_rules", "规则命中审批", "bool"}, {"approval_mcp", "MCP审批", "bool"}, {"approval_request", "请求权限审批", "bool"}, {"approval_exec", "执行策略审批", "bool"}}},
	{"native/context", "上下文与原生记忆", []struct{ ID, Label, Kind string }{{"context_window", "上下文窗口 Token", "number"}, {"compact_threshold", "压缩阈值 Token", "number"}, {"memory", "原生记忆总开关", "bool"}, {"memory_generate", "生成原生记忆", "bool"}, {"memory_use", "使用原生记忆", "bool"}}},
	{"native/privacy", "隐私与程序行为", []struct{ ID, Label, Kind string }{{"analytics", "统计收集", "bool"}, {"feedback", "反馈", "bool"}, {"check_update", "启动检查更新", "bool"}}},
}

func NativeConfigSettings(c *ui.Context, s *NativeConfigState, o NativeConfigOptions) {
	settingsCoreAction(c, "重新读取原生配置", o.Reload)
	ui.Text(c, s.ParsedFact).Selectable()
	ui.Checkbox(c, &s.FullText, "编辑原文全文")
	structured := o.Preferences
	if s.FullText {
		// The retained structured editors are absent from the visible form.
		// Do not consume their location requests while editing raw text.
		structured.Locate = nil
	}
	c.Key("structured")
	ui.Column(c).Hidden(s.FullText).Disabled(s.Operation.Busy() || s.Operation.State == Unsaved || s.Operation.State == SaveFailed || !s.Writable).Children(func() {
		for _, g := range nativeConfigGroups {
			settingsPreferenceGroup(c, structured, g.ID, g.Title, "", func() {
				for _, d := range g.Fields {
					f := s.Fields[d.ID]
					if f == nil {
						ui.Text(c, d.Label+" · 尚未读取")
						continue
					}
					if !f.Supported {
						fact := f.Fact
						if fact == "" {
							fact = "原生不支持"
						}
						ui.Text(c, d.Label+" · "+fact)
						continue
					}
					po := structured
					po.Change = func(change PreferenceChange) {
						if o.Change != nil {
							if r, ok := s.Operation.Begin("field:" + change.Field); ok {
								saved := change
								o.Change(NativeConfigChange{Request: r, Preference: &saved})
							}
						}
					}
					if o.Change == nil || s.FullText {
						po.Change = nil
					}
					// Parent-off children retain their values and native identity.
					blocked := strings.HasPrefix(d.ID, "approval_") && !s.FineApproval
					if d.ID == "memory_generate" || d.ID == "memory_use" {
						parent := s.Fields["memory"]
						blocked = parent == nil || !parent.Flag.Known || !parent.Flag.Value
					}
					c.Key(d.ID)
					ui.Column(c).Disabled(blocked).Children(func() {
						switch d.Kind {
						case "bool":
							settingsCoreBool(c, d.Label, &f.Flag, programPreferenceOptions(po, &f.Flag))
						case "select":
							choices := append([]string(nil), f.Choices...)
							if f.Text.Known && !containsExact(choices, f.Text.Value) {
								choices = append(choices, f.Text.Value)
							}
							settingsCoreSelect(c, d.Label, &f.Text, choices, programPreferenceOptions(po, &f.Text))
						default:
							var validate func(string) string
							if d.Kind == "number" {
								validate = func(v string) string {
									if _, e := strconv.ParseUint(v, 10, 64); e != nil {
										return "请输入精确非负整数"
									}
									return ""
								}
							}
							settingsCoreText(c, d.Label, &f.Text, programPreferenceOptions(po, &f.Text), validate, false)
						}
					})
				}
			})
		}
	})
	c.Key("full-text")
	ui.Column(c).Hidden(!s.FullText).Children(func() {
		managedText(c, "raw", "配置原文", &s.Raw, true, !s.Writable, s.Operation.Edited)
		managedButton(c, "save-raw", "保存原文", func() {
			if o.Change != nil {
				if r, ok := s.Operation.Begin("save-raw"); ok {
					o.Change(NativeConfigChange{Request: r, Text: s.Raw})
				}
			}
		}, !s.Writable || s.Operation.Busy() || o.Change == nil)
		settingsCoreAction(c, "解析当前稿", settingsWorkspaceCallback(o.Parse, s.Raw))
	})
	memoryOp := &s.MemoryOperation
	settingsPreferenceGroup(c, o.Preferences, "native/memory", "原生记忆正文", "与主体记忆及会话同步独立", func() {
		managedText(c, "memory-body", "公开示例原生记忆", &s.Memory, true, !s.Writable, memoryOp.Edited)
		managedButton(c, "save-memory", "保存原生记忆正文", func() {
			if o.Change != nil {
				if r, ok := memoryOp.Begin("save-memory"); ok {
					o.Change(NativeConfigChange{Request: r, Text: s.Memory, Memory: true})
				}
			}
		}, !s.Writable || memoryOp.Busy() || o.Change == nil)
		programFeedback(c, memoryOp, settingsWorkspaceCallback(o.Check, memoryOp.Pending()))
	})
	AdvancedSettings(c, "配置来源层", &s.SourcesOpen, func() { ui.Text(c, s.Source).Selectable() })
	AdvancedSettings(c, "原生能力缓存", &s.CapabilitiesOpen, func() { ui.Text(c, s.Capability).Selectable() })
	programFeedback(c, &s.Operation, settingsWorkspaceCallback(o.Check, s.Operation.Pending()))
}
func containsExact(a []string, v string) bool {
	for _, x := range a {
		if x == v {
			return true
		}
	}
	return false
}

// NativeDefaults is stable settings only, separate from the main input selector.
type NativeDefaults struct {
	Model, Effort, Mode, Permission, Fast PreferenceField[string]
	Intervals                             []PreferenceField[NativeCapacityInterval]
	Capacity                              PreferenceField[bool]
	CatalogFact, CurrentSession           string
	Models                                []*NativeModelRow
	Query                                 string
}
type NativeModelRow struct {
	ID, Name, Capability string
	Favorite, Hidden     PreferenceField[bool]
	Order                PreferenceField[string]
}

func NativeDefaultsSettings(c *ui.Context, s *NativeDefaults, o PreferencePageOptions, models, efforts, modes, permissions, fast []string) {
	settingsPreferenceGroup(c, o, "native/defaults", "全局新会话默认", s.CatalogFact, func() {
		ui.Text(c, "当前会话："+s.CurrentSession).Selectable()
		settingsCoreSelect(c, "默认模型", &s.Model, appendCurrent(models, s.Model.Value), programPreferenceOptions(o, &s.Model))
		for _, x := range []struct {
			label   string
			f       *PreferenceField[string]
			choices []string
		}{{"力度", &s.Effort, efforts}, {"工作模式", &s.Mode, modes}, {"权限", &s.Permission, permissions}, {"响应速度", &s.Fast, fast}} {
			if len(x.choices) > 0 {
				settingsCoreSelect(c, x.label, x.f, x.choices, programPreferenceOptions(o, x.f))
			}
		}
		settingsCoreAction(c, "刷新官方模型目录", settingsCoreIntent(o, "refresh-models"))
	})
	settingsPreferenceGroup(c, o, "native/continuation", "容量不足自动续聊", "", func() {
		settingsCoreBool(c, "启用自动续聊", &s.Capacity, programPreferenceOptions(o, &s.Capacity))
		for i := range s.Intervals {
			f := &s.Intervals[i]
			c.Key(f.ID)
			SettingRow(c, FieldOptions{Label: "等待间隔 " + strconv.Itoa(i+1), Stacked: o.Width < 640, Error: nativeCapacityError(f.Value.Amount)}, func() ui.Element {
				return ActionGroup(c).Children(func() {
					input := StyleInput(c, ui.TextInput(c, &f.Value.Amount)).Disabled(!f.Known || f.ReadOnly || f.State == SaveUnknown).OnChange(func() { f.Edit(f.Value) })
					send := func() {
						if nativeCapacityError(f.Value.Amount) == "" && f.State == Unsaved {
							settingsCoreSend(f, programPreferenceOptions(o, f))
						}
					}
					input.OnSubmit(send)
					if input.FocusLeft() && !input.Composing() {
						send()
					}
					StyleInput(c, ui.Select(c, &f.Value.Unit, []string{"分钟", "秒"})).Disabled(!f.Known || f.ReadOnly || f.State == SaveUnknown || f.State == Saving).OnChange(func() { f.Edit(f.Value); send() })
				})
			})
			settingsCoreFeedback(c, f, o)
		}

	})
	settingsPreferenceGroup(c, o, "native/models", "模型目录管理", "隐藏不影响当前已采用值", func() {
		StyleInput(c, ui.TextInput(c, &s.Query)).Placeholder("搜索模型")
		for _, batch := range []struct {
			label  string
			hidden bool
		}{{"全部显示", false}, {"全部隐藏", true}} {
			batch := batch
			settingsCoreAction(c, batch.label, func() {
				for _, r := range s.Models {
					f := &r.Hidden
					if f.Known && !f.ReadOnly && f.pending.Request == 0 {
						f.Edit(batch.hidden)
						settingsCoreSend(f, o)
					}
				}
			})
		}
		for _, r := range s.Models {
			if !containsFold(r.Name+" "+r.ID, s.Query) {
				continue
			}
			c.Key(r.ID)
			ui.Column(c).Children(func() {
				ui.Text(c, r.Name+" · "+r.Capability).Selectable()
				settingsCoreBool(c, "收藏", &r.Favorite, programPreferenceOptions(o, &r.Favorite))
				settingsCoreBool(c, "隐藏", &r.Hidden, programPreferenceOptions(o, &r.Hidden))
				settingsCoreText(c, "排序", &r.Order, programPreferenceOptions(o, &r.Order), nil, false)
			})
		}
	})
}
func appendCurrent(a []string, v string) []string {
	b := append([]string(nil), a...)
	if !containsExact(b, v) {
		b = append(b, v)
	}
	return b
}

// NativeCapacityInterval retains exact entered decimal text and explicit units.
type NativeCapacityInterval struct{ Amount, Unit string }

func nativeCapacityError(v string) string {
	r, ok := new(big.Rat).SetString(v)
	if strings.ContainsAny(v, "/eE") {
		ok = false
	}
	if !ok || r.Sign() <= 0 {
		return "请输入正数"
	}
	return ""
}
