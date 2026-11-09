package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type contextReaderDemo struct {
	Objects        [2]*mila.ContextReaderState
	Selected       int
	Pending        mila.ContextLoad
	PendingOwner   int
	Last           string
	Revision       int
	Controls       bool
	NoCapabilities bool
}

func newContextReaderDemo() contextReaderDemo {
	d := contextReaderDemo{}
	for i := range d.Objects {
		d.Objects[i] = mila.NewContextReaderState(contextReaderSample(i, 0, false))
	}
	return d
}
func contextReaderSample(object, revision int, extended bool) mila.ContextDocument {
	snap := contextSample(object, "46.4% 原生与估算")
	snap.Ref.Snapshot = fmt.Sprintf("snapshot-%d", revision)
	snap.Ref.Request = fmt.Sprintf("request-%d", revision)
	snap.Body = "正文独立可用"
	d := mila.ContextDocument{Snapshot: snap, Body: "合成最近确认快照 · 以下保持输入顺序", Accounting: "分类由宿主去重：基础指令不含拆出的技能正文；工具定义与返回分列；缓存不是内容类。估算不凑原生占用。", Partial: !extended}
	add := func(id, title, category, role, kind, body string) {
		d.Entries = append(d.Entries, mila.ContextEntry{ID: id, Title: title, Category: category, Role: role, Kind: kind, Source: "合成请求原始输入", Text: mila.ActivityText{Text: body, Coverage: mila.ActivityComplete}})
	}
	add("system", "系统指令", "instructions", "system", "message", "保留来源准确的上下文。\r\n不得以当前磁盘替代原快照。")
	add("tools", "工具定义", "tools", "developer", "tools", `{"tools":[{"name":"read_file","schema":{"limit":9007199254740993,"limit":1e+03}}]}`)
	d.Entries[1].Text.Language = "json"
	add("skill", "请求中装入的技能", "skills", "developer", "message", "# 已装入技能\n\n只统计当时输入，不代指当前安装目录。")
	d.Entries[2].Text.Markdown = true
	add("opaque", "原生压缩块", "other", "system", "compaction", "")
	d.Entries[3].Opaque = true
	d.Entries[3].Text.Coverage = mila.ActivityMissing
	add("user", "用户要求", "messages", "user", "message", "请审看布局与准确原文。")
	add("return", "工具返回", "returns", "tool", "function_call_output", `{"path":"demo.go","body":"hello\nworld","precision":1.0000000000000001}`)
	d.Entries[5].Text.Language = "json"
	media := mila.MediaItem{Ref: mila.MediaRef{Window: snap.Ref.Window, Target: snap.Ref.Session, Message: "m1", Position: "7"}, Name: "请求附件.png", Metadata: "PNG · 尺寸未知", Source: "原输入位置 7", Availability: mila.MediaUnsupported, Detail: "仅提供媒体对象，无可读正文或预览能力"}
	d.Entries = append(d.Entries, mila.ContextEntry{ID: "media", Title: "图片附件", Category: "messages", Role: "user", Kind: "input_image", Media: &media})
	add("long", "长篇上下文", "messages", "assistant", "message", strings.Repeat("长文原文：查看与定位不会发送消息。\n", 40))
	if !extended {
		d.Entries[7].Text.Coverage = mila.ActivityPartial
		d.Entries[7].Text.Range = "前40行"
		d.Entries[7].Continuation = "long-page-2"
		d.Continuation = "context-page-2"
	} else {
		d.Entries[7].Text.Text = strings.Repeat("长文原文：查看与定位不会发送消息。\n", 80)
		for i := 8; i < 80; i++ {
			add(fmt.Sprintf("message-%d", i), fmt.Sprintf("后续原始输入 %d", i+1), "messages", "user", "message", fmt.Sprintf("原始输入 %d 的正文。", i+1))
		}
	}
	return d
}
func (d *contextReaderDemo) View(c *ui.Context) {
	ui.Column(c).Fill().MinWidth(0).Gap(mila.SpaceInline).Children(func() {
		ui.Row(c).Wrap().Gap(mila.SpaceInline).Children(func() {
			for i, label := range []string{"会话 A", "会话 B"} {
				action(c, label, label, mila.ButtonStyle{}, func() { d.Selected = i })
			}
			ui.Checkbox(c, &d.Controls, "合成测试控制")
		})
		if d.Controls {
			ui.Scroll(c).Height(120).Shrink(0).FillWidth().Children(func() { ui.Column(c).Gap(mila.SpaceInline).Children(func() { d.controls(c) }) })
		}
		// Retain keyed parents for both objects. This preserves scroll/disclosure;
		// MyGo 0.8.3 still requires reselection after hidden text becomes visible.
		for i, s := range d.Objects {
			c.Key(i)
			ui.Column(c).FillWidth().Grow(1).MinHeight(0).Hidden(i != d.Selected).Children(func() {
				load := func(r mila.ContextLoad) { d.Pending = r; d.PendingOwner = i; d.Last = "已捕获原对象读取意图" }
				options := mila.ContextReaderOptions{Load: load, Refresh: load, Compress: func(r mila.ContextRead) { d.Last = "仅压缩意图：" + r.Ref.Session + " / " + r.Ref.Request }}
				if d.NoCapabilities {
					options = mila.ContextReaderOptions{}
				}
				mila.ContextReader(c, s, options)
			})
		}
	})
}
func (d *contextReaderDemo) controls(c *ui.Context) {
	ui.Checkbox(c, &d.NoCapabilities, "无读取／刷新／压缩能力")
	mila.ActionGroup(c).Children(func() {
		action(c, "reply", "交回读取", mila.ButtonStyle{}, func() {
			next := contextReaderSample(d.PendingOwner, d.Revision, true)
			if d.Pending.Refresh {
				d.Revision++
				next = contextReaderSample(d.PendingOwner, d.Revision, false)
			} else {
				next.Snapshot.Ref = d.Pending.Read.Ref
			}
			ok := d.Objects[d.PendingOwner].Apply(d.Pending, next, "")
			d.Last = fmt.Sprintf("原对象回包接受：%v", ok)
		})
		action(c, "fail", "交回失败", mila.ButtonStyle{}, func() {
			ok := d.Objects[d.PendingOwner].Apply(d.Pending, mila.ContextDocument{}, "合成读取失败")
			d.Last = fmt.Sprintf("失败接受：%v", ok)
		})
		action(c, "late", "旧窗口迟到", mila.ButtonStyle{}, func() {
			r := d.Pending
			r.Read.Ref.Window = "retired-window"
			d.Last = fmt.Sprintf("迟到接受：%v", d.Objects[d.Selected].Apply(r, mila.ContextDocument{}, "late"))
		})
		action(c, "stats-only", "只统计无正文", mila.ButtonStyle{}, func() {
			s := d.Objects[d.Selected]
			r, _ := s.Begin("", true)
			v := s.Document()
			v.Entries = nil
			v.Body = "原生仅提供统计，无正文"
			v.Continuation = ""
			s.Apply(r, v, "")
		})
		action(c, "body-only", "正文有统计无", mila.ButtonStyle{}, func() {
			s := d.Objects[d.Selected]
			r, _ := s.Begin("", true)
			v := contextReaderSample(d.Selected, d.Revision, false)
			v.Snapshot.Ref = r.Read.Ref
			v.Snapshot.Used.Known = false
			v.Snapshot.Window.Known = false
			v.Snapshot.Remaining.Known = false
			v.Snapshot.Categories = nil
			s.Apply(r, v, "")
		})
	})
	ui.Text(c, d.Last).FontSize(mila.FontCaption).Selectable()
}
