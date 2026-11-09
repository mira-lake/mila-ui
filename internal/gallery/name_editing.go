package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type editDemoValue struct {
	Saved, Draft string
	State        mila.SaveState
	Pending      string
}
type namedDemoObject struct {
	ID, Preview         string
	Name, Prefix, Emoji editDemoValue
}
type nameDemo struct {
	Objects                    [2]namedDemoObject
	Selected                   int
	Open                       bool
	Kind                       string
	Epoch                      int
	GenerationTarget           string
	GenerationEpoch            int
	Proposal, GenerationDetail string
	Message                    string
	Focus                      ui.Handle
	Scroll                     ui.ScrollState
}

func newNameDemo() nameDemo {
	return nameDemo{Objects: [2]namedDemoObject{
		{ID: "sample-a", Name: editDemoValue{Saved: "方案讨论"}, Prefix: editDemoValue{Saved: "松"}, Emoji: editDemoValue{Saved: "👩🏽‍💻"}},
		{ID: "sample-b", Name: editDemoValue{Saved: "方案讨论"}, Prefix: editDemoValue{Saved: "竹 / "}, Emoji: editDemoValue{Saved: "👨‍👩‍👧‍👦"}},
	}}
}
func (d *nameDemo) value() *editDemoValue {
	o := &d.Objects[d.Selected]
	switch d.Kind {
	case "prefix":
		return &o.Prefix
	case "emoji":
		return &o.Emoji
	default:
		return &o.Name
	}
}
func (d *nameDemo) open(kind string) {
	if d.Open && d.Kind == kind {
		return
	}
	d.Epoch++
	d.Kind = kind
	d.Open = true
	d.Proposal = ""
	d.GenerationDetail = ""
	d.Message = ""
	v := d.value()
	v.Draft = v.Saved
}
func (d *nameDemo) generated() {
	if !d.Open || d.GenerationTarget != d.Objects[d.Selected].ID || d.GenerationEpoch != d.Epoch {
		d.GenerationDetail = "旧窗口或其他对象的结果已忽略"
		return
	}
	d.Proposal = "一次生成的合成名称 👩🏽‍💻"
	d.GenerationDetail = "提案可编辑采用，尚未保存"
}
func (s *State) nameEditing(c *ui.Context) {
	d := &s.Names
	section(c, "名称、前缀与表情", "名称稿与确认值分开。示例只用手动合成回包。", func() {
		mila.ActionGroup(c).Children(func() {
			for i, o := range d.Objects {
				action(c, fmt.Sprint("object-", i), o.ID+" · "+o.Name.Saved, mila.ButtonStyle{}, func() { d.Selected = i; d.Open = false; d.Epoch++; d.Proposal = "" })
			}
		})
		o := &d.Objects[d.Selected]
		ui.Text(c, o.Emoji.Saved+" "+o.Name.Saved).FontSize(mila.FontSection)
		ui.Text(c, "运行中 · 待答 · 名称编辑不改变这些状态").FontSize(12)
		mila.ActionGroup(c).Children(func() {
			for _, x := range []struct{ kind, label string }{{"name", "编辑名称"}, {"prefix", "编辑项目前缀"}, {"emoji", "编辑表情"}} {
				action(c, "edit-"+x.kind, x.label, mila.ButtonStyle{}, func() { d.open(x.kind); d.Focus.Focus(c) })
			}
		})
		action(c, "late-generation", "注入旧生成回包", mila.ButtonStyle{}, d.generated)
		if d.GenerationDetail != "" {
			ui.Text(c, d.GenerationDetail)
		}
		action(c, "preview-only", "切换为未命名预览示例", mila.ButtonStyle{}, func() { o.Name.Saved = ""; o.Preview = "首条已存消息的短预览" })
		if o.Name.Saved == "" {
			ui.Text(c, "仅预览："+o.Preview)
		}
	})
	c.Key(fmt.Sprintf("edit-%s-%s-%d", d.Objects[d.Selected].ID, d.Kind, d.Epoch))
	mila.Surface(c, &d.Open, mila.SurfaceOptions{Label: "名称编辑", Drawer: true}, func() {
		mila.PanelHeader(c, mila.PanelHeaderOptions{Title: "编辑 · " + d.Objects[d.Selected].ID, Close: func() { d.Open = false; d.Epoch++ }})
	}, func() {
		v := d.value()
		opts := mila.ValueEditOptions{Label: "名称稿", Help: "明确保存才提交；Enter只结束普通输入。", ConfirmedText: "已确认：" + v.Saved, State: v.State, Detail: d.Message, Edited: func() {
			if v.State != mila.Saving && v.State != mila.SaveUnknown {
				v.State = mila.Unsaved
			}
		}, Focus: &d.Focus,
			Save:        mila.EditAction{Label: "保存", Run: func() { v.Pending = v.Draft; v.State = mila.Saving }},
			Cancel:      mila.EditAction{Label: "取消编辑", Run: func() { d.Open = false; d.Epoch++ }},
			Check:       mila.EditAction{Label: "请求核对原操作", Run: func() { d.Message = "已请求核对，未重发保存" }},
			BusyActions: []mila.EditAction{{Label: "等待回执", Run: func() { d.Message = "仍等待原请求" }}, {Label: "替换请求", Run: func() { v.Pending = v.Draft; d.Message = "已替换合成请求，等待回执" }}, {Label: "请求取消", Run: func() { d.Message = "已请求取消，等待负责方结果" }}},
		}
		switch d.Kind {
		case "prefix":
			opts.Label = "独立项目前缀"
			opts.Help = "可空；只保存当前项目默认前缀。"
			mila.ValueEditor(c, &v.Draft, opts, nil)
		case "emoji":
			opts.Label = "完整表情稿"
			opts.Help = "可粘贴完整字符簇；清空表示明确移除。"
			mila.EmojiEditor(c, &v.Draft, mila.EmojiEditOptions{ValueEditOptions: opts, Candidates: []string{"👨‍👩‍👧‍👦", "👩🏽‍💻", "❤️", "🇨🇳"}, RemoveLabel: "移除", Random: mila.EditAction{Label: "随机", Run: func() { v.Draft = "🏳️‍🌈"; opts.Edited() }}})
		default:
			if v.Saved == "" {
				opts.ConfirmedText = "尚无正式名 · 预览不保存为名称"
			}
			mila.NameEditor(c, &v.Draft, mila.NameEditOptions{ValueEditOptions: opts, Prefix: d.Objects[d.Selected].Prefix.Saved, InsertLabel: "填入已存前缀", Proposal: d.Proposal, AdoptLabel: "采用到名称稿", GenerationDetail: d.GenerationDetail, Generate: mila.EditAction{Label: "辅助生成", Run: func() {
				d.GenerationTarget = d.Objects[d.Selected].ID
				d.GenerationEpoch = d.Epoch
				d.Proposal = ""
				d.GenerationDetail = "生成意图已发出 · 等待手动回包"
			}}})
		}
		ui.Text(c, "手动合成回包").FontWeight(600)
		mila.ActionGroup(c).Children(func() {
			if d.Kind == "name" {
				action(c, "generation-success", "生成结果", mila.ButtonStyle{}, d.generated)
				action(c, "generation-failure", "生成失败", mila.ButtonStyle{}, func() { d.GenerationDetail = "生成失败 · 原名及人工稿保留" })
			}
			for _, r := range []struct {
				label string
				state mila.SaveState
			}{{"确认保存", mila.Confirmed}, {"保存失败", mila.SaveFailed}, {"结果未知", mila.SaveUnknown}} {
				action(c, fmt.Sprint("receipt-", r.state), r.label, mila.ButtonStyle{Disabled: v.State != mila.Saving && v.State != mila.SaveUnknown}, func() {
					v.State = r.state
					d.Message = ""
					if r.state == mila.Confirmed {
						v.Saved = v.Pending
						if v.Draft != v.Saved {
							v.State = mila.Unsaved
							d.Message = "原请求已确认；当前稿还有未保存修改"
						}
					}
				})
			}
		})
	}, nil, &d.Scroll)
}
