package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"strings"
)

type SettingsPluginsSyncDemo struct {
	Host  ProgramNativeHost
	Model mila.PluginsSyncState
	All   []*mila.SyncSourceRow
}

func NewSettingsPluginsSyncDemo() *SettingsPluginsSyncDemo {
	d := &SettingsPluginsSyncDemo{}
	programNativeField(&d.Host, &d.Model.PluginEnabled, "sync-plugin", true)
	programNativeField(&d.Host, &d.Model.AutoNew, "sync-auto-new", false)
	d.Model.Listening = "未连接真实监听器"
	d.Model.Summary = "公开合成来源 · 全量数量未知"
	d.Model.Filter = "全部"
	d.Model.SyncOpen = true
	for i, status := range []string{"已同步", "等待", "同步中", "需检查", "来源不可用", "未选择", "已同步", "等待", "同步中", "需检查", "来源不可用", "未选择"} {
		op := d.Host.operation(fmt.Sprint("source-", i))
		d.Model.Sources = append(d.Model.Sources, &mila.SyncSourceRow{Ref: op.Ref, Version: 1, Operation: op, Name: fmt.Sprintf("公开会话来源 %d", i), Status: status, Count: "未知", Completed: "未确认", Progress: "未知", Reason: "只含公开合成摘要；不读取正文", Selected: i%6 != 5, Available: i%6 != 4})
	}
	d.All = d.Model.Sources
	d.Model.Page = mila.PageOptions{Page: 1, PageSize: 6, Loaded: 6, Total: -1}
	d.Model.Page.Next = func() { d.Model.Page.Page++; d.applyPage() }
	d.Model.Page.Previous = func() {
		if d.Model.Page.Page > 1 {
			d.Model.Page.Page--
			d.applyPage()
		}
	}
	d.applyPage()
	return d
}
func (d *SettingsPluginsSyncDemo) View(c *ui.Context) {
	mila.SettingsPage(c, true, &d.Host.Scroll, func() { d.content(c) })
}

func (d *SettingsPluginsSyncDemo) content(c *ui.Context) {

	mila.PluginsSyncSettings(c, &d.Model, d.options(c))
	d.Host.controls(c)
}

func (*SettingsPluginsSyncDemo) Title() string { return "工作台插件与记忆同步" }

func (d *SettingsPluginsSyncDemo) applyPage() {
	all := []*mila.SyncSourceRow{}
	for _, r := range d.All {
		status := r.Status
		if !r.Selected {
			status = "未选择"
		}
		if !strings.Contains(strings.ToLower(r.Name), strings.ToLower(d.Model.Query)) {
			continue
		}
		if d.Model.Filter != "全部" && d.Model.Filter != "" && d.Model.Filter != status {
			continue
		}
		all = append(all, r)
	}
	start := min((d.Model.Page.Page-1)*6, len(all))
	end := min(start+6, len(all))
	d.Model.Sources = all[start:end]
	d.Model.Page.Loaded = end - start
	d.Model.Page.HasMore = end < len(all)
}

func (d *SettingsPluginsSyncDemo) options(c *ui.Context) mila.PluginsSyncOptions {
	return mila.PluginsSyncOptions{SelectedSources: d.All, Query: func(q, filter string) { d.Model.Page.Page = 1; d.applyPage() }, Preferences: d.Host.prefs(c), ProgramsOptions: d.Host.options(c, func(x mila.ProgramIntent, state mila.SaveState) {
		for _, r := range d.All {
			if r.Ref == x.Request.Ref {
				programNativeReceive(r.Operation, x, state, func() {
					r.Version = r.Operation.Version
					if x.Request.Operation == "select-source" {
						r.Selected = x.Value == "true"
					}
					r.Progress = "仅原来源合成回执；真实进度未观测"
				})
			}
		}
	})}
}
