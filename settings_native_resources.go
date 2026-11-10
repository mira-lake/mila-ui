package mila

import "github.com/egoist/mygo/ui"

type NativeResourceKind string

const (
	NativeSkill  NativeResourceKind = "技能"
	NativeMCP    NativeResourceKind = "MCP"
	NativePlugin NativeResourceKind = "插件"
	NativeApp    NativeResourceKind = "应用"
	NativeHook   NativeResourceKind = "Hooks"
)

type NativeResourceRow struct {
	Ref                                                                     ManagedRef
	Version                                                                 uint64
	Operation                                                               *ManagedOperation
	Name, Source, Installed, Enabled, Connection, Tools, Trust, Detail, Raw string
	// Only supported actions appear. False means visible but unavailable.
	Actions   map[string]bool
	Open      bool
	RawScroll ui.ScrollState
}
type NativeResourceCategory struct {
	Unavailable string
	Query       string
	Catalog     bool
	Rows        []*NativeResourceRow
	Status      CollectionStatus
	Page        PageOptions
	Scroll      ui.ScrollState
}
type NativeResourcesState struct {
	Kind                     NativeResourceKind
	Categories               map[NativeResourceKind]*NativeResourceCategory
	Queue, SessionPreference PreferenceField[bool]
	Idle                     PreferenceField[string]
}
type NativeResourcesOptions struct {
	ProgramsOptions
	Preferences PreferencePageOptions
	Query       func(NativeResourceKind, string, bool)
}

func NativeResourcesSettings(c *ui.Context, s *NativeResourcesState, o NativeResourcesOptions) {
	ui.Text(c, "CLI 原生资源 · 与 Mila 受管定义及工作台插件分开").FontWeight(600)
	ActionGroup(c).Children(func() {
		for _, kind := range []NativeResourceKind{NativeSkill, NativeMCP, NativePlugin, NativeApp, NativeHook} {
			k := kind
			settingsCoreAction(c, string(k), func() { s.Kind = k })
		}
	})
	for _, kind := range []NativeResourceKind{NativeSkill, NativeMCP, NativePlugin, NativeApp, NativeHook} {
		cat := s.Categories[kind]
		if cat == nil {
			continue
		}
		visible := make([]*NativeResourceRow, 0, len(cat.Rows))
		var trusted []programBatchTarget
		for _, r := range cat.Rows {
			if !containsFold(r.Name, cat.Query) {
				continue
			}
			visible = append(visible, r)
			if r.Actions["trust"] && cat.Unavailable == "" && programWritable(r.Operation, r.Ref, r.Version) {
				trusted = append(trusted, programBatchTarget{ref: r.Ref, version: r.Version, operation: r.Operation})
			}
		}
		c.Key(kind)
		ui.Column(c).Hidden(s.Kind != kind).Children(func() {
			QueryBar(c, func() {
				StyleInput(c, ui.TextInput(c, &cat.Query)).Placeholder("搜索原生资源").OnChange(func() {
					if o.Query != nil {
						o.Query(kind, cat.Query, cat.Catalog)
					}
				})
				ui.Checkbox(c, &cat.Catalog, "目录 / 已安装").OnChange(func() {
					if o.Query != nil {
						o.Query(kind, cat.Query, cat.Catalog)
					}
				})
				settingsCoreAction(c, "重新读取", o.Refresh)
			})
			if kind == NativeHook {
				var approve func()
				if len(trusted) > 0 && o.Intent != nil {
					approve = func() {
						for _, t := range trusted {
							programSend(t.operation, t.ref, t.version, "trust", "", o.Intent)
						}
					}
				}
				settingsCoreAction(c, "允许本页所见定义", approve)
			}
			CollectionNotice(c, cat.Status)
			ui.Text(c, cat.Unavailable).Selectable()
			c.Key("rows")
			ui.Scroll(c).Height(360).TrackScroll(&cat.Scroll).Children(func() {
				for _, r := range visible {
					c.Key(r.Ref)
					SettingsGroup(c, r.Name, r.Source, func() {
						ui.Text(c, "安装："+r.Installed+" · 启用："+r.Enabled+"\n连接："+r.Connection+" · 工具数："+r.Tools+"\n信任："+r.Trust).Selectable()
						settingsCoreAction(c, "查看原生定义", func() {
							r.Open = !r.Open
							if o.Read != nil {
								o.Read(ManagedRequest{Ref: r.Ref, Version: r.Version, Operation: "read"})
							}
						})
						c.Key("detail")
						ui.Column(c).Hidden(!r.Open).Children(func() { ui.Text(c, r.Detail).Selectable(); RawBlock(c, r.Raw, &r.RawScroll, 240) })
						ActionGroup(c).Children(func() {
							for _, a := range []struct{ k, l string }{{"enable", "启用"}, {"disable", "停用"}, {"authenticate", "认证"}, {"install", "安装"}, {"uninstall", "卸载"}, {"trust", "允许本次所见定义"}, {"defer", "以后再说"}} {
								ok, exists := r.Actions[a.k]
								if !exists {
									continue
								}
								a := a
								managedButton(c, a.k, a.l, func() { programSend(r.Operation, r.Ref, r.Version, a.k, "", o.Intent) }, o.Intent == nil || !ok || cat.Unavailable != "" || !programWritable(r.Operation, r.Ref, r.Version))
							}
						})
						programFeedback(c, r.Operation, programCheck(o.ProgramsOptions, r.Operation))
					})
				}
			})
			Pagination(c, cat.Page)
		})
	}
	settingsPreferenceGroup(c, o.Preferences, "native/direct", "CLI 原生直通", "", func() {
		settingsCoreBool(c, "原生队列", &s.Queue, programPreferenceOptions(o.Preferences, &s.Queue))
		settingsCoreBool(c, "会话原生偏好", &s.SessionPreference, programPreferenceOptions(o.Preferences, &s.SessionPreference))
		settingsCoreSelect(c, "CLI 闲置自动回收", &s.Idle, []string{"不询问", "5分钟", "15分钟", "30分钟", "60分钟"}, programPreferenceOptions(o.Preferences, &s.Idle))
	})
}
