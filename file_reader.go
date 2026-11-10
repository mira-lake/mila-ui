package mila

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
)

type FileReaderOptions struct {
	Height    float32
	Save      func(FileSave)
	Reconcile func(FileSave)
	Refresh   func(FileRead)
	Download  func(FileRef)
	Insert    func(FileRef, string)
}

// FileReader composes the same retained document across rendered/source/edit modes.
// Insert is only an independent-paragraph append intent to the original session.
func FileReader(c *ui.Context, d *FileDocument, o FileReaderOptions) ui.Element {
	return ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceInline).Children(func() {
		ui.Text(c, d.Ref.Path).Selectable()
		ActionGroup(c).Children(func() {
			for _, mode := range []string{"阅读", "源码", "编辑"} {
				c.Key(mode)
				StyleButton(c, ui.Button(c, mode), ButtonStyle{Variant: Quiet, Size: Small}).Disabled(mode == "编辑" && !d.Editable()).OnClick(func() { d.Mode = mode })
			}
			StyleButton(c, ui.Button(c, "刷新"), ButtonStyle{Size: Small}).Disabled(o.Refresh == nil).OnClick(func() { o.Refresh(d.BeginRead()) })
			services := c.Services()
			StyleButton(c, ui.Button(c, "复制磁盘原文"), ButtonStyle{Size: Small}).Disabled(d.Disk.State != FileComplete).OnClick(func() { services.WriteClipboard(d.Disk.Text) })
		})
		if d.ReadOnlyReason != "" {
			ui.Text(c, d.ReadOnlyReason).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
		}
		if d.read.Request != 0 {
			ui.Text(c, "读取中 · 保留已读内容").FontSize(FontCaption)
		}
		if d.ReadError != "" {
			ui.Text(c, d.ReadError).TextColor(c.Theme().Danger)
		}
		if d.Disk.Detail != "" {
			ui.Text(c, d.Disk.Detail).Selectable()
		}
		if d.LocationFeedback != "" {
			ui.Text(c, d.LocationFeedback).FontSize(FontCaption)
		}
		if d.Disk.State == FileWaiting {
			ui.Text(c, "等待读取正文")
		}
		if d.Disk.State == FileMissing {
			ui.Text(c, "文件不存在")
		}
		if d.Disk.State == FileDenied {
			ui.Text(c, "无权限读取")
		}
		if d.Disk.State == FileUnsupported {
			ui.Text(c, "不支持此格式")
		}
		if d.Disk.State == FilePartial {
			ui.Text(c, "部分正文 · 不可编辑")
		}
		h := o.Height
		if h <= 0 {
			h = 300
		}
		c.Key("file-presentations")
		ui.Column(c).FillWidth().MinWidth(0).Children(func() {
			c.Key("rendered")
			ui.Scroll(c).Hidden(d.Mode != "阅读").TrackScroll(&d.RenderScroll).Height(h).FillWidth().Children(func() {
				if d.Disk.Kind == "markdown" {
					markdown.View(c, d.Disk.Text, &d.Markdown)
				} else if d.Disk.Kind == "image" {
					MediaCard(c, d.Disk.Media)
				} else {
					ui.Text(c, d.Disk.Text).Selectable()
				}
			})
			c.Key("raw")
			ui.Column(c).Hidden(d.Mode != "源码").FillWidth().Children(func() { editor.View(c, &d.Code).Height(h).FillWidth().MinWidth(0) })
			c.Key("edit")
			d.Editor.ReadOnly = !d.Editable()
			ui.Column(c).Hidden(d.Mode != "编辑").FillWidth().Children(func() { editor.View(c, &d.Editor).Height(h).FillWidth().MinWidth(0) })
		})
		state := d.Feedback
		if d.Dirty() && state != Saving && state != SaveUnknown && state != SaveFailed {
			state = Unsaved
		}
		SaveFeedback(c, state, d.Detail)
		if d.Conflict != nil {
			InfoCard(c).FillWidth().Children(func() {
				ui.Text(c, "磁盘与本地稿冲突 · "+d.Conflict.Version).TextColor(c.Theme().Warning)
				ui.Text(c, d.Conflict.Text).Selectable()
			})
		}
		ActionGroup(c).Children(func() {
			StyleButton(c, ui.Button(c, "保存"), ButtonStyle{Variant: Primary, Size: Small, Busy: d.Feedback == Saving}).Disabled(o.Save == nil || !d.Editable() || !d.Dirty() || d.Feedback == SaveUnknown || d.Conflict != nil).OnClick(func() {
				if t, ok := d.BeginSave(); ok {
					o.Save(t)
				}
			})
			StyleButton(c, ui.Button(c, "核对原保存"), ButtonStyle{Size: Small}).Disabled(o.Reconcile == nil || d.Feedback != SaveUnknown).OnClick(func() { o.Reconcile(d.saving) })
			StyleButton(c, ui.Button(c, "下载"), ButtonStyle{Size: Small}).Disabled(o.Download == nil).OnClick(func() { o.Download(d.Ref) })
			why := ""
			if d.read.Request != 0 {
				why = "读取中：保留已有内容，等待原读取结果"
			} else if d.ReadError != "" {
				why = "读取失败：请先刷新核对磁盘路径"
			} else if d.Protected() || d.Conflict != nil {
				why = "未保存或写入未决：请先明确保存并核对"
			} else if d.Disk.State != FileComplete {
				why = "尚未完整读取磁盘路径"
			}
			StyleButton(c, ui.Button(c, "插入对话"), ButtonStyle{Size: Small}).Disabled(o.Insert == nil || why != "").OnClick(func() { o.Insert(d.Ref, "\n\n"+d.Ref.Path+"\n\n") })
			if why != "" {
				ui.Text(c, why).FontSize(FontCaption)
			}
		})
	})
}
