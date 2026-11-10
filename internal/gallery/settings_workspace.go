package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type settingsWorkspaceDemo struct {
	Host  settingsGeneralHost
	Model mila.WorkspaceSettingsState
	Last  mila.WorkspaceIntent
}

func newSettingsWorkspaceDemo() *settingsWorkspaceDemo {
	d := &settingsWorkspaceDemo{}
	d.Model.Ref = mila.PreferenceRef{Target: "workspace", Window: "g12-window", Source: "synthetic", Scope: "workspace"}
	settingsGeneralInit(&d.Host, &d.Model.Default, "workspace-default", "当前检出目录", "未来会话")
	settingsGeneralInit(&d.Host, &d.Model.Baseline, "workspace-baseline", "本地分支", "未来工作树")
	settingsGeneralInit(&d.Host, &d.Model.Submodules, "workspace-submodules", "递归", "未来工作树")
	settingsGeneralInit(&d.Host, &d.Model.Location, "workspace-location", "/synthetic/worktrees/团队", "未来工作树")
	d.Model.ExecutionTarget = "合成节点 · 已检出项目"
	d.Model.ExecutionPath = "/synthetic/project/current"
	d.Model.Status = "已读取两个合成工作树；打开或清理不改变当前执行位置。"
	d.Model.Trees = []mila.WorkspaceTree{{ID: "one", Server: "合成节点", Root: "/synthetic/project", Worktree: "/synthetic/project/current", Ref: "main", Status: "当前执行目录", CanOpen: true}, {ID: "two", Server: "合成节点", Root: "/synthetic/project", Worktree: "/synthetic/worktrees/资料整理", Ref: "feature/docs", Status: "空闲", CanOpen: true, CanClean: true}}
	return d
}
func (d *settingsWorkspaceDemo) View(c *ui.Context) {
	mila.SettingsPage(c, true, &d.Host.Scroll, func() { d.content(c) })
}

func (d *settingsWorkspaceDemo) content(c *ui.Context) {

	o := mila.WorkspaceSettingsOptions{PreferencePageOptions: d.Host.options(c), Intent: func(x mila.WorkspaceIntent) { d.Last = x }, Check: func(x mila.WorkspaceIntent) { d.Host.LastAction = "核对原工作树请求" }}
	o.Directory = mila.DirectoryOptions{Labels: mila.DirectoryLabels{Title: "服务器创建候选", Server: "节点", Purpose: "用途", Path: "路径", Go: "转到", Parent: "上级", Close: "关闭", Cancel: "取消", Use: "采用候选", Adopted: "原候选", Listing: "列表位置", Position: "当前浏览", Status: "合成列表 · 已确认可选"}, Server: "合成节点", Purpose: "新工作树位置", AdoptedPath: d.Model.Location.Value, ListingPath: "/synthetic/worktrees", Confirmed: true, CanUse: true, Entries: []mila.DirectoryEntry{{ID: "team", Name: "团队目录", Path: "/synthetic/worktrees/团队"}}, Navigate: func(path string) { d.Model.PickerDraft = path; d.Host.LastAction = "请求合成目录列表" }, Use: func(path string) { d.Model.Location.Edit(path); d.Model.PickerOpen = false }, Cancel: func() { d.Host.LastAction = "取消选择，未创建" }}
	mila.WorkspaceSettings(c, &d.Model, o)
	d.Host.test(c, func() {
		mila.ActionGroup(c).Children(func() {
			for _, r := range []struct {
				label string
				state mila.SaveState
			}{{"合成工作树确认", mila.Confirmed}, {"合成工作树失败", mila.SaveFailed}, {"合成工作树未知", mila.SaveUnknown}} {
				action(c, r.label, r.label, mila.ButtonStyle{Size: mila.Small}, func() {
					sent := d.Last
					d.Host.publish(func() { d.Model.Receive(sent, r.state, "仅合成回执，未执行Git") })
				})
			}
		})
		d.Host.receipts(c)
	})
}
