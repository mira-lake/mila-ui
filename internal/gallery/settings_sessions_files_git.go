package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type settingsSessionsFilesGitDemo struct {
	Host                                           settingsGeneralHost
	Sessions                                       mila.SessionsSettingsState
	Files                                          mila.FilesSettingsState
	Git                                            mila.GitSettingsState
	Page                                           int
	Scroll                                         [3]ui.ScrollState
	DirectoryOpen, ArchiveOpen, DirectoryConfirmed bool
	DirectoryDraft, DirectoryListing               string
	DirectoryOriginal                              mila.PreferenceRef
	DirectoryVersion                               uint64
	DirectoryState                                 mila.DirectoryPickerState
	ArchiveTab                                     int
	ArchiveLists                                   [2]ui.ListState
}

func newSettingsSessionsFilesGitDemo() *settingsSessionsFilesGitDemo {
	d := &settingsSessionsFilesGitDemo{}
	settingsGeneralInit(&d.Host, &d.Sessions.ProjectOrder, "d.Sessions.ProjectOrder", "最近活动", "本设备列表偏好")
	settingsGeneralInit(&d.Host, &d.Sessions.SessionOrder, "d.Sessions.SessionOrder", "最近活动", "本设备列表偏好")
	settingsGeneralInit(&d.Host, &d.Sessions.Count, "d.Sessions.Count", "5", "本设备列表偏好")
	settingsGeneralInit(&d.Host, &d.Sessions.Start, "d.Sessions.Start", "/synthetic/projects", "本设备列表偏好")
	settingsGeneralInit(&d.Host, &d.Sessions.Tree, "d.Sessions.Tree", false, "本设备列表偏好")
	d.Sessions.ArchiveCount = mila.ValueOptions{Label: "已归档", Missing: "数量未知 · 未读取真实归档"}
	settingsGeneralInit(&d.Host, &d.Files.Layout, "d.Files.Layout", "分栏", "以后打开文件的设备默认")
	settingsGeneralInit(&d.Host, &d.Files.Code, "d.Files.Code", "视觉折行", "以后打开文件的设备默认")
	settingsGeneralInit(&d.Host, &d.Files.Table, "d.Files.Table", "视觉折行", "以后打开文件的设备默认")
	settingsGeneralInit(&d.Host, &d.Files.Terminal, "d.Files.Terminal", "视觉折行", "以后打开文件的设备默认")
	settingsGeneralInit(&d.Host, &d.Files.Collapse, "d.Files.Collapse", true, "以后打开文件的设备默认")
	settingsGeneralInit(&d.Host, &d.Git.List, "d.Git.List", "目录树", "后台Git偏好")
	settingsGeneralInit(&d.Host, &d.Git.Layout, "d.Git.Layout", "统一", "后台Git偏好")
	settingsGeneralInit(&d.Host, &d.Git.Wrap, "d.Git.Wrap", "视觉折行", "后台Git偏好")
	settingsGeneralInit(&d.Host, &d.Git.Expanded, "d.Git.Expanded", "展开", "后台Git偏好")
	settingsGeneralInit(&d.Host, &d.Git.Style, "d.Git.Style", "遵循仓库习惯", "后台Git偏好")
	settingsGeneralInit(&d.Host, &d.Git.Language, "d.Git.Language", "遵循仓库习惯", "后台Git偏好")
	settingsGeneralInit(&d.Host, &d.Git.Instructions, "d.Git.Instructions", "", "后台Git偏好")
	settingsGeneralInit(&d.Host, &d.Git.Prefix, "d.Git.Prefix", "synthetic/", "后台Git偏好")
	return d
}
func (d *settingsSessionsFilesGitDemo) View(c *ui.Context) {
	mila.ActionGroup(c).Children(func() {
		for i, label := range []string{"会话与项目", "文件与阅读", "Git偏好"} {
			i := i
			action(c, label, label, mila.ButtonStyle{}, func() { d.Page = i })
		}
	})
	for i := 0; i < 3; i++ {
		c.Key(i)
		mila.SettingsPage(c, d.Page == i, &d.Scroll[i], func() {
			d.content(c, i)
			d.Host.controls(c)
		})
	}
	d.surfaces(c)
}

func (d *settingsSessionsFilesGitDemo) content(c *ui.Context, i int) {
	switch i {
	case 0:
		o := d.Host.options(c)
		o.Action = func(id string) {
			d.Host.LastAction = id
			switch id {
			case "archive":
				d.ArchiveOpen = true
			case "directory":
				d.DirectoryOriginal = d.Sessions.Start.Ref
				d.DirectoryVersion = d.Sessions.Start.Version
				d.DirectoryDraft = d.Sessions.Start.Value
				d.DirectoryListing = ""
				d.DirectoryConfirmed = false
				d.DirectoryOpen = true
			}
		}
		if d.Host.Composed && !d.Host.Active {
			o.Action = nil
		}
		mila.SessionsSettings(c, &d.Sessions, o)
	case 1:
		mila.FilesSettings(c, &d.Files, d.Host.options(c))
	case 2:
		mila.GitSettings(c, &d.Git, d.Host.options(c))
	}
}

func (d *settingsSessionsFilesGitDemo) surfaces(c *ui.Context) {
	c.Key("sessions-start-picker")
	mila.DirectoryPicker(c, &d.DirectoryOpen, &d.DirectoryDraft, &d.DirectoryState, mila.DirectoryOptions{
		Labels: mila.DirectoryLabels{Title: "添加项目的起始目录", Server: "合成节点", Purpose: "用途", Path: "服务器绝对路径", Go: "读取此位置", Parent: "上一级", Close: "关闭", Cancel: "取消", Use: "使用此目录", Position: "候选", Adopted: "已存起点", Listing: "列表所属", Status: "合成宿主 · 只手动回包"},
		Server: d.DirectoryOriginal.Source, Purpose: "预填以后添加项目", AdoptedPath: d.Sessions.Start.Value, ListingPath: d.DirectoryListing, Confirmed: d.DirectoryConfirmed, CanUse: d.DirectoryConfirmed,
		Navigate: func(path string) {
			d.DirectoryDraft = path
			d.DirectoryConfirmed = false
			d.Host.LastAction = "read-directory:" + path
		},
		Use: func(path string) {
			if d.DirectoryOriginal == d.Sessions.Start.Ref && d.DirectoryVersion == d.Sessions.Start.Version && d.DirectoryConfirmed && path == d.DirectoryListing {
				d.Sessions.Start.Edit(path)
				d.Host.Pending = append(d.Host.Pending, d.Sessions.Start.Begin("save"))
				d.DirectoryOpen = false
			}
		},
		Cancel: func() { d.DirectoryOpen = false; d.DirectoryConfirmed = false }, Details: func() {
			action(c, "directory-reply", "回合成目录结果", mila.ButtonStyle{}, func() { d.DirectoryListing = d.DirectoryDraft; d.DirectoryConfirmed = true })
		},
	})
	c.Key("settings-archive")
	mila.Surface(c, &d.ArchiveOpen, mila.SurfaceOptions{Label: "归档管理 · 合成Scope"}, func() {
		ui.Text(c, "归档管理 · "+d.Sessions.Start.Ref.Scope)
		action(c, "archive-close", "返回设置现场", mila.ButtonStyle{Variant: mila.Quiet}, func() { d.ArchiveOpen = false })
	}, func() {
		tabs := ui.SegmentedBase(c, &d.ArchiveTab, 2)
		tabs.Track.Children(func() {
			for i, label := range []string{"会话", "项目"} {
				mila.StyleChoice(c, tabs.Segment(i), d.ArchiveTab == i).Children(func() { ui.Text(c, label) })
			}
		})
		for i := 0; i < 2; i++ {
			c.Key(i)
			ui.Column(c).Hidden(d.ArchiveTab != i).Children(func() {
				mila.ArchiveList(c, &d.ArchiveLists[i], mila.ArchiveListOptions{Label: "合成归档列表 · 未读取真实记录", Height: 240, Rows: []mila.ArchiveEntry{{ID: "synthetic-only", Name: "合成归档条目", Detail: "只读示例", Time: "时间未知", Retention: "无真实历史读取"}}})
			})
		}
	}, nil, nil)

}
