package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"strings"
)

type directoryRequest struct {
	Target, Epoch, Serial int
	Path                  string
}
type directoryTarget struct{ ID, Adopted, CWD, Matter string }
type directoryDemo struct {
	Controls                                      bool
	Targets                                       [2]directoryTarget
	Target, Epoch, Serial                         int
	Open, Loading, Confirmed, CanUse, English     bool
	Draft, Listing, Parent, Error, Notice, Intent string
	Entries                                       []mila.DirectoryEntry
	View                                          mila.DirectoryPickerState
	Pending, Old                                  directoryRequest
}

func newDirectoryDemo() directoryDemo {
	return directoryDemo{Targets: [2]directoryTarget{{"sample-posix", "/", "/synthetic/session", "Synthetic Matter A"}, {"sample-windows", `D:\Synthetic workspace`, `D:\Synthetic session`, "Synthetic Matter B"}}}
}
func (d *directoryDemo) root() string {
	if d.Target == 1 {
		return `D:\Synthetic workspace`
	}
	return "/"
}
func (d *directoryDemo) open(target int) {
	d.Target = target
	d.Epoch++
	d.Open = true
	d.Controls = true
	d.Draft = d.Targets[target].Adopted
	d.Listing = ""
	d.Entries = nil
	d.Error = ""
	d.Confirmed = false
	d.CanUse = false
	d.Parent = ""
	d.View = mila.DirectoryPickerState{Selected: -1}
	d.request(d.Draft)
}
func (d *directoryDemo) cancel() {
	d.Open = false
	d.Epoch++
	d.Loading = false
	d.Notice = "取消 · 未采用浏览位置"
}
func (d *directoryDemo) request(path string) {
	d.Serial++
	d.Old = d.Pending
	d.Pending = directoryRequest{d.Target, d.Epoch, d.Serial, path}
	d.Loading = true
	d.Error = ""
	d.Draft = path
	d.Notice = "等待手动合成回包；列表仍属于：" + d.Listing
}
func (d *directoryDemo) reply(r directoryRequest, kind string) {
	if !d.Open || r.Target != d.Target || r.Epoch != d.Epoch || r.Serial != d.Serial {
		d.Notice = "已忽略旧目标／旧窗／旧导航回包"
		return
	}
	d.Loading = false
	if kind == "error" {
		d.Error = "合成拒绝：无权读取请求位置 · " + r.Path
		d.Notice = "读取失败；原列表仍属于：" + d.Listing
		return
	}
	d.Error = ""
	d.Listing = r.Path
	d.Confirmed = true
	d.CanUse = kind != "denied"
	d.Parent = ""
	if r.Path != d.root() {
		d.Parent = d.root()
	}
	d.Entries = nil
	d.View.Selected = -1
	if kind != "empty" {
		separator := "/"
		if d.Target == 1 {
			separator = `\`
		}
		prefix := strings.TrimSuffix(r.Path, separator) + separator
		for i, name := range []string{"项目资料", "Shared documents", "用于验证长中文与空格的合成目录 原始名称", "无访问能力的目录", "图像", "Archive", "更多目录一", "更多目录二"} {
			e := mila.DirectoryEntry{ID: fmt.Sprint("synthetic-", i), Name: name, Path: prefix + name}
			if i == 3 {
				e.BlockedReason = "合成权限：不可进入"
			}
			d.Entries = append(d.Entries, e)
		}
	}
	d.Notice = "已读取合成列表；浏览不采用"
	if kind == "empty" {
		d.Notice = "空目录 · 已确认有零个子目录"
	}
}
func (s *State) directory(c *ui.Context) {
	d := &s.Directory
	ui.Text(c, "服务器目录与位置").FontSize(mila.FontTitle).FontWeight(600)
	text(c, "合成节点 · 手动回包 · 不读取运行端目录。目录选择只记录意图。", 14, c.Theme().TextMuted)
	mila.ActionGroup(c).Children(func() {
		for i, t := range d.Targets {
			action(c, fmt.Sprint("directory-target-", i), t.ID, mila.ButtonStyle{}, func() { d.open(i) })
		}
		ui.Checkbox(c, &d.English, "English / 长文案")
	})
	t := d.Targets[d.Target]
	mila.InfoCard(c).Children(func() {
		for _, v := range []string{"项目归属 · 合成项目 A", "项目默认目录（仅未来会话） · " + t.Adopted, "实际 cwd · " + t.CWD, "Matter · " + t.Matter, "补充根 · 合成失效登记（不替换 cwd）"} {
			ui.Text(c, v).Selectable()
		}
		mila.ActionGroup(c).Children(func() {
			for _, purpose := range []string{"更改项目默认", "请求切换 cwd", "请求关联 Matter", "添加补充根", "移除失效补充根"} {
				action(c, purpose, purpose, mila.ButtonStyle{}, func() { d.Intent = purpose + " · 原目标 " + t.ID + " · 仅意图，未执行业务" })
			}
		})
		ui.Text(c, d.Intent).Selectable()
	})
	ui.Text(c, d.Notice).Selectable()
	code(c, "mila.DirectoryPicker · directory.go\ndocs/directory.md · 调用方负责目标、读取、权限及实际应用。")
	labels := mila.DirectoryLabels{Title: "服务器目录", Server: "合成节点", Purpose: "用途", Path: "绝对路径稿", Go: "前往", Parent: "上一级", Close: "关闭", Cancel: "取消", Use: "使用此目录", Adopted: "原已采用路径", Listing: "当前列表所属位置", Position: "本次采用候选", Status: d.Notice}
	if d.English {
		labels = mila.DirectoryLabels{Title: "Choose a server directory", Server: "Synthetic node", Purpose: "Purpose", Path: "Absolute server path", Go: "Go", Parent: "Parent", Close: "Close", Cancel: "Cancel", Use: "Use directory", Adopted: "Previously adopted", Listing: "Listing belongs to", Position: "Candidate", Status: d.Notice}
	}
	denied := ""
	if d.Confirmed && !d.CanUse {
		denied = "合成权限：可以查看，不能选择此位置"
	}
	c.Key(fmt.Sprintf("directory-%d-%d", d.Target, d.Epoch))
	mila.DirectoryPicker(c, &d.Open, &d.Draft, &d.View, mila.DirectoryOptions{Labels: labels, Server: t.ID, Purpose: "项目默认目录 · 只影响未来会话；此处仅局部演示", AdoptedPath: t.Adopted, ListingPath: d.Listing, Parent: d.Parent, Entries: d.Entries, Confirmed: d.Confirmed, CanUse: d.CanUse, Loading: d.Loading, Error: d.Error, DeniedReason: denied, Navigate: d.request, Cancel: d.cancel, Use: func(path string) {
		d.Targets[d.Target].Adopted = path
		d.Intent = t.ID + " · 合成局部采用值：" + path + "；业务应用未执行"
		d.Open = false
		d.Epoch++
		d.Notice = "仅采用目录选择；实际 cwd / Matter 未变"
	}, Details: func() {
		c.Key("directory-manual")
		ui.Collapsible(c, "手动合成回包", &d.Controls, func() {
			mila.ActionGroup(c).Children(func() {
				for _, x := range []struct{ key, label string }{{"ok", "回包：目录"}, {"empty", "回包：空目录"}, {"error", "回包：读取拒绝"}, {"denied", "回包：不可选择"}} {
					action(c, "directory-reply-"+x.key, x.label, mila.ButtonStyle{Size: mila.Small}, func() { d.reply(d.Pending, x.key) })
				}
				action(c, "directory-old", "注入旧回包", mila.ButtonStyle{Size: mila.Small}, func() { d.reply(d.Old, "ok") })
				action(c, "directory-switch", "切换合成节点", mila.ButtonStyle{Size: mila.Small}, func() { d.open(1 - d.Target) })
			})
		})
	}})
}
