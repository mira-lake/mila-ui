package gallery

import (
	"encoding/json"
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type elicitationDemo struct {
	Kind, Target                   int
	Models                         [3][2]*mila.ElicitationState
	Sent                           mila.ElicitationSnapshot
	Sends, Opens, Checks, Rejected int
}

func newElicitation() elicitationDemo {
	d := elicitationDemo{}
	for kind := 0; kind < 3; kind++ {
		for target := 0; target < 2; target++ {
			ref := mila.ElicitationRef{Session: "synthetic", Thread: fmt.Sprint("thread-", target), Request: fmt.Sprintf("elicitation-%d-%d", kind, target), Version: "1", Window: "window-1"}
			if kind == 0 {
				ref.Round = "round-1"
			}
			r := mila.ElicitationRequest{Ref: ref, Kind: mila.ElicitationKind(kind), NativeType: []string{"form", "url", "nested-schema"}[kind], Title: []string{"工具需要补充信息", "在网页中继续", "待处理请求"}[kind]}
			r.Actions = []mila.ElicitationAction{{ID: "answer", Label: "提交回答", Decision: "accept", Answer: true}, {ID: "decline", Label: "拒绝", Decision: "decline"}, {ID: "cancel", Label: "取消", Decision: "cancel"}}
			switch kind {
			case 0:
				r.Server = "workspace-reports"
				r.Message = "确认这次报告包含的内容。"
				r.Fields = []mila.FormField{
					{ID: "title", Label: "报告名称", Help: "用于报告标题，最多60个字。", Kind: mila.FormText, Required: true, MaxLength: 60},
					{ID: "sections", Label: "包含哪些内容", Kind: mila.FormMulti, Required: true, Options: []mila.FormOption{{ID: "summary", Label: "总体情况", Value: "summary"}, {ID: "validation", Label: "验证结果", Value: "validation"}, {ID: "notes", Label: "补充说明", Value: "notes"}}},
					{ID: "files", Label: "包含文件清单", Kind: mila.FormBool, Required: true},
					{ID: "count", Label: "最多列出几项", Help: "整数，0—100；空值与0不同。", Kind: mila.FormInteger, Minimum: "0", Maximum: "100"},
				}
			case 1:
				r.Server = "workspace-docs"
				r.Message = "在文档页面核对完成后，回来继续。打开链接与提交继续是独立动作。"
				r.URL = "https://modelcontextprotocol.io/"
				r.Actions[0].Label = "已完成，继续"
			case 2:
				r.Message = "工具返回了一份包含嵌套字段的请求。"
				r.Limitation = "当前仅支持平面文本、多选、布尔及数字；不转换嵌套对象或秘密字段。"
				r.Actions = nil
			}
			b, _ := json.MarshalIndent(r, "", "  ")
			r.Raw = string(b)
			if kind == 2 {
				r.Raw = `{"type":"nested-schema","requestedSchema":{"properties":{"profile":{"type":"object","properties":{"secret":{"type":"string","format":"password"}}}}}}`
			}
			d.Models[kind][target] = mila.NewElicitationState(r)
		}
	}
	return d
}
func (s *State) elicitation(c *ui.Context) {
	d := &s.Elicitation
	m := d.Models[d.Kind][d.Target]
	ref := m.Request().Ref
	ui.Text(c, "表单、链接与不支持请求").FontSize(mila.FontTitle).FontWeight(600)
	ui.Text(c, "原生同步响应 · 本地合成意图与手动回包；不访问外站。").TextColor(c.Theme().TextMuted)
	mila.ActionGroup(c).Children(func() {
		for k, label := range []string{"表单", "链接", "不支持"} {
			action(c, fmt.Sprint("elicitation-kind-", k), label, mila.ButtonStyle{}, func() { d.Kind = k })
		}
		action(c, "elicitation-target", "切同名请求", mila.ButtonStyle{}, func() { d.Target = 1 - d.Target })
	})
	c.Key(ref)
	mila.ElicitationCard(c, m, mila.ElicitationOptions{Ref: ref, CanSubmit: true, Submit: func(v mila.ElicitationSnapshot) { d.Sent = v; d.Sends++ }, Open: func(mila.ElicitationRef, string) { d.Opens++ }, Check: func(mila.ElicitationRef, mila.ElicitationSnapshot) { d.Checks++ }, Details: func(c *ui.Context) {
		ui.Text(c, "已存本地正文 · 未发起异步读取").TextColor(c.Theme().TextMuted)
	}})
	ui.Text(c, fmt.Sprintf("打开 %d · 响应 %d · 核对 %d · 拒收 %d", d.Opens, d.Sends, d.Checks, d.Rejected)).FontSize(mila.FontCaption)
	mila.ActionGroup(c).Children(func() {
		for _, x := range []struct {
			label  string
			status mila.ElicitationStatus
		}{{"明确未提交", mila.ElicitationNotSent}, {"未知", mila.ElicitationUnknown}, {"完成", mila.ElicitationDone}, {"失效", mila.ElicitationExpired}} {
			action(c, "elicitation-reply-"+x.label, "合成回包："+x.label, mila.ButtonStyle{}, func() {
				r := mila.ElicitationResult{Status: x.status, Retryable: x.status == mila.ElicitationNotSent}
				if x.status == mila.ElicitationDone {
					r.HasDecision = true
					r.Decision = d.Sent.Decision
					r.Values = d.Sent.Values
				}
				if !m.Accept(d.Sent, r) {
					d.Rejected++
				}
			})
		}
		action(c, "elicitation-other", "另一端已处理（缺实际答案）", mila.ButtonStyle{}, func() { m.Observe(ref, mila.ElicitationResult{Status: mila.ElicitationDone}) })
		action(c, "elicitation-expire", "原请求失效", mila.ButtonStyle{}, func() { m.Observe(ref, mila.ElicitationResult{Status: mila.ElicitationExpired}) })
		action(c, "elicitation-close", "关闭本地实例", mila.ButtonStyle{}, func() { m.Close() })
	})
}
