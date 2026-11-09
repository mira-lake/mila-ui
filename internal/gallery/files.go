package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"image"
	"image/color"
	"strings"
)

// filesDemo is a synthetic host. No disk/network operations or chat draft exist.
type filesDemo struct {
	Workspace                            *mila.FileWorkspace
	Workspaces                           [2]mila.FileWorkspace
	Tree                                 *mila.FileTreeState
	Trees                                [2]mila.FileTreeState
	Pending                              mila.FileSave
	Requests                             []mila.FileSave
	Last                                 string
	Session                              int
	Visible, Connected, Paused, Expanded bool
	Preview                              mila.ImagePreview
	Picture                              *ui.Bitmap
}

func newFilesDemo() *filesDemo {
	d := &filesDemo{Visible: true, Connected: true}
	d.Workspace = &d.Workspaces[0]
	d.Tree = &d.Trees[0]
	r := mila.FileRef{Server: "合成服务器 A", Session: "会话甲", Root: "/workspace", Source: "disk", Window: "gallery-files-1"}
	*d.Tree = mila.FileTreeState{Ref: r, CWD: "/workspace", Nodes: []*mila.FileNode{{ID: "docs", Name: "资料", Path: "/workspace/资料", Directory: true}, {ID: "src", Name: "源码", Path: "/workspace/源码", Directory: true}}}
	d.Trees[1] = mila.FileTreeState{Ref: r, CWD: "/workspace", Nodes: []*mila.FileNode{{ID: "docs", Name: "资料", Path: "/workspace/资料", Directory: true}, {ID: "src", Name: "源码", Path: "/workspace/源码", Directory: true}}}
	d.Trees[1].Ref.Server = "合成服务器 B"
	d.Trees[1].Ref.Session = "会话乙"
	for _, p := range []string{"/workspace/资料/说明.md", "/workspace/源码/说明.md", "/workspace/中文 空格 [a].md"} {
		r.Path = p
		doc := d.Workspace.Open(r)
		doc.ApplyRead(doc.BeginRead(), mila.FileSnapshot{Ref: r, Version: "read-1", Text: "# 文件材料\r\n\r\n**准确原文。**中文与尾空格  \r\n" + strings.Repeat("一行长中文材料，读稿与编辑稿分离。\r\n", 60), Kind: "markdown", Encoding: "UTF-8", State: mila.FileComplete, Writable: true})
	}
	img := image.NewRGBA(image.Rect(0, 0, 320, 180))
	for y := 0; y < 180; y++ {
		for x := 0; x < 320; x++ {
			img.Set(x, y, color.RGBA{uint8(x % 256), uint8(y), 100, 255})
		}
	}
	d.Picture = ui.NewBitmap(img)
	return d
}
func (d *filesDemo) readerOptions() mila.FileReaderOptions {
	return mila.FileReaderOptions{Height: 280, Save: func(t mila.FileSave) {
		d.Pending = t
		d.queue(t)
		d.Last = "已冻结原文件保存请求；等待手动合成回执"
	}, Reconcile: func(t mila.FileSave) { d.Pending = t; d.queue(t); d.Last = "核对原请求，不重写" }, Refresh: func(t mila.FileRead) {
		for _, doc := range d.Workspace.Items {
			if doc.Ref == t.Ref {
				doc.ApplyRead(t, doc.Disk)
			}
		}
	}, Download: func(r mila.FileRef) { d.Last = "下载意图：" + r.Path }, Insert: func(r mila.FileRef, text string) { d.Last = "追加原会话 " + r.Session + " 独立段落：" + text }}
}
func (d *filesDemo) View(c *ui.Context) {
	ui.Column(c).FillWidth().MinWidth(0).Gap(mila.SpaceControl).Children(func() {
		ui.Text(c, "文件树与版本化正文").FontSize(mila.FontTitle).FontWeight(600)
		ui.Text(c, "合成宿主 · 不读取或写入真实文件").FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
		mila.ActionGroup(c).Children(func() {
			action(c, "file-session", "切服务器／会话", mila.ButtonStyle{}, func() {
				d.Workspace.SuspendReads()
				d.Tree.CancelReads()
				d.Session = 1 - d.Session
				d.Workspace = &d.Workspaces[d.Session]
				d.Tree = &d.Trees[d.Session]
				r := d.Tree.Ref
				if d.Session == 1 {
					r.Server = "合成服务器 B"
					r.Session = "会话乙"
				} else {
					r.Server = "合成服务器 A"
					r.Session = "会话甲"
				}
				r.Path = "/workspace/资料/说明.md"
				doc := d.Workspace.Current
				if doc == nil {
					doc = d.Workspace.Open(r)
				}
				if doc.Disk.Version == "" {
					doc.ApplyRead(doc.BeginRead(), mila.FileSnapshot{Ref: r, Version: "b1", Text: "# 第二来源\n同叶名，不合并。", Kind: "markdown", State: mila.FileComplete, Encoding: "UTF-8", Writable: true})
				}
				d.Tree.Ref = r
				d.subscription()
			})
			action(c, "file-hidden", "隐藏／显示", mila.ButtonStyle{}, func() { d.Visible = !d.Visible; d.subscription() })
			action(c, "file-connection", "连接／断开", mila.ButtonStyle{}, func() { d.Connected = !d.Connected; d.subscription() })
			action(c, "file-pause", "暂停／恢复订阅", mila.ButtonStyle{}, func() { d.Paused = !d.Paused; d.subscription() })
			action(c, "file-leave", "离开工作区", mila.ButtonStyle{}, func() {
				if d.Workspace.RequestLeave() {
					d.Last = "导航意图：回对话并聚焦"
				}
			})
		})
		c.Key("file-tree-demo")
		ui.Column(c).Hidden(!d.Visible).FillWidth().Children(func() {
			mila.FileTree(c, d.Tree, mila.FileTreeOptions{Read: func(t mila.FileTreeRead) {
				d.Last = "原目录读取意图：" + t.Node
				d.Tree.Apply(t, []*mila.FileNode{{ID: t.Node + "/readme", Name: "说明.md", Path: d.Tree.CWD + "/" + t.Node + "/说明.md"}}, "")
				d.subscription()
			}, Open: func(r mila.FileRef) {
				doc := d.Workspace.Open(r)
				if doc.Disk.Version == "" {
					doc.ApplyRead(doc.BeginRead(), mila.FileSnapshot{Ref: r, Version: "1", Text: "# 新已读文件", Kind: "markdown", Encoding: "UTF-8", State: mila.FileComplete, Writable: true})
				}
				d.subscription()
			}})
		})
		mila.ActionGroup(c).Children(func() {
			for _, state := range []mila.FileContent{mila.FileComplete, mila.FilePartial, mila.FileMissing, mila.FileDenied, mila.FileUnsupported, mila.FileReadFailed} {
				action(c, fmt.Sprint("file-state-", state), []string{"等待", "完整", "部分", "不存在", "无权限", "不支持", "失败"}[state], mila.ButtonStyle{Size: mila.Small}, func() {
					doc := d.Workspace.Current
					if doc == nil {
						return
					}
					s := doc.Disk
					s.State = state
					if state == mila.FileMissing || state == mila.FileDenied || state == mila.FileUnsupported {
						s.Text = ""
					}
					s.Detail = "合成状态观察"
					doc.ApplyRead(doc.BeginRead(), s)
				})
			}
			action(c, "file-code", "Go 源码", mila.ButtonStyle{Size: mila.Small}, func() {
				r := d.Tree.Ref
				r.Path = "/workspace/code.go"
				doc := d.Workspace.Open(r)
				doc.ApplyRead(doc.BeginRead(), mila.FileSnapshot{Ref: r, Version: "go1", Text: "package sample\n\nfunc greeting() string { return \"你好\" }\n", Kind: "code", Language: "go", State: mila.FileComplete, Encoding: "UTF-8", Writable: true})
				doc.Mode = "源码"
			})
			action(c, "file-empty", "真空文件", mila.ButtonStyle{Size: mila.Small}, func() {
				if doc := d.Workspace.Current; doc != nil {
					s := doc.Disk
					s.Text = ""
					s.State = mila.FileComplete
					doc.ApplyRead(doc.BeginRead(), s)
				}
			})
			action(c, "file-outside", "只读外部路径", mila.ButtonStyle{Size: mila.Small}, func() {
				r := d.Tree.Ref
				r.Path = "/outside/只读.txt"
				doc := d.Workspace.Open(r)
				doc.ApplyRead(doc.BeginRead(), mila.FileSnapshot{Ref: r, Version: "out1", Text: "工作区外的原文\n", Kind: "text", State: mila.FileComplete, Encoding: "UTF-8", Outside: true})
			})
			action(c, "file-image", "合成图片", mila.ButtonStyle{Size: mila.Small}, func() {
				r := d.Tree.Ref
				r.Path = "/workspace/image.png"
				doc := d.Workspace.Open(r)
				item := mila.MediaItem{Ref: mila.MediaRef{Window: r.Window, Target: r.Path, Message: r.Session, Position: "file"}, Name: "image.png", Picture: d.Picture, Availability: mila.MediaReady}
				item.Preview = func(mila.MediaRef) { d.Preview.Open(item) }
				doc.ApplyRead(doc.BeginRead(), mila.FileSnapshot{Ref: r, Version: "img1", Kind: "image", State: mila.FileComplete, Media: item})
			})
		})
		mila.ActionGroup(c).Children(func() {
			for _, state := range []mila.SaveState{mila.Confirmed, mila.SaveFailed, mila.SaveUnknown} {
				action(c, fmt.Sprint("file-reply-", state), map[mila.SaveState]string{mila.Confirmed: "成功回执", mila.SaveFailed: "失败回执", mila.SaveUnknown: "未知回执"}[state], mila.ButtonStyle{Size: mila.Small}, func() {
					for _, token := range d.Requests {
						for _, workspace := range d.Workspaces {
							for _, doc := range workspace.Items {
								if doc.Ref == token.Ref {
									doc.ApplySave(token, mila.FileSaveReply{State: state, Version: fmt.Sprint("saved-", token.Request), Detail: "合成原请求回执"})
								}
							}
						}
					}
					if state != mila.SaveUnknown {
						d.Requests = nil
					}
				})
			}
			action(c, "file-external", "磁盘变动", mila.ButtonStyle{Size: mila.Small}, func() {
				if doc := d.Workspace.Current; doc != nil {
					s := doc.Disk
					s.Version = "external-2"
					s.Text = "# 外部新内容\n"
					doc.ApplyRead(doc.BeginRead(), s)
				}
			})
			action(c, "file-location", "显式定位第30行", mila.ButtonStyle{Size: mila.Small}, func() {
				if doc := d.Workspace.Current; doc != nil {
					doc.Locate(mila.FileLocation{Ref: doc.Ref, Version: doc.Disk.Version, ID: fmt.Sprint("loc-", len(d.Last)), Line: 30, Column: 2})
					d.Last += "定位"
				}
			})
		})
		c.Key("file-workspace-demo")
		ui.Column(c).Hidden(!d.Visible).FillWidth().Children(func() {
			mila.FileWorkspaceView(c, d.Workspace, mila.FileWorkspaceOptions{Reader: d.readerOptions(), Narrow: func() bool { w, _ := c.Size(); return w < 720 }(), Expanded: d.Expanded, Expand: func() { d.Expanded = !d.Expanded; d.Last = "宿主布局切换意图" }, Back: func() { d.Last = "回对话并聚焦" }, Leave: func() { d.Last = "原离开意图已确认" }})
		})
		ui.Text(c, d.Last).Selectable()
		mila.ImagePreviewSurface(c, &d.Preview)
	})
}
func (d *filesDemo) subscription() {
	path := ""
	if d.Workspace.Current != nil {
		path = d.Workspace.Current.Ref.Path
	}
	q := d.Tree.Subscription(d.Visible, d.Connected, d.Paused, path)
	if !q.Active {
		d.Workspace.SuspendReads()
	}
	d.Last = fmt.Sprintf("订阅意图 active=%v directories=%v current=%s", q.Active, q.Directories, q.CurrentPath)
}

func (d *filesDemo) queue(t mila.FileSave) {
	for _, v := range d.Requests {
		if v == t {
			return
		}
	}
	d.Requests = append(d.Requests, t)
}
