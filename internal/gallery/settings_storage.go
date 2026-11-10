package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type settingsStorageDemo struct {
	Host  settingsGeneralHost
	Model mila.StorageSettingsState
	Last  mila.StorageCleanupIntent
}

func newSettingsStorageDemo() *settingsStorageDemo {
	d := &settingsStorageDemo{}
	d.Model.Ref = mila.PreferenceRef{Target: "storage", Window: "g12-window", Source: "synthetic", Scope: "local-center-node"}
	settingsGeneralInit(&d.Host, &d.Model.ArchiveClean, "archive-clean", false, "以后归档")
	settingsGeneralInit(&d.Host, &d.Model.Exclusive, "archive-exclusive", false, "以后归档")
	settingsGeneralInit(&d.Host, &d.Model.Rebuild, "archive-rebuild", false, "以后恢复归档")
	settingsGeneralInit(&d.Host, &d.Model.Retention, "archive-retention", "仅保留对话", "以后归档")
	d.Model.Scope = mila.StorageCleanupScope{Range: "已删除会话及残留", Project: "合成项目"}
	d.Model.ObservedAt = "合成观察 01:20:00"
	d.Model.Endpoints = []mila.StorageEndpoint{{ID: "center", Name: "中心", At: d.Model.ObservedAt, Status: "合成完整观察", Database: "1,048,576 字节", Attachments: "0 字节（已确认）", Reusable: "262,144 字节", NativeDirectory: "不适用", Files: []mila.StorageFile{{ID: "db", Kind: "记录库", Path: "/synthetic/center/records.sqlite", Logical: "1,048,576 字节", Allocated: "1,052,672 字节"}, {ID: "wal", Kind: "WAL", Path: "/synthetic/center/records.sqlite-wal", Logical: "0 字节", Allocated: "0 字节"}, {ID: "shm", Kind: "共享内存", Path: "/synthetic/center/records.sqlite-shm", Logical: "32,768 字节", Allocated: "32,768 字节"}}}, {ID: "node", Name: "节点", At: "合成旧观察 01:10:00", Status: "离线 · 保留旧读数；附件未知", Database: "524,288 字节（旧观察）", Attachments: "未知 · 节点不可达", Reusable: "未知", NativeDirectory: "/synthetic/native-cli（不计可释放）", Files: []mila.StorageFile{{ID: "attachments", Kind: "受管附件", Path: "/synthetic/node/attachments", Logical: "未知", Allocated: "未知", Reason: "节点不可达"}}}}
	d.Model.Archives = []mila.ArchiveEntry{{ID: "archive-one", Name: "合成归档记录", Time: "合成归档时间", Detail: "合成节点 · 原生来源未取得", Retention: "仅对话；附件字节缺失不能恢复"}}
	d.Model.RebuildStatus = "未重建 · 不接回执行"
	d.Model.RebuildSource = "候选来源：原账号环境历史接口及原生文件；本例未读取"
	d.Model.RebuildGaps = "原生子代理、自有章节、侧聊组织与已删除附件保留缺口"
	return d
}
func (d *settingsStorageDemo) View(c *ui.Context) {
	mila.SettingsPage(c, true, &d.Host.Scroll, func() { d.content(c) })
}

func (d *settingsStorageDemo) content(c *ui.Context) {

	o := mila.StorageSettingsOptions{PreferencePageOptions: d.Host.options(c), Cleanup: func(x mila.StorageCleanupIntent) { d.Last = x }, Check: func(x mila.StorageCleanupIntent) { d.Host.LastAction = "核对原清理号" }, ReadArchive: func(id string) { d.Host.LastAction = "阅读原记录 " + id }}
	mila.StorageSettings(c, &d.Model, o)
	d.Host.test(c, func() {
		mila.ActionGroup(c).Children(func() {
			action(c, "storage-partial", "合成部分完成", mila.ButtonStyle{}, func() {
				d.Model.ReceiveCleanup(d.Last.Token, mila.SaveFailed, "2个目标，1个未完成（去重）", "中心完成，节点未清；保留余项", []mila.LifecyclePart{{ID: "center", Name: "中心记录与附件", Status: "已完成", State: mila.LifecycleSucceeded, Detail: "合成收尾；无实际删除"}, {ID: "node", Name: "节点记录与附件", Status: "未完成", State: mila.LifecycleFailed, Detail: "合成节点离线；归属未知附件保留"}})
			})
			action(c, "storage-unknown", "合成结果未知", mila.ButtonStyle{}, func() {
				d.Model.ReceiveCleanup(d.Last.Token, mila.SaveUnknown, "范围已冻结", "原号待核，不能重发", nil)
			})
			action(c, "storage-refresh-error", "合成刷新失败", mila.ButtonStyle{}, func() {
				r := d.Model.BeginRead()
				d.Model.ApplyRead(r, nil, "不可采用的新时点", "合成离线")
			})
		})
		d.Host.receipts(c)
	})
}
