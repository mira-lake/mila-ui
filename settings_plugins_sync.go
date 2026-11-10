package mila

import "github.com/egoist/mygo/ui"

type SyncSourceRow struct {
	Ref                                              ManagedRef
	Version                                          uint64
	Operation                                        *ManagedOperation
	Name, Status, Count, Completed, Reason, Progress string
	Selected, Available                              bool
}
type PluginsSyncState struct {
	PluginEnabled, AutoNew PreferenceField[bool]
	Listening, Summary     string
	PluginQuery            string
	Query, Filter          string
	Sources                []*SyncSourceRow
	Page                   PageOptions
	SyncOpen               bool
}
type PluginsSyncOptions struct {
	OpenSync, ReturnToPlugins func()
	SelectedSources           []*SyncSourceRow
	Query                     func(string, string)
	ProgramsOptions
	Preferences PreferencePageOptions
}

// PluginsSyncSettings never reads memory bodies. Each selected source remains an
// independent operation, so partial ACKs cannot overwrite another original row.
func PluginsSyncSettings(c *ui.Context, s *PluginsSyncState, o PluginsSyncOptions) {
	WorkbenchPluginOverview(c, s, o)
	c.Key("sync-settings")
	ui.Column(c).Hidden(!s.SyncOpen).Children(func() { MemorySyncSettings(c, s, o) })
}

// WorkbenchPluginOverview renders N19. OpenSync routes to the host's existing
// N20 page; a nil route retains the inline composition used by the gallery.
func WorkbenchPluginOverview(c *ui.Context, s *PluginsSyncState, o PluginsSyncOptions) {
	QueryBar(c, func() {
		StyleInput(c, ui.TextInput(c, &s.PluginQuery)).Placeholder("搜索工作台插件")
		settingsCoreAction(c, "重新读取同步状态", o.Refresh)
	})
	if containsFold("记忆同步", s.PluginQuery) {
		settingsPreferenceGroup(c, o.Preferences, "plugins/overview", "工作台插件", "与CLI原生插件独立", func() {
			settingsCoreAction(c, "记忆同步", func() {
				if o.OpenSync != nil {
					o.OpenSync()
				} else {
					s.SyncOpen = true
				}
			})
			settingsCoreBool(c, "启用记忆同步插件", &s.PluginEnabled, programPreferenceOptions(o.Preferences, &s.PluginEnabled))
			ui.Text(c, "实际监听："+s.Listening).Selectable()
		})
	} else {
		ui.Text(c, "没有匹配的工作台插件")
	}
}

// MemorySyncSettings renders the same retained N20 rules and sources without
// adding another overview or requiring the inline disclosure to be open.
func MemorySyncSettings(c *ui.Context, s *PluginsSyncState, o PluginsSyncOptions) {
	settingsPreferenceGroup(c, o.Preferences, "sync/rules", "记忆同步规则", s.Summary, func() {
		StyleInput(c, ui.TextInput(c, &s.Query)).Placeholder("搜索同步来源").OnChange(func() {
			if o.Query != nil {
				o.Query(s.Query, s.Filter)
			}
		})
		settingsCoreAction(c, "返回插件总览", func() {
			if o.ReturnToPlugins != nil {
				o.ReturnToPlugins()
			} else {
				s.SyncOpen = false
			}
		})
		settingsCoreBool(c, "自动选择新会话", &s.AutoNew, programPreferenceOptions(o.Preferences, &s.AutoNew))
		ui.Text(c, "来源选择只声明同步意图；收录准入与落盘由接收端负责。")
		StyleInput(c, ui.Select(c, &s.Filter, []string{"全部", "已同步", "等待", "同步中", "需检查", "来源不可用", "未选择"})).OnChange(func() {
			if o.Query != nil {
				o.Query(s.Query, s.Filter)
			}
		})

		var targets []programBatchTarget
		for _, r := range o.SelectedSources {
			if r.Selected && r.Available && programWritable(r.Operation, r.Ref, r.Version) {
				targets = append(targets, programBatchTarget{ref: r.Ref, version: r.Version, operation: r.Operation})
			}
		}
		var syncAll func()
		if len(targets) > 0 && o.Intent != nil {
			syncAll = func() {
				for _, t := range targets {
					programSend(t.operation, t.ref, t.version, "sync", "", o.Intent)
				}
			}
		}
		settingsCoreAction(c, "立即同步所选来源", syncAll)
		count := 0
		for _, r := range s.Sources {
			if !containsFold(r.Name, s.Query) {
				continue
			}
			status := r.Status
			if !r.Selected {
				status = "未选择"
			}
			if s.Filter != "全部" && s.Filter != "" && status != s.Filter {
				continue
			}
			count++
			c.Key(r.Ref)
			SettingsGroup(c, r.Name, status, func() {
				selected := r.Selected
				ui.Checkbox(c, &selected, "选择此来源").Disabled(o.Intent == nil || !r.Available || !programWritable(r.Operation, r.Ref, r.Version)).OnChange(func() { programSend(r.Operation, r.Ref, r.Version, "select-source", boolText(selected), o.Intent) })
				ui.Text(c, "已同步消息："+r.Count+"\n完成时点："+r.Completed+"\n进度："+r.Progress+"\n"+r.Reason).Selectable()
				ActionGroup(c).Children(func() {
					settingsCoreAction(c, "查看来源状态", programRead(o.ProgramsOptions, r.Ref, r.Version, "read"))
					settingsCoreAction(c, "取消此原同步", programCancel(o.ProgramsOptions, r.Operation))
					for _, a := range []struct{ k, l string }{{"sync", "同步此来源"}} {
						a := a
						managedButton(c, a.k, a.l, func() { programSend(r.Operation, r.Ref, r.Version, a.k, "", o.Intent) }, o.Intent == nil || !r.Selected || !r.Available || !programWritable(r.Operation, r.Ref, r.Version))
					}
				})
				programFeedback(c, r.Operation, programCheck(o.ProgramsOptions, r.Operation))
			})
		}
		if count == 0 {
			ui.Text(c, "没有匹配的来源")
		}
		Pagination(c, s.Page)
	})
}
